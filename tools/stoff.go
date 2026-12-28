package main

// stoff.md: from the narrative files only what concerns the story's people.
// Each unit keeps its origin (file, section) and an anchor a plan can cite;
// the index at the top gives the lines of each unit, so a writer reads just
// the units of its chapter.
//
// What counts as concerning the circle, first rule that applies:
//  1. A unit names person IDs (@I12@; a chain only those of its line
//     "Personen:"): it belongs if one of them is in the circle.
//  2. A unit names no IDs: it belongs if it names a surname of the circle, a
//     place of the circle's facts, or - only TIME-PICTURES.md, only its headings - a
//     word of their occupations.
// Inside a RAW-MATERIAL.md section, paragraphs that name only people outside the
// circle are left out. Superseded text is kept and marked.
//
// The narrative files are read by their format: the heading of the open chains, the lines of a
// chain's people and status, the marks for what is superseded and dropped. These are format
// words (words.go), read in the words of every language pack. What stoff.md says about them is
// in the language pack.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// StoffFile is one narrative file by its base name.
type StoffFile struct {
	Name string
	Text string
}

// StoffUnit is one section of stoff.md. From and To are its lines in stoff.md.
type StoffUnit struct {
	Anchor  string   `json:"anker"`
	Origin  string   `json:"herkunft"`
	Reason  string   `json:"grund"`
	Persons []string `json:"personen,omitempty"`
	Note    string   `json:"hinweis,omitempty"`
	Words   int      `json:"woerter"`
	From    int      `json:"von"`
	To      int      `json:"bis"`
	body    []string
}

var (
	personRef  = regexp.MustCompile(`@I(\d+)@`)
	chainRef   = regexp.MustCompile(`\bK(\d+)\b`)
	chainTitle = regexp.MustCompile(`^K(\d+)\.`)
	rulesTitle = regexp.MustCompile(`^0[a-z]?\.`)
	numTitle   = regexp.MustCompile(`^(\d+)`)
)

// mdSection is a heading with the lines up to the next heading of any level.
type mdSection struct {
	level int
	title string
	head  string
	lines []string
}

// mdSections splits markdown at its headings; lines inside code fences are
// never headings.
func mdSections(text string) []mdSection {
	var out []mdSection
	cur := &mdSection{}
	fence := false
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if !fence && strings.HasPrefix(l, "#") {
			hashes := len(l) - len(strings.TrimLeft(l, "#"))
			if hashes <= 6 && strings.HasPrefix(l[hashes:], " ") {
				out = append(out, *cur)
				cur = &mdSection{level: hashes, title: strings.TrimSpace(l[hashes:]), head: l}
				continue
			}
		}
		cur.lines = append(cur.lines, l)
	}
	return append(out, *cur)
}

// group joins every section of the given level with the deeper sections
// following it, so a "##" unit keeps its "###" parts.
func group(secs []mdSection, level int) []mdSection {
	var out []mdSection
	var cur *mdSection
	for _, s := range secs {
		switch {
		case s.level == level:
			if cur != nil {
				out = append(out, *cur)
			}
			c := s
			c.lines = append([]string(nil), s.lines...)
			cur = &c
		case s.level > level && cur != nil:
			cur.lines = append(cur.lines, s.head)
			cur.lines = append(cur.lines, s.lines...)
		default:
			if cur != nil {
				out = append(out, *cur)
				cur = nil
			}
		}
	}
	if cur != nil {
		out = append(out, *cur)
	}
	return out
}

// stoffMatcher knows the circle: its IDs, surnames, places and occupations.
type stoffMatcher struct {
	c        *Circle
	surnames map[string]bool
	foreign  map[string]bool // surnames of the tree that no one of the circle bears
	places   map[string]bool
	jobs     []string
}

func newStoffMatcher(t *Tree, c *Circle, nodes map[string]*gedNode) stoffMatcher {
	m := stoffMatcher{c: c, surnames: map[string]bool{}, foreign: map[string]bool{}, places: map[string]bool{}}
	jobs := map[string]bool{}
	for _, mem := range c.Members {
		p := t.People[mem.ID]
		if s := foldName(p.Surname); len([]rune(s)) >= 4 {
			m.surnames[s] = true
		}
		for _, w := range words(p.Occupation) {
			if len([]rune(w)) >= 6 {
				jobs[w] = true
			}
		}
	}
	for _, e := range circleEvents(nodes, t, c) {
		parts := strings.Split(bracketed.ReplaceAllString(e.plac, ""), ",")
		for i := 0; i < len(parts) && i < 2; i++ {
			for _, w := range words(parts[i]) {
				// the language pack's place words say nothing about a place ("Kreis", "Stadt")
				if len([]rune(w)) >= 5 && !lang.placeWords[w] {
					m.places[w] = true
				}
			}
		}
	}
	for id, p := range t.People {
		if s := foldName(p.Surname); !c.Has(id) && len([]rune(s)) >= 4 && !m.surnames[s] {
			m.foreign[s] = true
		}
	}
	// a word that is a place or a name is no occupation ("Büdner in Lindenau")
	for j := range jobs {
		if m.places[j] || m.surnames[j] {
			delete(jobs, j)
		}
	}
	for j := range jobs {
		m.jobs = append(m.jobs, j)
	}
	sort.Strings(m.jobs)
	return m
}

// ids returns the circle's IDs among refs, and whether refs named any ID.
func (m stoffMatcher) ids(text string) (in []string, any bool) {
	seen := map[string]bool{}
	for _, r := range personRef.FindAllStringSubmatch(text, -1) {
		any = true
		id := "I" + r[1]
		if m.c.Has(id) && !seen[id] {
			seen[id] = true
			in = append(in, "@"+id+"@")
		}
	}
	sort.Slice(in, func(i, j int) bool { return lessID(strings.Trim(in[i], "@"), strings.Trim(in[j], "@")) })
	return in, any
}

// countSurnames counts the words of text that are one of the names (also with
// an ending a surname takes in the language: the German genitive or plural s), and
// returns the first one found.
func countSurnames(text string, names map[string]bool) (int, string) {
	n, first := 0, ""
	for _, w := range words(text) {
		s, ok := w, names[w]
		if !ok {
			s, ok = lang.nameStem(w, names)
		}
		if ok {
			n++
			if first == "" {
				first = s
			}
		}
	}
	return n, first
}

// foreignText is text without IDs that is more about families outside the
// circle than about the circle's own.
func (m stoffMatcher) foreignText(text string) bool {
	own, _ := countSurnames(text, m.surnames)
	other, _ := countSurnames(text, m.foreign)
	return other > own
}

// byName tries rule 2 on a unit without IDs.
func (m stoffMatcher) byName(text, headings string, jobs bool) string {
	if m.foreignText(text) {
		return ""
	}
	if _, s := countSurnames(text, m.surnames); s != "" {
		return tx("reason.name", "word", s)
	}
	for _, w := range words(text) {
		if m.places[w] {
			return tx("reason.place", "word", w)
		}
	}
	if jobs {
		for _, w := range words(headings) {
			for _, j := range m.jobs {
				short, long := w, j
				if len(short) > len(long) {
					short, long = long, short
				}
				if len([]rune(short)) >= 6 && strings.Contains(long, short) {
					return tx("reason.job", "word", j)
				}
			}
		}
	}
	return ""
}

func (m stoffMatcher) decide(idText, text, headings string, jobs bool) (reason string, persons []string, ok bool) {
	in, any := m.ids(idText)
	if any {
		if len(in) == 0 {
			return "", nil, false
		}
		return tx("reason.people"), in, true
	}
	if r := m.byName(text, headings, jobs); r != "" {
		return r, nil, true
	}
	return "", nil, false
}

func trimBlank(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// blocks splits a body into paragraphs, list items and table rows; blank lines
// are blocks of their own so the layout survives.
func blocks(lines []string) [][]string {
	var out [][]string
	var cur []string
	flush := func() {
		if cur != nil {
			out = append(out, cur)
			cur = nil
		}
	}
	itemStart := regexp.MustCompile(`^(- |\* |\d+\. |\|)`)
	fence := false
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			if !fence {
				flush()
			}
			fence = !fence
			cur = append(cur, l)
			continue
		}
		switch {
		case fence:
			cur = append(cur, l)
		case strings.TrimSpace(l) == "":
			flush()
			out = append(out, []string{""})
		case itemStart.MatchString(l):
			flush()
			cur = []string{l}
		default:
			cur = append(cur, l)
		}
	}
	flush()
	return out
}

// filterBlocks drops the paragraphs that name only people outside the circle,
// by ID or, without IDs, mostly by the names of other families.
func (m stoffMatcher) filterBlocks(lines []string) ([]string, int) {
	var out []string
	dropped := 0
	blank := false
	for _, b := range blocks(lines) {
		text := strings.Join(b, "\n")
		if strings.TrimSpace(text) == "" {
			if !blank && len(out) > 0 {
				out = append(out, "")
			}
			blank = true
			continue
		}
		if in, any := m.ids(text); (any && len(in) == 0) || (!any && m.foreignText(text)) {
			dropped++
			continue
		}
		out = append(out, b...)
		blank = false
	}
	return out, dropped
}

func markSuperseded(u *StoffUnit, title string) {
	var notes []string
	if holdsWord(title, "chain.dropped", "(") {
		notes = append(notes, tx("stoff.dropped"))
		u.body = append([]string{"> " + tx("stoff.dropped_warning"), ""}, u.body...)
	}
	if holdsWord(strings.Join(u.body, "\n"), "mark.superseded", "") {
		notes = append(notes, tx("stoff.superseded"))
		u.body = append([]string{"> " + tx("stoff.superseded_warning"), ""}, u.body...)
	}
	if u.Note != "" {
		notes = append([]string{u.Note}, notes...)
	}
	u.Note = strings.Join(notes, "; ")
}

func notesUnits(text string, m stoffMatcher, as string) []StoffUnit {
	var out []StoffUnit
	for i, s := range group(mdSections(text), 2) {
		u := StoffUnit{Anchor: fmt.Sprintf("N%d", i+1), Origin: as + " › " + s.title}
		body := trimBlank(s.lines)
		if rulesTitle.MatchString(s.title) {
			u.Reason = tx("reason.rules")
			u.body = body
		} else {
			reason, persons, ok := m.decide(s.head+"\n"+strings.Join(body, "\n"), strings.Join(body, "\n"), s.title, false)
			if !ok {
				continue
			}
			u.Reason, u.Persons = reason, persons
			kept, dropped := m.filterBlocks(body)
			u.body = trimBlank(kept)
			if dropped > 0 {
				u.body = append(u.body, "", "*("+tx("stoff.left_out", "n", strconv.Itoa(dropped))+")*")
			}
		}
		markSuperseded(&u, s.title)
		out = append(out, u)
	}
	return out
}

func chainUnits(text string, m stoffMatcher, as string) []StoffUnit {
	var out []StoffUnit
	included := map[string]bool{}
	secs := mdSections(text)
	for _, s := range group(secs, 2) {
		k := chainTitle.FindStringSubmatch(s.title)
		if k == nil {
			continue
		}
		body := trimBlank(s.lines)
		all := strings.Join(body, "\n")
		idText := s.title + "\n" + all
		for _, l := range body {
			if _, people := cutLabel(l, "chain.people"); people {
				idText = l
				break
			}
		}
		reason, persons, ok := m.decide(idText, s.title+"\n"+all, s.title, false)
		if !ok {
			continue
		}
		u := StoffUnit{Anchor: "K" + k[1], Origin: as + " › " + s.title, Reason: reason, Persons: persons, body: body}
		for _, l := range body {
			if st, ok := cutLabel(l, "chain.status"); ok {
				if f := strings.Fields(st); len(f) > 0 {
					u.Note = tx("stoff.status", "status", strings.Trim(f[0], ",;·"))
				}
				break
			}
		}
		included[k[1]] = true
		markSuperseded(&u, s.title)
		out = append(out, u)
	}
	// the open questions of the included chains
	for _, s := range group(secs, 1) {
		if !isWord("chain.open", s.title) {
			continue
		}
		var rows []string
		header := 0
		for _, l := range trimBlank(s.lines) {
			if !strings.HasPrefix(l, "|") {
				continue
			}
			if header < 2 {
				rows = append(rows, l)
				header++
				continue
			}
			for _, r := range chainRef.FindAllStringSubmatch(l, -1) {
				if included[r[1]] {
					rows = append(rows, l)
					break
				}
			}
		}
		if len(rows) > 2 {
			u := StoffUnit{Anchor: "KO", Origin: as + " › " + s.title, Reason: tx("reason.open_chains"), body: rows}
			markSuperseded(&u, s.title)
			out = append(out, u)
		}
	}
	return out
}

func contradictionUnits(text string, m stoffMatcher, as string) []StoffUnit {
	var out []StoffUnit
	used := map[string]bool{}
	for i, s := range group(mdSections(text), 2) {
		body := trimBlank(s.lines)
		all := strings.Join(body, "\n")
		reason, persons, ok := m.decide(s.title+"\n"+all, s.title+"\n"+all, s.title, false)
		if !ok {
			continue
		}
		// a contradiction keeps its number; one without a number gets WX and its position
		anchor := fmt.Sprintf("WX%d", i+1)
		if n := numTitle.FindStringSubmatch(s.title); n != nil && !used["W"+n[1]] {
			anchor = "W" + n[1]
		}
		used[anchor] = true
		u := StoffUnit{Anchor: anchor, Origin: as + " › " + s.title, Reason: reason, Persons: persons, body: body}
		markSuperseded(&u, s.title)
		out = append(out, u)
	}
	return out
}

func timeUnits(text string, m stoffMatcher, as string) []StoffUnit {
	var out []StoffUnit
	parent := ""
	n := 0
	for _, s := range mdSections(text) {
		switch s.level {
		case 2:
			parent = s.title
			continue
		case 3:
		default:
			continue
		}
		n++
		body := trimBlank(s.lines)
		all := strings.Join(body, "\n")
		reason, persons, ok := m.decide(s.title+"\n"+all, s.title+"\n"+all, parent+" "+s.title, true)
		if !ok {
			continue
		}
		u := StoffUnit{Anchor: "Z" + strconv.Itoa(n), Origin: as + " › " + parent + " › " + s.title,
			Reason: reason, Persons: persons, body: body}
		markSuperseded(&u, s.title)
		out = append(out, u)
	}
	return out
}

// stoffMarkdown builds stoff.md and its units with their line numbers.
func stoffMarkdown(title string, files []StoffFile, m stoffMatcher) (string, []StoffUnit, error) {
	var units []StoffUnit
	for _, f := range files {
		// (a file is known by its name, the one of today or the one it had: names.mk; what stoff.md
		// says of a section's origin names the file as the folder has it)
		as := filepath.Base(f.Name)
		switch nameNow(f.Name) {
		case "RAW-MATERIAL.md":
			units = append(units, notesUnits(f.Text, m, as)...)
		case "PROOF-CHAINS.md":
			units = append(units, chainUnits(f.Text, m, as)...)
		case "CONTRADICTIONS.md":
			units = append(units, contradictionUnits(f.Text, m, as)...)
		case "TIME-PICTURES.md":
			units = append(units, timeUnits(f.Text, m, as)...)
		default:
			return "", nil, fmt.Errorf("unknown narrative file %s (expected RAW-MATERIAL.md, PROOF-CHAINS.md, CONTRADICTIONS.md, TIME-PICTURES.md)", f.Name)
		}
	}

	head := []string{"# " + tx("stoff.title") + ": " + title, ""}
	head = append(head, strings.Split(tx("stoff.intro"), "\n")...)
	head = append(head, "",
		"| "+strings.Join([]string{tx("stoff.anchor"), tx("stoff.origin"), tx("stoff.reason"), tx("stoff.persons"), tx("stoff.note"), tx("stoff.words"), tx("stoff.lines")}, " | ")+" |",
		"|---|---|---|---|---|---|---|")
	seen := map[string]string{}
	for _, u := range units {
		if other, dup := seen[u.Anchor]; dup {
			return "", nil, fmt.Errorf("anchor %s twice: %s and %s", u.Anchor, other, u.Origin)
		}
		seen[u.Anchor] = u.Origin
	}
	var body []string
	for i := range units {
		u := &units[i]
		u.Words = len(strings.Fields(strings.Join(u.body, " ")))
		u.From = len(body) + 1 // relative for now
		body = append(body, "## ["+u.Anchor+"] "+u.Origin, "")
		body = append(body, u.body...)
		u.To = len(body)
		body = append(body, "")
	}
	offset := len(head) + len(units) + 2 // table rows, a blank line and "---"
	var b strings.Builder
	for _, l := range head {
		b.WriteString(l + "\n")
	}
	for i := range units {
		u := &units[i]
		u.From += offset
		u.To += offset
		persons := u.Persons
		if len(persons) > 10 {
			persons = append(append([]string(nil), persons[:10]...), fmt.Sprintf("+%d", len(u.Persons)-10))
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %d | %d–%d |\n", u.Anchor, cell(u.Origin), cell(u.Reason),
			strings.Join(persons, " "), cell(u.Note), u.Words, u.From, u.To)
	}
	b.WriteString("\n---\n")
	for _, l := range body {
		b.WriteString(l + "\n")
	}
	return b.String(), units, nil
}

func cell(s string) string { return strings.ReplaceAll(s, "|", "/") }
