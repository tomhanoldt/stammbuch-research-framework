package main

// The material package of a story run (GESCHICHTEN-PROMPT.md, "Tasks"):
// everything a writer needs about the people of a story, already cut to them.
// The rules of descent live here in code, not in fifty greps of an agent:
//
//	personenkreis.md  who belongs, with kinship words
//	personen/<ID>.md  every fact, note, source and picture of one person
//	stoff.md          the sections of the narrative files that concern them
//	bilder.tsv        their pictures, with path, kind and caption
//	orte.json         their places with coordinates (schluessel = id of orte.geojson)
//	geschichten.tsv   every story there is, the targets of links

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// --- who belongs to the story ---

// Member is one person of a story's circle. Role and Kin are words for the writer, in
// the language of the run.
type Member struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"rolle"` // an anchor of the story, or only to be named
	Kin  string `json:"verwandtschaft"`
	Via  string `json:"ueber,omitempty"` // for the mentioned: the member they married
}

// Circle is the set of people of a story run: the people asked for, and their
// other spouses, who are only mentioned.
type Circle struct {
	Root      string
	Members   []Member
	Mentioned []Member
	told      map[string]bool
}

// Has tells whether id is one of the people asked for (mentioned spouses are not).
func (c *Circle) Has(id string) bool { return c.told[id] }

// countsAsFamily is false for counter-evidence: a rejected candidate or a helper
// person is never family.
func (t *Tree) countsAsFamily(id string) bool {
	p := t.People[id]
	return p != nil && !p.Disproven && !p.Helper
}

// StoryCircle is the circle of a story run: exactly the given people (counter-
// evidence too, a legend may need it), kinship seen from the first of them,
// their other spouses only named.
func (t *Tree) StoryCircle(ids []string) *Circle {
	c := &Circle{Root: ids[0], told: map[string]bool{}}
	for i, id := range ids {
		p := t.People[id]
		if p == nil || c.told[id] {
			continue
		}
		kin := tx("kin.reference")
		if i > 0 {
			kin = tx("kin.unplaced")
			if _, l, ok := t.KinshipLabel(ids[0], id); ok {
				kin = tx("kin.of", "kin", l, "name", t.People[ids[0]].Name())
			}
		}
		c.Members = append(c.Members, Member{ID: id, Name: p.Name(), Role: tx("role.anchor"), Kin: kin})
		c.told[id] = true
	}
	seen := map[string]bool{}
	for _, m := range c.Members {
		for _, s := range t.spousesOf(m.ID) {
			if c.told[s] || seen[s] || t.People[s] == nil {
				continue
			}
			seen[s] = true
			c.Mentioned = append(c.Mentioned, Member{ID: s, Name: t.People[s].Name(), Role: tx("role.mentioned"), Kin: Kin{Mode: "spouse"}.Label(""), Via: m.ID})
		}
	}
	return c
}

// childrenOf lists the children whose own parent link counts for this person's
// families, counter-evidence left out.
func (t *Tree) childrenOf(id string) []string {
	p := t.People[id]
	if p == nil {
		return nil
	}
	var out []string
	for _, fid := range p.FamS {
		f := t.Families[fid]
		if f == nil {
			continue
		}
		for _, c := range f.Children {
			if cp := t.People[c]; cp != nil && cp.FamC == fid && t.countsAsFamily(c) {
				out = append(out, c)
			}
		}
	}
	return out
}

// foldName makes surnames comparable the way the language of the run folds its
// letters: in German Jäger = Jaeger, Groß = Gross.
func foldName(s string) string { return lang.foldName(s) }

// --- reading the GEDCOM as a tree of nodes, for the full person files ---

type gedNode struct {
	Level int
	Tag   string
	Xref  string
	Value string
	Kids  []*gedNode
}

// parseGedNodes returns every record by its xref, CONT and CONC folded into
// the value they continue.
func parseGedNodes(src string) map[string]*gedNode {
	recs := map[string]*gedNode{}
	var stack []*gedNode
	for _, raw := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		l, ok := parseLine(raw)
		if !ok {
			continue
		}
		if l.tag == "CONT" || l.tag == "CONC" {
			if l.level-1 < len(stack) && l.level >= 1 {
				parent := stack[l.level-1]
				_, text, _ := strings.Cut(strings.TrimLeft(raw, " "), l.tag)
				text = strings.TrimSuffix(strings.TrimPrefix(text, " "), "\r")
				if l.tag == "CONT" {
					parent.Value += "\n" + text
				} else {
					parent.Value += text
				}
			}
			continue
		}
		n := &gedNode{Level: l.level, Tag: l.tag, Xref: l.xref, Value: l.value}
		if l.level == 0 {
			stack = []*gedNode{n}
			if l.xref != "" {
				recs[l.xref] = n
			}
			continue
		}
		if l.level > len(stack) {
			continue // a level skipped: malformed, ignore
		}
		stack = stack[:l.level]
		stack[l.level-1].Kids = append(stack[l.level-1].Kids, n)
		stack = append(stack, n)
	}
	return recs
}

func (n *gedNode) first(tag string) *gedNode {
	for _, k := range n.Kids {
		if k.Tag == tag {
			return k
		}
	}
	return nil
}

func (n *gedNode) firstValue(tag string) string {
	if k := n.first(tag); k != nil {
		return k.Value
	}
	return ""
}

// hasValue tells whether a line with this tag and value hangs directly below n.
func (n *gedNode) hasValue(tag, value string) bool {
	for _, k := range n.Kids {
		if k.Tag == tag && strings.EqualFold(strings.TrimSpace(k.Value), value) {
			return true
		}
	}
	return false
}

// refuted tells an event or fact that is counter-evidence (TYPE Widerlegte Angabe).
func (n *gedNode) refuted() bool {
	for _, k := range n.Kids {
		if k.Tag == "TYPE" && strings.EqualFold(k.Value, disprovenFact) {
			return true
		}
	}
	return false
}

// walk visits n and everything below it.
func (n *gedNode) walk(f func(*gedNode)) {
	f(n)
	for _, k := range n.Kids {
		k.walk(f)
	}
}

// --- dates for readers ---

// readableDate is fmtDate with the months of the language and its way of writing
// day, month and year: in German "ABT 3 MAR 1990" becomes "ca. 3. März 1990".
func readableDate(d string) string {
	fields := strings.Fields(fmtDate(d))
	var out []string
	for i := 0; i < len(fields); i++ {
		month, ok := lang.texts[packMonths][fields[i]]
		if !ok {
			out = append(out, fields[i])
			continue
		}
		day, year := "", ""
		if i > 0 && len(out) > 0 && out[len(out)-1] == fields[i-1] {
			if n, err := strconv.Atoi(fields[i-1]); err == nil && n >= 1 && n <= 31 && len(fields[i-1]) <= 2 {
				day, out = fields[i-1], out[:len(out)-1]
			}
		}
		// a year has more digits than a day
		if i+1 < len(fields) && len(fields[i+1]) >= 3 && fields[i+1][0] >= '0' && fields[i+1][0] <= '9' {
			year = fields[i+1]
			i++
		}
		switch {
		case day != "" && year != "":
			month = tx("date.day_month_year", "day", day, "month", month, "year", year)
		case day != "":
			month = tx("date.day_month", "day", day, "month", month)
		case year != "":
			month = tx("date.month_year", "month", month, "year", year)
		}
		out = append(out, month)
	}
	return strings.Join(out, " ")
}

func readableEvent(e Event) string {
	switch {
	case e.Date != "" && e.Place != "":
		return readableDate(e.Date) + ", " + e.Place
	case e.Date != "":
		return readableDate(e.Date)
	}
	return e.Place
}

// --- labels ---
//
// The words for the facts of the tree ("BIRT": German Geburt) and for the lines below
// a fact ("CAUS": Ursache) are in the language pack, sections Facts and Details.

// skipped at level 1 of a person: shown elsewhere in the file, or nothing to tell
var skipFacts = map[string]bool{
	"NAME": true, "SEX": true, "FAMC": true, "FAMS": true, "CHAN": true, "RIN": true, "_UID": true,
	"RESN": true, "_TODO": true, "SOUR": true, "OBJE": true, "NOTE": true, "HUSB": true, "WIFE": true, "CHIL": true,
}

// --- the material, written out ---

// MaterialSources is what the package is made from.
type MaterialSources struct {
	GED      string         // stammbaum/familie.ged
	Stoff    []StoffFile    // STOFF.md, BEWEISKETTEN.md, WIDERSPRUECHE.md, ZEITBILDER.md
	Places   []PlaceFeature // orte.geojson
	Urkunden string         // scratchpad/urkunden, where the pictures lie
	Stories  []*Story       // geschichten/, for geschichten.tsv: what a new story may link
}

// MaterialReport says what was written.
type MaterialReport struct {
	Stoff                     []StoffUnit
	Members, Mentioned        int
	StoffUnits, StoffWords    int
	Pictures, PicturesMissing int
	Places, PlacesWithPoint   int
}

// WriteMaterial writes the material package for the people of a story into
// out.
func WriteMaterial(ids []string, src MaterialSources, out string) (MaterialReport, error) {
	var rep MaterialReport
	tree, err := Parse(strings.NewReader(src.GED))
	if err != nil {
		return rep, err
	}
	if len(ids) == 0 {
		return rep, fmt.Errorf("material: no people")
	}
	for _, id := range ids {
		if tree.People[id] == nil {
			return rep, fmt.Errorf("person %q not found", id)
		}
	}
	nodes := parseGedNodes(src.GED)
	c := tree.StoryCircle(ids)
	title := tx("material.title", "ids", strings.Join(ids, " "))

	if err := os.RemoveAll(filepath.Join(out, "personen")); err != nil {
		return rep, err
	}
	if err := os.MkdirAll(filepath.Join(out, "personen"), 0o755); err != nil {
		return rep, err
	}

	media := mediaRows(nodes, tree, c, src.Urkunden)
	mediaByObj := map[string]MediaRow{}
	for _, r := range media {
		mediaByObj[strings.Trim(r.Object, "@")] = r
		if r.Path == "" {
			rep.PicturesMissing++
		}
	}
	pw := personWriter{t: tree, nodes: nodes, c: c, media: mediaByObj}
	for _, m := range c.Members {
		if err := os.WriteFile(filepath.Join(out, "personen", m.ID+".md"), []byte(pw.markdown(m)), 0o644); err != nil {
			return rep, err
		}
	}

	if err := os.WriteFile(filepath.Join(out, "personenkreis.md"), []byte(storyPeopleMarkdown(tree, c)), 0o644); err != nil {
		return rep, err
	}

	hints := newStoffMatcher(tree, c, nodes)
	stoff, units, err := stoffMarkdown(title, src.Stoff, hints)
	if err != nil {
		return rep, err
	}
	if err := os.WriteFile(filepath.Join(out, "stoff.md"), []byte(stoff), 0o644); err != nil {
		return rep, err
	}

	if err := os.WriteFile(filepath.Join(out, "bilder.tsv"), []byte(mediaTSV(media)), 0o644); err != nil {
		return rep, err
	}
	if err := os.WriteFile(filepath.Join(out, "geschichten.tsv"), []byte(storiesTSV(tree, src.Stories)), 0o644); err != nil {
		return rep, err
	}

	places := materialPlaces(nodes, tree, c, src.Places)
	if err := writeJSON(filepath.Join(out, "orte.json"), places); err != nil {
		return rep, err
	}

	rep.Members, rep.Mentioned = len(c.Members), len(c.Mentioned)
	rep.Stoff, rep.StoffUnits = units, len(units)
	for _, u := range units {
		rep.StoffWords += u.Words
	}
	rep.Pictures = len(media)
	rep.Places = len(places)
	for _, p := range places {
		if p.Source != "" {
			rep.PlacesWithPoint++
		}
	}
	return rep, nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// --- personenkreis.md ---

func summary(t *Tree, m Member) string {
	p := t.People[m.ID]
	parts := []string{fmt.Sprintf("@%s@ %s — %s", m.ID, m.Name, m.Kin)}
	if e := readableEvent(p.Birth); e != "" {
		parts = append(parts, tx("circle.born", "event", e))
	}
	if e := readableEvent(p.Death); e != "" {
		parts = append(parts, tx("circle.died", "event", e))
	} else if p.Dead {
		parts = append(parts, tx("circle.died_unknown"))
	}
	if p.Occupation != "" {
		parts = append(parts, lang.fact("OCCU")+": "+p.Occupation)
	}
	if w := statusWord(p.ParentStatus); w != "" {
		parts = append(parts, tx("person.descent")+": "+w)
	}
	parts = append(parts, tx("circle.living", "status", livingWord(p.Living())))
	return strings.Join(parts, " · ")
}

// storyPeopleMarkdown is personenkreis.md of a story run: the people asked
// for, their other spouses, the counter-evidence among them.
func storyPeopleMarkdown(t *Tree, c *Circle) string {
	var b strings.Builder
	b.WriteString("# " + tx("circle.title") + "\n\n" + tx("circle.intro") + "\n\n")
	for _, m := range c.Members {
		fmt.Fprintf(&b, "- %s\n", summary(t, m))
	}
	b.WriteString("\n## " + tx("circle.mentioned") + "\n\n")
	for _, m := range c.Mentioned {
		fmt.Fprintf(&b, "- %s\n", tx("circle.married", "id", m.ID, "name", m.Name, "via", m.Via, "via_name", t.People[m.Via].Name()))
	}
	b.WriteString("\n## " + tx("circle.counter") + "\n\n" + tx("circle.counter_intro") + "\n\n")
	for _, s := range counterEvidence(t, c) {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	return b.String()
}

func orNone(s string) string {
	if s == "" {
		return tx("none")
	}
	return s
}

func lifeSpan(p *Person) string {
	if s := lifespan(p); s != "" {
		return " " + s
	}
	return ""
}

// counterEvidence lists the refuted claims that touch the circle: disproven
// parentage of a member, and rejected candidates or helper persons in one of
// the members' families.
func counterEvidence(t *Tree, c *Circle) []string {
	var out []string
	for _, m := range c.Members {
		p := t.People[m.ID]
		for _, l := range p.ParentLinks {
			if !strings.EqualFold(l.Status, "DISPROVEN") {
				continue
			}
			out = append(out, tx("counter.parentage", "id", m.ID, "name", m.Name, "parents", parentNames(t, l.Family), "family", l.Family))
		}
	}
	fids := make([]string, 0, len(t.Families))
	for id := range t.Families {
		fids = append(fids, id)
	}
	sort.Slice(fids, func(i, j int) bool { return lessID(fids[i], fids[j]) })
	listed := map[string]bool{}
	for _, fid := range fids {
		f := t.Families[fid]
		all := append([]string{f.Husband, f.Wife}, f.Children...)
		var members []string
		for _, id := range all {
			if c.Has(id) {
				members = append(members, "@"+id+"@ "+t.People[id].Name())
			}
		}
		if len(members) == 0 {
			continue
		}
		for _, id := range all {
			p := t.People[id]
			if p == nil || listed[id] || (!p.Disproven && !p.Helper) {
				continue
			}
			listed[id] = true
			kind := "REFN WIDERLEGT"
			if p.Helper {
				kind = "HILFSPERSON"
			}
			s := tx("counter.person", "id", id, "name", p.Name(), "kind", kind, "family", fid, "members", strings.Join(members, ", "))
			for _, n := range p.Notes {
				s += " " + lang.detail("NOTE") + ": " + n
			}
			out = append(out, s)
		}
	}
	return out
}

func parentNames(t *Tree, fid string) string {
	f := t.Families[fid]
	if f == nil {
		return "?"
	}
	var names []string
	for _, id := range []string{f.Husband, f.Wife} {
		if p := t.People[id]; p != nil {
			names = append(names, "@"+id+"@ "+p.Name())
		}
	}
	return orNone(strings.Join(names, " "+tx("and")+" "))
}

// --- personen/<ID>.md ---

type personWriter struct {
	t     *Tree
	nodes map[string]*gedNode
	c     *Circle
	media map[string]MediaRow
}

func (w personWriter) ref(id string) string {
	if p := w.t.People[id]; p != nil {
		return p.Name() + " (@" + id + "@)"
	}
	return "@" + id + "@"
}

func (w personWriter) markdown(m Member) string {
	var b strings.Builder
	p := w.t.People[m.ID]
	rec := w.nodes[m.ID]
	fmt.Fprintf(&b, "# %s (@%s@)\n\n", p.Name(), m.ID)
	fmt.Fprintf(&b, "- %s: %s\n", tx("person.kinship"), m.Kin)
	fmt.Fprintf(&b, "- %s: %s\n", tx("person.role"), m.Role)
	fmt.Fprintf(&b, "- %s: %s\n", tx("person.living"), livingWord(p.Living()))
	if p.Sex != "" {
		fmt.Fprintf(&b, "- %s: %s\n", tx("person.sex"), bySex(p.Sex, tx("sex.m"), tx("sex.f"), p.Sex))
	}
	if len(p.AlsoKnown) > 0 {
		fmt.Fprintf(&b, "- %s: %s\n", tx("person.also_known"), strings.Join(p.AlsoKnown, ", "))
	}
	b.WriteString(nameLines(p))
	for _, l := range p.ParentLinks {
		st := l.Status
		if st == "" {
			st = tx("status.none")
		}
		key, status := "person.parents_other", ""
		switch {
		case strings.EqualFold(l.Status, "DISPROVEN"):
			key = "person.parents_refuted"
		case l.Family == p.FamC:
			key, status = "person.parents", orWord(statusWord(l.Status), tx("status.unrated"))
		}
		fmt.Fprintf(&b, "- %s\n", tx(key, "parents", parentNames(w.t, l.Family), "family", l.Family, "status", status, "stat", st))
	}
	if f := w.t.Families[p.FamC]; f != nil {
		var sibs []string
		for _, c := range f.Children {
			if c != m.ID && w.t.countsAsFamily(c) && w.t.People[c].FamC == f.ID {
				sibs = append(sibs, w.ref(c))
			}
		}
		if len(sibs) > 0 {
			fmt.Fprintf(&b, "- %s: %s\n", tx("person.siblings"), strings.Join(sibs, ", "))
		}
	}
	for _, fid := range p.FamS {
		f := w.t.Families[fid]
		if f == nil {
			continue
		}
		sp := f.Wife
		if sp == m.ID {
			sp = f.Husband
		}
		line := "- " + tx("person.family") + " @" + fid + "@"
		if sp != "" {
			line += ": " + tx("person.married_to", "name", w.ref(sp))
		}
		var kids []string
		for _, c := range f.Children {
			if w.t.countsAsFamily(c) && w.t.People[c].FamC == fid {
				kids = append(kids, w.ref(c))
			}
		}
		if len(kids) > 0 {
			line += " · " + tx("person.children") + ": " + strings.Join(kids, ", ")
		}
		b.WriteString(line + "\n")
	}
	if rec == nil {
		return b.String()
	}

	b.WriteString("\n## " + tx("person.facts") + "\n")
	for _, k := range rec.Kids {
		if skipFacts[k.Tag] {
			continue
		}
		w.fact(&b, k)
	}

	var notes, sources, objects []*gedNode
	for _, k := range rec.Kids {
		switch k.Tag {
		case "NOTE":
			notes = append(notes, k)
		case "SOUR":
			sources = append(sources, k)
		case "OBJE":
			objects = append(objects, k)
		}
	}
	if len(notes) > 0 {
		b.WriteString("\n## " + tx("person.notes") + "\n\n")
		for _, n := range notes {
			fmt.Fprintf(&b, "- %s\n", indentMore(n.Value, "  "))
		}
	}
	if len(sources) > 0 {
		b.WriteString("\n## " + tx("person.sources") + "\n\n")
		for _, s := range sources {
			w.detail(&b, s, "")
		}
	}
	if len(objects) > 0 {
		b.WriteString("\n## " + tx("person.pictures") + "\n\n")
		for _, o := range objects {
			w.detail(&b, o, "")
		}
	}

	for _, fid := range p.FamS {
		frec := w.nodes[fid]
		if frec == nil {
			continue
		}
		var facts []*gedNode
		for _, k := range frec.Kids {
			if !skipFacts[k.Tag] || k.Tag == "NOTE" || k.Tag == "SOUR" || k.Tag == "OBJE" {
				facts = append(facts, k)
			}
		}
		if len(facts) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s @%s@\n", tx("person.family"), fid)
		for _, k := range facts {
			switch k.Tag {
			case "NOTE", "SOUR", "OBJE":
				b.WriteString("\n")
				w.detail(&b, k, "")
			default:
				w.fact(&b, k)
			}
		}
	}
	return b.String()
}

func orWord(s, alt string) string {
	if s == "" {
		return alt
	}
	return s
}

func indentMore(s, prefix string) string {
	return strings.ReplaceAll(s, "\n", "\n"+prefix)
}

// fact writes one level-1 fact: a heading with what, when and where, then its details.
func (w personWriter) fact(b *strings.Builder, n *gedNode) {
	head := lang.fact(n.Tag)
	typ := n.firstValue("TYPE")
	if n.Tag == "EVEN" || n.Tag == "FACT" {
		if typ != "" && !strings.EqualFold(typ, disprovenFact) {
			head += ": " + typ
		}
	}
	if v := strings.TrimSpace(n.Value); v != "" && !(n.Tag == "DEAT" && v == "Y") && !(n.Tag == "BIRT" && v == "Y") {
		head += ": " + indentMore(v, " ")
	}
	when := Event{Date: n.firstValue("DATE"), Place: n.firstValue("PLAC")}
	if e := readableEvent(when); e != "" {
		head += " — " + e
	}
	if n.refuted() {
		head = tx("fact.refuted", "fact", head)
	}
	fmt.Fprintf(b, "\n### %s\n\n", head)
	if n.refuted() {
		b.WriteString("- " + tx("fact.refuted_note") + "\n")
	}
	for _, k := range n.Kids {
		switch {
		case k.Tag == "DATE" && k.Value == when.Date:
			continue
		case k.Tag == "TYPE" && (n.Tag == "EVEN" || n.Tag == "FACT" || strings.EqualFold(k.Value, disprovenFact)):
			continue
		}
		w.detail(b, k, "")
	}
}

// detail writes one line below a fact, nested details indented.
func (w personWriter) detail(b *strings.Builder, n *gedNode, indent string) {
	switch n.Tag {
	case "SOUR":
		line := lang.detail("SOUR") + ": " + n.Value
		if n.Xref != "" {
			line = lang.detail("SOUR") + ": @" + n.Xref + "@ " + w.t.Sources[n.Xref]
		}
		if pg := n.firstValue("PAGE"); pg != "" {
			line += " · " + indentMore(pg, indent+"  ")
		}
		if q := n.first("QUAY"); q != nil {
			if v, err := strconv.Atoi(q.Value); err == nil {
				line += " · " + tx("detail.quay", "n", strconv.Itoa(v), "word", quayWord(v))
			}
		}
		fmt.Fprintf(b, "%s- %s\n", indent, line)
		for _, k := range n.Kids {
			if k.Tag != "PAGE" && k.Tag != "QUAY" {
				w.detail(b, k, indent+"  ")
			}
		}
		return
	case "OBJE":
		r, ok := w.media[n.Xref]
		line := lang.detail("OBJE") + ": @" + n.Xref + "@"
		if ok {
			line += " " + r.Title + " · " + r.Kind + " · bilder.tsv: " + r.File
			if r.Path == "" {
				line += " " + tx("detail.file_missing")
			}
		}
		fmt.Fprintf(b, "%s- %s\n", indent, line)
		return
	case "PLAC":
		line := lang.detail("PLAC") + ": " + n.Value
		if m := n.first("MAP"); m != nil {
			line += " " + tx("detail.coordinates", "lat", m.firstValue("LATI"), "lon", m.firstValue("LONG"))
		}
		fmt.Fprintf(b, "%s- %s\n", indent, line)
		for _, k := range n.Kids {
			if k.Tag != "MAP" {
				w.detail(b, k, indent+"  ")
			}
		}
		return
	case "DATE":
		fmt.Fprintf(b, "%s- %s: %s\n", indent, lang.detail("DATE"), readableDate(n.Value))
		return
	}
	fmt.Fprintf(b, "%s- %s: %s\n", indent, lang.detail(n.Tag), indentMore(n.Value, indent+"  "))
	for _, k := range n.Kids {
		w.detail(b, k, indent+"  ")
	}
}

// --- bilder.tsv ---

// MediaRow is one picture of the story's people. The columns of bilder.tsv and the
// values of art and erlaubt are data format, the same in every language.
type MediaRow struct {
	File    string `json:"datei"`  // flat name under bilder/ of the stories; of a video its address
	Path    string `json:"pfad"`   // below scratchpad/urkunden/, empty if the file is missing; of a video its address
	Object  string `json:"objekt"` // @O1@
	Persons string `json:"personen"`
	Kind    string `json:"art"` // Foto, Video (of YouTube or Vimeo), Ausschnitt, Dokument
	Allowed bool   `json:"erlaubt"`
	Title   string `json:"titel"`
	Note    string `json:"notiz"`
}

var materialPictureExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".pdf": true}

func mediaRows(nodes map[string]*gedNode, t *Tree, c *Circle, urkunden string) []MediaRow {
	persons := map[string]map[string]bool{}
	note := func(obj, person string) {
		if persons[obj] == nil {
			persons[obj] = map[string]bool{}
		}
		persons[obj][person] = true
	}
	for _, m := range c.Members {
		rec := nodes[m.ID]
		if rec == nil {
			continue
		}
		rec.walk(func(n *gedNode) {
			if n.Tag == "OBJE" && n.Xref != "" && n.Level > 0 {
				note(n.Xref, m.ID)
			}
		})
	}
	for fid, f := range t.Families {
		rec := nodes[fid]
		if rec == nil || (!c.Has(f.Husband) && !c.Has(f.Wife)) {
			continue
		}
		rec.walk(func(n *gedNode) {
			if n.Tag == "OBJE" && n.Xref != "" && n.Level > 0 {
				for _, sp := range []string{f.Husband, f.Wife} {
					if c.Has(sp) {
						note(n.Xref, sp)
					}
				}
			}
		})
	}

	var rows []MediaRow
	base := map[string]int{}
	for obj := range persons {
		rec := nodes[obj]
		if rec == nil {
			continue
		}
		file := rec.first("FILE")
		if file == nil {
			continue
		}
		base[filepath.Base(file.Value)]++
	}
	for obj, ps := range persons {
		rec := nodes[obj]
		if rec == nil || rec.first("FILE") == nil {
			continue
		}
		file := rec.first("FILE")
		title := file.firstValue("TITL")
		if title == "" {
			title = rec.firstValue("TITL")
		}
		typ := ""
		if form := file.first("FORM"); form != nil {
			typ = form.firstValue("TYPE")
		}
		var notes []string
		for _, k := range rec.Kids {
			if k.Tag == "NOTE" {
				notes = append(notes, k.Value)
			}
		}
		name := filepath.Base(file.Value)
		if base[name] > 1 {
			name = strings.ReplaceAll(filepath.Dir(file.Value), "/", "-") + "-" + name
		}
		// a FILE of the GEDCOM is its path below scratchpad/urkunden (server/Makefile, target media)
		path := ""
		if st, err := os.Stat(filepath.Join(urkunden, file.Value)); err == nil && !st.IsDir() {
			path = file.Value
		}
		kind := "Dokument"
		lowerBase := strings.ToLower(filepath.Base(file.Value))
		switch {
		case strings.EqualFold(typ, "photo") || lang.isPhoto(lowerBase) || lang.isPhoto(title):
			kind = "Foto"
		case strings.Contains(lowerBase, "ausschnitt"):
			kind = "Ausschnitt"
		}
		var ids []string
		for id := range ps {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return lessID(ids[i], ids[j]) })
		for i := range ids {
			ids[i] = "@" + ids[i] + "@"
		}
		allowed := materialPictureExt[strings.ToLower(filepath.Ext(file.Value))]
		// a video of YouTube or Vimeo is no file: a story shows it by its address, in a picture's place
		if id := videoID(file.Value); id != "" {
			name, path, kind, allowed = videoURL(id), videoURL(id), "Video", true
		}
		rows = append(rows, MediaRow{
			File: name, Path: path, Object: "@" + obj + "@", Persons: strings.Join(ids, " "), Kind: kind, Allowed: allowed,
			Title: oneLine(title), Note: oneLine(strings.Join(notes, " | ")),
		})
	}
	kindRank := map[string]int{"Foto": 0, "Video": 1, "Ausschnitt": 2, "Dokument": 3}
	sort.Slice(rows, func(i, j int) bool {
		if kindRank[rows[i].Kind] != kindRank[rows[j].Kind] {
			return kindRank[rows[i].Kind] < kindRank[rows[j].Kind]
		}
		return lessID(strings.Trim(rows[i].Object, "@"), strings.Trim(rows[j].Object, "@"))
	})
	return rows
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("\t", " ", "\n", " ").Replace(s)), " ")
}

const mediaHeader = "datei\tpfad\tobjekt\tpersonen\tart\terlaubt\ttitel\tnotiz"

func mediaTSV(rows []MediaRow) string {
	var b strings.Builder
	b.WriteString(mediaHeader + "\n")
	for _, r := range rows {
		allowed := "nein"
		if r.Allowed {
			allowed = "ja"
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", r.File, r.Path, r.Object, r.Persons, r.Kind, allowed, r.Title, r.Note)
	}
	return b.String()
}

// --- orte.json ---

// PlaceFeature is a point of orte.geojson with what a story needs of it.
type PlaceFeature struct {
	ID, Name, Today, Gebiet, Status string
	Land, Region                    string // for a point the tree has no place for (land, region in orte.geojson)
	Lat, Lon                        float64
	Personen, NebenwegBezug         []string
	Ereignisse                      []string
}

// ParsePlaceFeatures reads orte.geojson.
func ParsePlaceFeatures(r io.Reader) ([]PlaceFeature, error) {
	var fc struct {
		Features []struct {
			Geometry struct {
				Type        string    `json:"type"`
				Coordinates []float64 `json:"coordinates"`
			} `json:"geometry"`
			Properties struct {
				ID            string   `json:"id"`
				Name          string   `json:"name"`
				NameHeute     string   `json:"name_heute"`
				Gebiet        string   `json:"gebiet"`
				Status        string   `json:"status"`
				Personen      []string `json:"personen"`
				NebenwegBezug []string `json:"nebenweg_bezug"`
				Ereignisse    []string `json:"ereignisse"`
				Land          string   `json:"land"`
				Region        string   `json:"region"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.NewDecoder(r).Decode(&fc); err != nil {
		return nil, err
	}
	var out []PlaceFeature
	for _, f := range fc.Features {
		if f.Geometry.Type != "Point" || len(f.Geometry.Coordinates) < 2 {
			continue
		}
		p := f.Properties
		out = append(out, PlaceFeature{ID: p.ID, Name: p.Name, Today: p.NameHeute, Gebiet: p.Gebiet, Status: p.Status, Land: p.Land, Region: p.Region,
			Lon: f.Geometry.Coordinates[0], Lat: f.Geometry.Coordinates[1],
			Personen: p.Personen, NebenwegBezug: p.NebenwegBezug, Ereignisse: p.Ereignisse})
	}
	return out, nil
}

// MaterialPlace is one entry of orte.json: a place of the circle with one point.
type MaterialPlace struct {
	Key      string   `json:"schluessel"`
	Short    string   `json:"kurzname"`
	Name     string   `json:"name"`
	Today    string   `json:"name_heute,omitempty"`
	Gebiet   string   `json:"gebiet,omitempty"`
	Status   string   `json:"status,omitempty"`
	Lat      float64  `json:"lat"`
	Lon      float64  `json:"lon"`
	Source   string   `json:"koordinaten_quelle"` // orte.geojson, MAP, or empty: no point
	Persons  []string `json:"personen"`
	Years    []string `json:"jahre"`
	Events   []string `json:"ereignisse"`
	FromOrte []string `json:"aus_orte_geojson,omitempty"`
	Text     string   `json:"text"`
}

type placedEvent struct {
	plac    string
	point   point
	hasMap  bool
	year    string
	persons []string
	text    string
}

// circleEvents are the placed, valid facts of the circle's people and of their
// families.
func circleEvents(nodes map[string]*gedNode, t *Tree, c *Circle) []placedEvent {
	var out []placedEvent
	collect := func(rec *gedNode, persons []string, who string) {
		for _, k := range rec.Kids {
			pl := k.first("PLAC")
			if pl == nil || k.refuted() {
				continue
			}
			e := placedEvent{plac: pl.Value, persons: persons, year: yearOf(k.firstValue("DATE"))}
			if m := pl.first("MAP"); m != nil {
				e.point, e.hasMap = parsePoint(m.firstValue("LATI"), m.firstValue("LONG"))
			}
			what := lang.fact(k.Tag)
			if typ := k.firstValue("TYPE"); typ != "" && (k.Tag == "EVEN" || k.Tag == "FACT") {
				what = typ
			}
			e.text = tx("place.event", "what", what, "who", who)
			if d := k.firstValue("DATE"); d != "" {
				e.text = tx("place.event_dated", "what", what, "who", who, "date", readableDate(d))
			}
			out = append(out, e)
		}
	}
	for _, m := range c.Members {
		if rec := nodes[m.ID]; rec != nil {
			collect(rec, []string{m.ID}, fmt.Sprintf("%s (@%s@)", m.Name, m.ID))
		}
	}
	fids := make([]string, 0, len(t.Families))
	for id := range t.Families {
		fids = append(fids, id)
	}
	sort.Slice(fids, func(i, j int) bool { return lessID(fids[i], fids[j]) })
	for _, fid := range fids {
		f := t.Families[fid]
		var ps, names []string
		for _, id := range []string{f.Husband, f.Wife} {
			if c.Has(id) {
				ps = append(ps, id)
			}
			if p := t.People[id]; p != nil && t.countsAsFamily(id) {
				names = append(names, fmt.Sprintf("%s (@%s@)", p.Name(), id))
			}
		}
		if rec := nodes[fid]; rec != nil && len(ps) > 0 {
			collect(rec, ps, strings.Join(names, " "+tx("and")+" "))
		}
	}
	return out
}

func firstPart(s string) string {
	s = bracketed.ReplaceAllString(s, "")
	head, _, _ := strings.Cut(s, ",")
	return strings.TrimSpace(head)
}

func materialPlaces(nodes map[string]*gedNode, t *Tree, c *Circle, features []PlaceFeature) []MaterialPlace {
	// A side road (NEBENWEG) is by definition not where the family was: no PLAC
	// is matched to it, it only joins through nebenweg_bezug below.
	var asPlaces []Place
	byID := map[string]PlaceFeature{}
	for _, f := range features {
		byID[f.ID] = f
		if f.Status != "NEBENWEG" {
			asPlaces = append(asPlaces, Place{ID: f.ID, Name: f.Name, Today: f.Today, Lat: f.Lat, Lon: f.Lon})
		}
	}
	idx := newPlaceIndex(asPlaces)

	events := circleEvents(nodes, t, c)
	// keys of places without a feature: the first part of the PLAC, or the whole
	// PLAC where two places share their first part
	var loose []string
	seenLoose := map[string]bool{}
	featureOf := map[string]string{}
	for _, e := range events {
		if p, _ := idx.match(e.plac); p != nil {
			featureOf[e.plac] = p.ID
		} else if !seenLoose[e.plac] {
			seenLoose[e.plac] = true
			loose = append(loose, e.plac)
		}
	}
	sort.Strings(loose)
	looseKey := map[string]string{}
	used := map[string]bool{}
	for _, f := range features {
		used[f.ID] = true
	}
	for _, plac := range loose {
		k := slug(firstPart(plac))
		if k == "" || used[k] {
			k = slug(placeName(plac))
		}
		looseKey[plac] = k
		used[k] = true
	}

	places := map[string]*MaterialPlace{}
	maps := map[string][]point{}
	persons := map[string]map[string]bool{}
	years := map[string]map[string]bool{}
	get := func(key string) *MaterialPlace {
		if p, ok := places[key]; ok {
			return p
		}
		p := &MaterialPlace{Key: key}
		places[key] = p
		persons[key] = map[string]bool{}
		years[key] = map[string]bool{}
		return p
	}
	for _, e := range events {
		key, isFeature := featureOf[e.plac]
		if !isFeature {
			key = looseKey[e.plac]
		}
		p := get(key)
		if p.Name == "" {
			p.Name = e.plac
			p.Short = firstPart(e.plac)
		}
		for _, id := range e.persons {
			persons[key]["@"+id+"@"] = true
		}
		if e.year != "" {
			years[key][e.year] = true
		}
		p.Events = append(p.Events, e.text)
		if e.hasMap {
			maps[key] = append(maps[key], e.point)
		}
	}
	// features that name a member without a matching PLAC, and side roads that hang on one
	for _, f := range features {
		var hit []string
		for _, id := range f.Personen {
			if c.Has(strings.Trim(id, "@")) {
				hit = append(hit, id)
			}
		}
		if f.Status == "NEBENWEG" {
			for _, id := range f.NebenwegBezug {
				if c.Has(strings.Trim(id, "@")) {
					hit = append(hit, id)
				}
			}
		}
		if len(hit) == 0 {
			continue
		}
		get(f.ID)
		for _, id := range hit {
			persons[f.ID][id] = true
		}
	}

	surnames := map[string]bool{}
	for _, m := range c.Members {
		if s := foldName(t.People[m.ID].Surname); len([]rune(s)) >= 3 {
			surnames[s] = true
		}
	}
	var out []MaterialPlace
	for key, p := range places {
		if f, ok := byID[key]; ok {
			p.Name, p.Today, p.Gebiet, p.Status = f.Name, f.Today, f.Gebiet, f.Status
			p.Lat, p.Lon, p.Source = f.Lat, f.Lon, "orte.geojson"
			p.Short = firstPart(f.Today)
			if p.Short == "" {
				p.Short = firstPart(f.Name)
			}
			for _, e := range f.Ereignisse {
				if f.Status == "NEBENWEG" || mentionsSurname(e, surnames) {
					p.FromOrte = append(p.FromOrte, e)
				}
			}
		} else if pts := maps[key]; len(pts) > 0 {
			pt, _ := mostFrequent(pts)
			p.Lat, p.Lon, p.Source = round6(pt.lat), round6(pt.lon), "MAP"
		}
		for id := range persons[key] {
			p.Persons = append(p.Persons, id)
		}
		sort.Slice(p.Persons, func(i, j int) bool {
			return lessID(strings.Trim(p.Persons[i], "@"), strings.Trim(p.Persons[j], "@"))
		})
		for y := range years[key] {
			p.Years = append(p.Years, y)
		}
		sort.Strings(p.Years)
		switch {
		case len(p.Events) > 0:
			n := min(3, len(p.Events))
			p.Text = strings.Join(p.Events[:n], "; ")
			if len(p.Events) > n {
				p.Text = tx("place.more", "text", p.Text, "n", strconv.Itoa(len(p.Events)-n))
			}
		case len(p.FromOrte) > 0:
			p.Text = p.FromOrte[0]
		default:
			p.Text = p.Name
		}
		if p.Persons == nil {
			p.Persons = []string{}
		}
		if p.Years == nil {
			p.Years = []string{}
		}
		if p.Events == nil {
			p.Events = []string{}
		}
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// words splits text into words of letters and digits, folded for comparison.
func words(s string) []string {
	f := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i := range f {
		f[i] = foldName(f[i])
	}
	return f
}

// mentionsSurname matches a surname as a word, also with an ending a surname takes in
// the language of the run (the German genitive or plural s: "Lindners", "die Neumanns").
func mentionsSurname(text string, surnames map[string]bool) bool {
	n, _ := countSurnames(text, surnames)
	return n > 0
}

// nameLines tell the writer of a story what someone was called, where the tree says more than the
// given names in their order: the call name when it is not the first of them, and the short forms.
func nameLines(p *Person) string {
	var b strings.Builder
	if words := strings.Fields(p.Given); p.CallName != "" && len(words) > 0 && p.CallName != words[0] {
		fmt.Fprintf(&b, "- %s: %s\n", tx("person.call_name"), p.CallName)
	}
	if len(p.ShortForms) > 0 {
		fmt.Fprintf(&b, "- %s: %s\n", tx("person.short_forms"), strings.Join(p.ShortForms, ", "))
	}
	return b.String()
}
