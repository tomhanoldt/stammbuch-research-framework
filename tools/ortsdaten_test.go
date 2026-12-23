package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Synthetic fixtures only: no real family data in the geographic data tests.

// plac writes one event with a place and, if given, its MAP.
func plac(name, lati, long string) string {
	s := "1 EVEN\n2 PLAC " + name + "\n"
	if lati != "" {
		s += "3 MAP\n4 LATI " + lati + "\n4 LONG " + long + "\n"
	}
	return s
}

func ged(events ...string) string {
	return "0 HEAD\n1 CHAR UTF-8\n0 @I1@ INDI\n1 NAME Anna /Muster/\n" + strings.Join(events, "") + "0 TRLR\n"
}

func byName(t *testing.T, locs []Location) map[string]Location {
	t.Helper()
	m := map[string]Location{}
	for _, l := range locs {
		if _, dup := m[l.Name]; dup {
			t.Fatalf("%q is twice in the locations", l.Name)
		}
		m[l.Name] = l
	}
	return m
}

func wantPoint(t *testing.T, m map[string]Location, name string, lat, lon float64, source string) {
	t.Helper()
	l, ok := m[name]
	if !ok {
		t.Fatalf("%q is missing in the locations", name)
	}
	if l.Lat != lat || l.Lon != lon || l.Source != source {
		t.Errorf("%q = %v,%v from %s, want %v,%v from %s", name, l.Lat, l.Lon, l.Source, lat, lon, source)
	}
}

func TestLocationsEveryLevel(t *testing.T) {
	locs, rep := BuildLocations(ged(plac("Altdorf, Gemeinde, Land, Staat", "N50.5", "E10.25")), nil)
	m := byName(t, locs)
	want := []string{"Staat", "Land, Staat", "Gemeinde, Land, Staat", "Altdorf, Gemeinde, Land, Staat"}
	if len(m) != len(want) {
		t.Fatalf("want %d levels, got %v", len(want), locs)
	}
	wantPoint(t, m, "Altdorf, Gemeinde, Land, Staat", 50.5, 10.25, sourceMap)
	for _, n := range want[:3] {
		wantPoint(t, m, n, 50.5, 10.25, sourceCentre)
	}
	if len(rep.Missing) != 0 || len(rep.Conflicting) != 0 {
		t.Errorf("nothing to report, got %+v", rep)
	}
}

func TestLocationsParentGetsCentreOfChildren(t *testing.T) {
	locs, _ := BuildLocations(ged(
		plac("Altdorf, Gemeinde, Staat", "N50.0", "E10.0"),
		plac("Neudorf, Gemeinde, Staat", "N52.0", "E12.0"),
		plac("Fernstadt, Staat", "N40.0", "E5.0"),
	), nil)
	m := byName(t, locs)
	wantPoint(t, m, "Gemeinde, Staat", 51, 11, sourceCentre)
	// The country is the centre of its direct children, Gemeinde and Fernstadt.
	wantPoint(t, m, "Staat", 45.5, 8, sourceCentre)
}

func TestLocationsOwnMapWins(t *testing.T) {
	locs, _ := BuildLocations(ged(
		plac("Altdorf, Gemeinde, Staat", "N50.0", "E10.0"),
		plac("Neudorf, Gemeinde, Staat", "N52.0", "E12.0"),
		plac("Gemeinde, Staat", "N40.0", "E5.0"),
		plac("Staat", "N1.0", "E2.0"),
	), []Place{{ID: "gemeinde", Name: "Gemeinde", Lat: 30, Lon: 3}})
	m := byName(t, locs)
	wantPoint(t, m, "Gemeinde, Staat", 40, 5, sourceMap)
	wantPoint(t, m, "Staat", 1, 2, sourceMap)
}

func TestLocationsHemispheres(t *testing.T) {
	locs, _ := BuildLocations(ged(
		plac("Suedhafen, Suedland", "S34.5", "W58.375"),
		plac("Nordhafen, Nordland", "N60.125", "E5.5"),
		plac("Ohnehafen, Ohneland", "-12.5", "44.75"),
	), nil)
	m := byName(t, locs)
	wantPoint(t, m, "Suedhafen, Suedland", -34.5, -58.375, sourceMap)
	wantPoint(t, m, "Nordhafen, Nordland", 60.125, 5.5, sourceMap)
	wantPoint(t, m, "Ohnehafen, Ohneland", -12.5, 44.75, sourceMap)
}

func TestLocationsMapMayFollowOtherSubstructure(t *testing.T) {
	g := ged("1 BIRT\n2 PLAC Altdorf, Staat\n3 FORM Ort, Staat\n3 MAP\n4 LONG E10.0\n4 LATI N50.0\n2 DATE 1900\n")
	m := byName(t, mustLocations(t, g))
	wantPoint(t, m, "Altdorf, Staat", 50, 10, sourceMap)
}

func mustLocations(t *testing.T, g string) []Location {
	t.Helper()
	locs, _ := BuildLocations(g, nil)
	return locs
}

func TestLocationsDuplicatePlacesOnce(t *testing.T) {
	locs, rep := BuildLocations(ged(
		plac("Altdorf, Staat", "N50.0", "E10.0"),
		plac("Altdorf, Staat", "N50.0", "E10.0"),
		plac("Altdorf ,Staat", "N50.0", "E10.0"),
		plac("Neudorf,  , Staat", "N52.0", "E12.0"),
	), nil)
	m := byName(t, locs) // fails on any name twice
	if len(m) != 3 {
		t.Fatalf("want Staat, Altdorf and Neudorf once each, got %v", locs)
	}
	wantPoint(t, m, "Altdorf, Staat", 50, 10, sourceMap)
	wantPoint(t, m, "Neudorf, Staat", 52, 12, sourceMap)
	if len(rep.Conflicting) != 0 {
		t.Errorf("equal MAPs are no conflict, got %v", rep.Conflicting)
	}
}

func TestLocationsMostFrequentMapWins(t *testing.T) {
	locs, rep := BuildLocations(ged(
		plac("Hochdorf, Staat", "N1.0", "E1.0"), // a building
		plac("Hochdorf, Staat", "N2.0", "E2.0"), // the town
		plac("Hochdorf, Staat", "N2.0", "E2.0"),
		plac("Gleichort, Staat", "N3.0", "E3.0"), // tie: the first one written
		plac("Gleichort, Staat", "N4.0", "E4.0"),
	), nil)
	m := byName(t, locs)
	wantPoint(t, m, "Hochdorf, Staat", 2, 2, sourceMap)
	wantPoint(t, m, "Gleichort, Staat", 3, 3, sourceMap)
	if got := strings.Join(rep.Conflicting, "|"); got != "Gleichort, Staat|Hochdorf, Staat" {
		t.Errorf("conflicting = %q", got)
	}
}

func TestLocationsNeverZero(t *testing.T) {
	locs, rep := BuildLocations(ged(
		plac("Nullhausen, Staat", "N0", "E0"),
		plac("Staat", "N0.0", "E0.0"),
		plac("Leerdorf, Staat", "", ""),
		plac("Altdorf, Staat", "N50.0", "E10.0"),
	), nil)
	m := byName(t, locs)
	for _, l := range locs {
		if l.Lat == 0 && l.Lon == 0 {
			t.Errorf("%q liegt auf 0,0", l.Name)
		}
	}
	wantPoint(t, m, "Staat", 50, 10, sourceCentre)
	if got := strings.Join(rep.Missing, "|"); got != "Leerdorf, Staat|Nullhausen, Staat" {
		t.Errorf("missing = %q", got)
	}
}

func TestLocationsUseOrteForLevelWithoutMap(t *testing.T) {
	places := []Place{
		{ID: "gemeinde", Name: "Gemeinde (Kreis Alt)", Today: "Gemeinde", Lat: 45, Lon: 8},
		{ID: "doppel_a", Name: "Doppelort", Lat: 10, Lon: 10},
		{ID: "doppel_b", Name: "Doppelort", Lat: 11, Lon: 11},
		// Only a whole name counts: a place that merely starts with the
		// level's name is a building, not the municipality.
		{ID: "kirche", Name: "Bergstadt, Kirche", Lat: 20, Lon: 20},
	}
	locs, _ := BuildLocations(ged(
		plac("Altdorf, Gemeinde, Staat", "N50.0", "E10.0"),
		plac("Neudorf, Doppelort, Staat", "N52.0", "E12.0"),
		plac("Talweg, Bergstadt, Staat", "N54.0", "E14.0"),
	), places)
	m := byName(t, locs)
	wantPoint(t, m, "Gemeinde, Staat", 45, 8, sourceOrte)
	wantPoint(t, m, "Doppelort, Staat", 52, 12, sourceCentre) // ambiguous: never guessed
	wantPoint(t, m, "Bergstadt, Staat", 54, 14, sourceCentre)
}

func TestLocationsMissingWithoutAnyPoint(t *testing.T) {
	locs, rep := BuildLocations(ged(plac("Irgendwo, Nirgendland", "", "")), nil)
	if len(locs) != 0 {
		t.Errorf("no point, no feature: got %v", locs)
	}
	if got := strings.Join(rep.Missing, "|"); got != "Irgendwo, Nirgendland|Nirgendland" {
		t.Errorf("missing = %q", got)
	}
}

func TestLocationsGeoJSONForWebtrees(t *testing.T) {
	locs, _ := BuildLocations(ged(
		plac("Suedhafen, Bucht, Suedland", "S34.5", "W58.375"),
		plac("Altdorf, Staat", "N50.0", "E10.0"),
	), nil)
	data, err := LocationsGeoJSON(locs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "FeatureCollection") {
		t.Fatal("webtrees recognises GeoJSON by the word FeatureCollection")
	}
	// The fields MapDataImportAction reads.
	var fc struct {
		Type     string `json:"type"`
		Features []struct {
			Type     string `json:"type"`
			Geometry struct {
				Type        string    `json:"type"`
				Coordinates []float64 `json:"coordinates"`
			} `json:"geometry"`
			Properties struct {
				Name string `json:"name"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.Unmarshal(data, &fc); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if fc.Type != "FeatureCollection" || len(fc.Features) != 5 {
		t.Fatalf("want a FeatureCollection of 5, got %s with %d", fc.Type, len(fc.Features))
	}
	var names []string
	depth := 0
	for _, f := range fc.Features {
		if f.Type != "Feature" || f.Geometry.Type != "Point" || len(f.Geometry.Coordinates) != 2 {
			t.Errorf("bad feature %+v", f)
		}
		// Parents first: with "only add new records" webtrees skips a parent
		// that a child before it has already created without coordinates.
		d := strings.Count(f.Properties.Name, ",")
		if d < depth {
			t.Errorf("%q comes after a deeper level", f.Properties.Name)
		}
		depth = d
		names = append(names, f.Properties.Name)
		if f.Properties.Name == "Suedhafen, Bucht, Suedland" {
			if c := f.Geometry.Coordinates; c[0] != -58.375 || c[1] != -34.5 {
				t.Errorf("coordinates are [lon, lat], got %v", c)
			}
		}
	}
	if !slices.Contains(names, "Bucht, Suedland") {
		t.Errorf("parent level missing: %v", names)
	}
}
