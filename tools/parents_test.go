package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// a made-up tree: each child hangs on parents whose years fit or do not
const parentsGed = `0 HEAD
0 @I1@ INDI
1 NAME Otto /Neumann/
1 SEX M
1 BIRT
2 DATE 12 MAR 1850
1 DEAT
2 DATE 1890
0 @I2@ INDI
1 NAME Hilde /Sommer/
1 SEX F
1 BIRT
2 DATE ABT 1855
1 DEAT
2 DATE 3 MAY 1884
0 @I3@ INDI
1 NAME Karl /Neumann/
1 BIRT
2 DATE 1880
1 FAMC @F1@
0 @I4@ INDI
1 NAME Anna /Neumann/
1 BIRT
2 DATE 1848
1 FAMC @F1@
0 @I5@ INDI
1 NAME Emil /Neumann/
1 BIRT
2 DATE 1860
1 FAMC @F1@
0 @I6@ INDI
1 NAME Paul /Neumann/
1 BIRT
2 DATE 2 FEB 1891
1 FAMC @F1@
0 @I7@ INDI
1 NAME Fritz /Falsch/
1 BIRT
2 DATE 1840
1 FAMC @F1@
2 STAT DISPROVEN
0 @I8@ INDI
1 NAME Berta /Neumann/
1 BIRT
2 DATE BET 1884 AND 1886
1 FAMC @F1@
0 @I9@ INDI
1 NAME Hugo /Lindner/
1 SEX M
1 BIRT
2 DATE BEF 1900
0 @I10@ INDI
1 NAME Else /Lindner/
1 SEX F
1 BIRT
2 DATE 1820
0 @I11@ INDI
1 NAME Max /Lindner/
1 BIRT
2 DATE 1885
1 FAMC @F2@
0 @I12@ INDI
1 NAME Ida /Lindner/
1 FAMC @F2@
0 @I13@ INDI
1 NAME Rosa /Neumann/
1 BIRT
2 DATE BET 1861 AND 1863
1 FAMC @F1@
0 @F1@ FAM
1 HUSB @I1@
1 WIFE @I2@
1 CHIL @I3@
1 CHIL @I4@
1 CHIL @I5@
1 CHIL @I6@
1 CHIL @I7@
1 CHIL @I8@
1 CHIL @I13@
0 @F2@ FAM
1 HUSB @I9@
1 WIFE @I10@
1 CHIL @I11@
1 CHIL @I12@
0 TRLR
`

func TestParentsAndChildrenWhoseYearsDoNotFit(t *testing.T) {
	tree, err := Parse(strings.NewReader(parentsGed))
	if err != nil {
		t.Fatal(err)
	}
	wrong, odd := CheckParentYears(tree)
	text := func(gaps []SourceGap) string {
		var out []string
		for _, g := range gaps {
			out = append(out, g.Xref+" "+g.Name+" | "+g.Detail)
		}
		return strings.Join(out, "\n")
	}
	want := strings.Join([]string{
		// Karl 1880 fits both parents and is not named
		"I4 Anna Neumann | born 1848, the father I1 Otto Neumann 1850 (F1): the father was born 2 years after the child",
		"I4 Anna Neumann | born 1848, the mother I2 Hilde Sommer 1855 (F1): the mother was born 7 years after the child",
		"I5 Emil Neumann | born 1860, the father I1 Otto Neumann 1850 (F1): the father was 10 years old",
		"I5 Emil Neumann | born 1860, the mother I2 Hilde Sommer 1855 (F1): the mother was 5 years old",
		// a child may be born in the year after the father's death, not after the mother's
		"I6 Paul Neumann | born 1891, the mother I2 Hilde Sommer died 1884 (F1): the mother died before the child was born",
		// of a span the year that fits best counts, and the report says the span
		"I13 Rosa Neumann | born 1861/1863, the mother I2 Hilde Sommer 1855 (F1): the mother was 8 years old",
		// Berta, born between 1884 and 1886, may have been born before her mother died in 1884; a disproven
		// link is counter-evidence and is not read; neither is a parent's date that only says "before"
	}, "\n")
	if got := text(wrong); got != want {
		t.Errorf("findings:\n%s\nwant:\n%s", got, want)
	}
	// Else was 65 when Max was born: possible for no mother, but the tree may hold a second wife of
	// the same name, so it is a warning to read the records again
	if got, want := text(odd), "I11 Max Lindner | born 1885, the mother I10 Else Lindner 1820 (F2): the mother was 65 years old"; got != want {
		t.Errorf("warnings:\n%s\nwant:\n%s", got, want)
	}
}

func TestSourcesReportNamesTheYearsThatDoNotFit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.ged")
	if err := os.WriteFile(path, []byte(parentsGed), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	n, err := reportSources(path, &out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"## Parents and children whose years do not fit (knowledge/EVIDENCE.md, section 2)\n\n- I4 Anna Neumann | FAMC | born 1848, the father I1 Otto Neumann 1850 (F1): the father was born 2 years after the child\n",
		"## Parents of an unusual age (warning: read the records again)\n\n- I11 Max Lindner | FAMC | born 1885, the mother",
		"- Parents and children whose years do not fit: 6\n",
		"- Parents of an unusual age (warning): 1\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, out.String())
		}
	}
	// they count among the findings: the twelve people without a SOUR, the claims without one, and these six
	rep, _ := CheckSources(strings.NewReader(parentsGed))
	if want := rep.Count() + 6; n != want {
		t.Errorf("findings: %d, want %d", n, want)
	}
}
