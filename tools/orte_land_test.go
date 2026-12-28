package main

import (
	"strings"
	"testing"
)

// The place filter of webtrees groups the stories by country and region, as
// readers name them: taken from the PLAC hierarchy of the tree
// ([Ortsteil,] Gemeinde, Region, Staat), or written in places.geojson where the
// tree has no place for a point.

func TestLandRegionOfAPlac(t *testing.T) {
	for plac, want := range map[string]string{
		"Lindenau, Brückstadt, Sachsen-Anhalt, Deutschland": "Deutschland/Sachsen-Anhalt",
		"Horná Ves, Region Trenčín, Slowakei":               "Slowakei/Trenčín",
		"Bergheim, Republik Hochland, Russland":             "Russland/Hochland",
		"Ostrovo, Oblast Plowdiw, Bulgarien":                "Bulgarien/Plowdiw",
		"Talburg, Gebiet Talburg, Polen":                    "Polen/Talburg",
		"Berlin, Deutschland":                               "Deutschland/Berlin",
		"Deutschland":                                       "Deutschland/",
		"":                                                  "/",
	} {
		land, region := landRegion(plac)
		if got := land + "/" + region; got != want {
			t.Errorf("landRegion(%q) = %s, want %s", plac, got, want)
		}
	}
}

func TestStoryPlacesKnowLandAndRegion(t *testing.T) {
	w := storyWorld(t)
	for id, want := range map[string]string{
		"lindenau":         "Lindenau Deutschland/Sachsen",                  // a PLAC matches the place
		"lindenau_kirche":  "Lindenau Deutschland/Sachsen",                  // the tree's place its name contains
		"lindenau_kapelle": "Lindenau Deutschland/Sachsen",                  // the first place it names, not one in its remark
		"bahnhof":          "Bahnhof Brückstadt Deutschland/Sachsen-Anhalt", // no place in the tree: places.geojson says
		"irgendwo":         "Irgendwo /",
	} {
		land, region := w.placeLand(id)
		if got := w.placeName(id) + " " + land + "/" + region; got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
	src := strings.Replace(goodStory, "  - {ort: lindenau, jahr: 1985, text: \"Karl übernimmt die Töpferei.\"}\n",
		"  - {ort: lindenau, jahr: 1985, text: \"Karl übernimmt die Töpferei.\"}\n  - {ort: irgendwo, text: \"Irgendwo.\"}\n", 1)
	_, fs := checkOne(t, w, src)
	if got := findingTexts(fs, kindError); !strings.Contains(got, "place irgendwo: no country") {
		t.Errorf("errors:\n%s", got)
	}
}
