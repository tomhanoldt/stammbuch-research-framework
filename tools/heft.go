package main

// The booklet's stories: those the app shows a relative under "My stories"
// (its docs/operations.md, "Geschichten"), in the order its reading mode leads
// through them, set for paper. Links to other stories of the booklet point to
// their number, words of the lexicon to the dictionary at the end; the
// pictures go next to the page, made smaller.

import (
	"fmt"
	"html/template"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	storyPictureSize = 1600 // pixels on the longer side, for a picture in the booklet
	portraitSize     = 360
)

// OwnPeople are a relative's own people as the app's "My stories" takes them
// (its stories.js own(), graph.js scope() with brothers and sisters): the
// person, all ancestors and descendants, the partners of the person and of
// the descendants, and the brothers and sisters, half ones too, of the person
// and of every ancestor. Parents are the family a person's link resolves to;
// a rejected candidate or helper person is nobody's family.
func (t *Tree) OwnPeople(root string) map[string]bool {
	mine := map[string]bool{}
	if !t.countsAsFamily(root) {
		return mine
	}
	parents := func(id string) []string {
		f := t.Families[t.People[id].FamC]
		if f == nil {
			return nil
		}
		var out []string
		for _, p := range []string{f.Husband, f.Wife} {
			if t.countsAsFamily(p) {
				out = append(out, p)
			}
		}
		return out
	}
	children := func(id string) []string {
		var out []string
		for _, fid := range t.People[id].FamS {
			if f := t.Families[fid]; f != nil {
				for _, c := range f.Children {
					if t.countsAsFamily(c) {
						out = append(out, c)
					}
				}
			}
		}
		return out
	}
	walk := func(next func(string) []string) []string {
		var out []string
		seen := map[string]bool{root: true}
		for stack := []string{root}; len(stack) > 0; {
			id := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, n := range next(id) {
				if !seen[n] {
					seen[n] = true
					out = append(out, n)
					stack = append(stack, n)
				}
			}
		}
		return out
	}
	ancestors, descendants := walk(parents), walk(children)
	mine[root] = true
	for _, id := range append(append([]string{}, ancestors...), descendants...) {
		mine[id] = true
	}
	for _, id := range append([]string{root}, descendants...) {
		for _, s := range t.spousesOf(id) {
			if t.countsAsFamily(s) {
				mine[s] = true
			}
		}
	}
	for _, id := range append([]string{root}, ancestors...) {
		for _, p := range parents(id) {
			for _, c := range children(p) {
				mine[c] = true
			}
		}
	}
	return mine
}

// isEra is a picture of a time: art zeit with epochs (stories.js isEra).
func isEra(s *Story) bool { return s.Art == "zeit" && len(s.Epochen) > 0 }

func storyYears(s *Story) (von, bis int, ok bool) {
	von, bis = yearOfDate(s.Von), yearOfDate(s.Bis)
	if s.Bis == "" {
		bis = von
	}
	return von, bis, von > 0 && bis > 0
}

// readingOrder is what the reading mode of "My stories" leads through (the
// app's stories.js chosen() and reading()): the finished stories with one of
// the own people at the centre or beside it, ordered by the year they begin, of
// one year the weightier first, stories without years last; and the pictures
// of the times they name, each right before the first story of its epochs.
func readingOrder(stories []*Story, mine map[string]bool) []*Story {
	var tales, eras []*Story
	times := map[string]bool{}
	for _, s := range stories {
		if s.Status != "fertig" || s.Stale || isEra(s) {
			continue
		}
		for _, p := range s.Personen {
			if p.Rolle != "genannt" && mine[p.ID] {
				tales = append(tales, s)
				for _, e := range s.Epochen {
					times[e] = true
				}
				break
			}
		}
	}
	for _, s := range stories {
		if s.Status != "fertig" || s.Stale || !isEra(s) {
			continue
		}
		for _, e := range s.Epochen {
			if times[e] {
				eras = append(eras, s)
				break
			}
		}
	}
	byTime := func(list []*Story) {
		sort.SliceStable(list, func(i, j int) bool {
			a, b := list[i], list[j]
			av, ab, aok := storyYears(a)
			bv, bb, bok := storyYears(b)
			switch {
			case aok != bok:
				return aok
			case aok && av != bv:
				return av < bv
			case aok && a.Gewicht != b.Gewicht:
				return a.Gewicht > b.Gewicht
			case aok && ab != bb:
				return ab < bb
			}
			return foldName(a.Titel) < foldName(b.Titel)
		})
	}
	byTime(tales)
	byTime(eras)
	before := map[*Story][]*Story{}
	for _, e := range eras {
		for _, s := range tales {
			if sharesEpoch(s, e) {
				before[s] = append(before[s], e)
				break
			}
		}
	}
	var out []*Story
	for _, s := range tales {
		out = append(out, before[s]...)
		out = append(out, s)
	}
	return out
}

func sharesEpoch(a, b *Story) bool {
	for _, e := range a.Epochen {
		if contains(b.Epochen, e) {
			return true
		}
	}
	return false
}

// --- the stories as the booklet sets them ---

// HeftStory is one story of the booklet.
type HeftStory struct {
	Num                       int
	Key                       string
	Era                       bool // a picture of a time
	Title, Subtitle, Herkunft string
	When                      string // "1930–1932"
	Epochs                    []string
	Lead                      *HeftPicture // a picture of the head the text does not show
	Body                      template.HTML
	After                     []HeftPicture
	Places                    []string
	Further                   []HeftRef // Weiterlesen
	Sources                   []GeneralSource
}

// HeftPicture is a picture with its caption.
type HeftPicture struct{ Src, Text string }

// HeftRef points to a story of the booklet.
type HeftRef struct {
	Num        int
	Key, Title string
}

// HeftWord is one entry of the dictionary.
type HeftWord struct {
	Key, Word string
	Text      template.HTML
	In        []HeftRef
}

// heftBuilder sets the stories: the lexicon and the tree's names to link the
// words, where a story comes from, place names, and the pictures.
type heftBuilder struct {
	lex      []*LexEntry
	names    *names
	herkunft func(*Story) string
	place    func(id string) string
	// picture makes a picture of the urkunden folder ready for the page and returns its src.
	picture func(datei string, size int) (string, error)
}

var (
	heftImgRe  = regexp.MustCompile(`<img src="([^"]*)"`)
	heftLinkRe = regexp.MustCompile(`<a href="G:([a-z0-9]+(?:-[a-z0-9]+)*)">(.*?)</a>`)
)

// build sets the stories of order, numbered from 1, and the dictionary of the
// words they use. all are every story there is, for what to read on with.
func (h heftBuilder) build(order, all []*Story) ([]HeftStory, []HeftWord, error) {
	num := map[string]int{}
	title := map[string]string{}
	for i, s := range order {
		num[s.Schluessel] = i + 1
		title[s.Schluessel] = s.Titel
	}
	ref := func(key string) HeftRef { return HeftRef{Num: num[key], Key: key, Title: title[key]} }
	related := relatedStories(all)
	used := map[string][]string{}
	var out []HeftStory
	for i, s := range order {
		hs := HeftStory{Num: i + 1, Key: s.Schluessel, Era: isEra(s), Title: s.Titel, Subtitle: s.Untertitel,
			Herkunft: h.herkunft(s), Epochs: s.Epochen, Sources: s.Quellen}
		if von, bis, ok := storyYears(s); ok {
			hs.When = fmt.Sprint(von)
			if bis != von {
				hs.When += fmt.Sprintf("–%d", bis)
			}
		}
		body := replaceStoryLinks(s.Body, func(k string) string {
			if num[k] > 0 {
				return storyLinkPrefix + k
			}
			return ""
		})
		// the lexicon explains words of the language the stories are written in: a translated text is left alone
		if s.TextLang == "" {
			var keys []string
			body, keys = linkTerms(body, h.lex, h.names)
			for _, k := range keys {
				used[k] = append(used[k], s.Schluessel)
			}
		}

		src := map[string]string{}
		for _, b := range s.Bilder {
			p, err := h.picture(b.Datei, storyPictureSize)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: picture %s: %w", s.File, b.Datei, err)
			}
			src["bilder/"+filepath.Base(b.Datei)] = p
		}
		inText := map[string]bool{}
		for _, m := range imageLinkRe.FindAllStringSubmatch(s.Body, -1) {
			inText[m[2]] = true
		}
		for j, b := range s.Bilder {
			key := "bilder/" + filepath.Base(b.Datei)
			if inText[key] {
				continue
			}
			pic := HeftPicture{Src: src[key], Text: b.Text}
			if j == 0 {
				hs.Lead = &pic
			} else {
				hs.After = append(hs.After, pic)
			}
		}

		html := renderMarkdown(body)
		html = heftImgRe.ReplaceAllStringFunc(html, func(m string) string {
			if p, ok := src[heftImgRe.FindStringSubmatch(m)[1]]; ok {
				return `<img src="` + template.HTMLEscapeString(p) + `"`
			}
			return m
		})
		html = heftLinkRe.ReplaceAllStringFunc(html, func(m string) string {
			sm := heftLinkRe.FindStringSubmatch(m)
			return fmt.Sprintf(`<a class="g" href="#g-%s">%s<span class="gn">&nbsp;→&nbsp;%d</span></a>`, sm[1], sm[2], num[sm[1]])
		})
		html = strings.ReplaceAll(html, `<a href="`+lexLinkPrefix, `<a class="l" href="#l-`)
		hs.Body = template.HTML(html)

		for _, k := range related[s.Schluessel] {
			if num[k] > 0 {
				hs.Further = append(hs.Further, ref(k))
			}
		}
		if h.place != nil {
			for _, o := range s.Orte {
				if n := h.place(o.Ort); n != "" && !contains(hs.Places, n) {
					hs.Places = append(hs.Places, n)
				}
			}
		}
		out = append(out, hs)
	}

	var words []HeftWord
	for _, e := range h.lex {
		var in []HeftRef
		for _, k := range append(append([]string{}, e.Geschichten...), used[e.Schluessel]...) {
			if num[k] > 0 && !containsRef(in, k) {
				in = append(in, ref(k))
			}
		}
		if len(in) == 0 {
			continue
		}
		sort.Slice(in, func(i, j int) bool { return in[i].Num < in[j].Num })
		words = append(words, HeftWord{Key: e.Schluessel, Word: e.Begriff, Text: template.HTML(renderMarkdown(e.Body)), In: in})
	}
	sort.SliceStable(words, func(i, j int) bool { return foldName(words[i].Word) < foldName(words[j].Word) })
	return out, words, nil
}

func containsRef(refs []HeftRef, key string) bool {
	for _, r := range refs {
		if r.Key == key {
			return true
		}
	}
	return false
}

// --- pictures ---

// pictureStore puts pictures of the urkunden folder, made smaller, into a
// folder next to the page and hands out their src.
type pictureStore struct {
	urkunden string
	dir      string // the folder on disk
	rel      string // the same folder as the page refers to it
}

func (ps pictureStore) get(datei string, size int) (string, error) {
	name := fmt.Sprintf("%s-%d.jpg", strings.ReplaceAll(strings.TrimSuffix(datei, filepath.Ext(datei)), "/", "-"), size)
	src, dst := filepath.Join(ps.urkunden, datei), filepath.Join(ps.dir, name)
	si, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	if di, err := os.Stat(dst); err != nil || di.ModTime().Before(si.ModTime()) {
		if err := shrinkPicture(src, dst, size); err != nil {
			return "", err
		}
	}
	return ps.rel + "/" + name, nil
}

// shrinkPicture writes a picture as JPEG with at most size pixels on its longer
// side, never bigger than it was; transparency becomes white paper.
func shrinkPicture(src, dst string, size int) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	full := image.NewRGBA(image.Rect(0, 0, sw, sh))
	draw.Draw(full, full.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)
	draw.Draw(full, full.Bounds(), img, b.Min, draw.Over)
	tw, th := sw, sh
	if sw > size || sh > size {
		if sw >= sh {
			tw, th = size, max(1, sh*size/sw)
		} else {
			tw, th = max(1, sw*size/sh), size
		}
	}
	out := full
	if tw != sw || th != sh {
		out = image.NewRGBA(image.Rect(0, 0, tw, th))
		for ty := 0; ty < th; ty++ {
			y0, y1 := ty*sh/th, max((ty+1)*sh/th, ty*sh/th+1)
			for tx := 0; tx < tw; tx++ {
				x0, x1 := tx*sw/tw, max((tx+1)*sw/tw, tx*sw/tw+1)
				var r, g, bl, n int
				for y := y0; y < y1; y++ {
					row := full.Pix[y*full.Stride:]
					for x := x0; x < x1; x++ {
						r += int(row[4*x])
						g += int(row[4*x+1])
						bl += int(row[4*x+2])
						n++
					}
				}
				i := ty*out.Stride + 4*tx
				out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = uint8(r/n), uint8(g/n), uint8(bl/n), 255
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	w, err := os.Create(dst)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(w, out, &jpeg.Options{Quality: 84}); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}
