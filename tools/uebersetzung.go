package main

// Translations (geschichten/<schluessel>.<code>.md): a story in another language
// than the one the stories are written in. A translation carries the words of a
// story and nothing else: title, subtitle, opening, the notes at its places, the
// captions of its pictures, the text. Everything a story is anchored at stays in
// the story's own file, and the translation is held to it:
//
//	head       its story exists, its language is another one and has a pack, places and pictures are the story's
//	years      every year of the text hangs on an anchor of the story
//	names      every surname of the tree in the text belongs to a person the story anchors
//	words      no research words, no address of the reader, by the pack of the translation's language
//	shape      the story's pictures in the story's order, its paragraphs, links only to stories
//	staleness  the words of the story changed since stand.original: the translation is left out, and that
//	           is all that is said about it until it is brought up to the story
//
// A translation follows its story: without a status of its own it is shown wherever the
// story is; "status: entwurf" holds it back until someone has read it. For the app a
// translation that is not held back and not stale becomes an entry of the story's
// "sprachen" in geschichten.json and a text texte/<schluessel>.<code>.html.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	// <schluessel>.<code>.md, the code as the app writes its languages: en, pt-BR, zh-Hans
	translationFileRe = regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)*)\.([a-z]{2,3}(?:-[A-Z][A-Za-z]{1,3})?)\.md$`)
	translationKeys   = []string{"schluessel", "sprache", "titel", "untertitel", "herkunft", "kurz", "orte", "bilder", "stand", "status"}
	translationNeeds  = []string{"schluessel", "sprache", "titel", "untertitel", "kurz", "stand"}
	translationStates = []string{"entwurf", "fertig"}
)

// Translation is one file geschichten/<schluessel>.<code>.md.
type Translation struct {
	File       string
	Schluessel string // of the story it translates
	Sprache    string // en, pt-BR
	Titel      string
	Untertitel string
	Herkunft   string // only where the story writes its own: the same note in this language
	Kurz       string
	Orte       []StoryPlace   // the notes at places of the story: ort, text, and jahr where the story names the place twice
	Bilder     []StoryPicture // the captions of pictures of the story: datei as in the story, text
	Stand      string         // originalState of the story when the translation was made
	Status     string         // "" = the story's: shown wherever the story is; entwurf holds it back
	Body       string
	BodyLine   int

	Stale bool // set by the check: the words of the story changed since Stand
}

// translationFile tells a translation by its file name: the story's key and the code of the language.
func translationFile(name string) (key, code string, ok bool) {
	m := translationFileRe.FindStringSubmatch(name)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// ParseTranslation reads one translation file. It is nil only when the head cannot be read at all.
func ParseTranslation(file, src string) (*Translation, []Finding) {
	d := &headDecoder{file: file}
	head, body, bodyLine, err := parseFrontmatter(src)
	if err != nil {
		d.bad(0, "%v", err)
		return nil, d.fs
	}
	t := &Translation{File: file, Body: body, BodyLine: bodyLine}
	m := head.Map
	line := func(key string) int {
		if n := m[key]; n != nil {
			return n.Line
		}
		return 2
	}
	for _, k := range head.Keys {
		if !contains(translationKeys, k) {
			d.bad(m[k].Line, "unknown field %s: a translation carries only the words of its story (%s); everything else is in the story's own file",
				k, strings.Join(translationKeys, ", "))
		}
	}
	for _, k := range translationNeeds {
		if n := m[k]; n == nil || (n.Kind == yScalar && n.Str == "") {
			d.bad(line(k), "%s is missing", k)
		}
	}
	key, code, _ := translationFile(filepath.Base(file))
	if t.Schluessel = d.scalar(m["schluessel"], "schluessel"); t.Schluessel != "" && t.Schluessel != key {
		d.bad(line("schluessel"), "schluessel %s does not match the file name %s", t.Schluessel, filepath.Base(file))
	}
	if t.Sprache = d.scalar(m["sprache"], "sprache"); t.Sprache != "" && t.Sprache != code {
		d.bad(line("sprache"), "sprache %s does not match the file name %s", t.Sprache, filepath.Base(file))
	}
	t.Titel = d.scalar(m["titel"], "titel")
	t.Untertitel = d.scalar(m["untertitel"], "untertitel")
	t.Herkunft = d.scalar(m["herkunft"], "herkunft")
	t.Kurz = d.scalar(m["kurz"], "kurz")
	for _, n := range d.list(m["orte"], "orte") {
		om := d.mapOf(n, "orte", "ort", "jahr", "text")
		p := StoryPlace{Ort: d.scalar(om["ort"], "orte.ort"), Text: d.scalar(om["text"], "orte.text")}
		if p.Ort == "" || p.Text == "" {
			d.bad(n.Line, "orte: every place needs ort and text")
		}
		if j := d.scalar(om["jahr"], "orte.jahr"); j != "" {
			y, err := strconv.Atoi(j)
			if err != nil || len(j) != 4 {
				d.bad(n.Line, "orte: jahr %q, expected a year", j)
			}
			p.Jahr = y
		}
		t.Orte = append(t.Orte, p)
	}
	for _, n := range d.list(m["bilder"], "bilder") {
		bm := d.mapOf(n, "bilder", "datei", "text")
		p := StoryPicture{Datei: d.scalar(bm["datei"], "bilder.datei"), Text: d.scalar(bm["text"], "bilder.text")}
		if p.Datei == "" || p.Text == "" {
			d.bad(n.Line, "bilder: every picture needs datei and text")
		}
		t.Bilder = append(t.Bilder, p)
	}
	if n := m["stand"]; n != nil {
		sm := d.mapOf(n, "stand", "original")
		if t.Stand = d.scalar(sm["original"], "stand.original"); t.Stand == "" {
			d.bad(n.Line, "stand.original is missing (the state of the story the translation was made from; make stories-check names it)")
		}
	}
	if n := m["status"]; n != nil {
		t.Status = d.scalar(n, "status")
		d.oneOf(n, "status", t.Status, translationStates)
	}
	if strings.TrimSpace(body) == "" {
		d.bad(bodyLine, "the text is missing")
	}
	return t, d.fs
}

// ReadTranslations reads every translation of a directory, in file order, unchecked: the
// findings are those of the heads, and of files that are neither a story nor a translation.
func ReadTranslations(dir string) ([]*Translation, []Finding, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	var out []*Translation
	var fs []Finding
	for _, f := range files {
		name := filepath.Base(f)
		if isStoryFile(name) {
			continue
		}
		if _, _, ok := translationFile(name); !ok {
			fs = append(fs, Finding{File: name, Kind: kindError, Text: "a story is <schluessel>.md, a translation <schluessel>.<code>.md (the code of a language: en, es, pt-BR)"})
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		t, pf := ParseTranslation(name, string(b))
		fs = append(fs, pf...)
		if t != nil {
			out = append(out, t)
		}
	}
	return out, fs, nil
}

// isStoryFile tells a story's file from a translation's: a key has no dot.
func isStoryFile(name string) bool {
	return !strings.Contains(strings.TrimSuffix(name, ".md"), ".")
}

// originalState is a short name for the words of a story: its title, subtitle, opening, the notes at
// its places, the captions of its pictures and its text. A translation names the state it was made
// from (stand.original); when the words change, the state does, and the translation is stale. What a
// story is anchored at is not part of it: a moved anchor changes no word.
func originalState(s *Story) string {
	parts := []string{s.Titel, s.Untertitel, s.Kurz}
	for _, o := range s.Orte {
		parts = append(parts, o.Text)
	}
	for _, b := range s.Bilder {
		parts = append(parts, b.Text)
	}
	parts = append(parts, strings.TrimSpace(s.Body))
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])[:12]
}

// originalStateOf is the state of the story <key> in a stories folder, for the head of a new
// translation (stand.original).
func originalStateOf(dir, key string) (string, error) {
	if !storyKeyRe.MatchString(key) {
		return "", fmt.Errorf("%q is no schluessel of a story (a-z, 0-9, hyphens)", key)
	}
	b, err := os.ReadFile(filepath.Join(dir, key+".md"))
	if err != nil {
		return "", fmt.Errorf("no story %s in %s", key, dir)
	}
	s, fs := ParseStory(key+".md", string(b))
	if s == nil {
		return "", fmt.Errorf("%s.md cannot be read: %v", key, fs)
	}
	return originalState(s), nil
}

// packFor is the language pack a translation is checked with: that of its language, or of the
// language its code is a region of (en-GB is checked with en).
func packFor(code string) (*Language, error) {
	l, err := loadLanguage(code)
	if err != nil {
		if primary, _, region := strings.Cut(code, "-"); region {
			return loadLanguage(primary)
		}
	}
	return l, err
}

// withLanguage runs f with another language pack in place of the one of the stories.
func withLanguage(l *Language, f func()) {
	old := lang
	lang = l
	defer func() { lang = old }()
	f()
}

// pictureTargets are the pictures a text shows, in order.
func pictureTargets(body string) []string {
	var out []string
	for _, m := range imageLinkRe.FindAllStringSubmatch(body, -1) {
		out = append(out, m[2])
	}
	return out
}

func listOrNone(list []string) string {
	if len(list) == 0 {
		return "none"
	}
	return strings.Join(list, ", ")
}

// CheckTranslation runs every probe on a translation that ParseTranslation could read, against
// its story (stories: by schluessel). It sets Stale.
func (w *StoryWorld) CheckTranslation(t *Translation, stories map[string]*Story) []Finding {
	var fs []Finding
	add := func(kind string, line int, format string, a ...any) {
		fs = append(fs, Finding{File: t.File, Line: line, Kind: kind, Text: fmt.Sprintf(format, a...)})
	}
	s := stories[t.Schluessel]
	if s == nil {
		add(kindError, 0, "no story %s: a translation lies beside its story, geschichten/%s.md", t.Schluessel, t.Schluessel)
		return fs
	}
	if t.Sprache == lang.Code {
		add(kindError, 0, "sprache %s is the language the stories are written in (LANGUAGE in config.mk): a translation is in another one", t.Sprache)
		return fs
	}
	pack, err := packFor(t.Sprache)
	if err != nil {
		add(kindError, 0, "sprache %s: no language pack tools/lang/%s.md, so the words of this translation cannot be checked (packs: %s)",
			t.Sprache, t.Sprache, strings.Join(languageCodes(), ", "))
		return fs
	}

	// A story that changed since leaves its translation behind: that is all there is to say. What
	// the translation lacks or still has (a picture, a paragraph, a year) is judged once it is
	// brought up, so that changing a story never fails on its translations.
	if now := originalState(s); t.Stand != "" && t.Stand != now {
		t.Stale = true
		add(kindStale, 0, "the story changed since this translation was made (stand.original %s, now %s): bring the translation up to the story, then set stand.original: %s; until then the app shows the story without it",
			t.Stand, now, now)
		return fs
	}

	// the notes and captions belong to places and pictures the story has
	for _, o := range t.Orte {
		found, sameOrt := false, 0
		for _, so := range s.Orte {
			if so.Ort == o.Ort {
				sameOrt++
				found = found || o.Jahr == 0 || so.Jahr == o.Jahr
			}
		}
		switch {
		case !found && o.Jahr != 0:
			add(kindError, 0, "orte: %s %d is not a place of the story", o.Ort, o.Jahr)
		case !found:
			add(kindError, 0, "orte: %s is not a place of the story", o.Ort)
		case sameOrt > 1 && o.Jahr == 0:
			add(kindError, 0, "orte: the story names %s %d times: say which with jahr", o.Ort, sameOrt)
		}
	}
	for _, b := range t.Bilder {
		found := false
		for _, sb := range s.Bilder {
			found = found || sb.Datei == b.Datei
		}
		if !found {
			add(kindError, 0, "bilder: %s is not a picture of the story", b.Datei)
		}
	}

	if s.Herkunft != "" && t.Herkunft == "" {
		add(kindWarning, 0, "herkunft: the story says in its own words where it comes from; without herkunft here, readers of this translation get that sentence in the language of the story")
	}

	// the text, read as the story's: its anchors decide which years and names may stand in it
	view := *s
	view.File, view.Body, view.BodyLine = t.File, t.Body, t.BodyLine
	families, _ := w.storyFamilies(s)
	w.checkYears(&view, w.allowedYears(s, families), add)
	withLanguage(pack, func() {
		w.checkNames(&view, add)
		w.checkGiven(&view, add)
		checkWordRules(&view, pack.forbidden, add)
	})
	if n := storyWords(t.Body); n > maxStoryWords {
		add(kindError, 0, "%d words: more than %d are two stories", n, maxStoryWords)
	}

	// the shape of the story: its pictures in its order, its paragraphs, links only to stories
	if got, want := pictureTargets(t.Body), pictureTargets(s.Body); strings.Join(got, "\n") != strings.Join(want, "\n") {
		add(kindError, 0, "pictures: the translation shows %s, the story %s: the same pictures in the same order, only the words under them are translated",
			listOrNone(got), listOrNone(want))
	}
	if got, want := len(paragraphs(t.Body)), len(paragraphs(s.Body)); got != want {
		add(kindWarning, 0, "%d paragraphs, the story has %d: a translation follows its story paragraph by paragraph", got, want)
	}
	for _, l := range textLinks(t.Body) {
		k, ok := strings.CutPrefix(l.target, storyLinkPrefix)
		switch {
		case !ok || !storyKeyRe.MatchString(k) || l.text == "":
			add(kindError, view.lineAt(l.off), "link %s: in the text only [text](G:<schluessel>) to another story", l.target)
		case k == s.Schluessel:
			add(kindError, view.lineAt(l.off), "link to G:%s: a story does not link itself", k)
		case stories[k] == nil:
			add(kindError, view.lineAt(l.off), "link to G:%s: no story with this schluessel", k)
		}
	}

	return fs
}

// --- what readers see ---

// entryVersion is one translation of a story in geschichten.json: an entry of "sprachen", by the code of its language.
type entryVersion struct {
	Titel      string          `json:"titel"`
	Untertitel string          `json:"untertitel,omitempty"`
	Herkunft   string          `json:"herkunft,omitempty"`
	Kurz       string          `json:"kurz,omitempty"`
	Woerter    int             `json:"woerter"`
	Text       string          `json:"text"`
	Bild       *versionPicture `json:"bild,omitempty"`
	Orte       []versionPlace  `json:"orte,omitempty"`
}

type versionPicture struct {
	Text string `json:"text"`
}

type versionPlace struct {
	Ort  string `json:"ort"`
	Jahr int    `json:"jahr,omitempty"`
	Text string `json:"text"`
}

// shown tells whether the app gets a translation: not held back as a draft, and made from the
// story as it is. Whether a reader sees it then is decided by the status of its story.
func (t *Translation) shown() bool { return t.Status != "entwurf" && !t.Stale }

// version is a translation as the app gets it. Where the story's note on its origin is made from
// the family's sources, it is made in the language of the translation.
func (w *StoryWorld) version(s *Story, t *Translation) entryVersion {
	v := entryVersion{Titel: t.Titel, Untertitel: t.Untertitel, Kurz: t.Kurz, Woerter: storyWords(t.Body),
		Text: "texte/" + s.Schluessel + "." + t.Sprache + ".html"}
	if v.Herkunft = t.Herkunft; v.Herkunft == "" && s.Herkunft == "" {
		if pack, err := packFor(t.Sprache); err == nil {
			withLanguage(pack, func() { v.Herkunft = w.Herkunft(s) })
		}
	}
	if len(s.Bilder) > 0 {
		for _, b := range t.Bilder {
			if b.Datei == s.Bilder[0].Datei {
				v.Bild = &versionPicture{Text: b.Text}
			}
		}
	}
	for _, o := range t.Orte {
		v.Orte = append(v.Orte, versionPlace{Ort: o.Ort, Jahr: o.Jahr, Text: o.Text})
	}
	return v
}

// --- a booklet for readers of another language ---

// translationFor is the finished translation a reader of the language `code` gets: one into that
// language and region, else into the language as such, else into another region of it. nil
// without one.
func (s *Story) translationFor(code string) *Translation {
	primary, _, _ := strings.Cut(code, "-")
	var same, kin *Translation
	for _, t := range s.Translations {
		if !t.shown() {
			continue
		}
		switch tp, _, _ := strings.Cut(t.Sprache, "-"); {
		case t.Sprache == code:
			return t
		case t.Sprache == primary && same == nil:
			same = t
		case tp == primary && kin == nil:
			kin = t
		}
	}
	if same != nil {
		return same
	}
	return kin
}

// forReader gives the stories as a reader of the language `code` gets them in a booklet (`pack`:
// the pack of that language): where a story has a finished translation, its words are the
// translation's (title, subtitle, opening, text, the notes at its places, the captions of its
// pictures, the sentence on where it comes from); everything it is anchored at stays. A story
// without one is left as it was written, with that sentence in its own language. The stories
// themselves are not changed. Called with the stories' own language in place.
func (w *StoryWorld) forReader(stories []*Story, code string, pack *Language) []*Story {
	out := make([]*Story, len(stories))
	for i, s := range stories {
		c := *s
		out[i] = &c
		t := s.translationFor(code)
		if t == nil {
			c.Herkunft = w.Herkunft(s)
			continue
		}
		c.Titel, c.Untertitel, c.Kurz, c.Body, c.BodyLine, c.TextLang = t.Titel, t.Untertitel, t.Kurz, t.Body, t.BodyLine, t.Sprache
		if c.Herkunft = t.Herkunft; c.Herkunft == "" {
			// (a sentence the story wrote in its own words stays; one made from its sources is made in this language)
			withLanguage(pack, func() { c.Herkunft = w.Herkunft(s) })
		}
		c.Orte = append([]StoryPlace(nil), s.Orte...)
		for j, o := range c.Orte {
			for _, to := range t.Orte {
				if to.Ort == o.Ort && (to.Jahr == 0 || to.Jahr == o.Jahr) {
					c.Orte[j].Text = to.Text
				}
			}
		}
		c.Bilder = append([]StoryPicture(nil), s.Bilder...)
		for j, b := range c.Bilder {
			for _, tb := range t.Bilder {
				if tb.Datei == b.Datei {
					c.Bilder[j].Text = tb.Text
				}
			}
		}
	}
	return out
}
