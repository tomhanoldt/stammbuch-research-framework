package main

// The lexicon (lexikon/<schluessel>.md): words of the stories and the tree a
// young reader does not know - Büdner, Zehnt, Fronarbeit - each with one
// to four sentences and the general sources they rest on. A head names the
// word, its other forms, the epochs (keys of epochen.tsv) and the region:
//
//	---
//	schluessel: buedner
//	begriff: Büdner
//	varianten: [Büdener, Büdnern]
//	epoche: [koenigreich-preussen]
//	region: Mecklenburg und Brandenburg
//	quellen:
//	  - {titel: "Büdner", url: "https://de.wikipedia.org/wiki/Büdner"}
//	geschichten: [die-toepferei]          # optional: stories that need it without naming it
//	---
//
//	Ein Büdner hatte ein Haus, einen Garten und wenig Land.
//
// For webtrees every story links the first place it uses a word, as
// <a href="L:<schluessel>">, never inside a quotation, a link, a picture or a
// name; build/geschichten/lexikon.json holds the entries.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	lexLinkPrefix   = "L:"
	maxLexSentences = 4
)

var (
	lexKeys     = []string{"schluessel", "begriff", "varianten", "epoche", "region", "quellen", "geschichten"}
	lexRequired = []string{"schluessel", "begriff", "quellen"}
	// a sentence ends with . ! or ?, but not the dot of an ordinal number (1. Oktober)
	sentenceEnd = regexp.MustCompile(`(^|[^0-9])[.!?](\s|$)`)
)

// LexEntry is one file of lexikon/.
type LexEntry struct {
	File        string
	Schluessel  string
	Begriff     string
	Varianten   []string
	Epoche      []string // keys of epochen.tsv
	Region      string
	Quellen     []GeneralSource
	Geschichten []string
	Body        string
}

// forms are the word and its variants, as written.
func (e *LexEntry) forms() []string { return append([]string{e.Begriff}, e.Varianten...) }

// ParseLexEntry reads one lexicon file. The entry is nil only when the head
// cannot be read at all.
func ParseLexEntry(file, src string) (*LexEntry, []Finding) {
	d := &headDecoder{file: file}
	head, body, bodyLine, err := parseFrontmatter(src)
	if err != nil {
		d.bad(0, "%v", err)
		return nil, d.fs
	}
	m := head.Map
	for _, k := range head.Keys {
		if !contains(lexKeys, k) {
			d.bad(m[k].Line, "unknown field %s (allowed: %s)", k, strings.Join(lexKeys, ", "))
		}
	}
	for _, k := range lexRequired {
		if n := m[k]; n == nil || (n.Kind == yScalar && n.Str == "") || (n.Kind == yList && len(n.List) == 0) {
			d.bad(0, "%s is missing", k)
		}
	}
	e := &LexEntry{File: file, Body: strings.TrimSpace(body)}
	e.Schluessel = d.scalar(m["schluessel"], "schluessel")
	if e.Schluessel != "" {
		if !storyKeyRe.MatchString(e.Schluessel) {
			d.bad(0, "schluessel %s: only a-z, 0-9 and hyphens", e.Schluessel)
		}
		if want := strings.TrimSuffix(filepath.Base(file), ".md"); e.Schluessel != want {
			d.bad(0, "schluessel %s does not match the file name %s", e.Schluessel, filepath.Base(file))
		}
	}
	e.Begriff = d.scalar(m["begriff"], "begriff")
	e.Varianten = d.scalars(m["varianten"], "varianten")
	e.Epoche = d.scalars(m["epoche"], "epoche")
	e.Region = d.scalar(m["region"], "region")
	e.Quellen = d.sources(m["quellen"])
	e.Geschichten = d.scalars(m["geschichten"], "geschichten")
	if e.Body == "" {
		d.bad(bodyLine, "the text is missing (one to four sentences)")
	}
	return e, d.fs
}

// sources reads a list quellen of {titel, url}.
func (d *headDecoder) sources(n *yNode) []GeneralSource {
	var out []GeneralSource
	for _, n := range d.list(n, "quellen") {
		qm := d.mapOf(n, "quellen", "titel", "url")
		q := GeneralSource{Titel: d.scalar(qm["titel"], "quellen.titel"), URL: d.scalar(qm["url"], "quellen.url")}
		if q.Titel == "" {
			d.bad(n.Line, "quellen: titel is missing")
		}
		if !strings.HasPrefix(q.URL, "https://") && !strings.HasPrefix(q.URL, "http://") {
			d.bad(n.Line, "quellen: url %q, expected https://…", q.URL)
		}
		out = append(out, q)
	}
	return out
}

// ReadLexicon reads every entry of a directory, in file order; a missing
// directory is an empty lexicon.
func ReadLexicon(dir string) ([]*LexEntry, []Finding, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	var out []*LexEntry
	var fs []Finding
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		e, pf := ParseLexEntry("lexikon/"+filepath.Base(f), string(b))
		fs = append(fs, pf...)
		if e != nil {
			out = append(out, e)
		}
	}
	return out, fs, nil
}

func sentences(text string) int {
	return len(sentenceEnd.FindAllStringIndex(strings.TrimSpace(text), -1))
}

// CheckLexicon holds the entries against the epochs, the stories, the tree and
// each other.
func (w *StoryWorld) CheckLexicon(entries []*LexEntry, stories []*Story) []Finding {
	var fs []Finding
	keys := map[string]bool{}
	for _, s := range stories {
		keys[s.Schluessel] = true
	}
	epochKeys := map[string]bool{}
	for _, e := range w.epochs {
		epochKeys[e.Schluessel] = true
	}
	owner := map[string]string{} // form -> entry key
	var gedText strings.Builder
	for _, n := range w.nodes {
		n.walk(func(x *gedNode) { gedText.WriteString(x.Value + "\n") })
	}
	ged := gedText.String()
	for _, e := range entries {
		add := func(kind, format string, a ...any) {
			fs = append(fs, Finding{File: e.File, Kind: kind, Text: fmt.Sprintf(format, a...)})
		}
		if len(e.Quellen) == 0 {
			add(kindError, "quellen is missing: every explanation needs a general source (titel, url)")
		}
		for _, k := range e.Epoche {
			if !epochKeys[k] {
				add(kindError, "epoch %s is not in epochen.tsv (name the epoch by its schluessel there)", k)
			}
		}
		for _, k := range e.Geschichten {
			if !keys[k] {
				add(kindError, "story %s does not exist", k)
			}
		}
		for _, f := range e.forms() {
			if f == "" {
				continue
			}
			if other, ok := owner[strings.ToLower(f)]; ok {
				add(kindError, "%q is already in %s: every term and every variant only once", f, other)
				continue
			}
			owner[strings.ToLower(f)] = e.Schluessel
		}
		if n := sentences(e.Body); n > maxLexSentences {
			add(kindWarning, "%d sentences: at most four", n)
		}
		used := len(e.Geschichten) > 0
		for _, s := range stories {
			if used {
				break
			}
			if _, linked := linkTerms(s.Body, []*LexEntry{e}, nil); len(linked) > 0 {
				used = true
			}
		}
		for _, f := range e.forms() {
			used = used || (f != "" && len(findTerm(ged, f)) > 0)
		}
		if !used {
			add(kindWarning, "%q is in no story and not in the tree: only terms that occur", e.Begriff)
		}
	}
	return fs
}

// findTerm returns the offsets where a word of the lexicon stands in text as a
// whole word, as written, with or without one of the endings a word may carry in
// the language of the run (German: Büdnern, des Krugtöpfers); end is past the ending.
func findTerm(text, form string) [][2]int {
	var out [][2]int
	for from := 0; ; {
		i := strings.Index(text[from:], form)
		if i < 0 {
			return out
		}
		i += from
		from = i + len(form)
		if before, _ := utf8.DecodeLastRuneInString(text[:i]); i > 0 && unicode.IsLetter(before) {
			continue
		}
		rest := text[i+len(form):]
		best := -1
		for _, end := range lang.endings {
			if !strings.HasPrefix(rest, end) {
				continue
			}
			if after, _ := utf8.DecodeRuneInString(rest[len(end):]); len(rest) == len(end) || !unicode.IsLetter(after) {
				best = max(best, len(end))
			}
		}
		if best >= 0 {
			out = append(out, [2]int{i, i + len(form) + best})
		}
	}
}

// maskForTerms blanks out what a word of the lexicon must not be found in:
// quotations, links with their words, pictures. Offsets stay.
func maskForTerms(body string) string {
	b := []byte(maskQuotes(body))
	for _, m := range anyLinkRe.FindAllStringIndex(body, -1) {
		for i := m[0]; i < m[1]; i++ {
			if b[i] != '\n' {
				b[i] = ' '
			}
		}
	}
	return string(b)
}

// names are the folded surnames and first names of the tree, to tell a word of
// the lexicon from a name.
type names struct{ surnames, given map[string]bool }

// partOfName tells a surname after a first name: in "Karl Büdner" the word is
// a name, not the term.
func (n *names) partOfName(text string, at int, word string) bool {
	if n == nil {
		return false
	}
	if f := foldName(word); !n.surnames[f] {
		if _, ok := lang.nameStem(f, n.surnames); !ok {
			return false
		}
	}
	before := text[:at]
	if !strings.HasSuffix(before, " ") {
		return false
	}
	before = strings.TrimRight(before, " ")
	prev := before[strings.LastIndexAny(before, " \n")+1:]
	return n.given[foldName(prev)]
}

// linkTerms links the first place a story uses each word of the lexicon:
// [Büdnern](L:buedner). It returns the new text and the keys it linked, in
// the order of the entries.
func linkTerms(body string, entries []*LexEntry, nm *names) (string, []string) {
	masked := maskForTerms(body)
	type hit struct {
		from, to int
		key      string
	}
	var hits []hit
	taken := func(from, to int) bool {
		for _, h := range hits {
			if from < h.to && h.from < to {
				return true
			}
		}
		return false
	}
	var keys []string
	for _, e := range entries {
		first := hit{from: -1}
		for _, f := range e.forms() {
			if f == "" {
				continue
			}
			for _, m := range findTerm(masked, f) {
				if taken(m[0], m[1]) || nm.partOfName(body, m[0], body[m[0]:m[1]]) {
					continue
				}
				if first.from < 0 || m[0] < first.from {
					first = hit{m[0], m[1], e.Schluessel}
				}
				break
			}
		}
		if first.from >= 0 {
			hits = append(hits, first)
			keys = append(keys, e.Schluessel)
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].from > hits[j].from })
	for _, h := range hits {
		body = body[:h.from] + "[" + body[h.from:h.to] + "](" + lexLinkPrefix + h.key + ")" + body[h.to:]
	}
	return body, keys
}

// lexEntry is one entry of lexikon.json.
type lexEntry struct {
	Schluessel  string          `json:"schluessel"`
	Begriff     string          `json:"begriff"`
	Varianten   []string        `json:"varianten"`
	Text        string          `json:"text"`
	Epoche      []string        `json:"epoche"`
	Region      string          `json:"region"`
	Quellen     []GeneralSource `json:"quellen"`
	Geschichten []string        `json:"geschichten"`
}

// lexiconJSON lists the entries with the stories that use them: those of the
// head, then those whose text has the word.
func lexiconJSON(entries []*LexEntry, used map[string][]string) []lexEntry {
	out := []lexEntry{}
	for _, e := range entries {
		g := append([]string{}, e.Geschichten...)
		for _, k := range used[e.Schluessel] {
			if !contains(g, k) {
				g = append(g, k)
			}
		}
		out = append(out, lexEntry{Schluessel: e.Schluessel, Begriff: e.Begriff, Varianten: orEmpty(e.Varianten),
			Text: renderMarkdown(e.Body), Epoche: orEmpty(e.Epoche), Region: e.Region, Quellen: e.Quellen, Geschichten: g})
	}
	return out
}
