package main

// A language pack (lang/<code>.md) holds what depends on the language a family's
// stories are written in: the word lists of the story check, the endings of words and
// of names, the letters that fold, the quotation marks, the months, and every text the
// tools write for the family or for the model that writes a story. Kinship words need
// rules, not only words: they are in kinship_<code>.go. The packs are compiled into the
// tool (go:embed), so it finds them wherever it runs.
//
// A pack is Markdown a person can edit. Its sections are "## " headings with the same
// English names in every pack:
//
//	For the writer    prose for the model that writes a story; the tool does not read it
//	list sections     "- entry" lines; a "*" at the end of a word: also with an ending
//	text sections     "- key: text" lines; {name} is filled in, \n is a line break
//	name sections     "- name: text" lines whose names are words of the language (Countries,
//	                  Epoch regions)
//
// What is data format and never shown to the family is in no pack and the same in every
// language: file names, the keys and values of a story's head, identifiers (REFN WIDERLEGT).
// The words of the format that the family sees are the pack's "Format words" (words.go).

import (
	"embed"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"
)

//go:embed lang/*.md
var packFiles embed.FS

const defaultLanguage = "de"

// lang is the language of this run: German, or what -lang says.
var lang = mustLanguage(defaultLanguage)

// The sections of a pack.
const (
	packWriter       = "For the writer"
	packForbidden    = "Forbidden words"
	packNarrative    = "Narrative words"
	packAddress      = "Forms of address"
	packPrivate      = "Private words"
	packDoubt        = "Doubt words"
	packQuantity     = "Quantity words"
	packEndings      = "Word endings"
	packNames        = "Name endings"
	packLetters      = "Letters"
	packQuotes       = "Quotation marks"
	packRegions      = "Region words"
	packPlaces       = "Place words"
	packPhotos       = "Photo words"
	packPortraits    = "Portrait words"
	packCutOuts      = "Cut-out words"
	packCountries    = "Countries"
	packCountryNames = "Country names"
	packEpochs       = "Epoch regions"
	packMonths       = "Months"
	packFacts        = "Facts"
	packDetails      = "Details"
	packLabels       = "Labels"
	packPhrases      = "Phrases"
	packWords        = "Format words"
)

var (
	// packSections are all of them, in the order of a pack.
	packSections = []string{packWriter, packForbidden, packNarrative, packAddress, packPrivate, packDoubt, packQuantity, packEndings, packNames, packLetters,
		packQuotes, packRegions, packPlaces, packPhotos, packPortraits, packCutOuts, packCountries, packCountryNames, packEpochs, packMonths, packFacts, packDetails, packLabels, packPhrases, packWords}
	// packNeeded are the lists a pack cannot leave empty.
	packNeeded = []string{packForbidden, packNarrative, packAddress, packPrivate, packDoubt, packQuotes}
	// packTexts are the sections whose keys are the same in every pack.
	packTexts = []string{packMonths, packFacts, packDetails, packLabels, packPhrases, packWords}
)

// Language is one pack, read.
type Language struct {
	Code string

	forbidden   []wordRule // research words a story must not use, kinship words from a reader's point of view
	private     []wordRule // dramatic and private matters: not in a story that has someone alive at its centre or beside it
	doubt       []wordRule // words of doubt: one of them where a story rests on a chain that is not documented
	quantity    []wordRule // the word after a four-digit number that makes it an amount, not a year
	narrative   []wordRule // a paragraph of a remembered story without a documented year needs one
	address     []wordRule // words that address the reader or speak as the family
	endings     []string   // endings a word of the lexicon may carry in a story, the bare word first
	nameEndings []string   // endings a surname may carry: the genitive or plural s
	fold        *strings.Replacer
	quotes      map[rune]string   // opening quotation mark -> the marks that close it
	regionWords []string          // what a tree writes before a region and readers leave out
	placeWords  map[string]bool   // folded words of a place name that say nothing about the place
	photoWords  []string          // lower case: what tells a photograph in a file name or a title
	portraits   []string          // lower case: what tells a picture of one person (the booklet, the poster)
	cutOuts     []string          // lower case: what tells a cut-out or a cover, a part of a document
	countries   map[string]string // a country of today as it follows "in" (German: der Slowakei)
	// a state by its two-letter code: what this language calls it, the usual name first
	countryNames map[string][]string
	regions      map[string][]string // a region of epochs.tsv -> the states of today it covers; "*" everyone
	texts        map[string]map[string]string
	kin          kinshipWords
}

// languageCodes lists the languages there is a pack for.
func languageCodes() []string {
	files, _ := packFiles.ReadDir("lang")
	var out []string
	for _, f := range files {
		if code, ok := strings.CutSuffix(f.Name(), ".md"); ok {
			out = append(out, code)
		}
	}
	sort.Strings(out)
	return out
}

// loadLanguage reads the pack of a language and holds it against the German one, so
// that no pack silently lacks a text.
func loadLanguage(code string) (*Language, error) {
	l, err := readPack(code)
	if err != nil || code == defaultLanguage {
		return l, err
	}
	ref, err := readPack(defaultLanguage)
	if err != nil {
		return nil, err
	}
	if err := l.lacks(ref); err != nil {
		return nil, fmt.Errorf("lang/%s.md: %w", code, err)
	}
	return l, nil
}

// lacks names the texts the reference pack has and this one does not.
func (l *Language) lacks(ref *Language) error {
	for _, sec := range packTexts {
		var missing []string
		for key := range ref.texts[sec] {
			if l.texts[sec][key] == "" {
				missing = append(missing, key)
			}
		}
		if len(missing) > 0 {
			sort.Strings(missing)
			return fmt.Errorf("section \"## %s\" has no text for %s (lang/%s.md has them)", sec, strings.Join(missing, ", "), ref.Code)
		}
	}
	return nil
}

func mustLanguage(code string) *Language {
	l, err := loadLanguage(code)
	if err != nil {
		panic(err)
	}
	return l
}

func readPack(code string) (*Language, error) {
	md, err := packFiles.ReadFile(path.Join("lang", code+".md"))
	if err != nil {
		return nil, fmt.Errorf("unknown language %q: there are packs for %s (tools/lang/<code>.md)", code, strings.Join(languageCodes(), ", "))
	}
	l, err := parsePack(string(md))
	if err != nil {
		return nil, fmt.Errorf("lang/%s.md: %w", code, err)
	}
	l.Code = code
	if l.kin = kinships[code]; l.kin == nil {
		return nil, fmt.Errorf("language %q has a pack but no kinship rules (tools/kinship_%s.go)", code, code)
	}
	return l, nil
}

// parsePack reads the sections of a pack.
func parsePack(md string) (*Language, error) {
	raw := map[string][]string{}
	for _, s := range mdSections(md) {
		if s.level != 2 {
			continue
		}
		if !contains(packSections, s.title) {
			return nil, fmt.Errorf("unknown section \"## %s\" (a pack has: %s)", s.title, strings.Join(packSections, ", "))
		}
		if _, twice := raw[s.title]; twice {
			return nil, fmt.Errorf("section \"## %s\" is there twice", s.title)
		}
		raw[s.title] = []string{}
		if s.title == packWriter {
			continue
		}
		for _, line := range s.lines {
			if e, ok := strings.CutPrefix(strings.TrimSpace(line), "- "); ok && strings.TrimSpace(e) != "" {
				raw[s.title] = append(raw[s.title], strings.TrimSpace(e))
			}
		}
	}
	for _, name := range packSections {
		if _, ok := raw[name]; !ok {
			return nil, fmt.Errorf("section \"## %s\" is missing", name)
		}
	}
	for _, name := range packNeeded {
		if len(raw[name]) == 0 {
			return nil, fmt.Errorf("section \"## %s\" is empty", name)
		}
	}

	l := &Language{quotes: map[rune]string{}, placeWords: map[string]bool{}, texts: map[string]map[string]string{}}
	list := func(name string) []string {
		var out []string
		for _, e := range raw[name] {
			if e = trimListWord(e); e != "" {
				out = append(out, e)
			}
		}
		return out
	}
	l.forbidden = wordRules(list(packForbidden))
	l.narrative = wordRules(list(packNarrative))
	l.address = wordRules(list(packAddress))
	l.private = wordRules(list(packPrivate))
	l.doubt = wordRules(list(packDoubt))
	l.quantity = wordRules(list(packQuantity))

	letters, err := packPairs(packLetters, raw[packLetters])
	if err != nil {
		return nil, err
	}
	var pairs []string
	for _, k := range sortedTexts(letters) {
		pairs = append(pairs, strings.ToLower(k), letters[k])
	}
	l.fold = strings.NewReplacer(pairs...)

	l.endings = []string{""}
	for _, e := range list(packEndings) {
		l.endings = append(l.endings, strings.TrimPrefix(e, "-"))
	}
	for _, e := range list(packNames) {
		l.nameEndings = append(l.nameEndings, l.foldName(strings.TrimPrefix(e, "-")))
	}
	for _, e := range raw[packQuotes] {
		marks := strings.Fields(e)
		if len(marks) < 2 || utf8.RuneCountInString(marks[0]) != 1 {
			return nil, fmt.Errorf("section \"## %s\": %q, expected the opening mark and the marks that close it, e.g. \"- „ “\"", packQuotes, e)
		}
		open, _ := utf8.DecodeRuneInString(marks[0])
		l.quotes[open] = strings.Join(marks[1:], "")
	}
	l.regionWords = list(packRegions)
	for _, e := range list(packPlaces) {
		l.placeWords[l.foldName(e)] = true
	}
	for _, e := range list(packPhotos) {
		l.photoWords = append(l.photoWords, strings.ToLower(e))
	}
	for _, e := range list(packPortraits) {
		l.portraits = append(l.portraits, strings.ToLower(e))
	}
	for _, e := range list(packCutOuts) {
		l.cutOuts = append(l.cutOuts, strings.ToLower(e))
	}
	if l.countries, err = packWordPairs(packCountries, raw[packCountries]); err != nil {
		return nil, err
	}
	named, err := packPairs(packCountryNames, raw[packCountryNames])
	if err != nil {
		return nil, err
	}
	l.countryNames = map[string][]string{}
	for code, names := range named {
		for _, n := range strings.Split(names, ",") {
			if n = strings.TrimSpace(n); n != "" {
				l.countryNames[code] = append(l.countryNames[code], n)
			}
		}
	}
	regions, err := packWordPairs(packEpochs, raw[packEpochs])
	if err != nil {
		return nil, err
	}
	l.regions = map[string][]string{}
	for region, states := range regions {
		for _, st := range strings.Split(states, ",") {
			if st = strings.TrimSpace(st); st != "" {
				l.regions[strings.ToLower(region)] = append(l.regions[strings.ToLower(region)], strings.ToLower(st))
			}
		}
	}
	for _, name := range packTexts {
		if l.texts[name], err = packPairs(name, raw[name]); err != nil {
			return nil, err
		}
	}
	for key := range l.texts[packLabels] {
		if _, both := l.texts[packPhrases][key]; both {
			return nil, fmt.Errorf("%s is a label and a phrase", key)
		}
	}
	return l, nil
}

// trimListWord takes the marks off an entry of a word list that only set it off.
func trimListWord(e string) string {
	return strings.Trim(strings.TrimSpace(e), "`„“\"")
}

// packWordPairs reads the "name: text" entries of a section whose names are words of the
// language and may hold spaces ("Vereinigte Staaten: den Vereinigten Staaten").
func packWordPairs(section string, entries []string) (map[string]string, error) {
	out := map[string]string{}
	for _, e := range entries {
		name, text, ok := strings.Cut(e, ":")
		name, text = strings.TrimSpace(name), strings.TrimSpace(text)
		if !ok || name == "" || text == "" {
			return nil, fmt.Errorf("section \"## %s\": %q, expected \"- name: text\"", section, e)
		}
		out[name] = text
	}
	return out, nil
}

// packPairs reads the "key: text" entries of a section.
func packPairs(section string, entries []string) (map[string]string, error) {
	out := map[string]string{}
	for _, e := range entries {
		key, text, ok := strings.Cut(e, ":")
		key, text = strings.TrimSpace(key), strings.TrimSpace(text)
		if !ok || key == "" || text == "" || strings.ContainsAny(key, " \t") {
			return nil, fmt.Errorf("section \"## %s\": %q, expected \"- key: text\"", section, e)
		}
		if _, twice := out[key]; twice {
			return nil, fmt.Errorf("section \"## %s\": %s is there twice", section, key)
		}
		out[key] = strings.ReplaceAll(text, `\n`, "\n")
	}
	return out, nil
}

func sortedTexts(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// wordRules turns the entries of a word list into rules, each once.
func wordRules(entries []string) []wordRule {
	return addWordRules(nil, entries)
}

// addWordRules adds the entries that are not among the rules yet.
func addWordRules(rules []wordRule, entries []string) []wordRule {
	for _, e := range entries {
		r := wordRule{text: strings.ToLower(strings.TrimSuffix(e, "*")), prefix: strings.HasSuffix(e, "*"), show: e}
		known := false
		for _, o := range rules {
			known = known || (o.text == r.text && o.prefix == r.prefix)
		}
		if !known && r.text != "" {
			rules = append(rules, r)
		}
	}
	return rules
}

// text is a label or a phrase of the pack, the pairs (name, value, …) filled in for {name}.
func (l *Language) text(key string, pairs ...string) string {
	s, ok := l.texts[packPhrases][key]
	if !ok {
		if s, ok = l.texts[packLabels][key]; !ok {
			panic(fmt.Sprintf("lang/%s.md has no label or phrase %q", l.Code, key))
		}
	}
	if len(pairs) == 0 {
		return s
	}
	fill := make([]string, len(pairs))
	for i, p := range pairs {
		fill[i] = p
		if i%2 == 0 {
			fill[i] = "{" + p + "}"
		}
	}
	return strings.NewReplacer(fill...).Replace(s)
}

// tx is a label or a phrase in the language of this run.
func tx(key string, pairs ...string) string { return lang.text(key, pairs...) }

// tagged is the text of a section for a GEDCOM tag or word, or the tag itself.
func (l *Language) tagged(section, tag string) string {
	if s, ok := l.texts[section][tag]; ok {
		return s
	}
	return tag
}

// fact is the word for a fact of the tree ("BIRT": birth), detail the one for a line
// below a fact ("CAUS": cause).
func (l *Language) fact(tag string) string   { return l.tagged(packFacts, tag) }
func (l *Language) detail(tag string) string { return l.tagged(packDetails, tag) }

// foldName makes names comparable in this language: Jäger = Jaeger, Muñoz = Munoz.
func (l *Language) foldName(s string) string {
	return l.fold.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// nameStem finds a folded word among the names when it carries one of the endings a
// surname takes in this language ("Lindners", "die Neumanns").
func (l *Language) nameStem(word string, names map[string]bool) (string, bool) {
	for _, e := range l.nameEndings {
		if s, ok := strings.CutSuffix(word, e); ok && e != "" && names[s] {
			return s, true
		}
	}
	return "", false
}

// isPhoto tells a photograph by a word in a file name or a title.
func (l *Language) isPhoto(s string) bool { return containsAny(strings.ToLower(s), l.photoWords) }

// isPortrait tells a picture of one person by a word in a file name or a title.
func (l *Language) isPortrait(s string) bool { return containsAny(strings.ToLower(s), l.portraits) }

// isCutOut tells a cut-out or a cover, a part of a document and no photo of a person.
func (l *Language) isCutOut(s string) bool { return containsAny(strings.ToLower(s), l.cutOuts) }

func containsAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// countryIn is a country as it follows "in" (German "in der Slowakei"); a country
// without an entry stays as it is.
func (l *Language) countryIn(country string) string {
	if s, ok := l.countries[country]; ok {
		return s
	}
	return country
}

// folder is the language pack of the research folder while a page is made for readers of another
// language (lang is theirs then). The tree and epochs.tsv are written in the folder's words: what
// is asked of those words is asked of this pack. nil: the folder's language is lang.
var folder *Language

func folderLang() *Language {
	if folder != nil {
		return folder
	}
	return lang
}

var (
	packsOnce sync.Once
	packs     []*Language
)

// allPacks are the packs of every language, in the order of their codes.
func allPacks() []*Language {
	packsOnce.Do(func() {
		for _, code := range languageCodes() {
			if l, err := readPack(code); err == nil {
				packs = append(packs, l)
			}
		}
	})
	return packs
}

// countryName is a state as this language calls it, whatever language the tree writes it in
// ("España" in a German booklet is "Spanien"). A name this language uses itself stays as it is
// written, and so does one no pack knows.
func (l *Language) countryName(name string) string {
	want := strings.ToLower(strings.TrimSpace(name))
	if want == "" {
		return name
	}
	for _, own := range l.countryNames {
		for _, n := range own {
			if strings.ToLower(n) == want {
				return name
			}
		}
	}
	for _, p := range allPacks() {
		codes := make([]string, 0, len(p.countryNames))
		for code := range p.countryNames {
			codes = append(codes, code)
		}
		sort.Strings(codes)
		for _, code := range codes {
			for _, n := range p.countryNames[code] {
				if strings.ToLower(n) == want && len(l.countryNames[code]) > 0 {
					return l.countryNames[code][0]
				}
			}
		}
	}
	return name
}

// regionCovers tells whether a region of epochs.tsv concerns people born in a
// country of today: the region names the country ("Ostdeutschland" names
// Deutschland), the pack lists the country under the region (a former state),
// or the region covers everyone ("*").
func (l *Language) regionCovers(region, country string) bool {
	r, c := strings.ToLower(region), strings.ToLower(country)
	if c != "" && strings.Contains(r, c) {
		return true
	}
	for _, st := range l.regions[r] {
		if st == "*" || st == c {
			return true
		}
	}
	return false
}
