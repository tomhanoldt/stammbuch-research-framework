package main

// After a rebase the commits get new hashes, and a story's stand.ged names a
// commit that is no longer on the branch: the check can no longer read the tree
// as it stood (geschichte.go, checkStale). If the tree and the chains are the
// same at the new commit, nothing a story rests on has changed, and the stories
// are switched to it (make stand-umstellen ALT=<hash> NEU=<hash>). If they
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

// restandStories switches every story in dir (geschichten/*.md) whose
// stand.ged names oldFull (a full hash; the story may hold a short one) to
// newShort, after checking that the tree and the chains are the same at
// oldFull and newFull. show reads a file of the repo at a commit. It returns
// the files it changed.
func restandStories(dir, oldFull, newFull, newShort string, show func(commit, file string) (string, error)) ([]string, error) {
	for _, f := range []string{gedPath, chainsPath} {
		before, err := show(oldFull, f)
		if err != nil {
			return nil, err
		}
		after, err := show(newFull, f)
		if err != nil {
			return nil, err
		}
		if before != after {
			return nil, fmt.Errorf("%s differs between %s and %s: the stories must be read against the change, then stand.ged is set by hand (make geschichten-check names what changed)", f, oldFull, newFull)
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
// oldFull. Only the lines of the key stand are touched: the stand: line and the
// indented lines below it.
func restand(src, oldFull, newShort string) (string, bool) {
	lines := strings.SplitAfter(src, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return src, false
	}
	found := false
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
		if !inStand {
			continue
		}
		lines[i] = standGedRe.ReplaceAllStringFunc(l, func(m string) string {
			g := standGedRe.FindStringSubmatch(m)
			if len(g[3]) < 4 || !strings.HasPrefix(oldFull, strings.ToLower(g[3])) {
				return m
			}
			found = true
			return g[1] + g[2] + newShort + g[4]
		})
	}
	if !found {
		return src, false
	}
	return strings.Join(lines, ""), true
}
