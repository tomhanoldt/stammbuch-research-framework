package main

import (
	"fmt"
	"strings"
	"testing"
)

const sample = `0 HEAD
1 CHAR UTF-8
0 @I1@ INDI
1 NAME Jonas /Beispiel/
1 RESN privacy
1 FAMC @F1@
0 @I2@ INDI
1 NAME Karl Walter /Muster/
1 SEX M
1 BIRT
2 DATE 12 MAR 1951
2 PLAC Lindenau
1 DEAT Y
1 OCCU Schlosser
1 FAMC @F2@
2 STAT PROVEN
1 FAMS @F1@
1 SOUR @S1@
2 QUAY 3
0 @I3@ INDI
1 NAME Anton /Muster/
1 SEX M
1 BIRT
2 DATE 7 JUN 1922
1 DEAT Y
1 FAMS @F2@
1 SOUR @S2@
2 QUAY 2
0 @I4@ INDI
1 NAME Erna /Lindner/
1 NAME Erna /Muster/
2 TYPE married
1 SEX F
1 DEAT Y
1 FAMS @F2@
0 @I5@ INDI
1 NAME Hanna /Brandt/
1 SEX F
1 DEAT Y
1 FAMC @F3@
2 STAT CHALLENGED
1 FAMS @F1@
0 @I6@ INDI
1 NAME Otto /Brandt/
1 SEX M
1 DEAT
2 DATE 4 NOV 1947
1 FAMS @F3@
0 @F1@ FAM
1 HUSB @I2@
1 WIFE @I5@
1 CHIL @I1@
0 @F2@ FAM
1 HUSB @I3@
1 WIFE @I4@
1 CHIL @I2@
1 MARR
2 DATE 9 OCT 1950
0 @F3@ FAM
1 HUSB @I6@
1 CHIL @I5@
0 @S1@ SOUR
1 TITL Heiratsurkunde 1950
0 @S2@ SOUR
1 TITL Taufschein 1922
0 TRLR
`

func parseSample(t *testing.T) *Tree {
	t.Helper()
	tr, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return tr
}

func TestParseCountsRecords(t *testing.T) {
	tr := parseSample(t)
	if got := len(tr.People); got != 6 {
		t.Errorf("People = %d, want 6", got)
	}
	if got := len(tr.Families); got != 3 {
		t.Errorf("Families = %d, want 3", got)
	}
	if got := tr.Sources["S1"]; got != "Heiratsurkunde 1950" {
		t.Errorf("Sources[S1] = %q", got)
	}
}

func TestParseNameAndFields(t *testing.T) {
	tr := parseSample(t)
	p := tr.People["I2"]
	if p == nil {
		t.Fatal("I2 missing")
	}
	if p.Given != "Karl Walter" || p.Surname != "Muster" {
		t.Errorf("name = %q / %q", p.Given, p.Surname)
	}
	if p.Birth.Date != "12 MAR 1951" || p.Birth.Place != "Lindenau" {
		t.Errorf("birth = %+v", p.Birth)
	}
	if p.Occupation != "Schlosser" {
		t.Errorf("occupation = %q", p.Occupation)
	}
	if !p.Dead {
		t.Error("I2 should be dead")
	}
}

// A second NAME with TYPE married is an alternative name, not the primary one.
func TestParseKeepsAlternativeName(t *testing.T) {
	tr := parseSample(t)
	p := tr.People["I4"]
	if p.Surname != "Lindner" {
		t.Errorf("primary surname = %q, want Lindner", p.Surname)
	}
	if len(p.AlsoKnown) != 1 || !strings.Contains(p.AlsoKnown[0], "Muster") {
		t.Errorf("AlsoKnown = %v", p.AlsoKnown)
	}
}

func TestParseChildLinkStatus(t *testing.T) {
	tr := parseSample(t)
	if got := tr.People["I2"].ParentStatus; got != "PROVEN" {
		t.Errorf("I2 ParentStatus = %q", got)
	}
	if got := tr.People["I5"].ParentStatus; got != "CHALLENGED" {
		t.Errorf("I5 ParentStatus = %q", got)
	}
	if got := tr.People["I3"].ParentStatus; got != "" {
		t.Errorf("I3 ParentStatus = %q, want empty", got)
	}
}

// A fixture with counter-evidence in it, the way knowledge/EVIDENCE.md section 4a asks for
// it: a disproven parent link next to the accepted one, a person whose only
// parent link is disproven, and rejected candidates marked REFN WIDERLEGT.
//
//	I9 Alfred Echt              I4 Stefan Falsch == I5 Lisa Falsch  (F2)
//	     | PROVEN                 : DISPROVEN to Ida, Georg and Otto,
//	I2 Georg Echt == I3 Eva Echt  : plain link to I7 Ida Falsch (WIDERLEGT)
//	          | CHALLENGED (F1)
//	     I1 Ida Kern          I8 Erna Echt (WIDERLEGT, plain link to F1)
//
// Ida's two parent links are swapped in by disprovenTree, so every test can
// run with the disproven link first and last.
const disprovenSample = `0 HEAD
0 @I1@ INDI
1 NAME Ida /Kern/
1 SEX F
1 DEAT Y
__IDA_FAMC__
0 @I2@ INDI
1 NAME Georg /Echt/
1 SEX M
1 DEAT Y
1 FAMC @F5@
2 STAT PROVEN
1 FAMC @F2@
2 STAT DISPROVEN
1 FAMS @F1@
0 @I3@ INDI
1 NAME Eva /Echt/
1 SEX F
1 DEAT Y
1 REFN INDIZ
2 TYPE Beweisstatus
1 FAMS @F1@
0 @I4@ INDI
1 NAME Stefan /Falsch/
1 SEX M
1 DEAT Y
1 FAMS @F2@
0 @I5@ INDI
1 NAME Lisa /Falsch/
1 SEX F
1 DEAT Y
1 FAMS @F2@
0 @I6@ INDI
1 NAME Otto /Nur/
1 SEX M
1 DEAT Y
1 FAMC @F2@
2 STAT DISPROVEN
2 NOTE WIDERLEGT: synthetische Gegenprobe.
0 @I7@ INDI
1 NAME Ida /Falsch/
1 SEX F
1 DEAT Y
1 REFN WIDERLEGT
2 TYPE Beweisstatus
1 RESN privacy
1 NOTE WIDERLEGT: nicht dieselbe Person wie Ida Kern.
1 FAMC @F2@
0 @I8@ INDI
1 NAME Erna /Echt/
1 SEX F
1 DEAT Y
1 REFN WIDERLEGT
2 TYPE Beweisstatus
1 NOTE WIDERLEGT: keine Schwester von Ida Kern.
1 FAMC @F1@
0 @I9@ INDI
1 NAME Alfred /Echt/
1 SEX M
1 DEAT Y
1 FAMS @F5@
0 @F1@ FAM
1 HUSB @I2@
1 WIFE @I3@
1 CHIL @I1@
1 CHIL @I8@
0 @F2@ FAM
1 HUSB @I4@
1 WIFE @I5@
1 RESN privacy
1 CHIL @I1@
1 CHIL @I2@
1 CHIL @I6@
1 CHIL @I7@
0 @F5@ FAM
1 HUSB @I9@
1 CHIL @I2@
0 TRLR
`

const (
	idaRealLink      = "1 FAMC @F1@\n2 STAT CHALLENGED"
	idaDisprovenLink = "1 FAMC @F2@\n2 STAT DISPROVEN\n2 NOTE WIDERLEGT: synthetische Gegenprobe."
)

// disprovenTree parses the fixture with Ida's disproven parent link either
// before or after the accepted one.
func disprovenTree(t *testing.T, disprovenFirst bool) *Tree {
	t.Helper()
	links := idaRealLink + "\n" + idaDisprovenLink
	if disprovenFirst {
		links = idaDisprovenLink + "\n" + idaRealLink
	}
	tr, err := Parse(strings.NewReader(strings.Replace(disprovenSample, "__IDA_FAMC__", links, 1)))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return tr
}

// bothOrders runs a check once with the disproven link first and once last,
// because the order of FAMC lines in a file must never decide who the parents are.
func bothOrders(t *testing.T, check func(t *testing.T, tr *Tree)) {
	for _, first := range []bool{true, false} {
		name := "disproven-last"
		if first {
			name = "disproven-first"
		}
		t.Run(name, func(t *testing.T) { check(t, disprovenTree(t, first)) })
	}
}

// A disproven parent link is counter-evidence. It never makes anyone a parent,
// wherever it stands among the person's FAMC lines.
func TestDisprovenLinkIsNeverTheParentFamily(t *testing.T) {
	bothOrders(t, func(t *testing.T, tr *Tree) {
		ida := tr.People["I1"]
		if ida.FamC != "F1" {
			t.Errorf("Ida's parent family = %q, want F1", ida.FamC)
		}
		if ida.ParentStatus != "CHALLENGED" {
			t.Errorf("Ida's parent status = %q, want CHALLENGED", ida.ParentStatus)
		}
		if got := len(ida.ParentLinks); got != 2 {
			t.Errorf("Ida keeps %d parent links, want both", got)
		}
		anc := tr.ancestorsOf("I1")
		for _, id := range []string{"I2", "I3", "I9"} {
			if _, ok := anc[id]; !ok {
				t.Errorf("%s should be an ancestor of Ida", tr.People[id].Name())
			}
		}
		for _, id := range []string{"I4", "I5"} {
			if _, ok := anc[id]; ok {
				t.Errorf("%s is a disproven parent and must not be an ancestor", tr.People[id].Name())
			}
		}
	})
}

// With nothing but disproven links a person has no parents at all.
func TestOnlyDisprovenLinksMeanNoParents(t *testing.T) {
	tr := disprovenTree(t, false)
	otto := tr.People["I6"]
	if otto.FamC != "" || otto.ParentStatus != "" {
		t.Errorf("Otto's parents = %q (%q), want none", otto.FamC, otto.ParentStatus)
	}
	if anc := tr.ancestorsOf("I6"); len(anc) != 1 {
		t.Errorf("Otto's ancestors = %v, want only himself", anc)
	}
}

// Of several parent links the best assessed one counts: PROVEN before an
// unassessed link before CHALLENGED. DISPROVEN never counts.
func TestParentLinkPriority(t *testing.T) {
	cases := []struct {
		links []string // status per FAMC line, families F1, F2, ... in this order
		want  string
	}{
		{[]string{"PROVEN", "", "CHALLENGED"}, "F1"},
		{[]string{"CHALLENGED", "", "PROVEN"}, "F3"},
		{[]string{"", "CHALLENGED"}, "F1"},
		{[]string{"CHALLENGED", ""}, "F2"},
		{[]string{"DISPROVEN", "CHALLENGED"}, "F2"},
		{[]string{"CHALLENGED", "DISPROVEN"}, "F1"},
		{[]string{"DISPROVEN", "DISPROVEN"}, ""},
	}
	for _, c := range cases {
		var b strings.Builder
		b.WriteString("0 @I1@ INDI\n1 NAME Test /Person/\n")
		for i, st := range c.links {
			fmt.Fprintf(&b, "1 FAMC @F%d@\n", i+1)
			if st != "" {
				fmt.Fprintf(&b, "2 STAT %s\n", st)
			}
		}
		tr, err := Parse(strings.NewReader(b.String()))
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if got := tr.People["I1"].FamC; got != c.want {
			t.Errorf("links %q: parent family = %q, want %q", c.links, got, c.want)
		}
	}
}

// Counter-evidence stays in the tree as written: every FAMC line keeps its own
// status, the disproven one beside the accepted one and unassessed ones empty.
func TestDisprovenLinksStayInTheTreeAsWritten(t *testing.T) {
	bothOrders(t, func(t *testing.T, tr *Tree) {
		want := map[string]map[string]string{ // person -> family -> status
			"I1": {"F1": "CHALLENGED", "F2": "DISPROVEN"},
			"I2": {"F5": "PROVEN", "F2": "DISPROVEN"},
			"I6": {"F2": "DISPROVEN"},
			"I7": {"F2": ""},
			"I8": {"F1": ""},
		}
		for id, fams := range want {
			links := tr.People[id].ParentLinks
			if len(links) != len(fams) {
				t.Errorf("%s keeps %d parent links, want %d: %+v", id, len(links), len(fams), links)
			}
			for _, l := range links {
				if st, ok := fams[l.Family]; !ok {
					t.Errorf("%s: unexpected link to %s", id, l.Family)
				} else if st != l.Status {
					t.Errorf("%s: link to %s has status %q, want %q", id, l.Family, l.Status, st)
				}
			}
		}
	})
}

// REFN WIDERLEGT marks a rejected candidate; REFN INDIZ an open one.
func TestParseDisprovenCandidate(t *testing.T) {
	tr := disprovenTree(t, false)
	for id, want := range map[string]bool{"I7": true, "I8": true, "I3": false, "I1": false} {
		if got := tr.People[id].Disproven; got != want {
			t.Errorf("%s Disproven = %v, want %v", id, got, want)
		}
	}
}

// A fact marked "TYPE Widerlegte Angabe" stands in the file as counter-evidence
// next to the valid one. It must never fill in what the valid fact leaves open.
const disprovenFactSample = `0 HEAD
0 @I1@ INDI
1 NAME Johann /Probe/
1 SEX M
1 BIRT
2 DATE 1 MAR 1900
1 BIRT
2 DATE 1 APR 1900
2 PLAC Falschdorf
2 TYPE Widerlegte Angabe
1 DEAT
2 DATE AFT 1945
1 DEAT
2 TYPE Widerlegte Angabe
2 PLAC Falschlager
2 SOUR @S1@
3 QUAY 0
1 OCCU Maurer
1 OCCU Bürgermeister
2 TYPE Widerlegte Angabe
1 FAMS @F1@
0 @I2@ INDI
1 NAME Marta /Probe/
1 SEX F
1 BIRT
2 TYPE Widerlegte Angabe
2 DATE 1901
1 FAMS @F1@
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 MARR
2 DATE 1925
2 PLAC Echtstadt
1 MARR
2 TYPE Widerlegte Angabe
2 PLAC Falschstadt
0 @S1@ SOUR
1 TITL Familienerzaehlung
0 TRLR
`

func TestParseIgnoresDisprovenFacts(t *testing.T) {
	tr, err := Parse(strings.NewReader(disprovenFactSample))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	p := tr.People["I1"]
	if p.Birth != (Event{Date: "1 MAR 1900"}) {
		t.Errorf("birth = %+v, want only the valid date", p.Birth)
	}
	if p.Death != (Event{Date: "AFT 1945"}) {
		t.Errorf("death = %+v, want only the valid date", p.Death)
	}
	if !p.Dead {
		t.Error("Johann should be dead")
	}
	if p.Occupation != "Maurer" {
		t.Errorf("occupation = %q, want Maurer", p.Occupation)
	}
	if got := tr.People["I2"].Birth; got != (Event{}) {
		t.Errorf("a birth known only as disproven must stay empty, got %+v", got)
	}
	if got := tr.Families["F1"].Marriage; got != (Event{Date: "1925", Place: "Echtstadt"}) {
		t.Errorf("marriage = %+v, want the valid one", got)
	}
}

// RESN is no longer a filter (the server runs inside the family VPN, behind a login).
// Whether someone lives is only a statement for the narrative: living = no death event
// and born after 1920; no birth year = unknown.
func TestParseLivingStatus(t *testing.T) {
	tr, err := Parse(strings.NewReader(`0 HEAD
0 @I1@ INDI
1 NAME Neu /Jung/
1 BIRT
2 DATE ABT 1985
0 @I2@ INDI
1 NAME Alt /Sterbend/
1 BIRT
2 DATE 3 FEB 1850
1 DEAT
2 DATE 1 JAN 1920
0 @I3@ INDI
1 NAME Alt /Ohnesterbeeintrag/
1 BIRT
2 DATE 3 FEB 1900
0 @I4@ INDI
1 NAME Kein /Jahr/
0 @I5@ INDI
1 NAME Stichjahr /Zwanzig/
1 BIRT
2 DATE 1920
0 @I6@ INDI
1 NAME Jung /Verstorben/
1 BIRT
2 DATE 1990
1 DEAT Y
0 TRLR
`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"I1": LivingYes, "I2": LivingNo, "I3": LivingNo, "I4": LivingUnknown, "I5": LivingNo, "I6": LivingNo,
	}
	for id, w := range want {
		if got := tr.People[id].Living(); got != w {
			t.Errorf("%s: Living() = %q, want %q", id, got, w)
		}
	}
}

func TestParseLivingStatusOfSample(t *testing.T) {
	tr := parseSample(t)
	if got := tr.People["I1"].Living(); got != LivingUnknown {
		t.Errorf("I1 (no year of birth, RESN privacy): %q, want %q", got, LivingUnknown)
	}
	if got := tr.People["I2"].Living(); got != LivingNo {
		t.Errorf("I2 (DEAT): %q, want %q", got, LivingNo)
	}
}

// Everyone keeps all their data, whatever RESN says: no person is hidden or thinned out.
func TestParseKeepsEveryonesDetail(t *testing.T) {
	tr, err := Parse(strings.NewReader(`0 HEAD
0 @I1@ INDI
1 NAME Neu /Jung/
1 RESN privacy
1 BIRT
2 DATE 2 FEB 1985
2 PLAC Musterdorf
1 OCCU Bäcker
1 NOTE Eine Notiz.
0 TRLR
`))
	if err != nil {
		t.Fatal(err)
	}
	p := tr.People["I1"]
	if p.Birth != (Event{Date: "2 FEB 1985", Place: "Musterdorf"}) || p.Occupation != "Bäcker" || len(p.Notes) != 1 {
		t.Errorf("the data of a living person must all be there: %+v", p)
	}
	if p.Living() != LivingYes {
		t.Errorf("Living = %q, want %q", p.Living(), LivingYes)
	}
}

// Estimated and framed dates are shown in German; the model stays raw.
func TestFmtDateNamesEstimatesInGerman(t *testing.T) {
	cases := map[string]string{
		"":                          "",
		"15 AUG 1984":               "15 AUG 1984",
		"1776":                      "1776",
		"ABT 1982":                  "ca. 1982",
		"EST 1772":                  "ca. 1772",
		"CAL 1776":                  "errechnet 1776",
		"BEF 3 FEB 1917":            "vor 3 FEB 1917",
		"AFT 1945":                  "nach 1945",
		"BET JUN 2014 AND JUN 2015": "zwischen JUN 2014 und JUN 2015",
		"FROM 1892 TO 1917":         "von 1892 bis 1917",
		"FROM 1941":                 "ab 1941",
		"TO 1950":                   "bis 1950",
	}
	for in, want := range cases {
		if got := fmtDate(in); got != want {
			t.Errorf("fmtDate(%q) = %q, want %q", in, got, want)
		}
	}
}

// A GEDCOM pointer is exactly one @X…@ id. A malformed pointer such as "@O1004 1006@" (two ids
// in one field, from a shell loop that did not split) must not be parsed as a valid cross-reference.
func TestParseLineRejectsAMalformedPointer(t *testing.T) {
	for _, c := range []struct{ name, line, wantXref string }{
		{"good pointer", "2 OBJE @O1004@", "O1004"},
		{"space inside", "2 OBJE @O1004 1006@", ""},
		{"two pointers", "2 OBJE @O1004@ @O1006@", "O1004"},
	} {
		l, ok := parseLine(c.line)
		if !ok {
			t.Fatalf("%s: not parsed", c.name)
		}
		if l.xref != c.wantXref {
			t.Errorf("%s: xref = %q, want %q", c.name, l.xref, c.wantXref)
		}
	}
}
