package main

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

// overlaps tells two boxes that share more than an edge.
func overlaps(a, b pedBox) bool {
	const eps = 0.01
	return a.X < b.X+b.W-eps && b.X < a.X+a.W-eps && a.Y < b.Y+b.H-eps && b.Y < a.Y+a.H-eps
}

// checkNoOverlap fails when two cards or stubs of a layout cover each other.
func checkNoOverlap(t *testing.T, p *Pedigree) {
	t.Helper()
	var boxes []pedBox
	var names []string
	for _, c := range p.Cards {
		boxes = append(boxes, c.pedBox)
		names = append(names, fmt.Sprintf("card %d", c.Kek))
	}
	for _, s := range p.Stubs {
		boxes = append(boxes, s.pedBox)
		names = append(names, "stub "+s.Text)
	}
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			if overlaps(boxes[i], boxes[j]) {
				t.Errorf("%s %+v overlaps %s %+v", names[i], boxes[i], names[j], boxes[j])
			}
		}
	}
}

func posterFixture(t *testing.T) (*AhnenPage, *Pedigree) {
	t.Helper()
	p := buildAhnenFixture(t)
	return p, LayoutPedigree(p, posterOptions(p))
}

func cardAt(p *Pedigree, kek int) *PedCard {
	for i := range p.Cards {
		if p.Cards[i].Kek == kek {
			return &p.Cards[i]
		}
	}
	return nil
}

func center(b pedBox) float64 { return b.Y + b.H/2 }

func TestPedigreeLayout(t *testing.T) {
	_, ped := posterFixture(t)
	if len(ped.Cards) != 8 {
		t.Fatalf("root and seven ancestors, got %d cards", len(ped.Cards))
	}
	checkNoOverlap(t, ped)

	// every card stands in the column of its generation, on its side
	for _, c := range ped.Cards {
		if col := columnAt(ped, c.Gen, c.Left); col == nil || math.Abs(c.X-col.X) > 0.01 {
			t.Errorf("card %d not in the column of generation %d", c.Kek, c.Gen)
		}
	}
	// a child stands between its parents
	for _, k := range []int{1, 2, 3} {
		c, f, m := cardAt(ped, k), cardAt(ped, 2*k), cardAt(ped, 2*k+1)
		if want := (center(f.pedBox) + center(m.pedBox)) / 2; math.Abs(center(c.pedBox)-want) > 0.01 {
			t.Errorf("card %d at %.1f, its parents' middle is %.1f", k, center(c.pedBox), want)
		}
	}
	// the father's side spreads to the left of the root, the mother's to the right
	root := cardAt(ped, 1)
	for _, c := range ped.Cards {
		if c.Kek == 1 {
			continue
		}
		if father := genOf(c.Kek) > 0 && c.Kek>>(c.Gen-1) == 2; father != (c.X+c.W <= root.X) || father == (c.X >= root.X+root.W) || father != c.Left {
			t.Errorf("card %d on the wrong side of the root", c.Kek)
		}
	}
	// generations further out, the father above the mother
	if cardAt(ped, 4).X >= cardAt(ped, 2).X || cardAt(ped, 6).X <= cardAt(ped, 3).X ||
		cardAt(ped, 4).Y >= cardAt(ped, 5).Y || cardAt(ped, 6).Y >= cardAt(ped, 7).Y {
		t.Errorf("grandparents misplaced")
	}
}

func columnAt(p *Pedigree, gen int, left bool) *PedColumn {
	for i := range p.Columns {
		if c := &p.Columns[i]; c.Gen == gen && (gen == 0 || c.Left == left) {
			return c
		}
	}
	return nil
}

func TestPedigreeStubsForUnknown(t *testing.T) {
	_, ped := posterFixture(t)
	texts := map[string]int{}
	for _, s := range ped.Stubs {
		texts[s.Text]++
	}
	// Anselm's wife is unknown; Karl, Berta, Anna and Anselm have no known parents
	if texts["Mutter unbekannt"] != 1 || texts["Eltern unbekannt"] != 4 || len(ped.Stubs) != 5 {
		t.Errorf("stubs: %v", texts)
	}
	anselm := cardAt(ped, 12)
	for _, s := range ped.Stubs {
		if s.Text == "Mutter unbekannt" && (s.Y < anselm.Y+anselm.H || s.H >= anselm.H) {
			t.Errorf("the missing mother is a small stub below the father: %+v, Anselm %+v", s.pedBox, anselm.pedBox)
		}
	}
}

func TestPedigreeSupposedEdges(t *testing.T) {
	_, ped := posterFixture(t)
	supposed := map[int]bool{}
	for _, e := range ped.Edges {
		if e.Supposed {
			supposed[e.Parent] = true
		}
	}
	// only Maria's link to Paul and Anna is CHALLENGED; the disproven father never shows
	if len(supposed) != 2 || !supposed[6] || !supposed[7] {
		t.Errorf("supposed edges go to %v, want 6 and 7", supposed)
	}
	var parents []int
	for _, e := range ped.Edges {
		parents = append(parents, e.Parent)
	}
	if len(ped.Edges) != 8 {
		t.Errorf("edges to %v: six parents, Anselm and the missing mother", parents)
	}
}

func TestPedigreeLineFields(t *testing.T) {
	page, ped := posterFixture(t)
	if len(ped.Bands) != 4 {
		t.Fatalf("four lines, got %+v", ped.Bands)
	}
	for i, want := range []string{"Alt", "Bach", "Neu", "Ost"} {
		b := ped.Bands[i]
		if b.Title != want {
			t.Errorf("band %d: %q, want %q", i, b.Title, want)
		}
		for _, o := range ped.Bands[:i] {
			if overlaps(b.pedBox, o.pedBox) {
				t.Errorf("field %s overlaps %s", b.Title, o.Title)
			}
		}
		if b.Left != (i < 2) {
			t.Errorf("field %s: the father's lines lie left", b.Title)
		}
		// every ancestor of the line lies in its field
		for _, c := range ped.Cards {
			if c.Card == nil || c.Card.Line != want {
				continue
			}
			if c.X < b.X || c.X+c.W > b.X+b.W || c.Y < b.Y || c.Y+c.H > b.Y+b.H {
				t.Errorf("card %d (%s) outside its field %+v", c.Kek, want, b.pedBox)
			}
		}
	}
	if ped.Bands[0].Side != "Vaterseite" || ped.Bands[3].Side != "Mutterseite" {
		t.Errorf("sides: %q %q", ped.Bands[0].Side, ped.Bands[3].Side)
	}
	if ped.Bands[0].Sub != "Vaterseite · Karl Alt und seine Vorfahren" || ped.Bands[1].Sub != "Vaterseite · Berta Bach und ihre Vorfahren" {
		t.Errorf("field names: %q, %q", ped.Bands[0].Sub, ped.Bands[1].Sub)
	}
	if page.Lines[0].Name != ped.Bands[0].Title {
		t.Errorf("the page and the poster name the lines alike")
	}
}

// A bigger invented pedigree with gaps: eight generations, some people unknown.
// Nothing may overlap, and the layout packs: lower than one row per leaf.
func TestPedigreeLayoutLarge(t *testing.T) {
	var b strings.Builder
	b.WriteString("0 HEAD\n")
	known := map[int]bool{1: true}
	for k := 2; k < 512; k++ {
		// drop some people: whole branches end, some couples lose one partner
		if !known[k/2] || k%7 == 3 || (k > 64 && k%5 == 1) || (k > 128 && k%3 == 0) {
			continue
		}
		known[k] = true
	}
	for k := range known {
		fmt.Fprintf(&b, "0 @I%d@ INDI\n1 NAME Person%d /Linie%d/\n1 SEX %s\n1 BIRT\n2 DATE %d\n", k, k, k, map[bool]string{true: "M", false: "F"}[k%2 == 0], 2000-25*genOf(k))
		if known[2*k] || known[2*k+1] {
			fmt.Fprintf(&b, "1 FAMC @F%d@\n", k)
		}
		if k > 1 {
			fmt.Fprintf(&b, "1 FAMS @F%d@\n", k/2)
		}
	}
	for k := range known {
		if !known[2*k] && !known[2*k+1] {
			continue
		}
		fmt.Fprintf(&b, "0 @F%d@ FAM\n", k)
		if known[2*k] {
			fmt.Fprintf(&b, "1 HUSB @I%d@\n", 2*k)
		}
		if known[2*k+1] {
			fmt.Fprintf(&b, "1 WIFE @I%d@\n", 2*k+1)
		}
		fmt.Fprintf(&b, "1 CHIL @I%d@\n", k)
	}
	b.WriteString("0 TRLR\n")
	page, err := BuildAhnen(b.String(), "I1", "1. Januar 2027", "")
	if err != nil {
		t.Fatal(err)
	}
	if page.Generations != 8 {
		t.Fatalf("generations: %d", page.Generations)
	}
	opt := posterOptions(page)
	ped := LayoutPedigree(page, opt)
	checkNoOverlap(t, ped)
	leaves := 0
	for _, c := range page.People {
		k := c.Nums[0]
		if page.Kek[2*k] == nil && page.Kek[2*k+1] == nil {
			leaves++
		}
	}
	stubs := 0
	for _, s := range ped.Stubs {
		if !s.Leaf {
			stubs++
		}
	}
	// one row per leaf and per unknown parent, and the fields' labels and gaps
	naive := float64(leaves)*(opt.CardH+opt.RowGap) + float64(stubs)*(opt.StubH+opt.RowGap) +
		4*(opt.BandLabel+opt.BandPad) + 2*opt.BandGap + opt.SideGap
	if tree := ped.H - ped.Top - opt.Margin; tree >= naive {
		t.Errorf("tree %.0f mm high, does not pack below one row per leaf (%.0f mm)", tree, naive)
	}
	// the overview of the booklet: four generations, the rest is on the poster
	over := LayoutPedigree(page, overviewOptions(page))
	checkNoOverlap(t, over)
	for _, c := range over.Cards {
		if c.Gen > 4 {
			t.Errorf("overview shows generation %d", c.Gen)
		}
	}
	more := 0
	for _, s := range over.Stubs {
		if s.More {
			more++
		}
	}
	if more == 0 {
		t.Errorf("the overview says where the tree goes on")
	}
}

// A person who is an ancestor twice (cousins married) is drawn once in full;
// the second place points to the first.
func TestPedigreeCollapse(t *testing.T) {
	ged := `0 @I1@ INDI
1 NAME Kind /A/
1 FAMC @F1@
0 @I2@ INDI
1 NAME Vater /A/
1 SEX M
1 FAMC @F2@
1 FAMS @F1@
0 @I3@ INDI
1 NAME Mutter /B/
1 SEX F
1 FAMC @F3@
1 FAMS @F1@
0 @I4@ INDI
1 NAME Ahn /A/
1 SEX M
1 FAMC @F4@
1 FAMS @F2@
1 FAMS @F3@
0 @I5@ INDI
1 NAME Urahn /A/
1 SEX M
1 FAMS @F4@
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
0 @F4@ FAM
1 HUSB @I5@
1 CHIL @I4@
`
	page, err := BuildAhnen(ged, "I1", "", "")
	if err != nil {
		t.Fatal(err)
	}
	ped := LayoutPedigree(page, posterOptions(page))
	checkNoOverlap(t, ped)
	full, ref := cardAt(ped, 4), cardAt(ped, 6)
	if full == nil || ref == nil || full.Ref != 0 || ref.Ref != 4 {
		t.Fatalf("Ahn: full %+v, reference %+v", full, ref)
	}
	if cardAt(ped, 8) == nil || cardAt(ped, 12) != nil {
		t.Errorf("Urahn only behind the first place of Ahn")
	}
	var texts []string
	for _, tx := range ref.Texts {
		texts = append(texts, tx.Text)
	}
	if !strings.Contains(strings.Join(texts, "|"), "siehe Nr. 4") {
		t.Errorf("the second place points to the first: %v", texts)
	}
}

func TestPosterTimeAxis(t *testing.T) {
	page, ped := posterFixture(t)
	// the columns carry the generation and when its people were born, each side its own
	gp := columnAt(ped, 2, true)
	if columnAt(ped, 1, true).Title != "Eltern" || gp.Title != "Großeltern" || gp.Sub != "2. Generation" {
		t.Errorf("columns: %+v", ped.Columns)
	}
	if gp.Years != "um 1930" || columnAt(ped, 2, false).Years != "" {
		t.Errorf("born in generation 2: father's side %q, mother's %q", gp.Years, columnAt(ped, 2, false).Years)
	}
	if len(ped.Columns) != 7 {
		t.Errorf("the root's column and three generations on each side: %d", len(ped.Columns))
	}
	if page.Kek[2].Gen != 1 {
		t.Errorf("Hans is generation 1")
	}
}

// A side of the poster shows only the epochs of the countries its people were
// born in. A region names a country, or is a former state whose states of today
// the language pack lists, or is everyone's.
func TestEpochsForCountries(t *testing.T) {
	epochs := []Epoch{
		{Name: "Kaiserreich", Region: "Deutschland"}, {Name: "DDR", Region: "Ostdeutschland"},
		{Name: "Zweiter Weltkrieg", Region: "Europa"}, {Name: "Tschechoslowakei", Region: "Tschechoslowakei"},
		{Name: "Jugoslawien", Region: "Jugoslawien"}, {Name: "Ohne Region"},
	}
	names := func(es []Epoch) []string {
		var out []string
		for _, e := range es {
			out = append(out, e.Name)
		}
		return out
	}
	got := names(epochsFor(epochs, map[string]bool{"Deutschland": true, "Slowakei": true}))
	if want := []string{"Kaiserreich", "DDR", "Zweiter Weltkrieg", "Tschechoslowakei", "Ohne Region"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Germany and Slovakia: %v", got)
	}
	got = names(epochsFor(epochs, map[string]bool{"Kroatien": true}))
	if want := []string{"Zweiter Weltkrieg", "Jugoslawien", "Ohne Region"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Croatia: %v", got)
	}
	page, _ := posterFixture(t)
	if c := sideCountries(page, 2); !c["Deutschland"] || !c["Polen"] || len(c) != 2 {
		t.Errorf("the father's side: %v (Berta, his mother, was born in Poland and buried in Slovakia: a grave is no home)", c)
	}
	if c := sideCountries(page, 3); len(c) != 0 {
		t.Errorf("no place is known on the mother's side: %v", c)
	}
}

// Epochs lie as bars over the columns, placed by the years the columns' people
// were born in; bars that would touch take the next lane.
func TestPosterEpochBars(t *testing.T) {
	cols := []PedColumn{{Gen: 0, X: 0, W: 50, Year: 1960}, {Gen: 1, X: 60, W: 50, Year: 1930}, {Gen: 2, X: 120, W: 50, Year: 1900}}
	epochs := []Epoch{
		{Name: "Kaiserreich", Von: 1871, Bis: 1918},
		{Name: "Weimarer Republik", Von: 1918, Bis: 1933},
		{Name: "DDR", Von: 1949, Bis: 1990},
		{Name: "Erster Weltkrieg", Von: 1914, Bis: 1918},
		{Name: "Mittelalter", Von: 1000, Bis: 1200},
	}
	bars := epochBars(cols, epochs)
	got := map[string]PedEpoch{}
	for _, b := range bars {
		got[b.Name] = b
	}
	if _, ok := got["Mittelalter"]; ok || len(bars) != 4 {
		t.Errorf("only epochs within the poster's years: %+v", bars)
	}
	// year 1930 is the middle of column 1, 1900 of column 2; later years lie further left
	w := got["Weimarer Republik"]
	if x := 85.0 - (1933-1930)*2; math.Abs(w.X-x) > 0.01 {
		t.Errorf("Weimar starts (on the left, 1933) at %.2f, want %.2f", w.X, x)
	}
	if k := got["Kaiserreich"]; k.X+k.W > 145+0.01 || k.X+k.W < 145-0.01 {
		t.Errorf("the Kaiserreich is cut where the poster ends (column 2's middle): %+v", k)
	}
	if got["Erster Weltkrieg"].Lane == got["Kaiserreich"].Lane || got["Weimarer Republik"].Lane != got["DDR"].Lane {
		t.Errorf("lanes: %+v", bars)
	}
}

func TestShortName(t *testing.T) {
	if got := shortName("Anselm Konrad Benno Oberhuber", 20); got != "Anselm K. B. Oberhuber" {
		t.Errorf("shortName = %q", got)
	}
	if got := shortName("Karl Alt", 3); got != "Karl Alt" {
		t.Errorf("two names stay: %q", got)
	}
}

func TestRenderPoster(t *testing.T) {
	page, ped := posterFixture(t)
	var b bytes.Buffer
	if err := RenderPoster(&b, page, ped); err != nil {
		t.Fatal(err)
	}
	html := b.String()
	for _, want := range []string{"Die Vorfahren von Kind Alt", "Stand: 23. Dezember 2026", "Vaterseite", "Mutterseite",
		"Alt", "Bach", "Neu", "Ost", "Mutter unbekannt", "Karl Alt", "Schmied", "Lindenau (Aue)", "<svg",
		"7 Vorfahren in 3 Generationen, die ältesten geboren um 1930", "<strong>Vermutet, noch nicht belegt:</strong>",
		fmt.Sprintf("size: %.0fmm %.0fmm", ped.W, ped.H), "class=\"edge supposed\""} {
		if !strings.Contains(html, want) {
			t.Errorf("poster lacks %q", want)
		}
	}
	for _, bad := range []string{"Falsch", "Abgelehnt", "@I", "**"} {
		if strings.Contains(html, bad) {
			t.Errorf("poster must not show %q", bad)
		}
	}
}
