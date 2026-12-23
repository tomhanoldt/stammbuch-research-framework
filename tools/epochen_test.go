package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testEpochen = "schluessel\tname\tvon\tbis\tregion\tkurz\n" +
	"kaiserreich\tKaiserreich\t1871\t1918\tDeutschland\tDas Deutsche Reich unter einem Kaiser.\n" +
	"weimarer-republik\tWeimarer Republik\t1918\t1933\tDeutschland\tDie erste deutsche Demokratie.\n" +
	"ddr\tDDR\t1949\t1990\tOstdeutschland\tDer Staat im Osten Deutschlands.\n" +
	"\n# eine Bemerkung\n"

func TestParseEpochsReadsTheList(t *testing.T) {
	es, err := ParseEpochs(testEpochen)
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 3 {
		t.Fatalf("epochs = %+v", es)
	}
	g := es[2]
	if g.Schluessel != "ddr" || g.Name != "DDR" || g.Von != 1949 || g.Bis != 1990 || g.Region != "Ostdeutschland" ||
		g.Kurz != "Der Staat im Osten Deutschlands." {
		t.Errorf("ddr = %+v", g)
	}
}

func TestParseEpochsRefusesBadLines(t *testing.T) {
	head := "schluessel\tname\tvon\tbis\tregion\tkurz\n"
	for want, src := range map[string]string{
		"epochen.tsv: the first line must be":                     "name\tvon\n",
		"epochen.tsv:2: 5 columns, expected 6":                    head + "a\tA\t1900\t1910\tDeutschland\n",
		`schluessel "Kaiser Reich": only a-z, 0-9 and hyphens`:    head + "Kaiser Reich\tKaiserreich\t1871\t1918\t\tKurz.\n",
		"epochen.tsv:2: von and bis are years":                    head + "a\tA\tum 1900\t1910\t\tKurz.\n",
		"epochen.tsv:2: bis 1910 is before von 1920":              head + "a\tA\t1920\t1910\t\tKurz.\n",
		"epochen.tsv:2: kurz is missing":                          head + "a\tA\t1900\t1910\t\t\n",
		"epochen.tsv:3: schluessel a is there twice":              head + "a\tA\t1900\t1910\t\tKurz.\na\tB\t1900\t1910\t\tKurz.\n",
		"epochen.tsv:3: name A is there twice":                    head + "a\tA\t1900\t1910\t\tKurz.\nb\tA\t1900\t1910\t\tKurz.\n",
		"epochen.tsv:2: name is missing":                          head + "a\t\t1900\t1910\t\tKurz.\n",
		"epochen.tsv: no epochs":                                  head,
		"epochen.tsv: the first line must be \"schluessel\\tname": "",
	} {
		if _, err := ParseEpochs(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want an error with %q, got %v", want, err)
		}
	}
}

func TestStoryEpochsMustBeInTheList(t *testing.T) {
	w := storyWorld(t)
	_, fs := checkOne(t, w, strings.Replace(goodStory, "epochen: [Weimarer Republik]", "epochen: [Weimarer Republik, Wilhelminische Zeit]", 1))
	if got := findingTexts(fs, kindError); !strings.Contains(got, "epoch \"Wilhelminische Zeit\" is not in epochen.tsv") {
		t.Errorf("unknown epoch not reported:\n%s", got)
	}
	_, fs = checkOne(t, w, goodStory)
	if got := findingTexts(fs, kindError); strings.Contains(got, "epoch") {
		t.Errorf("a known epoch is fine:\n%s", got)
	}
}

func TestWriteStoriesWritesTheEpochs(t *testing.T) {
	w := storyWorld(t)
	s, fs := ParseStory("die-toepferei.md", goodStory)
	if s == nil {
		t.Fatal(fs)
	}
	out := t.TempDir()
	if err := w.WriteStories([]*Story{s}, nil, out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "epochen.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[1]["schluessel"] != "weimarer-republik" || got[1]["name"] != "Weimarer Republik" ||
		got[1]["von"] != 1918.0 || got[1]["bis"] != 1933.0 || got[1]["region"] != "Deutschland" || got[1]["kurz"] == "" {
		t.Errorf("epochen.json = %s", b)
	}
}
