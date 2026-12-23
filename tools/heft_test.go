package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// An invented family around Root (I1), for "my stories":
//
//	I4 GV == I5 GM                       I2 Vater == I10 Stiefmutter
//	   |-- I2 Vater == I3 Mutter            |-- I9 Halbschwester
//	   |      |-- I1 Root == I11 Mann       I6 Onkel == I8 Tante
//	   |      |      |-- I12 Kind == I13 Schwiegerkind       |-- I7 Cousin
//	   |      |             |-- I14 Enkel
//	   |      |-- I16 Bruder
//	   |-- I6 Onkel
//
// I15 is a stranger, I17 a rejected candidate for I4's father.
const heftGed = `0 HEAD
0 @I1@ INDI
1 NAME Root /Alt/
1 FAMC @F1@
1 FAMS @F5@
0 @I2@ INDI
1 NAME Vater /Alt/
1 SEX M
1 FAMC @F2@
1 FAMS @F1@
1 FAMS @F4@
0 @I3@ INDI
1 NAME Mutter /Neu/
1 SEX F
1 FAMS @F1@
0 @I4@ INDI
1 NAME Gv /Alt/
1 SEX M
1 FAMC @F7@
1 FAMS @F2@
0 @I5@ INDI
1 NAME Gm /Berg/
1 SEX F
1 FAMS @F2@
0 @I6@ INDI
1 NAME Onkel /Alt/
1 SEX M
1 FAMC @F2@
1 FAMS @F3@
0 @I7@ INDI
1 NAME Cousin /Alt/
1 FAMC @F3@
0 @I8@ INDI
1 NAME Tante /Ost/
1 SEX F
1 FAMS @F3@
0 @I9@ INDI
1 NAME Halbschwester /Alt/
1 FAMC @F4@
0 @I10@ INDI
1 NAME Stiefmutter /West/
1 SEX F
1 FAMS @F4@
0 @I11@ INDI
1 NAME Mann /Kurz/
1 SEX M
1 FAMS @F5@
0 @I12@ INDI
1 NAME Kind /Kurz/
1 FAMC @F5@
1 FAMS @F6@
0 @I13@ INDI
1 NAME Schwiegerkind /Lang/
1 FAMS @F6@
0 @I14@ INDI
1 NAME Enkel /Kurz/
1 FAMC @F6@
0 @I15@ INDI
1 NAME Fremd /Weit/
0 @I16@ INDI
1 NAME Bruder /Alt/
1 FAMC @F1@
0 @I17@ INDI
1 NAME Falsch /Alt/
1 REFN WIDERLEGT
1 FAMS @F7@
0 @F1@ FAM
1 HUSB @I2@
1 WIFE @I3@
1 CHIL @I1@
1 CHIL @I16@
0 @F2@ FAM
1 HUSB @I4@
1 WIFE @I5@
1 CHIL @I2@
1 CHIL @I6@
0 @F3@ FAM
1 HUSB @I6@
1 WIFE @I8@
1 CHIL @I7@
0 @F4@ FAM
1 HUSB @I2@
1 WIFE @I10@
1 CHIL @I9@
0 @F5@ FAM
1 HUSB @I11@
1 WIFE @I1@
1 CHIL @I12@
0 @F6@ FAM
1 HUSB @I12@
1 WIFE @I13@
1 CHIL @I14@
0 @F7@ FAM
1 HUSB @I17@
1 CHIL @I4@
0 TRLR
`

func TestOwnPeople(t *testing.T) {
	tree, err := Parse(strings.NewReader(heftGed))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for id := range tree.OwnPeople("I1") {
		got = append(got, id)
	}
	sort.Slice(got, func(i, j int) bool { return lessID(got[i], got[j]) })
	// the root, ancestors and their brothers and sisters (half ones too), the
	// partner, descendants and their partners; not the partners of ancestors,
	// not cousins, aunts by marriage or a rejected candidate
	want := []string{"I1", "I2", "I3", "I4", "I5", "I6", "I9", "I11", "I12", "I13", "I14", "I16"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("own people:\n got %v\nwant %v", got, want)
	}
	if len(tree.OwnPeople("I17")) != 0 || len(tree.OwnPeople("I404")) != 0 {
		t.Errorf("a rejected candidate or an unknown person has no people")
	}
}

func story(key string, von string, gewicht int, people ...string) *Story {
	s := &Story{Schluessel: key, Titel: strings.ToUpper(key[:1]) + key[1:], Status: "fertig", Von: von, Bis: von, Gewicht: gewicht, Art: "szene"}
	for _, p := range people {
		id, role, _ := strings.Cut(p, ":")
		s.Personen = append(s.Personen, StoryPerson{ID: id, Rolle: role})
	}
	return s
}

func era(key, von string, epochs ...string) *Story {
	s := story(key, von, 1, "I6:genannt")
	s.Art, s.Epochen = "zeit", epochs
	return s
}

func readingFixture() []*Story {
	onkel := story("onkel", "1950", 2, "I6:haupt")
	onkel.Epochen = []string{"DDR"}
	urahn := story("urahn", "1860", 1, "I4:haupt")
	urahn.Epochen = []string{"Kaiserreich"}
	gv := story("grossvater", "1920", 1, "I4:haupt")
	gv.Epochen = []string{"Weimarer Republik"}
	entwurf := story("entwurf", "1990", 1, "I1:haupt")
	entwurf.Status = "entwurf"
	veraltet := story("veraltet", "1991", 1, "I1:haupt")
	veraltet.Stale = true
	ohne := story("ohne-jahr", "", 3, "I12:haupt")
	ohne.Bis = ""
	return []*Story{
		onkel,
		story("cousin", "1970", 1, "I7:haupt", "I8:neben"),
		story("genannt", "1975", 1, "I15:haupt", "I1:genannt"),
		entwurf, veraltet,
		story("stiefmutter", "1980", 1, "I10:haupt", "I9:neben"),
		gv,
		story("grossmutter", "1920", 3, "I5:haupt"),
		urahn,
		era("kaiserreich", "1871", "Kaiserreich"),
		era("ddr", "1949", "DDR"),
		era("mittelalter", "1200", "Mittelalter"),
		era("weimar", "1918", "Weimarer Republik"),
		ohne,
		story("enkel", "2010", 1, "I14:haupt"),
	}
}

// The stories of the booklet are those "My stories" shows in the app, in the
// order the reading mode leads through them.
func TestReadingOrder(t *testing.T) {
	tree, err := Parse(strings.NewReader(heftGed))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range readingOrder(readingFixture(), tree.OwnPeople("I1")) {
		got = append(got, s.Schluessel)
	}
	want := []string{
		"kaiserreich", "urahn", // a picture of a time right before the first story of its epoch
		"grossmutter", "weimar", "grossvater", // of one year the weightier first
		"ddr", "onkel", "stiefmutter", "enkel",
		"ohne-jahr", // without years last
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("reading order:\n got %v\nwant %v", got, want)
	}
}

func TestHeftStories(t *testing.T) {
	tree, err := Parse(strings.NewReader(heftGed))
	if err != nil {
		t.Fatal(err)
	}
	a := story("vom-onkel", "1950", 1, "I1:haupt")
	a.Body = "Der Büdner ging [zum Onkel](G:beim-onkel) und [zum Fremden](G:fremd).\n\n![Ein *Bild*.](bilder/foto.jpeg)\n\nDann kam er heim."
	a.Bilder = []StoryPicture{{Datei: "von-anna/foto.jpeg", Text: "Ein Bild."}, {Datei: "von-anna/zweites.jpeg", Text: "Das zweite Bild."}}
	a.Orte = []StoryPlace{{Ort: "lindenau"}, {Ort: "lindenau"}, {Ort: "irgendwo"}}
	b := story("beim-onkel", "1951", 1, "I6:haupt")
	b.Body = "Der Onkel lebte am Teich."
	b.Bilder = []StoryPicture{{Datei: "buch/s1.jpeg", Text: "Der Teich."}}
	z := era("zeit", "1949", "DDR")
	z.Body = "Ein Zeitbild."
	z.Quellen = []GeneralSource{{Titel: "Ein Buch", URL: "https://example.org/b"}}
	fremd := story("fremd", "1960", 1, "I15:haupt")
	fremd.Body = "Der Fronbauer."
	lex := []*LexEntry{
		{Schluessel: "buedner", Begriff: "Büdner", Body: "Ein Büdner hatte wenig Land."},
		{Schluessel: "toepferei", Begriff: "Töpferei", Body: "Eine Töpferei brennt Ton.", Geschichten: []string{"beim-onkel"}},
		{Schluessel: "fronbauer", Begriff: "Fronbauer", Body: "Ein Fronbauer arbeitete für den Gutsherrn."},
	}
	var asked []string
	hb := heftBuilder{lex: lex, names: treeNames(tree), herkunft: func(*Story) string { return "" },
		place: func(id string) string { return map[string]string{"lindenau": "Lindenau"}[id] },
		picture: func(datei string, max int) (string, error) {
			asked = append(asked, datei)
			return "bilder/" + strings.ReplaceAll(datei, "/", "-"), nil
		}}
	stories, words, err := hb.build([]*Story{z, a, b}, []*Story{a, b, z, fremd})
	if err != nil {
		t.Fatal(err)
	}
	if len(stories) != 3 || stories[0].Num != 1 || !stories[0].Era || stories[1].Key != "vom-onkel" || stories[1].Num != 2 {
		t.Fatalf("stories: %+v", stories)
	}
	body := string(stories[1].Body)
	for _, want := range []string{
		`<a class="l" href="#l-buedner">Büdner</a>`,
		`<a class="g" href="#g-beim-onkel">zum Onkel<span class="gn">&nbsp;→&nbsp;3</span></a>`,
		` und zum Fremden.`,
		`<img src="bilder/von-anna-foto.jpeg" alt="Ein *Bild*.">`,
		`<figcaption>Ein <em>Bild</em>.</figcaption>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body lacks %s:\n%s", want, body)
		}
	}
	if strings.Contains(body, "G:") || strings.Contains(body, "L:") || strings.Contains(body, `href="bilder`) {
		t.Errorf("no link of the app may stay: %s", body)
	}
	// a picture of the head the text does not show: the first one leads, the others follow the text
	if s := stories[1]; s.Lead != nil || len(s.After) != 1 || s.After[0].Src != "bilder/von-anna-zweites.jpeg" || s.After[0].Text != "Das zweite Bild." {
		t.Errorf("pictures of vom-onkel: lead %+v, after %+v", s.Lead, s.After)
	}
	if s := stories[2]; s.Lead == nil || s.Lead.Src != "bilder/buch-s1.jpeg" || len(s.After) != 0 {
		t.Errorf("pictures of beim-onkel: lead %+v, after %+v", s.Lead, s.After)
	}
	if len(stories[0].Sources) != 1 || stories[0].When != "1949" {
		t.Errorf("the picture of a time keeps its sources: %+v", stories[0])
	}
	// the places of a story, each once, only those with a name
	if !reflect.DeepEqual(stories[1].Places, []string{"Lindenau"}) {
		t.Errorf("places: %v", stories[1].Places)
	}
	// read on: the stories of the booklet it belongs with, by number
	if f := stories[1].Further; len(f) != 1 || f[0].Num != 3 || f[0].Title != "Beim-onkel" {
		t.Errorf("further: %+v", f)
	}

	var got []string
	for _, w := range words {
		var in []int
		for _, r := range w.In {
			in = append(in, r.Num)
		}
		got = append(got, w.Key)
		if w.Key == "buedner" && !reflect.DeepEqual(in, []int{2}) {
			t.Errorf("Büdner comes up in story 2: %v", in)
		}
		if w.Key == "toepferei" && !reflect.DeepEqual(in, []int{3}) {
			t.Errorf("Töpferei belongs to story 3 by its head: %v", in)
		}
	}
	if len(words) != 2 || words[0].Key != "buedner" || words[1].Key != "toepferei" || !strings.Contains(string(words[0].Text), "wenig Land") {
		t.Errorf("words: %v", got)
	}
}

func TestShrinkPicture(t *testing.T) {
	dir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			c := color.RGBA{255, 255, 255, 255}
			if x < 200 {
				c = color.RGBA{0, 0, 0, 255}
			}
			img.Set(x, y, c)
		}
	}
	src := filepath.Join(dir, "gross.jpeg")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, img, nil); err != nil {
		t.Fatal(err)
	}
	f.Close()

	dst := filepath.Join(dir, "out", "klein.jpg")
	if err := shrinkPicture(src, dst, 100); err != nil {
		t.Fatal(err)
	}
	g, err := os.Open(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	out, err := jpeg.Decode(g)
	if err != nil {
		t.Fatal(err)
	}
	if b := out.Bounds(); b.Dx() != 100 || b.Dy() != 50 {
		t.Errorf("size %v, want 100x50", b)
	}
	if r, _, _, _ := out.At(10, 25).RGBA(); r > 0x2000 {
		t.Errorf("left half stays dark: %x", r)
	}
	if r, _, _, _ := out.At(90, 25).RGBA(); r < 0xe000 {
		t.Errorf("right half stays light: %x", r)
	}

	// a small picture is not made bigger
	if err := shrinkPicture(dst, filepath.Join(dir, "gleich.jpg"), 1000); err != nil {
		t.Fatal(err)
	}
	h, _ := os.Open(filepath.Join(dir, "gleich.jpg"))
	defer h.Close()
	cfg, err := jpeg.DecodeConfig(h)
	if err != nil || cfg.Width != 100 {
		t.Errorf("small picture: %+v %v", cfg, err)
	}
}

// The store puts a picture next to the page once, and again only when the
// original is newer.
func TestPictureStore(t *testing.T) {
	dir := t.TempDir()
	urk := filepath.Join(dir, "urkunden")
	if err := os.MkdirAll(filepath.Join(urk, "von-anna"), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(urk, "von-anna", "foto.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, image.NewGray(image.Rect(0, 0, 20, 10)), nil); err != nil {
		t.Fatal(err)
	}
	f.Close()
	ps := pictureStore{urkunden: urk, dir: filepath.Join(dir, "out", "I1-bilder"), rel: "I1-bilder"}
	src, err := ps.get("von-anna/foto.png", 360)
	if err != nil || src != "I1-bilder/von-anna-foto-360.jpg" {
		t.Fatalf("src %q, err %v", src, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "out", "I1-bilder", "von-anna-foto-360.jpg")); err != nil {
		t.Errorf("the picture is not next to the page: %v", err)
	}
	if _, err := ps.get("von-anna/fehlt.png", 360); err == nil {
		t.Errorf("a missing picture is an error")
	}
}

func TestRenderHeft(t *testing.T) {
	p := buildAhnenFixture(t)
	p.Tree = LayoutPedigree(p, overviewOptions(p))
	p.Stories = []HeftStory{{Num: 1, Key: "a", Title: "Am Teich", Subtitle: "Ein Sommer", When: "1950", Body: "<p>Text.</p>"}}
	p.Words = []HeftWord{{Key: "buedner", Word: "Büdner", Text: "<p>Wenig Land.</p>", In: []HeftRef{{Num: 1, Key: "a", Title: "Am Teich"}}}}
	var b bytes.Buffer
	if err := RenderAhnen(&b, p); err != nil {
		t.Fatal(err)
	}
	html := b.String()
	for _, want := range []string{`id="g-a"`, "Am Teich", "Ein Sommer", "Deine Geschichten", `id="l-buedner"`, "Wörterbuch",
		"Personenregister", "Karl Alt", "Schmied", "Fragen an die Familie", "<svg"} {
		if !strings.Contains(html, want) {
			t.Errorf("booklet lacks %q", want)
		}
	}
}
