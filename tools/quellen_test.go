package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Synthetic fixtures only: no real family data in the source-check tests.

const quellenGed = `0 HEAD
1 GEDC
2 VERS 5.5.1
0 @I1@ INDI
1 NAME Anna /Muster/
1 BIRT
2 DATE 1 JAN 1900
2 PLAC Musterdorf
2 SOUR @S1@
3 QUAY 3
1 DEAT Y
1 OCCU Schmiedin
1 SOUR @S1@
1 FAMS @F1@
0 @I2@ INDI
1 NAME Bernd /Beispiel/
1 BIRT
2 DATE 2 FEB 1898
2 SOUR @S1@
1 DEAT
2 DATE 3 MAR 1950
2 PLAC Beispielstadt
3 MAP
4 LATI N1
2 SOUR @S1@
1 FAMS @F1@
0 @I3@ INDI
1 NAME Carla /Ohnequelle/
1 SEX F
1 NOTE nichts belegt
0 @I4@ INDI
1 NAME Dora /Nurperson/
1 SOUR @S1@
1 RESI
2 PLAC Nirgendwo
0 @I5@ INDI
1 NAME Erwin /Widerlegt/
1 REFN WIDERLEGT
2 TYPE Beweisstatus
1 BIRT
2 DATE 1 JAN 1700
0 @I6@ INDI
1 NAME Frieda /Hilfe/
1 NOTE HILFSPERSON FUER EINEN GEGENBEWEIS: Bezugspunkt
1 DEAT Y
0 @I7@ INDI
1 NAME Gustav /Gegenbeweis/
1 REFN WIDERLEGT
1 SOUR @S1@
1 BIRT
2 DATE 1 JAN 1701
0 @F1@ FAM
1 HUSB @I2@
1 WIFE @I1@
1 CHIL @I4@
1 SOUR @S1@
1 MARR
2 DATE 4 APR 1920
2 PLAC Musterdorf
1 DIV
2 DATE 5 MAY 1930
2 SOUR @S1@
0 @F2@ FAM
1 HUSB @I2@
1 CHIL @I3@
0 @S1@ SOUR
1 TITL Eine Quelle
0 TRLR
`

func runQuellen(t *testing.T, ged string) *SourceReport {
	t.Helper()
	rep, err := CheckSources(strings.NewReader(ged))
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func TestCheckSourcesPersonWithoutSource(t *testing.T) {
	rep := runQuellen(t, quellenGed)
	var got []string
	for _, g := range rep.Persons {
		got = append(got, g.Xref)
	}
	// I3: no SOUR anywhere. I4 has a person-level SOUR, I1/I2 have event sources.
	if strings.Join(got, ",") != "I3" {
		t.Errorf("persons without a SOUR: want I3, got %v", got)
	}
	if rep.Persons[0].Name != "Carla Ohnequelle" || rep.Persons[0].Line != 27 {
		t.Errorf("wrong name or line: %+v", rep.Persons[0])
	}
}

func TestCheckSourcesFactWithoutSource(t *testing.T) {
	rep := runQuellen(t, quellenGed)
	type key struct{ xref, tag string }
	got := map[key]SourceGap{}
	for _, g := range rep.Facts {
		got[key{g.Xref, g.Tag}] = g
	}
	want := []key{
		{"I1", "DEAT"}, // "1 DEAT Y" without sublines is a claim
		{"I1", "OCCU"}, // the SOUR of the person is not enough
		{"I4", "RESI"}, // the SOUR of the person is not enough
		{"F1", "MARR"}, // the SOUR of the family is not enough
	}
	for _, k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("%v without a SOUR is not reported", k)
		}
	}
	if len(rep.Facts) != len(want) {
		t.Errorf("want %d claims, got %d: %+v", len(want), len(rep.Facts), rep.Facts)
	}
	// Claims with a source are not reported: BIRT with a SOUR, DEAT with a SOUR on a deeper level, DIV.
	for _, k := range []key{{"I1", "BIRT"}, {"I2", "BIRT"}, {"I2", "DEAT"}, {"F1", "DIV"}} {
		if _, ok := got[k]; ok {
			t.Errorf("%v has a SOUR and must not be reported", k)
		}
	}
	if g := got[key{"I4", "RESI"}]; g.Detail != "Nirgendwo" || g.Line != 34 {
		t.Errorf("wrong detail or line of I4 RESI: %+v", g)
	}
	if g := got[key{"F1", "MARR"}]; g.Name != "Bernd Beispiel + Anna Muster" || g.Detail != "4 APR 1920, Musterdorf" {
		t.Errorf("family: wrong name or detail: %+v", g)
	}
	if g := got[key{"I1", "OCCU"}]; g.Detail != "Schmiedin" {
		t.Errorf("the value of the occupation is missing: %+v", g)
	}
}

func TestCheckSourcesCounterEvidenceSeparate(t *testing.T) {
	rep := runQuellen(t, quellenGed)
	// I5 (WIDERLEGT) and I6 (HILFSPERSON) without any SOUR: reported apart.
	var got []string
	for _, g := range rep.Counter {
		got = append(got, g.Xref)
	}
	if strings.Join(got, ",") != "I5,I6" {
		t.Errorf("counter-evidence persons without a SOUR: want I5,I6, got %v", got)
	}
	// Their claims (I5 BIRT, I6 DEAT Y) and I7 are not among the ordinary findings.
	for _, g := range append(append([]SourceGap{}, rep.Persons...), rep.Facts...) {
		if g.Xref == "I5" || g.Xref == "I6" || g.Xref == "I7" {
			t.Errorf("counter-evidence %s does not belong to the ordinary findings: %+v", g.Xref, g)
		}
	}
}

func TestCheckSourcesFamilyWithoutFactsIsQuiet(t *testing.T) {
	rep := runQuellen(t, quellenGed)
	for _, g := range rep.Facts {
		if g.Xref == "F2" {
			t.Errorf("a family without an event (only an edge) is not reported: %+v", g)
		}
	}
}

func TestCheckSourcesCleanTree(t *testing.T) {
	rep := runQuellen(t, "0 @I1@ INDI\n1 NAME A /B/\n1 BIRT\n2 DATE 1 JAN 1900\n2 SOUR @S1@\n0 @S1@ SOUR\n1 TITL T\n0 TRLR\n")
	if rep.Count() != 0 {
		t.Errorf("a clean tree: want 0 findings, got %d: %+v", rep.Count(), rep)
	}
}

func TestSourceReportOrderAndText(t *testing.T) {
	rep := runQuellen(t, quellenGed)
	txt := rep.Text()
	// Natural order: F1, I1, I3, I4; within a person by line.
	order := []string{"F1 ", "I1 ", "I3 ", "I4 "}
	last := -1
	for _, o := range order {
		i := strings.Index(txt, "- "+o)
		if i < 0 {
			t.Fatalf("the report lacks %q:\n%s", o, txt)
		}
		if i < last {
			t.Errorf("%q comes too early:\n%s", o, txt)
		}
		last = i
	}
	for _, s := range []string{"| line 27", "(line 27)", "## Findings (a person without any SOUR: INDI; otherwise a claim without a SOUR of its own)",
		"## Counter-evidence persons without a SOUR (WIDERLEGT, HILFSPERSON)", "## By person", "- person without any SOUR (line 27)", "## Totals",
		"- Persons without a SOUR: 1", "- Claims without a SOUR: 4 (persons 3, families 1)", "- Counter-evidence persons without a SOUR: 2", "- Findings in total: 7 in "} {
		if !strings.Contains(txt, s) {
			t.Errorf("the report lacks %q:\n%s", s, txt)
		}
	}
	// I1 has two findings: grouped by person, the person is one heading.
	if n := strings.Count(txt, "### I1 "); n != 1 {
		t.Errorf("heading of the group I1 %d times, want 1", n)
	}
}

func TestNaturalXrefOrder(t *testing.T) {
	if !xrefLess("I2", "I10") || xrefLess("I10", "I2") || !xrefLess("F9", "I1") || xrefLess("I3", "I3") {
		t.Error("xrefLess does not sort naturally")
	}
}

func TestReportSourcesExitAndWarn(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.ged")
	if err := os.WriteFile(path, []byte(quellenGed), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	n, err := reportSources(path, &buf)
	if err != nil || n == 0 || buf.Len() == 0 {
		t.Fatalf("want findings: n=%d err=%v", n, err)
	}
	if _, err := reportSources(filepath.Join(dir, "gibtsnicht.ged"), &buf); err == nil {
		t.Error("a missing file must be an error")
	}
}

func TestCheckSourcesIgnoresRESN(t *testing.T) {
	// The living are no longer marked (no RESN in the tree): the word alone hides nothing.
	rep := runQuellen(t, "0 @I1@ INDI\n1 NAME A /B/\n1 RESN privacy\n1 SOUR @S1@\n1 FAMS @F1@\n0 @F1@ FAM\n1 HUSB @I1@\n1 MARR\n2 DATE 1 JAN 1990\n2 PLAC Ort\n0 TRLR\n")
	if len(rep.Facts) != 1 || rep.Facts[0].Detail != "1 JAN 1990, Ort" {
		t.Errorf("RESN must not change the report: %+v", rep.Facts)
	}
}

// A link to the parents that is called PROVEN names the record that proves it: a citation under
// the FAMC, with its QUAY (knowledge/EVIDENCE.md, section 2). A note alone is no citation. The
// app reads the evidence for the link there.
const linksGed = `0 HEAD
0 @I1@ INDI
1 NAME Anna /Muster/
1 SOUR @S1@
1 FAMC @F1@
2 PEDI birth
2 STAT PROVEN
2 SOUR @S1@
3 PAGE Blatt 4
3 QUAY 3
0 @I2@ INDI
1 NAME Bernd /Muster/
1 SOUR @S1@
1 FAMC @F1@
2 STAT proven
2 NOTE BELEG: Taufeintrag nennt beide Eltern (Quelle S1)
0 @I3@ INDI
1 NAME Carla /Muster/
1 SOUR @S1@
1 FAMC @F1@
2 STAT PROVEN
2 SOUR @S1@
3 PAGE Blatt 9
0 @I4@ INDI
1 NAME Dora /Muster/
1 SOUR @S1@
1 FAMC @F1@
2 STAT CHALLENGED
2 NOTE INDIZ: Name und Ort passen
0 @I5@ INDI
1 NAME Emil /Muster/
1 SOUR @S1@
1 FAMC @F1@
0 @I6@ INDI
1 NAME Frieda /Muster/
1 SOUR @S1@
1 FAMC @F2@
2 STAT DISPROVEN
2 NOTE WIDERLEGT: anderer Vater im Taufeintrag
1 FAMC @F1@
2 STAT PROVEN
0 @I7@ INDI
1 NAME Gustav /Muster/
1 SOUR @S1@
1 FAMS @F1@
0 @I8@ INDI
1 NAME Helene /Beispiel/
1 SOUR @S1@
1 FAMS @F1@
0 @F1@ FAM
1 HUSB @I7@
1 WIFE @I8@
0 @F2@ FAM
0 @S1@ SOUR
1 TITL Kirchenbuch Musterdorf
0 TRLR
`

func TestProvenLinksNeedACitation(t *testing.T) {
	rep := runQuellen(t, linksGed)
	if len(rep.Links) != 3 {
		t.Fatalf("want 3 links to report (a note only, a citation without QUAY, no citation at all), got %d: %+v", len(rep.Links), rep.Links)
	}
	want := []struct {
		xref, detail string
		line         int
	}{
		{"I2", "F1 (Gustav Muster + Helene Beispiel): no SOUR", 14},
		{"I3", "F1 (Gustav Muster + Helene Beispiel): SOUR without a QUAY", 20},
		{"I6", "F1 (Gustav Muster + Helene Beispiel): no SOUR", 40},
	}
	for i, w := range want {
		g := rep.Links[i]
		if g.Xref != w.xref || g.Tag != "FAMC" || g.Detail != w.detail || g.Line != w.line {
			t.Errorf("link %d: got %+v, want %+v", i, g, w)
		}
	}
	if rep.Links[0].Name != "Bernd Muster" {
		t.Errorf("the child's name: %q", rep.Links[0].Name)
	}
}

// The links are a warning: they are listed and counted for themselves, and neither the number
// of findings nor the exit of make sources depends on them.
func TestProvenLinksAreAWarning(t *testing.T) {
	rep := runQuellen(t, linksGed)
	if rep.Count() != 0 {
		t.Errorf("links without a citation count as findings: %d", rep.Count())
	}
	txt := rep.Text()
	for _, s := range []string{
		"## Proven links to the parents without a citation (warning: knowledge/EVIDENCE.md, section 2)",
		"- I2 Bernd Muster | FAMC | F1 (Gustav Muster + Helene Beispiel): no SOUR | line 14",
		"- I3 Carla Muster | FAMC | F1 (Gustav Muster + Helene Beispiel): SOUR without a QUAY | line 20",
		"- Proven links to the parents without a citation (warning): 3",
		"- Findings in total: 0 in 0 records",
	} {
		if !strings.Contains(txt, s) {
			t.Errorf("the report lacks %q:\n%s", s, txt)
		}
	}
	if strings.Contains(txt, "### I2 ") {
		t.Errorf("a warning stands among the findings by person:\n%s", txt)
	}
	clean := runQuellen(t, "0 @I1@ INDI\n1 NAME A /B/\n1 SOUR @S1@\n1 FAMC @F1@\n2 STAT PROVEN\n2 SOUR @S1@\n3 QUAY 2\n0 @F1@ FAM\n0 @S1@ SOUR\n1 TITL T\n0 TRLR\n")
	if len(clean.Links) != 0 || !strings.Contains(clean.Text(), "- Proven links to the parents without a citation (warning): 0") {
		t.Errorf("a cited link is reported: %+v", clean.Links)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "t.ged")
	if err := os.WriteFile(path, []byte(linksGed), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if n, err := reportSources(path, &buf); err != nil || n != 0 {
		t.Errorf("warnings stop make sources: n=%d err=%v", n, err)
	}
}
