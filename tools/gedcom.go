package main

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

// Event is a dated, placed fact such as a birth or a death.
type Event struct {
	Date  string
	Place string
}

type Person struct {
	ID      string
	Given   string
	Surname string
	// CallName is the given name someone was called by, where the tree says so: a star after it in
	// 1 NAME ("Johann Friedrich* Wilhelm", as webtrees marks and underlines it) or 2 _RUFNAME.
	// ShortForms are the forms of it a family used (2 NICK: Fritz, Lola). knowledge/NAMES.md.
	CallName   string
	ShortForms []string
	// OtherGiven are the given names of the further name records (another spelling, the Latin form of a
	// register, the name after a change): someone may be named by any of them.
	OtherGiven []string
	// OtherSurnames are the surnames of those further name records, each as written (a compound one whole).
	OtherSurnames []string
	AlsoKnown     []string
	Sex           string
	Birth         Event
	Death         Event
	Dead          bool
	Occupation    string
	Notes         []string

	// ParentLinks are all FAMC edges as written, disproven ones included as
	// counter-evidence. FamC and ParentStatus name the one link that counts for
	// descent and kinship, see resolveParents.
	ParentLinks  []ParentLink
	FamC         string // family this person is a child in, empty if none counts
	ParentStatus string // GEDCOM child linkage status of FamC: PROVEN, CHALLENGED or empty
	FamS         []string

	// Disproven marks a rejected candidate (REFN WIDERLEGT, knowledge/EVIDENCE.md 4a). Such a
	// person stays in the file as counter-evidence, but is nobody's relative.
	Disproven bool

	// Helper marks a person who only exists as the anchor of counter-evidence
	// (NOTE HILFSPERSON …, knowledge/EVIDENCE.md 4a), such as a famous namesake. A story
	// never tells them as family.
	Helper bool
}

func (p *Person) Name() string {
	n := strings.TrimSpace(p.Given + " " + p.Surname)
	if n == "" {
		return tx("unnamed")
	}
	return n
}

// ParentLink is one FAMC edge with its GEDCOM child linkage status.
type ParentLink struct {
	Family string
	Status string
}

// parentRank orders the links a person can have to parents: PROVEN before an
// unassessed link before CHALLENGED. A disproven link is counter-evidence and
// never makes anyone a parent, so it has no rank at all.
func parentRank(status string) (int, bool) {
	switch strings.ToUpper(status) {
	case "DISPROVEN":
		return 0, false
	case "PROVEN":
		return 3, true
	case "CHALLENGED":
		return 1, true
	default:
		return 2, true
	}
}

// resolveParents picks the family that counts as this person's parents. The
// order of the FAMC lines only breaks ties between equally assessed links.
func (p *Person) resolveParents() {
	p.FamC, p.ParentStatus = "", ""
	best := -1
	for _, l := range p.ParentLinks {
		if r, ok := parentRank(l.Status); ok && r > best {
			best = r
			p.FamC, p.ParentStatus = l.Family, l.Status
		}
	}
}

type Family struct {
	ID       string
	Husband  string
	Wife     string
	Children []string
	Marriage Event
}

type Tree struct {
	People   map[string]*Person
	Families map[string]*Family
	Sources  map[string]string
}

type line struct {
	level int
	tag   string
	xref  string
	value string
}

func parseLine(s string) (line, bool) {
	s = strings.TrimRight(s, "\r\n")
	if strings.TrimSpace(s) == "" {
		return line{}, false
	}
	parts := strings.SplitN(strings.TrimLeft(s, " "), " ", 2)
	lvl, err := strconv.Atoi(parts[0])
	if err != nil || len(parts) < 2 {
		return line{}, false
	}
	rest := parts[1]
	var l = line{level: lvl}
	if strings.HasPrefix(rest, "@") {
		if i := strings.Index(rest[1:], "@"); i >= 0 {
			l.xref = rest[1 : i+1]
			rest = strings.TrimSpace(rest[i+2:])
		}
	}
	kv := strings.SplitN(rest, " ", 2)
	l.tag = kv[0]
	if len(kv) > 1 {
		l.value = strings.TrimSpace(kv[1])
	}
	// A pointer such as "1 FAMC @F1@" carries its target in the value, not as a
	// leading cross-reference identifier - that form is only used by records.
	// A valid pointer is exactly one @X…@ id with no space inside it. A malformed
	// pointer such as "@O1004 1006@" (two ids in one field) is not a cross-reference.
	if l.xref == "" && strings.HasPrefix(l.value, "@") && len(l.value) > 2 {
		if end := strings.Index(l.value[1:], "@"); end > 0 && !strings.ContainsRune(l.value[1:end+1], ' ') {
			l.xref = l.value[1 : end+1]
		}
	}
	return l, l.tag != ""
}

// The TYPE under an event or occupation that turns it into counter-evidence
// (knowledge/EVIDENCE.md 4a) and the word a helper person's note begins with are format words
// (words.go: "type.refuted", "mark.helper"), read in every language. disprovenCandidate is the
// REFN value of a rejected candidate: an identifier, the same in every language.
const disprovenCandidate = "WIDERLEGT"

// refutedType tells the TYPE of a refuted statement.
func refutedType(value string) bool { return isWord("type.refuted", value) }

// fact is an event or occupation while its block is being read. It only reaches
// the person or family once the block is complete, because a "2 TYPE Widerlegte
// Angabe" anywhere inside it makes it counter-evidence - and counter-evidence
// must never fill in what the valid fact leaves open.
type fact struct {
	event     Event
	disproven bool
	apply     func(Event)
}

func (f *fact) read(l line) {
	if l.tag == "TYPE" && refutedType(l.value) {
		f.disproven = true
		return
	}
	fillEvent(&f.event, l)
}

func (f *fact) commit() {
	if f != nil && !f.disproven {
		f.apply(f.event)
	}
}

// Parse reads a GEDCOM file. It understands the subset this project writes.
func Parse(r io.Reader) (*Tree, error) {
	t := &Tree{
		People:   map[string]*Person{},
		Families: map[string]*Family{},
		Sources:  map[string]string{},
	}

	var (
		curPerson *Person
		curFamily *Family
		curSource string
		curFact   *fact
		// context inside a person: which level-1 tag are we under
		ctx     string
		nameSet bool
		// the NAME read last is the first one: the name the tree goes by
		primaryName bool
	)

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		l, ok := parseLine(sc.Text())
		if !ok {
			continue
		}

		if l.level <= 1 {
			curFact.commit()
			curFact = nil
		}

		if l.level == 0 {
			curPerson, curFamily, curSource, ctx, nameSet, primaryName = nil, nil, "", "", false, false
			switch l.tag {
			case "INDI":
				curPerson = &Person{ID: l.xref}
				t.People[l.xref] = curPerson
			case "FAM":
				curFamily = &Family{ID: l.xref}
				t.Families[l.xref] = curFamily
			case "SOUR":
				curSource = l.xref
			}
			continue
		}

		if l.level == 2 && curFact != nil {
			curFact.read(l)
		}

		switch {
		case curSource != "":
			if l.level == 1 && l.tag == "TITL" {
				t.Sources[curSource] = l.value
			}

		case curFamily != nil:
			if l.level == 1 {
				f := curFamily
				switch l.tag {
				case "HUSB":
					f.Husband = l.xref
				case "WIFE":
					f.Wife = l.xref
				case "CHIL":
					f.Children = append(f.Children, l.xref)
				case "MARR":
					curFact = &fact{apply: func(e Event) { mergeEvent(&f.Marriage, e) }}
				}
			}

		case curPerson != nil:
			if l.level == 1 {
				ctx = l.tag
				p := curPerson
				switch l.tag {
				case "NAME":
					given, sur := splitName(l.value)
					given, call := unstar(given)
					primaryName = !nameSet
					if !nameSet {
						p.Given, p.Surname, p.CallName = given, sur, call
						nameSet = true
					} else {
						p.AlsoKnown = append(p.AlsoKnown, strings.TrimSpace(given+" "+sur))
						p.OtherGiven = append(p.OtherGiven, strings.Fields(given)...)
						if sur != "" {
							p.OtherSurnames = append(p.OtherSurnames, sur)
						}
					}
				case "SEX":
					p.Sex = l.value
				case "BIRT":
					curFact = &fact{apply: func(e Event) { mergeEvent(&p.Birth, e) }}
				case "DEAT":
					curFact = &fact{apply: func(e Event) {
						p.Dead = true
						mergeEvent(&p.Death, e)
					}}
				case "OCCU":
					occ := l.value
					curFact = &fact{apply: func(Event) {
						if p.Occupation == "" {
							p.Occupation = occ
						} else {
							p.Occupation += "; " + occ
						}
					}}
				case "NOTE":
					p.Notes = append(p.Notes, l.value)
					if beginsWithWord(l.value, "mark.helper") {
						p.Helper = true
					}
				case "REFN":
					if strings.EqualFold(l.value, disprovenCandidate) {
						p.Disproven = true
					}
				case "FAMC":
					p.ParentLinks = append(p.ParentLinks, ParentLink{Family: l.xref})
				case "FAMS":
					p.FamS = append(p.FamS, l.xref)
				}
				continue
			}
			// what the name the tree goes by says about how someone was called
			if l.level == 2 && ctx == "NAME" && primaryName && l.value != "" {
				switch l.tag {
				case "_RUFNAME":
					if curPerson.CallName == "" {
						curPerson.CallName = l.value
					}
				case "NICK":
					curPerson.ShortForms = append(curPerson.ShortForms, l.value)
				}
			}
			if l.level >= 2 && ctx == "FAMC" && l.tag == "STAT" && len(curPerson.ParentLinks) > 0 {
				curPerson.ParentLinks[len(curPerson.ParentLinks)-1].Status = strings.ToUpper(l.value)
			}
		}
	}
	curFact.commit()

	for _, p := range t.People {
		p.resolveParents()
	}
	return t, sc.Err()
}

// fillEvent takes the first date and place of one event block.
func fillEvent(e *Event, l line) {
	switch l.tag {
	case "DATE":
		if e.Date == "" {
			e.Date = l.value
		}
	case "PLAC":
		if e.Place == "" {
			e.Place = l.value
		}
	}
}

// mergeEvent adds a further valid event of the same kind, which may only fill
// what the earlier ones left open.
func mergeEvent(dst *Event, src Event) {
	if dst.Date == "" {
		dst.Date = src.Date
	}
	if dst.Place == "" {
		dst.Place = src.Place
	}
}

// unstar takes the mark of the call name out of the given names: "Johann Friedrich* Wilhelm" is
// "Johann Friedrich Wilhelm", called Friedrich.
func unstar(given string) (clean, call string) {
	words := strings.Fields(given)
	for i, w := range words {
		if strings.HasSuffix(w, "*") {
			words[i] = strings.TrimSuffix(w, "*")
			if call == "" {
				call = words[i]
			}
		}
	}
	return strings.Join(words, " "), call
}

// Called is the given name a story would call someone by: the call name, without one the first.
func (p *Person) Called() string {
	if p.CallName != "" {
		return p.CallName
	}
	if words := strings.Fields(p.Given); len(words) > 0 {
		return words[0]
	}
	return ""
}

// givenNames are every given name and short form someone may be named by in a text, each once:
// those of the name the tree goes by, then the short forms, then those of the further name records.
func (p *Person) givenNames() []string {
	var out []string
	names := append(strings.Fields(p.Given), p.CallName)
	for _, n := range append(append(names, p.ShortForms...), p.OtherGiven...) {
		if n != "" && !contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

func splitName(v string) (given, surname string) {
	i := strings.Index(v, "/")
	if i < 0 {
		return strings.TrimSpace(v), ""
	}
	given = strings.TrimSpace(v[:i])
	rest := v[i+1:]
	if j := strings.Index(rest, "/"); j >= 0 {
		surname = strings.TrimSpace(rest[:j])
	} else {
		surname = strings.TrimSpace(rest)
	}
	return given, surname
}

// fmtDate shows a GEDCOM date for readers: the estimate and frame words in the
// language of the run (German "ca.", "vor"), the rest as written. The model keeps the
// raw text.
func fmtDate(d string) string {
	d = strings.TrimSpace(d)
	word, rest, _ := strings.Cut(d, " ")
	switch word {
	case "ABT", "EST":
		return tx("date.about", "date", rest)
	case "CAL":
		return tx("date.calculated", "date", rest)
	case "BEF":
		return tx("date.before", "date", rest)
	case "AFT":
		return tx("date.after", "date", rest)
	case "FROM":
		if a, b, ok := strings.Cut(rest, " TO "); ok {
			return tx("date.from_to", "from", a, "to", b)
		}
		return tx("date.from", "date", rest)
	case "TO":
		return tx("date.to", "date", rest)
	case "BET":
		if a, b, ok := strings.Cut(rest, " AND "); ok {
			return tx("date.between", "from", a, "to", b)
		}
	}
	return d
}

// Living statuses: a statement for the narrative, never a filter. The server and
// the stories stay inside the family, so everyone is shown with all their data.
// livingWord says them in the language of the run.
const (
	LivingYes     = "yes"
	LivingNo      = "no"
	LivingUnknown = "unknown"

	livingAfter = 1920 // born after this year and no death event: living
)

// livingWord is a living status for readers (German "lebend", "nicht lebend", "unbekannt").
func livingWord(status string) string { return tx("living." + status) }

// Living is LivingYes (no death event and born after 1920), LivingNo (a death
// event, or born in 1920 or earlier) or LivingUnknown (no death event, no birth year).
func (p *Person) Living() string {
	if p.Dead {
		return LivingNo
	}
	year, err := strconv.Atoi(yearOf(p.Birth.Date))
	switch {
	case err != nil:
		return LivingUnknown
	case year > livingAfter:
		return LivingYes
	}
	return LivingNo
}
