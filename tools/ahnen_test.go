package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// An invented family for the booklet and the poster of the ancestors. Kind (I1) is the root.
//
//	I8 Anselm Ober        I4 Karl Alt == I5 Berta Bach     I6 Paul Neu == I7 Anna Ost
//	     |  (PROVEN)                  |  (PROVEN)                  |  (CHALLENGED)
//	   I6 Paul Neu                 I2 Hans Alt         ==      I3 Maria Neu (verh. Alt)
//	                                              |
//	                                          I1 Kind Alt
//
// I3 also has a DISPROVEN link to F9 (I90 Falsch Vater), I7 a link to F5 whose
// father I95 is a rejected candidate (REFN WIDERLEGT). Neither may show.
const ahnenGed = `0 HEAD
0 @I1@ INDI
1 NAME Kind /Alt/
1 SEX F
1 FAMC @F1@
2 STAT PROVEN
1 _TODO Kind nach den Großeltern fragen
2 _CAT ask
2 _PRTY 2
2 _FOR @I1@
2 NOTE Warum: Die Mutter (@I3@) weiß wenig, Anselm Ober (@I8@) ist ein Rätsel; siehe @I8@ und @I77@.
3 CONT Anschriften: Archiv laut archiv.example, geprüft 1.1.2026.
3 CONT An: Kind (persönlich)
3 CONT Betreff: Fragen
3 CONT Text: Bitte aufschreiben:
3 CONT 1. Wann starb Karl?
3 CONT 2a. Wo lebte Berta?
3 CONT - Das ist keine Frage.
3 CONT Danach: Antworten hochladen.
3 CONT Alternativ: Vater fragen
3 CONT An: Hans
3 CONT Text: 3. Diese Frage gehört zum anderen Weg.
0 @I2@ INDI
1 NAME Hans /Alt/
1 SEX M
1 BIRT
2 DATE 19 JAN 1958
2 PLAC Kleinau, Brückstadt (Aue), Hessen, Deutschland
1 FAMC @F2@
2 STAT PROVEN
1 FAMS @F1@
0 @I3@ INDI
1 NAME Maria /Alt/
1 NAME Maria /Neu/
2 TYPE birth
1 SEX F
1 FAMC @F3@
2 STAT CHALLENGED
1 FAMC @F9@
2 STAT DISPROVEN
1 FAMS @F1@
1 _TODO Geburtseintrag der Mutter anfordern
2 _CAT certificate
2 _PRTY 1
2 _FOR @I2@
2 _FOR @I1@
2 NOTE Warum: Er nennt ihre Eltern.
3 CONT An: Standesamt Musterstadt
3 CONT Musterweg 1
3 CONT Text: Sehr geehrte Damen und Herren,
3 CONT Alternativ: Kreisarchiv
3 CONT An: Kreisarchiv Muster
0 @I4@ INDI
1 NAME Karl /Alt/
1 SEX M
1 BIRT
2 TYPE Widerlegte Angabe
2 DATE 1 JAN 1800
2 PLAC Falschdorf, Hessen, Deutschland
1 BIRT
2 DATE ABT 1930
2 PLAC Lindenau (Aue), Hessen, Deutschland
1 DEAT
2 DATE 3 MAR 1990
2 PLAC Brückstadt (Aue), Hessen, Deutschland
1 OCCU Schmied
1 OCCU Bauer
1 OCCU Schmied
1 OCCU Pfarrer
2 TYPE Widerlegte Angabe
1 FAMS @F2@
0 @I5@ INDI
1 NAME Berta /Bach/
1 SEX F
1 CHR
2 DATE 2 FEB 1932
2 PLAC Lipowo Małe, Gmina Lasek, Masowien, Polen
1 BURI
2 DATE 1980
2 PLAC Horná Lúka, Region Nitra, Slowakei
1 FAMS @F2@
0 @I6@ INDI
1 NAME Paul /Neu/
1 SEX M
1 FAMC @F4@
2 STAT PROVEN
1 FAMS @F3@
0 @I7@ INDI
1 NAME Anna /Ost/
1 SEX F
1 FAMC @F5@
1 FAMS @F3@
0 @I8@ INDI
1 NAME Anselm Konrad Benno /Oberhuber-Langenscheidt/
1 SEX M
1 FAMS @F4@
1 _TODO Anselms Taufe suchen
2 _CAT archive
2 _PRTY 4
2 NOTE Warum: Ohne die Taufe ist Anselm (@I8@) ohne Eltern.
3 CONT An: Pfarramt Muster
3 CONT Text: Sehr geehrte Damen und Herren, ich bitte um:
3 CONT 1. den Taufeintrag von Anselm.
1 _TODO Erledigte Frage zu Anselm
2 _CAT ask
2 STAT completed
2 DATA erledigt
2 NOTE Warum: schon beantwortet.
1 _TODO Frage nur für jemand anderen
2 _CAT ask
2 _FOR @I50@
2 NOTE Warum: geht Kind nichts an.
0 @I50@ INDI
1 NAME Fremd /Weit/
1 SEX M
1 _TODO Frage zu einem Fremden
2 _CAT ask
2 NOTE Warum: kein Vorfahr.
0 @I90@ INDI
1 NAME Falsch /Vater/
1 SEX M
1 FAMS @F9@
1 _TODO Frage zum widerlegten Vater
2 _CAT ask
2 NOTE Warum: widerlegt.
0 @I95@ INDI
1 NAME Abgelehnt /Kandidat/
1 SEX M
1 REFN WIDERLEGT
1 FAMS @F5@
0 @F1@ FAM
1 HUSB @I2@
1 WIFE @I3@
1 CHIL @I1@
1 MARR
2 DATE 1 SEP 1979
2 PLAC Brückstadt (Aue), Hessen, Deutschland
0 @F2@ FAM
1 HUSB @I4@
1 WIFE @I5@
1 CHIL @I2@
1 MARR
2 DATE 1955
1 _TODO Heirat von Karl und Berta suchen
2 _CAT archive
2 _PRTY 3
2 NOTE Warum: Die Heirat fehlt.
0 @F3@ FAM
1 HUSB @I6@
1 WIFE @I7@
1 CHIL @I3@
0 @F4@ FAM
1 HUSB @I8@
1 CHIL @I6@
0 @F5@ FAM
1 HUSB @I95@
1 CHIL @I7@
0 @F9@ FAM
1 HUSB @I90@
1 CHIL @I3@
0 TRLR
`

func parseAhnenTree(t *testing.T) *Tree {
	t.Helper()
	tree, err := Parse(strings.NewReader(ahnenGed))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestAncestorsByKekule(t *testing.T) {
	got := map[string]Ancestor{}
	var order []string
	for _, a := range parseAhnenTree(t).Ancestors("I1") {
		got[a.ID] = a
		order = append(order, a.ID)
	}
	want := map[string]Ancestor{
		"I2": {ID: "I2", Kekule: []int{2}, Gen: 1},
		"I3": {ID: "I3", Kekule: []int{3}, Gen: 1},
		"I4": {ID: "I4", Kekule: []int{4}, Gen: 2},
		"I5": {ID: "I5", Kekule: []int{5}, Gen: 2},
		"I6": {ID: "I6", Kekule: []int{6}, Gen: 2, Supposed: true},
		"I7": {ID: "I7", Kekule: []int{7}, Gen: 2, Supposed: true},
		"I8": {ID: "I8", Kekule: []int{12}, Gen: 3, AboveSupposed: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Ancestors:\n got %+v\nwant %+v", got, want)
	}
	if !reflect.DeepEqual(order, []string{"I2", "I3", "I4", "I5", "I6", "I7", "I8"}) {
		t.Errorf("not in Kekulé order: %v", order)
	}
}

func TestAncestorsCountACollapsedPedigreeOnce(t *testing.T) {
	// Cousins married: grandfather I4 is the father of both parents.
	ged := `0 @I1@ INDI
1 NAME Kind /A/
1 FAMC @F1@
0 @I2@ INDI
1 NAME Vater /A/
1 FAMC @F2@
1 FAMS @F1@
0 @I3@ INDI
1 NAME Mutter /A/
1 FAMC @F3@
1 FAMS @F1@
0 @I4@ INDI
1 NAME Ahn /A/
1 FAMS @F2@
1 FAMS @F3@
0 @F1@ FAM
1 HUSB @I2@
1 WIFE @I3@
1 CHIL @I1@
0 @F2@ FAM
1 HUSB @I4@
1 CHIL @I2@
0 @F3@ FAM
1 HUSB @I4@
1 CHIL @I3@
`
	tree, err := Parse(strings.NewReader(ged))
	if err != nil {
		t.Fatal(err)
	}
	as := tree.Ancestors("I1")
	if len(as) != 3 {
		t.Fatalf("want 3 ancestors, got %+v", as)
	}
	if as[2].ID != "I4" || !reflect.DeepEqual(as[2].Kekule, []int{4, 6}) {
		t.Errorf("I4 should carry both numbers: %+v", as[2])
	}
}

// A place on paper: the place and its municipality, without the region, and the
// country only when it is not the family's own (the one most of them were born in).
func TestShortPlace(t *testing.T) {
	for in, want := range map[string]string{
		"Kleinau, Brückstadt (Aue), Hessen, Deutschland": "Kleinau, Brückstadt (Aue)",
		"Lindenau (Aue), Hessen, Deutschland":            "Lindenau (Aue)",
		"Berlin, Deutschland":                            "Berlin",
		"Ostrovo, Russland":                              "Ostrovo, Russland",
		"Lipowo Małe, Gmina Lasek, Masowien, Polen":      "Lipowo Małe, Gmina Lasek, Polen",
		"Horná Lúka, Region Nitra, Slowakei":             "Horná Lúka, Slowakei",
		"Deutschland":                                    "Deutschland",
		"":                                               "",
		"Ein Hof, Kleinau, Brückstadt, Hessen, Deutschland": "Ein Hof, Kleinau",
	} {
		if got := shortPlace(in, "Deutschland"); got != want {
			t.Errorf("shortPlace(%q) = %q, want %q", in, got, want)
		}
	}
	if got := shortPlace("Lipowo Małe, Gmina Lasek, Masowien, Polen", "Polen"); got != "Lipowo Małe, Gmina Lasek" {
		t.Errorf("a family from Poland: %q", got)
	}
	if got := shortPlace("Lindenau (Aue), Hessen, Deutschland", "Polen"); got != "Lindenau (Aue), Deutschland" {
		t.Errorf("a family from Poland, a German place: %q", got)
	}
	if got := placeLabel("Lipowo Małe, Gmina Lasek, Masowien, Polen", "Deutschland"); got != "Lipowo Małe, Polen" {
		t.Errorf("placeLabel: %q", got)
	}
}

func buildAhnenFixture(t *testing.T) *AhnenPage {
	t.Helper()
	p, err := BuildAhnen(ahnenGed, "I1", "23. Dezember 2026", "")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBuildAhnenNeedsTheRoot(t *testing.T) {
	if _, err := BuildAhnen(ahnenGed, "I404", "", ""); err == nil || !strings.Contains(err.Error(), "I404") {
		t.Errorf("err = %v", err)
	}
}

func TestAhnenCards(t *testing.T) {
	p := buildAhnenFixture(t)
	if p.Name != "Kind Alt" || p.Stand != "23. Dezember 2026" || p.Home != "Deutschland" {
		t.Errorf("head: %q %q %q", p.Name, p.Stand, p.Home)
	}
	if p.Parents != "Tochter von Hans Alt und Maria Alt geb. Neu" {
		t.Errorf("parents: %q", p.Parents)
	}

	karl := p.Kek[4]
	if karl == nil {
		t.Fatal("no card for Kekulé 4")
	}
	if karl.Born != "geboren ca. 1930 in Lindenau (Aue)" {
		t.Errorf("Karl born: %q (a refuted birth must not count)", karl.Born)
	}
	if karl.Died != "gestorben 3. März 1990 in Brückstadt (Aue)" {
		t.Errorf("Karl died: %q", karl.Died)
	}
	if !reflect.DeepEqual(karl.Jobs, []string{"Schmied", "Bauer"}) {
		t.Errorf("Karl jobs: %v (each once, no refuted one)", karl.Jobs)
	}
	// the poster names the place a person comes from, the register every place of their life
	if karl.Place != "Lindenau (Aue)" || karl.Places != "Lindenau (Aue) → Brückstadt (Aue)" {
		t.Errorf("Karl places: %q / %q", karl.Place, karl.Places)
	}
	if karl.Years != "ca. 1930 – 1990" || karl.Gen != 2 || !reflect.DeepEqual(karl.Nums, []int{4}) {
		t.Errorf("Karl: years %q, gen %d, nums %v", karl.Years, karl.Gen, karl.Nums)
	}

	berta := p.Kek[5]
	if berta.Born != "getauft 2. Februar 1932 in Lipowo Małe, Gmina Lasek, Polen" || berta.Died != "begraben 1980 in Horná Lúka, Slowakei" {
		t.Errorf("Berta: %q / %q", berta.Born, berta.Died)
	}
	if !reflect.DeepEqual(berta.Life, []string{"get. 2. Februar 1932", "begr. 1980"}) || !reflect.DeepEqual(karl.Life, []string{"* ca. 1930", "† 3. März 1990"}) {
		t.Errorf("register dates: %q / %q", berta.Life, karl.Life)
	}
	if berta.Place != "Lipowo Małe, Polen" {
		t.Errorf("Berta's place keeps the country that is not the family's own: %q", berta.Place)
	}

	maria := p.Kek[3]
	if maria.Name != "Maria Alt" || maria.BirthName != "Neu" || maria.Alias() != "geb. Neu" {
		t.Errorf("Maria: %q geb. %q (%q)", maria.Name, maria.BirthName, maria.Alias())
	}
	if p.ParentsMarriage != "verheiratet 1. September 1979 in Brückstadt (Aue)" {
		t.Errorf("parents' marriage: %q", p.ParentsMarriage)
	}

	paul, anna, anselm := p.Kek[6], p.Kek[7], p.Kek[12]
	if !paul.Supposed || !anna.Supposed || paul.Child != "Maria Alt" {
		t.Errorf("the CHALLENGED link must mark both parents: %+v %+v", paul, anna)
	}
	if anselm == nil || anselm.Supposed || !anselm.AboveSupposed {
		t.Errorf("Anselm hangs on a supposed link further down: %+v", anselm)
	}

	var order []int
	for _, c := range p.People {
		order = append(order, c.Nums[0])
	}
	if !reflect.DeepEqual(order, []int{2, 3, 4, 5, 6, 7, 12}) {
		t.Errorf("register not in Kekulé order: %v", order)
	}
}

func TestAhnenLinesAndNumbers(t *testing.T) {
	p := buildAhnenFixture(t)
	// the four grandparents name the four lines, by the surname they were born with
	var lines []string
	for _, l := range p.Lines {
		lines = append(lines, fmt.Sprintf("%d:%s:%s", l.Kek, l.Name, l.Side))
	}
	if !reflect.DeepEqual(lines, []string{"4:Alt:Vaterseite", "5:Bach:Vaterseite", "6:Neu:Mutterseite", "7:Ost:Mutterseite"}) {
		t.Errorf("lines: %v", lines)
	}
	if got := p.Kek[12].Line; got != "Neu" {
		t.Errorf("Anselm belongs to the line Neu: %q", got)
	}
	if got := p.Kek[2].Line; got != "" {
		t.Errorf("a parent belongs to two lines: %q", got)
	}
	if p.LineText != "**Alt**, **Bach**, **Neu** und **Ost**" {
		t.Errorf("line text: %q", p.LineText)
	}

	if p.Known != 7 || p.Generations != 3 || p.Oldest != 1930 {
		t.Errorf("numbers: known %d, generations %d, oldest %d", p.Known, p.Generations, p.Oldest)
	}
	if !reflect.DeepEqual(p.Countries, []string{"Deutschland", "Polen", "der Slowakei"}) || p.CountryText != "Deutschland, Polen und der Slowakei" {
		t.Errorf("countries: %v, %q", p.Countries, p.CountryText)
	}
	if p.SupposedLinks != 1 {
		t.Errorf("one supposed link (Maria to her parents): %d", p.SupposedLinks)
	}
	want := []AhnenOverviewRow{
		{Number: 1, Title: "Eltern", Cells: []string{"1 von 1", "1 von 1"}},
		{Number: 2, Title: "Großeltern", Cells: []string{"2 von 2", "2 von 2"}},
		{Number: 3, Title: "Urgroßeltern", Cells: []string{"–", "1 von 4"}},
	}
	if !reflect.DeepEqual(p.Overview, want) {
		t.Errorf("overview:\n got %+v\nwant %+v", p.Overview, want)
	}
}

func TestGenerationTitle(t *testing.T) {
	for g, want := range map[int]string{0: "", 1: "Eltern", 2: "Großeltern", 3: "Urgroßeltern", 4: "Ururgroßeltern", 5: "Urururgroßeltern", 8: "Ururururururgroßeltern"} {
		if got := generationTitle(g); got != want {
			t.Errorf("generationTitle(%d) = %q, want %q", g, got, want)
		}
	}
}

func TestAhnenQuestions(t *testing.T) {
	p := buildAhnenFixture(t)
	var direct, others []string
	for _, q := range p.Direct {
		direct = append(direct, q.Title)
	}
	for _, q := range p.Ancestral {
		others = append(others, q.Title)
	}
	if !reflect.DeepEqual(direct, []string{"Geburtseintrag der Mutter anfordern", "Kind nach den Großeltern fragen"}) {
		t.Errorf("direct questions (by priority): %v", direct)
	}
	if !reflect.DeepEqual(others, []string{"Heirat von Karl und Berta suchen", "Anselms Taufe suchen"}) {
		t.Errorf("questions about the ancestors: %v", others)
	}

	q := p.Direct[1]
	if q.For != "Kind Alt" || q.Kind != "Nachfragen" {
		t.Errorf("for %q, kind %q", q.For, q.Kind)
	}
	// every paragraph of the Warum part, the references made readable
	if !reflect.DeepEqual(q.Why, []string{
		"Die Mutter weiß wenig, Anselm Ober ist ein Rätsel; siehe Anselm Konrad Benno Oberhuber-Langenscheidt und (unbekannte Person).",
		"Anschriften: Archiv laut archiv.example, geprüft 1.1.2026.",
	}) {
		t.Errorf("why: %q", q.Why)
	}
	if !reflect.DeepEqual(q.Questions, []string{"1. Wann starb Karl?", "2a. Wo lebte Berta?"}) {
		t.Errorf("questions: %v", q.Questions)
	}
	// a letter to an archive is no list of questions to the family
	if anselm := p.Ancestral[1]; anselm.Questions != nil || !reflect.DeepEqual(anselm.Ways, []string{"Pfarramt Muster"}) {
		t.Errorf("archive task: questions %v, ways %v", anselm.Questions, anselm.Ways)
	}
	if !reflect.DeepEqual(q.Ways, []string{"Kind (persönlich)", "Vater fragen"}) {
		t.Errorf("ways: %v", q.Ways)
	}
	if got := p.Direct[0].For; got != "Hans Alt, Kind Alt" {
		t.Errorf("for of the certificate: %q", got)
	}
	if got := p.Ancestral[1].About; got != "Anselm Konrad Benno Oberhuber-Langenscheidt (Urgroßvater mütterlicherseits)" {
		t.Errorf("about: %q", got)
	}
	if got := p.Ancestral[0].About; got != "Karl Alt und Berta Bach" {
		t.Errorf("about a family: %q", got)
	}
}

func TestRenderAhnen(t *testing.T) {
	var b bytes.Buffer
	p := buildAhnenFixture(t)
	p.Tree = LayoutPedigree(p, overviewOptions(p))
	if err := RenderAhnen(&b, p); err != nil {
		t.Fatal(err)
	}
	html := b.String()
	for _, want := range []string{
		`<html lang="de">`, "Die Vorfahren von Kind Alt", "Stand: 23. Dezember 2026", "Vaterseite", "Mutterseite",
		"vermutet, noch nicht belegt", "Verbindung zu Maria Alt vermutet", "Fragen an die Familie", "Großeltern", "<svg",
		"liegen heute in Deutschland, Polen und der Slowakei.", "<strong>Alt</strong>, <strong>Bach</strong>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, bad := range []string{"Falsch", "Abgelehnt", "Fremd", "Falschdorf", "Pfarrer", "@I", "Erledigte Frage", "**"} {
		if strings.Contains(html, bad) {
			t.Errorf("page must not show %q", bad)
		}
	}
}

// The booklet speaks the language of the pack: no German word of the pages is
// left in an English or Spanish one.
func TestRenderAhnenInEnglishAndSpanish(t *testing.T) {
	for _, c := range []struct{ code, title, parents, gen, side string }{
		{"en", "The ancestors of Kind Alt", "Daughter of Hans Alt and Maria Alt née Neu", "Great-grandparents", "Father&#39;s side"},
		{"es", "Los antepasados de Kind Alt", "Hija de Hans Alt y Maria Alt nacida Neu", "Bisabuelos", "Lado paterno"},
	} {
		t.Run(c.code, func(t *testing.T) {
			useLanguage(t, c.code)
			p := buildAhnenFixture(t)
			p.Tree = LayoutPedigree(p, overviewOptions(p))
			var booklet, poster bytes.Buffer
			if err := RenderAhnen(&booklet, p); err != nil {
				t.Fatal(err)
			}
			if err := RenderPoster(&poster, p, BuildPoster(p, nil)); err != nil {
				t.Fatal(err)
			}
			html := booklet.String() + poster.String()
			for _, want := range []string{`<html lang="` + c.code + `">`, c.title, c.parents, c.gen, c.side} {
				if !strings.Contains(html, want) {
					t.Errorf("lacks %q", want)
				}
			}
			// the titles and notes of the tasks are data and stay as the family wrote them
			for _, german := range []string{"Vorfahren", "Generation", "geboren", "unbekannt", "Wörterbuch", "Personenregister",
				"Fragen an", "vermutet", "Stand:", "Vaterseite", "Linie", "Ahnennummer", "Lebensdaten", "Teil ", "Warum:"} {
				if strings.Contains(html, german) {
					t.Errorf("German left on the page: %q", german)
				}
			}
		})
	}
}

// A portrait is a photo of the person: linked at the person, FORM TYPE photo,
// a picture file that is there, no cut-out, and called a portrait - or called
// a photo (Foto) and linked by no one else. A photo of something else (birds
// in a film) is no portrait, nor is a photo more people share.
func TestPortraits(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"von-anna/anna-foto.jpeg", "von-anna/paar-foto.jpeg", "buch/s1-portraet-karl.jpeg",
		"buch/s2-karl-am-tisch.jpeg", "buch/s0-umschlag-portraet-karl.jpeg", "von-anna/geburtsurkunde-anna.png", "von-paul/schmiede-foto-ausschnitt.png", "von-anna/brief.pdf",
		"von-anna/film-voegel-am-teich.jpeg"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ged := `0 @I1@ INDI
1 NAME Anna /A/
1 OBJE @O2@
1 OBJE @O1@
1 OBJE @O3@
0 @I2@ INDI
1 NAME Karl /A/
1 OBJE @O11@
1 OBJE @O2@
1 OBJE @O5@
1 OBJE @O4@
0 @I3@ INDI
1 NAME Paul /A/
1 OBJE @O2@
1 OBJE @O6@
1 OBJE @O7@
1 OBJE @O9@
0 @I4@ INDI
1 NAME Erna /A/
1 BIRT
2 OBJE @O8@
0 @I5@ INDI
1 NAME Uta /A/
1 OBJE @O10@
0 @O11@ OBJE
1 FILE buch/s0-umschlag-portraet-karl.jpeg
2 FORM jpeg
3 TYPE photo
0 @O10@ OBJE
1 FILE von-anna/film-voegel-am-teich.jpeg
2 FORM jpeg
3 TYPE photo
0 @O1@ OBJE
1 FILE von-anna/anna-foto.jpeg
2 FORM jpeg
3 TYPE photo
0 @O2@ OBJE
1 FILE von-anna/paar-foto.jpeg
2 FORM jpeg
3 TYPE photo
0 @O3@ OBJE
1 FILE von-anna/geburtsurkunde-anna.png
2 FORM png
3 TYPE certificate
0 @O4@ OBJE
1 FILE buch/s1-portraet-karl.jpeg
2 FORM jpeg
3 TYPE photo
0 @O5@ OBJE
1 FILE buch/s2-karl-am-tisch.jpeg
2 FORM jpeg
3 TYPE photo
0 @O6@ OBJE
1 FILE von-paul/schmiede-foto-ausschnitt.png
2 FORM png
3 TYPE photo
0 @O7@ OBJE
1 FILE von-anna/fehlt-foto.jpeg
2 FORM jpeg
3 TYPE photo
0 @O8@ OBJE
1 FILE von-anna/anna-foto.jpeg
2 FORM jpeg
3 TYPE photo
0 @O9@ OBJE
1 FILE von-anna/brief.pdf
2 FORM pdf
3 TYPE photo
`
	got := portraits(parseGedNodes(ged), dir)
	want := map[string]string{
		"I1": "von-anna/anna-foto.jpeg",    // her own photo, not the couple's, not the certificate
		"I2": "buch/s1-portraet-karl.jpeg", // the one called a portrait before another photo of him alone
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("portraits:\n got %v\nwant %v", got, want)
	}
}
