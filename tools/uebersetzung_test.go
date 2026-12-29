package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The good story of geschichte_test.go in English: the same years, people and pictures.
const goodTranslation = `---
schluessel: die-toepferei
sprache: en
titel: The pottery
untertitel: A potter and his father
kurz: Karl Neumann becomes a potter like his father Otto.
orte:
  - {ort: lindenau, text: "Karl takes over the pottery."}
bilder:
  - {datei: fotos/toepferei-1985.jpg, text: "The pottery in 1985."}
stand: {original: STAND}
status: fertig
---

Otto Neumann married in 1921. The pottery burnt down in 1932, and between 1870 and 1914
many gave up. His son Karl was born around 1960, and “you shall be a potter”,
Otto is said to have told him.

![The pottery in 1985.](bilder/toepferei-1985.jpg)

In 1985 Karl married Berta Kraus, and the Neumanns stayed potters.
`

// translated parses the good story and a translation of it (STAND: the state of the story) and checks the translation.
func translated(t *testing.T, w *StoryWorld, src string) (*Story, *Translation, []Finding) {
	t.Helper()
	s, fs := ParseStory("die-toepferei.md", goodStory)
	if s == nil || len(fs) > 0 {
		t.Fatalf("the story: %v", fs)
	}
	tr, fs := ParseTranslation("die-toepferei.en.md", strings.ReplaceAll(src, "STAND", originalState(s)))
	if tr == nil {
		return s, nil, fs
	}
	return s, tr, append(fs, w.CheckTranslation(tr, map[string]*Story{s.Schluessel: s})...)
}

func TestTranslationFileNames(t *testing.T) {
	for name, want := range map[string][2]string{
		"die-toepferei.en.md":      {"die-toepferei", "en"},
		"die-toepferei.pt-BR.md":   {"die-toepferei", "pt-BR"},
		"die-toepferei.zh-Hans.md": {"die-toepferei", "zh-Hans"},
	} {
		key, code, ok := translationFile(name)
		if !ok || key != want[0] || code != want[1] {
			t.Errorf("%s = %q %q %v", name, key, code, ok)
		}
	}
	for _, name := range []string{"die-toepferei.md", "die-toepferei.EN.md", "die-toepferei.english.md", "Die-Toepferei.en.md", "die-toepferei.en.txt"} {
		if _, _, ok := translationFile(name); ok {
			t.Errorf("%s is no translation", name)
		}
	}
}

func TestParseTranslationReadsTheHead(t *testing.T) {
	tr, fs := ParseTranslation("die-toepferei.en.md", goodTranslation)
	if len(fs) > 0 {
		t.Fatalf("findings: %v", fs)
	}
	if tr.Schluessel != "die-toepferei" || tr.Sprache != "en" || tr.Titel != "The pottery" || tr.Status != "fertig" || tr.Stand != "STAND" {
		t.Errorf("translation = %+v", tr)
	}
	if len(tr.Orte) != 1 || tr.Orte[0].Ort != "lindenau" || tr.Orte[0].Jahr != 0 || tr.Orte[0].Text != "Karl takes over the pottery." {
		t.Errorf("orte = %+v", tr.Orte)
	}
	if len(tr.Bilder) != 1 || tr.Bilder[0].Datei != "fotos/toepferei-1985.jpg" || tr.Bilder[0].Text != "The pottery in 1985." {
		t.Errorf("bilder = %+v", tr.Bilder)
	}
	if !strings.HasPrefix(strings.TrimSpace(tr.Body), "Otto Neumann married in 1921.") || tr.BodyLine != 14 {
		t.Errorf("body line %d: %q", tr.BodyLine, tr.Body)
	}
}

func TestParseTranslationRefusesABadHead(t *testing.T) {
	bad := strings.NewReplacer(
		"sprache: en", "sprache: es",
		"titel: The pottery\n", "art: muster\n",
		"status: fertig", "status: veraltet",
		"stand: {original: STAND}", "stand: {ged: abc}",
		"  - {ort: lindenau, text: \"Karl takes over the pottery.\"}", "  - {ort: lindenau}",
	).Replace(goodTranslation)
	_, fs := ParseTranslation("die-toepferei.en.md", bad)
	got := findingTexts(fs, kindError)
	for _, want := range []string{"sprache es does not match the file name die-toepferei.en.md", "unknown field art", "titel is missing",
		"status veraltet", "stand.original is missing", "orte: every place needs ort and text"} {
		if !strings.Contains(got, want) {
			t.Errorf("no finding %q in:\n%s", want, got)
		}
	}
	if _, fs := ParseTranslation("andere.en.md", goodTranslation); !strings.Contains(findingTexts(fs, kindError), "schluessel die-toepferei does not match the file name andere.en.md") {
		t.Errorf("the key and the file name: %v", fs)
	}
}

func TestReadStoriesLeavesTheTranslationsToReadTranslations(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{"die-toepferei.md": goodStory, "die-toepferei.en.md": goodTranslation, "die-toepferei.english.md": goodTranslation} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stories, fs, err := ReadStories(dir)
	if err != nil || len(fs) > 0 || len(stories) != 1 {
		t.Fatalf("stories: %v %v %d", err, fs, len(stories))
	}
	trs, fs, err := ReadTranslations(dir)
	if err != nil || len(trs) != 1 || trs[0].File != "die-toepferei.en.md" {
		t.Fatalf("translations: %v %+v", err, trs)
	}
	if got := findingTexts(fs, kindError); !strings.Contains(got, "die-toepferei.english.md: a story is <schluessel>.md, a translation <schluessel>.<code>.md") {
		t.Errorf("a file that is neither: %s", got)
	}
}

func TestCheckTranslationPassesAGoodOne(t *testing.T) {
	_, tr, fs := translated(t, storyWorld(t), goodTranslation)
	if len(fs) > 0 {
		t.Fatalf("findings: %v", fs)
	}
	if tr.Stale {
		t.Error("stale")
	}
	if lang.Code != "de" {
		t.Errorf("the check left the language at %s", lang.Code)
	}
}

func TestCheckTranslationNeedsItsStoryAnotherLanguageAndAPack(t *testing.T) {
	w := storyWorld(t)
	tr, _ := ParseTranslation("die-toepferei.en.md", goodTranslation)
	if got := findingTexts(w.CheckTranslation(tr, map[string]*Story{}), kindError); !strings.Contains(got, "no story die-toepferei") {
		t.Errorf("without its story: %s", got)
	}
	s, _ := ParseStory("die-toepferei.md", goodStory)
	stories := map[string]*Story{s.Schluessel: s}
	same, _ := ParseTranslation("die-toepferei.de.md", strings.Replace(goodTranslation, "sprache: en", "sprache: de", 1))
	if got := findingTexts(w.CheckTranslation(same, stories), kindError); !strings.Contains(got, "sprache de is the language the stories are written in") {
		t.Errorf("the stories' own language: %s", got)
	}
	french, _ := ParseTranslation("die-toepferei.fr.md", strings.Replace(goodTranslation, "sprache: en", "sprache: fr", 1))
	if got := findingTexts(w.CheckTranslation(french, stories), kindError); !strings.Contains(got, "no language pack tools/lang/fr.md") {
		t.Errorf("a language without a pack: %s", got)
	}
	british, _ := ParseTranslation("die-toepferei.en-GB.md", strings.Replace(strings.Replace(goodTranslation, "sprache: en", "sprache: en-GB", 1), "STAND", originalState(s), 1))
	if fs := w.CheckTranslation(british, stories); len(fs) > 0 {
		t.Errorf("a region of a language is checked with the pack of the language: %v", fs)
	}
}

func TestCheckTranslationHoldsTheTextToTheStory(t *testing.T) {
	w := storyWorld(t)
	for name, c := range map[string]struct{ old, new, kind, want string }{
		"a year the story does not anchor":  {"In 1985 Karl married", "In 1986 Karl married", kindError, "die-toepferei.en.md:21: year 1986 hangs on no anchor"},
		"a name no anchored person bears":   {"and the Neumanns stayed potters", "and the Lindners came", kindError, "name Lindners: a surname of the tree"},
		"a research word of its language":   {"The pottery burnt down in 1932", "The index says the pottery burnt down in 1932", kindError, `research word "index" (tools/lang/en.md`},
		"the reader addressed":              {"many gave up.", "many gave up, as you know.", kindError, `address "you"`},
		"another picture":                   {"](bilder/toepferei-1985.jpg)", "](bilder/andere.jpg)", kindError, "pictures: the translation shows bilder/andere.jpg, the story bilder/toepferei-1985.jpg"},
		"a picture left out":                {"![The pottery in 1985.](bilder/toepferei-1985.jpg)\n\n", "", kindError, "pictures: the translation shows none, the story bilder/toepferei-1985.jpg"},
		"a paragraph left out":              {"\n\nIn 1985 Karl married Berta Kraus, and the Neumanns stayed potters.\n", "\n", kindWarning, "2 paragraphs, the story has 3"},
		"a link to a story that is not":     {"many gave up.", "many gave up ([more](G:gibt-es-nicht)).", kindError, "link to G:gibt-es-nicht: no story with this schluessel"},
		"a note at a place the story lacks": {"{ort: lindenau, text:", "{ort: bahnhof, text:", kindError, "orte: bahnhof is not a place of the story"},
		"a note in a year the story lacks":  {"{ort: lindenau, text:", "{ort: lindenau, jahr: 1999, text:", kindError, "orte: lindenau 1999 is not a place of the story"},
		"a caption for a picture not there": {"datei: fotos/toepferei-1985.jpg", "datei: fotos/andere.jpg", kindError, "bilder: fotos/andere.jpg is not a picture of the story"},
	} {
		if !strings.Contains(goodTranslation, c.old) {
			t.Fatalf("%s: the fixture lacks %q", name, c.old)
		}
		_, _, fs := translated(t, w, strings.Replace(goodTranslation, c.old, c.new, 1))
		if got := findingTexts(fs, c.kind); !strings.Contains(got, c.want) {
			t.Errorf("%s: no %s %q in:\n%v", name, c.kind, c.want, fs)
		}
	}
}

func TestCheckTranslationWantsTheOriginNoteWhereTheStoryWritesItsOwn(t *testing.T) {
	w := storyWorld(t)
	s, _ := ParseStory("die-toepferei.md", strings.Replace(goodStory, "erinnert_von: []", "erinnert_von: []\nherkunft: So steht es im Kirchenbuch.", 1))
	if s == nil || s.Herkunft == "" {
		t.Fatal("the story has no herkunft")
	}
	stories := map[string]*Story{s.Schluessel: s}
	src := strings.Replace(goodTranslation, "STAND", originalState(s), 1)
	without, _ := ParseTranslation("die-toepferei.en.md", src)
	if got := findingTexts(w.CheckTranslation(without, stories), kindWarning); !strings.Contains(got, "herkunft: the story says in its own words where it comes from") {
		t.Errorf("no warning: %s", got)
	}
	with, fs := ParseTranslation("die-toepferei.en.md", strings.Replace(src, "kurz: Karl", "herkunft: So the church register has it.\nkurz: Karl", 1))
	if fs = append(fs, w.CheckTranslation(with, stories)...); len(fs) > 0 {
		t.Errorf("findings: %v", fs)
	}
	if got := w.version(s, with).Herkunft; got != "So the church register has it." {
		t.Errorf("herkunft = %q", got)
	}
	if got := w.version(s, without).Herkunft; got != "" {
		t.Errorf("a note the story wrote itself is not made up in another language: %q", got)
	}
}

func TestCheckTranslationWhatAQuotationSaysIsNotTheStorySpeaking(t *testing.T) {
	if _, _, fs := translated(t, storyWorld(t), goodTranslation); strings.Contains(findingTexts(fs, kindError), "address") {
		t.Errorf("“you shall be a potter” is a quotation: %v", fs)
	}
}

// A story that was changed leaves its translation behind: that is said once, as STALE. What the
// translation lacks since (a new picture, a new paragraph, a year the story now names) is no
// error of its own: the run that changed the story must not fail on it, nor the import.
func TestAStaleTranslationIsOnlyStale(t *testing.T) {
	w := storyWorld(t)
	s, _ := ParseStory("die-toepferei.md", strings.Replace(goodStory, "1985 heiratete Karl",
		"![Karl erzählt.](https://youtu.be/aB3_dE-6gH9)\n\nEin neuer Absatz.\n\n1985 heiratete Karl", 1))
	before, _ := ParseStory("die-toepferei.md", goodStory)
	tr, _ := ParseTranslation("die-toepferei.en.md", strings.ReplaceAll(goodTranslation, "STAND", originalState(before)))
	fs := w.CheckTranslation(tr, map[string]*Story{s.Schluessel: s})
	if !tr.Stale || len(fs) != 1 || fs[0].Kind != kindStale {
		t.Errorf("stale %v, findings: %v", tr.Stale, fs)
	}
	// brought up to the story's state without its new picture, it is held to the story again
	tr, _ = ParseTranslation("die-toepferei.en.md", strings.ReplaceAll(goodTranslation, "STAND", originalState(s)))
	if got := findingTexts(w.CheckTranslation(tr, map[string]*Story{s.Schluessel: s}), kindError); !strings.Contains(got, "pictures: the translation shows") {
		t.Errorf("a translation that claims the story's state: %s", got)
	}
}

func TestCheckTranslationIsStaleWhenTheStoryChanged(t *testing.T) {
	w := storyWorld(t)
	s, tr, fs := translated(t, w, strings.Replace(goodTranslation, "stand: {original: STAND}", "stand: {original: 000000000000}", 1))
	want := "the story changed since this translation was made (stand.original 000000000000, now " + originalState(s) + ")"
	if got := findingTexts(fs, kindStale); !strings.Contains(got, want) || !tr.Stale {
		t.Errorf("stale %v, findings: %v", tr.Stale, fs)
	}
	if findingTexts(fs, kindError) != "" {
		t.Errorf("staleness is no error: %v", fs)
	}
	// the state is the words of the story: a changed text, title or caption moves it, a changed anchor does not
	changed := *s
	changed.Body = strings.Replace(s.Body, "heiratete 1921", "heiratete im Jahr 1921", 1)
	anchors := *s
	anchors.Gewicht, anchors.Belege, anchors.Status = 3, nil, "entwurf"
	if originalState(&changed) == originalState(s) || originalState(&anchors) != originalState(s) {
		t.Errorf("state: text %s, anchors %s, story %s", originalState(&changed), originalState(&anchors), originalState(s))
	}
}

// loadTranslated writes the good story with translations into a folder and loads it.
func loadTranslated(t *testing.T, w *StoryWorld, files map[string]string) ([]*Story, []Finding, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "geschichten")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s, _ := ParseStory("die-toepferei.md", goodStory)
	files["die-toepferei.md"] = goodStory
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.ReplaceAll(src, "STAND", originalState(s))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stories, fs, err := LoadStories(dir, w)
	if err != nil {
		t.Fatal(err)
	}
	return stories, fs, dir
}

func TestWriteStoriesCarriesTheTranslations(t *testing.T) {
	w := storyWorld(t)
	spanish := strings.NewReplacer("sprache: en", "sprache: es", "titel: The pottery", "titel: La alfarería",
		"“you shall be a potter”", "«serás alfarero»", "and the Neumanns stayed potters", "y los Neumann siguieron").Replace(goodTranslation)
	stories, fs, _ := loadTranslated(t, w, map[string]string{"die-toepferei.en.md": goodTranslation, "die-toepferei.es.md": spanish})
	if len(fs) > 0 || len(stories) != 1 || len(stories[0].Translations) != 2 {
		t.Fatalf("load: %v, %d stories", fs, len(stories))
	}
	out := filepath.Join(t.TempDir(), "build")
	if err := w.WriteStories(stories, nil, out); err != nil {
		t.Fatal(err)
	}
	var entries []struct {
		Sprache  string                     `json:"sprache"`
		Sprachen map[string]json.RawMessage `json:"sprachen"`
	}
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(out, "geschichten.json"))), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Sprache != "de" || len(entries[0].Sprachen) != 2 {
		t.Fatalf("entries = %+v", entries)
	}
	want := `{"titel":"The pottery","untertitel":"A potter and his father","kurz":"Karl Neumann becomes a potter like his father Otto.",` +
		`"woerter":50,"text":"texte/die-toepferei.en.html","bild":{"text":"The pottery in 1985."},"orte":[{"ort":"lindenau","text":"Karl takes over the pottery."}]}`
	var english bytes.Buffer
	if err := json.Compact(&english, entries[0].Sprachen["en"]); err != nil {
		t.Fatal(err)
	}
	if got := english.String(); got != want {
		t.Errorf("en =\n%s\nwant\n%s", got, want)
	}
	html := readFile(t, filepath.Join(out, "texte", "die-toepferei.en.html"))
	for _, want := range []string{"<p>Otto Neumann married in 1921.", "“you shall be a potter”",
		`<figure><img src="bilder/toepferei-1985.jpg" alt="The pottery in 1985."><figcaption>The pottery in 1985.</figcaption></figure>`} {
		if !strings.Contains(html, want) {
			t.Errorf("html lacks %q:\n%s", want, html)
		}
	}
	if !strings.Contains(readFile(t, filepath.Join(out, "texte", "die-toepferei.es.html")), "«serás alfarero»") {
		t.Error("the Spanish text is not there")
	}
	if !strings.Contains(readFile(t, filepath.Join(out, "texte", "die-toepferei.html")), "Otto Neumann heiratete 1921.") {
		t.Error("the story's own text is gone")
	}
}

func TestWriteStoriesLeavesOutDraftsAndStaleTranslations(t *testing.T) {
	w := storyWorld(t)
	draft := strings.Replace(goodTranslation, "status: fertig", "status: entwurf", 1)
	stale := strings.NewReplacer("sprache: en", "sprache: es", "stand: {original: STAND}", "stand: {original: 000000000000}").Replace(goodTranslation)
	stories, fs, _ := loadTranslated(t, w, map[string]string{"die-toepferei.en.md": draft, "die-toepferei.es.md": stale})
	if findingTexts(fs, kindError) != "" || findingTexts(fs, kindStale) == "" {
		t.Fatalf("load: %v", fs)
	}
	out := filepath.Join(t.TempDir(), "build")
	if err := w.WriteStories(stories, nil, out); err != nil {
		t.Fatal(err)
	}
	js := readFile(t, filepath.Join(out, "geschichten.json"))
	if !strings.Contains(js, `"sprache": "de"`) || strings.Contains(js, `"sprachen"`) {
		t.Errorf("a story without a finished translation names its language and no translations:\n%s", js)
	}
	for _, name := range []string{"die-toepferei.en.html", "die-toepferei.es.html"} {
		if _, err := os.Stat(filepath.Join(out, "texte", name)); err == nil {
			t.Errorf("%s was written", name)
		}
	}
}

func TestWriteStoriesTellsWhereAStoryComesFromInTheLanguageOfTheTranslation(t *testing.T) {
	w := storyWorld(t)
	remembered := strings.NewReplacer("grundlage: belegt", "grundlage: gemischt", "erinnert_von: []", `erinnert_von: ["@S2@"]`).Replace(goodStory)
	s, fs := ParseStory("die-toepferei.md", remembered)
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	tr, fs := ParseTranslation("die-toepferei.en.md", strings.Replace(goodTranslation, "STAND", originalState(s), 1))
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	german, english := w.Herkunft(s), w.version(s, tr).Herkunft
	if german == "" || english == "" || german == english || !strings.Contains(english, "Anna Neumann") {
		t.Errorf("herkunft: %q, in English %q", german, english)
	}
	if lang.Code != "de" {
		t.Errorf("the language was left at %s", lang.Code)
	}
}

func TestLoadStoriesChecksTheTranslations(t *testing.T) {
	w := storyWorld(t)
	_, fs, _ := loadTranslated(t, w, map[string]string{
		"die-toepferei.en.md": strings.Replace(goodTranslation, "In 1985 Karl married", "In 1986 Karl married", 1),
		"niemand.en.md":       strings.Replace(goodTranslation, "schluessel: die-toepferei", "schluessel: niemand", 1),
	})
	got := findingTexts(fs, kindError)
	for _, want := range []string{"die-toepferei.en.md:21: year 1986", "niemand.en.md: no story niemand"} {
		if !strings.Contains(got, want) {
			t.Errorf("no finding %q in:\n%s", want, got)
		}
	}
}

// A new translation names the state of the story it is made from: the tool says which that is.
func TestOriginalStateOfAStoryInItsFolder(t *testing.T) {
	_, dir := storyFiles(t, map[string]string{"die-toepferei.md": goodStory})
	s, _ := ParseStory("die-toepferei.md", goodStory)
	got, err := originalStateOf(dir, "die-toepferei")
	if err != nil || got != originalState(s) || len(got) != 12 {
		t.Errorf("state = %q, %v", got, err)
	}
	if _, err := originalStateOf(dir, "niemand"); err == nil || !strings.Contains(err.Error(), "no story niemand") {
		t.Errorf("a story that is not there: %v", err)
	}
	if _, err := originalStateOf(dir, "../familie"); err == nil {
		t.Error("a key is a key, not a path")
	}
}

// The invented family of example/ carries one translation, so that make example runs one through
// the check and the export. It must stay a translation of the story as it is. The example is the
// framework's: a research folder has the tools without it, and there is nothing to hold then.
func TestTheExampleTranslationIsMadeFromTheExampleStory(t *testing.T) {
	dir := filepath.Join("..", "example", "geschichten")
	if _, err := os.Stat(dir); err != nil {
		t.Skip("no ../example here: this copy of the tools lies in a research folder")
	}
	stories, fs, err := ReadStories(dir)
	if err != nil || len(fs) > 0 || len(stories) != 1 {
		t.Fatalf("stories: %v %v", err, fs)
	}
	trs, fs, err := ReadTranslations(dir)
	if err != nil || len(fs) > 0 || len(trs) != 1 {
		t.Fatalf("translations: %v %v", err, fs)
	}
	if trs[0].Schluessel != stories[0].Schluessel || trs[0].Stand != originalState(stories[0]) {
		t.Errorf("stand.original %s, the story is at %s: bring example/geschichten/%s up to the story", trs[0].Stand, originalState(stories[0]), trs[0].File)
	}
}

// --- a booklet or a poster for readers of another language (make booklet LANG=<code>) ---

// readerStory loads the good story with a translation and gives it as a reader of `code` gets it.
func readerStory(t *testing.T, w *StoryWorld, files map[string]string, code string) *Story {
	t.Helper()
	stories, fs, _ := loadTranslated(t, w, files)
	if findingTexts(fs, kindError) != "" || len(stories) != 1 {
		t.Fatalf("load: %v", fs)
	}
	pack, err := packFor(code)
	if err != nil {
		t.Fatal(err)
	}
	return w.forReader(stories, code, pack)[0]
}

func TestForReaderTakesTheWordsOfTheFinishedTranslation(t *testing.T) {
	w := storyWorld(t)
	s := readerStory(t, w, map[string]string{"die-toepferei.en.md": goodTranslation}, "en")
	if s.Titel != "The pottery" || s.Untertitel != "A potter and his father" || s.Kurz != "Karl Neumann becomes a potter like his father Otto." {
		t.Errorf("head: %q %q %q", s.Titel, s.Untertitel, s.Kurz)
	}
	if !strings.Contains(s.Body, "Otto Neumann married in 1921.") || strings.Contains(s.Body, "heiratete") {
		t.Errorf("body: %s", s.Body)
	}
	if s.Orte[0].Text != "Karl takes over the pottery." || s.Orte[0].Ort != "lindenau" || s.Orte[0].Jahr != 1985 {
		t.Errorf("the note at the place is the translation's, the place and its year the story's: %+v", s.Orte)
	}
	if s.Bilder[0].Text != "The pottery in 1985." || s.Bilder[0].Datei != "fotos/toepferei-1985.jpg" {
		t.Errorf("the caption is the translation's, the picture the story's: %+v", s.Bilder)
	}
	if s.Schluessel != "die-toepferei" || s.Art != "muster" || len(s.Personen) != 3 || s.Von != "1921" {
		t.Errorf("what the story is anchored at stays: %+v", s)
	}
	if s.TextLang != "en" {
		t.Errorf("the text says which language it is in: %q", s.TextLang)
	}
}

func TestForReaderLeavesAStoryWithoutAFinishedTranslationAsItWasWritten(t *testing.T) {
	w := storyWorld(t)
	draft := strings.Replace(goodTranslation, "status: fertig", "status: entwurf", 1)
	stale := strings.Replace(goodTranslation, "stand: {original: STAND}", "stand: {original: 000000000000}", 1)
	for name, files := range map[string]map[string]string{
		"none": {}, "a draft": {"die-toepferei.en.md": draft}, "a stale one": {"die-toepferei.en.md": stale},
		"another language": {"die-toepferei.es.md": strings.Replace(goodTranslation, "sprache: en", "sprache: es", 1)},
	} {
		s := readerStory(t, w, files, "en")
		if s.Titel != "Die Töpferei" || !strings.Contains(s.Body, "heiratete 1921") || s.TextLang != "" {
			t.Errorf("%s: %q, text language %q", name, s.Titel, s.TextLang)
		}
	}
}

func TestForReaderARegionReadsTheTranslationOfItsLanguage(t *testing.T) {
	w := storyWorld(t)
	if s := readerStory(t, w, map[string]string{"die-toepferei.en.md": goodTranslation}, "en-GB"); s.Titel != "The pottery" {
		t.Errorf("en-GB reads en: %q", s.Titel)
	}
	british := strings.Replace(goodTranslation, "sprache: en", "sprache: en-GB", 1)
	if s := readerStory(t, w, map[string]string{"die-toepferei.en-GB.md": british}, "en"); s.Titel != "The pottery" {
		t.Errorf("en reads en-GB when there is no other: %q", s.Titel)
	}
}

func TestForReaderSaysWhereAStoryComesFromInTheLanguageOfItsText(t *testing.T) {
	w := storyWorld(t)
	remembered := strings.NewReplacer("grundlage: belegt", "grundlage: gemischt", "erinnert_von: []", `erinnert_von: ["@S2@"]`).Replace(goodStory)
	orig, _ := ParseStory("die-toepferei.md", remembered)
	tr, _ := ParseTranslation("die-toepferei.en.md", strings.Replace(goodTranslation, "STAND", originalState(orig), 1))
	english, err := packFor("en")
	if err != nil {
		t.Fatal(err)
	}
	german := w.Herkunft(orig)

	translated := *orig
	translated.Translations = []*Translation{tr}
	got := w.forReader([]*Story{&translated}, "en", english)[0]
	if got.Herkunft == "" || got.Herkunft == german || !strings.Contains(got.Herkunft, "Anna Neumann") {
		t.Errorf("a translated story: %q (German: %q)", got.Herkunft, german)
	}
	alone := *orig
	if got := w.forReader([]*Story{&alone}, "en", english)[0]; got.Herkunft != german {
		t.Errorf("a story left as written keeps the sentence in its own language: %q, want %q", got.Herkunft, german)
	}
	if lang.Code != "de" {
		t.Errorf("the language was left at %s", lang.Code)
	}
}

func TestTheBookletLinksNoWordsOfTheLexiconInATranslatedText(t *testing.T) {
	w := storyWorld(t)
	stories, fs, _ := loadTranslated(t, w, map[string]string{"die-toepferei.en.md": strings.Replace(goodTranslation, "The pottery burnt down", "The Töpferei burnt down", 1)})
	if findingTexts(fs, kindError) != "" {
		t.Fatal(fs)
	}
	english, _ := packFor("en")
	lex := []*LexEntry{{Schluessel: "toepferei", Begriff: "Töpferei", Body: "Eine Töpferei brennt Ton."}}
	hb := heftBuilder{lex: lex, names: w.names, herkunft: func(*Story) string { return "" }, place: func(string) string { return "Lindenau" },
		picture: func(datei string, max int) (string, error) { return "bilder/" + filepath.Base(datei), nil }}
	inGerman, words, err := hb.build(stories, stories)
	if err != nil || len(words) != 1 || !strings.Contains(string(inGerman[0].Body), `href="#l-toepferei"`) {
		t.Fatalf("the story as written links the word: %v, %d words, %s", err, len(words), inGerman[0].Body)
	}
	readers := w.forReader(stories, "en", english)
	inEnglish, words, err := hb.build(readers, readers)
	if err != nil || len(words) != 0 || strings.Contains(string(inEnglish[0].Body), `href="#l-toepferei"`) {
		t.Errorf("the lexicon explains words of the stories' own language: %v, %d words, %s", err, len(words), inEnglish[0].Body)
	}
	if !strings.Contains(string(inEnglish[0].Body), "The Töpferei burnt down in 1932") {
		t.Errorf("the translated text: %s", inEnglish[0].Body)
	}
}

// a translation without a status of its own follows its story: wherever the story is shown, it is
func TestATranslationWithoutAStatusFollowsItsStory(t *testing.T) {
	w := storyWorld(t)
	inherits := strings.Replace(goodTranslation, "status: fertig\n", "", 1)
	tr, fs := ParseTranslation("die-toepferei.en.md", inherits)
	if len(fs) > 0 || tr == nil || tr.Status != "" {
		t.Fatalf("a head without status: %+v, %v", tr, fs)
	}
	stories, fs, _ := loadTranslated(t, w, map[string]string{"die-toepferei.en.md": inherits})
	if findingTexts(fs, kindError) != "" {
		t.Fatalf("load: %v", fs)
	}
	out := filepath.Join(t.TempDir(), "build")
	if err := w.WriteStories(stories, nil, out); err != nil {
		t.Fatal(err)
	}
	if js := readFile(t, filepath.Join(out, "geschichten.json")); !strings.Contains(js, `"sprachen"`) {
		t.Errorf("the translation is not carried:\n%s", js)
	}
	if _, err := os.Stat(filepath.Join(out, "texte", "die-toepferei.en.html")); err != nil {
		t.Errorf("the text of the translation: %v", err)
	}
}

// A Spanish tree with an accented surname (Martínez): a German translation that quotes it
// unaccented from a parish book must not report it as a name without an anchored person.
// The surname was folded with the folder's (Spanish) pack when the StoryWorld was built;
// under the German pack foldName does not fold í→i, so the word and the allowed set must
// be folded with the same pack (the folder's) as the surnames.
func TestCheckTranslationDoesNotMisreportAnAccentedSurname(t *testing.T) {
	ged := strings.Replace(storyGed, "1 NAME Karl /Neumann/", "1 NAME Karl /Martínez/", 1)
	ged = strings.Replace(ged, "1 NAME Hugo /Lindner/", "1 NAME Hugo /Martínez/", 1)
	withLanguage(mustLanguage("es"), func() {
		w, err := NewStoryWorld(StoryInputs{GED: ged, Chains: storyChains, Zeitbilder: storyZeitbilder,
			Prompt: storyPrompt, Epochen: testEpochen, Places: storyPlaces, Urkunden: storyWorld(t).urkunden,
			Old: func(string, string) (string, error) { return ged, nil }})
		if err != nil {
			t.Fatal(err)
		}
		if !w.surnames["martinez"] {
			t.Fatal("Martínez is not in the surnames as martinez")
		}
		story := strings.ReplaceAll(goodStory, "Neumann", "Martínez")
		s, sfs := ParseStory("die-toepferei.md", story)
		if s == nil || len(sfs) > 0 {
			t.Fatalf("the story: %v", sfs)
		}
		translation := strings.ReplaceAll(goodTranslation, "Neumann", "Martínez")
		translation = strings.Replace(translation, "Otto is said to have told him.",
			"«Polonia Martinez muger de Ju.o Muñoz», the register said. Otto is said to have told him.", 1)
		translation = strings.ReplaceAll(translation, "STAND", originalState(s))
		translation = strings.Replace(translation, "sprache: en", "sprache: de", 1)
		tr, pfs := ParseTranslation("die-toepferei.de.md", translation)
		if tr == nil {
			t.Fatalf("parse: %v", pfs)
		}
		cfs := w.CheckTranslation(tr, map[string]*Story{s.Schluessel: s})
		for _, f := range append(pfs, cfs...) {
			if strings.Contains(f.Text, "name Martinez") || strings.Contains(f.Text, "name Martínez") {
				t.Errorf("Martinez is the unaccented spelling of an anchored person's surname, not a stranger:\n%s",
					findingTexts(append(pfs, cfs...), kindError))
			}
		}
	})
	if lang.Code != "de" {
		t.Errorf("the check left the language at %s", lang.Code)
	}
}
