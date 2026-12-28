package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Synthetic fixtures only: no real family data in the import tests.

const importGed = `0 HEAD
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Anna /Muster/
1 BIRT
2 DATE 1 JAN 1900
2 PLAC Musterdorf
1 FAMS @F1@
0 @I2@ INDI
1 NAME Bernd /Muster/
1 REFN WIDERLEGT
1 RESI
2 PLAC Musterdorf, Kreis Alt, Land
1 DEAT
2 PLAC Musterdorf
0 @I3@ INDI
1 NAME Carl /Beispiel/
1 RESI
2 PLAC Neustadt (Elbe), Hausweg 3 [?]
1 DEAT
2 PLAC Doppelort
1 BURI
2 PLAC Nirgendwo
1 EVEN
2 PLAC Suedhafen
1 CENS
2 PLAC Musterdorf
3 MAP
4 LATI N1.0
4 LONG E2.0
0 @F1@ FAM
1 WIFE @I1@
0 @N1@ NOTE Eine handgeschriebene Notiz
0 TRLR
`

const importChains = `# Ketten

## Inhalt

| Nr. | Ergebnis |
|---|---|
| K1 | Anna ist die Mutter |

---

# Gruppe

## K1. Anna ist die Mutter von Carl.
Status: BELEG
Personen: Anna @I1@, Bernd @I2@ (widerlegt); Familie @F1@, Fremder @I99@
Glieder:
1. Taufbuch Musterdorf.

## K2. Carl starb in Doppelort.
Personen: Carl @I3@

---

# Offene Ketten

| Frage | K1 |
`

const importOrte = `{
 "type": "FeatureCollection",
 "features": [
  {"type": "Feature", "geometry": {"type": "Point", "coordinates": [11.25, 51.5]},
   "properties": {"id": "musterdorf", "name": "Musterdorf (Kreis Alt)", "name_heute": "Musterdorf, Ortsteil von Neustadt"}},
  {"type": "Feature", "geometry": {"type": "Point", "coordinates": [12.5, 50.125]},
   "properties": {"id": "hausweg", "name": "Neustadt, Hausweg 3", "name_heute": "Hausweg 3, Neustadt"}},
  {"type": "Feature", "geometry": {"type": "Point", "coordinates": [10, 50]},
   "properties": {"id": "doppel_a", "name": "Doppelort an der Aue", "name_heute": "Doppelort"}},
  {"type": "Feature", "geometry": {"type": "Point", "coordinates": [10.5, 50.5]},
   "properties": {"id": "doppel_b", "name": "Doppelort (Burg)", "name_heute": "Burg Doppelort"}},
  {"type": "Feature", "geometry": {"type": "Point", "coordinates": [-58.375, -34.5]},
   "properties": {"id": "suedhafen", "name": "Suedhafen", "name_heute": "Suedhafen"}}
 ]
}`

func TestParseChainsSplitsSections(t *testing.T) {
	notes, err := ParseChains(importChains)
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 2 {
		t.Fatalf("want 2 chains, got %d", len(notes))
	}
	k1 := notes[0]
	if k1.ID != "NK1" || k1.Refn != "K1" || k1.Type != "Beweiskette" {
		t.Errorf("K1 header wrong: %+v", k1)
	}
	if !strings.HasPrefix(k1.Text, "K1. Anna ist die Mutter von Carl.\nStatus: BELEG\n") {
		t.Errorf("K1 text should start with heading and body, got %q", k1.Text)
	}
	if !strings.HasSuffix(k1.Text, "1. Taufbuch Musterdorf.") {
		t.Errorf("K1 text should end before the next heading without blank lines, got %q", k1.Text)
	}
	if strings.Contains(notes[1].Text, "---") || strings.Contains(notes[1].Text, "Offene Ketten") {
		t.Errorf("K2 must stop at the rule, got %q", notes[1].Text)
	}
	if got := strings.Join(k1.People, " "); got != "I1 I2 F1 I99" {
		t.Errorf("K1 people = %q", got)
	}
	if got := strings.Join(notes[1].People, " "); got != "I3" {
		t.Errorf("K2 people = %q", got)
	}
}

func TestParseChainsRejectsDuplicateNumber(t *testing.T) {
	md := "## K7. Erste.\nPersonen: @I1@\n\n## K7. Zweite.\nPersonen: @I2@\n"
	if _, err := ParseChains(md); err == nil || err.Error() != "proof chain K7 is there twice" {
		t.Fatalf("a chain number used twice must be an error, got %v", err)
	}
}

func TestDocumentNote(t *testing.T) {
	n := DocumentNote("../METHODIK.md", "# Methodik\n\nText.\n")
	if n.ID != "NMETHODIK" || n.Refn != "METHODIK" || n.Type != "Forschungsdokument" {
		t.Errorf("document note header wrong: %+v", n)
	}
	if n.Text != "# Methodik\n\nText." || len(n.People) != 0 {
		t.Errorf("document note body wrong: %+v", n)
	}
}

func TestNoteRecordWrapsLongLines(t *testing.T) {
	long := strings.Repeat("Töpferei Wörter @I1@ ", 40) // multi-byte runes, spaces and at signs
	n := Note{ID: "NK1", Refn: "K1", Type: "Beweiskette", Text: "K1. Titel\n\n" + long}
	lines := n.Record()

	if lines[0] != "0 @NK1@ NOTE K1. Titel" {
		t.Errorf("first line = %q", lines[0])
	}
	if lines[1] != "1 CONT" {
		t.Errorf("an empty text line must be a bare CONT, got %q", lines[1])
	}
	var rebuilt strings.Builder
	rebuilt.WriteString(strings.TrimPrefix(lines[0], "0 @NK1@ NOTE "))
	conc := 0
	for i, l := range lines {
		if len(l)+1 > maxLineLen {
			t.Errorf("line %d has %d bytes plus terminator, limit %d", i, len(l), maxLineLen)
		}
		if !utf8.ValidString(l) {
			t.Errorf("line %d splits a character: %q", i, l)
		}
		switch {
		case l == "1 CONT":
			rebuilt.WriteString("\n")
		case strings.HasPrefix(l, "1 CONT "):
			rebuilt.WriteString("\n" + strings.TrimPrefix(l, "1 CONT "))
		case strings.HasPrefix(l, "1 CONC "):
			conc++
			v := strings.TrimPrefix(l, "1 CONC ")
			if strings.HasPrefix(v, " ") || strings.HasPrefix(v, "@") || strings.HasSuffix(lines[i-1], " ") {
				t.Errorf("CONC must not split at a space or before an at sign: %q / %q", lines[i-1], l)
			}
			rebuilt.WriteString(v)
		}
	}
	if conc == 0 {
		t.Fatal("a long line must be continued with CONC")
	}
	want := strings.ReplaceAll(n.Text, "@", "@@")
	if rebuilt.String() != want {
		t.Errorf("text does not survive the wrap:\n got %q\nwant %q", rebuilt.String(), want)
	}
	tail := lines[len(lines)-2:]
	if tail[0] != "1 REFN K1" || tail[1] != "2 TYPE Beweiskette" {
		t.Errorf("record must end with REFN and TYPE, got %q", tail)
	}
}

func buildFixture(t *testing.T) (string, ImportReport) {
	t.Helper()
	notes, err := ParseChains(importChains)
	if err != nil {
		t.Fatal(err)
	}
	notes = append(notes, DocumentNote("METHODIK.md", "Methodik"))
	places, err := ParsePlaces(strings.NewReader(importOrte))
	if err != nil {
		t.Fatal(err)
	}
	out, rep, err := BuildImport(importGed, notes, places)
	if err != nil {
		t.Fatal(err)
	}
	return out, rep
}

// block returns the lines of the level-0 record that starts with head.
func block(t *testing.T, ged, head string) []string {
	t.Helper()
	lines := strings.Split(strings.TrimRight(ged, "\n"), "\n")
	for i, l := range lines {
		if l != head {
			continue
		}
		j := i + 1
		for j < len(lines) && !strings.HasPrefix(lines[j], "0 ") {
			j++
		}
		return lines[i:j]
	}
	t.Fatalf("record %q not in output", head)
	return nil
}

func TestBuildImportLinksPeopleAtEndOfBlock(t *testing.T) {
	out, rep := buildFixture(t)

	i1 := block(t, out, "0 @I1@ INDI")
	if i1[len(i1)-1] != "1 NOTE @NK1@" || i1[len(i1)-2] != "1 FAMS @F1@" {
		t.Errorf("note link must close the INDI block: %q", i1)
	}
	i3 := block(t, out, "0 @I3@ INDI")
	if i3[len(i3)-1] != "1 NOTE @NK2@" {
		t.Errorf("K2 must link Carl: %q", i3)
	}
	if strings.Contains(strings.Join(block(t, out, "0 @F1@ FAM"), "\n"), "NOTE") {
		t.Error("families named in a chain are not linked, only people")
	}
	if strings.Contains(out, "1 NOTE @NMETHODIK@") {
		t.Error("research documents are not linked to anyone")
	}
	if rep.Links != 3 || rep.People != 3 {
		t.Errorf("want 3 links to 3 people, got %d links, %d people", rep.Links, rep.People)
	}
	if strings.Join(rep.Unknown, " ") != "K1:I99" {
		t.Errorf("unknown ids = %q", rep.Unknown)
	}
}

func TestBuildImportLinksDisprovenCandidates(t *testing.T) {
	out, _ := buildFixture(t)
	i2 := block(t, out, "0 @I2@ INDI")
	if i2[len(i2)-1] != "1 NOTE @NK1@" {
		t.Errorf("a REFN WIDERLEGT person keeps the chain as counter-evidence: %q", i2)
	}
}

func TestBuildImportAddsCoordinates(t *testing.T) {
	out, rep := buildFixture(t)

	i1 := strings.Join(block(t, out, "0 @I1@ INDI"), "\n")
	if !strings.Contains(i1, "2 PLAC Musterdorf\n3 MAP\n4 LATI N51.5\n4 LONG E11.25\n1 FAMS") {
		t.Errorf("exact name match must get MAP: %s", i1)
	}
	i2 := strings.Join(block(t, out, "0 @I2@ INDI"), "\n")
	if !strings.Contains(i2, "2 PLAC Musterdorf, Kreis Alt, Land\n3 MAP\n4 LATI N51.5\n4 LONG E11.25") {
		t.Errorf("the leading jurisdictions must match the place: %s", i2)
	}
	i3 := strings.Join(block(t, out, "0 @I3@ INDI"), "\n")
	if !strings.Contains(i3, "2 PLAC Neustadt (Elbe), Hausweg 3 [?]\n3 MAP\n4 LATI N50.125\n4 LONG E12.5") {
		t.Errorf("brackets and [?] must not prevent a match: %s", i3)
	}
	if !strings.Contains(i3, "2 PLAC Suedhafen\n3 MAP\n4 LATI S34.5\n4 LONG W58.375") {
		t.Errorf("south and west need S and W: %s", i3)
	}
	if !strings.Contains(i3, "2 PLAC Doppelort\n1 BURI") || !strings.Contains(i3, "2 PLAC Nirgendwo\n1 EVEN") {
		t.Errorf("ambiguous and unknown places get no coordinates: %s", i3)
	}
	if strings.Count(i3, "3 MAP") != 3 || !strings.Contains(i3, "4 LATI N1.0\n4 LONG E2.0\n1 NOTE") {
		t.Errorf("an existing MAP must be kept and not doubled: %s", i3)
	}

	if rep.PlacesMapped != 4 || rep.PlaceLinesMapped != 5 {
		t.Errorf("want 4 place texts on 5 lines mapped, got %d on %d", rep.PlacesMapped, rep.PlaceLinesMapped)
	}
	if strings.Join(rep.Unmatched, "|") != "Nirgendwo" {
		t.Errorf("unmatched = %q", rep.Unmatched)
	}
	if got := strings.Join(rep.Ambiguous["Doppelort"], " "); got != "doppel_a doppel_b" {
		t.Errorf("ambiguous Doppelort = %q (all: %v)", got, rep.Ambiguous)
	}
}

func TestBuildImportWritesNotesAndOneTrailer(t *testing.T) {
	out, rep := buildFixture(t)

	if n := strings.Count(out, "\n0 TRLR\n"); n != 1 || !strings.HasSuffix(out, "\n0 TRLR\n") {
		t.Errorf("want exactly one trailing 0 TRLR, got %d:\n%s", n, out)
	}
	k1 := strings.Join(block(t, out, "0 @NK1@ NOTE K1. Anna ist die Mutter von Carl."), "\n")
	if !strings.Contains(k1, "1 REFN K1\n2 TYPE Beweiskette") {
		t.Errorf("chain note record: %s", k1)
	}
	doc := strings.Join(block(t, out, "0 @NMETHODIK@ NOTE Methodik"), "\n")
	if !strings.Contains(doc, "1 REFN METHODIK\n2 TYPE Forschungsdokument") {
		t.Errorf("document note record: %s", doc)
	}
	if !strings.Contains(out, "0 @N1@ NOTE Eine handgeschriebene Notiz\n") {
		t.Error("existing notes must be kept")
	}
	if rep.Notes != 3 {
		t.Errorf("want 3 generated notes, got %d", rep.Notes)
	}
}

func TestBuildImportKeepsEveryOriginalLine(t *testing.T) {
	out, _ := buildFixture(t)
	orig := strings.Split(strings.TrimRight(importGed, "\n"), "\n")
	got := strings.Split(strings.TrimRight(out, "\n"), "\n")
	i := 0
	for _, l := range got {
		if i < len(orig) && l == orig[i] {
			i++
		}
	}
	if i != len(orig) {
		t.Errorf("original line %d (%q) missing or reordered", i, orig[i])
	}
}

// The whole name decides before the leading part: "Neustadt, Markt" is the
// town, although "Neustadt, Hausweg 3" also starts with Neustadt.
func TestPlaceMatchFallsBackToLeadingPart(t *testing.T) {
	idx := newPlaceIndex([]Place{
		{ID: "altburg", Name: "Altburg / Oldcastle (Burg), Kreis Alt", Today: "Altburg, Land"},
		{ID: "neustadt", Name: "Neustadt (Elbe)", Today: "Neustadt, Land"},
		{ID: "hausweg", Name: "Neustadt, Hausweg 3", Today: "Hausweg 3, Neustadt"},
		{ID: "wiesbach", Name: "Wiesbach an der Aue", Today: "Wiesbach, Land"},
		{ID: "gasse", Name: "Wiesbach, Gasse 5", Today: "Gasse, Wiesbach"},
	})
	for plac, want := range map[string]string{
		"Altburg":                   "altburg", // leading part of the name
		"Oldcastle, Kreis Neu":      "altburg", // a slash separates names of one place
		"Neustadt, Markt":           "neustadt",
		"Neustadt (Elbe), Hausweg":  "neustadt",
		"Wiesbach (Aue), Kreis Neu": "", // town or street: ambiguous
		"Gasse 5":                   "",
	} {
		p, amb := idx.match(plac)
		got := ""
		if p != nil {
			got = p.ID
		}
		if got != want {
			t.Errorf("%q matched %q, want %q (ambiguous: %d)", plac, got, want, len(amb))
		}
	}
	if _, amb := idx.match("Wiesbach, Kreis Neu"); len(amb) != 2 {
		t.Errorf("Wiesbach should be ambiguous between town and street, got %d", len(amb))
	}
}

func TestBuildImportRefusesIDCollision(t *testing.T) {
	ged := "0 HEAD\n0 @NK1@ NOTE schon vergeben\n0 TRLR\n"
	notes := []Note{{ID: "NK1", Refn: "K1", Type: "Beweiskette", Text: "K1. x"}}
	if _, _, err := BuildImport(ged, notes, nil); err == nil ||
		err.Error() != "@NK1@ already exists in the GEDCOM - the generated note K1 would have the same ID" {
		t.Fatalf("a generated id that already exists in the file must be an error, got %v", err)
	}
}

// A line this parser does not understand is still the source's: it goes into
// the import unchanged, and webtrees reports it there.
func TestBuildImportKeepsUnparsableLines(t *testing.T) {
	ged := "0 HEAD\n0 @I1@ INDI\n1 BIRT\n2 PLAC Ort\nkaputte Zeile\n3 NOTE x\n0 TRLR\n"
	out, _, err := BuildImport(ged, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out != ged {
		t.Errorf("want the source unchanged:\n got %q\nwant %q", out, ged)
	}
}

func TestBuildImportAddsMissingTrailer(t *testing.T) {
	out, _, err := BuildImport("0 HEAD\n0 @I1@ INDI\n1 NAME A /B/\n", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out, "1 NAME A /B/\n0 TRLR\n") {
		t.Errorf("output must end with one TRLR: %q", out)
	}
}

// The server runs only inside the family VPN, behind a login and for the family alone: there
// are no privacy markers any more. Every RESN line is dropped, on every level, with its sublines.
func TestBuildImportDropsEveryRESN(t *testing.T) {
	ged := "0 HEAD\n0 @I1@ INDI\n1 NAME A /B/\n1 RESN privacy\n1 BIRT\n2 DATE 1 JAN 1950\n2 RESN confidential\n3 NOTE Unterzeile\n2 PLAC Ort\n3 RESN locked\n1 DEAT Y\n0 @I2@ INDI\n1 NAME C /D/\n1 RESN privacy\n2 CONT mehr\n0 TRLR\n"
	out, rep, err := BuildImport(ged, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "RESN") {
		t.Errorf("no RESN line may stay:\n%s", out)
	}
	for _, gone := range []string{"Unterzeile", "CONT mehr"} {
		if strings.Contains(out, gone) {
			t.Errorf("the subline %q of the RESN line must go with it:\n%s", gone, out)
		}
	}
	for _, kept := range []string{"1 NAME A /B/", "2 DATE 1 JAN 1950", "2 PLAC Ort", "1 DEAT Y", "1 NAME C /D/"} {
		if !strings.Contains(out, kept) {
			t.Errorf("%q must not get lost:\n%s", kept, out)
		}
	}
	if rep.ResnRemoved != 4 {
		t.Errorf("want 4 removed RESN lines, %d reported", rep.ResnRemoved)
	}
}

func TestBuildImportDropsRESNBelowPlace(t *testing.T) {
	ged := "0 HEAD\n0 @I1@ INDI\n1 BIRT\n2 PLAC Musterdorf\n3 RESN privacy\n3 NOTE bleibt\n0 TRLR\n"
	places := []Place{{ID: "P1", Name: "Musterdorf", Lat: 51.5, Lon: 11.25}}
	out, rep, err := BuildImport(ged, nil, places)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "RESN") || !strings.Contains(out, "3 NOTE bleibt") || !strings.Contains(out, "3 MAP") {
		t.Errorf("the RESN below PLAC goes, the rest and MAP stay:\n%s", out)
	}
	if rep.ResnRemoved != 1 {
		t.Errorf("want 1, got %d", rep.ResnRemoved)
	}
}

func TestBuildImportWithoutRESNReportsZero(t *testing.T) {
	_, rep := buildFixture(t)
	if rep.ResnRemoved != 0 {
		t.Errorf("want 0, got %d", rep.ResnRemoved)
	}
}

func TestBuildImportLinksStoriesToPeopleAndFamilies(t *testing.T) {
	story := Note{ID: "NGabc", Refn: "G:die-toepferei", Type: own("type.story"), Text: "# Die Töpferei",
		People: []string{"I3"}, Families: []string{"F1", "F99"}}
	out, rep, err := BuildImport(importGed, []Note{story}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if i3 := block(t, out, "0 @I3@ INDI"); i3[len(i3)-1] != "1 NOTE @NGabc@" {
		t.Errorf("person: %q", i3)
	}
	if f1 := block(t, out, "0 @F1@ FAM"); f1[len(f1)-1] != "1 NOTE @NGabc@" {
		t.Errorf("family: %q", f1)
	}
	if rec := block(t, out, "0 @NGabc@ NOTE # Die Töpferei"); rec[len(rec)-2] != "1 REFN G:die-toepferei" || rec[len(rec)-1] != "2 TYPE Geschichte" {
		t.Errorf("note: %q", rec)
	}
	if rep.Links != 2 || strings.Join(rep.Unknown, " ") != "G:die-toepferei:F99" {
		t.Errorf("links %d, unknown %v", rep.Links, rep.Unknown)
	}
}
