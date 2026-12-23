package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const lexToepfer = `---
schluessel: krugtoepfer
begriff: Krugtöpfer
varianten: [Krugtöpfers, Krugtöpferei]
epoche: [kaiserreich]
region: Deutschland
quellen:
  - {titel: "Töpferei", url: "https://de.wikipedia.org/wiki/Töpferei"}
---

Ein Krugtöpfer drehte Krüge aus Ton, meist für die Bauern seines Dorfes. Er bekam dafür einen Teil der Ernte.
`

const lexBüdner = `---
schluessel: buedner
begriff: Büdner
varianten: [Büdener, Büdnern, Büdenern]
epoche: [kaiserreich, weimarer-republik]
quellen:
  - titel: Büdner
    url: https://de.wikipedia.org/wiki/Büdner
geschichten: [die-toepferei]
---

Ein Büdner hatte ein Haus, einen Garten und wenig Land.
`

func parseLex(t *testing.T, file, src string) *LexEntry {
	t.Helper()
	e, fs := ParseLexEntry(file, src)
	if e == nil || len(fs) > 0 {
		t.Fatalf("%s: %v", file, fs)
	}
	return e
}

func TestParseLexEntry(t *testing.T) {
	e := parseLex(t, "buedner.md", lexBüdner)
	if e.Schluessel != "buedner" || e.Begriff != "Büdner" || strings.Join(e.Varianten, ",") != "Büdener,Büdnern,Büdenern" ||
		strings.Join(e.Epoche, ",") != "kaiserreich,weimarer-republik" || len(e.Quellen) != 1 ||
		e.Quellen[0].URL != "https://de.wikipedia.org/wiki/Büdner" || strings.Join(e.Geschichten, ",") != "die-toepferei" {
		t.Errorf("entry = %+v", e)
	}
	if !strings.HasPrefix(e.Body, "Ein Büdner hatte") {
		t.Errorf("body = %q", e.Body)
	}
	for name, src := range map[string]string{
		"key and file": strings.Replace(lexBüdner, "schluessel: buedner", "schluessel: boedner", 1),
		"no begriff":   strings.Replace(lexBüdner, "begriff: Büdner\n", "", 1),
		"no text":      strings.Split(lexBüdner, "---\n\n")[0] + "---\n",
		"bad url":      strings.Replace(lexBüdner, "url: https://de.wikipedia.org/wiki/Büdner", "url: wikipedia", 1),
		"other field":  strings.Replace(lexBüdner, "begriff: Büdner\n", "begriff: Büdner\nbild: x.jpg\n", 1),
	} {
		if _, fs := ParseLexEntry("buedner.md", src); len(fs) == 0 {
			t.Errorf("%s: no finding", name)
		}
	}
}

func lexFindings(t *testing.T, entries ...*LexEntry) string {
	t.Helper()
	w := storyWorld(t)
	g, _ := ParseStory("die-toepferei.md", goodStory)
	return findingsText(w.CheckLexicon(entries, []*Story{g}))
}

func findingsText(fs []Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.String())
	}
	return strings.Join(out, "\n")
}

func TestCheckLexiconIsFine(t *testing.T) {
	// Büdner stands in no story and not in the tree, but names a story: that is enough
	if got := lexFindings(t, parseLex(t, "buedner.md", lexBüdner)); got != "" {
		t.Errorf("findings:\n%s", got)
	}
}

func TestCheckLexiconNeedsSourcesEpochsAndStories(t *testing.T) {
	e := parseLex(t, "buedner.md", lexBüdner)
	e.Quellen = nil
	e.Epoche = []string{"kaiserreich", "wilhelminische-zeit"}
	e.Geschichten = []string{"gibt-es-nicht"}
	got := lexFindings(t, e)
	for _, want := range []string{"quellen is missing", "epoch wilhelminische-zeit is not in epochen.tsv", "story gibt-es-nicht does not exist"} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q:\n%s", want, got)
		}
	}
}

func TestCheckLexiconTermsAreUnique(t *testing.T) {
	a := parseLex(t, "buedner.md", lexBüdner)
	b := parseLex(t, "buedner.md", lexBüdner)
	b.File, b.Schluessel, b.Begriff, b.Varianten = "boedner.md", "boedner", "Bödner", []string{"Büdnern"}
	got := lexFindings(t, a, b)
	if !strings.Contains(got, "\"Büdnern\" is already in buedner") {
		t.Errorf("a variant in two entries is not reported:\n%s", got)
	}
	c := parseLex(t, "buedner.md", lexBüdner)
	c.Varianten = []string{"Büdner"}
	if got := lexFindings(t, c); !strings.Contains(got, "\"Büdner\" is already in buedner") {
		t.Errorf("a variant equal to the term is not reported:\n%s", got)
	}
}

func TestCheckLexiconWarnsAboutTermsNobodyUses(t *testing.T) {
	e := parseLex(t, "buedner.md", lexBüdner)
	e.Geschichten = nil
	if got := lexFindings(t, e); !strings.Contains(got, "WARNING buedner.md: \"Büdner\" is in no story and not in the tree") {
		t.Errorf("unused term not reported:\n%s", got)
	}
	// Töpfer is an occupation in the tree
	m := parseLex(t, "toepfer.md", strings.NewReplacer("krugtoepfer", "toepfer", "Krugtöpfer", "Töpfer", "Krugtöpfers, Krugtöpferei", "Töpfers").Replace(lexToepfer))
	if got := lexFindings(t, m); got != "" {
		t.Errorf("a term of the tree is used:\n%s", got)
	}
}

func TestCheckLexiconWarnsAboutLongTexts(t *testing.T) {
	e := parseLex(t, "buedner.md", lexBüdner)
	e.Body = "Eins. Zwei. Drei. Vier. Fünf."
	if got := lexFindings(t, e); !strings.Contains(got, "5 sentences: at most four") {
		t.Errorf("long text not reported:\n%s", got)
	}
}

func testTerms(t *testing.T) []*LexEntry {
	return []*LexEntry{parseLex(t, "krugtoepfer.md", lexToepfer), parseLex(t, "buedner.md", lexBüdner)}
}

func TestLinkTermsFirstOccurrenceOnly(t *testing.T) {
	body := "Der Krugtöpfer war kein Büdner. Später wurde der Büdener wieder Krugtöpfer.\n\nNoch ein Büdner."
	got, keys := linkTerms(body, testTerms(t), nil)
	want := "Der [Krugtöpfer](L:krugtoepfer) war kein [Büdner](L:buedner). Später wurde der Büdener wieder Krugtöpfer.\n\nNoch ein Büdner."
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if strings.Join(keys, ",") != "krugtoepfer,buedner" {
		t.Errorf("keys = %v", keys)
	}
}

func TestLinkTermsWordsAndEndings(t *testing.T) {
	for body, want := range map[string]string{
		"Die Büdnern des Dorfes.":      "Die [Büdnern](L:buedner) des Dorfes.",
		"Die Büdnerhäuser standen.":    "Die Büdnerhäuser standen.", // no word boundary
		"Des Krugtöpfers Sohn.":        "Des [Krugtöpfers](L:krugtoepfer) Sohn.",
		"Die Krugtöpfern gehörte nie.": "Die [Krugtöpfern](L:krugtoepfer) gehörte nie.",
		"Ein buedner ist kein Wort.":   "Ein buedner ist kein Wort.", // nouns as written
	} {
		if got, _ := linkTerms(body, testTerms(t), nil); got != want {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	}
}

func TestLinkTermsLeavesQuotesLinksPicturesAndNames(t *testing.T) {
	body := "„Der Büdner kam“, schrieb er. [Der Büdner](G:die-toepferei) blieb.\n\n" +
		"![Ein Büdner vor dem Haus.](bilder/buedner.jpg)\n\n> Ein Büdner im Brief.\n\nKarl Büdner, der Töpfer, und ein Büdner."
	got, _ := linkTerms(body, testTerms(t), &names{surnames: map[string]bool{"buedner": true}, given: map[string]bool{"karl": true}})
	want := "„Der Büdner kam“, schrieb er. [Der Büdner](G:die-toepferei) blieb.\n\n" +
		"![Ein Büdner vor dem Haus.](bilder/buedner.jpg)\n\n> Ein Büdner im Brief.\n\nKarl Büdner, der Töpfer, und ein [Büdner](L:buedner)."
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	// at the start of a sentence a surname-like word is the term
	got, _ = linkTerms("Es war still. Büdner war er nie.", testTerms(t), &names{surnames: map[string]bool{"buedner": true}, given: map[string]bool{"karl": true}})
	if got != "Es war still. [Büdner](L:buedner) war er nie." {
		t.Errorf("got %q", got)
	}
}

func TestRenderMarkdownMakesLexiconLinks(t *testing.T) {
	got := renderMarkdown("Ein [Büdner](L:buedner) und [die Töpferei](G:die-toepferei).")
	if !strings.Contains(got, `<a href="L:buedner">Büdner</a>`) || !strings.Contains(got, `<a href="G:die-toepferei">die Töpferei</a>`) {
		t.Errorf("html = %s", got)
	}
}

func TestWriteStoriesWritesTheLexicon(t *testing.T) {
	w := storyWorld(t)
	src := strings.Replace(goodStory, "gaben viele auf.", "gaben viele Krugtöpfer auf.", 1)
	s, fs := ParseStory("die-toepferei.md", src)
	if s == nil {
		t.Fatal(fs)
	}
	out := t.TempDir()
	if err := w.WriteStories([]*Story{s}, testTerms(t), out); err != nil {
		t.Fatal(err)
	}
	html, _ := os.ReadFile(filepath.Join(out, "texte", "die-toepferei.html"))
	if !strings.Contains(string(html), `<a href="L:krugtoepfer">Krugtöpfer</a>`) {
		t.Errorf("the first Krugtöpfer is linked, html:\n%s", html)
	}
	b, err := os.ReadFile(filepath.Join(out, "lexikon.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lex []struct {
		Schluessel, Begriff, Text, Region string
		Varianten, Epoche, Geschichten    []string
		Quellen                           []GeneralSource
	}
	if err := json.Unmarshal(b, &lex); err != nil {
		t.Fatal(err)
	}
	if len(lex) != 2 {
		t.Fatalf("lexikon.json = %s", b)
	}
	m, k := lex[0], lex[1]
	if m.Schluessel != "krugtoepfer" || m.Begriff != "Krugtöpfer" || m.Region != "Deutschland" ||
		!strings.HasPrefix(m.Text, "<p>Ein Krugtöpfer drehte") || strings.Join(m.Geschichten, ",") != "die-toepferei" ||
		strings.Join(m.Epoche, ",") != "kaiserreich" || len(m.Quellen) != 1 {
		t.Errorf("krugtoepfer = %+v", m)
	}
	if strings.Join(k.Geschichten, ",") != "die-toepferei" || k.Varianten == nil {
		t.Errorf("buedner = %+v (geschichten from its head)", k)
	}
}

func TestSentencesSkipOrdinalNumbers(t *testing.T) {
	if n := sentences("Am 1. Oktober 1874 und im 19. Jahrhundert kam es so. Dann ging es weiter!"); n != 2 {
		t.Errorf("sentences = %d, want 2", n)
	}
}
