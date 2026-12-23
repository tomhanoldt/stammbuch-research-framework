package main

import (
	"strings"
	"testing"
)

// Given names: the name someone was called by (the call name) is often not the first of several,
// and a short form may be all a family remembers. The tree says which, and the tools go by it.
// An invented family.
const callNameGed = `0 HEAD
0 @I1@ INDI
1 NAME Johann Friedrich* Wilhelm /Muster/
2 GIVN Johann Friedrich Wilhelm
2 NICK Fritz
1 NAME Johann* Friedrich /Mustermann/
2 TYPE aka
1 SEX M
1 BIRT
2 DATE 1880
0 @I2@ INDI
1 NAME Maria Anna Dolores /Beispiel/
2 _RUFNAME Dolores
2 NICK Lola
2 NICK Loli
1 SEX F
0 @I3@ INDI
1 NAME Karl /Muster/
1 SEX M
0 TRLR
`

func TestParseReadsTheCallNameAndTheShortForms(t *testing.T) {
	tree, err := Parse(strings.NewReader(callNameGed))
	if err != nil {
		t.Fatal(err)
	}
	fritz := tree.People["I1"]
	if fritz.Given != "Johann Friedrich Wilhelm" || fritz.CallName != "Friedrich" || fritz.Name() != "Johann Friedrich Wilhelm Muster" {
		t.Errorf("a star after a given name marks the call name and is no part of the name: %q, call %q, %q", fritz.Given, fritz.CallName, fritz.Name())
	}
	if strings.Join(fritz.ShortForms, ",") != "Fritz" || strings.Join(fritz.AlsoKnown, ",") != "Johann Friedrich Mustermann" {
		t.Errorf("short forms %v, also known %v", fritz.ShortForms, fritz.AlsoKnown)
	}
	pepa := tree.People["I2"]
	if pepa.Given != "Maria Anna Dolores" || pepa.CallName != "Dolores" || strings.Join(pepa.ShortForms, ",") != "Lola,Loli" {
		t.Errorf("the call name as a tag of its own: %q, call %q, short %v", pepa.Given, pepa.CallName, pepa.ShortForms)
	}
	if karl := tree.People["I3"]; karl.CallName != "" || len(karl.ShortForms) != 0 {
		t.Errorf("one given name needs no mark: %+v", karl)
	}
}

func TestCalledIsWhatAStoryWouldCallSomeone(t *testing.T) {
	tree, _ := Parse(strings.NewReader(callNameGed))
	for id, want := range map[string]string{"I1": "Friedrich", "I2": "Dolores", "I3": "Karl"} {
		if got := tree.People[id].Called(); got != want {
			t.Errorf("%s is called %q, want %q", id, got, want)
		}
	}
	if got := strings.Join(tree.People["I2"].givenNames(), ","); got != "Maria,Anna,Dolores,Lola,Loli" {
		t.Errorf("every given name and short form: %s", got)
	}
}

func TestMarkCallUnderlinesTheCallNameOnPaper(t *testing.T) {
	for _, c := range []struct{ name, call, want string }{
		{"Johann Friedrich Wilhelm Muster", "Friedrich", `Johann <u class="call">Friedrich</u> Wilhelm Muster`},
		{"Karl Muster", "", "Karl Muster"},
		{"Friedrich Muster", "Friedrich", "Friedrich Muster"},
		{"Anna <b> Muster", "Anna", "Anna &lt;b&gt; Muster"},
		{"Maria Anna Beispiel", "Anna", `Maria <u class="call">Anna</u> Beispiel`},
		{"Marianna Anna Beispiel", "Anna", `Marianna <u class="call">Anna</u> Beispiel`},
	} {
		if got := string(markCall(c.name, c.call)); got != c.want {
			t.Errorf("markCall(%q, %q) = %q, want %q", c.name, c.call, got, c.want)
		}
	}
}

// a story about Karl (I2 of the story fixture) that never says his name
func TestCheckWarnsWhenAStoryNeverNamesWhomItIsAbout(t *testing.T) {
	w := storyWorld(t)
	if _, fs := checkOne(t, w, goodStory); strings.Contains(findingTexts(fs, kindWarning), "given name") {
		t.Fatalf("the good story names Otto and Karl: %v", fs)
	}
	nameless := strings.NewReplacer("Sein Sohn Karl kam", "Sein Sohn Charly kam", "1985 heiratete Karl Berta", "1985 heiratete er Berta", "Karl Neumann wird", "Charly wird").Replace(goodStory)
	_, fs := checkOne(t, w, nameless)
	got := findingTexts(fs, kindWarning)
	if !strings.Contains(got, "given name: the text never names @I2@ (Karl Neumann)") || !strings.Contains(got, "2 NICK") {
		t.Errorf("no warning for Karl:\n%v", fs)
	}
	if strings.Contains(got, "@I4@") || strings.Contains(got, "@I3@") {
		t.Errorf("Otto is named, and Berta is only beside them:\n%s", got)
	}
	if findingTexts(fs, kindError) != "" {
		t.Errorf("a missing name is no error: %v", fs)
	}
}

func TestCheckKnowsAPersonByCallNameAndShortForm(t *testing.T) {
	w := storyWorld(t)
	w.tree.People["I2"].ShortForms = []string{"Charly"}
	nameless := strings.NewReplacer("Sein Sohn Karl kam", "Sein Sohn Charly kam", "1985 heiratete Karl Berta", "1985 heiratete er Berta").Replace(goodStory)
	if _, fs := checkOne(t, w, nameless); strings.Contains(findingTexts(fs, kindWarning), "given name") {
		t.Errorf("Charly is a short form the tree knows: %v", fs)
	}
	genitive := strings.NewReplacer("Sein Sohn Karl kam", "Ottos Sohn kam", "1985 heiratete Karl Berta", "1985 war Karls Hochzeit mit Berta").Replace(goodStory)
	if _, fs := checkOne(t, w, genitive); strings.Contains(findingTexts(fs, kindWarning), "given name") {
		t.Errorf("Karls and Ottos are their names with an ending: %v", fs)
	}
}

func TestMaterialTellsTheWriterWhatSomeoneWasCalled(t *testing.T) {
	tree, _ := Parse(strings.NewReader(callNameGed))
	lines := nameLines(tree.People["I1"])
	for _, want := range []string{"- Rufname: Friedrich", "- Kurzform: Fritz"} {
		if !strings.Contains(lines, want) {
			t.Errorf("no %q in:\n%s", want, lines)
		}
	}
	if got := nameLines(tree.People["I3"]); got != "" {
		t.Errorf("nothing to say about one given name: %q", got)
	}
}
