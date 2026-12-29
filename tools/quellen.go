package main

// The duty to name sources (AGENTS.md, principle): everything webtrees shows is
// documented at least once. Every person and every shown claim needs a SOUR; a
// statement from the family (a SOUR with REFN FAMILIENANGABE) counts as a source
// too. This part reads the GEDCOM file line by line and reports what carries no
// SOUR. It changes nothing; the sources are entered by hand.
//
// It also names, as a warning, every link to the parents that is called PROVEN
// and does not cite the record that proves it (knowledge/EVIDENCE.md, section 2):
// the app reads the evidence for a link from the citation under the FAMC.

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// claimTags are the level-1 structures that assert something shown to readers.
// A SOUR on the person (level 1) does not cover them: each needs its own.
var claimTags = map[string]bool{
	"BIRT": true, "CHR": true, "BAPM": true, "DEAT": true, "BURI": true, "CREM": true,
	"MARR": true, "DIV": true, "ENGA": true, "OCCU": true, "RESI": true, "EDUC": true,
	"RELI": true, "EMIG": true, "IMMI": true, "NATU": true, "CENS": true, "EVEN": true,
	"FACT": true, "TITL": true, "PROP": true,
}

// SourceGap is one finding: a person without any SOUR (Tag "INDI") or a claim
// without a SOUR of its own.
type SourceGap struct {
	Xref   string
	Name   string
	Tag    string
	Detail string // value, date and place of the claim
	Line   int
}

// SourceReport holds all findings of CheckSources.
type SourceReport struct {
	Persons []SourceGap // persons without any SOUR
	Facts   []SourceGap // claims without a SOUR of their own
	Counter []SourceGap // counter-evidence persons (WIDERLEGT, HILFSPERSON) without any SOUR
	// Links are links to the parents that are called PROVEN and do not cite the record that
	// proves them (Tag "FAMC"). A warning: they are listed, not counted among the findings.
	Links []SourceGap
	// Years are children whose year of birth does not fit a parent's years (parents.go); Ages are
	// parents of an unusual age, a warning. reportSources fills both from the tree.
	Years []SourceGap
	Ages  []SourceGap
}

// Count is the number of findings; the exit code of -sources depends on it.
func (r *SourceReport) Count() int {
	return len(r.Persons) + len(r.Facts) + len(r.Counter) + len(r.Years)
}

// claim is one level-1 structure with everything below it.
type claim struct {
	tag, value string
	line       int
	sourced    bool
	date, plac string
	typ        string
}

// parentLink is one FAMC of a person with what stands below it.
type parentLink struct {
	family string
	line   int
	proven bool // 2 STAT PROVEN
	cited  bool // a 2 SOUR that points to a source record: a note alone is no citation
	rated  bool // one of those citations carries its 3 QUAY
}

type srcRecord struct {
	xref, kind string // kind: INDI or FAM
	line       int
	name       string
	husb, wife string
	counter    bool // REFN WIDERLEGT or NOTE HILFSPERSON
	anySour    bool
	claims     []*claim
	links      []*parentLink
}

// CheckSources reads a GEDCOM file and lists persons and claims without a SOUR.
func CheckSources(r io.Reader) (*SourceReport, error) {
	var recs []*srcRecord
	var cur *srcRecord
	var blk *claim
	var link *parentLink // the FAMC the lines below level 1 belong to
	inCite := false      // the lines at level 3 belong to a citation of that FAMC
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	n := 0
	for sc.Scan() {
		n++
		l, ok := parseLine(sc.Text())
		if !ok {
			continue
		}
		if l.level == 0 {
			cur, blk, link = nil, nil, nil
			if l.tag == "INDI" || l.tag == "FAM" {
				cur = &srcRecord{xref: l.xref, kind: l.tag, line: n}
				recs = append(recs, cur)
			}
			continue
		}
		if cur == nil {
			continue
		}
		if l.tag == "SOUR" {
			cur.anySour = true
			if blk != nil && l.level > 1 {
				blk.sourced = true
			}
		}
		if link != nil && l.level == 2 {
			inCite = l.tag == "SOUR" && l.xref != ""
			switch {
			case inCite:
				link.cited = true
			case l.tag == "STAT":
				link.proven = strings.EqualFold(strings.TrimSpace(l.value), "PROVEN")
			}
		} else if link != nil && l.level == 3 && inCite && l.tag == "QUAY" {
			link.rated = true
		}
		if l.level == 1 {
			blk, link = nil, nil
			if l.tag == "FAMC" && cur.kind == "INDI" {
				link = &parentLink{family: l.xref, line: n}
				cur.links = append(cur.links, link)
			}
			switch l.tag {
			case "NAME":
				if cur.name == "" {
					cur.name = cleanName(l.value)
				}
			case "HUSB":
				cur.husb = l.xref
			case "WIFE":
				cur.wife = l.xref
			case "REFN":
				if l.value == disprovenCandidate {
					cur.counter = true
				}
			case "NOTE":
				if holdsWord(l.value, "mark.helper", "") {
					cur.counter = true
				}
			}
			if claimTags[l.tag] {
				blk = &claim{tag: l.tag, value: l.value, line: n}
				cur.claims = append(cur.claims, blk)
			}
			continue
		}
		if blk != nil && l.level == 2 {
			switch l.tag {
			case "DATE":
				blk.date = l.value
			case "PLAC":
				blk.plac = l.value
			case "TYPE":
				blk.typ = l.value
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	names := map[string]string{}
	for _, rec := range recs {
		if rec.kind == "INDI" {
			names[rec.xref] = rec.name
		}
	}
	parents := map[string]string{}
	for _, rec := range recs {
		if rec.kind == "FAM" {
			parents[rec.xref] = familyName(names[rec.husb], names[rec.wife])
		}
	}
	rep := &SourceReport{}
	for _, rec := range recs {
		name := rec.name
		if rec.kind == "FAM" {
			name = familyName(names[rec.husb], names[rec.wife])
		}
		for _, k := range rec.links {
			if !k.proven || k.cited && k.rated {
				continue
			}
			what := "no SOUR"
			if k.cited {
				what = "SOUR without a QUAY"
			}
			family := k.family
			if p := parents[k.family]; p != "" {
				family += " (" + p + ")"
			}
			rep.Links = append(rep.Links, SourceGap{Xref: rec.xref, Name: name, Tag: "FAMC", Detail: family + ": " + what, Line: k.line})
		}
		if rec.kind == "INDI" && !rec.anySour {
			gap := SourceGap{Xref: rec.xref, Name: name, Tag: "INDI", Line: rec.line}
			if rec.counter {
				rep.Counter = append(rep.Counter, gap)
			} else {
				rep.Persons = append(rep.Persons, gap)
			}
		}
		if rec.counter {
			continue // counter-evidence: its sources are checked by knowledge/EVIDENCE.md 4a
		}
		for _, b := range rec.claims {
			if !b.sourced {
				rep.Facts = append(rep.Facts, SourceGap{Xref: rec.xref, Name: name, Tag: b.tag, Detail: b.detail(), Line: b.line})
			}
		}
	}
	sortGaps(rep.Persons)
	sortGaps(rep.Facts)
	sortGaps(rep.Counter)
	sortGaps(rep.Links)
	return rep, nil
}

// detail is what a reader would see of the claim: value, type, date, place.
func (b *claim) detail() string {
	var parts []string
	for _, p := range []string{b.value, b.typ, b.date, b.plac} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, ", ")
}

func cleanName(v string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(v, "/", " ")), " ")
}

func familyName(husb, wife string) string {
	var parts []string
	for _, n := range []string{husb, wife} {
		if n != "" {
			parts = append(parts, n)
		}
	}
	return strings.Join(parts, " + ")
}

func sortGaps(g []SourceGap) {
	sort.SliceStable(g, func(i, j int) bool {
		if g[i].Xref != g[j].Xref {
			return xrefLess(g[i].Xref, g[j].Xref)
		}
		return g[i].Line < g[j].Line
	})
}

// xrefLess orders cross-references naturally: F9 before I1, I2 before I10.
func xrefLess(a, b string) bool {
	pa, na := splitXref(a)
	pb, nb := splitXref(b)
	if pa != pb {
		return pa < pb
	}
	if na != nb {
		return na < nb
	}
	return a < b
}

func splitXref(x string) (string, int) {
	i := strings.IndexFunc(x, unicode.IsDigit)
	if i < 0 {
		return x, 0
	}
	n, _ := strconv.Atoi(x[i:])
	return x[:i], n
}

// Text is the report: one line per finding, the same findings grouped by
// person for whoever works them off, then the totals. It is valid Markdown.
func (r *SourceReport) Text() string {
	var b strings.Builder
	line := func(g SourceGap) string {
		s := fmt.Sprintf("- %s %s | %s", g.Xref, g.Name, g.Tag)
		if g.Detail != "" {
			s += " | " + g.Detail
		}
		if g.Line == 0 {
			return s // a finding about two records has no line of its own
		}
		return s + fmt.Sprintf(" | line %d", g.Line)
	}
	section := func(title string, gaps []SourceGap) {
		fmt.Fprintf(&b, "## %s\n\n", title)
		if len(gaps) == 0 {
			b.WriteString("none\n\n")
			return
		}
		for _, g := range gaps {
			b.WriteString(line(g) + "\n")
		}
		b.WriteString("\n")
	}
	found := append(append([]SourceGap{}, r.Persons...), r.Facts...)
	sortGaps(found)
	section("Findings (a person without any SOUR: INDI; otherwise a claim without a SOUR of its own)", found)
	section("Counter-evidence persons without a SOUR (WIDERLEGT, HILFSPERSON)", r.Counter)
	section("Proven links to the parents without a citation (warning: knowledge/EVIDENCE.md, section 2)", r.Links)
	section("Parents and children whose years do not fit (knowledge/EVIDENCE.md, section 2)", r.Years)
	section("Parents of an unusual age (warning: read the records again)", r.Ages)

	b.WriteString("## By person\n\n")
	all := append(append(append([]SourceGap{}, r.Persons...), r.Facts...), r.Counter...)
	sortGaps(all)
	affected := 0
	for i := 0; i < len(all); {
		j := i
		for j < len(all) && all[j].Xref == all[i].Xref {
			j++
		}
		affected++
		fmt.Fprintf(&b, "### %s %s\n\n", all[i].Xref, all[i].Name)
		for _, g := range all[i:j] {
			what := g.Tag
			if g.Tag == "INDI" {
				what = "person without any SOUR"
			}
			if g.Detail != "" {
				what += ": " + g.Detail
			}
			fmt.Fprintf(&b, "- %s (line %d)\n", what, g.Line)
		}
		b.WriteString("\n")
		i = j
	}
	if affected == 0 {
		b.WriteString("none\n\n")
	}

	people := map[string]bool{}
	for _, g := range r.Persons {
		people[g.Xref] = true
	}
	famFacts := 0
	for _, g := range r.Facts {
		if strings.HasPrefix(g.Xref, "F") {
			famFacts++
		}
	}
	b.WriteString("## Totals\n\n")
	fmt.Fprintf(&b, "- Persons without a SOUR: %d\n", len(r.Persons))
	fmt.Fprintf(&b, "- Claims without a SOUR: %d (persons %d, families %d)\n", len(r.Facts), len(r.Facts)-famFacts, famFacts)
	fmt.Fprintf(&b, "- Counter-evidence persons without a SOUR: %d\n", len(r.Counter))
	fmt.Fprintf(&b, "- Proven links to the parents without a citation (warning): %d\n", len(r.Links))
	fmt.Fprintf(&b, "- Parents and children whose years do not fit: %d\n", len(r.Years))
	fmt.Fprintf(&b, "- Parents of an unusual age (warning): %d\n", len(r.Ages))
	fmt.Fprintf(&b, "- Findings in total: %d in %d records\n", r.Count(), affected)
	return b.String()
}

// reportSources checks the file, writes the report to w and returns the number
// of findings. The caller decides about the exit code (-warn).
func reportSources(path string, w io.Writer) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	rep, err := CheckSources(f)
	if err != nil {
		return 0, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	tree, err := Parse(f)
	if err != nil {
		return 0, err
	}
	rep.Years, rep.Ages = CheckParentYears(tree)
	if _, err := io.WriteString(w, rep.Text()); err != nil {
		return 0, err
	}
	return rep.Count(), nil
}
