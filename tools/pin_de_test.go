package main

// German is the language the tools grew up in. These tests pin what they write in
// German, byte for byte, against the files under testdata/de: the material package of
// a story, the suggestions file, the kinship words, the dates and the notes for
// readers. A change that is meant rewrites them: go test -run TestGerman -update

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the files under testdata")

// pinned holds text against a file under testdata.
func pinned(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", filepath.FromSlash(name))
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got == string(want) {
		return
	}
	gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	for i := 0; i < len(gl) || i < len(wl); i++ {
		var g, w string
		if i < len(gl) {
			g = gl[i]
		}
		if i < len(wl) {
			w = wl[i]
		}
		if g != w {
			t.Errorf("%s differs from line %d:\n got  %q\n want %q", name, i+1, g, w)
			return
		}
	}
}

// pinnedDir holds every file below dir against the folder of that name under testdata.
func pinnedDir(t *testing.T, name, dir string) {
	t.Helper()
	var files []string
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	for _, f := range files {
		pinned(t, name+"/"+f, readFile(t, filepath.Join(dir, filepath.FromSlash(f))))
	}
	pinned(t, name+"/FILES", strings.Join(files, "\n")+"\n")
}

// --- the material package ---

// Every fact and every detail the material names, with every kind of date.
var (
	pinFacts = []string{"BIRT", "BAPM", "CHR", "CONF", "FCOM", "DEAT", "BURI", "CREM", "OCCU", "RESI", "EDUC", "RELI",
		"EVEN", "FACT", "MARR", "MARB", "MARC", "DIV", "ENGA", "EMIG", "IMMI", "NATU", "CENS", "GRAD", "RETI", "TITL",
		"NATI", "PROP", "WILL", "PROB", "ADOP", "WWW", "DSCR", "REFN", "ORDN", "_MILT"}
	pinDetails = []string{"ADDR", "TYPE", "NOTE", "CAUS", "AGE", "TIME", "AGNC", "STAT", "RELI", "PAGE", "QUAY", "TEXT",
		"ROLE", "EVEN", "PHON", "EMAIL", "WWW", "_FREMD"}
	pinDates = []string{"12 JAN 1900", "FEB 1901", "ABT 3 MAR 1902", "EST APR 1903", "CAL 1 MAY 1904", "BEF JUN 1905",
		"AFT 7 JUL 1906", "FROM AUG 1907 TO 9 SEP 1908", "FROM 10 OCT 1909", "TO NOV 1910", "BET 11 DEC 1911 AND 1912",
		"BET 1913", "INT 1914 (geschätzt)", "1699/00", "32 JAN 1900", "5 MAI 1900", "(um Ostern)", "1915"}
)

// pinGed is an invented person with one of everything, and a few people around him
// for the words the fixture of the material tests does not reach.
func pinGed() string {
	var b strings.Builder
	b.WriteString("0 HEAD\n0 @I1@ INDI\n1 NAME Emil /Lindner/\n1 NAME Emil /Lindenau/\n1 NAME Emilio\n1 SEX M\n")
	for i, tag := range pinFacts {
		value := ""
		switch tag {
		case "OCCU", "RELI", "TITL", "NATI", "DSCR", "REFN", "WWW", "EDUC", "PROP", "_MILT":
			value = " Wert " + tag
		case "DEAT", "BIRT":
			if i%2 == 1 {
				value = " Y"
			}
		}
		fmt.Fprintf(&b, "1 %s%s\n", tag, value)
		if tag == "EVEN" || tag == "FACT" {
			b.WriteString("2 TYPE Brand der Schmiede\n")
		}
		fmt.Fprintf(&b, "2 DATE %s\n2 PLAC Lindenau, Musterkreis, Deutschland\n", pinDates[i%len(pinDates)])
		if tag == "BIRT" {
			b.WriteString("3 MAP\n4 LATI N51.4\n4 LONG E11.4\n3 NOTE am Bach\n")
		}
		if tag == "BAPM" {
			for _, d := range pinDetails {
				fmt.Fprintf(&b, "2 %s Wert %s\n", d, d)
			}
			b.WriteString("2 DATE 13 JAN 1900\n2 NOTE erste Zeile\n3 CONT zweite Zeile\n")
			for q := 0; q <= 4; q++ {
				fmt.Fprintf(&b, "2 SOUR @S1@\n3 PAGE Seite %d\n4 CONT weiter\n3 QUAY %d\n3 DATA\n4 DATE %s\n4 TEXT Wortlaut %d\n",
					q, q, pinDates[q*3], q)
			}
			b.WriteString("2 SOUR @S9@\n3 QUAY hoch\n2 SOUR Ohne Datensatz\n2 OBJE @O1@\n2 OBJE @O9@\n")
		}
	}
	b.WriteString("1 EVEN\n2 TYPE Widerlegte Angabe\n2 DATE 1916\n2 NOTE Stand so in einer Liste.\n")
	b.WriteString("1 OCCU Fuhrmann\n2 TYPE Widerlegte Angabe\n")
	b.WriteString("1 NOTE Eine Notiz.\n1 SOUR @S1@\n2 PAGE S. 3\n2 QUAY 2\n")
	for i := 1; i <= 8; i++ {
		fmt.Fprintf(&b, "1 OBJE @O%d@\n", i)
	}
	b.WriteString("1 FAMC @F1@\n2 STAT CHALLENGED\n1 FAMC @F2@\n1 FAMC @F3@\n2 STAT UNKLAR\n1 FAMC @F4@\n2 STAT DISPROVEN\n1 FAMS @F5@\n1 FAMS @F6@\n")

	people := []struct{ id, name, sex, rest string }{
		{"I2", "Anton /Lindner/", "M", "1 BIRT\n2 DATE ABT 1870\n1 DEAT\n2 DATE AFT 1930\n1 FAMS @F1@\n"},
		{"I3", "Berta /Brandt/", "F", "1 BIRT\n2 DATE EST 1872\n1 DEAT\n2 DATE BEF 1940\n1 FAMS @F1@\n"},
		{"I4", "Clara /Lindner/", "F", "1 BIRT\n2 DATE CAL 1898\n1 DEAT\n2 DATE BET 1950 AND 1955\n1 FAMC @F1@\n"},
		{"I5", "", "", "1 BIRT\n2 DATE FROM 1890 TO 1892\n1 FAMS @F2@\n"},
		{"I6", "Dora", "X", "1 BIRT\n2 DATE 1950\n1 FAMS @F2@\n1 FAMS @F3@\n"},
		{"I7", "Franz /Muster/", "M", "1 REFN WIDERLEGT\n1 NOTE Namensvetter aus Altstadt.\n1 FAMS @F4@\n"},
		{"I8", "Greta /Lindner/", "F", "1 BIRT\n2 DATE 2 FEB 1925\n1 FAMS @F5@\n"},
		{"I9", "Hans /Lindner/", "M", "1 BIRT\n2 DATE BET JAN 1926 AND MAR 1926\n1 FAMC @F5@\n1 FAMS @F7@\n"},
		{"I10", "Ilse /Lindner/", "", "1 DEAT Y\n1 FAMC @F5@\n"},
		{"I11", "Jutta /Brandt/", "F", "1 FAMS @F6@\n"},
		{"I12", "Kurt /Fremd/", "M", "1 OCCU Schmiedemeister\n"},
		{"I13", "Lotte /Lindner/", "F", "1 FAMS @F7@\n"},
		{"I14", "Gustav /Helfer/", "M", "1 NOTE HILFSPERSON für einen Gegenbeweis.\n1 FAMC @F5@\n"},
	}
	for _, p := range people {
		fmt.Fprintf(&b, "0 @%s@ INDI\n", p.id)
		if p.name != "" {
			fmt.Fprintf(&b, "1 NAME %s\n", p.name)
		}
		if p.sex != "" {
			fmt.Fprintf(&b, "1 SEX %s\n", p.sex)
		}
		b.WriteString(p.rest)
	}
	b.WriteString("0 @F1@ FAM\n1 HUSB @I2@\n1 WIFE @I3@\n1 CHIL @I1@\n1 CHIL @I4@\n")
	b.WriteString("0 @F2@ FAM\n1 HUSB @I5@\n1 WIFE @I6@\n1 CHIL @I1@\n")
	b.WriteString("0 @F3@ FAM\n1 WIFE @I6@\n1 CHIL @I1@\n")
	b.WriteString("0 @F4@ FAM\n1 HUSB @I7@\n1 CHIL @I1@\n")
	b.WriteString("0 @F5@ FAM\n1 HUSB @I1@\n1 WIFE @I8@\n1 CHIL @I9@\n1 CHIL @I10@\n1 CHIL @I14@\n")
	for i, tag := range []string{"MARR", "MARB", "MARC", "DIV", "ENGA", "EVEN", "CENS", "RESI"} {
		fmt.Fprintf(&b, "1 %s\n", tag)
		if tag == "EVEN" {
			b.WriteString("2 TYPE Silberhochzeit\n")
		}
		fmt.Fprintf(&b, "2 DATE %s\n2 PLAC Altstadt, Musterkreis, Deutschland\n2 SOUR @S1@\n3 QUAY 3\n", pinDates[(i*5)%len(pinDates)])
	}
	b.WriteString("1 NOTE Notiz zur Familie.\n1 SOUR @S1@\n1 OBJE @O2@\n")
	b.WriteString("0 @F6@ FAM\n1 HUSB @I1@\n1 WIFE @I11@\n1 MARR\n2 PLAC Neudorf, Deutschland\n")
	b.WriteString("0 @F7@ FAM\n1 HUSB @I9@\n1 WIFE @I13@\n")
	b.WriteString("0 @S1@ SOUR\n1 TITL Kirchenbuch Lindenau\n")
	objects := []struct{ file, typ, title, note string }{
		{"fotos/emil.jpg", "photo", "Emil am Amboss", "Aus dem Album.\n2 CONT Rückseite beschriftet."},
		{"scans/taufe-ausschnitt.png", "document", "Taufeintrag, Ausschnitt", ""},
		{"scans/bild-portraet.jpg", "document", "Emil um 1920", ""},
		{"scans/PORTRAIT.png", "", "", ""},
		{"scans/brief.pdf", "document", "Porträt in Worten", ""},
		{"scans/karte.tif", "document", "Eine Karte\tmit Tab", ""},
		{"a/gleich.jpg", "document", "Familienfoto am Haus", ""},
		{"b/gleich.jpg", "document", "Ein Portrat", "Notiz eins"},
	}
	for i, o := range objects {
		fmt.Fprintf(&b, "0 @O%d@ OBJE\n1 FILE %s\n", i+1, o.file)
		if o.typ != "" {
			fmt.Fprintf(&b, "2 FORM x\n3 TYPE %s\n", o.typ)
		}
		if o.title != "" {
			fmt.Fprintf(&b, "2 TITL %s\n", o.title)
		}
		if o.note != "" {
			fmt.Fprintf(&b, "1 NOTE %s\n1 NOTE noch eine\n", o.note)
		}
	}
	b.WriteString("0 TRLR\n")
	return b.String()
}

var pinStoff = []StoffFile{
	{Name: "RAW-MATERIAL.md", Text: "# Notizen\n\n## 0. Regeln\nSo wird geschrieben.\n\n## I. Die Schmiede (entfallen 1.1.2000)\nEmil @I1@ am Amboss. [ÜBERHOLT am 1.1.2000: früher Töpfer]\n\n" +
		"- Nur @I99@.\n- Nur @I98@.\n\n## II. Die Lindners\nDie Lindners blieben im Dorf.\n\n## III. In Altstadt\nAm Markt von Altstadt stand ein Brunnen.\n"},
	{Name: "PROOF-CHAINS.md", Text: "# Beweisketten\n\n## K1. Emil ist Antons Sohn.\nStatus: INDIZ, offen\nPersonen: Emil @I1@, Anton @I2@\n\n## K2. Ohne Status.\nPersonen: Emil @I1@\n\n" +
		"# Offene Ketten\n\n| Frage | was vorliegt | fehlt |\n|---|---|---|\n| Emils Vater (K1) | Taufe | Trauung |\n"},
	{Name: "CONTRADICTIONS.md", Text: "# Widersprüche\n\n## 1. Zwei Taufen für Emil\nEmil Lindner, zweimal getauft.\n\n## Ohne Nummer\nNoch einmal Lindner.\n"},
	{Name: "TIME-PICTURES.md", Text: "# Zeitbilder\n\n## Handwerk\n\n### Was ein Schmiedemeister tat\nEr beschlug Pferde.\n\n### Ein Fuhrmann unterwegs\nEr fuhr.\n"},
}

var pinPlaces = []PlaceFeature{
	{ID: "lindenau", Name: "Lindenau (Musterkreis)", Today: "Lindenau, Musterkreis", Status: "BELEG", Lat: 51.4, Lon: 11.4,
		Ereignisse: []string{"Emil Lindner * 1900"}},
}

func TestGermanMaterialPackage(t *testing.T) {
	dir, src := writeMaterialFixture(t)
	stories, _, err := ReadStories(func() string {
		d := filepath.Join(dir, "geschichten")
		writeFiles(t, d, map[string]string{"die-toepferei.md": goodStory, "annas-garten.md": rememberedStory})
		return d
	}())
	if err != nil {
		t.Fatal(err)
	}
	src.Stories = stories
	for name, ids := range map[string][]string{
		"anna": annaCircle,
		"karl": {"I2", "I4", "I9", "I13", "I12", "I10"},
	} {
		out := filepath.Join(dir, name)
		if _, err := WriteMaterial(ids, src, out); err != nil {
			t.Fatal(err)
		}
		pinnedDir(t, "de/material-"+name, out)
	}

	urk := filepath.Join(dir, "alles-urkunden")
	writeFiles(t, urk, map[string]string{"fotos/emil.jpg": "bild", "scans/taufe-ausschnitt.png": "bild", "a/gleich.jpg": "bild", "b/gleich.jpg": "bild"})
	all := MaterialSources{GED: pinGed(), Stoff: pinStoff, Places: pinPlaces, Urkunden: urk}
	out := filepath.Join(dir, "alles")
	if _, err := WriteMaterial([]string{"I1", "I2", "I3", "I4", "I5", "I6", "I7", "I9", "I10", "I12", "I13"}, all, out); err != nil {
		t.Fatal(err)
	}
	pinnedDir(t, "de/material-alles", out)
}

// The list of everyone (make people) with every kind of date in the life span.
func TestGermanLifeSpansAndDates(t *testing.T) {
	var b strings.Builder
	for i, d := range pinDates {
		p := &Person{Given: "Emil", Surname: "Lindner", Birth: Event{Date: d}, Death: Event{Date: pinDates[(i+7)%len(pinDates)]}}
		fmt.Fprintf(&b, "%s | %s | %s | %s\n", d, fmtDate(d), readableDate(d), lifespan(p))
	}
	fmt.Fprintf(&b, "ohne Namen: %s\n", (&Person{}).Name())
	pinned(t, "de/daten.txt", b.String())
}

// --- kinship ---

type pinPerson struct {
	id, name, sex string
	famc          string
	fams          []string
}

type pinFamilies struct {
	people []*pinPerson
	fams   []string
}

func (f *pinFamilies) person(name, sex string) *pinPerson {
	p := &pinPerson{id: fmt.Sprintf("I%d", len(f.people)+1), name: name, sex: sex}
	f.people = append(f.people, p)
	return p
}

func (f *pinFamilies) family(husband, wife *pinPerson, children ...*pinPerson) {
	id := fmt.Sprintf("F%d", len(f.fams)+1)
	rec := "0 @" + id + "@ FAM\n"
	if husband != nil {
		husband.fams = append(husband.fams, id)
		rec += "1 HUSB @" + husband.id + "@\n"
	}
	if wife != nil {
		wife.fams = append(wife.fams, id)
		rec += "1 WIFE @" + wife.id + "@\n"
	}
	for _, c := range children {
		c.famc = id
		rec += "1 CHIL @" + c.id + "@\n"
	}
	f.fams = append(f.fams, rec)
}

// parent puts p at the place of a family that fits the sex.
func (f *pinFamilies) parent(p *pinPerson, children ...*pinPerson) {
	if p.sex == "F" {
		f.family(nil, p, children...)
		return
	}
	f.family(p, nil, children...)
}

func (f *pinFamilies) ged() string {
	var b strings.Builder
	b.WriteString("0 HEAD\n")
	for _, p := range f.people {
		fmt.Fprintf(&b, "0 @%s@ INDI\n1 NAME %s /Muster/\n", p.id, p.name)
		if p.sex != "" {
			fmt.Fprintf(&b, "1 SEX %s\n", p.sex)
		}
		if p.famc != "" {
			fmt.Fprintf(&b, "1 FAMC @%s@\n", p.famc)
		}
		for _, fam := range p.fams {
			fmt.Fprintf(&b, "1 FAMS @%s@\n", fam)
		}
	}
	for _, fam := range f.fams {
		b.WriteString(fam)
	}
	b.WriteString("0 TRLR\n")
	return b.String()
}

// pinKinTree is an invented family deep and wide enough for every kinship word: five
// generations up on the father's side and three on the mother's, at every level a
// sibling with descendants, and people who only married in.
func pinKinTree() (*pinFamilies, map[string]*pinPerson) {
	f := &pinFamilies{}
	sexes := []string{"M", "F", ""}
	who := map[string]*pinPerson{}
	root := f.person("Rolf", "M")
	who["root"] = root
	line := func(prefix string, from *pinPerson, levels, down int, viaMother bool) {
		child := from
		for n := 1; n <= levels; n++ {
			father := f.person(fmt.Sprintf("%sVater%d", prefix, n), "M")
			mother := f.person(fmt.Sprintf("%sMutter%d", prefix, n), "F")
			side := f.person(fmt.Sprintf("%sSeite%d", prefix, n), sexes[n%3])
			f.family(father, mother, child, side)
			who[fmt.Sprintf("%sside%d", prefix, n)] = side
			d := side
			for k := 1; k <= down; k++ {
				c := f.person(fmt.Sprintf("%sSeite%d-%d", prefix, n, k), sexes[(n+k)%3])
				f.parent(d, c)
				d = c
			}
			if n == 1 {
				who[prefix+"father"], who[prefix+"mother"] = father, mother
			}
			child = father
			if viaMother {
				child = mother
			}
		}
	}
	line("", root, 5, 3, false)
	line("M", who["mother"], 3, 2, true)

	spouse := f.person("Gattin", "F")
	kids := []*pinPerson{f.person("Kind1", "M"), f.person("Kind2", "F"), f.person("Kind3", "")}
	f.family(root, spouse, kids...)
	who["spouse"], who["child"] = spouse, kids[0]
	d := kids[0]
	for k := 1; k <= 4; k++ {
		c := f.person(fmt.Sprintf("Nachfahr%d", k), sexes[k%3])
		f.parent(d, c)
		d = c
	}
	// the spouse's family, and her child of an earlier marriage
	sf, sm := f.person("Schwiegervater", "M"), f.person("Schwiegermutter", "F")
	f.family(sf, sm, spouse, f.person("Schwager", "M"), f.person("Schwaegerin", "F"), f.person("SchwagerX", ""))
	f.family(f.person("GattinGrossvater", "M"), f.person("GattinGrossmutter", "F"), sf, f.person("GattinTante", "F"))
	f.family(f.person("Frueher", "M"), spouse, f.person("Stieftochter", "F"), f.person("Stiefsohn", "M"), f.person("StiefkindX", ""))
	// married in
	f.family(kids[0], f.person("Schwiegertochter", "F"))
	f.family(f.person("Schwiegersohn", "M"), kids[1])
	f.family(who["father"], f.person("Stiefmutter", "F"))
	f.family(f.person("Stiefvater", "M"), who["mother"])
	f.family(f.person("StiefelternteilX", ""), who["Mmother"])
	f.family(who["side1"], f.person("GeschwisterGatte", "M"))
	f.family(who["side2"], f.person("OnkelGatte", ""))
	f.family(f.person("MSeiteGatte", "M"), who["Mside2"])
	f.person("Fremd", "M")
	return f, who
}

func TestGermanKinshipWords(t *testing.T) {
	var b strings.Builder
	for _, mode := range []string{"blood", "inlaw", "married-in", "self", "spouse"} {
		for up := 0; up <= 7; up++ {
			for down := 0; down <= 7; down++ {
				k := Kin{Up: up, Down: down, Mode: mode}
				fmt.Fprintf(&b, "%s %d/%d: %s | %s | %s\n", mode, up, down, k.Label("M"), k.Label("F"), k.Label(""))
			}
		}
	}
	pinned(t, "de/verwandtschaft-worte.txt", b.String())

	f, who := pinKinTree()
	tree, err := Parse(strings.NewReader(f.ged()))
	if err != nil {
		t.Fatal(err)
	}
	b.Reset()
	for _, from := range []string{"root", "child", "spouse", "side3", "Mside2"} {
		for _, to := range f.people {
			label := "—"
			if _, l, ok := tree.KinshipLabel(who[from].id, to.id); ok {
				label = l
			}
			fmt.Fprintf(&b, "%s > %s: %s\n", who[from].name, to.name, label)
		}
	}
	pinned(t, "de/verwandtschaft-baum.txt", b.String())
}

// --- the suggestions file ---

func pinSuggestions() []Suggestion {
	at := func(id, time, xref, real, user, old, cur string) Suggestion {
		return Suggestion{ChangeID: json.Number(id), ChangeTime: time, Xref: xref, RealName: real, UserName: user, OldGedcom: old, NewGedcom: cur}
	}
	const (
		erika = "Erika Beispiel"
		day   = "2026-12-21 "
		fam   = "0 @F1@ FAM\n1 HUSB @I77@\n1 MARR\n2 DATE 1 MAY 1920"
	)
	list := []Suggestion{
		suggestionAt(0),
		suggestionAt(1),
		at("14", day+"11:10:00", "I77", erika, erika, oldRec, ""),
		at("15", day+"11:20:00", "I77", "", "", oldRec+"\n1 OCCU Bäckerin\n2 DATE 1920", oldRec),
		at("16", day+"11:30:00", "I77", erika, "e", oldRec, "0 @I77@ INDI\n1 FAMS @F1@\n1 NAME Anna /Muster/\n2 GIVN Anna\n1 BIRT\n2 DATE 1 JAN 1900\n2 PLAC Musterdorf\n1 CHAN\n2 DATE 21 DEC 2026"),
		at("17", day+"11:40:00", "I77", erika, "e", oldRec, strings.Replace(oldRec, "1 NAME Anna /Muster/", "1 NAME Anne /Muster/", 1)),
		at("18", "gestern", "F1", erika, "e", fam, fam+"\n2 PLAC Musterdorf\n1 NOTE Die Trauung war im Mai."),
		at("19", day+"11:50:00", "F2", erika, "e", "", "0 @F2@ FAM\n1 HUSB @I78@"),
		taskSuggestion(taskRec + "\n2 _WT_USER e\n2 STAT completed\n2 _CDATE 5 JAN 2027\n2 _FAIL Archiv hat keine Bücher\n3 CONT vor 1900\n2 _WAY 1"),
		at("31", day+"12:10:00", "I77", erika, "e", taskRec, taskRec+"\n2 DATA Die Taufe war 1899.\n2 STAT completed"),
		at("32", day+"12:20:00", "I77", erika, "e", taskRec, taskRec+"\n2 STAT open\n1 OCCU Bäckerin"),
		at("33", day+"12:30:00", "X20", erika, "e", "", "0 @X20@ OBJE\n1 FILE aufgaben/antwort-1.jpg\n2 FORM jpg\n2 TITL Antwort des Archivs"),
		at("34", day+"12:40:00", "I77", erika, "e", taskRec, strings.Replace(taskRec, "2 _PRTY 2", "2 _PRTY 1", 1)),
	}
	list = append(list, uploadSuggestions("")...)
	list = append(list,
		at("43", day+"13:10:00", "I78", erika, "e", "0 @I78@ INDI\n1 NAME Bernd /Beispiel/", "0 @I78@ INDI\n1 NAME Bernd /Beispiel/\n1 OCCU Bäcker\n1 OBJE @X12@"),
		at("44", day+"13:20:00", "X13", "", "gast", "", "0 @X13@ OBJE\n1 FILE uploads/20261221-ff-1.pdf\n1 _UPL 20261221-ff\n2 _WT_USER gast\n2 DATE 21 DEC 2026\n2 _STAT unassigned"),
		at("45", day+"13:30:00", "I78", erika, "e", "0 @I78@ INDI\n1 NAME Bernd /Beispiel/", "0 @I78@ INDI\n1 NAME Bernd /Beispiel/\n1 OBJE @M99@"),
	)
	return list
}

func TestGermanSuggestionsFile(t *testing.T) {
	list := pinSuggestions()
	pinned(t, "de/offen.md", SuggestionsMarkdown(list))
	pinned(t, "de/offen-einer.md", SuggestionsMarkdown(list[:1]))
	pinned(t, "de/offen-keiner.md", SuggestionsMarkdown(nil))
	var b strings.Builder
	for _, s := range list {
		b.WriteString(s.Markdown() + "\n")
	}
	pinned(t, "de/offen-einzeln.md", b.String())
}

// --- what readers of a story see ---

func TestGermanStoryNotes(t *testing.T) {
	w := storyWorld(t)
	var b strings.Builder
	for _, c := range []struct {
		grundlage string
		von       []string
	}{
		{"belegt", nil}, {"erschlossen", []string{"S2"}}, {"ueberliefert", []string{"S2"}},
		{"erinnert", nil}, {"erinnert", []string{"S1"}}, {"erinnert", []string{"S2"}}, {"erinnert", []string{"S2", "S3"}}, {"erinnert", []string{"S9"}},
		{"gemischt", nil}, {"gemischt", []string{"S2"}}, {"gemischt", []string{"S3", "S2"}},
	} {
		s := &Story{Grundlage: c.grundlage, ErinnertVon: c.von}
		fmt.Fprintf(&b, "%s %v: %s\n", c.grundlage, c.von, w.Herkunft(s))
	}
	three := strings.Replace(storyGed, "1 AUTH Anna Neumann", "1 AUTH Anna Neumann; Karl Neumann ;Berta Kraus", 1)
	three = strings.Replace(three, "1 TITL Angaben von Anna Neumann, 2026", "1 TITL Angaben der Familie", 1)
	w3, err := NewStoryWorld(StoryInputs{GED: three, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen})
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"erinnert", "gemischt"} {
		fmt.Fprintf(&b, "%s drei, ohne Jahr: %s\n", g, w3.Herkunft(&Story{Grundlage: g, ErinnertVon: []string{"S2"}}))
	}
	for _, src := range []string{goodStory, rememberedStory} {
		s, _ := ParseStory("x.md", src)
		fmt.Fprintf(&b, "\n--- %s\n%s\n", s.Schluessel, w.StoryNote(s).Text)
	}
	pinned(t, "de/geschichten-notizen.txt", b.String())
}

// The forms of address the check reports, and the endings a word of the lexicon may carry.
func TestGermanAddressAndEndings(t *testing.T) {
	w := storyWorld(t)
	address := []string{"du", "dich", "dir", "dein", "deine", "deinen", "deinem", "deiner", "deines", "euch", "euer", "eure",
		"euren", "eurem", "eurer", "unser", "unsere", "unseren", "unserem", "unserer", "unseres"}
	for _, a := range address {
		_, fs := checkOne(t, w, strings.Replace(goodStory, "1985 heiratete Karl", "Und "+a+" Haus stand. 1985 heiratete Karl", 1))
		if got := findingTexts(fs, kindError); got != fmt.Sprintf("ERROR die-toepferei.md:36: address %q: a story is told in the third person", a) {
			t.Errorf("%s: %s", a, got)
		}
	}
	for _, a := range []string{"ihr", "wir", "uns", "sie", "duft", "deinetwegen", "eurerseits"} {
		_, fs := checkOne(t, w, strings.Replace(goodStory, "1985 heiratete Karl", "Und "+a+" Haus stand. 1985 heiratete Karl", 1))
		if got := findingTexts(fs, kindError); got != "" {
			t.Errorf("%s is no form of address the check knows: %s", a, got)
		}
	}
	term := []*LexEntry{{Schluessel: "buedner", Begriff: "Büdner"}}
	for _, end := range []string{"", "s", "es", "n", "en", "e", "er", "ern"} {
		body := "Der Büdner" + end + " kam."
		if got, _ := linkTerms(body, term, nil); got != "Der [Büdner"+end+"](L:buedner) kam." {
			t.Errorf("ending %q: %q", end, got)
		}
	}
	for _, end := range []string{"in", "em", "ens", "se", "chen"} {
		body := "Der Büdner" + end + " kam."
		if got, _ := linkTerms(body, term, nil); got != body {
			t.Errorf("%q is no ending of a word of the lexicon: %q", end, got)
		}
	}
}

// A surname of the tree is found folded and with its genitive or plural s, in the
// check of a story and in the material.
func TestGermanSurnameForms(t *testing.T) {
	w := storyWorld(t)
	for word, found := range map[string]bool{"Lindner": true, "Lindners": true, "LINDNERS": true, "Lindnern": false, "Lindnerin": false} {
		_, fs := checkOne(t, w, strings.Replace(goodStory, "1985 heiratete Karl", "Bei "+word+" war Licht. 1985 heiratete Karl", 1))
		if got := strings.Contains(findingTexts(fs, kindError), "name "+word+":"); got != found {
			t.Errorf("%s: reported %v, want %v", word, got, found)
		}
	}
	names := map[string]bool{"jaeger": true, "gross": true}
	for text, want := range map[string]int{"Jäger und Jaegers, die Großs, Gross": 4, "Jägern, Große": 0} {
		if n, _ := countSurnames(text, names); n != want {
			t.Errorf("countSurnames(%q) = %d, want %d", text, n, want)
		}
	}
}

// The word lists of the German pack are the ones the prompt file of the template
// carried before there were packs, in their order: the same findings in the same order.
func TestGermanWordLists(t *testing.T) {
	w, err := NewStoryWorld(StoryInputs{GED: storyGed, Chains: storyChains, Zeitbilder: storyZeitbilder, Epochen: testEpochen})
	if err != nil {
		t.Fatal(err)
	}
	shown := func(rules []wordRule) string {
		var out []string
		for _, r := range rules {
			out = append(out, r.show)
		}
		return strings.Join(out, "|")
	}
	if got, want := shown(w.forbidden), "Texterkennung|OCR|Index|Indizes|Scan*|Normdatei*|Archivsignatur*|Signatur|Beweiskette*|Indizienkette*|Belegkette*|Recherche*|"+
		"recherchiert|Fundstelle*|Datenbank*|Transkript*|wir fanden|wir wissen das|am Original|verlesen|steht nirgends|"+
		"noch nicht gefunden|nicht gefunden|Urgroß*|Urur*"; got != want {
		t.Errorf("forbidden words:\n got  %s\n want %s", got, want)
	}
	if got, want := shown(w.narrative), "erzähl*|erinner*|Erinnerung*|in der Familie|heißt es|hieß es|berichte*|hörte*|sagt|sagte*|wusste*|weiß|Gedächtnis"; got != want {
		t.Errorf("narrative words:\n got  %s\n want %s", got, want)
	}
	for _, r := range w.forbidden {
		if r.text != strings.ToLower(strings.TrimSuffix(r.show, "*")) || r.prefix != strings.HasSuffix(r.show, "*") {
			t.Errorf("rule %+v", r)
		}
	}
}
