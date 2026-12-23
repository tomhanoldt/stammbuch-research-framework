package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Stories link to other stories: [Linktext](G:<schluessel>) in the text, and
// the head field verwandt for what the text does not name.

// linkedStories writes stories of the invented family into a folder and loads them.
func linkedStories(t *testing.T, w *StoryWorld, srcs map[string]string) ([]*Story, []Finding) {
	t.Helper()
	dir := t.TempDir()
	for f, src := range srcs {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stories, fs, err := LoadStories(dir, w)
	if err != nil {
		t.Fatal(err)
	}
	return stories, fs
}

func storyByKey(stories []*Story, key string) *Story {
	for _, s := range stories {
		if s.Schluessel == key {
			return s
		}
	}
	return nil
}

var brandStory = storySrc("der-brand", "szene", 3, "1932", "  - {id: \"@I4@\", rolle: haupt}\n", "", "Ottos Töpferei brannte 1932 ab.")

func TestParseStoryReadsVerwandt(t *testing.T) {
	src := strings.Replace(goodStory, "gewicht: 2\n", "verwandt: [der-brand, die-hochzeit]\ngewicht: 2\n", 1)
	s, fs := ParseStory("die-toepferei.md", src)
	if len(fs) > 0 {
		t.Fatalf("findings: %v", fs)
	}
	if strings.Join(s.Verwandt, " ") != "der-brand die-hochzeit" {
		t.Errorf("verwandt = %v", s.Verwandt)
	}
	_, fs = ParseStory("die-toepferei.md", strings.Replace(goodStory, "gewicht: 2\n", "verwandt: [Der Brand]\ngewicht: 2\n", 1))
	if got := findingTexts(fs, kindError); !strings.Contains(got, "verwandt \"Der Brand\"") {
		t.Errorf("errors:\n%s", got)
	}
}

func TestCheckLinksBetweenStories(t *testing.T) {
	w := storyWorld(t)
	good := strings.Replace(goodStory, "1985 heiratete Karl Berta Kraus", "1985 heiratete Karl Berta Kraus, Jahre nach [dem Brand](G:der-brand)", 1)
	stories, fs := linkedStories(t, w, map[string]string{"die-toepferei.md": good, "der-brand.md": brandStory})
	if len(stories) != 2 || len(fs) > 0 {
		t.Fatalf("a link to an existing story is fine: %d stories, findings:\n%v", len(stories), fs)
	}

	bad := strings.NewReplacer(
		"1985 heiratete Karl Berta Kraus", "1985 heiratete Karl Berta Kraus, nach [dem Brand](G:der-brand), "+
			"[der Flut](G:die-kette-1977), [der Töpferei](G:die-toepferei), [dem Netz](https://example.org) und [dem Brand](G:der-brand)",
		"gewicht: 2\n", "verwandt: [die-toepferei, das-kettenhaus]\ngewicht: 2\n",
	).Replace(goodStory)
	_, fs = linkedStories(t, w, map[string]string{"die-toepferei.md": bad, "der-brand.md": brandStory})
	errs := findingTexts(fs, kindError)
	for _, want := range []string{
		"die-toepferei.md:37: link to G:die-kette-1977: no story with this schluessel",
		"die-toepferei.md:37: link to G:die-toepferei: a story does not link itself",
		"die-toepferei.md:37: link https://example.org: in the text only [text](G:<schluessel>) to another story",
		"die-toepferei.md: verwandt das-kettenhaus: no story with this schluessel",
		"die-toepferei.md: verwandt die-toepferei: a story is not related to itself",
	} {
		if !strings.Contains(errs, want) {
			t.Errorf("no finding %q in:\n%s", want, errs)
		}
	}
	// the target of a link is no word of the text: its year, its "Kette" pass
	for _, not := range []string{"year 1977", "Kette"} {
		if strings.Contains(errs, not) {
			t.Errorf("%s comes from a link target:\n%s", not, errs)
		}
	}
	if got := findingTexts(fs, kindWarning); !strings.Contains(got, "die-toepferei.md: 4 links to other stories: at most three") {
		t.Errorf("warnings:\n%s", got)
	}
}

func TestRelatedStories(t *testing.T) {
	w := storyWorld(t)
	karl := "  - {id: \"@I2@\", rolle: haupt}\n"
	srcs := map[string]string{
		// text links first, in their order, then verwandt, then the stories sharing a main person or an edge
		"die-toepferei.md": strings.NewReplacer(
			"1985 heiratete Karl Berta Kraus", "1985 heiratete Karl Berta Kraus, nach [dem Brand](G:der-brand) und [dem Garten](G:annas-garten)",
			"gewicht: 2\n", "verwandt: [der-nachbar, der-brand]\ngewicht: 2\n",
		).Replace(goodStory),
		"der-brand.md":    brandStory,
		"annas-garten.md": strings.Replace(rememberedStory, "Im Garten wuchsen", "Im Garten, erzählt sie, wuchsen", 1),
		"der-nachbar.md":  storySrc("der-nachbar", "leben", 1, "1950", "  - {id: \"@I6@\", rolle: haupt}\n", "", "Hugo wohnte nebenan."),
		// Karl is a main person of each: weight first, then the nearer time
		"karl-faehrt.md":   storySrc("karl-faehrt", "szene", 3, "1980", karl, "", "Karl fuhr nach Lindenau."),
		"karl-lernt.md":    storySrc("karl-lernt", "szene", 2, "1922", karl, "", "Karl lernte."),
		"karl-erbt.md":     storySrc("karl-erbt", "szene", 2, "1987", karl, "", "Karl erbte."),
		"karl-schweigt.md": storySrc("karl-schweigt", "szene", 1, "1985", karl, "", "Karl schwieg."),
		// the same couple, written the other way round, is the same edge; Berta is only beside Karl in die-toepferei
		"das-paar.md": storySrc("das-paar", "szene", 1, "1985", "  - {id: \"@I3@\", rolle: haupt}\n",
			"kanten: [\"@I3@=@I2@\"]\n", "Berta und Karl."),
	}
	stories, fs := linkedStories(t, w, srcs)
	if got := findingTexts(fs, kindError); got != "" {
		t.Fatalf("errors:\n%s", got)
	}
	rel := relatedStories(stories)
	if got := strings.Join(rel["die-toepferei"], " "); got != "der-brand annas-garten der-nachbar karl-faehrt karl-lernt" {
		t.Errorf("die-toepferei: %s", got)
	}
	if got := strings.Join(rel["das-paar"], " "); got != "die-toepferei" {
		t.Errorf("das-paar shares the couple with die-toepferei: %s", got)
	}
	if got := strings.Join(rel["karl-schweigt"], " "); got != "karl-faehrt karl-erbt karl-lernt die-toepferei" {
		t.Errorf("karl-schweigt: %s", got)
	}
	if got := rel["der-nachbar"]; len(got) != 0 {
		t.Errorf("Hugo shares nothing: %v", got)
	}

	out := filepath.Join(t.TempDir(), "build")
	if err := w.WriteStories(stories, nil, out); err != nil {
		t.Fatal(err)
	}
	var entries []struct {
		Schluessel string   `json:"schluessel"`
		Verwandt   []string `json:"verwandt"`
	}
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(out, "geschichten.json"))), &entries); err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Verwandt == nil {
			t.Errorf("%s: verwandt is a list, also when empty", e.Schluessel)
		}
		if e.Schluessel == "die-toepferei" && strings.Join(e.Verwandt, " ") != "der-brand annas-garten der-nachbar karl-faehrt karl-lernt" {
			t.Errorf("geschichten.json verwandt = %v", e.Verwandt)
		}
	}
	html := readFile(t, filepath.Join(out, "texte", "die-toepferei.html"))
	if !strings.Contains(html, `nach <a href="G:der-brand">dem Brand</a> und <a href="G:annas-garten">dem Garten</a>`) {
		t.Errorf("html:\n%s", html)
	}
	note := w.StoryNote(storyByKey(stories, "die-toepferei")).Text
	if !strings.Contains(note, "nach dem Brand und dem Garten") || strings.Contains(note, "G:") {
		t.Errorf("the shared note keeps the words, not the link:\n%s", note)
	}
}

func TestMaterialListsTheStories(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	s, fs := ParseStory("die-toepferei.md", strings.Replace(goodStory, "kurz: Karl Neumann wird Töpfer wie sein Vater Otto.",
		"kurz: >\n  Karl Neumann wird Töpfer\n  wie  sein Vater Otto.", 1))
	if s == nil {
		t.Fatalf("parse: %v", fs)
	}
	src.Stories = []*Story{s}
	out := filepath.Join(dir, "arbeit")
	if _, err := WriteMaterial([]string{"I2", "I4"}, src, out); err != nil {
		t.Fatal(err)
	}
	want := "schluessel\ttitel\tkurz\thauptpersonen\n" +
		"die-toepferei\tDie Töpferei\tKarl Neumann wird Töpfer wie sein Vater Otto.\t@I2@ Karl Neumann, @I4@ Otto Neumann\n"
	if got := readFile(t, filepath.Join(out, "geschichten.tsv")); got != want {
		t.Errorf("geschichten.tsv:\n%q\nwant\n%q", got, want)
	}
}
