package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The last lines of a run are what make targets, scripts and prompts read. These
// tests run the steps of main on files and look at what they print.

// printed runs a step and returns what it wrote to standard output.
func printed(t *testing.T, run func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	out := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		out <- string(b)
	}()
	defer func() { os.Stdout = old }()
	run()
	w.Close()
	return <-out
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const storyOrte = `{"type": "FeatureCollection", "features": [
 {"type": "Feature", "geometry": {"type": "Point", "coordinates": [11.4, 51.4]},
  "properties": {"id": "lindenau", "name": "Lindenau (Musterkreis)", "name_heute": "Lindenau, Musterkreis"}}
]}`

// storyFiles writes the sources of the story check into a directory that is no
// git repository: the state at stand.ged cannot be read there.
func storyFiles(t *testing.T, stories map[string]string) (storySources, string) {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"familie.ged": storyGed, "BEWEISKETTEN.md": storyChains, "ZEITBILDER.md": storyZeitbilder,
		"epochen.tsv": testEpochen, "GESCHICHTEN-PROMPT.md": storyPrompt, "orte.geojson": storyOrte,
		"urkunden/fotos/toepferei-1985.jpg": "bild",
	})
	if err := os.MkdirAll(filepath.Join(dir, "geschichten"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, filepath.Join(dir, "geschichten"), stories)
	at := func(name string) string { return filepath.Join(dir, name) }
	return storySources{ged: at("familie.ged"), ketten: at("BEWEISKETTEN.md"), zeitbilder: at("ZEITBILDER.md"),
		epochen: at("epochen.tsv"), prompt: at("GESCHICHTEN-PROMPT.md"), orte: at("orte.geojson"),
		urkunden: at("urkunden"), repo: dir}, at("geschichten")
}

func TestStoryCheckPrintsFindingsAndTotals(t *testing.T) {
	si, dir := storyFiles(t, map[string]string{"die-toepferei.md": goodStory})
	var err error
	out := printed(t, func() { _, _, err = loadCheckedStories(si, dir, "") })
	if !strings.Contains(out, "ERROR die-toepferei.md: stand.ged alt: the state cannot be read (") {
		t.Errorf("the finding is not printed:\n%s", out)
	}
	if !strings.HasSuffix(out, "\n1 stories: 1 errors, 0 warnings, 0 stale\n") {
		t.Errorf("last line of the check:\n%s", out)
	}
	if err == nil || err.Error() != "1 errors in the stories (GESCHICHTEN-PROMPT.md)" {
		t.Errorf("err = %v", err)
	}
}

func TestStoryCheckOfOneStoryNeedsThatStory(t *testing.T) {
	si, dir := storyFiles(t, map[string]string{"die-toepferei.md": goodStory})
	var err error
	printed(t, func() { _, _, err = loadCheckedStories(si, dir, "gibt-es-nicht") })
	if err == nil || err.Error() != "no story gibt-es-nicht in "+dir {
		t.Errorf("err = %v", err)
	}
}

func TestLexiconCheckPrintsFindingsAndTotals(t *testing.T) {
	w := storyWorld(t)
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"buedner.md": strings.Replace(lexBüdner, "geschichten: [die-toepferei]\n", "", 1),
	})
	var err error
	out := printed(t, func() { _, err = loadCheckedLexicon(w, dir, nil) })
	if err != nil || !strings.HasPrefix(out, "WARNING lexikon/buedner.md: ") || !strings.HasSuffix(out, "\n1 lexicon entries: 0 errors, 1 warnings\n") {
		t.Errorf("err = %v, printed:\n%s", err, out)
	}
	writeFiles(t, dir, map[string]string{"buedner.md": lexBüdner})
	out = printed(t, func() { _, err = loadCheckedLexicon(w, dir, nil) })
	if !strings.HasSuffix(out, "\n1 lexicon entries: 1 errors, 0 warnings\n") {
		t.Errorf("printed:\n%s", out)
	}
	if err == nil || err.Error() != "1 errors in the lexicon (GESCHICHTEN-PROMPT.md, Lexikon)" {
		t.Errorf("err = %v", err)
	}
}

func TestStoriesAreWrittenForWebtrees(t *testing.T) {
	si, dir := storyFiles(t, nil)
	out := filepath.Join(t.TempDir(), "geschichten")
	var err error
	got := printed(t, func() { err = runStories(si, dir, filepath.Join(dir, "lexikon"), "", out) })
	want := "0 stories: 0 errors, 0 warnings, 0 stale\n" +
		"0 lexicon entries: 0 errors, 0 warnings\n" +
		out + " written: 0 stories, 3 epochs, 0 lexicon entries\n"
	if err != nil || got != want {
		t.Errorf("err = %v, printed:\n%s\nwant:\n%s", err, got, want)
	}
}

func TestImportSaysWhatItWroteAndCouldNotPlace(t *testing.T) {
	si, dir := storyFiles(t, nil)
	src := filepath.Dir(si.ged)
	writeFiles(t, src, map[string]string{"import.ged": importGed, "ketten.md": importChains, "places-import.geojson": importOrte,
		"METHODIK.md": "# Methodik\n\nText."})
	out := filepath.Join(src, "build", "familie-import.ged")
	var err error
	got := printed(t, func() {
		err = writeImport(filepath.Join(src, "import.ged"), filepath.Join(src, "ketten.md"), filepath.Join(src, "places-import.geojson"),
			[]string{filepath.Join(src, "METHODIK.md")}, si, dir, out)
	})
	want := "0 stories: 0 errors, 0 warnings, 0 stale\n" +
		out + " written: 3 notes, 3 links at 3 people, 4 places with coordinates (5 lines)\n" +
		"  0 RESN lines removed\n" +
		"  unknown ID in chain: K1:I99\n" +
		"  place is ambiguous: \"Doppelort\" -> doppel_a, doppel_b\n" +
		"  place without coordinates: \"Nirgendwo\"\n"
	if err != nil || got != want {
		t.Errorf("err = %v, printed:\n%s\nwant:\n%s", err, got, want)
	}
}

func TestLocationsSayWhereThePointsComeFrom(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"familie.ged": ged(plac("Altdorf, Gemeinde, Staat", "N50", "E10"), plac("Altdorf, Gemeinde, Staat", "N51", "E11"),
			plac("Altdorf, Gemeinde, Staat", "N51", "E11"), plac("Lindenau, Musterkreis", "", ""), plac("Irgendwo, Nirgendland", "", "")),
		"orte.geojson": storyOrte,
	})
	out := filepath.Join(dir, "build", "orte.geojson")
	var err error
	got := printed(t, func() {
		err = writeLocations(filepath.Join(dir, "familie.ged"), filepath.Join(dir, "orte.geojson"), out)
	})
	want := out + " written: 5 places (level 1: 2, level 2: 2, level 3: 1); MAP 1, orte.geojson 1, centre 3; without coordinates: 2\n" +
		"  different MAPs, took the most frequent: \"Altdorf, Gemeinde, Staat\"\n" +
		"  place without coordinates: \"Irgendwo, Nirgendland\"\n" +
		"  place without coordinates: \"Nirgendland\"\n"
	if err != nil || got != want {
		t.Errorf("err = %v, printed:\n%s\nwant:\n%s", err, got, want)
	}
}

func TestMaterialSaysWhatItWrote(t *testing.T) {
	dir, ms := writeMaterialFixture(t)
	files := map[string]string{"familie.ged": ms.GED, "orte.geojson": storyOrte, "geschichten/die-toepferei.md": goodStory}
	var stoff []string
	for _, f := range ms.Stoff {
		files[f.Name] = f.Text
		stoff = append(stoff, filepath.Join(dir, f.Name))
	}
	writeFiles(t, dir, files)
	out := filepath.Join(dir, "material")
	var err error
	got := printed(t, func() {
		err = writeMaterial(filepath.Join(dir, "familie.ged"), []string{"@I2@", "I4"}, stoff, filepath.Join(dir, "orte.geojson"),
			ms.Urkunden, filepath.Join(dir, "geschichten"), out)
	})
	want := out + " written: 2 people (plus 2 only named); stoff.md 10 sections, 107 words; " +
		"bilder.tsv 4 pictures (1 files missing); orte.json 2 places, 1 with coordinates; geschichten.tsv 1 stories\n"
	if err != nil || got != want {
		t.Errorf("err = %v, printed:\n%s\nwant:\n%s", err, got, want)
	}
}
