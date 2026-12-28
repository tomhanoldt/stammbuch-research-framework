package main

// After a rebase the commits get new hashes, and a story's stand.ged names a
// commit that is no longer on the branch: the check can no longer read the tree
// as it stood (geschichte.go, checkStale). If the tree and the chains are the
// same at the new commit, nothing a story rests on has changed, and the stories
// are switched to it (make state-switch OLD=<hash> NEW=<hash>). If they
// differ, switching would hide a change: then the stories are read against it
// and stand.ged is set by hand, as after any change.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// standGedRe finds the commit in a line of the head's stand: "ged: abc1234",
// quoted or not.
var standGedRe = regexp.MustCompile(`(\bged:\s*)("?)([0-9a-fA-F]+)("?)`)

// restandStories switches every story in dir (stories/*.md) whose
// stand.ged names oldFull (a full hash; the story may hold a short one) to
// newShort, after checking that the tree and the chains are the same at
// oldFull and newFull. show reads a file of the repo at a commit. It returns
// the files it changed.
func restandStories(dir, oldFull, newFull, newShort string, show func(commit, file string) (string, error)) ([]string, error) {
	for _, f := range []string{gedPath, chainsPath} {
		before, err := showEither(show, oldFull, f)
		if err != nil {
			return nil, err
		}
		after, err := showEither(show, newFull, f)
		if err != nil {
			return nil, err
		}
		if before != after {
			return nil, fmt.Errorf("%s differs between %s and %s: the stories must be read against the change, then stand.ged is set by hand (make stories-check names what changed)", f, oldFull, newFull)
		}
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var changed []string
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		src, ok := restand(string(b), oldFull, newShort)
		if !ok {
			continue
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			return changed, err
		}
		changed = append(changed, filepath.Base(p))
	}
	return changed, nil
}

// restand replaces the commit of stand.ged in the head of a story when it names
// oldFull.
func restand(src, oldFull, newShort string) (string, bool) {
	found := false
	out := editStand(src, func(l string) string {
		return standGedRe.ReplaceAllStringFunc(l, func(m string) string {
			g := standGedRe.FindStringSubmatch(m)
			if len(g[3]) < 4 || !strings.HasPrefix(oldFull, strings.ToLower(g[3])) {
				return m
			}
			found = true
			return g[1] + g[2] + newShort + g[4]
		})
	})
	if !found {
		return src, false
	}
	return out, true
}

// editStand hands every line of the key stand in the head of a story to edit and puts back what
// it returns: the stand: line and the indented lines below it. Nothing else of the file is touched.
func editStand(src string, edit func(line string) string) string {
	lines := strings.SplitAfter(src, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return src
	}
	inStand := false
	for i := 1; i < len(lines); i++ {
		l := lines[i]
		if strings.TrimSpace(l) == "---" {
			break
		}
		switch {
		case strings.HasPrefix(l, "stand:"):
			inStand = true
		case inStand && (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")):
		default:
			inStand = false
		}
		if inStand {
			lines[i] = edit(l)
		}
	}
	return strings.Join(lines, "")
}

// --- the stamp: a story was read against a change of the tree ---

// standCheckedRe finds the day in a line of the head's stand: "geprueft: 2026-12-22", quoted or not;
// standStateRe whatever stand.ged names there, a commit or not.
var (
	standCheckedRe = regexp.MustCompile(`(\bgeprueft:\s*)("?)([0-9-]+)("?)`)
	standStateRe   = regexp.MustCompile(`(\bged:\s*)("?)([0-9A-Za-z]+)("?)`)
)

// stamp sets stand.ged of a story to commit and stand.geprueft to today. False when the head names no stand.ged.
func stamp(src, commit, today string) (string, bool) {
	found := false
	out := editStand(src, func(l string) string {
		l = standStateRe.ReplaceAllStringFunc(l, func(m string) string {
			g := standStateRe.FindStringSubmatch(m)
			found = true
			return g[1] + g[2] + commit + g[4]
		})
		return standCheckedRe.ReplaceAllString(l, "${1}${2}"+today+"${4}")
	})
	return out, found
}

// stampStories sets the state of the stories `keys` in dir to commit (the short hash of the
// commit of today) and to the day they were read: what a writer does after reading a story
// against a change of the tree that does not touch its text (make stories-stamp KEYS="a b").
// It is the writer's word that the story was read; the tool only keeps it honest. A story the
// check does not call stale has nothing to stamp: it is left as it is and named in `current`,
// so a list may hold more than the stale ones, and only a list with nothing to stamp at all is
// an error. A story that would still be stale at commit (the tree in the folder is ahead of it,
// or the reason is another one) is not stamped, and neither is anything else then: nothing is
// written unless every stale story of the list can be stamped. It returns the files it changed.
func stampStories(w *StoryWorld, dir string, keys []string, commit, today string) (changed, current []string, err error) {
	if len(keys) == 0 {
		return nil, nil, fmt.Errorf(`KEYS missing: make stories-stamp KEYS="<schluessel> <schluessel>"`)
	}
	type job struct{ name, src string }
	var jobs []job
	for _, key := range keys {
		name := key + ".md"
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, nil, fmt.Errorf("no story %s in %s", key, dir)
		}
		s, fs := ParseStory(name, string(b))
		if s == nil {
			return nil, nil, fmt.Errorf("story %s cannot be read: %v", key, fs)
		}
		w.Check(s)
		if !s.Stale {
			current = append(current, key)
			continue
		}
		src, ok := stamp(string(b), commit, today)
		if !ok {
			return nil, nil, fmt.Errorf("story %s names no stand.ged in its head", key)
		}
		after, fs := ParseStory(name, src)
		if after == nil {
			return nil, nil, fmt.Errorf("story %s cannot be read after the stamp: %v", key, fs)
		}
		var why []string
		for _, f := range w.Check(after) {
			if f.Kind == kindStale {
				why = append(why, f.Text)
			}
		}
		if after.Stale {
			return nil, nil, fmt.Errorf("story %s is still STALE at %s (is the tree committed?): %s", key, commit, strings.Join(why, "; "))
		}
		jobs = append(jobs, job{name, src})
	}
	if len(jobs) == 0 {
		verb := "is"
		if len(current) > 1 {
			verb = "are"
		}
		return nil, current, fmt.Errorf("story %s %s not STALE: the state holds, there is nothing to stamp", strings.Join(current, ", "), verb)
	}
	for _, j := range jobs {
		if err := os.WriteFile(filepath.Join(dir, j.name), []byte(j.src), 0o644); err != nil {
			return changed, current, err
		}
		changed = append(changed, j.name)
	}
	return changed, current, nil
}

// staleHint is the line the check ends on when stories are stale: their keys, in the form
// make stories-stamp takes them, so that nobody picks them out of the findings by hand. The
// stamp still is the writer's word that each of them was read against the change.
func staleHint(stories []*Story) string {
	var keys []string
	for _, s := range stories {
		if s.Stale {
			keys = append(keys, s.Schluessel)
		}
	}
	if len(keys) == 0 {
		return ""
	}
	sort.Strings(keys)
	return fmt.Sprintf(`stale stories, to read against the change: make stories-stamp KEYS="%s"`, strings.Join(keys, " "))
}
