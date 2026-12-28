package main

import (
	_ "embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The names of the files and folders of a research folder. They were German until 28 December 2026
// and are English now; names.mk is the list, for the Makefiles and for this tool. A folder that still
// has the old names keeps working: the Makefiles hand the tool every path in the spelling the folder
// has. What is left for the tool: a file as an earlier commit had it, a narrative file known by its
// name, and putting a folder over to the new names (`make names`).

//go:embed names.mk
var namesList string

// folderName is one file or folder: the name it has now and the one it had.
type folderName struct{ now, old string }

// folderNames reads names.mk: every word of the form now|old.
func folderNames() []folderName {
	var out []folderName
	for _, word := range strings.Fields(namesList) {
		if strings.HasPrefix(word, "#") {
			continue
		}
		if now, old, ok := strings.Cut(word, "|"); ok && now != "" && old != "" && !strings.ContainsAny(word, "$()%") {
			out = append(out, folderName{now, old})
		}
	}
	return out
}

// earlierName is the name a file or folder had, "" if it kept its name.
func earlierName(now string) string {
	for _, n := range folderNames() {
		if n.now == now {
			return n.old
		}
	}
	return ""
}

// nameNow is the base name of a file as it is called now, whichever name it is given by.
func nameNow(path string) string {
	base := filepath.Base(path)
	for _, n := range folderNames() {
		if n.old == base {
			return n.now
		}
	}
	return base
}

// showEither reads a file of the repo as it was at a commit, under the name it has now or, in a commit
// from before the names changed, under the one it had. show reads one path at one commit.
func showEither(show func(commit, file string) (string, error), commit, now string) (string, error) {
	text, err := show(commit, now)
	if err == nil {
		return text, nil
	}
	if old := earlierName(now); old != "" {
		if text, oldErr := show(commit, old); oldErr == nil {
			return text, nil
		}
	}
	return "", err
}

// pathExists tells whether a file or folder is there.
func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// --- names in a text ---

// nameToken is an old name as it stands in texts, and what replaces it.
type nameToken struct {
	old, now string
	folder   bool // a bare folder name that is also an ordinary word (geschichten, lokal)
}

// nameTokens are what renameInText looks for, the longest first.
func nameTokens() []nameToken {
	var out []nameToken
	for _, n := range folderNames() {
		if !strings.ContainsAny(n.old, "./") {
			out = append(out, nameToken{n.old, n.now, true})
			continue
		}
		out = append(out, nameToken{n.old, n.now, false})
		// a file of the server folder or of the suggestions is also named without its folder
		if dir := filepath.Dir(n.old); (dir == "server" || dir == "scratchpad/vorschlaege") && strings.Contains(filepath.Base(n.old), ".") {
			out = append(out, nameToken{filepath.Base(n.old), filepath.Base(n.now), false})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].old) > len(out[j].old) })
	return out
}

// partOfName tells whether a character can be part of a file's name (so that a name beside it is another name).
func partOfName(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-'
}

// pathRun is the run of characters after a folder's slash that belong to a path.
func pathRun(s string) string {
	for i, r := range s {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_-./<>*$(){}", r)) {
			return s[:i]
		}
	}
	return s
}

// folderAt tells whether the bare folder name at text[i:] is meant as a folder: `geschichten/<key>.md`,
// ../geschichten, a line of .gitignore. Not as a word ("lokal/politisch"), not as part of another path
// (build/geschichten/, which a tool writes).
func folderAt(text string, i int, name string) bool {
	before, after := text[:i], text[i+len(name):]
	if r, _ := utf8.DecodeRuneInString(after); partOfName(r) || r == '.' {
		return false
	}
	// ../geschichten and ./geschichten are paths, with or without something after them
	if strings.HasSuffix(before, "../") || strings.HasSuffix(before, "./") {
		return true
	}
	if r, _ := utf8.DecodeLastRuneInString(before); before != "" && !strings.ContainsRune(" \t\n`\"'([=:|,", r) {
		return false
	}
	if !strings.HasPrefix(after, "/") {
		return false
	}
	rest := after[1:]
	run := pathRun(rest)
	if run == "" {
		next, _ := utf8.DecodeRuneInString(rest)
		return rest == "" || strings.ContainsRune("\n`\"')", next)
	}
	return strings.ContainsAny(run, "<*$./")
}

// renameIn puts the names of files and folders in a text over to the ones they have now, and counts them.
// Only names: a file with its ending, a path, a folder written as a folder. A word stays a word.
// filesOnly: not even a folder written as a folder (geschichten/…), only what cannot be a word at all.
func renameIn(text string, filesOnly bool) (string, int) {
	tokens := nameTokens()
	var b strings.Builder
	count := 0
	for i := 0; i < len(text); {
		matched := false
		for _, t := range tokens {
			if !strings.HasPrefix(text[i:], t.old) {
				continue
			}
			if t.folder {
				if filesOnly || !folderAt(text, i, t.old) {
					continue
				}
			} else {
				prev, _ := utf8.DecodeLastRuneInString(text[:i])
				next, _ := utf8.DecodeRuneInString(text[i+len(t.old):])
				if (i > 0 && partOfName(prev)) || (i+len(t.old) < len(text) && partOfName(next)) {
					continue
				}
			}
			b.WriteString(t.now)
			i += len(t.old)
			count++
			matched = true
			break
		}
		if !matched {
			_, size := utf8.DecodeRuneInString(text[i:])
			b.WriteString(text[i : i+size])
			i += size
		}
	}
	return b.String(), count
}

// renameInText is renameIn without the count.
func renameInText(text string) string {
	out, _ := renameIn(text, false)
	return out
}

// documentMarks are the marks (REFN) of the research documents as stories cite them: the mark is the
// document's name, so it changes with it.
var documentMarks = []string{"METHODIK", "ZEITBILDER", "WIDERSPRUECHE"}

// wholeWords counts word as a word of its own in text.
func wholeWords(text, word string) int {
	n := 0
	for i := 0; ; {
		j := strings.Index(text[i:], word)
		if j < 0 {
			return n
		}
		j += i
		prev, _ := utf8.DecodeLastRuneInString(text[:j])
		next, _ := utf8.DecodeRuneInString(text[j+len(word):])
		if (j == 0 || !partOfName(prev)) && (j+len(word) == len(text) || !(partOfName(next) || next == '.')) {
			n++
		}
		i = j + len(word)
	}
}

// --- putting a folder over ---

// The framework's own folders in a research folder: `make update` brings them, with the new names in them.
var frameworkFolders = map[string]bool{"tools": true, "server": true, "knowledge": true, "nara-scrape": true, ".git": true, "build": true}

// What the family wrote for its readers: not a letter of it is changed here.
var familyWords = []string{"stories", "lexicon", "geschichten", "lexikon"}

// maxTreeLine is the longest line GEDCOM 5.5.1 allows.
const maxTreeLine = 255

// renameFolder puts a research folder over to the names of today: the files and folders are moved, and
// the names in the folder's own texts follow. In the tree only what is plainly the name of a file is
// changed (a path in a citation), and nothing if a line would grow beyond GEDCOM's limit. The stories
// and the lexicon are left as they are; what they still name is told. Without write it only tells. It
// returns what it did, or would do.
func renameFolder(dir string, write bool) ([]string, error) {
	// the moves, a folder before what lies in it
	type move struct{ from, to string }
	var moves []move
	moved := map[string]string{} // a folder's old name -> its new one, once it is (or would be) moved
	for _, n := range folderNames() {
		from := n.old
		for old, now := range moved {
			if strings.HasPrefix(from, old+"/") {
				from = now + from[len(old):]
			}
		}
		there := pathExists(filepath.Join(dir, from)) || moved[filepath.Dir(n.old)] != "" && pathExists(filepath.Join(dir, n.old))
		if !there || from == n.now {
			continue
		}
		if pathExists(filepath.Join(dir, n.now)) {
			return nil, fmt.Errorf("%s and %s are both there: the folder has a file under both names; settle that by hand first", n.old, n.now)
		}
		moves = append(moves, move{from, n.now})
		if !strings.Contains(filepath.Base(n.old), ".") {
			moved[n.old] = n.now
		}
	}
	var report []string
	for _, n := range folderNames() {
		for _, m := range moves {
			if m.to == n.now {
				report = append(report, n.old+" -> "+n.now)
			}
		}
	}
	if write {
		for _, m := range moves {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, m.to)), 0o755); err != nil {
				return nil, err
			}
			if err := os.Rename(filepath.Join(dir, m.from), filepath.Join(dir, m.to)); err != nil {
				return nil, err
			}
		}
	}

	// the texts
	var texts, left []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		top := strings.Split(rel, string(filepath.Separator))[0]
		if d.IsDir() {
			if frameworkFolders[top] || top == "local" || top == "lokal" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(path)
		if !(ext == ".md" || ext == ".txt" || ext == ".mk" || ext == ".tsv" || ext == ".ged" || d.Name() == ".gitignore") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		tree := top == "tree" || top == "stammbaum"
		out, n := renameIn(string(data), tree)
		if tree && n > 0 {
			before := strings.Split(string(data), "\n")
			for i, line := range strings.Split(out, "\n") {
				if utf8.RuneCountInString(strings.TrimRight(line, "\r")) > maxTreeLine && utf8.RuneCountInString(strings.TrimRight(before[i], "\r")) <= maxTreeLine {
					left = append(left, fmt.Sprintf("%s: line %d would be longer than %d characters with the new names: the tree was not changed; shorten that line and run again", filepath.ToSlash(rel), i+1, maxTreeLine))
					return nil
				}
			}
		}
		kept := false
		for _, w := range familyWords {
			kept = kept || top == w
		}
		if kept {
			counts := map[string]int{}
			for _, t := range nameTokens() {
				if !t.folder {
					counts[t.old] += wholeWords(string(data), t.old)
				}
			}
			for _, mark := range documentMarks {
				counts[mark] += wholeWords(string(data), mark)
			}
			var names []string
			for name, c := range counts {
				if c > 0 {
					names = append(names, name)
				}
			}
			sort.Strings(names)
			for _, name := range names {
				left = append(left, fmt.Sprintf("%s still names %s (%d)", filepath.ToSlash(rel), name, counts[name]))
			}
			return nil
		}
		// a paper named by its mark (a word, so it is not changed here): told wherever it stands
		for _, mark := range documentMarks {
			if c := wholeWords(string(data), mark); c > 0 {
				left = append(left, fmt.Sprintf("%s still names %s (%d)", filepath.ToSlash(rel), mark, c))
			}
		}
		if n == 0 {
			return nil
		}
		texts = append(texts, fmt.Sprintf("%s: %d names", filepath.ToSlash(rel), n))
		if write {
			return os.WriteFile(path, []byte(out), 0o644)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(texts)
	sort.Strings(left)
	return append(append(report, texts...), left...), nil
}
