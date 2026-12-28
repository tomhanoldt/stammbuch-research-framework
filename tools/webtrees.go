package main

// The webtrees import file: familie.ged stays the hand-kept source, and every
// import gets generated next to it what the tree alone does not say - the
// proof chains of PROOF-CHAINS.md, the research documents and the stories as
// shared notes, and the coordinates of places.geojson on the places. A story or a
// note cites "K23"; the reader finds K23 in their own webtrees.

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxLineLen is the GEDCOM 5.5.1 limit for one line, terminator included.
const maxLineLen = 255

// The TYPE under the REFN of a note the tools write (a chain, a research document, a story) is a
// format word of the folder's language: word("type.chain"), "type.document", "type.story".

// Note is a shared note record (0 @ID@ NOTE) generated from Markdown.
type Note struct {
	ID     string   // xref without the at signs, e.g. NK23
	Refn   string   // what a story cites and a reader searches for, e.g. K23
	Type   string   // TYPE under the REFN
	Text   string   // the Markdown as written
	People []string // xrefs named on the chain's "Personen:" line, in order
	// Families are linked too (a story hangs on its families); a chain names
	// only people.
	Families []string
}

var (
	chainHeading = regexp.MustCompile(`^## (K\d+)\.`)
	xrefToken    = regexp.MustCompile(`@([A-Za-z0-9_]+)@`)
)

// ParseChains turns every "## K<n>." section into a note. A section ends at the
// next heading or horizontal rule, so tables and appendices stay out.
func ParseChains(md string) ([]Note, error) {
	var (
		notes []Note
		cur   *Note
		body  []string
	)
	seen := map[string]bool{}
	flush := func() {
		if cur != nil {
			cur.Text = strings.TrimSpace(strings.Join(body, "\n"))
			notes = append(notes, *cur)
		}
		cur, body = nil, nil
	}
	for _, l := range strings.Split(md, "\n") {
		l = strings.TrimRight(l, "\r")
		if m := chainHeading.FindStringSubmatch(l); m != nil {
			flush()
			if seen[m[1]] {
				return nil, fmt.Errorf("proof chain %s is there twice", m[1])
			}
			seen[m[1]] = true
			cur = &Note{ID: "N" + m[1], Refn: m[1], Type: own("type.chain")}
			body = []string{strings.TrimPrefix(l, "## ")}
			continue
		}
		if strings.HasPrefix(l, "# ") || strings.HasPrefix(l, "## ") || strings.TrimSpace(l) == "---" {
			flush()
			continue
		}
		if cur == nil {
			continue
		}
		body = append(body, l)
		if _, people := cutLabel(l, "chain.people"); people && cur.People == nil {
			for _, m := range xrefToken.FindAllStringSubmatch(l, -1) {
				cur.People = append(cur.People, m[1])
			}
		}
	}
	flush()
	return notes, nil
}

// DocumentNote makes a whole research document one note, named after the file:
// METHODS.md becomes REFN METHODS (and METHODIK.md, in a folder that kept that name, REFN METHODIK).
func DocumentNote(path, text string) Note {
	name := strings.ToUpper(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	return Note{ID: "N" + name, Refn: name, Type: own("type.document"), Text: strings.TrimSpace(text)}
}

// Record writes the note as GEDCOM lines: each text line a CONT, each line too
// long for GEDCOM continued with CONC, at signs escaped as the standard wants.
func (n Note) Record() []string {
	text := strings.ReplaceAll(n.Text, "@", "@@")
	var out []string
	for i, l := range strings.Split(text, "\n") {
		prefix := "1 CONT "
		if i == 0 {
			prefix = "0 @" + n.ID + "@ NOTE "
		}
		out = append(out, wrapLine(prefix, l)...)
	}
	return append(out, "1 REFN "+n.Refn, "2 TYPE "+n.Type)
}

// wrapLine splits one value into its first line and CONC lines that each fit
// maxLineLen. GEDCOM readers trim spaces at line ends, so no piece may start or
// end with a space; and no piece starts with an at sign, which would read as a
// pointer.
func wrapLine(prefix, value string) []string {
	if value == "" {
		return []string{strings.TrimRight(prefix, " ")}
	}
	var out []string
	for {
		room := maxLineLen - 1 - len(prefix) // one byte for the terminator
		if len(value) <= room {
			return append(out, prefix+value)
		}
		cut := splitPoint(value, room)
		out = append(out, prefix+value[:cut])
		value = value[cut:]
		prefix = "1 CONC "
	}
}

// splitPoint is the largest cut at or below limit that keeps characters whole
// and keeps spaces and at signs off the seam. Without one it cuts at the last
// character boundary - a line of nothing but spaces is not worth more.
func splitPoint(s string, limit int) int {
	for cut := limit; cut > 0; cut-- {
		if !utf8.RuneStart(s[cut]) {
			continue
		}
		if s[cut] != ' ' && s[cut] != '@' && s[cut-1] != ' ' {
			return cut
		}
	}
	cut := limit
	for cut > 1 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return cut
}

// Place is a point from places.geojson with the two names it can be found by.
type Place struct {
	ID       string
	Name     string
	Today    string
	Lat, Lon float64
}

// ParsePlaces reads the point features of a GeoJSON FeatureCollection.
func ParsePlaces(r io.Reader) ([]Place, error) {
	var fc struct {
		Features []struct {
			Geometry struct {
				Type        string    `json:"type"`
				Coordinates []float64 `json:"coordinates"`
			} `json:"geometry"`
			Properties struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				NameHeute string `json:"name_heute"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.NewDecoder(r).Decode(&fc); err != nil {
		return nil, err
	}
	var places []Place
	for _, f := range fc.Features {
		if f.Geometry.Type != "Point" || len(f.Geometry.Coordinates) < 2 {
			continue
		}
		places = append(places, Place{
			ID:    f.Properties.ID,
			Name:  f.Properties.Name,
			Today: f.Properties.NameHeute,
			Lon:   f.Geometry.Coordinates[0],
			Lat:   f.Geometry.Coordinates[1],
		})
	}
	return places, nil
}

var bracketed = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)

// placeKey makes place texts comparable: bracketed additions such as "(Elbe)"
// or "[?]" dropped, case and spacing ignored, one comma-separated part each.
func placeKey(s string) string {
	parts := strings.Split(bracketed.ReplaceAllString(s, ""), ",")
	for i, p := range parts {
		parts[i] = strings.ToLower(strings.Join(strings.Fields(p), " "))
	}
	return strings.Join(parts, ", ")
}

// placeIndex finds places by their names in two tiers. The whole name comes
// first: the PLAC text is looked up as written, then with its trailing, wider
// jurisdictions dropped one at a time, so "Lindenau, Brückstadt,
// Sachsen-Anhalt" still finds Lindenau. Only if no whole name fits does the
// leading part of the PLAC meet the leading parts of the names - "Lindenau"
// finds "Lindenau (Lindenow), Preußen, Kreis Brückstadt"; a slash there separates names
// of one place. The first key that hits anything decides; more than one place
// there is reported as ambiguous, never guessed.
type placeIndex struct {
	full, lead map[string][]*Place
}

func newPlaceIndex(places []Place) placeIndex {
	idx := placeIndex{full: map[string][]*Place{}, lead: map[string][]*Place{}}
	add := func(m map[string][]*Place, k string, p *Place) {
		if k != "" && !slices.Contains(m[k], p) {
			m[k] = append(m[k], p)
		}
	}
	for i := range places {
		p := &places[i]
		for _, name := range []string{p.Name, p.Today} {
			k := placeKey(name)
			add(idx.full, k, p)
			lead, _, _ := strings.Cut(k, ", ")
			for _, alt := range strings.Split(lead, "/") {
				add(idx.lead, strings.TrimSpace(alt), p)
			}
		}
	}
	return idx
}

func (idx placeIndex) match(plac string) (*Place, []*Place) {
	if p, amb := idx.matchWhole(plac); p != nil || amb != nil {
		return p, amb
	}
	lead, _, _ := strings.Cut(placeKey(plac), ", ")
	return firstHit(idx.lead, []string{lead})
}

// matchWhole is the first tier alone: only a place whose whole name is the
// PLAC text, or the text without its trailing jurisdictions.
func (idx placeIndex) matchWhole(plac string) (*Place, []*Place) {
	parts := strings.Split(placeKey(plac), ", ")
	keys := make([]string, 0, len(parts))
	for n := len(parts); n > 0; n-- {
		keys = append(keys, strings.Join(parts[:n], ", "))
	}
	return firstHit(idx.full, keys)
}

func firstHit(m map[string][]*Place, keys []string) (*Place, []*Place) {
	for _, k := range keys {
		switch hits := m[k]; {
		case len(hits) == 1:
			return hits[0], nil
		case len(hits) > 1:
			return nil, hits
		}
	}
	return nil, nil
}

func gedcomDegrees(v float64, pos, neg string) string {
	h := pos
	if v < 0 {
		h, v = neg, -v
	}
	return h + strconv.FormatFloat(v, 'f', -1, 64)
}

// ImportReport says what the import file got and what could not be placed.
type ImportReport struct {
	Notes            int                 // note records written
	Links            int                 // NOTE pointers added to people
	People           int                 // people with at least one of them
	Unknown          []string            // "K1:I99": named in a chain but no record in the file
	PlacesMapped     int                 // distinct PLAC texts that got coordinates
	PlaceLinesMapped int                 // PLAC lines that got a MAP
	Unmatched        []string            // PLAC texts without a place, sorted
	ResnRemoved      int                 // RESN lines dropped, on every level
	Ambiguous        map[string][]string // PLAC text -> ids of the places it could be
}

// dropRESN removes every RESN line with the lines below it. The server runs only
// inside the family VPN, behind a login, for the family alone, so the restriction
// markers in the source have no job there.
func dropRESN(lines []string) (kept []string, removed int) {
	skipAbove := -1 // while >= 0: drop lines deeper than this level
	for _, s := range lines {
		l, ok := parseLine(s)
		if ok && skipAbove >= 0 && l.level > skipAbove {
			continue
		}
		skipAbove = -1
		if ok && l.tag == "RESN" {
			skipAbove = l.level
			removed++
			continue
		}
		kept = append(kept, s)
	}
	return kept, removed
}

// BuildImport merges the GEDCOM with the generated notes and coordinates. Apart
// from the RESN lines, which are dropped on every level together with their
// sublines (and counted in the report), no line of the source is changed or
// dropped; links go to the end of each INDI record, MAP to the end of each
// PLAC, the notes before the one trailer.
func BuildImport(ged string, notes []Note, places []Place) (string, ImportReport, error) {
	rep := ImportReport{Ambiguous: map[string][]string{}}
	lines, removed := dropRESN(strings.Split(strings.ReplaceAll(ged, "\r\n", "\n"), "\n"))
	rep.ResnRemoved = removed

	kind := map[string]string{} // xref -> record tag
	for _, s := range lines {
		if l, ok := parseLine(s); ok && l.level == 0 && strings.HasPrefix(strings.TrimSpace(s), "0 @") {
			kind[l.xref] = l.tag
		}
	}
	links := map[string][]string{}
	for _, n := range notes {
		if _, taken := kind[n.ID]; taken {
			return "", rep, fmt.Errorf("@%s@ already exists in the GEDCOM - the generated note %s would have the same ID", n.ID, n.Refn)
		}
		for _, id := range n.People {
			switch kind[id] {
			case "INDI":
				if !slices.Contains(links[id], n.ID) {
					links[id] = append(links[id], n.ID)
					rep.Links++
				}
			case "":
				rep.Unknown = append(rep.Unknown, n.Refn+":"+id)
			}
		}
		for _, id := range n.Families {
			switch kind[id] {
			case "FAM":
				if !slices.Contains(links[id], n.ID) {
					links[id] = append(links[id], n.ID)
					rep.Links++
				}
			case "":
				rep.Unknown = append(rep.Unknown, n.Refn+":"+id)
			}
		}
	}
	for id := range links {
		if kind[id] == "INDI" {
			rep.People++
		}
	}

	idx := newPlaceIndex(places)
	mapped, unmatched := map[string]bool{}, map[string]bool{}
	var out []string
	var curRec string // the INDI or FAM being copied
	closeRecord := func() {
		for _, nid := range links[curRec] {
			out = append(out, "1 NOTE @"+nid+"@")
		}
		curRec = ""
	}
	for i := 0; i < len(lines); i++ {
		s := lines[i]
		l, ok := parseLine(s)
		if !ok {
			if strings.TrimSpace(s) != "" {
				out = append(out, s)
			}
			continue
		}
		if l.level == 0 {
			closeRecord()
			if l.tag == "TRLR" {
				continue
			}
			if l.tag == "INDI" || l.tag == "FAM" {
				curRec = l.xref
			}
		}
		out = append(out, s)
		if l.tag != "PLAC" || l.value == "" {
			continue
		}
		// The PLAC's own substructure comes along unchanged; MAP goes after it.
		hasMap := false
		for i+1 < len(lines) {
			sub, ok := parseLine(lines[i+1])
			if ok && sub.level <= l.level {
				break
			}
			if ok && sub.tag == "MAP" && sub.level == l.level+1 {
				hasMap = true
			}
			if strings.TrimSpace(lines[i+1]) != "" {
				out = append(out, lines[i+1])
			}
			i++
		}
		if hasMap {
			continue
		}
		p, amb := idx.match(l.value)
		switch {
		case p != nil:
			out = append(out,
				fmt.Sprintf("%d MAP", l.level+1),
				fmt.Sprintf("%d LATI %s", l.level+2, gedcomDegrees(p.Lat, "N", "S")),
				fmt.Sprintf("%d LONG %s", l.level+2, gedcomDegrees(p.Lon, "E", "W")))
			mapped[l.value] = true
			rep.PlaceLinesMapped++
		case amb != nil:
			var ids []string
			for _, a := range amb {
				ids = append(ids, a.ID)
			}
			rep.Ambiguous[l.value] = ids
		default:
			unmatched[l.value] = true
		}
	}
	closeRecord()

	for _, n := range notes {
		out = append(out, n.Record()...)
	}
	out = append(out, "0 TRLR")

	rep.Notes = len(notes)
	rep.PlacesMapped = len(mapped)
	for p := range unmatched {
		rep.Unmatched = append(rep.Unmatched, p)
	}
	sort.Strings(rep.Unmatched)
	return strings.Join(out, "\n") + "\n", rep, nil
}
