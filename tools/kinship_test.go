package main

import (
	"strings"
	"testing"
)

// A fixture with explicit sexes, an in-law and an unconnected person, so the
// kinship labels can be checked in both directions.
//
//	   I10 Otto == I11 Frieda      I20 Kurt == I21 Grete
//	            |                           |
//	   +--------+--------+          +-------+-------+
//	   |                 |          |               |
//	I12 Paul   ==   I13 Hanna   I18 Ernst        I14 Lotte (sister of Paul)
//	        |
//	   +----+----+
//	   |         |
//	I16 Jan   I17 Lena          I15 Walter is only married to I16.
const kinSample = `0 HEAD
0 @I10@ INDI
1 NAME Otto /Alt/
1 SEX M
1 DEAT Y
1 FAMS @F10@
0 @I11@ INDI
1 NAME Frieda /Alt/
1 SEX F
1 DEAT Y
1 FAMS @F10@
0 @I12@ INDI
1 NAME Paul /Alt/
1 SEX M
1 BIRT
2 DATE 1 JAN 1930
1 DEAT Y
1 OCCU Lehrer
1 FAMC @F10@
2 STAT PROVEN
1 FAMS @F12@
1 SOUR @S1@
2 QUAY 3
0 @I13@ INDI
1 NAME Hanna /Berg/
1 SEX F
1 DEAT Y
1 FAMC @F20@
2 STAT CHALLENGED
1 FAMS @F12@
1 SOUR @S2@
2 QUAY 1
0 @I14@ INDI
1 NAME Lotte /Alt/
1 SEX F
1 DEAT Y
1 FAMC @F10@
0 @I15@ INDI
1 NAME Walter /Weit/
1 SEX M
1 DEAT Y
1 FAMS @F16@
0 @I18@ INDI
1 NAME Ernst /Berg/
1 SEX M
1 DEAT Y
1 FAMC @F20@
0 @I16@ INDI
1 NAME Jan /Alt/
1 SEX M
1 RESN privacy
1 BIRT
2 DATE 2 FEB 1980
1 FAMC @F12@
2 STAT PROVEN
1 FAMS @F16@
0 @I17@ INDI
1 NAME Lena /Alt/
1 SEX F
1 RESN privacy
1 FAMC @F12@
2 STAT PROVEN
0 @I20@ INDI
1 NAME Kurt /Berg/
1 SEX M
1 DEAT Y
1 FAMS @F20@
1 NOTE Soll vom Brueckengelaender gefallen sein.
0 @I21@ INDI
1 NAME Grete /Berg/
1 SEX F
1 DEAT Y
1 FAMS @F20@
0 @F10@ FAM
1 HUSB @I10@
1 WIFE @I11@
1 CHIL @I12@
1 CHIL @I14@
0 @F12@ FAM
1 HUSB @I12@
1 WIFE @I13@
1 CHIL @I16@
1 CHIL @I17@
0 @F16@ FAM
1 HUSB @I15@
1 WIFE @I16@
0 @F20@ FAM
1 HUSB @I20@
1 WIFE @I21@
1 CHIL @I13@
1 CHIL @I18@
0 @S1@ SOUR
1 TITL Geburtsurkunde Paul 1930
0 @S2@ SOUR
1 TITL Erzaehlung der Familie
0 TRLR
`

func parseKin(t *testing.T) *Tree {
	t.Helper()
	tr, err := Parse(strings.NewReader(kinSample))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return tr
}

// The same person carries a different name depending on who is being told
// about them: Jan's father is Lena's father too, but Jan's husband is her brother-in-law.
func TestKinshipLabelsFromTom(t *testing.T) {
	tr := parseKin(t)
	cases := map[string]string{
		"I16": "du selbst",
		"I12": "Vater",
		"I13": "Mutter",
		"I17": "Schwester",
		"I10": "Großvater väterlicherseits",
		"I11": "Großmutter väterlicherseits",
		"I20": "Großvater mütterlicherseits",
		"I14": "Tante väterlicherseits",
		"I18": "Onkel mütterlicherseits",
		"I15": "Ehemann",
	}
	for id, want := range cases {
		k, ok := tr.Kinship("I16", id)
		if !ok {
			t.Errorf("%s: no kinship found", id)
			continue
		}
		if got := k.Label(tr.People[id].Sex); got != want {
			t.Errorf("Kinship(I16, %s) = %q, want %q", id, got, want)
		}
	}
}

// Seen from the father, the children are children and the parents parents.
func TestKinshipLabelsFromPaul(t *testing.T) {
	tr := parseKin(t)
	cases := map[string]string{
		"I16": "Sohn",
		"I17": "Tochter",
		"I10": "Vater",
		"I14": "Schwester",
		"I20": "Schwiegervater",
	}
	for id, want := range cases {
		k, ok := tr.Kinship("I12", id)
		if !ok {
			t.Errorf("%s: no kinship found", id)
			continue
		}
		if got := k.Label(tr.People[id].Sex); got != want {
			t.Errorf("Kinship(I12, %s) = %q, want %q", id, got, want)
		}
	}
}

// Someone who only married in has no blood path; they must still be placed,
// and placed by way of the relative they married.
func TestKinshipMarriedIn(t *testing.T) {
	tr := parseKin(t)
	k, ok := tr.Kinship("I12", "I21")
	if !ok {
		t.Fatal("Grete has no relation to Paul")
	}
	if k.Via == "" {
		t.Errorf("Grete should be related by marriage, got %+v", k)
	}
	if got := k.Label("F"); got != "Schwiegermutter" {
		t.Errorf("label = %q, want Schwiegermutter", got)
	}
}

// The deep collateral branches are where German genealogy gets its long words,
// and where a generated label most easily turns into nonsense.
func TestKinLabelDeepBranches(t *testing.T) {
	cases := []struct {
		k    Kin
		sex  string
		want string
	}{
		{Kin{Up: 4, Down: 0}, "F", "Ururgroßmutter"},
		{Kin{Up: 5, Down: 0}, "M", "Urururgroßvater"},
		{Kin{Up: 0, Down: 4}, "M", "Ururenkel"},
		{Kin{Up: 3, Down: 1}, "F", "Großtante"},
		{Kin{Up: 4, Down: 1}, "M", "Urgroßonkel"},
		{Kin{Up: 5, Down: 1}, "M", "Ururgroßonkel"},
		{Kin{Up: 1, Down: 3}, "F", "Großnichte"},
		{Kin{Up: 1, Down: 4}, "M", "Urgroßneffe"},
		{Kin{Up: 3, Down: 3}, "F", "Cousine zweiten Grades"},
		{Kin{Up: 2, Down: 3}, "M", "Cousin, 1 Generation versetzt"},
		{Kin{Up: 2, Down: 4}, "M", "Cousin, 2 Generationen versetzt"},
	}
	for _, c := range cases {
		if got := c.k.Label(c.sex); got != c.want {
			t.Errorf("Kin%+v.Label(%q) = %q, want %q", c.k, c.sex, got, c.want)
		}
	}
}

// Someone who married into the family must be introduced through the relative
// they married - "angeheiratet" alone tells the reader nothing.
func TestMarriedInLabelNamesTheRelative(t *testing.T) {
	tr := parseKin(t)
	// Walter married Jan, so from Lena's side he arrives through her brother.
	_, label, ok := tr.KinshipLabel("I17", "I15")
	if !ok {
		t.Fatal("Walter not placed from Lena")
	}
	if !strings.Contains(label, "Jan Alt") {
		t.Errorf("label = %q, should name the relative he married", label)
	}
}

func TestKinshipUnknownPerson(t *testing.T) {
	tr := parseKin(t)
	if _, ok := tr.Kinship("I16", "I99"); ok {
		t.Error("unknown person should have no kinship")
	}
}

// Kinship is seen from one person: Walter married Jan, so he is Jan's husband
// but only Lena's brother-in-law.
func TestKinshipIsPersonSpecific(t *testing.T) {
	tr := parseKin(t)
	if _, l, ok := tr.KinshipLabel("I17", "I16"); !ok || l != "Bruder" {
		t.Errorf("Jan seen from Lena = %q, want Bruder", l)
	}
	if _, l, ok := tr.KinshipLabel("I16", "I15"); !ok || l != "Ehemann" {
		t.Errorf("Walter seen from Jan = %q, want Ehemann", l)
	}
	if _, l, ok := tr.KinshipLabel("I17", "I15"); !ok || l == "Ehemann" {
		t.Errorf("Walter must not be Lena's husband: %q", l)
	}
}

func TestSlugKeepsGermanNamesReadable(t *testing.T) {
	cases := map[string]string{
		"Hanna Brandt":                "hanna-brandt",
		"Jörg Jäger-Weiß":             "joerg-jaeger-weiss",
		"Wilma Edda Gesine   Kranz  ": "wilma-edda-gesine-kranz",
	}
	for in, want := range cases {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLifespanShowsLivingPeople(t *testing.T) {
	tr := parseKin(t)
	if got := lifespan(tr.People["I16"]); got != "(1980-)" {
		t.Errorf("living person lifespan = %q, want (1980-)", got)
	}
	if got := lifespan(tr.People["I12"]); got != "(1930-)" {
		t.Errorf("Paul lifespan = %q, want (1930-)", got)
	}
}

// A disproven parent link must not make anyone a relative, whichever FAMC line
// comes last in the file; a rejected candidate is nobody's relative.
func TestKinshipIgnoresDisprovenParentsAndCandidates(t *testing.T) {
	bothOrders(t, func(t *testing.T, tr *Tree) {
		for id, want := range map[string]string{
			"I2": "Vater",
			"I3": "Mutter",
			"I9": "Großvater väterlicherseits",
		} {
			if _, l, ok := tr.KinshipLabel("I1", id); !ok || l != want {
				t.Errorf("%s seen from Ida = %q, want %s", id, l, want)
			}
		}
		for _, id := range []string{"I4", "I5", "I7", "I8"} {
			if _, l, ok := tr.KinshipLabel("I1", id); ok {
				t.Errorf("%s is disproven or rejected, but is %q to Ida", tr.People[id].Name(), l)
			}
		}
	})
}

// Someone whose only parent link is disproven has no parents.
func TestKinshipWithOnlyDisprovenParents(t *testing.T) {
	tr := disprovenTree(t, false)
	for _, id := range []string{"I4", "I5"} {
		if _, l, ok := tr.KinshipLabel("I6", id); ok {
			t.Errorf("%s seen from Otto = %q, want no kinship", id, l)
		}
	}
}

// An estimated year keeps its word in the short form, so that nobody takes it for documented.
func TestLifespanKeepsTheEstimateWord(t *testing.T) {
	p := &Person{Birth: Event{Date: "EST 1772"}, Death: Event{Date: "AFT 1842"}}
	if got := lifespan(p); got != "(ca. 1772-nach 1842)" {
		t.Errorf("lifespan = %q", got)
	}
	p = &Person{Birth: Event{Date: "CAL 1776"}, Death: Event{Date: "BET JUN 2014 AND JUN 2015"}}
	if got := lifespan(p); got != "(errechnet 1776-2014/2015)" {
		t.Errorf("lifespan = %q", got)
	}
	if got := yearOf("EST 1772"); got != "1772" {
		t.Errorf("yearOf must stay the bare year for Living(): %q", got)
	}
}
