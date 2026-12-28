package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An invented family for the material package of a story about Anna (I1) and
// her family.
//
//	I4 Otto Neumann == I5 Frieda Alt        I8 Hans Kraus == I7 Grete Sommer
//	         |                                        |
//	  +------+------+-------+                         |
//	  |             |       |                         |
//	I2 Karl  ==  I3 Berta   I6 Paul == I13 Erna    (I3 Berta Kraus)
//	        |               I10 Baumeister: HILFSPERSON, only CHIL of F2
//	   I1 Anna == I12 Max
//	        |
//	   I11 Lena
//
// Berta also claims I9 Fritz Falsch as father (F9, STAT DISPROVEN); I9 is a
// rejected candidate (REFN WIDERLEGT). Otto's death in Falschdorf is a refuted
// fact (TYPE Widerlegte Angabe).
const materialGed = `0 HEAD
0 @I1@ INDI
1 NAME Anna /Neumann/
1 SEX F
1 BIRT
2 DATE 3 MAR 1990
2 PLAC Lindenau, Musterkreis, Deutschland
1 FAMC @F1@
2 STAT PROVEN
1 FAMS @F4@
0 @I2@ INDI
1 NAME Karl /Neumann/
1 SEX M
1 BIRT
2 DATE ABT 1960
2 PLAC Lindenau, Musterkreis, Deutschland
3 MAP
4 LATI N51.5
4 LONG E11.5
2 SOUR @S1@
3 PAGE Nr. 4
3 QUAY 3
2 OBJE @O2@
1 OCCU Schlosser
1 NOTE FUERS BUCH: Er baute das Haus selbst.
1 NOTE Zweite Notiz,
2 CONT über zwei Zeilen
2 CONC  fortgesetzt.
1 OBJE @O1@
1 OBJE @O6@
1 OBJE @O5@
1 FAMC @F2@
2 STAT PROVEN
1 FAMS @F1@
0 @I3@ INDI
1 NAME Berta /Kraus/
1 SEX F
1 OCCU Töpferin
1 FAMC @F9@
2 STAT DISPROVEN
1 FAMC @F3@
2 STAT CHALLENGED
1 FAMS @F1@
0 @I4@ INDI
1 NAME Otto /Neumann/
1 SEX M
1 OCCU Meilerknecht
1 DEAT
2 DATE BEF 1940
2 PLAC Brückstadt, Musterkreis, Deutschland
1 DEAT
2 TYPE Widerlegte Angabe
2 PLAC Falschdorf, Deutschland
2 NOTE Eine alte Liste nannte Falschdorf.
1 FAMS @F2@
0 @I5@ INDI
1 NAME Frieda /Alt/
1 SEX F
1 DEAT Y
1 FAMS @F2@
0 @I6@ INDI
1 NAME Paul /Neumann/
1 SEX M
1 FAMC @F2@
1 FAMS @F5@
0 @I7@ INDI
1 NAME Grete /Sommer/
1 SEX F
1 FAMS @F3@
0 @I8@ INDI
1 NAME Hans /Kraus/
1 SEX M
1 FAMS @F3@
0 @I9@ INDI
1 NAME Fritz /Falsch/
1 SEX M
1 REFN WIDERLEGT
1 OBJE @O4@
1 FAMS @F9@
0 @I10@ INDI
1 NAME Gustav /Baumeister/
1 SEX M
1 NOTE HILFSPERSON FUER EINEN GEGENBEWEIS: nur angelegt, damit die Legende prüfbar ist.
1 FAMC @F2@
0 @I11@ INDI
1 NAME Lena /Mann/
1 SEX F
1 FAMC @F4@
0 @I12@ INDI
1 NAME Max /Mann/
1 SEX M
1 FAMS @F4@
0 @I13@ INDI
1 NAME Erna /Wagner/
1 SEX F
1 FAMS @F5@
0 @F1@ FAM
1 HUSB @I2@
1 WIFE @I3@
1 CHIL @I1@
1 MARR
2 DATE 12 JUN 1985
2 PLAC Lindenau, Musterkreis, Deutschland
2 SOUR @S1@
3 QUAY 2
0 @F2@ FAM
1 HUSB @I4@
1 WIFE @I5@
1 CHIL @I2@
1 CHIL @I6@
1 CHIL @I10@
0 @F3@ FAM
1 HUSB @I8@
1 WIFE @I7@
1 CHIL @I3@
0 @F4@ FAM
1 HUSB @I12@
1 WIFE @I1@
1 CHIL @I11@
0 @F5@ FAM
1 HUSB @I6@
1 WIFE @I13@
0 @F9@ FAM
1 HUSB @I9@
1 CHIL @I3@
0 @S1@ SOUR
1 TITL Kirchenbuch Lindenau
0 @O1@ OBJE
1 FILE fotos/karl-foto-1980.jpg
2 FORM jpg
3 TYPE photo
2 TITL Karl mit dem Fahrrad, 1980
1 NOTE Aus dem Familienalbum.
0 @O2@ OBJE
1 FILE archion/bilder/lindenau-taufe-1960.png
2 FORM png
3 TYPE document
2 TITL Taufeintrag Lindenau 1960
0 @O3@ OBJE
1 FILE urkunden/brief.tif
2 FORM tif
3 TYPE document
2 TITL Ein Brief
0 @O5@ OBJE
1 FILE urkunden/karte.png
2 FORM png
3 TYPE document
2 TITL Eine Karte
0 @O6@ OBJE
1 FILE https://youtu.be/aB3_dE-6gH9?t=5
2 FORM
3 TYPE video
2 TITL Karl erzählt von der Töpferei
0 @O4@ OBJE
1 FILE fotos/falsch.jpg
2 FORM jpg
3 TYPE photo
2 TITL Fritz Falsch
0 TRLR
`

func parseMaterialTree(t *testing.T) *Tree {
	t.Helper()
	tree, err := Parse(strings.NewReader(materialGed))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// annaCircle is Anna and her family: parents, grandparents, uncle, daughter.
// Her husband and her uncle's wife are only mentioned; the rejected father and
// the helper person stay out.
var annaCircle = []string{"I1", "I2", "I3", "I4", "I5", "I7", "I8", "I6", "I11"}

func TestParseMarksHelperPersons(t *testing.T) {
	tree := parseMaterialTree(t)
	if !tree.People["I10"].Helper {
		t.Error("I10 has a HILFSPERSON note and must be marked as helper")
	}
	if tree.People["I2"].Helper {
		t.Error("I2 is no helper")
	}
}

func TestReadableDate(t *testing.T) {
	for in, want := range map[string]string{
		"3 MAR 1990":                  "3. März 1990",
		"ABT 1960":                    "ca. 1960",
		"BEF 1940":                    "vor 1940",
		"CAL OCT 1902":                "errechnet Oktober 1902",
		"BET JUN 2014 AND 1 JUN 2015": "zwischen Juni 2014 und 1. Juni 2015",
	} {
		if got := readableDate(in); got != want {
			t.Errorf("readableDate(%q) = %q, want %q", in, got, want)
		}
	}
}

func writeMaterialFixture(t *testing.T) (string, MaterialSources) {
	t.Helper()
	dir := t.TempDir()
	urk := filepath.Join(dir, "urkunden")
	for _, f := range []string{"fotos/karl-foto-1980.jpg", "archion/bilder/lindenau-taufe-1960.png", "fotos/falsch.jpg", "karte.png"} {
		p := filepath.Join(urk, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("bild "+f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, MaterialSources{
		GED:      materialGed,
		Stoff:    stoffFixture,
		Places:   placesFixture,
		Urkunden: urk,
	}
}

var stoffFixture = []StoffFile{
	{Name: "RAW-MATERIAL.md", Text: `# Notizen

## 0. Regeln
So wird geschrieben.

` + "```bash\n# kein Abschnitt\nmake buch\n```" + `

## I. Die Töpferei
*Linie Kraus (@I3@).*

- Berta @I3@ führte die Töpferei.
- Ein Fremder @I99@ wohnte nebenan.
  Seine Geschichte geht weiter.
- Ein Satz ohne Person.
- Die Familie Wagner wohnte am Teich.

## II. Fremde Linie
- Nur @I99@.

## III. Die Neumanns
Die Neumanns waren Köhler. [ÜBERHOLT am 1.1.2000: früher hieß es Flößer]
`},
	{Name: "PROOF-CHAINS.md", Text: `# Beweisketten

## Inhalt

| Nr. | Ergebnis | Status |
|---|---|---|
| K1 | Karl ist Ottos Sohn | BELEG |

# Linie Neumann

## K1. Karl ist Ottos Sohn.
Status: BELEG · Stand: 1.1.2000
Personen: Karl @I2@, Otto @I4@
Glieder: Taufe.

## K2. Ein Fremder.
Status: INDIZ
Personen: X @I99@

## K3. (entfallen 1.1.2000)
Früher über Karl @I2@.

# Offene Ketten

| Frage | was vorliegt | fehlt |
|---|---|---|
| Ottos Vater (K1) | Taufe | Trauung |
| Der Fremde (K2) | nichts | alles |

# Anhang

## Altes
Karl @I2@ irgendwo.
`},
	{Name: "CONTRADICTIONS.md", Text: `# Widersprüche

## 1. Zwei Sterbedaten für Otto
Otto Neumann starb 1939 oder 1940.

## 2. Ganz fremd
Nur @I99@.

## 3. Ohne Bezug
Ein Schreiber verwechselte zwei Dörfer.

## 4. Vor allem Wagner
Wagner, Wagner und einmal Neumann.

## Was daraus folgt
Otto Neumann lehrt uns etwas.

## 5. Noch einmal Otto
Otto Neumann.
`},
	{Name: "TIME-PICTURES.md", Text: `# Zeitbilder

## Köhlerei

### Was ein Meilerknecht war
Er schaufelte Kohle.

### Was ein Flößer war
Er band Stämme zu Flößen.

## Orte

### Lindenau im Wandel
Das Dorf wuchs.
`},
}

var placesFixture = []PlaceFeature{
	{ID: "lindenau", Name: "Lindenau (Musterkreis)", Today: "Lindenau, Musterkreis", Gebiet: "Mitte", Status: "BELEG",
		Lat: 51.4, Lon: 11.4, Personen: []string{"@I2@"},
		Ereignisse: []string{"Karl Neumann * um 1960", "Fremder Hahn † 1900"}},
	{ID: "fremdort", Name: "Fremdort", Today: "Fremdort", Status: "BELEG", Lat: 50, Lon: 10, Personen: []string{"@I99@"}},
	{ID: "bahnhof", Name: "Bahnhof Brückstadt", Today: "Brückstadt, Bahnhof", Status: "NEBENWEG", Lat: 52, Lon: 12,
		NebenwegBezug: []string{"@I4@"}, Ereignisse: []string{"Hier fuhren die Züge"}},
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWriteMaterialWritesEveryFile(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	out := filepath.Join(dir, "arbeit")
	if _, err := WriteMaterial(annaCircle, src, out); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"personenkreis.md", "stoff.md", "bilder.tsv", "orte.json",
		"personen/I1.md", "personen/I2.md", "personen/I6.md", "personen/I11.md"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s: %v", f, err)
		}
	}
	for _, f := range []string{"personen/I9.md", "personen/I10.md", "personen/I12.md"} {
		if _, err := os.Stat(filepath.Join(out, f)); err == nil {
			t.Errorf("%s must not be written", f)
		}
	}
}

func TestPersonFileHasEverything(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	out := filepath.Join(dir, "arbeit")
	if _, err := WriteMaterial(annaCircle, src, out); err != nil {
		t.Fatal(err)
	}
	md := readFile(t, filepath.Join(out, "personen", "I2.md"))
	for _, want := range []string{
		"# Karl Neumann (@I2@)",
		"Vater",
		"Geburt",
		"ca. 1960",
		"Lindenau, Musterkreis, Deutschland",
		"@S1@ Kirchenbuch Lindenau",
		"Nr. 4",
		"QUAY 3",
		"FUERS BUCH: Er baute das Haus selbst.",
		"Zweite Notiz,\n  über zwei Zeilen fortgesetzt.",
		"@O1@",
		"karl-foto-1980.jpg",
		"@O2@",
		"Abstammung: belegt",
		"Heirat", // the marriage from the family record
		"12. Juni 1985",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("personen/I2.md lacks %q:\n%s", want, md)
		}
	}
	otto := readFile(t, filepath.Join(out, "personen", "I4.md"))
	if !strings.Contains(otto, "WIDERLEGT") || !strings.Contains(otto, "Falschdorf") || !strings.Contains(otto, "GEGENBEWEIS (knowledge/EVIDENCE.md §4a)") {
		t.Errorf("a refuted fact stays, marked as refuted:\n%s", otto)
	}
	berta := readFile(t, filepath.Join(out, "personen", "I3.md"))
	if !strings.Contains(berta, "DISPROVEN") || !strings.Contains(berta, "Fritz Falsch") {
		t.Errorf("Berta's disproven parentage is named as such:\n%s", berta)
	}
}

func TestStoffTakesOnlyTheCircle(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	out := filepath.Join(dir, "arbeit")
	if _, err := WriteMaterial(annaCircle, src, out); err != nil {
		t.Fatal(err)
	}
	md := readFile(t, filepath.Join(out, "stoff.md"))
	for _, want := range []string{
		"RAW-MATERIAL.md › 0. Regeln",
		"make buch", // a code block is no heading
		"RAW-MATERIAL.md › I. Die Töpferei",
		"Berta @I3@ führte die Töpferei.",
		"Ein Satz ohne Person.",
		"RAW-MATERIAL.md › III. Die Neumanns",
		"ÜBERHOLT",
		"PROOF-CHAINS.md › K1.",
		"ENTFALLEN",        // K3 names I2: kept, but marked
		"Ottos Vater (K1)", // open chain row of an included chain
		"CONTRADICTIONS.md › 1. Zwei Sterbedaten für Otto",
		"TIME-PICTURES.md › Köhlerei › Was ein Meilerknecht war",
		"TIME-PICTURES.md › Orte › Lindenau im Wandel",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("stoff.md lacks %q", want)
		}
	}
	for _, not := range []string{
		"Ein Fremder @I99@", "Seine Geschichte geht weiter", "II. Fremde Linie", "K2. Ein Fremder",
		"Der Fremde (K2)", "Ganz fremd", "Was ein Flößer war", "Ohne Bezug", "Die Familie Wagner", "Vor allem Wagner", "# kein Abschnitt\n\n", "Altes",
	} {
		if strings.Contains(md, not) {
			t.Errorf("stoff.md must not contain %q:\n%s", not, md)
		}
	}
}

func TestStoffIndexPointsAtTheLines(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	out := filepath.Join(dir, "arbeit")
	rep, err := WriteMaterial(annaCircle, src, out)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(readFile(t, filepath.Join(out, "stoff.md")), "\n")
	if len(rep.Stoff) == 0 {
		t.Fatal("no stoff units")
	}
	for _, u := range rep.Stoff {
		if u.From < 1 || u.To < u.From || u.To > len(lines) {
			t.Fatalf("unit %s has lines %d-%d of %d", u.Anchor, u.From, u.To, len(lines))
		}
		if !strings.HasPrefix(lines[u.From-1], "## ["+u.Anchor+"] ") {
			t.Errorf("line %d is %q, want the heading of %s", u.From, lines[u.From-1], u.Anchor)
		}
	}
}

func TestBilderTSV(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	out := filepath.Join(dir, "arbeit")
	if _, err := WriteMaterial(annaCircle, src, out); err != nil {
		t.Fatal(err)
	}
	rows, err := readMediaRows(filepath.Join(out, "bilder.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	byObj := map[string]MediaRow{}
	for _, r := range rows {
		byObj[r.Object] = r
	}
	foto := byObj["@O1@"]
	if foto.File != "karl-foto-1980.jpg" || foto.Path != "fotos/karl-foto-1980.jpg" || foto.Kind != "Foto" ||
		!foto.Allowed || foto.Persons != "@I2@" || foto.Title != "Karl mit dem Fahrrad, 1980" ||
		foto.Note != "Aus dem Familienalbum." {
		t.Errorf("photo row = %+v", foto)
	}
	kb := byObj["@O2@"]
	if kb.Path != "archion/bilder/lindenau-taufe-1960.png" || kb.Kind != "Dokument" {
		t.Errorf("church book row = %+v", kb)
	}
	// a video of YouTube is no file: its row gives the address a story shows it by
	if video := byObj["@O6@"]; video.Kind != "Video" || video.File != "https://www.youtube.com/watch?v=aB3_dE-6gH9" || video.Path != video.File ||
		!video.Allowed || video.Title != "Karl erzählt von der Töpferei" {
		t.Errorf("video row = %+v", video)
	}
	// a FILE is its path below scratchpad/facsimiles: a file of the same name elsewhere is not it
	if karte, ok := byObj["@O5@"]; !ok || karte.Path != "" {
		t.Errorf("urkunden/karte.png is missing below the pictures, but its row is %+v (%v)", karte, ok)
	}
	if _, ok := byObj["@O4@"]; ok {
		t.Error("a picture of a rejected candidate is not part of the material")
	}
	if rows[0].Object != "@O1@" {
		t.Errorf("photos come first, got %+v", rows[0])
	}
}

func TestOrteJSON(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	out := filepath.Join(dir, "arbeit")
	if _, err := WriteMaterial(annaCircle, src, out); err != nil {
		t.Fatal(err)
	}
	places, err := readMaterialPlaces(filepath.Join(out, "orte.json"))
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]MaterialPlace{}
	for _, p := range places {
		byKey[p.Key] = p
	}
	l, ok := byKey["lindenau"]
	if !ok {
		t.Fatalf("Lindenau missing: %+v", places)
	}
	if l.Lat != 51.4 || l.Lon != 11.4 || l.Short != "Lindenau" {
		t.Errorf("Lindenau = %+v (places.geojson point and short name)", l)
	}
	if strings.Join(l.Persons, " ") != "@I1@ @I2@ @I3@" {
		t.Errorf("Lindenau persons = %v", l.Persons)
	}
	if strings.Join(l.Years, " ") != "1960 1985 1990" {
		t.Errorf("Lindenau years = %v", l.Years)
	}
	if l.Text == "" {
		t.Error("each place needs a short text")
	}
	if strings.Contains(strings.Join(l.FromOrte, "|"), "Fremder Hahn") {
		t.Errorf("lines of places.geojson naming nobody of the circle are dropped: %v", l.FromOrte)
	}
	// Brückstadt has no MAP and no feature: listed, but without a point.
	if b, ok := byKey["brueckstadt"]; !ok {
		t.Error("Brückstadt is a place of the circle even without coordinates")
	} else if b.Source != "" {
		t.Errorf("Brückstadt has no coordinates, got %+v", b)
	}
	if _, ok := byKey["fremdort"]; ok {
		t.Error("a place of strangers is not part of the material")
	}
	if n, ok := byKey["bahnhof"]; !ok || n.Status != "NEBENWEG" {
		t.Errorf("a side road hanging on Otto belongs in: %+v", n)
	}
	if _, ok := byKey["falschdorf"]; ok {
		t.Error("a refuted place is not a place of the material")
	}
}

func TestStoffRefusesADoubleAnchor(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	src.Stoff = []StoffFile{{Name: "PROOF-CHAINS.md", Text: "# Ketten\n\n## K1. Erste.\nPersonen: @I2@\n\n## K1. Zweite.\nPersonen: @I4@\n"}}
	_, err := WriteMaterial(annaCircle, src, filepath.Join(dir, "arbeit"))
	if err == nil || !strings.Contains(err.Error(), "anchor K1 twice: ") {
		t.Errorf("two chains K1 must be refused, got %v", err)
	}
}

// readMediaRows reads bilder.tsv back.
func readMediaRows(path string) ([]MediaRow, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) == 0 || lines[0] != mediaHeader {
		return nil, fmt.Errorf("%s: unexpected header", path)
	}
	var rows []MediaRow
	for i, l := range lines[1:] {
		f := strings.Split(l, "\t")
		if len(f) != 8 {
			return nil, fmt.Errorf("%s:%d: %d columns, want 8", path, i+2, len(f))
		}
		rows = append(rows, MediaRow{File: f[0], Path: f[1], Object: f[2], Persons: f[3], Kind: f[4],
			Allowed: f[5] == "ja", Title: f[6], Note: f[7]})
	}
	return rows, nil
}

// readMaterialPlaces reads orte.json back.
func readMaterialPlaces(path string) ([]MaterialPlace, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []MaterialPlace
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return out, nil
}

func TestWriteMaterialForThePeopleOfAStory(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	out := filepath.Join(dir, "geschichte")
	rep, err := WriteMaterial([]string{"I2", "I4"}, src, out)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"personen/I2.md", "personen/I4.md", "personenkreis.md", "stoff.md", "bilder.tsv", "orte.json"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "personen", "I1.md")); err == nil {
		t.Error("only the people of the story")
	}
	kreis := readFile(t, filepath.Join(out, "personenkreis.md"))
	for _, want := range []string{"# Personen der Geschichte", "@I4@ Otto Neumann — Vater von Karl Neumann", "@I3@ Berta Kraus, verheiratet mit @I2@"} {
		if !strings.Contains(kreis, want) {
			t.Errorf("personenkreis.md lacks %q:\n%s", want, kreis)
		}
	}
	if !strings.HasPrefix(readFile(t, filepath.Join(out, "stoff.md")), "# Stoff: Geschichte über I2 I4") {
		t.Error("stoff.md title")
	}
	for _, u := range rep.Stoff {
		if u.Anchor == "N2" && len(u.Persons) > 0 && strings.Contains(strings.Join(u.Persons, " "), "@I3@") {
			t.Errorf("Berta is not in this story: %+v", u)
		}
	}
	if _, err := WriteMaterial(nil, src, out); err == nil || err.Error() != "material: no people" {
		t.Errorf("a story without people has no material, got %v", err)
	}
	src.Stoff = []StoffFile{{Name: "NOTIZEN.md", Text: "# Notizen\n"}}
	if _, err := WriteMaterial([]string{"I2"}, src, out); err == nil ||
		err.Error() != "unknown narrative file NOTIZEN.md (expected RAW-MATERIAL.md, PROOF-CHAINS.md, CONTRADICTIONS.md, TIME-PICTURES.md)" {
		t.Errorf("a narrative file the tool does not know must be refused, got %v", err)
	}
}
