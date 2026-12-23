package main

// The poster: every known ancestor on one large page. The root stands in the
// middle, the father's side spreads to the left, the mother's to the right,
// one column per generation; the four grandparents' lines are four fields.
// Laid out in Go (millimetres), drawn by the templates as SVG. The booklet's
// overview of four generations uses the same layout, one-sided: the root on
// the left, all generations to the right.
//
// The layout is a tidy tree: each person's ancestors are laid out on their
// own, the mother's below the father's as close as their columns allow, and
// the person in the middle between the two. Only known people take room; an
// unknown parent is a small dashed stub, unknown parents of a leaf a dashed
// line. A child's link to supposed parents (FAMC STAT CHALLENGED) is drawn red
// and dashed, as in the app. Every word on it comes from the language pack.

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"math"
	"math/bits"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed poster.html
var posterTemplate string

//go:embed pedigree.html
var pedigreeTemplate string

// PedOptions are the measures of a layout, in millimetres.
type PedOptions struct {
	MaxGen              int // the last generation drawn
	Butterfly           bool
	Margin              float64
	Head                float64 // where the column header starts
	CardW, CardH        float64
	RootW, RootH        float64
	ColGap, RowGap      float64
	StubW, StubH, LeafW float64
	Bands               bool // the four grandparents' lines as fields
	BandLabel, BandPad  float64
	BandGap, SideGap    float64
	Detail              bool // poster cards: birth name, place, occupation, portrait
	NameSize, SmallSize float64
	Epochs              []Epoch // drawn as bars under the column header
	EpochLane           float64
}

func posterOptions(p *AhnenPage) PedOptions {
	return PedOptions{MaxGen: max(p.Generations, 1), Butterfly: true, Margin: 16, Head: 86,
		CardW: 62, CardH: 19, RootW: 66, RootH: 21, ColGap: 14, RowGap: 2.4,
		StubW: 34, StubH: 5.5, LeafW: 25,
		Bands: true, BandLabel: 15, BandPad: 3, BandGap: 6, SideGap: 16,
		Detail: true, NameSize: 3.5, SmallSize: 2.6, EpochLane: 5.4}
}

func overviewOptions(p *AhnenPage) PedOptions {
	return PedOptions{MaxGen: min(max(p.Generations, 1), 4), Margin: 1, Head: 0,
		CardW: 47, CardH: 10.5, RootW: 44, RootH: 12, ColGap: 8, RowGap: 1.4,
		StubW: 30, StubH: 4.6, LeafW: 36,
		Bands: true, BandLabel: 8, BandPad: 1.5, BandGap: 3, SideGap: 7,
		NameSize: 3.0, SmallSize: 2.3}
}

type pedBox struct{ X, Y, W, H float64 }

// PedText is one line of text on a card.
type PedText struct {
	X, Y    float64
	Class   string
	Text    string
	Squeeze float64 // textLength for a line too long for the card, else 0
}

// PedCard is one person in the layout.
type PedCard struct {
	pedBox
	Kek      int
	Gen      int
	Card     *AhnenCard
	Ref      int // > 0: drawn in full at this Kekulé number, here only named
	Root     bool
	Left     bool // on the father's side of a butterfly
	Supposed bool
	Texts    []PedText
	Num      PedText // the Kekulé number
	Photo    string  // src of the portrait, next to the page
	PX, PY   float64 // the portrait's square
	PS       float64
}

// PedStub stands for unknown people: a dashed box for one unknown parent, a
// dashed line for both, or for the overview a pointer to the poster.
type PedStub struct {
	pedBox
	Text     string
	Leaf     bool
	More     bool
	Left     bool
	TX, TY   float64
	Anchor   string  // of the text: start or end
	LX1, LX2 float64 // the leaf's line
	LY       float64
}

// PedEdge is the line from a child to one parent.
type PedEdge struct {
	D        string
	Parent   int
	Supposed bool
	Stub     bool // to an unknown parent
}

// PedBand is the field of one grandparent's line.
type PedBand struct {
	pedBox
	Kek       int
	Title     string
	Sub       string
	Side      string
	SideIndex int
	Left      bool
	TX, TY    float64
	SY        float64
	Anchor    string
}

// PedColumn is a generation: its header and where its people were born.
type PedColumn struct {
	Gen        int
	Left       bool
	X, W       float64
	Title, Sub string
	Years      string // "um 1880"
	Year       int    // the median year of birth, 0 if none is known
	TX, TY     float64
	SY, YY     float64
}

// PedEpoch is an epoch as a bar under the header.
type PedEpoch struct {
	X, W, Y float64
	Lane    int
	Name    string
	TX, TY  float64
}

// PedSide names a side of a butterfly above its columns.
type PedSide struct {
	X, Y   float64
	SY     float64
	Anchor string
	Title  string
	Sub    string
}

// Pedigree is a laid out tree of ancestors.
type Pedigree struct {
	W, H    float64
	Top     float64 // where the tree starts
	Cards   []PedCard
	Stubs   []PedStub
	Edges   []PedEdge
	Bands   []PedBand
	Columns []PedColumn
	Epochs  []PedEpoch
	Sides   []PedSide
	Detail  bool

	// font sizes the texts were fitted to
	NameSize, SmallSize, RootSize, NumSize, StubSize float64
	HeadSize, BandSize, EpochSize, SideSize          float64
}

// --- columns and time ---

// colX is where generation g lies when the root stands on the left.
func (o PedOptions) colX(g int) float64 {
	if g == 0 {
		return o.Margin
	}
	return o.Margin + o.RootW + o.ColGap + float64(g-1)*(o.CardW+o.ColGap)
}

func (o PedOptions) colW(g int) float64 {
	if g == 0 {
		return o.RootW
	}
	return o.CardW
}

// pedColumns are the generations with the root on the left; the years come
// from the ancestors that side keeps (all of them for side 1: Kekulé numbers
// that lead down to 1; 2 the father's, 3 the mother's).
func pedColumns(p *AhnenPage, o PedOptions, side int) []PedColumn {
	years := map[int][]int{}
	if p.Root.BirthYear > 0 {
		years[0] = []int{p.Root.BirthYear}
	}
	for _, c := range p.People {
		if c.BirthYear > 0 && c.Gen <= o.MaxGen && (side == 1 || c.Nums[0]>>(c.Gen-1) == side) {
			years[c.Gen] = append(years[c.Gen], c.BirthYear)
		}
	}
	var cols []PedColumn
	for g := 0; g <= o.MaxGen; g++ {
		c := PedColumn{Gen: g, X: o.colX(g), W: o.colW(g), Title: generationTitle(g)}
		if g > 0 {
			c.Sub = tx("ahnen.generation", "n", strconv.Itoa(g))
		}
		if ys := years[g]; len(ys) > 0 {
			sort.Ints(ys)
			c.Year = ys[len(ys)/2]
			if len(ys)%2 == 0 {
				c.Year = (ys[len(ys)/2-1] + ys[len(ys)/2]) / 2
			}
			if g > 0 {
				c.Years = tx("ahnen.about_year", "year", strconv.Itoa(int(math.Round(float64(c.Year)/10))*10))
			}
		}
		cols = append(cols, c)
	}
	return cols
}

// epochBars lays the epochs over the columns: a year lies where the columns
// whose people were born then lie, in between linearly; the bars end where
// the columns' years end. A bar that would touch another, its name included,
// takes the next lane.
func epochBars(cols []PedColumn, epochs []Epoch) []PedEpoch {
	type point struct{ x, year float64 }
	var pts []point
	for _, c := range cols {
		if c.Year > 0 {
			pts = append(pts, point{c.X + c.W/2, float64(c.Year)})
		}
	}
	if len(pts) < 2 {
		return nil
	}
	sort.Slice(pts, func(i, j int) bool { return pts[i].year > pts[j].year })
	newest, oldest := pts[0].year, pts[len(pts)-1].year
	xOf := func(y float64) float64 {
		for i := 0; i+1 < len(pts); i++ {
			a, b := pts[i], pts[i+1]
			if y <= a.year && y >= b.year {
				if a.year == b.year {
					return a.x
				}
				return a.x + (a.year-y)/(a.year-b.year)*(b.x-a.x)
			}
		}
		return pts[len(pts)-1].x
	}
	const charW, pad = 1.45, 3.0 // mm per letter of a bar's name, space after it
	var bars []PedEpoch
	for _, e := range epochs {
		von, bis := math.Max(float64(e.Von), oldest), math.Min(float64(e.Bis), newest)
		if von >= bis {
			continue
		}
		x1, x2 := xOf(bis), xOf(von)
		bars = append(bars, PedEpoch{X: math.Min(x1, x2), W: math.Abs(x2 - x1), Name: e.Name})
	}
	sort.SliceStable(bars, func(i, j int) bool {
		if bars[i].X != bars[j].X {
			return bars[i].X < bars[j].X
		}
		return bars[i].W > bars[j].W
	})
	var ends []float64
	for i := range bars {
		reach := bars[i].X + math.Max(bars[i].W, float64(utf8.RuneCountInString(bars[i].Name))*charW+2)
		lane := 0
		for lane < len(ends) && ends[lane]+pad > bars[i].X {
			lane++
		}
		if lane == len(ends) {
			ends = append(ends, 0)
		}
		ends[lane] = reach
		bars[i].Lane = lane
	}
	return bars
}

// epochsFor keeps the epochs of a region where people of the countries lived:
// the region names the country (Ostdeutschland: Deutschland), or the language
// pack lists the country under the region ("Epoch regions": a former state, or
// "*" for everyone); an epoch without a region concerns everyone.
func epochsFor(epochs []Epoch, countries map[string]bool) []Epoch {
	var out []Epoch
	for _, e := range epochs {
		keep := e.Region == "" || folderLang().regionCovers(e.Region, "")
		for c := range countries {
			keep = keep || folderLang().regionCovers(e.Region, c)
		}
		if keep {
			out = append(out, e)
		}
	}
	return out
}

// sideCountries are the states of today where the root and the ancestors of
// one side (2 the father's, 3 the mother's) were born: where they came from,
// not where a war took a soldier to die.
func sideCountries(p *AhnenPage, side int) map[string]bool {
	out := map[string]bool{}
	for _, c := range append([]*AhnenCard{p.Root}, p.People...) {
		if c != p.Root && c.Nums[0]>>(c.Gen-1) != side {
			continue
		}
		if country := countryOf(c.bornPlac); country != "" {
			out[country] = true
		}
	}
	return out
}

// --- the tree ---

// pedSub is a laid out part of the tree: a person and their ancestors, with
// the space they take in each column (top and bottom).
type pedSub struct {
	cards    []PedCard
	stubs    []PedStub
	edges    []pedEdge
	bands    []PedBand
	top, bot map[int]float64
	center   float64
}

type pedEdge struct {
	x1, y1, xm, y2, x2 float64
	parent             int
	supposed, stub     bool
}

func newSub() *pedSub { return &pedSub{top: map[int]float64{}, bot: map[int]float64{}} }

func (s *pedSub) reach(col int, top, bot float64) {
	if t, ok := s.top[col]; !ok || top < t {
		s.top[col] = top
	}
	if b, ok := s.bot[col]; !ok || bot > b {
		s.bot[col] = bot
	}
}

func (s *pedSub) shift(d float64) {
	for i := range s.cards {
		s.cards[i].Y += d
	}
	for i := range s.stubs {
		s.stubs[i].Y += d
	}
	for i := range s.edges {
		s.edges[i].y1 += d
		s.edges[i].y2 += d
	}
	for i := range s.bands {
		s.bands[i].Y += d
	}
	for c := range s.top {
		s.top[c] += d
		s.bot[c] += d
	}
	s.center += d
}

// place moves the part sideways: x becomes a - x when mirrored (the father's
// side of a butterfly), x + a otherwise.
func (s *pedSub) place(a float64, mirror bool) {
	mx := func(x float64) float64 {
		if mirror {
			return a - x
		}
		return x + a
	}
	box := func(b *pedBox) {
		if mirror {
			b.X = a - b.X - b.W
		} else {
			b.X += a
		}
	}
	for i := range s.cards {
		box(&s.cards[i].pedBox)
		s.cards[i].Left = mirror
	}
	for i := range s.stubs {
		box(&s.stubs[i].pedBox)
		s.stubs[i].Left = mirror
	}
	for i := range s.bands {
		box(&s.bands[i].pedBox)
		s.bands[i].Left = mirror
	}
	for i := range s.edges {
		e := &s.edges[i]
		e.x1, e.xm, e.x2 = mx(e.x1), mx(e.xm), mx(e.x2)
	}
}

// normalize moves the part so that its highest point is at 0.
func (s *pedSub) normalize() {
	first, top := true, 0.0
	for _, t := range s.top {
		if first || t < top {
			top, first = t, false
		}
	}
	s.shift(-top)
}

func (s *pedSub) height() float64 {
	h := 0.0
	for _, b := range s.bot {
		h = math.Max(h, b)
	}
	return h
}

func (s *pedSub) absorb(o *pedSub) {
	s.cards = append(s.cards, o.cards...)
	s.stubs = append(s.stubs, o.stubs...)
	s.edges = append(s.edges, o.edges...)
	s.bands = append(s.bands, o.bands...)
	for c := range o.top {
		s.reach(c, o.top[c], o.bot[c])
	}
}

// below is how far b must move down to lie under a with gap in every column both use.
func below(a, b *pedSub, gap float64) float64 {
	d := math.Inf(-1)
	for c, bot := range a.bot {
		if top, ok := b.top[c]; ok {
			d = math.Max(d, bot+gap-top)
		}
	}
	if math.IsInf(d, -1) {
		return a.height() + gap
	}
	return d
}

type pedLayout struct {
	p   *AhnenPage
	o   PedOptions
	end float64 // right edge of a side laid out with the root on the left
}

// LayoutPedigree lays out the ancestors of the page's root.
func LayoutPedigree(p *AhnenPage, o PedOptions) *Pedigree {
	l := &pedLayout{p: p, o: o, end: o.colX(o.MaxGen) + o.CardW + o.LeafW}
	ped := &Pedigree{Detail: o.Detail}
	var s *pedSub
	if !o.Butterfly {
		ped.Columns = pedColumns(p, o, 1)
		ped.Top, ped.Epochs = l.head(pedHead{ped.Columns, o.Epochs})
		s = l.person(1)
		s.normalize()
		ped.W = l.end + o.Margin
	} else {
		s = l.butterfly(ped)
		ped.W = 2*l.end - o.RootW
	}
	s.shift(ped.Top)
	ped.Cards, ped.Stubs, ped.Bands = s.cards, s.stubs, s.bands
	sort.Slice(ped.Cards, func(i, j int) bool { return ped.Cards[i].Kek < ped.Cards[j].Kek })
	for _, e := range s.edges {
		ped.Edges = append(ped.Edges, PedEdge{
			D:      fmt.Sprintf("M%.2f %.2f H%.2f V%.2f H%.2f", e.x1, e.y1, e.xm, e.y2, e.x2),
			Parent: e.parent, Supposed: e.supposed, Stub: e.stub})
	}
	sort.Slice(ped.Edges, func(i, j int) bool { return ped.Edges[i].Parent < ped.Edges[j].Parent })
	for i := range ped.Cards {
		l.texts(&ped.Cards[i])
	}
	for i := range ped.Stubs {
		l.stubText(&ped.Stubs[i])
	}
	for i := range ped.Bands {
		l.bandText(&ped.Bands[i])
	}
	ped.W = math.Ceil(ped.W)
	ped.H = math.Ceil(s.height() + o.Margin)
	ped.NameSize, ped.SmallSize, ped.RootSize = o.NameSize, o.SmallSize, o.NameSize*1.3
	ped.NumSize, ped.StubSize, ped.EpochSize = 2.0, o.SmallSize*0.9, 2.5
	ped.HeadSize, ped.BandSize, ped.SideSize = o.NameSize*1.35, o.BandLabel*0.42, o.NameSize*2.4
	return ped
}

// pedHead is a time line: columns and the epochs to lay over them.
type pedHead struct {
	cols   []PedColumn
	epochs []Epoch
}

// head places the column headers and the epochs under them, each time line
// with its own lanes, and returns where the tree starts.
func (l *pedLayout) head(sides ...pedHead) (float64, []PedEpoch) {
	o := l.o
	headSize := o.NameSize * 1.35
	ty := o.Head + headSize*1.2
	sy := ty + o.SmallSize*1.6
	yy := sy + o.SmallSize*1.6
	top := yy + o.SmallSize*2
	var bars []PedEpoch
	lanes := 0
	for _, side := range sides {
		cols := side.cols
		for i := range cols {
			cols[i].TX, cols[i].TY, cols[i].SY, cols[i].YY = cols[i].X, ty, sy, yy
		}
		for _, b := range epochBars(cols, side.epochs) {
			b.Y = top + float64(b.Lane)*o.EpochLane
			b.TX, b.TY = b.X+1.6, b.Y+3.1
			lanes = max(lanes, b.Lane+1)
			bars = append(bars, b)
		}
	}
	if lanes > 0 {
		top += float64(lanes)*o.EpochLane + 3
	}
	return top, bars
}

// butterfly lays out the father's side mirrored to the left of the root and
// the mother's side to the right, both from the top; the root stands between
// the parents.
func (l *pedLayout) butterfly(ped *Pedigree) *pedSub {
	o := l.o
	rootX := l.end - o.RootW
	dx, axis := rootX-o.Margin, rootX+o.RootW+o.Margin
	right, left := pedColumns(l.p, o, 3), pedColumns(l.p, o, 2)
	for i := range right {
		right[i].X += dx
	}
	for i := range left {
		left[i].X, left[i].Left = axis-left[i].X-left[i].W, true
	}
	// each side's time line runs over its own generations; the root's column
	// stays free, so the two never meet
	ped.Top, ped.Epochs = l.head(pedHead{right[1:], epochsFor(o.Epochs, sideCountries(l.p, 3))},
		pedHead{left[1:], epochsFor(o.Epochs, sideCountries(l.p, 2))})
	ped.Columns = append(right, left[1:]...)

	var sides [2]*pedSub
	for i := range sides {
		if l.p.Kek[2+i] != nil {
			sides[i] = l.person(2 + i)
		} else {
			sides[i] = l.stub(1, tx([]string{"ahnen.father_unknown", "ahnen.mother_unknown"}[i]))
		}
		sides[i].normalize()
	}
	cy := math.Max((sides[0].center+sides[1].center)/2, o.RootH/2)
	s := newSub()
	root := PedCard{Kek: 1, Card: l.p.Root, Root: true, pedBox: pedBox{X: rootX, Y: cy - o.RootH/2, W: o.RootW, H: o.RootH}}
	if o.Detail {
		root.Photo = l.p.Root.Photo
	}
	for i, side := range sides {
		side.place([]float64{axis, dx}[i], i == 0)
		s.absorb(side)
		pc := l.p.Kek[2+i]
		e := pedEdge{x1: rootX, xm: rootX - o.ColGap/2, x2: rootX - o.ColGap, y1: cy, y2: side.center, parent: 2 + i,
			supposed: pc != nil && pc.Supposed, stub: pc == nil}
		if i == 1 {
			e.x1, e.xm, e.x2 = rootX+o.RootW, rootX+o.RootW+o.ColGap/2, rootX+o.RootW+o.ColGap
		}
		s.edges = append(s.edges, e)
	}
	s.cards = append(s.cards, root)
	s.reach(0, root.Y, root.Y+root.H)

	for i, c := range []*AhnenCard{l.p.Kek[2], l.p.Kek[3]} {
		side := PedSide{Y: o.Head - 10, SY: o.Head - 3, Title: l.p.Sides[i]}
		if c != nil {
			side.Sub = tx("ahnen.family_of", "name", c.fullName())
		}
		if i == 0 {
			side.X, side.Anchor = rootX-o.ColGap, "end"
		} else {
			side.X, side.Anchor = rootX+o.RootW+o.ColGap, "start"
		}
		ped.Sides = append(ped.Sides, side)
	}
	return s
}

func genOf(k int) int { return bits.Len(uint(k)) - 1 }

// gap between the ancestors of a person's father and those of the mother.
func (l *pedLayout) gap(g int) float64 {
	switch {
	case l.o.Bands && g == 1:
		return l.o.BandGap
	case g == 0:
		return math.Max(l.o.SideGap, l.o.RowGap)
	}
	return l.o.RowGap
}

func (l *pedLayout) person(k int) *pedSub {
	o, c, g := l.o, l.p.Kek[k], genOf(k)
	card := PedCard{Kek: k, Gen: g, Card: c, Root: k == 1, Supposed: c.Supposed && k != 1,
		pedBox: pedBox{X: o.colX(g), W: o.colW(g), H: o.CardH}}
	if card.Root {
		card.H = o.RootH
	}
	if c.Nums[0] != k {
		card.Ref = c.Nums[0]
	} else if o.Detail {
		card.Photo = c.Photo
	}
	s := newSub()
	var parents [2]*pedSub
	known := false
	if card.Ref == 0 && g < o.MaxGen {
		for i := range parents {
			if l.p.Kek[2*k+i] != nil {
				parents[i], known = l.person(2*k+i), true
			}
		}
	}
	if !known {
		card.Y = 0
		s.cards = append(s.cards, card)
		s.reach(g, 0, card.H)
		s.center = card.H / 2
		if card.Ref == 0 {
			st := PedStub{pedBox: pedBox{X: card.X + card.W, Y: s.center - o.StubH/2, W: o.LeafW, H: o.StubH}, Leaf: true, Text: tx("ahnen.parents_unknown")}
			if g == o.MaxGen && (l.p.Kek[2*k] != nil || l.p.Kek[2*k+1] != nil) {
				st.Leaf, st.More, st.Text = false, true, tx("ahnen.more")
			}
			s.stubs = append(s.stubs, st)
			s.reach(g+1, st.Y, st.Y+st.H)
		}
		return s
	}
	for i := range parents {
		if parents[i] == nil {
			parents[i] = l.stub(g+1, tx([]string{"ahnen.father_unknown", "ahnen.mother_unknown"}[i]))
		} else if o.Bands && g == 1 {
			l.band(parents[i], 2*k+i)
		}
	}
	parents[1].shift(below(parents[0], parents[1], l.gap(g)))
	card.Y = (parents[0].center+parents[1].center)/2 - card.H/2
	s.center = card.Y + card.H/2
	for i, ps := range parents {
		pk := 2*k + i
		pc := l.p.Kek[pk]
		s.edges = append(s.edges, pedEdge{x1: card.X + card.W, y1: s.center, xm: card.X + card.W + o.ColGap/2,
			y2: ps.center, x2: o.colX(g + 1), parent: pk, supposed: pc != nil && pc.Supposed, stub: pc == nil})
		s.absorb(ps)
	}
	s.cards = append(s.cards, card)
	s.reach(g, card.Y, card.Y+card.H)
	s.normalize()
	return s
}

// stub is an unknown parent: a small dashed box in the parents' column.
func (l *pedLayout) stub(g int, text string) *pedSub {
	s := newSub()
	s.stubs = append(s.stubs, PedStub{pedBox: pedBox{X: l.o.colX(g), Y: 0, W: l.o.StubW, H: l.o.StubH}, Text: text})
	s.reach(g, 0, l.o.StubH)
	s.center = l.o.StubH / 2
	return s
}

// band turns a grandparent's part into a field: room for the line's name on
// top, and a rectangle over every column from the grandparents' on.
func (l *pedLayout) band(s *pedSub, k int) {
	o := l.o
	s.shift(o.BandLabel)
	h := s.height() + o.BandPad
	x := o.colX(2) - o.ColGap/2 + 1
	b := PedBand{pedBox: pedBox{X: x, Y: 0, W: l.end - x, H: h}, Kek: k, SideIndex: (k - 4) / 2}
	for _, line := range l.p.Lines {
		if line.Kek == k {
			b.Title, b.Side = line.Name, line.Side
			b.Sub = line.Side + " · " + tx("ahnen.line_of."+bySex(l.p.Kek[k].Sex, "m", "f", "u"), "person", line.Person)
		}
	}
	if !o.Detail {
		b.Sub = ""
	}
	s.bands = append(s.bands, b)
	for g := 2; g <= o.MaxGen+1; g++ {
		s.reach(g, 0, h)
	}
}

// stubText places a stub's words: beside the leaf's line, outwards; inside a box.
func (l *pedLayout) stubText(st *PedStub) {
	cy := st.Y + st.H/2
	st.LY, st.TY, st.Anchor = cy, cy+l.o.SmallSize*0.9*0.34, "start"
	switch {
	case !st.Leaf && !st.More:
		st.TX = st.X + 2.4
	case st.Left:
		st.LX1, st.LX2, st.TX, st.Anchor = st.X+st.W, st.X+st.W-4, st.X+st.W-5.2, "end"
	default:
		st.LX1, st.LX2, st.TX = st.X, st.X+4, st.X+5.2
	}
}

// bandText places a field's name at its inner edge, by the grandparent.
func (l *pedLayout) bandText(b *PedBand) {
	b.TY, b.SY = b.Y+l.o.BandLabel*0.55, b.Y+l.o.BandLabel*0.55+l.o.SmallSize*1.6
	if b.Left {
		b.TX, b.Anchor = b.X+b.W-4, "end"
	} else {
		b.TX, b.Anchor = b.X+4, "start"
	}
}

// --- the text on the cards ---

const (
	sansW  = 0.53 // average letter width the lines are fitted to, in em: the system sans of the pages (Arial and its like), names in bold
	digitW = 0.6  // a line of figures (years, the ancestor number), with room
)

// shortName shortens middle given names to initials when a name has more than
// n letters: Anselm K. B. Muster.
func shortName(name string, n int) string {
	f := strings.Fields(name)
	if utf8.RuneCountInString(name) <= n || len(f) <= 2 {
		return name
	}
	for i := 1; i < len(f)-1; i++ {
		if r := []rune(f[i]); len(r) > 0 {
			f[i] = string(r[0]) + "."
		}
	}
	return strings.Join(f, " ")
}

// fit is a line of text with the squeeze it needs to stay within w.
func fit(x, y float64, class, text string, size, w, em float64) PedText {
	t := PedText{X: x, Y: y, Class: class, Text: text}
	if float64(utf8.RuneCountInString(text))*size*em > w {
		t.Squeeze = w
	}
	return t
}

// clip shortens text to about the letters that fit in w, with an ellipsis.
func clip(text string, size, w float64) string {
	n := int(w / (size * sansW * 0.92))
	if r := []rune(text); len(r) > n && n > 1 {
		return strings.TrimRight(string(r[:n-1]), " ,;") + "…"
	}
	return text
}

func (l *pedLayout) texts(pc *PedCard) {
	o, c := l.o, pc.Card
	pad := 2.6
	x := pc.X + pad
	if pc.Photo != "" {
		pc.PS = pc.H - 4
		pc.PX, pc.PY = pc.X+2, pc.Y+2
		x = pc.PX + pc.PS + 2.4
	}
	w := pc.X + pc.W - pad - x
	numW := 0.0
	if !pc.Root {
		pc.Num = PedText{X: pc.X + pc.W - 2, Y: pc.Y + 3.4, Class: "num", Text: c.Kekule}
		if pc.Ref > 0 {
			pc.Num.Text = fmt.Sprint(pc.Kek)
		}
		numW = float64(utf8.RuneCountInString(pc.Num.Text))*2.0*digitW + 1.2
	}
	size := o.NameSize
	if pc.Root {
		size *= 1.3
	}
	name := shortName(c.Name, int((w-numW)/(size*sansW)))
	if !o.Detail {
		pc.Texts = append(pc.Texts,
			fit(x, pc.Y+pc.H/2-0.5, "name", name, size, w-numW, sansW),
			fit(x, pc.Y+pc.H/2+o.SmallSize+0.6, "years", c.Years, o.SmallSize, w, digitW))
		return
	}
	y := pc.Y + 2.2 + size
	if pc.Root {
		y += 1.2
	}
	pc.Texts = append(pc.Texts, fit(x, y, "name", name, size, w-numW, sansW))
	var lines []PedText
	add := func(class, text string) {
		if text != "" {
			lines = append(lines, PedText{Class: class, Text: clip(text, o.SmallSize, w*1.08)})
		}
	}
	if pc.Ref > 0 {
		add("alias", tx("ahnen.see_number", "n", strconv.Itoa(pc.Ref)))
	} else {
		if c.BirthName != "" {
			add("alias", tx("ahnen.born_name", "name", c.BirthName))
		}
		life := c.Years
		if c.Place != "" {
			if life != "" {
				life += " · "
			}
			life += c.Place
		}
		add("life", life)
		if len(c.Jobs) > 0 {
			add("job", c.Jobs[0])
		}
	}
	for _, t := range lines {
		y += o.SmallSize * 1.42
		pc.Texts = append(pc.Texts, fit(x, y, t.Class, t.Text, o.SmallSize, w, sansW))
	}
}

// --- the poster page ---

// PosterPage is what the poster template draws.
type PosterPage struct {
	*AhnenPage
	Ped *Pedigree
}

// BuildPoster lays out the poster for the page, with the epochs under the header.
func BuildPoster(p *AhnenPage, epochs []Epoch) *Pedigree {
	o := posterOptions(p)
	o.Epochs = epochs
	return LayoutPedigree(p, o)
}

// RenderPoster writes the poster as one HTML page of its own size.
func RenderPoster(w io.Writer, p *AhnenPage, ped *Pedigree) error {
	tpl, err := template.New("poster").Funcs(pageFuncs).Parse(posterTemplate)
	if err != nil {
		return err
	}
	if _, err := tpl.Parse(pedigreeTemplate); err != nil {
		return err
	}
	return tpl.Execute(w, PosterPage{AhnenPage: p, Ped: ped})
}
