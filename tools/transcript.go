package main

// The family's voice messages (knowledge/EVIDENCE.md, section 4c). A model on this machine hears the
// audio (server/transcribe, in a container without a network) and writes what it heard as JSON: every
// word with how sure the model was of it, once per hearing (the audio as it is, and with the noise
// taken out). This part makes the text the family checks from that: it marks the words the model was
// not sure of and shows both readings where two hearings differ. It also draws the names and places
// of the tree, which tell the model how they are spelt.

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// HeardWord is one word as the model wrote it, with the probability it gave it.
type HeardWord struct {
	Word string  `json:"word"`
	P    float64 `json:"p"`
}

// HeardSegment is a stretch of speech with its seconds from the start of the audio.
type HeardSegment struct {
	Start float64     `json:"start"`
	End   float64     `json:"end"`
	Words []HeardWord `json:"words"`
}

// Hearing is one run of the model over the audio: "plain" as it was recorded, "clean" with the noise
// filtered out.
type Hearing struct {
	Name     string         `json:"name"`
	Segments []HeardSegment `json:"segments"`
}

// Transcript is what the container wrote about one audio.
type Transcript struct {
	File     string    `json:"file"`
	Seconds  float64   `json:"seconds"`
	Language string    `json:"language"`
	Model    string    `json:"model"`
	Date     string    `json:"date"`
	Passes   []Hearing `json:"passes"`
}

func readTranscript(path string) (*Transcript, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var t Transcript
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(t.Passes) == 0 {
		return nil, fmt.Errorf("%s holds no hearing of the audio", path)
	}
	return &t, nil
}

func (h Hearing) words() []HeardWord {
	var out []HeardWord
	for _, s := range h.Segments {
		out = append(out, s.Words...)
	}
	return out
}

// sureness is how sure the model was of a hearing overall: the mean over its words.
func (h Hearing) sureness() float64 {
	words := h.words()
	if len(words) == 0 {
		return 0
	}
	sum := 0.0
	for _, w := range words {
		sum += w.P
	}
	return sum / float64(len(words))
}

// plainWord is a word as two hearings are compared: a capital or a comma is no difference.
func plainWord(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

const closingMarks = ".,;:!?…»”“\"')"

// cutClosing takes the punctuation off the end of a word: a mark stands before it.
func cutClosing(word string) (core, marks string) {
	core = strings.TrimRight(word, closingMarks)
	return core, word[len(core):]
}

// matches pairs the words two hearings have in common, in order (the longest common run of them).
func matches(a, b []string) [][2]int {
	n, m := len(a), len(b)
	l := make([][]int, n+1)
	for i := range l {
		l[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			switch {
			case a[i] == b[j]:
				l[i][j] = l[i+1][j+1] + 1
			case l[i+1][j] >= l[i][j+1]:
				l[i][j] = l[i+1][j]
			default:
				l[i][j] = l[i][j+1]
			}
		}
	}
	var out [][2]int
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case a[i] == b[j]:
			out = append(out, [2]int{i, j})
			i, j = i+1, j+1
		case l[i+1][j] >= l[i][j+1]:
			i++
		default:
			j++
		}
	}
	return out
}

// against is another hearing laid beside the text: which of its words stand where a stretch of the
// text stands.
type against struct {
	words []HeardWord
	pairs [][2]int // (word of the text, word of this hearing) that are the same
}

// stretch is what this hearing has between the text's words from and to (to excluded), with
// whatever it has more at either end.
func (o against) stretch(from, to int) []HeardWord {
	lo, hi := 0, len(o.words)
	for _, p := range o.pairs {
		if p[0] < from {
			lo = p[1] + 1
		}
		if p[0] >= to && p[1] < hi {
			hi = p[1]
		}
	}
	if lo > hi {
		return nil
	}
	return o.words[lo:hi]
}

// differences are the stretches of the text where this hearing has other words, or more, or fewer.
func (o against) differences(n int) [][2]int {
	var out [][2]int
	i, j := 0, 0
	for _, p := range append(o.pairs, [2]int{n, len(o.words)}) {
		if p[0] > i || p[1] > j {
			out = append(out, [2]int{i, p[0]})
		}
		i, j = p[0]+1, p[1]+1
	}
	return out
}

func heardText(words []HeardWord) (text, marks string) {
	if len(words) == 0 {
		return "–", ""
	}
	parts := make([]string, len(words))
	for i, w := range words {
		parts[i] = strings.TrimSpace(w.Word)
	}
	parts[len(parts)-1], marks = cutClosing(parts[len(parts)-1])
	return strings.Join(parts, " "), marks
}

// renderTranscript is the text the family checks: a head that says how it was made and what the
// marks mean, then a line per stretch of speech. The words are those of the hearing the model was
// surest of; "[?]" follows a word below the threshold, and "[? a | b]" stands where another hearing
// has b for a.
func renderTranscript(t *Transcript, threshold float64) string {
	passes := append([]Hearing(nil), t.Passes...)
	sort.SliceStable(passes, func(i, j int) bool { return passes[i].sureness() > passes[j].sureness() })
	base := passes[0]
	text := base.words()
	plain := func(words []HeardWord) []string {
		out := make([]string, len(words))
		for i, w := range words {
			out[i] = plainWord(w.Word)
		}
		return out
	}
	var others []against
	var spans [][2]int
	var names []string
	for _, p := range passes {
		names = append(names, p.Name)
	}
	for _, p := range passes[1:] {
		o := against{words: p.words()}
		o.pairs = matches(plain(text), plain(o.words))
		others = append(others, o)
		spans = append(spans, o.differences(len(text))...)
	}
	// stretches that two hearings read differently and that touch become one
	sort.Slice(spans, func(i, j int) bool {
		if spans[i][0] != spans[j][0] {
			return spans[i][0] < spans[j][0]
		}
		return spans[i][1] < spans[j][1]
	})
	var merged [][2]int
	for _, s := range spans {
		if k := len(merged) - 1; k >= 0 && (s[0] < merged[k][1] || s == merged[k]) {
			merged[k][1] = max(merged[k][1], s[1])
			continue
		}
		merged = append(merged, s)
	}
	// what stands at each word of the text: the word, or the readings of a stretch that begins there
	before := map[int]string{} // the readings of a stretch, by the word it begins at
	skip := map[int]bool{}     // words that stand inside such a stretch
	for _, s := range merged {
		first, marks := heardText(text[s[0]:s[1]])
		readings := []string{first}
		seen := map[string]bool{strings.Join(plain(text[s[0]:s[1]]), " "): true}
		for _, o := range others {
			alt := o.stretch(s[0], s[1])
			if key := strings.Join(plain(alt), " "); !seen[key] {
				seen[key] = true
				reading, _ := heardText(alt)
				readings = append(readings, reading)
			}
		}
		if len(readings) == 1 {
			continue
		}
		before[s[0]] += "[? " + strings.Join(readings, " | ") + "]" + marks + " "
		for i := s[0]; i < s[1]; i++ {
			skip[i] = true
		}
	}

	language := t.Language
	if language == "" {
		language = "?"
	}
	var b strings.Builder
	b.WriteString(tx("transcript.head", "file", t.File, "seconds", strconv.FormatFloat(t.Seconds, 'f', 0, 64),
		"language", language, "model", t.Model, "date", t.Date) + "\n")
	b.WriteString(tx("transcript.family", "checked", t.File+".checked.txt") + "\n")
	b.WriteString(tx("transcript.unsure", "threshold", strconv.FormatFloat(threshold, 'g', -1, 64)) + "\n")
	if len(passes) > 1 {
		b.WriteString(tx("transcript.readings", "count", strconv.Itoa(len(passes)), "passes", strings.Join(names, ", ")) + "\n")
	}
	b.WriteString("\n")
	i := 0
	for k, seg := range base.Segments {
		var line []string
		for _, w := range seg.Words {
			if r := before[i]; r != "" {
				line = append(line, strings.TrimSpace(r))
			}
			if !skip[i] {
				word := strings.TrimSpace(w.Word)
				if w.P < threshold {
					core, marks := cutClosing(word)
					word = core + " [?]" + marks
				}
				line = append(line, word)
			}
			i++
		}
		if k == len(base.Segments)-1 && before[i] != "" {
			line = append(line, strings.TrimSpace(before[i]))
		}
		if len(line) > 0 {
			fmt.Fprintf(&b, "[%6.1f-%6.1f] %s\n", seg.Start, seg.End, strings.Join(line, " "))
		}
	}
	return b.String()
}

// treeVocabulary are the given names, surnames and places of the tree, for the model to know how
// they are spelt: first what the caller names (who speaks, whom they speak of), then what the tree
// has most often. The model reads only the beginning of a long list. People who are in the tree as
// counter-evidence only (a famous namesake) are left out.
func treeVocabulary(t *Tree, first []string) []string {
	count := map[string]int{}
	add := func(s string) {
		if s = strings.TrimSpace(s); len([]rune(s)) >= 3 {
			count[s]++
		}
	}
	place := func(e Event) {
		name, _, _ := strings.Cut(e.Place, ",")
		add(name)
	}
	for _, p := range t.People {
		if p.Helper {
			continue
		}
		for _, n := range p.givenNames() {
			add(n)
		}
		add(p.Surname)
		for _, n := range p.OtherSurnames {
			add(n)
		}
		place(p.Birth)
		place(p.Death)
	}
	for _, f := range t.Families {
		place(f.Marriage)
	}
	var out []string
	for _, s := range first {
		if s = strings.TrimSpace(s); s != "" && !contains(out, s) {
			out = append(out, s)
		}
	}
	var rest []string
	for s := range count {
		if !contains(out, s) {
			rest = append(rest, s)
		}
	}
	sort.Slice(rest, func(i, j int) bool {
		if count[rest[i]] != count[rest[j]] {
			return count[rest[i]] > count[rest[j]]
		}
		return rest[i] < rest[j]
	})
	return append(out, rest...)
}
