package main

// Ahnen: what a relative without an account in the app gets of the tree, as two
// PDFs. The poster (stammbaum.go) draws all known ancestors on one large page;
// the booklet (this file, heft.go, ahnen.html) has a title page with what is
// known, an overview of four generations, the stories of the relative's own
// people as the app's "My stories" chooses them, a dictionary, a register of
// the ancestors and the open questions to the family (_TODO). A supposed link
// (FAMC STAT CHALLENGED) is marked; a disproven one and a rejected candidate
// are not shown at all. Every word on the pages comes from the language pack.

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed ahnen.html
var ahnenTemplate string

// Ancestor is one person above the root, with their Kekulé numbers (father of n
// is 2n, mother 2n+1; more than one when the pedigree collapses) and how sure
// the way down to the root is.
type Ancestor struct {
	ID     string
	Kekule []int
	Gen    int // 1 parents, 2 grandparents, ...

	// Supposed: this person's own link to their child is CHALLENGED.
	Supposed bool
	// AboveSupposed: a supposed link lies further down, between the child and the root.
	AboveSupposed bool
}

// Ancestors walks up from root along the parent family each person resolved to,
// so a disproven link never makes an ancestor, and leaves out rejected
// candidates and helper persons. The result is in Kekulé order.
func (t *Tree) Ancestors(root string) []Ancestor {
	byID := map[string]*Ancestor{}
	var out []*Ancestor
	var visit func(id string, k int, below bool)
	visit = func(id string, k int, below bool) {
		p := t.People[id]
		if p == nil {
			return
		}
		f := t.Families[p.FamC]
		if f == nil {
			return
		}
		supposed := strings.EqualFold(p.ParentStatus, "CHALLENGED")
		for i, parent := range []string{f.Husband, f.Wife} {
			if !t.countsAsFamily(parent) {
				continue
			}
			pk := 2*k + i
			if a, seen := byID[parent]; seen {
				a.Kekule = append(a.Kekule, pk)
				continue
			}
			a := &Ancestor{ID: parent, Kekule: []int{pk}, Gen: bits.Len(uint(pk)) - 1, Supposed: supposed, AboveSupposed: below}
			byID[parent] = a
			out = append(out, a)
			visit(parent, pk, below || supposed)
		}
	}
	if p := t.People[root]; p != nil && !p.Disproven {
		visit(root, 1, false)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Kekule[0] < out[j].Kekule[0] })
	res := make([]Ancestor, len(out))
	for i, a := range out {
		res[i] = *a
	}
	return res
}

// placeParts splits a PLAC into its parts, empty ones left out.
func placeParts(plac string) []string {
	var parts []string
	for _, p := range strings.Split(plac, ",") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}

// countryOf is the state of today a PLAC ends with, "" if it is empty.
func countryOf(plac string) string {
	parts := placeParts(plac)
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

// shortPlace is a place as a reader needs it on paper: the place and its
// municipality, without the region, and the country only when it is not home,
// the family's own.
func shortPlace(plac, home string) string {
	parts := placeParts(plac)
	if len(parts) < 2 {
		return strings.Join(parts, ", ")
	}
	country := parts[len(parts)-1]
	local := parts[:len(parts)-1]
	if len(parts) >= 3 {
		local = parts[:len(parts)-2]
	}
	if len(local) > 2 {
		local = local[:2]
	}
	if country != home {
		local = append(local, lang.countryName(country))
	}
	return strings.Join(local, ", ")
}

// placeLabel is a place as short as a card needs it: the place itself, and the
// country when it is not home ("Lipowo, Polen").
func placeLabel(plac, home string) string {
	parts := placeParts(plac)
	switch {
	case len(parts) == 0:
		return ""
	case len(parts) == 1 || parts[len(parts)-1] == home:
		return parts[0]
	}
	return parts[0] + ", " + lang.countryName(parts[len(parts)-1])
}

// joinWords joins a list the way a sentence does: "A, B and C" in the language of the run.
func joinWords(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " " + tx("and") + " " + items[len(items)-1]
}

// upperFirst writes the first letter of a sentence large: "son" -> "Son".
func upperFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// --- the page ---

// AhnenPage is everything the booklet shows, and what the poster draws from.
type AhnenPage struct {
	Name, Stand     string
	Lang            string // the code of the language pack, for <html lang>
	Home            string // the state of today most of them were born in: places there go without it
	Root            *AhnenCard
	Parents         string // "Tochter von … und …"
	ParentsMarriage string
	Kek             map[int]*AhnenCard // every Kekulé number of a known ancestor, 1 the root
	People          []*AhnenCard       // the ancestors in Kekulé order, each once
	Lines           []AhnenLine        // the four grandparents' lines
	LineText        string             // their names for a sentence, set off as **Markdown**
	Sides           []string           // the father's side, the mother's side
	Overview        []AhnenOverviewRow // how many ancestors are known, per generation and side

	Known         int      // ancestors known
	Generations   int      // generations with someone known
	Oldest        int      // the earliest year of birth, 0 if none
	Countries     []string // where they lived, states of today, as they follow "in"
	CountryText   string   // the same for a sentence
	SupposedLinks int      // links from a child to its parents that are only supposed

	Direct    []AhnenQuestion // meant for the root or their parents (_FOR)
	Ancestral []AhnenQuestion // about the ancestors, anyone in the family can help

	// the booklet
	Tree    *Pedigree // the first generations, the rest is on the poster
	Stories []HeftStory
	Words   []HeftWord
}

// AhnenLine is the line of one grandparent: the field of the poster and a
// column of the register.
type AhnenLine struct {
	Kek    int
	Name   string // the surname the grandparent was born with
	Person string // the grandparent's full name
	Side   string // the father's side or the mother's
}

// AhnenOverviewRow is one generation of the overview: "3 von 4" per side.
type AhnenOverviewRow struct {
	Number int
	Title  string
	Cells  []string
}

// AhnenCard is one person as printed.
type AhnenCard struct {
	ID            string
	Nums          []int  // Kekulé numbers, the first is where the person is drawn
	Kekule        string // "12", or "12 = 14" for a collapsed pedigree
	Gen           int
	Name          string
	Call          string // the given name the person was called by, when the tree marks one
	Surname       string
	Sex           string
	BirthName     string // surname at birth, when it differs
	OtherNames    []string
	Born, Died    string
	Life          []string // dates only, for the register: "* 3. März 1890", "† 1965"
	BirthYear     int
	Jobs          []string
	Years         string // short life span for the cards
	Place         string // where the person comes from, short
	Places        string // birth and death place for the register
	Line          string // the grandparent line, empty for the root and the parents
	Portrait      string // photo of the person alone, below the urkunden folder
	Photo         string // the portrait as the pages show it, next to them
	Supposed      bool
	AboveSupposed bool
	Child         string // the child the supposed link goes to

	bornPlac, diedPlac string // as the tree writes them
}

// AhnenQuestion is one open research task (_TODO) as the family reads it.
type AhnenQuestion struct {
	Title     string
	Kind      string
	For       string   // the people it is meant for
	About     string   // the person or family it is attached to
	Why       []string // the paragraphs of the Warum part
	Questions []string
	Ways      []string
}

// BuildAhnen reads the GEDCOM and assembles the page for root. With urkunden,
// a person with a portrait photo there gets it on the card.
func BuildAhnen(ged, root, stand, urkunden string) (*AhnenPage, error) {
	t, err := Parse(strings.NewReader(ged))
	if err != nil {
		return nil, err
	}
	rp := t.People[root]
	if rp == nil {
		return nil, fmt.Errorf("person %s is not in the tree", root)
	}
	nodes := parseGedNodes(ged)
	ancestors := t.Ancestors(root)
	b := ahnenBuilder{t: t, nodes: nodes, root: root, home: homeCountry(nodes, root, ancestors)}
	var photos map[string]string
	if urkunden != "" {
		photos = portraits(nodes, urkunden)
	}

	page := &AhnenPage{Name: rp.Name(), Stand: stand, Lang: lang.Code, Home: b.home, Root: b.card(root),
		Kek: map[int]*AhnenCard{}, Sides: []string{tx("ahnen.side.father"), tx("ahnen.side.mother")}}
	page.Root.Nums, page.Root.Kekule, page.Root.Portrait = []int{1}, "1", photos[root]
	page.Kek[1] = page.Root
	for _, a := range ancestors {
		c := b.card(a.ID)
		c.Supposed, c.AboveSupposed, c.Gen, c.Nums, c.Portrait = a.Supposed, a.AboveSupposed, a.Gen, a.Kekule, photos[a.ID]
		var ks []string
		for _, k := range a.Kekule {
			ks = append(ks, strconv.Itoa(k))
			page.Kek[k] = c
		}
		c.Kekule = strings.Join(ks, " = ")
		c.Child = page.Kek[a.Kekule[0]/2].Name
		page.People = append(page.People, c)
	}

	if f := t.Families[rp.FamC]; f != nil {
		var names []string
		for _, k := range []int{2, 3} {
			if c := page.Kek[k]; c != nil {
				names = append(names, c.fullName())
			}
		}
		if len(names) > 0 {
			child := upperFirst(Kin{Down: 1, Mode: "blood"}.Label(rp.Sex))
			page.Parents = tx("ahnen.child_of", "child", child, "parents", joinWords(names))
		}
		page.ParentsMarriage = b.marriageText(f.Marriage)
	}

	page.lines()
	page.numbers()
	page.Overview = overview(page.Kek)
	page.Direct, page.Ancestral = b.questions(ancestors)
	return page, nil
}

// homeCountry is the state of today most of the root and the ancestors were
// born in (of equal ones the first in the alphabet): their places go without it.
func homeCountry(nodes map[string]*gedNode, root string, ancestors []Ancestor) string {
	count := map[string]int{}
	ids := []string{root}
	for _, a := range ancestors {
		ids = append(ids, a.ID)
	}
	for _, id := range ids {
		if rec := nodes[id]; rec != nil {
			if born, _ := event(rec, "BIRT", "CHR", "BAPM"); countryOf(born.Place) != "" {
				count[countryOf(born.Place)]++
			}
		}
	}
	home := ""
	for c, n := range count {
		if n > count[home] || (n == count[home] && c < home) {
			home = c
		}
	}
	return home
}

// lines names the four grandparents' lines and gives every ancestor above them theirs.
func (p *AhnenPage) lines() {
	var names []string
	for k := 4; k <= 7; k++ {
		c := p.Kek[k]
		if c == nil {
			continue
		}
		name := c.BirthName
		if name == "" {
			name = c.Surname
		}
		if name == "" {
			name = c.Name
		}
		p.Lines = append(p.Lines, AhnenLine{Kek: k, Name: name, Person: c.fullName(), Side: p.Sides[(k-4)/2]})
		names = append(names, "**"+name+"**")
	}
	p.LineText = joinWords(names)
	byKek := map[int]string{}
	for _, l := range p.Lines {
		byKek[l.Kek] = l.Name
	}
	for _, c := range p.People {
		if c.Gen >= 2 {
			c.Line = byKek[c.Nums[0]>>(c.Gen-2)]
		}
	}
}

// numbers counts what the title page tells: how many, how far back, where.
func (p *AhnenPage) numbers() {
	countries := map[string]int{}
	children := map[int]bool{}
	for _, c := range p.People {
		p.Known++
		p.Generations = max(p.Generations, c.Gen)
		if c.BirthYear > 0 && (p.Oldest == 0 || c.BirthYear < p.Oldest) {
			p.Oldest = c.BirthYear
		}
		if c.Supposed {
			children[c.Nums[0]/2] = true
		}
	}
	for _, c := range p.People {
		for _, plac := range c.placs() {
			if country := countryOf(plac); country != "" {
				countries[country]++
			}
		}
	}
	names := make([]string, 0, len(countries))
	for n := range countries {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if countries[names[i]] != countries[names[j]] {
			return countries[names[i]] > countries[names[j]]
		}
		return names[i] < names[j]
	})
	for _, n := range names {
		p.Countries = append(p.Countries, lang.countryIn(lang.countryName(n)))
	}
	p.CountryText = joinWords(p.Countries)
	p.SupposedLinks = len(children)
}

func overview(kek map[int]*AhnenCard) []AhnenOverviewRow {
	var rows []AhnenOverviewRow
	for g := 1; ; g++ {
		row := AhnenOverviewRow{Number: g, Title: generationTitle(g)}
		total := 0
		for side := 0; side < 2; side++ {
			first, n, known := (2+side)<<(g-1), 1<<(g-1), 0
			for k := first; k < first+n; k++ {
				if kek[k] != nil {
					known++
				}
			}
			total += known
			cell := "–"
			if known > 0 {
				cell = tx("ahnen.known_of", "known", strconv.Itoa(known), "all", strconv.Itoa(n))
			}
			row.Cells = append(row.Cells, cell)
		}
		if total == 0 {
			return rows
		}
		rows = append(rows, row)
	}
}

// generationTitle is what the ancestors of generation g are to the root, in the
// language of the run ("Großeltern"); "" for the root itself.
func generationTitle(g int) string {
	if g <= 0 {
		return ""
	}
	return lang.kin.Generation(g)
}

func (b ahnenBuilder) marriageText(e Event) string {
	if e.Date == "" && e.Place == "" {
		return ""
	}
	return tx("ahnen.married", "event", b.eventText(e))
}

// eventText is "3. März 1990 in Lindenau".
func (b ahnenBuilder) eventText(e Event) string {
	d, p := readableDate(e.Date), shortPlace(e.Place, b.home)
	switch {
	case d != "" && p != "":
		return tx("ahnen.event", "date", d, "place", p)
	case d != "":
		return d
	case p != "":
		return tx("ahnen.in", "place", p)
	}
	return ""
}

// Alias is the other surnames: "geb. Neu, verh. Alt".
func (c *AhnenCard) Alias() string {
	var out []string
	if c.BirthName != "" {
		out = append(out, tx("ahnen.born_name", "name", c.BirthName))
	}
	return strings.Join(append(out, c.OtherNames...), ", ")
}

func (c *AhnenCard) fullName() string {
	if c.BirthName != "" {
		return c.Name + " " + tx("ahnen.born_name", "name", c.BirthName)
	}
	return c.Name
}

type ahnenBuilder struct {
	t     *Tree
	nodes map[string]*gedNode
	root  string
	home  string
}

// event merges the valid blocks of the first tag that has any, like Parse does
// for births and deaths, and says which tag it was.
func event(rec *gedNode, tags ...string) (Event, string) {
	for _, tag := range tags {
		var e Event
		found := false
		for _, k := range rec.Kids {
			if k.Tag != tag || k.refuted() {
				continue
			}
			mergeEvent(&e, Event{Date: k.firstValue("DATE"), Place: k.firstValue("PLAC")})
			found = true
		}
		if found && (e.Date != "" || e.Place != "") {
			return e, tag
		}
	}
	return Event{}, ""
}

// eventWords are the keys of the words for an event of the cards ("geboren"),
// lifeSigns those of the short marks of the register ("*", "get.").
var (
	eventWords = map[string]string{"BIRT": "ahnen.born", "CHR": "ahnen.baptised", "BAPM": "ahnen.baptised",
		"DEAT": "ahnen.died", "BURI": "ahnen.buried"}
	lifeSigns = map[string]string{"BIRT": "ahnen.sign.born", "CHR": "ahnen.sign.baptised", "BAPM": "ahnen.sign.baptised",
		"DEAT": "ahnen.sign.died", "BURI": "ahnen.sign.buried"}
)

func (b ahnenBuilder) card(id string) *AhnenCard {
	p := b.t.People[id]
	c := &AhnenCard{ID: id, Name: p.Name(), Surname: p.Surname, Sex: p.Sex, Call: p.CallName}
	rec := b.nodes[id]
	if rec == nil {
		return c
	}
	// the first NAME is the one the tree goes by; further ones may give the
	// surname at birth or after a marriage
	for _, n := range rec.Kids {
		if n.Tag != "NAME" || n == rec.first("NAME") {
			continue
		}
		_, sur := splitName(n.Value)
		if sur == "" || sur == p.Surname {
			continue
		}
		switch strings.ToLower(n.firstValue("TYPE")) {
		case "birth":
			c.BirthName = sur
		case "married":
			c.OtherNames = append(c.OtherNames, tx("ahnen.married_name", "name", sur))
		}
	}
	born, bt := event(rec, "BIRT", "CHR", "BAPM")
	died, dt := event(rec, "DEAT", "BURI")
	if bt != "" {
		c.Born = tx(eventWords[bt]) + " " + b.eventText(born)
	}
	if dt != "" {
		c.Died = tx(eventWords[dt]) + " " + b.eventText(died)
	}
	for _, e := range []struct {
		tag  string
		date string
	}{{bt, born.Date}, {dt, died.Date}} {
		if d := readableDate(e.date); d != "" {
			c.Life = append(c.Life, tx(lifeSigns[e.tag])+" "+d)
		}
	}
	c.bornPlac, c.diedPlac = born.Place, died.Place
	if y, err := strconv.Atoi(yearOf(born.Date)); err == nil {
		c.BirthYear = y
	}
	seen := map[string]bool{}
	for _, n := range rec.Kids {
		if n.Tag != "OCCU" || n.refuted() || n.Value == "" || seen[n.Value] {
			continue
		}
		seen[n.Value] = true
		c.Jobs = append(c.Jobs, n.Value)
	}
	by, dy := yearLabel(born.Date), yearLabel(died.Date)
	switch {
	case by != "" && dy != "":
		c.Years = by + " – " + dy
	case by != "":
		c.Years = tx("ahnen.sign.born") + " " + by
	case dy != "":
		c.Years = tx("ahnen.sign.died") + " " + dy
	}
	bp, dp := placeLabel(born.Place, b.home), placeLabel(died.Place, b.home)
	switch {
	case bp != "":
		c.Place = bp
	case dp != "":
		c.Place = tx("ahnen.sign.died") + " " + dp
	}
	c.Places = bp
	if dp != "" && dp != bp {
		if c.Places != "" {
			c.Places += " → "
		}
		c.Places += dp
	}
	return c
}

// placs are the places of birth and death as the tree writes them.
func (c *AhnenCard) placs() []string {
	var out []string
	for _, p := range []string{c.bornPlac, c.diedPlac} {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// --- portraits ---

// portraits picks for each person a photo that shows them: an OBJE the
// person's record links (1 OBJE), FORM TYPE photo, a picture file that lies
// under urkunden, no cut-out or book cover (the pack's "Cut-out words"). One
// whose file or title says portrait (the pack's "Portrait words") comes first,
// then one called a photo ("Photo words") that no one else links. A photo
// several people share is a group, a document is no photo, and a photo called
// neither shows something else.
func portraits(nodes map[string]*gedNode, urkunden string) map[string]string {
	ids := make([]string, 0, len(nodes))
	for id, rec := range nodes {
		if rec.Tag == "INDI" {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return lessID(ids[i], ids[j]) })
	linked := map[string]int{}
	for _, id := range ids {
		seen := map[string]bool{}
		for _, k := range nodes[id].Kids {
			if k.Tag == "OBJE" && k.Xref != "" && !seen[k.Xref] {
				seen[k.Xref] = true
				linked[k.Xref]++
			}
		}
	}
	out := map[string]string{}
	for _, id := range ids {
		best, rank := "", 0
		for _, k := range nodes[id].Kids {
			if k.Tag != "OBJE" || k.Xref == "" {
				continue
			}
			obj := nodes[k.Xref]
			if obj == nil || obj.first("FILE") == nil {
				continue
			}
			file := obj.first("FILE")
			form := file.first("FORM")
			base := filepath.Base(file.Value)
			if form == nil || !strings.EqualFold(form.firstValue("TYPE"), "photo") ||
				!storyPictureExt[strings.ToLower(filepath.Ext(base))] || lang.isCutOut(base) {
				continue
			}
			// a FILE is the path of the picture below the urkunden folder (server/Makefile, target media)
			if st, err := os.Stat(filepath.Join(urkunden, file.Value)); err != nil || st.IsDir() {
				continue
			}
			title := file.firstValue("TITL") + " " + obj.firstValue("TITL")
			r := 0
			switch {
			case lang.isPortrait(base) || lang.isPortrait(title):
				r = 2
			case linked[k.Xref] == 1 && (lang.isPhoto(base) || lang.isPhoto(title)):
				r = 1
			}
			if r > rank {
				best, rank = file.Value, r
			}
		}
		if best != "" {
			out[id] = best
		}
	}
	return out
}

// --- questions to the family ---

// The parts of a task's NOTE (the app's format, docs/operations.md there, "Aufgaben"): data format, German in
// every language.
var (
	noteHeading = regexp.MustCompile(`^(Warum|An|Betreff|Text|Beilegen|Danach|Alternativ):\s*(.*)$`)
	numbered    = regexp.MustCompile(`^\d+[a-z]?\.\s`)
	refInParens = regexp.MustCompile(` ?\(@[A-Z]+\d+@\)`)
	bareRef     = regexp.MustCompile(`@([A-Z]+\d+)@`)
)

// taskKinds are the keys of the words for a task's _CAT.
var taskKinds = map[string]string{
	"archive": "ahnen.task.archive", "certificate": "ahnen.task.certificate", "photo": "ahnen.task.photo",
	"ask": "ahnen.task.ask", "visit": "ahnen.task.visit", "read": "ahnen.task.read",
}

// questions picks the open tasks for the booklet: those meant for the root or
// their parents, and those at the root, an ancestor or an ancestor's family
// that are meant for no one in particular. Most important first.
func (b ahnenBuilder) questions(ancestors []Ancestor) (direct, ancestral []AhnenQuestion) {
	mine := map[string]bool{b.root: true}
	line := map[string]bool{b.root: true}
	for _, a := range ancestors {
		line[a.ID] = true
		if a.Gen == 1 {
			mine[a.ID] = true
		}
	}
	type ranked struct {
		q    AhnenQuestion
		prty int
	}
	var d, o []ranked
	ids := make([]string, 0, len(b.nodes))
	for id := range b.nodes {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return lessID(ids[i], ids[j]) })
	for _, id := range ids {
		rec := b.nodes[id]
		about, inLine := b.about(rec, line)
		for _, task := range rec.Kids {
			if task.Tag != "_TODO" || strings.EqualFold(task.firstValue("STAT"), "completed") {
				continue
			}
			var forIDs []string
			for _, k := range task.Kids {
				if k.Tag == "_FOR" {
					forIDs = append(forIDs, strings.Trim(k.Value, "@"))
				}
			}
			meant := false
			for _, f := range forIDs {
				meant = meant || mine[f]
			}
			if !meant && (len(forIDs) > 0 || !inLine) {
				continue
			}
			q := b.question(task, forIDs, about)
			prty := 4
			if v, err := strconv.Atoi(task.firstValue("_PRTY")); err == nil {
				prty = v
			}
			if meant {
				d = append(d, ranked{q, prty})
			} else {
				o = append(o, ranked{q, prty})
			}
		}
	}
	sortQ := func(rs []ranked) []AhnenQuestion {
		sort.SliceStable(rs, func(i, j int) bool {
			if rs[i].prty != rs[j].prty {
				return rs[i].prty < rs[j].prty
			}
			return rs[i].q.Title < rs[j].q.Title
		})
		out := make([]AhnenQuestion, len(rs))
		for i, r := range rs {
			out[i] = r.q
		}
		return out
	}
	return sortQ(d), sortQ(o)
}

// about names the person or family a task is attached to, and says whether it
// belongs to the root's line.
func (b ahnenBuilder) about(rec *gedNode, line map[string]bool) (string, bool) {
	switch rec.Tag {
	case "INDI":
		p := b.t.People[rec.Xref]
		if p == nil {
			return "", false
		}
		if _, label, ok := b.t.KinshipLabel(b.root, rec.Xref); ok {
			return p.Name() + " (" + label + ")", line[rec.Xref]
		}
		return p.Name(), line[rec.Xref]
	case "FAM":
		f := b.t.Families[rec.Xref]
		if f == nil {
			return "", false
		}
		return b.familyName(f), line[f.Husband] || line[f.Wife]
	}
	return "", false
}

func (b ahnenBuilder) familyName(f *Family) string {
	var names []string
	for _, id := range []string{f.Husband, f.Wife} {
		if p := b.t.People[id]; p != nil {
			names = append(names, p.Name())
		}
	}
	return joinWords(names)
}

func (b ahnenBuilder) question(task *gedNode, forIDs []string, about string) AhnenQuestion {
	q := AhnenQuestion{Title: task.Value, About: about}
	if key, ok := taskKinds[task.firstValue("_CAT")]; ok {
		q.Kind = tx(key)
	}
	var names []string
	for _, f := range forIDs {
		names = append(names, b.refName(f))
	}
	q.For = strings.Join(names, ", ")

	// Only a task that asks people (_CAT ask) has questions for the family; the
	// numbered lines of any other are a letter to an office.
	asks := task.firstValue("_CAT") == "ask"
	section, alternative := "", false
	for _, raw := range strings.Split(task.firstValue("NOTE"), "\n") {
		l := strings.TrimSpace(raw)
		if m := noteHeading.FindStringSubmatch(l); m != nil {
			section, l = m[1], m[2]
			switch section {
			case "Alternativ":
				alternative = true
				q.Ways = append(q.Ways, l)
				continue
			case "An":
				if !alternative && l != "" {
					q.Ways = append(q.Ways, l)
				}
				continue
			}
		}
		switch {
		case section == "Warum" && l != "":
			q.Why = append(q.Why, b.familyText(l))
		case section == "Text" && asks && !alternative && numbered.MatchString(l):
			q.Questions = append(q.Questions, b.familyText(l))
		}
	}
	return q
}

// familyText makes a note readable for the family: a reference in brackets after
// a name goes, any other reference becomes the name it points to.
func (b ahnenBuilder) familyText(s string) string {
	s = refInParens.ReplaceAllString(s, "")
	return bareRef.ReplaceAllStringFunc(s, func(m string) string {
		return b.refName(strings.Trim(m, "@"))
	})
}

func (b ahnenBuilder) refName(id string) string {
	if p := b.t.People[id]; p != nil {
		return p.Name()
	}
	if f := b.t.Families[id]; f != nil {
		return b.familyName(f)
	}
	return tx("ahnen.unknown_person")
}

// markCall is a name for paper with the call name underlined, as registers and family books mark
// it: only when the tree names one and it is not the first given name anyway.
func markCall(name, call string) template.HTML {
	words := strings.Fields(name)
	for i, w := range words {
		if i > 0 && call != "" && w == call {
			words[i] = `<u class="call">` + template.HTMLEscapeString(w) + "</u>"
			call = ""
			continue
		}
		words[i] = template.HTMLEscapeString(w)
	}
	return template.HTML(strings.Join(words, " "))
}

// pageFuncs are what the templates of the booklet and the poster need: the texts
// of the language pack (t: plain, tm: with **bold**), millimetres with two decimals.
var pageFuncs = template.FuncMap{
	"t":    tx,
	"call": markCall,
	"tm": func(key string, pairs ...string) template.HTML {
		return template.HTML(inlineMarkdown(tx(key, pairs...)))
	},
	"n":  strconv.Itoa,
	"mm": func(v float64) string { return fmt.Sprintf("%.2f", v) },
}

// RenderAhnen writes the booklet as one HTML file, ready to print.
func RenderAhnen(w io.Writer, p *AhnenPage) error {
	tpl, err := template.New("ahnen").Funcs(pageFuncs).Funcs(template.FuncMap{
		"inc":      func(i int) int { return i + 1 },
		"dec":      func(i int) int { return i - 1 },
		"gentitle": generationTitle,
	}).Parse(ahnenTemplate)
	if err != nil {
		return err
	}
	if _, err := tpl.Parse(pedigreeTemplate); err != nil {
		return err
	}
	return tpl.Execute(w, p)
}
