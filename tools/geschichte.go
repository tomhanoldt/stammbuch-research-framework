package main

// Stories (stories/<schluessel>.md): what webtrees tells of the family
// (knowledge/STORIES.md). A story is Markdown with a head that names its
// anchors in the tree - people with their role, edges, lines, places, a time
// span, chains and sources, pictures. The tree stays the source of the facts;
// the check below holds every story to it:
//
//	head       fields, values and every anchor exist; no counter-evidence outside legends
//	years      every year of the text hangs on an anchor
//	names      every surname of the tree in the text belongs to an anchored person
//	words      no research words, no address of the reader (the language pack, STORY-PROMPT.md)
//	length     words against the kind of story, at most five pictures
//	basis      "belegt" rests on more than the family's word; memories say so per paragraph
//	pictures   every picture exists and every linked one is in the head
//	staleness  the anchored records changed since stand.ged: status veraltet
//
// For webtrees the stories become build/geschichten/ (geschichten.json, one
// HTML file per text, the pictures) and shared notes REFN G:<schluessel>.

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	kindError   = "ERROR"
	kindWarning = "WARNING"
	kindStale   = "STALE"

	// (the tree and the chains as an earlier commit had them are read under the name they had then: showEither)
	gedPath       = "tree/family.ged"
	chainsPath    = "PROOF-CHAINS.md"
	maxStoryWords = 1500
	maxPictures   = 5 // pictures per story (STORY-PROMPT.md: mostly two to four)
)

// storyPictureExt are the pictures a page shows inline (the app shows a PDF only as a link).
var storyPictureExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}

// The family's own word is a source of its own kind (knowledge/EVIDENCE.md §4c): QUAY 1, never a document.
// A SOUR record says so with 1 REFN FAMILIENANGABE (what relatives tell) or 1 REFN EIGENE-ANGABE
// (what the person who runs the research remembers: once a document settles it, the memory goes,
// it is not kept as a legend), or with a title "Mündliche Auskunft …".
const (
	familySourceRefn = "FAMILIENANGABE"
	ownSourceRefn    = "EIGENE-ANGABE"
)

var (
	storyArts    = []string{"szene", "leben", "muster", "ort", "zeit", "raetsel", "legende"}
	storyReasons = []string{"WENDE", "UNERWARTET", "MENSCH", "WELT", "MUSTER", "ANSCHLUSS"}
	storyBases   = []string{"belegt", "erschlossen", "erinnert", "ueberliefert", "gemischt"}
	storyRoles   = []string{"haupt", "neben", "genannt"}
	storyStates  = []string{"entwurf", "fertig", "veraltet"}
	// The length of a story follows its material (STORY-PROMPT.md, LENGTH): the check has no number for
	// it below maxStoryWords, where it is two stories and an error. A picture of a time explains one thing:
	// above this the check warns.
	storyMaxWords = map[string]int{"zeit": 350}
	storyKeys     = []string{"schluessel", "titel", "untertitel", "art", "warum", "grundlage", "erinnert_von", "herkunft", "personen", "kanten", "linien", "orte", "zeit", "epochen", "quellen", "belege", "zeitbilder", "bilder", "verwandt", "gewicht", "kurz", "stand", "status"}
	storyRequired = []string{"schluessel", "titel", "untertitel", "art", "warum", "grundlage", "personen", "zeit", "gewicht", "kurz", "stand", "status"}
	storyKeyRe    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	storyDateRe   = regexp.MustCompile(`^\d{4}(-\d{2}(-\d{2})?)?$`)
	personIDRe    = regexp.MustCompile(`^@(I\d+)@$`)
	edgeRe        = regexp.MustCompile(`^@(I\d+)@([>=])@(I\d+)@$`)
	familyIDRe    = regexp.MustCompile(`^@(F\d+)@$`)
	sourceIDRe    = regexp.MustCompile(`^@(S\d+)@$`)
	chainIDRe     = regexp.MustCompile(`^K\d+$`)
	yearRe        = regexp.MustCompile(`\b(1[0-9]{3}|20[0-9]{2})\b`)
	capitalWordRe = regexp.MustCompile(`\p{Lu}\p{L}+`)
	imageLinkRe   = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	imageParaRe   = regexp.MustCompile(`^!\[([^\]]*)\]\(([^)\s]+)\)$`)
	anyLinkRe     = regexp.MustCompile(`!?\[([^\]]*)\]\(([^)\s]*)\)`) // a picture or a link: [text](target)
)

// Finding is one message of the check. Stale findings make a story veraltet,
// errors stop the import.
type Finding struct {
	File string
	Line int
	Kind string
	Text string
}

func (f Finding) String() string {
	loc := f.File
	if f.Line > 0 {
		loc += ":" + strconv.Itoa(f.Line)
	}
	return f.Kind + " " + loc + ": " + f.Text
}

type StoryPerson struct {
	ID    string // I21, without at signs
	Rolle string
}

type StoryPlace struct {
	Ort  string
	Jahr int // 0: none
	Text string
}

type StoryPicture struct {
	Datei string // below scratchpad/facsimiles
	Text  string
}

// GeneralSource is a book or a page for the general history a time picture
// tells (art zeit), never for the family.
type GeneralSource struct {
	Titel string `json:"titel"`
	URL   string `json:"url"`
}

// Story is one file of stories/.
type Story struct {
	File          string
	Schluessel    string
	Titel         string
	Untertitel    string
	Art           string
	Warum         []string
	Grundlage     string
	ErinnertVon   []string // S2, without at signs
	Herkunft      string
	Personen      []StoryPerson
	Kanten        []string // I21>I16, I21=I22
	Linien        []string // surnames, or @F12@
	Orte          []StoryPlace
	Von, Bis      string
	Epochen       []string
	Quellen       []GeneralSource // general history: titel and url
	Belege        []string        // K86, S7
	Zeitbilder    []string        // headings of TIME-PICTURES.md
	Bilder        []StoryPicture
	Verwandt      []string // schluessel of related stories the text does not link
	Gewicht       int
	Kurz          string
	StandGed      string
	StandGeprueft string
	Status        string
	Body          string
	BodyLine      int

	Stale bool // set by the check: anchored records changed since StandGed

	Translations []*Translation // set by LoadStories: the story in other languages (uebersetzung.go)
	TextLang     string         // set by forReader: the language of the words when they are a translation's ("": as written)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (s *Story) isLegend() bool { return s.Art == "raetsel" || s.Art == "legende" }

func (s *Story) remembered() bool {
	return s.Grundlage == "erinnert" || s.Grundlage == "ueberliefert" || s.Grundlage == "gemischt"
}

// IDs of the people with one of the roles, in head order.
func (s *Story) people(roles ...string) []string {
	var out []string
	for _, p := range s.Personen {
		if contains(roles, p.Rolle) {
			out = append(out, p.ID)
		}
	}
	return out
}

func yearOfDate(d string) int {
	n, _ := strconv.Atoi(d[:min(4, len(d))])
	return n
}

// --- reading a story ---

type headDecoder struct {
	file string
	fs   []Finding
}

func (d *headDecoder) bad(line int, format string, a ...any) {
	d.fs = append(d.fs, Finding{File: d.file, Line: line, Kind: kindError, Text: fmt.Sprintf(format, a...)})
}

func (d *headDecoder) scalar(n *yNode, what string) string {
	if n == nil {
		return ""
	}
	if n.Kind != yScalar {
		d.bad(n.Line, "%s: expected a single value", what)
		return ""
	}
	return n.Str
}

func (d *headDecoder) list(n *yNode, what string) []*yNode {
	if n == nil {
		return nil
	}
	if n.Kind != yList {
		d.bad(n.Line, "%s: expected a list", what)
		return nil
	}
	return n.List
}

func (d *headDecoder) scalars(n *yNode, what string) []string {
	var out []string
	for _, x := range d.list(n, what) {
		out = append(out, d.scalar(x, what))
	}
	return out
}

func (d *headDecoder) mapOf(n *yNode, what string, keys ...string) map[string]*yNode {
	if n == nil {
		return map[string]*yNode{}
	}
	if n.Kind != yMap {
		d.bad(n.Line, "%s: expected \"key: value\"", what)
		return map[string]*yNode{}
	}
	for _, k := range n.Keys {
		if !contains(keys, k) {
			d.bad(n.Line, "%s: unknown field %s (allowed: %s)", what, k, strings.Join(keys, ", "))
		}
	}
	return n.Map
}

func (d *headDecoder) oneOf(n *yNode, what, v string, allowed []string) {
	if v != "" && !contains(allowed, v) {
		d.bad(n.Line, "%s %s: allowed %s", what, v, strings.Join(allowed, ", "))
	}
}

// ParseStory reads one story file. The story is nil only when the head cannot
// be read at all.
func ParseStory(file, src string) (*Story, []Finding) {
	d := &headDecoder{file: file}
	head, body, bodyLine, err := parseFrontmatter(src)
	if err != nil {
		d.bad(0, "%v", err)
		return nil, d.fs
	}
	s := &Story{File: file, Body: body, BodyLine: bodyLine}
	m := head.Map
	line := func(key string) int {
		if n := m[key]; n != nil {
			return n.Line
		}
		return 2
	}
	for _, k := range head.Keys {
		if !contains(storyKeys, k) {
			d.bad(m[k].Line, "unknown field %s", k)
		}
	}
	for _, k := range storyRequired {
		if n := m[k]; n == nil || (n.Kind == yScalar && n.Str == "") || (n.Kind == yList && len(n.List) == 0) {
			d.bad(line(k), "%s is missing", k)
		}
	}

	s.Schluessel = d.scalar(m["schluessel"], "schluessel")
	if s.Schluessel != "" {
		if !storyKeyRe.MatchString(s.Schluessel) {
			d.bad(line("schluessel"), "schluessel %s: only a-z, 0-9 and hyphens", s.Schluessel)
		}
		if want := strings.TrimSuffix(filepath.Base(file), ".md"); s.Schluessel != want {
			d.bad(line("schluessel"), "schluessel %s does not match the file name %s", s.Schluessel, filepath.Base(file))
		}
	}
	s.Titel = d.scalar(m["titel"], "titel")
	s.Untertitel = d.scalar(m["untertitel"], "untertitel")
	s.Art = d.scalar(m["art"], "art")
	d.oneOf(m["art"], "art", s.Art, storyArts)
	s.Warum = d.scalars(m["warum"], "warum")
	for _, w := range s.Warum {
		d.oneOf(m["warum"], "warum", w, storyReasons)
	}
	s.Grundlage = d.scalar(m["grundlage"], "grundlage")
	d.oneOf(m["grundlage"], "grundlage", s.Grundlage, storyBases)
	for _, e := range d.scalars(m["erinnert_von"], "erinnert_von") {
		if mm := sourceIDRe.FindStringSubmatch(e); mm != nil {
			s.ErinnertVon = append(s.ErinnertVon, mm[1])
		} else {
			d.bad(line("erinnert_von"), "erinnert_von %q: expected a source like \"@S2@\"", e)
		}
	}
	s.Herkunft = d.scalar(m["herkunft"], "herkunft")

	for _, n := range d.list(m["personen"], "personen") {
		pm := d.mapOf(n, "personen", "id", "rolle")
		id, rolle := d.scalar(pm["id"], "personen.id"), d.scalar(pm["rolle"], "personen.rolle")
		mm := personIDRe.FindStringSubmatch(id)
		if mm == nil {
			d.bad(n.Line, "personen: id %q, expected \"@I12@\"", id)
			continue
		}
		if rolle == "" {
			d.bad(n.Line, "personen: rolle is missing for %s", id)
		}
		d.oneOf(n, "rolle", rolle, storyRoles)
		s.Personen = append(s.Personen, StoryPerson{ID: mm[1], Rolle: rolle})
	}
	if len(s.Personen) > 0 && len(s.people("haupt")) == 0 && s.Art != "zeit" {
		d.bad(line("personen"), "personen: none with rolle haupt")
	}
	for _, k := range d.scalars(m["kanten"], "kanten") {
		mm := edgeRe.FindStringSubmatch(k)
		if mm == nil {
			d.bad(line("kanten"), "edge %q: expected \"@I1@>@I2@\" (parent and child) or \"@I1@=@I2@\" (couple)", k)
			continue
		}
		s.Kanten = append(s.Kanten, mm[1]+mm[2]+mm[3])
	}
	s.Linien = d.scalars(m["linien"], "linien")
	for _, n := range d.list(m["orte"], "orte") {
		om := d.mapOf(n, "orte", "ort", "jahr", "text")
		p := StoryPlace{Ort: d.scalar(om["ort"], "orte.ort"), Text: d.scalar(om["text"], "orte.text")}
		if p.Ort == "" {
			d.bad(n.Line, "orte: ort is missing")
		}
		if j := d.scalar(om["jahr"], "orte.jahr"); j != "" {
			y, err := strconv.Atoi(j)
			if err != nil || len(j) != 4 {
				d.bad(n.Line, "orte: jahr %q, expected a year", j)
			}
			p.Jahr = y
		}
		s.Orte = append(s.Orte, p)
	}
	if n := m["zeit"]; n != nil {
		zm := d.mapOf(n, "zeit", "von", "bis")
		s.Von, s.Bis = d.scalar(zm["von"], "zeit.von"), d.scalar(zm["bis"], "zeit.bis")
		if s.Von == "" {
			d.bad(n.Line, "zeit.von is missing")
		}
		for k, v := range map[string]string{"von": s.Von, "bis": s.Bis} {
			if v != "" && !storyDateRe.MatchString(v) {
				d.bad(n.Line, "zeit.%s %q: expected YYYY, YYYY-MM or YYYY-MM-DD", k, v)
			}
		}
		if s.Bis == "" {
			s.Bis = s.Von
		}
		if storyDateRe.MatchString(s.Von) && storyDateRe.MatchString(s.Bis) && s.Bis < s.Von {
			d.bad(n.Line, "zeit: bis %s is before von %s", s.Bis, s.Von)
		}
	}
	s.Epochen = d.scalars(m["epochen"], "epochen")
	s.Quellen = d.sources(m["quellen"])
	for _, b := range d.scalars(m["belege"], "belege") {
		switch {
		case chainIDRe.MatchString(b):
			s.Belege = append(s.Belege, b)
		case sourceIDRe.MatchString(b):
			s.Belege = append(s.Belege, strings.Trim(b, "@"))
		default:
			d.bad(line("belege"), "belege %q: expected a chain K12 or a source \"@S7@\"", b)
		}
	}
	s.Zeitbilder = d.scalars(m["zeitbilder"], "zeitbilder")
	for _, n := range d.list(m["bilder"], "bilder") {
		bm := d.mapOf(n, "bilder", "datei", "text")
		p := StoryPicture{Datei: d.scalar(bm["datei"], "bilder.datei"), Text: d.scalar(bm["text"], "bilder.text")}
		if p.Datei == "" || p.Text == "" {
			d.bad(n.Line, "bilder: every picture needs datei and text")
		}
		s.Bilder = append(s.Bilder, p)
	}
	for _, k := range d.scalars(m["verwandt"], "verwandt") {
		if !storyKeyRe.MatchString(k) {
			d.bad(line("verwandt"), "verwandt %q: expected the schluessel of a story (a-z, 0-9, hyphens)", k)
			continue
		}
		s.Verwandt = append(s.Verwandt, k)
	}
	if g := d.scalar(m["gewicht"], "gewicht"); g != "" {
		n, err := strconv.Atoi(g)
		if err != nil || n < 1 || n > 3 {
			d.bad(line("gewicht"), "gewicht %s: allowed 1, 2, 3", g)
		}
		s.Gewicht = n
	}
	s.Kurz = d.scalar(m["kurz"], "kurz")
	if n := m["stand"]; n != nil {
		sm := d.mapOf(n, "stand", "ged", "geprueft")
		s.StandGed, s.StandGeprueft = d.scalar(sm["ged"], "stand.ged"), d.scalar(sm["geprueft"], "stand.geprueft")
		if s.StandGed == "" {
			d.bad(n.Line, "stand.ged is missing (the commit the story was checked against)")
		}
	}
	s.Status = d.scalar(m["status"], "status")
	d.oneOf(m["status"], "status", s.Status, storyStates)
	if strings.TrimSpace(body) == "" {
		d.bad(bodyLine, "the text is missing")
	}
	return s, d.fs
}

// --- the world a story is checked against ---

// StoryInputs is what the check reads besides the stories.
type StoryInputs struct {
	GED        string         // tree/family.ged
	Chains     string         // PROOF-CHAINS.md
	Zeitbilder string         // TIME-PICTURES.md
	Prompt     string         // STORY-PROMPT.md: the family's own word lists, added to the language pack's
	Epochen    string         // epochs.tsv
	Places     []PlaceFeature // places.geojson
	Urkunden   string         // scratchpad/facsimiles, where the pictures lie
	// Old returns a file of the repo as it was at a commit (git show), for staleness.
	Old func(commit, file string) (string, error)
}

type wordRule struct {
	text   string // lower case
	prefix bool   // "Kette*": also with an ending
	show   string // as written in the list
}

// StoryWorld is the tree and everything else a story is checked against.
type StoryWorld struct {
	tree       *Tree
	nodes      map[string]*gedNode
	chains     map[string]string
	places     map[string]PlaceFeature
	zeitbilder map[string]string
	epochs     []Epoch
	epochNames map[string]Epoch
	placeNames map[string]treePlace // id of places.geojson -> the place as the tree writes it
	forbidden  []wordRule
	quantity   []wordRule // the word after a number that makes it an amount: the pack's and the family's
	narrative  []wordRule
	common     map[string]bool
	surnames   map[string]bool // folded surnames of everyone in the tree
	foldLang   *Language       // the pack the surnames were folded with (the folder's language)
	names      *names          // surnames and first names, to tell a word of the lexicon from a name
	urkunden   string
	old        func(commit, file string) (string, error)
	oldNodes   map[string]map[string]*gedNode
	oldChains  map[string]map[string]string
}

func NewStoryWorld(in StoryInputs) (*StoryWorld, error) {
	tree, err := Parse(strings.NewReader(in.GED))
	if err != nil {
		return nil, err
	}
	w := &StoryWorld{tree: tree, nodes: parseGedNodes(in.GED), chains: map[string]string{},
		places: map[string]PlaceFeature{}, zeitbilder: map[string]string{}, common: map[string]bool{},
		surnames: map[string]bool{}, foldLang: lang, urkunden: in.Urkunden, old: in.Old,
		oldNodes: map[string]map[string]*gedNode{}, oldChains: map[string]map[string]string{}}
	if w.chains, err = chainTexts(in.Chains); err != nil {
		return nil, err
	}
	if w.epochs, err = ParseEpochs(in.Epochen); err != nil {
		return nil, err
	}
	w.epochNames = map[string]Epoch{}
	for _, e := range w.epochs {
		w.epochNames[e.Name] = e
	}
	for _, p := range in.Places {
		w.places[p.ID] = p
	}
	w.placeNames = treePlaceNames(w.nodes, in.Places)
	for _, s := range mdSections(in.Zeitbilder) {
		if s.level == 3 {
			w.zeitbilder[s.title] = strings.Join(s.lines, "\n")
		}
	}
	// the words of the language come from its pack; what the family lists in its prompt
	// file is added, and the surnames that are also words are the family's alone
	lists := promptLists(in.Prompt)
	// (the headings of the three lists are English; a prompt file from before 28 December 2026 has German ones)
	list := func(now, old string) []string { return append(lists[now], lists[old]...) }
	w.forbidden = addWordRules(lang.forbidden[:len(lang.forbidden):len(lang.forbidden)], list("Forbidden words", "Verbotene Wörter"))
	w.narrative = addWordRules(lang.narrative[:len(lang.narrative):len(lang.narrative)], list("Narrative words", "Erzählwörter"))
	w.quantity = addWordRules(lang.quantity[:len(lang.quantity):len(lang.quantity)], lists["Quantity words"])
	for _, e := range list("Words that are also surnames", "Wörter, die auch Nachnamen sind") {
		w.common[foldName(e)] = true
	}
	for _, p := range tree.People {
		for _, s := range personSurnames(p) {
			w.surnames[s] = true
		}
	}
	w.names = treeNames(tree)
	return w, nil
}

// treeNames are the folded surnames and first names of everyone in the tree.
func treeNames(t *Tree) *names {
	n := &names{surnames: map[string]bool{}, given: map[string]bool{}}
	for _, p := range t.People {
		for _, s := range personSurnames(p) {
			n.surnames[s] = true
		}
		for _, g := range strings.Fields(p.Given) {
			n.given[foldName(g)] = true
		}
	}
	return n
}

// personSurnames are the folded surnames a person is known by.
func personSurnames(p *Person) []string {
	var out []string
	if s := foldName(p.Surname); len([]rune(s)) >= 3 {
		out = append(out, s)
	}
	for _, a := range p.AlsoKnown {
		f := strings.Fields(a)
		if len(f) > 1 {
			if s := foldName(f[len(f)-1]); len([]rune(s)) >= 3 {
				out = append(out, s)
			}
		}
	}
	return out
}

func chainTexts(md string) (map[string]string, error) {
	notes, err := ParseChains(md)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, n := range notes {
		out[n.Refn] = n.Text
	}
	return out, nil
}

// promptLists reads the "- entry" lines below each "## heading" of the prompt.
func promptLists(md string) map[string][]string {
	out := map[string][]string{}
	for _, s := range mdSections(md) {
		if s.level != 2 {
			continue
		}
		for _, l := range s.lines {
			if e, ok := strings.CutPrefix(strings.TrimSpace(l), "- "); ok {
				if e = trimListWord(e); e != "" {
					out[s.title] = append(out[s.title], e)
				}
			}
		}
	}
	return out
}

func (w *StoryWorld) isFamilySource(id string) bool {
	rec := w.nodes[id]
	if rec == nil || rec.Tag != "SOUR" {
		return false
	}
	return w.isOwnSource(id) || rec.hasValue("REFN", familySourceRefn) || beginsWithWord(rec.firstValue("TITL"), "source.oral")
}

// isOwnSource tells the source of the researcher's own memories (REFN EIGENE-ANGABE).
func (w *StoryWorld) isOwnSource(id string) bool {
	rec := w.nodes[id]
	return rec != nil && rec.Tag == "SOUR" && rec.hasValue("REFN", ownSourceRefn)
}

// --- the check ---

// lineAt is the file line of a byte offset in the body.
func (s *Story) lineAt(off int) int { return s.BodyLine + strings.Count(s.Body[:off], "\n") }

// Check runs every probe on a story that ParseStory could read.
func (w *StoryWorld) Check(s *Story) []Finding {
	var fs []Finding
	add := func(kind string, line int, format string, a ...any) {
		fs = append(fs, Finding{File: s.File, Line: line, Kind: kind, Text: fmt.Sprintf(format, a...)})
	}
	families := w.checkHead(s, add)
	if s.Art == "zeit" {
		checkTimePicture(s, add)
	}
	years := w.allowedYears(s, families)
	w.checkYears(s, years, add)
	w.checkNames(s, add)
	w.checkGiven(s, add)
	w.checkWords(s, add)
	w.checkLiving(s, add)
	w.checkDoubt(s, add)
	w.checkLength(s, add)
	w.checkBasis(s, families, add)
	w.checkStale(s, families, add)
	return fs
}

type addFunc func(kind string, line int, format string, a ...any)

// storyFamilies resolves the edges to their families, in head order, plus the
// families named as lines. Unknown edges come back as problems.
func (w *StoryWorld) storyFamilies(s *Story) (fams []string, problems []string) {
	seen := map[string]bool{}
	addFam := func(f string) {
		if !seen[f] {
			seen[f] = true
			fams = append(fams, f)
		}
	}
	for _, k := range s.Kanten {
		fid, status := w.edgeFamily(k)
		switch {
		case fid == "":
			problems = append(problems, "edge "+edgeLabel(k)+" is not in the tree")
		case strings.EqualFold(status, "DISPROVEN") && !s.isLegend():
			problems = append(problems, "edge "+edgeLabel(k)+" is refuted (STAT DISPROVEN); only in raetsel or legende")
			addFam(fid)
		default:
			addFam(fid)
		}
	}
	for _, l := range s.Linien {
		if mm := familyIDRe.FindStringSubmatch(l); mm != nil {
			if w.tree.Families[mm[1]] == nil {
				problems = append(problems, "family "+l+" does not exist")
				continue
			}
			addFam(mm[1])
		}
	}
	return fams, problems
}

func edgeLabel(k string) string {
	sep := ">"
	if strings.Contains(k, "=") {
		sep = "="
	}
	a, b, _ := strings.Cut(k, sep)
	return "@" + a + "@" + sep + "@" + b + "@"
}

// edgeFamily finds the family of an edge and the status of a parent link.
func (w *StoryWorld) edgeFamily(k string) (fid, status string) {
	if a, b, ok := strings.Cut(k, ">"); ok {
		child := w.tree.People[b]
		if child == nil {
			return "", ""
		}
		for _, l := range child.ParentLinks {
			if f := w.tree.Families[l.Family]; f != nil && (f.Husband == a || f.Wife == a) {
				return f.ID, l.Status
			}
		}
		return "", ""
	}
	a, b, _ := strings.Cut(k, "=")
	if p := w.tree.People[a]; p != nil {
		for _, fid := range p.FamS {
			if f := w.tree.Families[fid]; f != nil && ((f.Husband == a && f.Wife == b) || (f.Husband == b && f.Wife == a)) {
				return f.ID, ""
			}
		}
	}
	return "", ""
}

func (w *StoryWorld) checkHead(s *Story, add addFunc) []string {
	for _, p := range s.Personen {
		person := w.tree.People[p.ID]
		switch {
		case person == nil:
			add(kindError, 0, "person @%s@ is not in the tree", p.ID)
		case person.Disproven && !s.isLegend():
			add(kindError, 0, "@%s@ is refuted (REFN WIDERLEGT); only in raetsel or legende", p.ID)
		}
	}
	fams, problems := w.storyFamilies(s)
	for _, p := range problems {
		add(kindError, 0, "%s", p)
	}
	for _, l := range s.Linien {
		if familyIDRe.MatchString(l) {
			continue
		}
		if !w.surnames[foldName(l)] {
			add(kindError, 0, "line %s: no surname in the tree", l)
		}
	}
	for _, o := range s.Orte {
		if _, ok := w.places[o.Ort]; !ok && o.Ort != "" {
			add(kindError, 0, "place %s is not in places.geojson", o.Ort)
		} else if land, _ := w.placeLand(o.Ort); ok && land == "" {
			add(kindError, 0, "place %s: no country (the tree writes it in no PLAC; add land and region in places.geojson)", o.Ort)
		}
	}
	for _, b := range s.Belege {
		if strings.HasPrefix(b, "K") {
			if _, ok := w.chains[b]; !ok {
				add(kindError, 0, "chain %s is not in PROOF-CHAINS.md", b)
			}
		} else if rec := w.nodes[b]; rec == nil || rec.Tag != "SOUR" {
			add(kindError, 0, "source @%s@ is not in the tree", b)
		}
	}
	for _, e := range s.Epochen {
		if _, ok := w.epochNames[e]; !ok {
			add(kindError, 0, "epoch %q is not in epochs.tsv (name the epoch by its name there)", e)
		}
	}
	for _, z := range s.Zeitbilder {
		if _, ok := w.zeitbilder[z]; !ok {
			add(kindError, 0, "time picture %q is no ### heading in TIME-PICTURES.md (a time-picture story, art: zeit, is linked under verwandt or in the text, not here)", z)
		}
	}
	for _, e := range s.ErinnertVon {
		if !w.isFamilySource(e) {
			add(kindError, 0, "erinnert_von: @%s@ is no family source (a SOUR with REFN FAMILIENANGABE or EIGENE-ANGABE, or with a title \"Mündliche Auskunft …\")", e)
		}
	}
	names := map[string]string{}
	for _, b := range s.Bilder {
		if b.Datei == "" {
			continue
		}
		if st, err := os.Stat(filepath.Join(w.urkunden, b.Datei)); err != nil || st.IsDir() {
			add(kindError, 0, "picture %s is missing under scratchpad/facsimiles", b.Datei)
		}
		if !storyPictureExt[strings.ToLower(filepath.Ext(b.Datei))] {
			add(kindError, 0, "picture %s: allowed are jpg, jpeg, png, gif, webp (a PDF shows no page)", b.Datei)
		}
		base := filepath.Base(b.Datei)
		if other, dup := names[base]; dup {
			add(kindError, 0, "pictures %s and %s have the same file name", other, b.Datei)
		}
		names[base] = b.Datei
	}
	for _, m := range imageLinkRe.FindAllStringSubmatchIndex(s.Body, -1) {
		link := s.Body[m[4]:m[5]]
		// a video of YouTube or Vimeo in a picture's place: no file of the folder, nothing to list
		if isWeb(link) {
			switch {
			case videoID(link) == "":
				add(kindError, s.lineAt(m[0]), "picture %s: on the web only a video on YouTube or Vimeo can be shown (https://www.youtube.com/watch?v=<id>, https://youtu.be/<id>, https://vimeo.com/<number>)", link)
			case strings.TrimSpace(s.Body[m[2]:m[3]]) == "":
				add(kindError, s.lineAt(m[0]), "video %s has no caption: say what it shows", link)
			}
			continue
		}
		name, ok := strings.CutPrefix(link, "bilder/")
		if _, listed := names[name]; !ok || !listed || strings.Contains(name, "/") {
			add(kindError, s.lineAt(m[0]), "picture %s is not listed under bilder (link: bilder/<file name>)", link)
		}
	}
	return fams
}

func dateYears(v string) []int {
	var out []int
	for _, m := range yearRe.FindAllString(v, -1) {
		n, _ := strconv.Atoi(m)
		out = append(out, n)
	}
	return out
}

// anchorFamilies are the families of the edges plus every family an anchored
// person married into: their wedding belongs to them.
func (w *StoryWorld) anchorFamilies(s *Story, fams []string) []string {
	out := append([]string(nil), fams...)
	seen := map[string]bool{}
	for _, f := range fams {
		seen[f] = true
	}
	for _, id := range s.people("haupt", "neben") {
		if p := w.tree.People[id]; p != nil {
			for _, f := range p.FamS {
				if !seen[f] {
					seen[f] = true
					out = append(out, f)
				}
			}
		}
	}
	return out
}

// allowedYears are the years the text may name: dates of anchored people and
// families, place and time anchors, anchored chains, sources and time pictures;
// in a time picture (art zeit) also every year of its epochs and its span.
func (w *StoryWorld) allowedYears(s *Story, fams []string) map[int]bool {
	years := map[int]bool{}
	recs := append(s.people(storyRoles...), w.anchorFamilies(s, fams)...)
	for _, id := range recs {
		if rec := w.nodes[id]; rec != nil {
			rec.walk(func(n *gedNode) {
				if n.Tag == "DATE" {
					for _, y := range dateYears(n.Value) {
						years[y] = true
					}
				}
			})
		}
	}
	for y := range w.documentedYears(s) {
		years[y] = true
	}
	for _, o := range s.Orte {
		if o.Jahr > 0 {
			years[o.Jahr] = true
		}
	}
	for _, d := range []string{s.Von, s.Bis} {
		if d != "" {
			years[yearOfDate(d)] = true
		}
	}
	// a time picture tells the history of its epochs: every year inside them and
	// inside its own span is anchored
	if s.Art == "zeit" {
		span := func(von, bis int) {
			for y := von; y <= bis; y++ {
				years[y] = true
			}
		}
		for _, name := range s.Epochen {
			if e, ok := w.epochNames[name]; ok {
				span(e.Von, e.Bis)
			}
		}
		if s.Von != "" {
			span(yearOfDate(s.Von), yearOfDate(s.Bis))
		}
	}
	return years
}

// checkTimePicture holds a time picture (art zeit) to its own rules: it tells
// the general history of its epochs from general sources, and the family is
// only named.
func checkTimePicture(s *Story, add addFunc) {
	if len(s.Epochen) == 0 {
		add(kindError, 0, "art zeit needs epochen (names from epochs.tsv)")
	}
	if len(s.Quellen) == 0 {
		add(kindError, 0, "art zeit needs quellen: general sources with titel and url")
	}
	for _, p := range s.Personen {
		if p.Rolle != "genannt" {
			add(kindError, 0, "art zeit: @%s@ only with rolle genannt (the family appears in one sentence only)", p.ID)
		}
	}
	if len(s.Kanten) > 0 {
		add(kindError, 0, "art zeit: no kanten (a time picture tells no connection)")
	}
}

// documentedYears are the years of the anchored chains, sources and time
// pictures: written down outside the family's memory.
func (w *StoryWorld) documentedYears(s *Story) map[int]bool {
	years := map[int]bool{}
	addText := func(t string) {
		for _, y := range dateYears(t) {
			years[y] = true
		}
	}
	for _, b := range s.Belege {
		if strings.HasPrefix(b, "K") {
			addText(w.chains[b])
		} else if rec := w.nodes[b]; rec != nil {
			rec.walk(func(n *gedNode) { addText(n.Value) })
		}
	}
	for _, z := range s.Zeitbilder {
		addText(w.zeitbilder[z])
	}
	return years
}

func (w *StoryWorld) checkYears(s *Story, allowed map[int]bool, add addFunc) {
	prose := maskLinkTargets(s.Body)
	for _, m := range yearRe.FindAllStringIndex(prose, -1) {
		y, _ := strconv.Atoi(prose[m[0]:m[1]])
		if !allowed[y] && !w.amount(prose[m[1]:]) {
			add(kindError, s.lineAt(m[0]), "year %d hangs on no anchor (date of a person or family, place, chain, source, time picture); an amount is told by the word after it (tools/lang/%s.md, Quantity words; additions: STORY-PROMPT.md, Quantity words)", y, lang.Code)
		}
	}
}

// amount says whether the text after a four-digit number begins with a word of quantity (1500
// Mark, 1840 Einwohner): the number is then an amount and no year.
func (w *StoryWorld) amount(after string) bool {
	rest := strings.TrimLeft(after, " \u00a0\u202f")
	if len(rest) == len(after) {
		return false
	}
	end := strings.IndexFunc(rest, func(r rune) bool { return !unicode.IsLetter(r) })
	if end < 0 {
		end = len(rest)
	}
	word := strings.ToLower(rest[:end])
	for _, r := range w.quantity {
		if word == r.text || (r.prefix && strings.HasPrefix(word, r.text)) {
			return true
		}
	}
	return false
}

func (w *StoryWorld) checkNames(s *Story, add addFunc) {
	// a compound surname (two surnames as in Spain, a double name with a hyphen) is borne part by
	// part: its bearer may be called by either, also when someone else has that part alone
	//
	// Fold names with the pack the StoryWorld was built with (w.foldLang, the folder's language), not
	// with the global lang: a translation of a Spanish story into German runs this under the German
	// pack, but the surnames in w.surnames were folded with the Spanish pack (í→i). The word from
	// the text and the allowed set must be folded the same way.
	fold := w.foldLang.foldName
	allowed := map[string]bool{}
	allow := func(name string) {
		allowed[name] = true
		for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == ' ' || r == '-' }) {
			allowed[part] = true
		}
	}
	for _, id := range s.people(storyRoles...) {
		if p := w.tree.People[id]; p != nil {
			// personSurnames uses the global foldName; re-fold with the folder's pack
			if s := fold(p.Surname); len([]rune(s)) >= 3 {
				allow(s)
			}
			for _, a := range p.AlsoKnown {
				f := strings.Fields(a)
				if len(f) > 1 {
					if s := fold(f[len(f)-1]); len([]rune(s)) >= 3 {
						allow(s)
					}
				}
			}
			for _, n := range p.OtherSurnames {
				allow(fold(n))
			}
		}
	}
	for _, l := range s.Linien {
		allow(fold(l))
	}
	reported := map[string]bool{}
	prose := maskLinkTargets(s.Body)
	for _, m := range capitalWordRe.FindAllStringIndex(prose, -1) {
		word := s.Body[m[0]:m[1]]
		f := fold(word)
		if !w.surnames[f] {
			t, ok := w.foldLang.nameStem(f, w.surnames)
			if !ok {
				continue
			}
			f = t
		}
		if w.common[f] || allowed[f] || reported[f] || (startsSentence(prose, m[0]) && writtenSmall(prose, word)) {
			continue
		}
		reported[f] = true
		add(kindError, s.lineAt(m[0]), "name %s: a surname of the tree, but no anchored person bears it (an ordinary word here, a rank or a trade: STORY-PROMPT.md, Words that are also surnames)", word)
	}
}

// startsSentence says whether the word at i begins a sentence or a paragraph: only marks that open
// something (a quotation, a bracket, emphasis, a quoted block) stand between it and the end of the
// sentence before. Such a word has its capital from its place.
func startsSentence(text string, i int) bool {
	blank := 0
	for i > 0 {
		r, size := utf8.DecodeLastRuneInString(text[:i])
		switch {
		case r == '\n':
			if blank++; blank == 2 {
				return true
			}
		case unicode.IsSpace(r), strings.ContainsRune("„“”\"«»‚‘’'¿¡([*_>", r):
		default:
			return strings.ContainsRune(".!?:…", r)
		}
		i -= size
	}
	return true
}

// writtenSmall says whether the text also has the word without its capital: then it is an ordinary
// word of the language (a conjunction that is also somebody's surname), and at the start of a
// sentence it is read as that.
func writtenSmall(text, word string) bool {
	first, size := utf8.DecodeRuneInString(word)
	small := string(unicode.ToLower(first)) + word[size:]
	for from := 0; ; {
		i := strings.Index(text[from:], small)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(small)
		before, _ := utf8.DecodeLastRuneInString(text[:i])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if (i == 0 || !unicode.IsLetter(before)) && (end == len(text) || !unicode.IsLetter(after)) {
			return true
		}
		from = end
	}
}

// checkGiven warns when a story never names someone it is about by a given name the tree knows:
// it then calls them by a call name or a short form the tree does not have (the grandmother
// everyone called Lola), and a reader who looks them up does not find them. The remedy is in
// the tree, not in the story (knowledge/NAMES.md). A time picture tells no one's story.
func (w *StoryWorld) checkGiven(s *Story, add addFunc) {
	if s.Art == "zeit" {
		return
	}
	lower := strings.ToLower(maskLinkTargets(s.Body))
	for _, id := range s.people("haupt") {
		p := w.tree.People[id]
		if p == nil || len(p.givenNames()) == 0 {
			continue
		}
		named := false
		for _, n := range p.givenNames() {
			for _, end := range append([]string{""}, lang.nameEndings...) {
				named = named || len(findWord(lower, wordRule{text: strings.ToLower(n) + end})) > 0
			}
		}
		if !named {
			add(kindWarning, 0, "given name: the text never names @%s@ (%s) by a given name the tree knows. If it calls them by a call name or a short form, say so in the tree (the call name with a * after it in 1 NAME, a short form as 2 NICK under it; knowledge/NAMES.md)", id, p.Name())
		}
	}
}

// maskQuotes blanks out what stands in quotation marks (those of the language pack) or
// in a quotation block ("> …"), keeping offsets and line breaks: a letter may say "Du",
// the story may not.
func maskQuotes(s string) string {
	var lines []string
	for _, l := range strings.SplitAfter(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), ">") {
			nl := strings.HasSuffix(l, "\n")
			l = strings.Repeat(" ", len(strings.TrimSuffix(l, "\n")))
			if nl {
				l += "\n"
			}
		}
		lines = append(lines, l)
	}
	s = strings.Join(lines, "")
	closers := lang.quotes
	b := []byte(s)
	var close string
	start := -1
	for i, r := range s {
		switch {
		case start < 0:
			if c, ok := closers[r]; ok {
				close, start = c, i
			}
		case strings.ContainsRune(close, r):
			for j := start; j < i+utf8.RuneLen(r); j++ {
				if b[j] != '\n' {
					b[j] = ' '
				}
			}
			start = -1
		case r == '\n' && i+1 < len(s) && s[i+1] == '\n':
			start = -1 // an unclosed quotation ends with its paragraph
		}
	}
	return string(b)
}

// findWord returns the offsets where a rule matches as a word (or a word start).
func findWord(lower string, r wordRule) []int {
	var out []int
	for from := 0; ; {
		i := strings.Index(lower[from:], r.text)
		if i < 0 {
			return out
		}
		i += from
		end := i + len(r.text)
		before, _ := utf8.DecodeLastRuneInString(lower[:i])
		after, _ := utf8.DecodeRuneInString(lower[end:])
		if (i == 0 || !unicode.IsLetter(before)) && (r.prefix || end == len(lower) || !unicode.IsLetter(after)) {
			out = append(out, i)
		}
		from = end
	}
}

func (w *StoryWorld) checkWords(s *Story, add addFunc) { checkWordRules(s, w.forbidden, add) }

// checkWordRules reports the forbidden words of a list and the forms of address of the
// language pack in a text, outside quotations.
func checkWordRules(s *Story, forbidden []wordRule, add addFunc) {
	lower := strings.ToLower(maskQuotes(maskLinkTargets(s.Body)))
	for _, r := range forbidden {
		for _, i := range findWord(lower, r) {
			add(kindError, s.lineAt(i), "research word %q (tools/lang/%s.md, Forbidden words; additions: STORY-PROMPT.md, Forbidden words)", r.show, lang.Code)
		}
	}
	for _, r := range lang.address {
		for _, i := range findWord(lower, r) {
			add(kindError, s.lineAt(i), "address %q: a story is told in the third person", r.show)
		}
	}
}

// storyWords counts the words of the text without picture lines.
func storyWords(body string) int {
	n := 0
	for _, p := range paragraphs(body) {
		if !imageParaRe.MatchString(p.text) {
			n += len(strings.Fields(p.text))
		}
	}
	return n
}

type paragraph struct {
	text string
	off  int // byte offset in the body
}

// paragraphs splits a body at blank lines.
func paragraphs(body string) []paragraph {
	var out []paragraph
	off := 0
	for _, chunk := range strings.SplitAfter(body, "\n") {
		if strings.TrimSpace(chunk) == "" {
			off += len(chunk)
			continue
		}
		if n := len(out); n > 0 && out[n-1].off+len(out[n-1].text) == off {
			out[n-1].text += chunk
		} else {
			out = append(out, paragraph{text: chunk, off: off})
		}
		off += len(chunk)
	}
	for i := range out {
		out[i].text = strings.TrimSpace(out[i].text)
	}
	return out
}

// checkLiving reports the private matters of the living (STORY-PROMPT.md, THE LIVING): a story that has
// someone alive at its centre or beside it uses none of the pack's private words, not in its text, not in
// a quotation (a letter or a newspaper that says it does not make it tellable) and not in kurz. A net for
// the plain cases, not the rule: the rule is the prompt's.
func (w *StoryWorld) checkLiving(s *Story, add addFunc) {
	who, role := "", ""
	for _, p := range s.Personen {
		if person := w.tree.People[p.ID]; person != nil && (p.Rolle == "haupt" || p.Rolle == "neben") && person.Living() == LivingYes {
			who, role = p.ID, p.Rolle
			break
		}
	}
	if who == "" {
		return
	}
	report := func(text string, line func(int) int) {
		lower := strings.ToLower(maskLinkTargets(text))
		for _, r := range lang.private {
			for _, i := range findWord(lower, r) {
				add(kindError, line(i), "%q: a private matter of someone alive (@%s@ is %s of this story and alive): it stays out of a story (STORY-PROMPT.md, THE LIVING; tools/lang/%s.md, Private words)", r.show, who, role, lang.Code)
			}
		}
	}
	report(s.Body, s.lineAt)
	report(s.Titel+"\n"+s.Untertitel+"\n"+s.Kurz, func(int) int { return 0 })
}

// chainStatus is the status a chain has now: the first status word of its last status line, and the
// parts of that line that are not documented (a clue, an open question). What the line marks as
// superseded is no longer its status: a stretch struck through (~~INDIZ~~) and a bracket that begins
// with the mark ([ÜBERHOLT am …: …]). An addendum may give the status anew in a line of its own
// ("Status jetzt: BELEG"); what follows the status on its line (the date of the state, the people) is
// not read.
func chainStatus(text string) (first string, open []string) {
	var marks []string
	for _, m := range formatWords("mark.superseded") {
		marks = append(marks, regexp.QuoteMeta(m))
	}
	superseded := regexp.MustCompile(`~~[^~]*~~|\[(?:` + strings.Join(marks, "|") + `)[^\]]*\]`)
	exactly := func(key, word string) bool { return contains(formatWords(key), word) }
	for _, l := range strings.Split(text, "\n") {
		for _, label := range formatWords("chain.status") {
			rest, ok := strings.CutPrefix(l, label)
			if !ok {
				continue
			}
			words, value, ok := strings.Cut(rest, ":")
			if !ok || strings.ContainsFunc(words, func(r rune) bool { return !unicode.IsLetter(r) && r != ' ' }) {
				continue
			}
			value, _, _ = strings.Cut(superseded.ReplaceAllString(value, " "), " · ")
			f := strings.Fields(value)
			if len(f) == 0 {
				continue
			}
			word := strings.Trim(f[0], ",;·")
			if !isWord("status.proven", word) && !isWord("status.indication", word) && !isWord("status.open", word) && !isWord("status.refuted", word) {
				continue // a sentence that begins with the label ("Status bleibt …"), not the status
			}
			first, open = word, nil
			for _, part := range regexp.MustCompile(`\s/\s|;`).Split(value, -1) {
				for _, w := range strings.Fields(part) {
					if w = strings.Trim(w, ",;·()"); exactly("status.indication", w) || exactly("status.open", w) {
						open = append(open, strings.Join(strings.Fields(part), " "))
						break
					}
				}
			}
			break
		}
	}
	return first, open
}

// checkDoubt reports a supposition told as a fact, as far as a program can see it: a story that anchors a
// chain whose status is not the documented one has a word of doubt in its text, outside quotations. A
// chain that is documented in part is a warning: a program cannot tell which part the story tells.
func (w *StoryWorld) checkDoubt(s *Story, add addFunc) {
	type finding struct{ kind, text string }
	var open []finding
	for _, b := range s.Belege {
		text, ok := w.chains[b]
		if !ok {
			continue
		}
		switch first, parts := chainStatus(text); {
		case first == "":
		case !isWord("status.proven", first):
			open = append(open, finding{kindError, fmt.Sprintf("chain %s is not documented (status %s): what rests on it is told as a supposition, and the text has no word of doubt (tools/lang/%s.md, Doubt words; STORY-PROMPT.md, DO NOT 5)", b, first, lang.Code)})
		case len(parts) > 0:
			open = append(open, finding{kindWarning, fmt.Sprintf("chain %s is documented only in part, and the text has no word of doubt. Not documented: %s. Where the story tells of that part, the sentence says so (a word of doubt, or who claims it); where it rests on the documented part alone, name this warning in the report, or give that part a chain of its own (knowledge/PROOFS.md)", b, strings.Join(parts, " / "))})
		}
	}
	if len(open) == 0 {
		return
	}
	lower := strings.ToLower(maskQuotes(maskLinkTargets(s.Body)))
	for _, r := range lang.doubt {
		if len(findWord(lower, r)) > 0 {
			return
		}
	}
	for _, f := range open {
		add(f.kind, 0, "%s", f.text)
	}
}

func (w *StoryWorld) checkLength(s *Story, add addFunc) {
	n := storyWords(s.Body)
	if n > maxStoryWords {
		add(kindError, 0, "%d words: more than %d are two stories", n, maxStoryWords)
	} else if max := storyMaxWords[s.Art]; max > 0 && n > max {
		add(kindWarning, 0, "%d words, for %s at most %d", n, s.Art, max)
	}
	if k := len(s.Bilder); k > maxPictures {
		add(kindWarning, 0, "%d pictures: at most five, those closest to the text", k)
	}
	if k := len(s.people("haupt", "neben")); k > 6 {
		add(kindWarning, 0, "%d people with rolle haupt or neben: at most six people carry a story", k)
	}
}

// yearSupport sorts the years of the anchored events: documented (some source
// that is not the family's word, a chain, a time picture) or only remembered.
func (w *StoryWorld) yearSupport(s *Story, fams []string) (documented map[int]bool, familyOnly map[int]string) {
	documented = w.documentedYears(s)
	familyOnly = map[int]string{}
	recs := append(s.people("haupt", "neben"), w.anchorFamilies(s, fams)...)
	for _, id := range recs {
		rec := w.nodes[id]
		if rec == nil {
			continue
		}
		for _, ev := range rec.Kids {
			date := ev.firstValue("DATE")
			if date == "" {
				continue
			}
			var srcs []string
			family := true
			for _, k := range ev.Kids {
				if k.Tag == "SOUR" {
					id := strings.Trim(k.Value, "@")
					srcs = append(srcs, "@"+id+"@")
					family = family && w.isFamilySource(id)
				}
			}
			for _, y := range dateYears(date) {
				if len(srcs) == 0 || !family {
					documented[y] = true
				} else if _, seen := familyOnly[y]; !seen {
					familyOnly[y] = fmt.Sprintf("%s @%s@, only %s", lang.fact(ev.Tag), id, strings.Join(srcs, " "))
				}
			}
		}
	}
	return documented, familyOnly
}

func (w *StoryWorld) narrativeWord(text string) bool {
	lower := strings.ToLower(text)
	for _, r := range w.narrative {
		if len(findWord(lower, r)) > 0 {
			return true
		}
	}
	return false
}

func (w *StoryWorld) checkBasis(s *Story, fams []string, add addFunc) {
	if len(s.Warum) == 0 || s.Gewicht == 0 {
		return // reported with the head
	}
	documented, familyOnly := w.yearSupport(s, fams)
	if !s.remembered() {
		if len(s.ErinnertVon) > 0 {
			add(kindError, 0, "erinnert_von only with grundlage erinnert, ueberliefert or gemischt")
		}
		reported := map[int]bool{}
		prose := maskLinkTargets(s.Body)
		for _, m := range yearRe.FindAllStringIndex(prose, -1) {
			y, _ := strconv.Atoi(prose[m[0]:m[1]])
			if why, ok := familyOnly[y]; ok && !documented[y] && !reported[y] {
				reported[y] = true
				add(kindError, s.lineAt(m[0]), "year %d is remembered, not documented (%s): grundlage gemischt or erinnert", y, why)
			}
		}
		return
	}
	if len(s.ErinnertVon) == 0 {
		add(kindError, 0, "erinnert_von is missing: with grundlage %s name the family sources, e.g. [\"@S2@\"]", s.Grundlage)
	}
	for _, p := range paragraphs(s.Body) {
		if imageParaRe.MatchString(p.text) || strings.HasPrefix(p.text, "#") {
			continue
		}
		hasDocumented, hasFamilyOnly := false, false
		for _, m := range yearRe.FindAllString(maskLinkTargets(p.text), -1) {
			y, _ := strconv.Atoi(m)
			if documented[y] {
				hasDocumented = true
			} else if _, ok := familyOnly[y]; ok {
				hasFamilyOnly = true
			}
		}
		needs := hasFamilyOnly && !hasDocumented
		if s.Grundlage != "gemischt" {
			needs = !hasDocumented
		}
		if needs && !w.narrativeWord(p.text) {
			add(kindError, s.lineAt(p.off), "a paragraph without evidence needs a narrative word (tools/lang/%s.md, Narrative words; additions: STORY-PROMPT.md, Narrative words), so that readers see where it comes from", lang.Code)
		}
	}
}

// --- staleness ---

// recordText is a record as text, CHAN, research tasks (_TODO) and the links to pictures (OBJE, at the
// record or at one of its events) left out: what the anchor hash covers. None of them is a fact a
// story tells; a new or finished task or a photo newly hung at a person must not mark stories as stale. Of a name
// only the name itself and its kind count: which given name was in use (the star, _RUFNAME), the
// short forms (NICK) and the papers cited for that say how someone was called, not what happened.
func recordText(n *gedNode) map[string]string {
	out := map[string]string{}
	if n == nil {
		return out
	}
	var write func(b *strings.Builder, n *gedNode)
	write = func(b *strings.Builder, n *gedNode) {
		if n.Tag == "OBJE" {
			return
		}
		fmt.Fprintf(b, "%d %s %s\n", n.Level, n.Tag, n.Value)
		for _, k := range n.Kids {
			write(b, k)
		}
	}
	out["0"] = n.Tag + " " + n.Value
	for _, k := range n.Kids {
		if k.Tag == "CHAN" || k.Tag == "_TODO" || k.Tag == "OBJE" {
			continue
		}
		var b strings.Builder
		if k.Tag == "NAME" {
			given, surname := splitName(k.Value)
			given, _ = unstar(given)
			fmt.Fprintf(&b, "%d NAME %s /%s/ %s\n", k.Level, given, surname, k.firstValue("TYPE"))
		} else {
			write(&b, k)
		}
		out[k.Tag] += b.String()
	}
	return out
}

func anchorHash(nodes map[string]*gedNode, chains map[string]string, ids, ketten []string) string {
	h := sha256.New()
	for _, id := range ids {
		rt := recordText(nodes[id])
		keys := make([]string, 0, len(rt))
		for k := range rt {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(h, "@%s@\n", id)
		for _, k := range keys {
			fmt.Fprintf(h, "%s\n", rt[k])
		}
	}
	for _, k := range ketten {
		fmt.Fprintf(h, "%s\n%s\n", k, chains[k])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (w *StoryWorld) oldState(commit string) (map[string]*gedNode, map[string]string, error) {
	if n, ok := w.oldNodes[commit]; ok {
		return n, w.oldChains[commit], nil
	}
	if w.old == nil {
		return nil, nil, errors.New("no access to earlier states")
	}
	ged, err := showEither(w.old, commit, gedPath)
	if err != nil {
		return nil, nil, err
	}
	md, err := showEither(w.old, commit, chainsPath)
	if err != nil {
		return nil, nil, err
	}
	chains, err := chainTexts(md)
	if err != nil {
		return nil, nil, err
	}
	w.oldNodes[commit], w.oldChains[commit] = parseGedNodes(ged), chains
	return w.oldNodes[commit], chains, nil
}

// checkStale compares the anchored records with their state at stand.ged.
func (w *StoryWorld) checkStale(s *Story, fams []string, add addFunc) {
	if s.StandGed == "" {
		return
	}
	oldNodes, oldChains, err := w.oldState(s.StandGed)
	if err != nil {
		add(kindError, 0, "stand.ged %s: the state cannot be read (%v). If the history was rewritten (rebase) and the tree is the same at the new commit: cd tools && make state-switch OLD=%s NEW=<new commit>", s.StandGed, err, s.StandGed)
		return
	}
	ids := append(s.people(storyRoles...), fams...)
	var ketten []string
	for _, b := range s.Belege {
		if strings.HasPrefix(b, "K") {
			ketten = append(ketten, b)
		}
	}
	if anchorHash(oldNodes, oldChains, ids, ketten) == anchorHash(w.nodes, w.chains, ids, ketten) {
		return
	}
	s.Stale = true
	for _, id := range ids {
		before, now := recordText(oldNodes[id]), recordText(w.nodes[id])
		var tags []string
		for k := range now {
			if before[k] != now[k] && k != "0" {
				tags = append(tags, k)
			}
		}
		for k := range before {
			if _, ok := now[k]; !ok && k != "0" {
				tags = append(tags, k)
			}
		}
		if len(tags) == 0 && before["0"] == now["0"] {
			continue
		}
		sort.Strings(tags)
		add(kindStale, 0, "@%s@ changed since %s (%s): read the story against the change, then set stand.ged anew", id, s.StandGed, strings.Join(tags, ", "))
	}
	for _, k := range ketten {
		if oldChains[k] != w.chains[k] {
			add(kindStale, 0, "%s changed since %s: read the story against the change, then set stand.ged anew", k, s.StandGed)
		}
	}
	for _, e := range s.ErinnertVon {
		if w.isOwnSource(e) {
			add(kindStale, 0, "the researcher's own memory (@%s@): once it is settled, delete it or rewrite it as belegt, not as a legend", e)
		}
	}
}

// LoadStories reads and checks every story of a directory, in file order.
func LoadStories(dir string, w *StoryWorld) ([]*Story, []Finding, error) {
	stories, fs, err := ReadStories(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, s := range stories {
		fs = append(fs, w.Check(s)...)
	}
	fs = append(fs, checkStoryLinks(stories)...)

	// the stories in other languages, each held to its story
	translations, tfs, err := ReadTranslations(dir)
	if err != nil {
		return nil, nil, err
	}
	fs = append(fs, tfs...)
	byKey := map[string]*Story{}
	for _, s := range stories {
		byKey[s.Schluessel] = s
	}
	for _, t := range translations {
		fs = append(fs, w.CheckTranslation(t, byKey)...)
		if s := byKey[t.Schluessel]; s != nil {
			s.Translations = append(s.Translations, t)
		}
	}
	return stories, fs, nil
}

// ReadStories reads every story of a directory, in file order, unchecked: the
// findings are only those of the heads. Translations (<schluessel>.<code>.md) are
// not stories: ReadTranslations reads them.
func ReadStories(dir string) ([]*Story, []Finding, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	var stories []*Story
	var fs []Finding
	for _, f := range files {
		if !isStoryFile(filepath.Base(f)) {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		s, pf := ParseStory(filepath.Base(f), string(b))
		fs = append(fs, pf...)
		if s != nil {
			stories = append(stories, s)
		}
	}
	return stories, fs, nil
}

// --- what readers see ---

func sourceYear(title string) string {
	ys := yearRe.FindAllString(title, -1)
	if len(ys) == 0 {
		return ""
	}
	return ys[len(ys)-1]
}

func joinAnd(list []string) string {
	switch len(list) {
	case 0:
		return ""
	case 1:
		return list[0]
	}
	return strings.Join(list[:len(list)-1], ", ") + " " + tx("and") + " " + list[len(list)-1]
}

// Herkunft is the small note under the title of a story told from memory:
// written in the head, or made from the family sources (who, which year), in
// the language of the run (German "So erinnert es Anna Neumann, 2026.").
func (w *StoryWorld) Herkunft(s *Story) string {
	if s.Herkunft != "" {
		return s.Herkunft
	}
	switch s.Grundlage {
	case "ueberliefert":
		return tx("origin.family")
	case "erinnert", "gemischt":
	default:
		return ""
	}
	var who []string
	year := ""
	for _, id := range s.ErinnertVon {
		rec := w.nodes[id]
		if rec == nil {
			continue
		}
		for _, a := range strings.Split(rec.firstValue("AUTH"), ";") {
			if a = strings.TrimSpace(a); a != "" && !contains(who, a) {
				who = append(who, a)
			}
		}
		if y := sourceYear(rec.firstValue("TITL")); y > year {
			year = y
		}
	}
	if len(who) == 0 {
		return tx("origin.family")
	}
	when := ""
	if year != "" {
		when = tx("origin.year", "year", year)
	}
	key := "origin.remembered"
	if s.Grundlage == "gemischt" {
		key = "origin.mixed"
	}
	if len(who) > 1 {
		return tx(key+".many", "who", joinAnd(who), "when", when)
	}
	return tx(key+".one", "who", who[0], "when", when)
}

// placeShort is the fallback name of a place the tree does not write: the historical name of
// places.geojson without its alternatives and its district ("Lindenau / Lindenau
// Nr. 12 (Musterkreis)" is Lindenau).
func placeShort(f PlaceFeature) string {
	name, _, _ := strings.Cut(f.Name, " / ")
	if s := firstPart(name); s != "" {
		return s
	}
	return firstPart(f.Today)
}

// treePlace is a place of places.geojson as the tree writes it: the first part
// of its PLAC, and the whole PLAC it stands in ("" when the tree has none).
type treePlace struct{ name, plac string }

// treePlaceNames names every place of places.geojson as the tree writes it: the
// first part of the PLAC lines that match it (the most frequent), else the
// longest place of the tree its name contains outside a remark in brackets
// (Kirche Lindenau (Tochterkirche von Altstadt) is Lindenau), then inside one,
// else its own short name. webtrees finds a story on a
// place page by that name.
func treePlaceNames(nodes map[string]*gedNode, features []PlaceFeature) map[string]treePlace {
	var asPlaces []Place
	for _, f := range features {
		if f.Status != "NEBENWEG" {
			asPlaces = append(asPlaces, Place{ID: f.ID, Name: f.Name, Today: f.Today, Lat: f.Lat, Lon: f.Lon})
		}
	}
	idx := newPlaceIndex(asPlaces)
	count := map[string]map[string]int{}
	fulls := map[string]map[string]int{} // head -> whole PLAC -> how often
	for _, rec := range nodes {
		rec.walk(func(n *gedNode) {
			if n.Tag != "PLAC" || n.Value == "" {
				return
			}
			head, _, _ := strings.Cut(n.Value, ",")
			head = strings.TrimSpace(head)
			if fulls[head] == nil {
				fulls[head] = map[string]int{}
			}
			fulls[head][n.Value]++
			if p, _ := idx.match(n.Value); p != nil {
				if count[p.ID] == nil {
					count[p.ID] = map[string]int{}
				}
				count[p.ID][head]++
			}
		})
	}
	mostFrequent := func(m map[string]int) string {
		best, n := "", 0
		for k, c := range m {
			if c > n || (c == n && k < best) {
				best, n = k, c
			}
		}
		return best
	}
	out := map[string]treePlace{}
	for _, f := range features {
		best := mostFrequent(count[f.ID])
		if best == "" {
			lower := strings.ToLower(f.Name)
			bestOutside := false
			for name := range fulls {
				if utf8.RuneCountInString(name) < 4 {
					continue
				}
				outside := false
				hits := findWord(lower, wordRule{text: strings.ToLower(name)})
				for _, i := range hits {
					outside = outside || strings.Count(lower[:i], "(") <= strings.Count(lower[:i], ")")
				}
				switch {
				case len(hits) == 0:
				case best == "", outside && !bestOutside,
					outside == bestOutside && (len(name) > len(best) || (len(name) == len(best) && name < best)):
					best, bestOutside = name, outside
				}
			}
		}
		if best == "" {
			out[f.ID] = treePlace{name: placeShort(f)}
			continue
		}
		out[f.ID] = treePlace{name: best, plac: mostFrequent(fulls[best])}
	}
	return out
}

func (w *StoryWorld) placeName(id string) string { return w.placeNames[id].name }

// placeLand is the country and region of a place: written in places.geojson,
// else from the PLAC the tree writes it in.
func (w *StoryWorld) placeLand(id string) (land, region string) {
	if f := w.places[id]; f.Land != "" {
		return f.Land, f.Region
	}
	return landRegion(w.placeNames[id].plac)
}

// landRegion reads country and region from a PLAC: the last part and the one
// before it ([Ortsteil,] Gemeinde, Region, Staat; "Berlin, Deutschland"), without
// the word the tree writes before a region and readers leave out (the language
// pack's region words: German "Region", "Oblast", "Republik", "Gebiet").
func landRegion(plac string) (land, region string) {
	var parts []string
	for _, p := range strings.Split(plac, ",") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return "", ""
	}
	land = parts[len(parts)-1]
	if len(parts) >= 2 {
		region = parts[len(parts)-2]
		for _, w := range lang.regionWords {
			region = strings.TrimPrefix(region, w+" ")
		}
	}
	return land, region
}

// noteBody is the story text for webtrees' notes: pictures become their caption
// (a note cannot show the files of the stories), a video its caption and address;
// links to stories keep their words.
func noteBody(body string) string {
	var out []string
	for _, p := range paragraphs(body) {
		if m := imageParaRe.FindStringSubmatch(p.text); m != nil {
			if id := videoID(m[2]); id != "" {
				out = append(out, tx("note.video", "text", m[1], "url", videoURL(id)))
			} else {
				out = append(out, tx("note.picture", "text", m[1]))
			}
			continue
		}
		out = append(out, replaceStoryLinks(p.text, func(string) string { return "" }))
	}
	return strings.Join(out, "\n\n")
}

// StoryNote is the shared note of a story in the import file: REFN
// G:<schluessel>, linked from its main and side people and its families.
func (w *StoryWorld) StoryNote(s *Story) Note {
	sum := sha1.Sum([]byte(s.Schluessel))
	text := "# " + s.Titel + "\n\n*" + s.Untertitel + "*\n\n"
	if h := w.Herkunft(s); h != "" {
		text += "*" + h + "*\n\n"
	}
	fams, _ := w.storyFamilies(s)
	return Note{ID: "NG" + hex.EncodeToString(sum[:])[:10], Refn: "G:" + s.Schluessel, Type: own("type.story"),
		Text: text + noteBody(s.Body), People: s.people("haupt", "neben"), Families: fams}
}

// storyEntry is one entry of geschichten.json (knowledge/STORIES.md §5.3), IDs without at signs.
type storyEntry struct {
	Schluessel  string          `json:"schluessel"`
	Titel       string          `json:"titel"`
	Untertitel  string          `json:"untertitel"`
	Art         string          `json:"art"`
	Warum       []string        `json:"warum"`
	Grundlage   string          `json:"grundlage"`
	ErinnertVon []string        `json:"erinnert_von"`
	Herkunft    string          `json:"herkunft"`
	Gewicht     int             `json:"gewicht"`
	Personen    []entryPerson   `json:"personen"`
	Kanten      []string        `json:"kanten"`
	Familien    []string        `json:"familien"`
	Linien      []string        `json:"linien"`
	Orte        []entryPlace    `json:"orte"`
	Zeit        entryTime       `json:"zeit"`
	Epochen     []string        `json:"epochen"`
	Quellen     []GeneralSource `json:"quellen"`
	Belege      []string        `json:"belege"`
	Bild        *entryPicture   `json:"bild"`
	Verwandt    []string        `json:"verwandt"`
	Kurz        string          `json:"kurz"`
	Woerter     int             `json:"woerter"`
	Status      string          `json:"status"`
	Stand       string          `json:"stand"`
	Text        string          `json:"text"`
	// the language the story is written in, and its finished translations by the code of theirs
	Sprache  string                  `json:"sprache"`
	Sprachen map[string]entryVersion `json:"sprachen,omitempty"`
}

type entryPerson struct {
	ID    string `json:"id"`
	Rolle string `json:"rolle"`
}

type entryPlace struct {
	Ort    string  `json:"ort"`
	Name   string  `json:"name"`
	Jahr   int     `json:"jahr,omitempty"`
	Text   string  `json:"text"`
	Land   string  `json:"land"`
	Region string  `json:"region,omitempty"`
	Lat    float64 `json:"lat"`
	Lon    float64 `json:"lon"`
}

type entryTime struct {
	Von     string `json:"von"`
	Bis     string `json:"bis"`
	VonJahr int    `json:"von_jahr"`
	BisJahr int    `json:"bis_jahr"`
}

type entryPicture struct {
	Datei string `json:"datei"`
	Text  string `json:"text"`
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func (w *StoryWorld) entry(s *Story, related []string) storyEntry {
	e := storyEntry{Schluessel: s.Schluessel, Titel: s.Titel, Untertitel: s.Untertitel, Art: s.Art,
		Warum: orEmpty(s.Warum), Grundlage: s.Grundlage, ErinnertVon: orEmpty(s.ErinnertVon), Herkunft: w.Herkunft(s),
		Gewicht: s.Gewicht, Kanten: orEmpty(s.Kanten), Epochen: orEmpty(s.Epochen), Belege: orEmpty(s.Belege),
		Quellen:  s.Quellen,
		Verwandt: orEmpty(related),
		Kurz:     s.Kurz, Woerter: storyWords(s.Body), Status: s.Status, Stand: s.StandGed,
		Text:     "texte/" + s.Schluessel + ".html",
		Sprache:  lang.Code,
		Personen: []entryPerson{}, Orte: []entryPlace{}, Linien: []string{}}
	for _, t := range s.Translations {
		if t.shown() {
			if e.Sprachen == nil {
				e.Sprachen = map[string]entryVersion{}
			}
			e.Sprachen[t.Sprache] = w.version(s, t)
		}
	}
	if s.Stale {
		e.Status = "veraltet"
	}
	if e.Quellen == nil {
		e.Quellen = []GeneralSource{}
	}
	for _, p := range s.Personen {
		e.Personen = append(e.Personen, entryPerson{ID: p.ID, Rolle: p.Rolle})
	}
	fams, _ := w.storyFamilies(s)
	e.Familien = orEmpty(fams)
	for _, l := range s.Linien {
		e.Linien = append(e.Linien, strings.Trim(l, "@"))
	}
	for _, o := range s.Orte {
		f := w.places[o.Ort]
		land, region := w.placeLand(o.Ort)
		e.Orte = append(e.Orte, entryPlace{Ort: o.Ort, Name: w.placeName(o.Ort), Jahr: o.Jahr, Text: o.Text, Lat: f.Lat, Lon: f.Lon,
			Land: land, Region: region})
	}
	e.Zeit = entryTime{Von: s.Von, Bis: s.Bis, VonJahr: yearOfDate(s.Von), BisJahr: yearOfDate(s.Bis)}
	if len(s.Bilder) > 0 {
		e.Bild = &entryPicture{Datei: "bilder/" + filepath.Base(s.Bilder[0].Datei), Text: s.Bilder[0].Text}
	}
	return e
}

// WriteStories writes build/geschichten: geschichten.json, epochen.json,
// lexikon.json, texte/<schluessel>.html and the pictures, flat under bilder/.
// The texts link the first place they use a word of the lexicon. A finished
// translation becomes texte/<schluessel>.<code>.html; its words are not linked
// to the lexicon, which explains the words of the stories' own language.
func (w *StoryWorld) WriteStories(stories []*Story, lex []*LexEntry, out string) error {
	for _, d := range []string{"texte", "bilder"} {
		if err := os.RemoveAll(filepath.Join(out, d)); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(out, d), 0o755); err != nil {
			return err
		}
	}
	entries := []storyEntry{}
	owner := map[string]string{}
	related := relatedStories(stories)
	used := map[string][]string{}
	for _, s := range stories {
		entries = append(entries, w.entry(s, related[s.Schluessel]))
		body, keys := linkTerms(s.Body, lex, w.names)
		for _, k := range keys {
			used[k] = append(used[k], s.Schluessel)
		}
		if err := os.WriteFile(filepath.Join(out, "texte", s.Schluessel+".html"), []byte(renderMarkdown(body)), 0o644); err != nil {
			return err
		}
		for _, t := range s.Translations {
			if !t.shown() {
				continue
			}
			if err := os.WriteFile(filepath.Join(out, "texte", s.Schluessel+"."+t.Sprache+".html"), []byte(renderMarkdown(t.Body)), 0o644); err != nil {
				return err
			}
		}
		for _, b := range s.Bilder {
			name := filepath.Base(b.Datei)
			if other, ok := owner[name]; ok && other != b.Datei {
				return fmt.Errorf("picture %s: two files with this name (%s and %s)", name, other, b.Datei)
			}
			owner[name] = b.Datei
			if err := copyFile(filepath.Join(w.urkunden, b.Datei), filepath.Join(out, "bilder", name)); err != nil {
				return err
			}
		}
	}
	if err := writeJSON(filepath.Join(out, "epochen.json"), w.epochs); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(out, "lexikon.json"), lexiconJSON(lex, used)); err != nil {
		return err
	}
	return writeJSON(filepath.Join(out, "geschichten.json"), entries)
}

func copyFile(src, dst string) error {
	if src == dst {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
