package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The format words: the words of the data format that a family sees in its app (the labels of a
// chain and its status, the marks in notes, the type of a refuted statement, the parts of a
// task's note). They are the language pack's (lang/<code>.md, "Format words"): the research
// writes them in the folder's language, and so do the tools. What is read in a family's files
// is accepted in the words of every pack, so a folder whose files still hold another language's
// words (German, from before the words were the pack's) works as it is; rewriteWords puts its
// files into its own language.

// word is a format word in this language.
func (l *Language) word(key string) string {
	s, ok := l.texts[packWords][key]
	if !ok {
		panic(fmt.Sprintf("lang/%s.md has no format word %q", l.Code, key))
	}
	return s
}

// formatWords are a format word in every language: the folder's own first, then the others', each once.
func formatWords(key string) []string {
	out := []string{folderLang().word(key)}
	for _, p := range allPacks() {
		if w := p.word(key); !contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

// isWord tells whether s is this format word in one of the languages.
func isWord(key, s string) bool {
	for _, w := range formatWords(key) {
		if strings.EqualFold(w, strings.TrimSpace(s)) {
			return true
		}
	}
	return false
}

// cutLabel takes a line that begins with this label and a colon apart: what follows the colon.
func cutLabel(line, key string) (string, bool) {
	for _, w := range formatWords(key) {
		if rest, ok := strings.CutPrefix(line, w+":"); ok {
			return strings.TrimSpace(rest), true
		}
	}
	return "", false
}

// beginsWithWord tells whether s begins with this format word in one of the languages.
func beginsWithWord(s, key string) bool {
	for _, w := range formatWords(key) {
		if strings.HasPrefix(s, w) {
			return true
		}
	}
	return false
}

// holdsWord tells whether s holds this format word in one of the languages, with before in front of it.
func holdsWord(s, key, before string) bool {
	for _, w := range formatWords(key) {
		if strings.Contains(s, before+w) {
			return true
		}
	}
	return false
}

// --- the parts of a task's note ---

// taskSections are the parts of a task's note (the app's format, docs/operations.md there,
// "Aufgaben"), by the key of their heading in the pack.
var taskSections = []string{"why", "to", "subject", "text", "enclose", "after", "alternative"}

// taskLine is one line of a task's note: the part it belongs to ("" before the first heading)
// and its text; for a line that opens a part, head is the heading as written and text what
// follows it.
type taskLine struct {
	section, text, head string
}

// taskNote is a task's note taken apart, and the language its headings are in ("" without one).
type taskNote struct {
	lang  string
	lines []taskLine
}

// taskParts reads a task's note. A note is read in one language: the one most of its lines'
// headings are in (the folder's own when two are level). So a line of a letter that happens to
// begin with a heading of another language stays a line of the letter.
func taskParts(note string) taskNote {
	lines := strings.Split(note, "\n")
	packs := append([]*Language{folderLang()}, allPacks()...)
	var of *Language
	most := 0
	for _, p := range packs {
		n := 0
		for _, l := range lines {
			if _, _, ok := p.taskHeading(strings.TrimSpace(l)); ok {
				n++
			}
		}
		if n > most {
			of, most = p, n
		}
	}
	out := taskNote{}
	if of != nil {
		out.lang = of.Code
	}
	section := ""
	for _, raw := range lines {
		l := strings.TrimSpace(raw)
		if of != nil {
			if key, head, ok := of.taskHeading(l); ok {
				section = key
				out.lines = append(out.lines, taskLine{section: key, text: strings.TrimSpace(l[len(head)+1:]), head: head})
				continue
			}
		}
		out.lines = append(out.lines, taskLine{section: section, text: l})
	}
	return out
}

// taskHeading tells whether a line opens a part of a task's note in this language: the part and
// the heading as the pack writes it.
func (l *Language) taskHeading(line string) (key, head string, ok bool) {
	for _, k := range taskSections {
		if w := l.word("task." + k); strings.HasPrefix(line, w+":") {
			return k, w, true
		}
	}
	return "", "", false
}

// --- putting a folder's files into its language ---

// chainLabels are the labels that open a line of a chain, chainInline those that stand inside one.
var (
	chainLabels   = []string{"chain.status", "chain.people", "chain.links", "chain.connection", "chain.rejected", "chain.would_fall"}
	chainInline   = []string{"chain.says", "chain.says_index", "chain.facsimile"}
	statusWords   = []string{"status.proven", "status.indication", "status.refuted", "status.open"}
	bracketWords  = []string{"status.proven", "status.indication", "status.refuted", "status.open", "mark.check"}
	gedLine       = regexp.MustCompile(`^(\d+) (?:(@[^@]+@) )?(\S+)(?: (.*))?$`)
	chainTopTitle = regexp.MustCompile(`^# +(.*\S)\s*$`)
)

// own is this format word in the folder's language.
func own(key string) string { return folderLang().word(key) }

// swapWholeWord replaces every from that stands as a word of its own (no letter before or after it).
func swapWholeWord(s, from, to string) string {
	if from == to || !strings.Contains(s, from) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		j := strings.Index(s[i:], from)
		if j < 0 {
			b.WriteString(s[i:])
			break
		}
		j += i
		end := j + len(from)
		before, _ := utf8.DecodeLastRuneInString(s[:j])
		after, _ := utf8.DecodeRuneInString(s[end:])
		b.WriteString(s[i:j])
		if (j == 0 || !unicode.IsLetter(before)) && (end == len(s) || !unicode.IsLetter(after)) {
			b.WriteString(to)
		} else {
			b.WriteString(from)
		}
		i = end
	}
	return b.String()
}

// marksIn puts the marks that may stand anywhere in a text into the folder's language: the word
// for "superseded" (with the word that leads to its date, "ÜBERHOLT am"), and a status or "to be
// checked" in square brackets.
func marksIn(s string) string {
	for _, w := range formatWords("mark.superseded_on") {
		s = swapWholeWord(s, w, own("mark.superseded_on"))
	}
	for _, w := range formatWords("mark.superseded") {
		s = swapWholeWord(s, w, own("mark.superseded"))
	}
	for _, key := range bracketWords {
		for _, w := range formatWords(key) {
			s = strings.ReplaceAll(s, "["+w+"]", "["+own(key)+"]")
		}
	}
	return s
}

// rewriteChains puts the format words of a chains file (BEWEISKETTEN.md) into the folder's
// language and tells how many lines changed. What the family wrote around them stays.
func rewriteChains(md string) (string, int) {
	lines := strings.Split(md, "\n")
	changed := 0
	for i, l := range lines {
		was := l
		switch {
		case chainTopTitle.MatchString(l) && isWord("chain.open", chainTopTitle.FindStringSubmatch(l)[1]):
			l = "# " + own("chain.open")
		case chainHeading.MatchString(l):
			for _, w := range formatWords("chain.dropped") {
				l = strings.ReplaceAll(l, "("+w, "("+own("chain.dropped"))
			}
		default:
			for _, key := range chainLabels {
				for _, w := range formatWords(key) {
					if rest, ok := strings.CutPrefix(l, w+":"); ok {
						if key == "chain.status" {
							rest = statusLine(rest)
						}
						l = own(key) + ":" + rest
						break
					}
				}
			}
			for _, key := range chainInline {
				for _, w := range formatWords(key) {
					l = swapWholeWord(l, w+":", own(key)+":")
				}
			}
		}
		l = marksIn(l)
		if l != was {
			lines[i] = l
			changed++
		}
	}
	return strings.Join(lines, "\n"), changed
}

// statusLine is what follows "Status:" in a chain: the status word first, then, set apart by
// " · ", the day it stands as of and whatever else.
func statusLine(rest string) string {
	parts := strings.Split(rest, " · ")
	first := strings.Fields(parts[0])
	if len(first) > 0 {
		bare := strings.Trim(first[0], ",;")
		for _, key := range statusWords {
			if isWord(key, bare) {
				parts[0] = strings.Replace(parts[0], bare, own(key), 1)
				break
			}
		}
	}
	for i := 1; i < len(parts); i++ {
		for _, w := range formatWords("chain.asof") {
			if after, ok := strings.CutPrefix(parts[i], w+":"); ok {
				parts[i] = own("chain.asof") + ":" + after
				break
			}
		}
	}
	return strings.Join(parts, " · ")
}

// rewriteTree puts the format words of a GEDCOM file into the folder's language and tells how
// many lines changed: the type of a refuted statement, the mark of a helper person at the start
// of a note, the marks inside notes, the title of a source of oral information, and the headings
// of a task's note (a note written at the task itself, not a shared one).
func rewriteTree(ged string) (string, int) {
	lines := strings.Split(ged, "\n")
	changed := 0
	set := func(i int, level, xref, tag, value string) {
		l := level + " "
		if xref != "" {
			l += xref + " "
		}
		l += tag
		if value != "" {
			l += " " + value
		}
		if l != strings.TrimRight(lines[i], "\r") {
			if strings.HasSuffix(lines[i], "\r") {
				l += "\r"
			}
			lines[i] = l
			changed++
		}
	}
	type at struct {
		i                       int
		level, xref, tag, value string
	}
	var note []at // the lines of the note of the task being read
	flush := func() {
		if len(note) == 0 {
			return
		}
		var text []string
		for _, n := range note {
			text = append(text, n.value)
		}
		parts := taskParts(strings.Join(text, "\n"))
		for k, n := range note {
			value := marksIn(n.value)
			if p := parts.lines[k]; p.head != "" {
				value = own("task."+p.section) + strings.TrimPrefix(strings.TrimLeft(value, " \t"), p.head)
			}
			set(n.i, n.level, n.xref, n.tag, value)
		}
		note = nil
	}
	inTask, inNote := false, false
	for i, raw := range lines {
		m := gedLine.FindStringSubmatch(strings.TrimRight(raw, "\r"))
		if m == nil {
			continue
		}
		level, xref, tag, value := m[1], m[2], m[3], m[4]
		if level == "0" || level == "1" {
			flush()
			inTask, inNote = level == "1" && tag == "_TODO", false
		}
		if inTask {
			switch {
			case level == "2":
				flush()
				inNote = tag == "NOTE" && !strings.HasPrefix(value, "@")
				if inNote {
					note = append(note, at{i, level, xref, tag, value})
					continue
				}
			case inNote && level == "3" && tag == "CONT":
				note = append(note, at{i, level, xref, tag, value})
				continue
			}
		}
		switch tag {
		case "TYPE":
			if isWord("type.refuted", value) {
				value = own("type.refuted")
			}
		case "TITL":
			for _, w := range formatWords("source.oral") {
				if rest, ok := strings.CutPrefix(value, w); ok {
					value = own("source.oral") + rest
					break
				}
			}
		case "NOTE", "CONT", "CONC", "TEXT":
			if tag == "NOTE" {
				for _, w := range formatWords("mark.helper") {
					if rest, ok := strings.CutPrefix(value, w); ok {
						value = own("mark.helper") + rest
						break
					}
				}
			}
			value = marksIn(value)
		default:
			continue
		}
		set(i, level, xref, tag, value)
	}
	flush()
	return strings.Join(lines, "\n"), changed
}

// rewriteWords puts the format words of a folder's chains and tree into its language. Without
// write it only tells how many lines would change in each file.
func rewriteWords(chains, ged string, write bool) error {
	for _, f := range []struct {
		path string
		do   func(string) (string, int)
	}{{chains, rewriteChains}, {ged, rewriteTree}} {
		data, err := os.ReadFile(f.path)
		if err != nil {
			return err
		}
		out, n := f.do(string(data))
		switch {
		case n == 0:
			fmt.Printf("%s: its format words are in the folder's language (%s)\n", f.path, folderLang().Code)
		case !write:
			fmt.Printf("%s: %d lines would change (run again with WRITE=1)\n", f.path, n)
		default:
			if err := os.WriteFile(f.path, []byte(out), 0o644); err != nil {
				return err
			}
			fmt.Printf("%s: %d lines put into the folder's language (%s)\n", f.path, n, folderLang().Code)
		}
	}
	return nil
}
