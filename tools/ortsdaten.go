package main

// webtrees' geographic data: the place hierarchy and its maps do not read the
// MAP under a PLAC but a table of their own, filled by an import in the control
// panel. This writes that import as GeoJSON with a point for every level of
// every PLAC - "Lindenau, Brückstadt, Sachsen-Anhalt, Deutschland" gives
// four - so no level of the hierarchy is left without a location.
//
// Where a level's point comes from, first rule that gives one:
//  1. MAP under a PLAC with exactly this text. Different MAPs for one text
//     (building points) - the most frequent wins, a tie goes to the first in
//     the file.
//  2. places.geojson, only a place whose whole name is the level's name.
//  3. the centre (mean latitude and longitude) of the level's direct children.
//
// 0,0 is never a point: webtrees reads it as "no coordinates".

import (
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
)

const (
	sourceMap    = "MAP"
	sourceOrte   = "places.geojson"
	sourceCentre = "centre"
)

// Location is one row of webtrees' geographic data.
type Location struct {
	Name     string // the whole place name, e.g. "Berlin, Deutschland"
	Lat, Lon float64
	Source   string // sourceMap, sourceOrte or sourceCentre
}

// Level counts the parts of the name: 1 for a country.
func (l Location) Level() int { return strings.Count(l.Name, placeSeparator) + 1 }

// LocationReport says what needed a decision and what has no point.
type LocationReport struct {
	Conflicting []string // place names with differing MAPs, sorted
	Missing     []string // levels without any point, sorted
}

// placeSeparator is how webtrees joins the parts of a place name.
const placeSeparator = ", "

// placeName writes a PLAC the way webtrees stores it: parts trimmed, empty
// parts dropped.
func placeName(plac string) string {
	var parts []string
	for _, p := range strings.Split(plac, ",") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, placeSeparator)
}

type point struct{ lat, lon float64 }

// parseDegrees reads a GEDCOM LATI or LONG: N51.5 / S51.5, E11.2 / W11.2, or
// a plain signed number.
func parseDegrees(s, pos, neg string) (float64, bool) {
	s = strings.TrimSpace(s)
	sign := 1.0
	switch {
	case strings.HasPrefix(s, pos):
		s = s[len(pos):]
	case strings.HasPrefix(s, neg):
		s, sign = s[len(neg):], -1
	}
	v, err := strconv.ParseFloat(s, 64)
	return sign * v, err == nil
}

func parsePoint(lati, long string) (point, bool) {
	lat, okLat := parseDegrees(lati, "N", "S")
	lon, okLon := parseDegrees(long, "E", "W")
	p := point{lat, lon}
	return p, okLat && okLon && p != (point{})
}

// mostFrequent picks the point written most often; on a tie the first one in
// file order. The flag says whether the points differed at all.
func mostFrequent(ps []point) (point, bool) {
	count := map[point]int{}
	for _, p := range ps {
		count[p]++
	}
	best := ps[0]
	for _, p := range ps {
		if count[p] > count[best] {
			best = p
		}
	}
	return best, len(count) > 1
}

// BuildLocations reads every PLAC of the GEDCOM with its MAP and gives each
// level of each place one point, parents before children.
func BuildLocations(ged string, places []Place) ([]Location, LocationReport) {
	var rep LocationReport
	maps := map[string][]point{}
	levels := map[string]bool{}
	lines := strings.Split(strings.ReplaceAll(ged, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		l, ok := parseLine(lines[i])
		if !ok || l.tag != "PLAC" {
			continue
		}
		name := placeName(l.value)
		for rest := name; rest != ""; {
			levels[rest] = true
			_, rest, _ = strings.Cut(rest, placeSeparator)
		}
		var inMap bool
		var lati, long string
		for i+1 < len(lines) {
			sub, ok := parseLine(lines[i+1])
			if ok && sub.level <= l.level {
				break
			}
			i++
			switch {
			case !ok:
			case sub.level == l.level+1:
				inMap = sub.tag == "MAP"
			case inMap && sub.level == l.level+2 && sub.tag == "LATI":
				lati = sub.value
			case inMap && sub.level == l.level+2 && sub.tag == "LONG":
				long = sub.value
			}
		}
		if p, ok := parsePoint(lati, long); ok && name != "" {
			maps[name] = append(maps[name], p)
		}
	}

	names := make([]string, 0, len(levels))
	for n := range levels {
		names = append(names, n)
	}
	// Deepest first, so every child has its point before its parent needs it.
	sort.Slice(names, func(i, j int) bool {
		di, dj := strings.Count(names[i], placeSeparator), strings.Count(names[j], placeSeparator)
		if di != dj {
			return di > dj
		}
		return names[i] < names[j]
	})

	idx := newPlaceIndex(places)
	children := map[string][]point{}
	var locs []Location
	for _, n := range names {
		loc := Location{Name: n}
		if ps := maps[n]; len(ps) > 0 {
			p, conflict := mostFrequent(ps)
			loc.Lat, loc.Lon, loc.Source = p.lat, p.lon, sourceMap
			if conflict {
				rep.Conflicting = append(rep.Conflicting, n)
			}
		} else if p, _ := idx.matchWhole(n); p != nil && (p.Lat != 0 || p.Lon != 0) {
			loc.Lat, loc.Lon, loc.Source = p.Lat, p.Lon, sourceOrte
		} else if c := children[n]; len(c) > 0 {
			var lat, lon float64
			for _, p := range c {
				lat += p.lat
				lon += p.lon
			}
			loc.Lat, loc.Lon = round6(lat/float64(len(c))), round6(lon/float64(len(c)))
			loc.Source = sourceCentre
		}
		if loc.Source == "" || (loc.Lat == 0 && loc.Lon == 0) {
			rep.Missing = append(rep.Missing, n)
			continue
		}
		if _, parent, ok := strings.Cut(n, placeSeparator); ok {
			children[parent] = append(children[parent], point{loc.Lat, loc.Lon})
		}
		locs = append(locs, loc)
	}

	sort.SliceStable(locs, func(i, j int) bool {
		if locs[i].Level() != locs[j].Level() {
			return locs[i].Level() < locs[j].Level()
		}
		return locs[i].Name < locs[j].Name
	})
	sort.Strings(rep.Conflicting)
	sort.Strings(rep.Missing)
	return locs, rep
}

// round6 keeps a computed centre at about ten centimetres.
func round6(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// LocationsGeoJSON writes the FeatureCollection webtrees' "import file" reads:
// properties.name and geometry.coordinates [longitude, latitude].
func LocationsGeoJSON(locs []Location) ([]byte, error) {
	type geometry struct {
		Type        string     `json:"type"`
		Coordinates [2]float64 `json:"coordinates"`
	}
	type properties struct {
		Name string `json:"name"`
	}
	type feature struct {
		Type       string     `json:"type"`
		Geometry   geometry   `json:"geometry"`
		Properties properties `json:"properties"`
	}
	fc := struct {
		Type     string    `json:"type"`
		Features []feature `json:"features"`
	}{Type: "FeatureCollection", Features: []feature{}}
	for _, l := range locs {
		fc.Features = append(fc.Features, feature{
			Type:       "Feature",
			Geometry:   geometry{Type: "Point", Coordinates: [2]float64{l.Lon, l.Lat}},
			Properties: properties{Name: l.Name},
		})
	}
	data, err := json.MarshalIndent(fc, "", " ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
