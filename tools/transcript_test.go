package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func heard(pairs ...any) []HeardWord {
	var out []HeardWord
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, HeardWord{Word: pairs[i].(string), P: pairs[i+1].(float64)})
	}
	return out
}

func onePass(name string, words ...HeardWord) Hearing {
	return Hearing{Name: name, Segments: []HeardSegment{{Start: 0, End: 5.7, Words: words}}}
}

func TestTranscriptMarksAWordTheModelIsUnsureOf(t *testing.T) {
	tr := &Transcript{File: "voice-2.m4a", Seconds: 8.8, Language: "es", Model: "large-v3", Date: "2026-12-30",
		Passes: []Hearing{onePass("plain", heard("Soy", 0.24, "mi", 0.98, "abuelo.", 1.0, "sí,", 0.7, "estuvo,", 0.64)...)}}
	got := renderTranscript(tr, 0.7)
	// the mark stands before the punctuation, and the threshold itself is sure enough
	if want := "[   0.0-   5.7] Soy [?] mi abuelo. sí, estuvo [?],\n"; !strings.HasSuffix(got, want) {
		t.Errorf("the line of the segment:\n%s\nwant it to end with\n%s", got, want)
	}
	head := strings.SplitN(got, "\n\n", 2)[0]
	for _, want := range []string{"voice-2.m4a", "9 s", "es", "large-v3", "2026-12-30", "ungeprüft", "voice-2.m4a.checked.txt", "[?]", "0.7"} {
		if !strings.Contains(head, want) {
			t.Errorf("the head lacks %q:\n%s", want, head)
		}
	}
	if strings.Contains(head, "|") {
		t.Errorf("heard once, the head explains no second reading:\n%s", head)
	}
}

// The audio is heard more than once (as it is, and with the noise taken out). Where the hearings
// differ the family sees both readings; the one the model was surer of overall comes first.
func TestTranscriptShowsWhereTwoHearingsDiffer(t *testing.T) {
	plain := onePass("plain", heard("Nació", 0.9, "cuando", 0.9, "estuvo", 0.8, "Vicente,", 0.9, "en", 0.9, "Madrid.", 0.9)...)
	clean := onePass("clean", heard("Nació", 0.95, "cuando", 0.95, "tuvo", 0.9, "a", 0.9, "Vicente,", 0.95, "en", 0.95, "la", 0.9, "Madrid.", 0.95)...)
	tr := &Transcript{File: "v.m4a", Seconds: 6, Language: "es", Model: "large-v3", Date: "2026-12-30", Passes: []Hearing{plain, clean}}
	got := renderTranscript(tr, 0.7)
	// clean is the surer hearing: its words are the text, the other's stand as the second reading
	if want := "Nació cuando [? tuvo a | estuvo] Vicente, en [? la | –] Madrid.\n"; !strings.HasSuffix(got, want) {
		t.Errorf("got\n%s\nwant it to end with\n%s", got, want)
	}
	head := strings.SplitN(got, "\n\n", 2)[0]
	if !strings.Contains(head, "[? a | b]") || !strings.Contains(head, "clean, plain") {
		t.Errorf("the head does not explain the second reading and name the hearings, the surer first:\n%s", head)
	}
	// only spelling apart (a capital, a comma) is no difference
	same := onePass("clean", heard("nació", 0.95, "cuando,", 0.95, "estuvo", 0.9, "Vicente", 0.95, "en", 0.95, "Madrid", 0.95)...)
	tr.Passes = []Hearing{plain, same}
	if got := renderTranscript(tr, 0.7); strings.Contains(strings.SplitN(got, "\n\n", 2)[1], "[?") {
		t.Errorf("two hearings that differ in a capital and a comma agree:\n%s", got)
	}
	// a word only the other hearing has, before the first word and after the last
	more := onePass("plain", heard("Pues", 0.5, "nació", 0.5, "cuando", 0.5, "tuvo", 0.5, "a", 0.5, "Vicente", 0.5, "en", 0.5, "la", 0.5, "Madrid", 0.5, "creo", 0.5)...)
	tr.Passes = []Hearing{clean, more}
	if got, want := renderTranscript(tr, 0.4), "[? – | Pues] Nació cuando tuvo a Vicente, en la Madrid. [? – | creo]\n"; !strings.HasSuffix(got, want) {
		t.Errorf("got\n%s\nwant it to end with\n%s", got, want)
	}
}

func TestTranscriptKeepsTheSegmentsOfTheSurerHearing(t *testing.T) {
	a := Hearing{Name: "plain", Segments: []HeardSegment{
		{Start: 0, End: 2, Words: heard("Uno", 0.9, "dos.", 0.9)}, {Start: 2.5, End: 4, Words: heard("Tres", 0.9, "cuatro.", 0.9)}}}
	b := onePass("clean", heard("Uno", 0.8, "dos", 0.8, "tres", 0.8, "cinco", 0.8)...)
	got := renderTranscript(&Transcript{File: "v.m4a", Passes: []Hearing{a, b}}, 0.7)
	if want := "[   0.0-   2.0] Uno dos.\n[   2.5-   4.0] Tres [? cuatro | cinco].\n"; !strings.HasSuffix(got, want) {
		t.Errorf("got\n%s\nwant it to end with\n%s", got, want)
	}
}

func TestTranscriptReadsWhatTheContainerWrote(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.json")
	src := `{"file":"v.m4a","seconds":8.8,"language":"es","model":"large-v3","date":"2026-12-30",
		"passes":[{"name":"plain","segments":[{"start":0,"end":5.7,"words":[{"word":"Soy","p":0.24},{"word":"yo.","p":0.9}]}]}]}`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	tr, err := readTranscript(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := renderTranscript(tr, 0.7); !strings.HasSuffix(got, "] Soy [?] yo.\n") {
		t.Errorf("got\n%s", got)
	}
	if err := os.WriteFile(path, []byte(`{"file":"v.m4a","passes":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readTranscript(path); err == nil || !strings.Contains(err.Error(), "no hearing") {
		t.Errorf("a file without a hearing must be an error: %v", err)
	}
}

// The names and places of the tree tell the model how they are spelt. The model reads only a
// short list, so what the tree names most often comes first, after what the caller puts first.
func TestVocabularyOfTheTree(t *testing.T) {
	tree, err := Parse(strings.NewReader(`0 HEAD
0 @I1@ INDI
1 NAME Anna Maria* /Neumann/
2 NICK Mia
1 BIRT
2 PLAC Lindenau, Musterkreis, Sachsen, Deutschland
0 @I2@ INDI
1 NAME Karl /Neumann/
1 BIRT
2 PLAC Lindenau, Musterkreis, Sachsen, Deutschland
1 DEAT
2 PLAC Altstadt, Musterkreis, Sachsen, Deutschland
0 @I3@ INDI
1 NAME Anna /Kraus-Lindner/
1 FAMS @F1@
0 @I4@ INDI
1 NAME Goethe /Fremd/
1 NOTE HILFSPERSON: ein berühmter Namensvetter
0 @F1@ FAM
1 WIFE @I3@
1 MARR
2 PLAC Kirche, Altstadt, Musterkreis, Sachsen, Deutschland
0 TRLR
`))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(treeVocabulary(tree, []string{"Vicente", " Lindenau "}), "|")
	// first what the caller named, then by how often the tree has it, then by the alphabet;
	// nothing twice, and nobody who is only in the tree as counter-evidence
	want := "Vicente|Lindenau|Anna|Neumann|Altstadt|Karl|Kirche|Kraus-Lindner|Maria|Mia"
	if got != want {
		t.Errorf("vocabulary:\n got  %s\n want %s", got, want)
	}
}
