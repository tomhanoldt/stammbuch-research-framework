package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An invented family for the stories (no real data, AGENTS.md):
//
//	I4 Otto Neumann == I8 Hilde Sommer            (F2, Heirat 1921)
//	        |
//	I2 Karl Neumann == I3 Berta Kraus            (F1, Heirat 12 JUN 1985)
//	        |                  \ claims I5 Fritz Falsch as father (F9, DISPROVEN)
//	I1 Anna Neumann                               (Geburt 1990, only the family's word)
//
// I6 Hugo Lindner lives in the same village and is in no story. @S2@ is the
// family's word (REFN FAMILIENANGABE), @S3@ the researcher's own (REFN EIGENE-ANGABE),
// @S1@ a church book.
const storyGed = `0 HEAD
0 @I1@ INDI
1 NAME Anna /Neumann/
1 SEX F
1 BIRT
2 DATE 3 MAR 1990
2 PLAC Lindenau, Musterkreis, Sachsen, Deutschland
2 SOUR @S2@
3 QUAY 1
1 FAMC @F1@
0 @I2@ INDI
1 NAME Karl /Neumann/
1 SEX M
1 BIRT
2 DATE ABT 1960
2 SOUR @S1@
3 QUAY 3
1 OCCU Töpfer
2 DATE BET 1985 AND 1987
2 SOUR @S1@
1 FAMC @F2@
1 FAMS @F1@
0 @I3@ INDI
1 NAME Berta /Kraus/
1 NAME Berta /Neumann/
2 TYPE married
1 SEX F
1 DEAT
2 DATE 2001
2 SOUR @S3@
1 FAMC @F9@
2 STAT DISPROVEN
1 FAMS @F1@
0 @I4@ INDI
1 NAME Otto /Neumann/
1 SEX M
1 DEAT
2 DATE BEF 1940
2 SOUR @S1@
1 FAMS @F2@
0 @I5@ INDI
1 NAME Fritz /Falsch/
1 SEX M
1 REFN WIDERLEGT
1 FAMS @F9@
0 @I6@ INDI
1 NAME Hugo /Lindner/
1 SEX M
1 RESI
2 PLAC Altstadt, Musterkreis, Sachsen, Deutschland
0 @I8@ INDI
1 NAME Hilde /Sommer/
1 SEX F
1 FAMS @F2@
0 @F1@ FAM
1 HUSB @I2@
1 WIFE @I3@
1 CHIL @I1@
1 MARR
2 DATE 12 JUN 1985
2 SOUR @S1@
0 @F2@ FAM
1 HUSB @I4@
1 WIFE @I8@
1 CHIL @I2@
1 MARR
2 DATE 1921
2 SOUR @S1@
0 @F9@ FAM
1 HUSB @I5@
1 CHIL @I3@
0 @S1@ SOUR
1 TITL Kirchenbuch Lindenau
0 @S2@ SOUR
1 TITL Angaben von Anna Neumann, 2026
1 AUTH Anna Neumann
1 REFN FAMILIENANGABE
2 TYPE Quellenart
0 @S3@ SOUR
1 TITL Angaben der forschenden Person, 2026
1 AUTH Die forschende Person
1 REFN EIGENE-ANGABE
2 TYPE Quellenart
0 TRLR
`

const storyChains = `# Beweisketten

## K1. Karl ist Ottos Sohn.
Status: BELEG
Personen: Karl @I2@, Otto @I4@
Die Töpferei brannte 1932 ab.
`

const storyZeitbilder = `# Zeitbilder

## Dorf

### Warum die Töpfereien verschwanden
Zwischen 1870 und 1914 gaben Tausende Töpfereien auf.
`

const storyPrompt = `# Geschichten

## Forbidden words

- Texterkennung
- Kette*
- Quelle*
- wir fanden

## Words that are also surnames

- Töpfer
- Sommer

## Narrative words

- erzähl*
- erinner*
- in der Familie
`

var storyPlaces = []PlaceFeature{
	{ID: "lindenau", Name: "Lindenau (Musterkreis)", Today: "Lindenau, Musterkreis", Lat: 51.4, Lon: 11.4},
	{ID: "bahnhof", Name: "Bahnhof Brückstadt", Today: "Brückstadt, Bahnhof", Status: "NEBENWEG", Lat: 52, Lon: 12,
		Land: "Deutschland", Region: "Sachsen-Anhalt"},
	{ID: "lindenau_kirche", Name: "Kirche Lindenau (Musterkreis)", Today: "Kirche, Dorfstraße, Lindenau", Lat: 51.41, Lon: 11.41},
	{ID: "lindenau_kapelle", Name: "Kapelle Lindenau (Tochterkirche von Altstadt)", Lat: 51.42, Lon: 11.42},
	{ID: "irgendwo", Name: "Irgendwo", Lat: 50, Lon: 10},
}

// a good story: every year and every name hangs on an anchor
const goodStory = `---
schluessel: die-toepferei
titel: Die Töpferei
untertitel: Ein Töpfer und sein Vater
art: muster
warum: [MUSTER, WENDE]
grundlage: belegt
erinnert_von: []
personen:
  - {id: "@I2@", rolle: haupt}
  - {id: "@I4@", rolle: haupt}
  - {id: "@I3@", rolle: neben}
kanten: ["@I4@>@I2@", "@I2@=@I3@"]
linien: [Neumann]
orte:
  - {ort: lindenau, jahr: 1985, text: "Karl übernimmt die Töpferei."}
zeit: {von: 1921, bis: 1987}
epochen: [Weimarer Republik]
belege: [K1, "@S1@"]
zeitbilder: [Warum die Töpfereien verschwanden]
bilder:
  - datei: fotos/toepferei-1985.jpg
    text: Die Töpferei 1985.
gewicht: 2
kurz: Karl Neumann wird Töpfer wie sein Vater Otto.
stand: {ged: alt, geprueft: 2026-12-22}
status: fertig
---

Otto Neumann heiratete 1921. Die Töpferei brannte 1932 ab, und zwischen 1870 und 1914
gaben viele auf. Sein Sohn Karl kam um 1960 zur Welt, und „du sollst Töpfer werden“,
soll Otto gesagt haben.

![Die Töpferei 1985.](bilder/toepferei-1985.jpg)

1985 heiratete Karl Berta Kraus, und die Neumanns blieben Töpfer.
`

func storyWorld(t *testing.T) *StoryWorld {
	t.Helper()
	dir := t.TempDir()
	urk := filepath.Join(dir, "urkunden")
	if err := os.MkdirAll(filepath.Join(urk, "fotos"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(urk, "fotos", "toepferei-1985.jpg"), []byte("bild"), 0o644); err != nil {
		t.Fatal(err)
	}
	w, err := NewStoryWorld(StoryInputs{GED: storyGed, Chains: storyChains, Zeitbilder: storyZeitbilder,
		Prompt: storyPrompt, Epochen: testEpochen, Places: storyPlaces, Urkunden: urk,
		Old: func(commit, file string) (string, error) {
			switch file {
			case "tree/family.ged":
				return storyGed, nil
			case "PROOF-CHAINS.md":
				return storyChains, nil
			}
			return "", os.ErrNotExist
		}})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func checkOne(t *testing.T, w *StoryWorld, src string) (*Story, []Finding) {
	t.Helper()
	file := "die-toepferei.md"
	if strings.Contains(src, "schluessel: annas-garten") {
		file = "annas-garten.md"
	}
	s, fs := ParseStory(file, src)
	if s == nil {
		return nil, fs
	}
	return s, append(fs, w.Check(s)...)
}

func findingTexts(fs []Finding, kind string) string {
	var out []string
	for _, f := range fs {
		if f.Kind == kind {
			out = append(out, f.String())
		}
	}
	return strings.Join(out, "\n")
}

// The three kinds of a finding and its line are what scripts and prompts match on.
func TestFindingNamesItsKindInEnglish(t *testing.T) {
	for kind, want := range map[string]string{
		kindError:   "ERROR die-toepferei.md:36: text",
		kindWarning: "WARNING die-toepferei.md:36: text",
		kindStale:   "STALE die-toepferei.md:36: text",
	} {
		if got := (Finding{File: "die-toepferei.md", Line: 36, Kind: kind, Text: "text"}).String(); got != want {
			t.Errorf("finding = %q, want %q", got, want)
		}
	}
	if got := (Finding{File: "die-toepferei.md", Kind: kindError, Text: "text"}).String(); got != "ERROR die-toepferei.md: text" {
		t.Errorf("a finding without a line = %q", got)
	}
}

func TestParseStoryReadsTheHead(t *testing.T) {
	s, fs := ParseStory("die-toepferei.md", goodStory)
	if len(fs) > 0 {
		t.Fatalf("findings: %v", fs)
	}
	if s.Schluessel != "die-toepferei" || s.Art != "muster" || s.Gewicht != 2 || s.Grundlage != "belegt" {
		t.Errorf("story = %+v", s)
	}
	if len(s.Personen) != 3 || s.Personen[1].ID != "I4" || s.Personen[1].Rolle != "haupt" {
		t.Errorf("personen = %+v", s.Personen)
	}
	if strings.Join(s.Kanten, " ") != "I4>I2 I2=I3" || strings.Join(s.Belege, " ") != "K1 S1" {
		t.Errorf("kanten %v belege %v", s.Kanten, s.Belege)
	}
	if len(s.Orte) != 1 || s.Orte[0].Ort != "lindenau" || s.Orte[0].Jahr != 1985 {
		t.Errorf("orte = %+v", s.Orte)
	}
	if s.Von != "1921" || s.Bis != "1987" || s.StandGed != "alt" || s.BodyLine != 29 {
		t.Errorf("zeit %s-%s stand %s body line %d", s.Von, s.Bis, s.StandGed, s.BodyLine)
	}
	if len(s.Bilder) != 1 || s.Bilder[0].Datei != "fotos/toepferei-1985.jpg" {
		t.Errorf("bilder = %+v", s.Bilder)
	}
}

func TestParseStoryRefusesABadHead(t *testing.T) {
	bad := strings.NewReplacer(
		"art: muster", "art: roman",
		"gewicht: 2", "gewicht: 5",
		"warum: [MUSTER, WENDE]", "warum: [SPANNEND]",
		"grundlage: belegt", "grundlage: geraten",
		"status: fertig", "status: halb",
		"rolle: neben}", "rolle: zuschauer}",
		"zeit: {von: 1921, bis: 1987}", "zeit: {von: um 1921}",
		"titel: Die Töpferei\n", "titel: Die Töpferei\nfarbe: rot\n",
		"kurz: Karl Neumann wird Töpfer wie sein Vater Otto.\n", "",
	).Replace(goodStory)
	_, fs := ParseStory("anders.md", bad)
	got := findingTexts(fs, kindError)
	for _, want := range []string{"schluessel die-toepferei does not match the file name anders.md", "art roman", "gewicht 5",
		"warum SPANNEND", "grundlage geraten", "status halb", "rolle zuschauer", "zeit.von \"um 1921\"", "farbe", "kurz is missing"} {
		if !strings.Contains(got, want) {
			t.Errorf("no finding with %q in:\n%s", want, got)
		}
	}
}

func TestCheckPassesAGoodStory(t *testing.T) {
	w := storyWorld(t)
	_, fs := checkOne(t, w, goodStory)
	if len(fs) > 0 {
		t.Errorf("findings for a good story:\n%s", findingTexts(fs, kindError)+findingTexts(fs, kindWarning)+findingTexts(fs, kindStale))
	}
}

func TestCheckAnchorsExist(t *testing.T) {
	w := storyWorld(t)
	src := strings.NewReplacer(
		`{id: "@I3@", rolle: neben}`, `{id: "@I99@", rolle: neben}`,
		`"@I2@=@I3@"`, `"@I4@=@I3@"`,
		"linien: [Neumann]", "linien: [Neumann, Zwerg, \"@F7@\"]",
		"ort: lindenau", "ort: atlantis",
		`belege: [K1, "@S1@"]`, `belege: [K1, K9, "@S9@"]`,
		"zeitbilder: [Warum die Töpfereien verschwanden]", "zeitbilder: [Warum der Mond]",
		"datei: fotos/toepferei-1985.jpg", "datei: fotos/fehlt.jpg",
	).Replace(goodStory)
	_, fs := checkOne(t, w, src)
	got := findingTexts(fs, kindError)
	for _, want := range []string{"@I99@", "edge @I4@=@I3@", "line Zwerg", "@F7@", "place atlantis", "K9", "@S9@",
		"time picture \"Warum der Mond\"", "is linked under verwandt", "fotos/fehlt.jpg", "bilder/toepferei-1985.jpg"} {
		if !strings.Contains(got, want) {
			t.Errorf("no finding with %q in:\n%s", want, got)
		}
	}
}

func TestCheckRefusesCounterEvidenceOutsideLegends(t *testing.T) {
	w := storyWorld(t)
	src := strings.NewReplacer(`{id: "@I3@", rolle: neben}`, `{id: "@I5@", rolle: neben}`,
		`"@I2@=@I3@"`, `"@I5@>@I3@"`).Replace(goodStory)
	_, fs := checkOne(t, w, src)
	got := findingTexts(fs, kindError)
	if !strings.Contains(got, "@I5@ is refuted") || !strings.Contains(got, "edge @I5@>@I3@ is refuted") {
		t.Errorf("findings:\n%s", got)
	}
	legend := strings.Replace(src, "art: muster", "art: legende", 1)
	_, fs = checkOne(t, w, legend)
	if got := findingTexts(fs, kindError); strings.Contains(got, "refuted") {
		t.Errorf("a legend may tell the refuted:\n%s", got)
	}
}

func TestCheckYears(t *testing.T) {
	w := storyWorld(t)
	src := strings.Replace(goodStory, "1985 heiratete Karl", "1977 kaufte er ein Pferd. 1985 heiratete Karl", 1)
	_, fs := checkOne(t, w, src)
	got := findingTexts(fs, kindError)
	if !strings.Contains(got, "die-toepferei.md:36: year 1977") || strings.Contains(got, "1985") {
		t.Errorf("findings:\n%s", got)
	}
	// without the time picture its years hang on nothing
	src = strings.Replace(goodStory, "zeitbilder: [Warum die Töpfereien verschwanden]\n", "", 1)
	_, fs = checkOne(t, w, src)
	if got := findingTexts(fs, kindError); !strings.Contains(got, "year 1870") || !strings.Contains(got, "year 1914") {
		t.Errorf("findings:\n%s", got)
	}
}

func TestCheckNames(t *testing.T) {
	w := storyWorld(t)
	src := strings.Replace(goodStory, "1985 heiratete Karl", "Der Nachbar Lindner und Frau Sommer halfen. 1985 heiratete Karl", 1)
	_, fs := checkOne(t, w, src)
	got := findingTexts(fs, kindError)
	if !strings.Contains(got, "name Lindner") {
		t.Errorf("Lindner is a surname of the tree but no anchor:\n%s", got)
	}
	if strings.Contains(got, "Sommer") || strings.Contains(got, "Töpfer") {
		t.Errorf("Sommer and Töpfer are listed as ordinary words:\n%s", got)
	}
}

// A compound surname (two surnames as in Spain, a double name with a hyphen) is borne word by
// word: a story may call its bearer by either part, also when someone else in the tree has that
// part as a whole surname.
func TestCheckNamesKnowsThePartsOfACompoundSurname(t *testing.T) {
	for name, c := range map[string]struct{ record, surname string }{
		"two surnames":          {"1 NAME Berta /Kraus/\n", "Kraus Lindner"},
		"a double name":         {"1 NAME Berta /Kraus/\n", "Kraus-Lindner"},
		"a further name record": {"1 NAME Berta /Neumann/\n", "Lindner Neumann"},
	} {
		surname := c.surname
		ged := strings.Replace(storyGed, c.record, "1 NAME Berta /"+surname+"/\n", 1)
		if ged == storyGed {
			t.Fatal("the tree of the test has changed")
		}
		w, err := NewStoryWorld(StoryInputs{GED: ged, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt,
			Epochen: testEpochen, Places: storyPlaces, Urkunden: storyWorld(t).urkunden,
			Old: func(string, string) (string, error) { return ged, nil }})
		if err != nil {
			t.Fatal(err)
		}
		src := strings.Replace(goodStory, "heiratete Karl Berta Kraus,", "heiratete Karl Berta "+surname+", die Lindners kamen,", 1)
		_, fs := checkOne(t, w, src)
		if got := findingTexts(fs, kindError); strings.Contains(got, "name ") {
			t.Errorf("%s: the anchored @I3@ bears Kraus and Lindner:\n%s", name, got)
		}
		// a part nobody anchored bears is still found
		src = strings.Replace(goodStory, `  - {id: "@I3@", rolle: neben}`+"\n", "", 1)
		src = strings.Replace(src, `, "@I2@=@I3@"`, "", 1)
		src = strings.Replace(src, "heiratete Karl Berta Kraus,", "heiratete Karl eine Lindner,", 1)
		_, fs = checkOne(t, w, src)
		if got := findingTexts(fs, kindError); !strings.Contains(got, "name Lindner:") {
			t.Errorf("%s: nobody anchored bears Lindner:\n%s", name, got)
		}
	}
}

func TestCheckWords(t *testing.T) {
	w := storyWorld(t)
	src := strings.Replace(goodStory, "1985 heiratete Karl",
		"Wir fanden das in einer Quelle, die Kette ist lang, und dein Urgroßvater. „Dein Brief kam“, schrieb er. 1985 heiratete Karl", 1)
	_, fs := checkOne(t, w, src)
	got := findingTexts(fs, kindError)
	for _, want := range []string{"\"wir fanden\"", "\"Quelle*\"", "\"Kette*\"", "address \"dein\""} {
		if !strings.Contains(got, want) {
			t.Errorf("no finding with %s in:\n%s", want, got)
		}
	}
	if strings.Count(got, "address") != 1 {
		t.Errorf("„Dein Brief kam“ is a quotation, not an address:\n%s", got)
	}
	quoted := strings.Replace(goodStory, "1985 heiratete Karl", "> Wir grüßen Euch, unsere Lieben!\n> Dein Otto\n\n1985 heiratete Karl", 1)
	_, fs = checkOne(t, w, quoted)
	if got := findingTexts(fs, kindError); strings.Contains(got, "address") {
		t.Errorf("a quoted letter (blockquote) may address its reader:\n%s", got)
	}
}

func TestCheckLength(t *testing.T) {
	w := storyWorld(t)
	// length follows the material: a story of any kind may be as long as its material carries, and
	// the check says nothing about it below the point where it is two stories
	for _, art := range []string{"szene", "leben", "muster", "ort", "raetsel", "legende"} {
		_, fs := checkOne(t, w, strings.Replace(goodStory, "art: muster", "art: "+art, 1)+strings.Repeat("Wort ", 1300))
		if got := findingTexts(fs, kindWarning) + findingTexts(fs, kindError); strings.Contains(got, "words") {
			t.Errorf("%s with 1,300 words more than the story: %s", art, got)
		}
	}
	// a picture of a time explains one thing: it is warned about above 350 words
	if storyMaxWords["zeit"] != 350 || len(storyMaxWords) != 1 {
		t.Errorf("only a picture of a time has a length the check warns about (350 words): %v", storyMaxWords)
	}
	tooLong := goodStory + strings.Repeat("Wort ", 1600)
	_, fs := checkOne(t, w, tooLong)
	if got := findingTexts(fs, kindError); !strings.Contains(got, "more than 1500") {
		t.Errorf("errors:\n%s", got)
	}
}

// No dramatic matters of people who are alive: a story that has a living person at its centre or beside it
// (haupt, neben) does not use the words of the pack's list, in the text, in a quotation or in kurz.
func TestCheckTheLivingKeepTheirPrivateMatters(t *testing.T) {
	w := storyWorld(t)
	// Karl (@I2@, haupt) was born about 1960 and has no death: he is alive
	_, fs := checkOne(t, w, strings.Replace(goodStory, "1985 heiratete Karl", "Karl ist geschieden. 1985 heiratete Karl", 1))
	if got := findingTexts(fs, kindError); !strings.Contains(got, `"geschieden*": a private matter of someone alive (@I2@ is haupt of this story and alive)`) {
		t.Errorf("a living man's divorce:\n%s", got)
	}
	_, fs = checkOne(t, w, strings.Replace(goodStory, "kurz: Karl Neumann wird Töpfer wie sein Vater Otto.", "kurz: Karl Neumann nach der Scheidung.", 1))
	if got := findingTexts(fs, kindError); !strings.Contains(got, "a private matter of someone alive") {
		t.Errorf("in kurz:\n%s", got)
	}
	_, fs = checkOne(t, w, strings.Replace(goodStory, "soll Otto gesagt haben.", "soll Otto gesagt haben. Er schrieb: „Nach der Scheidung kam Karl zurück.“", 1))
	if got := findingTexts(fs, kindError); !strings.Contains(got, "a private matter of someone alive") {
		t.Errorf("in a quotation (a letter that says it does not make it tellable):\n%s", got)
	}
	// a story of the dead may tell it: Otto (@I4@) died before 1940; Karl and Berta are only named
	dead := strings.Replace(goodStory, `  - {id: "@I2@", rolle: haupt}`, `  - {id: "@I2@", rolle: genannt}`, 1)
	dead = strings.Replace(dead, `  - {id: "@I3@", rolle: neben}`, `  - {id: "@I3@", rolle: genannt}`, 1)
	_, fs = checkOne(t, w, strings.Replace(dead, "Otto Neumann heiratete 1921.", "Otto Neumann heiratete 1921 und wurde geschieden.", 1))
	if got := findingTexts(fs, kindError); strings.Contains(got, "private matter") {
		t.Errorf("a story of the dead:\n%s", got)
	}
	// and a story of the living without such a word is fine
	_, fs = checkOne(t, w, goodStory)
	if got := findingTexts(fs, kindError); strings.Contains(got, "private matter") {
		t.Errorf("the good story:\n%s", got)
	}
}

// What rests on a chain that is not documented is told as a supposition: the text has a word of doubt.
func TestCheckASuppositionIsNotToldAsAFact(t *testing.T) {
	base := storyWorld(t)
	world := func(status string) *StoryWorld {
		w, err := NewStoryWorld(StoryInputs{GED: storyGed, Chains: strings.Replace(storyChains, "Status: BELEG", "Status: "+status, 1),
			Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen, Places: storyPlaces, Urkunden: base.urkunden, Old: base.old})
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	for _, status := range []string{"INDIZ (stark) · Stand: 1.1.2026", "OFFEN", "WIDERLEGT"} {
		_, fs := checkOne(t, world(status), goodStory)
		if got := findingTexts(fs, kindError); !strings.Contains(got, "chain K1 is not documented") || !strings.Contains(got, "no word of doubt") {
			t.Errorf("status %s, a text without doubt:\n%s", status, got)
		}
		_, fs = checkOne(t, world(status), strings.Replace(goodStory, "Sein Sohn Karl kam", "Sein Sohn, wohl der älteste, Karl kam", 1))
		if got := findingTexts(fs, kindError); strings.Contains(got, "no word of doubt") {
			t.Errorf("status %s, a text with a word of doubt:\n%s", status, got)
		}
	}
	// a documented chain asks for nothing, and a word of doubt inside a quotation is not the narrator's
	_, fs := checkOne(t, world("BELEG"), goodStory)
	if got := findingTexts(fs, kindError); strings.Contains(got, "no word of doubt") {
		t.Errorf("a documented chain:\n%s", got)
	}
	_, fs = checkOne(t, world("INDIZ"), strings.Replace(goodStory, "soll Otto gesagt haben.", "soll Otto gesagt haben. „Das ist wohl wahr.“", 1))
	if got := findingTexts(fs, kindError); !strings.Contains(got, "no word of doubt") {
		t.Errorf("doubt only inside a quotation:\n%s", got)
	}
}

func TestCheckBasisBelegt(t *testing.T) {
	w := storyWorld(t)
	// Bertas death year hangs only on the reader's own word
	src := strings.Replace(goodStory, "1985 heiratete Karl", "Berta starb 2001. 1985 heiratete Karl", 1)
	_, fs := checkOne(t, w, src)
	if got := findingTexts(fs, kindError); !strings.Contains(got, "2001") || !strings.Contains(got, "remembered, not documented") {
		t.Errorf("errors:\n%s", got)
	}
}

const rememberedStory = `---
schluessel: annas-garten
titel: Annas Garten
untertitel: Was Anna erzählt
art: leben
warum: [MENSCH]
grundlage: erinnert
erinnert_von: ["@S2@"]
personen:
  - {id: "@I1@", rolle: haupt}
kanten: []
linien: [Neumann]
orte: []
zeit: {von: 1990, bis: 2020}
epochen: []
belege: []
bilder: []
gewicht: 1
kurz: Anna erzählt von ihrem Garten.
stand: {ged: alt, geprueft: 2026-12-22}
status: entwurf
---

Anna erzählt, sie sei 1990 im Frühling geboren.

Im Garten wuchsen Bohnen.
`

func TestCheckBasisRemembered(t *testing.T) {
	w := storyWorld(t)
	_, fs := checkOne(t, w, rememberedStory)
	got := findingTexts(fs, kindError)
	if !strings.Contains(got, "annas-garten.md:26: a paragraph without evidence needs a narrative word") || strings.Contains(got, ":24:") {
		t.Errorf("errors:\n%s", got)
	}
	_, fs = checkOne(t, w, strings.Replace(rememberedStory, `erinnert_von: ["@S2@"]`, "erinnert_von: []", 1))
	if got := findingTexts(fs, kindError); !strings.Contains(got, "erinnert_von is missing") {
		t.Errorf("errors:\n%s", got)
	}
	_, fs = checkOne(t, w, strings.Replace(rememberedStory, `erinnert_von: ["@S2@"]`, `erinnert_von: ["@S1@"]`, 1))
	if got := findingTexts(fs, kindError); !strings.Contains(got, "@S1@ is no family source") {
		t.Errorf("errors:\n%s", got)
	}
}

func TestHerkunft(t *testing.T) {
	w := storyWorld(t)
	s, _ := ParseStory("annas-garten.md", rememberedStory)
	if got := w.Herkunft(s); got != "So erinnert es Anna Neumann, 2026." {
		t.Errorf("herkunft = %q", got)
	}
	s.Grundlage = "ueberliefert"
	if got := w.Herkunft(s); got != "So erzählt man es in der Familie." {
		t.Errorf("herkunft = %q", got)
	}
	s.Herkunft = "Den Garten beschrieb Anna 2026."
	if got := w.Herkunft(s); got != s.Herkunft {
		t.Errorf("a written herkunft wins: %q", got)
	}
	g, _ := ParseStory("die-toepferei.md", goodStory)
	if got := w.Herkunft(g); got != "" {
		t.Errorf("a documented story has no note: %q", got)
	}
}

func TestCheckStaleness(t *testing.T) {
	w := storyWorld(t)
	changed := strings.Replace(storyGed, "1 OCCU Töpfer\n2 DATE BET 1985 AND 1987", "1 OCCU Töpfermeister\n2 DATE BET 1985 AND 1987", 1)
	w2, err := NewStoryWorld(StoryInputs{GED: changed, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen,
		Places: storyPlaces, Urkunden: w.urkunden, Old: w.old})
	if err != nil {
		t.Fatal(err)
	}
	s, fs := checkOne(t, w2, goodStory)
	if got := findingTexts(fs, kindStale); !strings.Contains(got, "@I2@ changed since alt (OCCU)") {
		t.Errorf("stale findings:\n%s", got)
	}
	if !s.Stale || len(findingTexts(fs, kindError)) > 0 {
		t.Errorf("stale %v, errors %s", s.Stale, findingTexts(fs, kindError))
	}
	// the researcher's own memory: clear it up, never keep it as a legend
	own := strings.NewReplacer(`erinnert_von: ["@S2@"]`, `erinnert_von: ["@S3@"]`,
		`{id: "@I1@", rolle: haupt}`, `{id: "@I2@", rolle: haupt}`, "1990", "1960").Replace(rememberedStory)
	own = strings.Replace(own, "Im Garten wuchsen Bohnen.", "Im Garten, erzählt sie, wuchsen Bohnen.", 1)
	_, fs = checkOne(t, w2, own)
	if got := findingTexts(fs, kindStale); !strings.Contains(got, "the researcher's own memory (@S3@): once it is settled, delete it or rewrite it as belegt, not as a legend") {
		t.Errorf("stale findings:\n%s", got)
	}
	// a research task is no fact the story tells: adding one keeps the story current
	task := strings.Replace(storyGed, "1 OCCU Töpfer\n2 DATE BET 1985 AND 1987", "1 _TODO Lebenslauf aufschreiben\n2 _CAT ask\n1 OCCU Töpfer\n2 DATE BET 1985 AND 1987", 1)
	w4, err := NewStoryWorld(StoryInputs{GED: task, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen,
		Places: storyPlaces, Urkunden: w.urkunden, Old: w.old})
	if err != nil {
		t.Fatal(err)
	}
	if s, fs := checkOne(t, w4, goodStory); s.Stale || findingTexts(fs, kindStale) != "" {
		t.Errorf("a new _TODO made the story stale:\n%s", findingTexts(fs, kindStale))
	}
	// nor is a picture: a photo newly hung at a person or at one of their events changes nothing a story tells
	photo := strings.Replace(storyGed, "1 OCCU Töpfer\n2 DATE BET 1985 AND 1987", "1 OBJE @O7@\n1 OCCU Töpfer\n2 DATE BET 1985 AND 1987\n2 OBJE @O8@", 1)
	if photo == storyGed {
		t.Fatal("the tree of the test has changed")
	}
	w5, err := NewStoryWorld(StoryInputs{GED: photo, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen,
		Places: storyPlaces, Urkunden: w.urkunden, Old: w.old})
	if err != nil {
		t.Fatal(err)
	}
	if s, fs := checkOne(t, w5, goodStory); s.Stale || findingTexts(fs, kindStale) != "" {
		t.Errorf("a new picture made the story stale:\n%s", findingTexts(fs, kindStale))
	}
	// a commit git does not know is an error, not a silent pass
	w3, _ := NewStoryWorld(StoryInputs{GED: storyGed, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen,
		Places: storyPlaces, Urkunden: w.urkunden, Old: func(string, string) (string, error) { return "", os.ErrNotExist }})
	_, fs = checkOne(t, w3, goodStory)
	if got := findingTexts(fs, kindError); !strings.Contains(got, "stand.ged alt") {
		t.Errorf("errors:\n%s", got)
	}
}

func TestWriteStoriesForWebtrees(t *testing.T) {
	w := storyWorld(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "geschichten")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "die-toepferei.md"), []byte(goodStory), 0o644); err != nil {
		t.Fatal(err)
	}
	stories, fs, err := LoadStories(src, w)
	if err != nil || len(fs) > 0 || len(stories) != 1 {
		t.Fatalf("load: %v %v %d", err, fs, len(stories))
	}
	out := filepath.Join(dir, "build")
	if err := w.WriteStories(stories, nil, out); err != nil {
		t.Fatal(err)
	}
	var entries []map[string]any
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(out, "geschichten.json"))), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %v", entries)
	}
	e := entries[0]
	want := map[string]string{
		"schluessel": "die-toepferei", "art": "muster", "grundlage": "belegt", "herkunft": "", "status": "fertig",
		"stand": "alt", "text": "texte/die-toepferei.html", "kurz": "Karl Neumann wird Töpfer wie sein Vater Otto.",
	}
	for k, v := range want {
		if e[k] != v {
			t.Errorf("%s = %v, want %q", k, e[k], v)
		}
	}
	js := func(v any) string {
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(v)
		return strings.TrimSpace(b.String())
	}
	checks := map[string]string{
		"personen": `[{"id":"I2","rolle":"haupt"},{"id":"I4","rolle":"haupt"},{"id":"I3","rolle":"neben"}]`,
		"kanten":   `["I4>I2","I2=I3"]`,
		"familien": `["F2","F1"]`,
		"orte":     `[{"jahr":1985,"land":"Deutschland","lat":51.4,"lon":11.4,"name":"Lindenau","ort":"lindenau","region":"Sachsen","text":"Karl übernimmt die Töpferei."}]`,
		"zeit":     `{"bis":"1987","bis_jahr":1987,"von":"1921","von_jahr":1921}`,
		"belege":   `["K1","S1"]`,
		"bild":     `{"datei":"bilder/toepferei-1985.jpg","text":"Die Töpferei 1985."}`,
		"gewicht":  `2`,
	}
	for k, v := range checks {
		if got := js(e[k]); got != v {
			t.Errorf("%s = %s, want %s", k, got, v)
		}
	}
	if n, _ := e["woerter"].(float64); n < 40 || n > 50 {
		t.Errorf("woerter = %v", e["woerter"])
	}
	html := readFile(t, filepath.Join(out, "texte", "die-toepferei.html"))
	for _, want := range []string{"<p>Otto Neumann heiratete 1921.", "„du sollst Töpfer werden“",
		`<figure><img src="bilder/toepferei-1985.jpg" alt="Die Töpferei 1985."><figcaption>Die Töpferei 1985.</figcaption></figure>`} {
		if !strings.Contains(html, want) {
			t.Errorf("html lacks %q:\n%s", want, html)
		}
	}
	if readFile(t, filepath.Join(out, "bilder", "toepferei-1985.jpg")) != "bild" {
		t.Error("picture not copied")
	}
}

func TestCheckVideos(t *testing.T) {
	w := storyWorld(t)
	with := func(line string) string {
		return strings.Replace(goodStory, "1985 heiratete Karl", line+"\n\n1985 heiratete Karl", 1)
	}
	if _, fs := checkOne(t, w, with("![Karl erzählt von der Töpferei.](https://www.youtube.com/watch?v=aB3_dE-6gH9)")); len(fs) > 0 {
		t.Errorf("a video with a caption: %v", fs)
	}
	if _, fs := checkOne(t, w, with("![Karl liest ein Gedicht.](https://vimeo.com/123456789)")); len(fs) > 0 {
		t.Errorf("a video of Vimeo with a caption: %v", fs)
	}
	for name, c := range map[string]struct{ line, want string }{
		"another web address": {"![Ein Film.](https://example.org/film.mp4)", "die-toepferei.md:36: picture https://example.org/film.mp4: on the web only a video on YouTube or Vimeo"},
		"a channel of Vimeo":  {"![Gedichte.](https://vimeo.com/channels/gedichte)", "picture https://vimeo.com/channels/gedichte: on the web only a video"},
		"no caption":          {"![](https://youtu.be/aB3_dE-6gH9)", "die-toepferei.md:36: video https://youtu.be/aB3_dE-6gH9 has no caption"},
	} {
		_, fs := checkOne(t, w, with(c.line))
		if got := findingTexts(fs, kindError); !strings.Contains(got, c.want) || strings.Contains(got, "not listed under bilder") {
			t.Errorf("%s:\n%s", name, got)
		}
	}
	// the caption of a video is no prose: its words and years are not the story's
	s, _ := ParseStory("die-toepferei.md", goodStory)
	v, _ := ParseStory("die-toepferei.md", with("![Karl 1999 vor der Töpferei.](https://youtu.be/aB3_dE-6gH9)"))
	if storyWords(s.Body) != storyWords(v.Body) {
		t.Error("the caption of a video counts as words of the story")
	}
}

func TestStoryNoteNamesAVideo(t *testing.T) {
	w := storyWorld(t)
	s, _ := ParseStory("die-toepferei.md", strings.Replace(goodStory, "1985 heiratete Karl", "![Karl erzählt.](https://youtu.be/aB3_dE-6gH9)\n\n1985 heiratete Karl", 1))
	if n := w.StoryNote(s); !strings.Contains(n.Text, "*Video: Karl erzählt.* https://www.youtube.com/watch?v=aB3_dE-6gH9") || strings.Contains(n.Text, "![") {
		t.Errorf("text = %q", n.Text)
	}
}

func TestStoryNotesForTheImport(t *testing.T) {
	w := storyWorld(t)
	s, _ := ParseStory("die-toepferei.md", goodStory)
	n := w.StoryNote(s)
	if !strings.HasPrefix(n.ID, "NG") || len(n.ID) > 20 || n.Refn != "G:die-toepferei" || n.Type != "Geschichte" {
		t.Errorf("note = %+v", n)
	}
	if strings.Join(n.People, " ") != "I2 I4 I3" || strings.Join(n.Families, " ") != "F2 F1" {
		t.Errorf("people = %v, families = %v", n.People, n.Families)
	}
	if !strings.HasPrefix(n.Text, "# Die Töpferei\n\n*Ein Töpfer und sein Vater*\n\n") || strings.Contains(n.Text, "](bilder/") ||
		!strings.Contains(n.Text, "*Bild: Die Töpferei 1985.*") {
		t.Errorf("text = %q", n.Text)
	}
	other, _ := ParseStory("annas-garten.md", rememberedStory)
	if w.StoryNote(other).ID == n.ID {
		t.Error("two stories, one id")
	}
	if !strings.Contains(w.StoryNote(other).Text, "*So erinnert es Anna Neumann, 2026.*") {
		t.Errorf("text = %q", w.StoryNote(other).Text)
	}
}

// webtrees finds a story on a place page by the first part of the PLAC, so a
// place's name is the one the tree writes, not the description of places.geojson.
func TestPlaceNameIsThePlaceOfTheTree(t *testing.T) {
	w := storyWorld(t)
	for id, want := range map[string]string{
		"lindenau":        "Lindenau", // a PLAC matches the place
		"lindenau_kirche": "Lindenau", // no PLAC of its own: the tree's place its name contains
		"bahnhof":         "Bahnhof Brückstadt",
	} {
		if got := w.placeName(id); got != want {
			t.Errorf("placeName(%s) = %q, want %q", id, got, want)
		}
	}
}

// Pictures make a story lively, up to five (STORY-PROMPT.md, Format).
func TestCheckWarnsAboutTooManyPictures(t *testing.T) {
	w := storyWorld(t)
	for i := 1; i <= 6; i++ {
		name := filepath.Join(w.urkunden, "fotos", "bild-"+string(rune('0'+i))+".jpg")
		if err := os.WriteFile(name, []byte("bild"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pictures := func(n int) string {
		var head, body strings.Builder
		for i := 1; i <= n; i++ {
			d := "bild-" + string(rune('0'+i)) + ".jpg"
			head.WriteString("  - {datei: fotos/" + d + ", text: \"Bild.\"}\n")
			body.WriteString("![Bild.](bilder/" + d + ")\n\n")
		}
		return strings.Replace(strings.Replace(goodStory, "bilder:\n", "bilder:\n"+head.String(), 1),
			"1985 heiratete Karl", body.String()+"1985 heiratete Karl", 1)
	}
	_, fs := checkOne(t, w, pictures(4))
	if got := findingTexts(fs, kindWarning) + findingTexts(fs, kindError); got != "" {
		t.Errorf("five pictures are fine:\n%s", got)
	}
	_, fs = checkOne(t, w, pictures(5))
	if got := findingTexts(fs, kindWarning); !strings.Contains(got, "6 pictures: at most five") {
		t.Errorf("warnings:\n%s", got)
	}
}

// storySrc writes a small story for the invented family of this file.
func storySrc(key, art string, gewicht int, von, personen, extra, body string) string {
	return "---\nschluessel: " + key + "\ntitel: Titel " + key + "\nuntertitel: Untertitel " + key + "\nart: " + art +
		"\nwarum: [MENSCH]\ngrundlage: belegt\npersonen:\n" + personen + extra +
		"zeit: {von: " + von + "}\ngewicht: " + string(rune('0'+gewicht)) + "\nkurz: Kurz " + key +
		".\nstand: {ged: alt, geprueft: 2026-12-22}\nstatus: entwurf\n---\n\n" + body + "\n"
}

// bedingung chose the books a story went into; without books it is no field.
func TestBedingungIsNoFieldAnyMore(t *testing.T) {
	src := storySrc("zwei-linien", "muster", 2, "1940", "  - {id: \"@I2@\", rolle: haupt}\n", "bedingung: alle-haupt\n", "Zwei Linien.")
	_, fs := ParseStory("zwei-linien.md", src)
	if !strings.Contains(fmt.Sprint(fs), "unknown field bedingung") {
		t.Errorf("bedingung must be refused: %v", fs)
	}
}

// a time picture: the world around the family, the family only named
const zeitStory = `---
schluessel: toepfereien-im-kaiserreich
titel: Töpfereien im Kaiserreich
untertitel: Warum die kleinen Töpfereien aufgaben
art: zeit
warum: [WELT]
grundlage: belegt
personen:
  - {id: "@I2@", rolle: genannt}
zeit: {von: 1871, bis: 1918}
epochen: [Kaiserreich]
quellen:
  - {titel: "Töpferscheibe", url: "https://de.wikipedia.org/wiki/Töpferscheibe"}
  - titel: Töpfersterben
    url: https://de.wikipedia.org/wiki/Töpfersterben
gewicht: 2
kurz: Wie Fabriken die Dorftöpfereien verdrängten.
stand: {ged: alt, geprueft: 2026-12-22}
status: fertig
---

Um 1880 brannten Fabriken in den Städten billiger als jede Dorftöpferei. Lange danach, um 1960,
kam Karl Neumann zur Welt, dessen Familie noch immer Töpfer war.
`

func TestParseStoryReadsQuellen(t *testing.T) {
	s, fs := ParseStory("toepfereien-im-kaiserreich.md", zeitStory)
	if len(fs) > 0 {
		t.Fatalf("findings: %v", fs)
	}
	if len(s.Quellen) != 2 || s.Quellen[0].Titel != "Töpferscheibe" || s.Quellen[1].URL != "https://de.wikipedia.org/wiki/Töpfersterben" {
		t.Errorf("quellen = %+v", s.Quellen)
	}
	for name, q := range map[string]string{
		"no url":    `  - {titel: "Töpferscheibe"}`,
		"bad url":   `  - {titel: "Töpferscheibe", url: "de.wikipedia.org"}`,
		"no titel":  `  - {url: "https://de.wikipedia.org/wiki/Töpferscheibe"}`,
		"other key": `  - {titel: "Töpferscheibe", url: "https://x.de", seite: 4}`,
	} {
		src := strings.Replace(zeitStory, `  - {titel: "Töpferscheibe", url: "https://de.wikipedia.org/wiki/Töpferscheibe"}`, q, 1)
		if _, fs := ParseStory("toepfereien-im-kaiserreich.md", src); len(fs) == 0 {
			t.Errorf("%s: no finding", name)
		}
	}
}

func checkZeit(t *testing.T, src string) []Finding {
	t.Helper()
	w := storyWorld(t)
	s, fs := ParseStory("toepfereien-im-kaiserreich.md", src)
	if s == nil {
		t.Fatalf("parse: %v", fs)
	}
	return append(fs, w.Check(s)...)
}

func TestZeitbildIsFine(t *testing.T) {
	if fs := checkZeit(t, zeitStory); len(fs) > 0 {
		t.Errorf("a good time picture: %v", fs)
	}
}

func TestZeitbildNeedsEpochsAndSources(t *testing.T) {
	src := strings.Replace(zeitStory, "epochen: [Kaiserreich]\n", "", 1)
	if got := findingTexts(checkZeit(t, src), kindError); !strings.Contains(got, "art zeit needs epochen") {
		t.Errorf("missing epochs not reported:\n%s", got)
	}
	src = strings.Replace(zeitStory, "quellen:\n  - {titel: \"Töpferscheibe\", url: \"https://de.wikipedia.org/wiki/Töpferscheibe\"}\n  - titel: Töpfersterben\n    url: https://de.wikipedia.org/wiki/Töpfersterben\n", "", 1)
	if got := findingTexts(checkZeit(t, src), kindError); !strings.Contains(got, "art zeit needs quellen") {
		t.Errorf("missing sources not reported:\n%s", got)
	}
}

func TestZeitbildNamesTheFamilyOnly(t *testing.T) {
	src := strings.Replace(zeitStory, `rolle: genannt}`, `rolle: haupt}`, 1)
	if got := findingTexts(checkZeit(t, src), kindError); !strings.Contains(got, "art zeit: @I2@ only with rolle genannt") {
		t.Errorf("a main person in a time picture not reported:\n%s", got)
	}
	src = strings.Replace(zeitStory, "zeit: {von: 1871", "kanten: [\"@I4@>@I2@\"]\nzeit: {von: 1871", 1)
	if got := findingTexts(checkZeit(t, src), kindError); !strings.Contains(got, "art zeit: no kanten") {
		t.Errorf("edges in a time picture not reported:\n%s", got)
	}
}

func TestZeitbildYearsHangOnTheEpoch(t *testing.T) {
	src := strings.Replace(zeitStory, "Um 1880 brannten", "Um 1880 und noch 1931 brannten", 1)
	got := findingTexts(checkZeit(t, src), kindError)
	if strings.Contains(got, "year 1880") {
		t.Errorf("1880 lies in the Kaiserreich:\n%s", got)
	}
	if !strings.Contains(got, "year 1931") {
		t.Errorf("1931 lies outside every epoch, the time span and the family's dates:\n%s", got)
	}
}

func TestZeitbildLength(t *testing.T) {
	src := strings.Replace(zeitStory, "kam Karl Neumann", strings.Repeat("Wort ", 340)+"kam Karl Neumann", 1)
	if got := findingTexts(checkZeit(t, src), kindWarning); !strings.Contains(got, "for zeit at most 350") {
		t.Errorf("a long time picture is not reported:\n%s", got)
	}
}

func TestOtherStoriesStillNeedAMainPerson(t *testing.T) {
	src := strings.Replace(strings.Replace(zeitStory, "art: zeit", "art: szene", 1), "schluessel: toepfereien-im-kaiserreich", "schluessel: toepfereien-im-kaiserreich", 1)
	if got := findingTexts(checkZeit(t, src), kindError); !strings.Contains(got, "none with rolle haupt") {
		t.Errorf("a scene without a main person:\n%s", got)
	}
}

func TestStoryEntryCarriesQuellen(t *testing.T) {
	w := storyWorld(t)
	s, fs := ParseStory("toepfereien-im-kaiserreich.md", zeitStory)
	if s == nil {
		t.Fatal(fs)
	}
	e := w.entry(s, nil)
	if len(e.Quellen) != 2 || e.Quellen[0].Titel != "Töpferscheibe" || e.Quellen[0].URL != "https://de.wikipedia.org/wiki/Töpferscheibe" {
		t.Errorf("entry quellen = %+v", e.Quellen)
	}
	g, _ := ParseStory("die-toepferei.md", goodStory)
	if e := w.entry(g, nil); e.Quellen == nil {
		t.Error("quellen is an empty list, not null, for stories without")
	}
	b, _ := json.Marshal(e)
	if !strings.Contains(string(b), `"quellen":[{"titel":"Töpferscheibe","url":"https://de.wikipedia.org/wiki/Töpferscheibe"}`) {
		t.Errorf("json: %s", b)
	}
}

// A four-digit number before a word of quantity (money, a measure, people counted) is an amount,
// not a year: German and Spanish write such a number without a thousands separator.
func TestCheckYearsLeavesAmountsAlone(t *testing.T) {
	w := storyWorld(t)
	src := strings.Replace(goodStory, "1985 heiratete Karl",
		"Das Dorf hatte 1840 Einwohner, der Brand kostete 1500 Mark und 1200 Taler. 1977 kaufte er ein Pferd. 1985 heiratete Karl", 1)
	_, fs := checkOne(t, w, src)
	got := findingTexts(fs, kindError)
	for _, amount := range []string{"year 1840", "year 1500", "year 1200"} {
		if strings.Contains(got, amount) {
			t.Errorf("%s is an amount, the word after it says so:\n%s", amount, got)
		}
	}
	if !strings.Contains(got, "year 1977") || !strings.Contains(got, "Quantity words") {
		t.Errorf("1977 is a year without an anchor, and the finding names the remedy for an amount:\n%s", got)
	}
	// a word after the number that is no word of quantity leaves it a year
	src = strings.Replace(goodStory, "1985 heiratete Karl", "Um 1840 Menschen zu retten. 1985 heiratete Karl", 1)
	if _, fs := checkOne(t, w, src); !strings.Contains(findingTexts(fs, kindError), "year 1840") {
		t.Errorf("1840 before another word stays a year:\n%s", findingTexts(fs, kindError))
	}
}

// A family adds its own words of quantity (an old measure of its region) in its prompt file.
func TestCheckYearsKnowsTheFamilysWordsOfQuantity(t *testing.T) {
	in := StoryInputs{GED: storyGed, Chains: storyChains, Zeitbilder: storyZeitbilder, Epochen: testEpochen, Places: storyPlaces,
		Urkunden: storyWorld(t).urkunden, Old: func(string, string) (string, error) { return storyGed, nil },
		Prompt: storyPrompt + "\n## Quantity words\n\n- Scheffel\n- Rute*\n"}
	w, err := NewStoryWorld(in)
	if err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(goodStory, "1985 heiratete Karl", "Er erntete 1300 Scheffel auf 1100 Ruten. 1985 heiratete Karl", 1)
	_, fs := checkOne(t, w, src)
	if got := findingTexts(fs, kindError); strings.Contains(got, "year 1300") || strings.Contains(got, "year 1100") {
		t.Errorf("the family's words of quantity:\n%s", got)
	}
}

// A word that begins a sentence is written with a capital whatever it is. Where the same text
// also writes it small, it is an ordinary word there (a conjunction that is also somebody's
// surname), in a quotation as outside one. In the middle of a sentence it stays a name.
func TestCheckNamesLeavesTheStartOfASentenceAlone(t *testing.T) {
	ged := strings.Replace(storyGed, "1 NAME Hugo /Lindner/", "1 NAME Hugo /Weil/", 1)
	if ged == storyGed {
		t.Fatal("the tree of the test has changed")
	}
	w, err := NewStoryWorld(StoryInputs{GED: ged, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt,
		Epochen: testEpochen, Places: storyPlaces, Urkunden: storyWorld(t).urkunden,
		Old: func(string, string) (string, error) { return ged, nil }})
	if err != nil {
		t.Fatal(err)
	}
	names := func(add string) string {
		t.Helper()
		_, fs := checkOne(t, w, strings.Replace(goodStory, "1985 heiratete Karl", add+" 1985 heiratete Karl", 1))
		return findingTexts(fs, kindError)
	}
	for name, add := range map[string]string{
		"in a quotation":      "„Weil es regnete, blieb ich“, schrieb er, und er blieb, weil es regnete.",
		"outside a quotation": "Er blieb, weil es regnete. Weil es regnete, blieb auch sie.",
		"after a colon":       "Er schrieb es so: Weil es regnete, blieb er, und weil es spät war.",
		"a paragraph begins":  "Er blieb, weil es regnete.\n\nWeil es regnete, blieb auch sie.",
	} {
		if got := names(add); strings.Contains(got, "name Weil") {
			t.Errorf("%s: the word begins a sentence and the text writes it small as well:\n%s", name, got)
		}
	}
	for name, add := range map[string]string{
		"in the middle of a sentence":       "Er blieb, weil es regnete, bei Herrn Weil.",
		"never written small in this text":  "Er blieb. Weil kam am Abend.",
		"in the middle, inside a quotation": "„Der alte Weil kam“, schrieb er, weil es so war.",
	} {
		if got := names(add); !strings.Contains(got, "name Weil") {
			t.Errorf("%s: a surname of the tree without an anchor:\n%s", name, got)
		}
	}
	// the finding names the remedy for a word that is no name here
	if got := names("Er blieb bei Herrn Weil."); !strings.Contains(got, "Words that are also surnames") {
		t.Errorf("the finding does not say where an ordinary word is listed:\n%s", got)
	}
}

// What a chain's status is now: the last status line counts, and what it marks as superseded (struck
// through, or in a bracket that begins with the mark) is no longer the status. A chain documented in
// part ("BELEG (…) / INDIZ (…)") is a warning, not an error: a program cannot tell which part a story
// tells, and an error would stop the import for unrelated work.
func TestCheckDoubtReadsTheStatusAChainHasNow(t *testing.T) {
	doubt := func(status, story string) (errors, warnings string) {
		t.Helper()
		chains := strings.Replace(storyChains, "Status: BELEG", status, 1)
		if chains == storyChains && status != "Status: BELEG" {
			t.Fatal("the chains of the test have changed")
		}
		w, err := NewStoryWorld(StoryInputs{GED: storyGed, Chains: chains, Zeitbilder: storyZeitbilder,
			Prompt: storyPrompt, Epochen: testEpochen, Places: storyPlaces, Urkunden: storyWorld(t).urkunden,
			Old: func(string, string) (string, error) { return storyGed, nil }})
		if err != nil {
			t.Fatal(err)
		}
		_, fs := checkOne(t, w, story)
		pick := func(kind string) string {
			var out []string
			for _, l := range strings.Split(findingTexts(fs, kind), "\n") {
				if strings.Contains(l, "chain K1") {
					out = append(out, l)
				}
			}
			return strings.Join(out, "\n")
		}
		return pick(kindError), pick(kindWarning)
	}
	sure := strings.Replace(goodStory, "Otto Neumann heiratete", "Otto Neumann heiratete vermutlich", 1)
	for name, status := range map[string]string{
		"documented": "Status: BELEG (Taufe gelesen) · Stand: 1.2.2026",
		// the template of knowledge/PROOFS.md: the old status struck through, the mark in a bracket
		"an old status struck through":       "Status: ~~INDIZ, stark~~ BELEG (Taufe gelesen) [ÜBERHOLT am 15.3.2030: Sterbeeintrag, Glied 5]",
		"a status in a superseded mark":      "Status: BELEG (Taufe gelesen) [ÜBERHOLT am 15.3.2030: war INDIZ; OFFEN war Glied 3] · Stand: 1.2.2026",
		"an open part struck through":        "Status: BELEG (Taufe) / ~~OFFEN (Sterbeort)~~ [ÜBERHOLT am 1.2.2026: Sterbeeintrag gefunden]",
		"a later line says it is documented": "Status: INDIZ (nur Index)\nGlieder: eins\nNachtrag 3.4.2026: Taufe auf dem Bild gelesen.\nStatus jetzt: BELEG",
		"the word in a sentence":             "Status: BELEG (offen ist nichts mehr, ein Indiz war der Pate)",
	} {
		if errors, warnings := doubt(status, goodStory); errors != "" || warnings != "" {
			t.Errorf("%s: the chain is documented, the story needs no word of doubt:\n%s\n%s", name, errors, warnings)
		}
	}
	for name, status := range map[string]string{
		"a clue":                       "Status: INDIZ, stark (seltener Name)",
		"open":                         "Status: OFFEN",
		"a later line says it is open": "Status: BELEG\nNachtrag: Der Eintrag gehört einem Namensvetter.\nStatus jetzt: INDIZ (Name und Ort)",
	} {
		errors, warnings := doubt(status, goodStory)
		if !strings.Contains(errors, "no word of doubt") || warnings != "" {
			t.Errorf("%s: a chain that is not documented needs a word of doubt, as an error:\n%s\n%s", name, errors, warnings)
		}
		if errors, warnings := doubt(status, sure); errors != "" || warnings != "" {
			t.Errorf("%s: with a word of doubt the story passes:\n%s\n%s", name, errors, warnings)
		}
	}
	for name, status := range map[string]string{
		"parts":       "Status: BELEG (Brüder) / INDIZ (Gleichsetzung mit dem späteren Müller) · Stand: 1.2.2026",
		"a link":      "Status: BELEG; Glied 3 INDIZ",
		"an open one": "Status: BELEG (Geburt) / OFFEN (alles, was er vor 1945 über sich schrieb)",
	} {
		errors, warnings := doubt(status, goodStory)
		if errors != "" || !strings.Contains(warnings, "documented only in part") {
			t.Errorf("%s: a chain documented in part is a warning:\n%s\n%s", name, errors, warnings)
		}
		if name == "parts" && (!strings.Contains(warnings, "INDIZ (Gleichsetzung mit dem späteren Müller)") || strings.Contains(warnings, "Stand:")) {
			t.Errorf("the warning names the part that is not documented, and only that:\n%s", warnings)
		}
		if errors, warnings := doubt(status, sure); errors != "" || warnings != "" {
			t.Errorf("%s: with a word of doubt the story passes:\n%s\n%s", name, errors, warnings)
		}
	}
}
