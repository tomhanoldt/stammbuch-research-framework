package main

// Language packs: one file per language under lang/, the same sections and the same
// keys in each. German is pinned byte for byte in pin_de_test.go; here every pack is
// held against the German one, and English and Spanish are tried on the story check,
// the lexicon, the kinship words and the texts the tools write.

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// useLanguage switches the language of the run for one test.
func useLanguage(t *testing.T, code string) {
	t.Helper()
	l, err := loadLanguage(code)
	if err != nil {
		t.Fatal(err)
	}
	old := lang
	lang = l
	t.Cleanup(func() { lang = old })
}

func TestTheToolsSpeakGermanUnlessTold(t *testing.T) {
	if lang.Code != "de" || defaultLanguage != "de" {
		t.Errorf("the language of a run without -lang is %q, want de", lang.Code)
	}
	if got := strings.Join(languageCodes(), " "); got != "de en es" {
		t.Errorf("packs = %q, want de en es", got)
	}
}

func TestAnUnknownLanguageNamesThePacksThereAre(t *testing.T) {
	_, err := loadLanguage("fr")
	if err == nil || err.Error() != `unknown language "fr": there are packs for de, en, es (tools/lang/<code>.md)` {
		t.Errorf("err = %v", err)
	}
}

// No pack may silently lack a text: every label, phrase, fact, detail and month of
// the German pack is in every other pack, non-empty, and no pack has a key of its own.
func TestEveryPackHasEveryText(t *testing.T) {
	ref, err := readPack("de")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range languageCodes() {
		l, err := loadLanguage(code)
		if err != nil {
			t.Errorf("%s: %v", code, err)
			continue
		}
		for _, sec := range packTexts {
			if len(ref.texts[sec]) == 0 {
				t.Errorf("de: section %q is empty", sec)
			}
			for key := range ref.texts[sec] {
				if strings.TrimSpace(l.texts[sec][key]) == "" {
					t.Errorf("%s, %s: %s is missing or empty", code, sec, key)
				}
			}
			for key := range l.texts[sec] {
				if _, ok := ref.texts[sec][key]; !ok {
					t.Errorf("%s, %s: %s is not in the German pack", code, sec, key)
				}
			}
		}
		// the placeholders of a phrase are the same in every language
		for key, want := range ref.texts[packPhrases] {
			if got := l.texts[packPhrases][key]; placeholders(got) != placeholders(want) && key != "date.numeric" {
				t.Errorf("%s: %s fills %s, the German phrase %s", code, key, placeholders(got), placeholders(want))
			}
		}
		if len(l.forbidden) == 0 || len(l.narrative) == 0 || len(l.address) == 0 || len(l.quotes) == 0 || len(l.nameEndings) == 0 ||
			len(l.endings) < 2 || len(l.regionWords) == 0 || len(l.placeWords) == 0 || len(l.photoWords) == 0 {
			t.Errorf("%s: a list is empty", code)
		}
		if l.kin == nil {
			t.Errorf("%s: no kinship words", code)
		}
	}
}

// placeholders are the {names} of a phrase, sorted, each once.
func placeholders(s string) string {
	seen := map[string]bool{}
	for {
		_, rest, ok := strings.Cut(s, "{")
		if !ok {
			break
		}
		name, after, ok := strings.Cut(rest, "}")
		if !ok {
			break
		}
		seen[name], s = true, after
	}
	var names []string
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return strings.Join(names, " ")
}

// A pack that was edited wrongly says what is wrong with it.
func TestParsePackRefusesABrokenPack(t *testing.T) {
	good, err := packFiles.ReadFile("lang/de.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parsePack(string(good)); err != nil {
		t.Fatalf("the German pack: %v", err)
	}
	for name, c := range map[string]struct{ old, new, want string }{
		"unknown section": {"## Narrative words", "## Narative words", `unknown section "## Narative words"`},
		"missing section": {"## Photo words", "### Photo words", `section "## Photo words" is missing`},
		"section twice":   {"## Months", "## Labels", `section "## Labels" is there twice`},
		"no text":         {"- unnamed: unbekannt", "- unnamed:", `section "## Labels": "unnamed:", expected "- key: text"`},
		"no key":          {"- unnamed: unbekannt", "- unbekannt", `section "## Labels": "unbekannt", expected "- key: text"`},
		"key twice":       {"- and: und", "- unnamed: und", `section "## Labels": unnamed is there twice`},
		"label as phrase": {"- quote: „{text}“", "- and: „{text}“", "and is a label and a phrase"},
		"quotation marks": {"- » «", "- »«", `section "## Quotation marks": "»«", expected the opening mark`},
	} {
		_, err := parsePack(strings.Replace(string(good), c.old, c.new, 1))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %s", name, err, c.want)
		}
	}
	empty := string(good)[:strings.Index(string(good), "## Forms of address")] + "## Forms of address\n\n" +
		string(good)[strings.Index(string(good), "## Private words"):]
	if _, err := parsePack(empty); err == nil || !strings.Contains(err.Error(), `section "## Forms of address" is empty`) {
		t.Errorf("an empty list: err = %v", err)
	}

	ref, _ := readPack("de")
	short, err := parsePack(strings.Replace(strings.Replace(string(good), "- quay.none: ohne Bewertung\n", "", 1), "- and: und\n", "", 1))
	if err != nil {
		t.Fatal(err)
	}
	if err := short.lacks(ref); err == nil || err.Error() != `section "## Labels" has no text for and, quay.none (lang/de.md has them)` {
		t.Errorf("a pack that lacks texts: err = %v", err)
	}
}

// The words of the language come from its pack; what a family lists in its prompt
// file is added, each word once. A prompt file without lists is fine.
func TestTheFamilysWordsAddToThePack(t *testing.T) {
	in := StoryInputs{GED: storyGed, Chains: storyChains, Zeitbilder: storyZeitbilder, Epochen: testEpochen}
	w, err := NewStoryWorld(in)
	if err != nil {
		t.Fatalf("a prompt file without word lists: %v", err)
	}
	if len(w.forbidden) != len(lang.forbidden) || len(w.narrative) != len(lang.narrative) || len(w.common) != 0 {
		t.Errorf("without the family's lists the words are those of the pack: %d forbidden, %d narrative, %d common",
			len(w.forbidden), len(w.narrative), len(w.common))
	}
	in.Prompt = "## Forbidden words\n\n- Index\n- Quelle*\n- Kette*\n- signatur\n\n## Narrative words\n\n- erzähl*\n- so ging die Sage\n\n" +
		"## Words that are also surnames\n\n- Töpfer\n"
	if w, err = NewStoryWorld(in); err != nil {
		t.Fatal(err)
	}
	shown := func(rules []wordRule) string {
		var out []string
		for _, r := range rules {
			out = append(out, r.show)
		}
		return strings.Join(out, "|")
	}
	if got, want := shown(w.forbidden), shown(lang.forbidden)+"|Quelle*|Kette*"; got != want {
		t.Errorf("forbidden = %s\nwant %s", got, want)
	}
	if got, want := shown(w.narrative), shown(lang.narrative)+"|so ging die Sage"; got != want {
		t.Errorf("narrative = %s\nwant %s", got, want)
	}
	if !w.common["toepfer"] || len(w.common) != 1 {
		t.Errorf("the surnames that are also words are the family's: %v", w.common)
	}
	if len(lang.forbidden) != 25 || len(lang.narrative) != 13 {
		t.Errorf("the family's words must not get into the pack: %d forbidden, %d narrative", len(lang.forbidden), len(lang.narrative))
	}
}

// --- the story check in English and Spanish ---

func TestCheckWordsInEnglishAndSpanish(t *testing.T) {
	for code, c := range map[string]struct {
		text     string
		findings []string
		address  string
		memory   string
	}{
		"en": {
			text:     "We found it in the database, and your great-grandfather knew it. “Your letter came,” he wrote.",
			findings: []string{`research word "we found"`, `research word "database*"`, `research word "great-grand*"`, `address "your"`, `address "we"`},
			address:  `address "your"`,
			memory:   "Anna remembered the beans in her garden.",
		},
		"es": {
			text:     "Lo encontramos en la base de datos, y tu bisabuelo lo sabía. «Tu carta llegó», escribió.",
			findings: []string{`research word "encontramos"`, `research word "base de datos"`, `research word "bisabuel*"`, `address "tu"`},
			address:  `address "tu"`,
			memory:   "Anna recordaba las judías de su huerto.",
		},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			w := storyWorld(t)
			_, fs := checkOne(t, w, strings.Replace(goodStory, "1985 heiratete Karl", c.text+" 1985 heiratete Karl", 1))
			got := findingTexts(fs, kindError)
			for _, want := range c.findings {
				if !strings.Contains(got, want) {
					t.Errorf("no finding with %s in:\n%s", want, got)
				}
			}
			// a finding says where its word list is: the pack of the language, and the family's additions
			if where := "(tools/lang/" + code + ".md, Forbidden words; additions: STORY-PROMPT.md, Forbidden words)"; !strings.Contains(got, where) {
				t.Errorf("no finding names %s:\n%s", where, got)
			}
			if strings.Count(got, c.address) != 1 {
				t.Errorf("what stands in quotation marks is a quotation, not an address:\n%s", got)
			}
			if strings.Contains(got, `address "du"`) || strings.Contains(got, `"Urgroß*"`) {
				t.Errorf("the German words are not checked in %s:\n%s", code, got)
			}

			_, fs = checkOne(t, w, rememberedStory)
			if got := findingTexts(fs, kindError); !strings.Contains(got, ":26: a paragraph without evidence needs a narrative word (tools/lang/"+code+".md, Narrative words; additions: STORY-PROMPT.md, Narrative words)") {
				t.Errorf("a paragraph without a narrative word:\n%s", got)
			}
			_, fs = checkOne(t, w, strings.Replace(rememberedStory, "Im Garten wuchsen Bohnen.", c.memory, 1))
			if got := findingTexts(fs, kindError); strings.Contains(got, "narrative word") {
				t.Errorf("%q has a narrative word:\n%s", c.memory, got)
			}
		})
	}
}

// English reads "the US" like "us": the word is left out of the forms of address.
func TestEnglishAddressLeavesTheUSAlone(t *testing.T) {
	useLanguage(t, "en")
	w := storyWorld(t)
	_, fs := checkOne(t, w, strings.Replace(goodStory, "1985 heiratete Karl", "He left for the US. 1985 heiratete Karl", 1))
	if got := findingTexts(fs, kindError); got != "" {
		t.Errorf("findings:\n%s", got)
	}
}

func TestLinkTermsWithTheEndingsOfTheLanguage(t *testing.T) {
	for code, c := range map[string]struct {
		term  string
		cases map[string]string
	}{
		"en": {"cottager", map[string]string{
			"The cottager's son left.":     "The [cottager's](L:x) son left.",
			"All cottagers paid rent.":     "All [cottagers](L:x) paid rent.",
			"The cottagers’ common field.": "The [cottagers’](L:x) common field.",
			"Die cottagern kamen.":         "Die cottagern kamen.", // a German ending
		}},
		"es": {"labrador", map[string]string{
			"Los labradores del pueblo.": "Los [labradores](L:x) del pueblo.",
			"La labradora volvió.":       "La [labradora](L:x) volvió.",
			"Las labradoras volvieron.":  "Las [labradoras](L:x) volvieron.",
			"Die labradorn kamen.":       "Die labradorn kamen.",
		}},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			term := []*LexEntry{{Schluessel: "x", Begriff: c.term}}
			for body, want := range c.cases {
				if got, _ := linkTerms(body, term, nil); got != want {
					t.Errorf("got  %q\nwant %q", got, want)
				}
			}
		})
	}
}

func TestSurnamesFoldAndEndAsTheLanguageDoes(t *testing.T) {
	names := map[string]bool{"munoz": true, "lindner": true, "jones": true}
	for code, c := range map[string]struct {
		text string
		want int
	}{
		"de": {"Muñoz, Lindners, die Joneses", 1}, // German folds no ñ and knows no plural in -es
		"en": {"Muñoz, the Lindners, the Joneses", 3},
		"es": {"Muñoz y los Lindners", 2},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			if n, _ := countSurnames(c.text, names); n != c.want {
				t.Errorf("countSurnames(%q) = %d, want %d", c.text, n, c.want)
			}
		})
	}
	useLanguage(t, "es")
	if got := slug("Peñíscola, Castellón"); got != "peniscola-castellon" {
		t.Errorf("slug = %q", got)
	}
}

func TestRegionWordsOfTheLanguage(t *testing.T) {
	for code, c := range map[string][2]string{
		"en": {"Cobh, County Cork, Ireland", "Ireland/Cork"},
		"es": {"Lerma, Provincia de Burgos, España", "España/Burgos"},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			land, region := landRegion(c[0])
			if got := land + "/" + region; got != c[1] {
				t.Errorf("landRegion(%q) = %s, want %s", c[0], got, c[1])
			}
		})
	}
}

// --- kinship ---

type kinCase struct {
	k    Kin
	sex  string
	want string
}

var kinEnglish = []kinCase{
	{Kin{Mode: "self"}, "F", "self"},
	{Kin{Mode: "spouse"}, "F", "wife"},
	{Kin{Mode: "spouse"}, "", "spouse"},
	{Kin{Up: 1}, "M", "father"},
	{Kin{Up: 1}, "F", "mother"},
	{Kin{Up: 2, Side: sidePaternal}, "M", "grandfather on the father's side"},
	{Kin{Up: 2, Side: sideMaternal}, "F", "grandmother on the mother's side"},
	{Kin{Up: 3, Side: sidePaternal}, "F", "great-grandmother on the father's side"},
	{Kin{Up: 4, Side: sideMaternal}, "M", "great-great-grandfather on the mother's side"},
	{Kin{Up: 5}, "F", "great-great-great-grandmother"},
	{Kin{Down: 1}, "F", "daughter"},
	{Kin{Down: 1}, "", "child"},
	{Kin{Down: 2}, "M", "grandson"},
	{Kin{Down: 4}, "F", "great-great-granddaughter"},
	{Kin{Up: 1, Down: 1}, "M", "brother"},
	{Kin{Up: 2, Down: 1, Side: sidePaternal}, "M", "uncle on the father's side"},
	{Kin{Up: 2, Down: 1, Side: sideMaternal}, "F", "aunt on the mother's side"},
	{Kin{Up: 2, Down: 1}, "", "uncle or aunt"},
	{Kin{Up: 3, Down: 1, Side: sidePaternal}, "F", "great-aunt on the father's side"},
	{Kin{Up: 3, Down: 1}, "", "great-uncle or great-aunt"},
	{Kin{Up: 4, Down: 1, Side: sideMaternal}, "M", "great-great-uncle on the mother's side"},
	{Kin{Up: 1, Down: 2}, "F", "niece"},
	{Kin{Up: 1, Down: 3}, "M", "great-nephew"},
	{Kin{Up: 2, Down: 2, Side: sidePaternal}, "F", "cousin on the father's side"},
	{Kin{Up: 3, Down: 3, Side: sideMaternal}, "M", "second cousin on the mother's side"},
	{Kin{Up: 2, Down: 3}, "M", "first cousin once removed"},
	{Kin{Up: 4, Down: 2, Side: sidePaternal}, "F", "first cousin twice removed on the father's side"},
	{Kin{Up: 3, Down: 4}, "", "second cousin once removed"},
	{Kin{Up: 5, Down: 2}, "M", "first cousin 3 times removed"},
	{Kin{Up: 12, Down: 12}, "M", "11th cousin"},
	{Kin{Mode: "inlaw", Up: 1}, "F", "mother-in-law"},
	{Kin{Mode: "inlaw", Up: 1, Down: 1}, "M", "brother-in-law"},
	{Kin{Mode: "inlaw", Down: 1}, "F", "stepdaughter"},
	{Kin{Mode: "inlaw", Down: 2}, "M", "spouse's grandson"},
	{Kin{Mode: "inlaw", Up: 2, Down: 1, Side: sidePaternal}, "M", "spouse's uncle on the father's side"},
	{Kin{Mode: "married-in", Up: 1}, "M", "stepfather"},
	{Kin{Mode: "married-in", Up: 1, Down: 1}, "F", "sister-in-law"},
	{Kin{Mode: "married-in", Down: 1}, "F", "by marriage"},
}

var kinSpanish = []kinCase{
	{Kin{Mode: "self"}, "F", "la misma persona"},
	{Kin{Mode: "spouse"}, "M", "esposo"},
	{Kin{Mode: "spouse"}, "F", "esposa"},
	{Kin{Mode: "spouse"}, "", "cónyuge"},
	{Kin{Up: 1}, "M", "padre"},
	{Kin{Up: 1}, "F", "madre"},
	{Kin{Up: 2, Side: sidePaternal}, "M", "abuelo paterno"},
	{Kin{Up: 2, Side: sideMaternal}, "F", "abuela materna"},
	{Kin{Up: 2, Side: sideMaternal}, "", "abuelo o abuela por parte de madre"},
	{Kin{Up: 3, Side: sidePaternal}, "F", "bisabuela paterna"},
	{Kin{Up: 4, Side: sideMaternal}, "M", "tatarabuelo materno"},
	{Kin{Up: 5}, "F", "trastatarabuela"},
	{Kin{Up: 6}, "M", "quinto abuelo"},
	{Kin{Down: 1}, "F", "hija"},
	{Kin{Down: 1}, "", "hijo o hija"},
	{Kin{Down: 2}, "M", "nieto"},
	{Kin{Down: 3}, "F", "bisnieta"},
	{Kin{Down: 4}, "M", "tataranieto"},
	{Kin{Down: 5}, "F", "chozna"},
	{Kin{Up: 1, Down: 1}, "F", "hermana"},
	{Kin{Up: 2, Down: 1, Side: sidePaternal}, "M", "tío paterno"},
	{Kin{Up: 2, Down: 1, Side: sideMaternal}, "F", "tía materna"},
	{Kin{Up: 2, Down: 1}, "", "tío o tía"},
	{Kin{Up: 3, Down: 1, Side: sidePaternal}, "F", "tía abuela paterna"},
	{Kin{Up: 4, Down: 1, Side: sideMaternal}, "M", "tío bisabuelo materno"},
	{Kin{Up: 1, Down: 2}, "F", "sobrina"},
	{Kin{Up: 1, Down: 3}, "M", "sobrino nieto"},
	{Kin{Up: 1, Down: 4}, "F", "sobrina bisnieta"},
	{Kin{Up: 2, Down: 2, Side: sidePaternal}, "F", "prima paterna"},
	{Kin{Up: 3, Down: 3, Side: sideMaternal}, "M", "primo segundo materno"},
	{Kin{Up: 4, Down: 4}, "F", "prima tercera"},
	{Kin{Up: 3, Down: 2}, "M", "tío segundo"},
	{Kin{Up: 2, Down: 3}, "F", "sobrina segunda"},
	{Kin{Up: 4, Down: 2, Side: sidePaternal}, "F", "tía abuela segunda paterna"},
	{Kin{Up: 2, Down: 4}, "M", "sobrino nieto segundo"},
	{Kin{Up: 4, Down: 3}, "M", "tío tercero"},
	{Kin{Mode: "inlaw", Up: 1}, "F", "suegra"},
	{Kin{Mode: "inlaw", Up: 1, Down: 1}, "M", "cuñado"},
	{Kin{Mode: "inlaw", Down: 1}, "F", "hijastra"},
	{Kin{Mode: "inlaw", Down: 2}, "M", "nieto del cónyuge"},
	{Kin{Mode: "inlaw", Up: 2, Down: 1, Side: sidePaternal}, "M", "tío paterno del cónyuge"},
	{Kin{Mode: "married-in", Up: 1}, "F", "madrastra"},
	{Kin{Mode: "married-in", Up: 1, Down: 1}, "F", "cuñada"},
	{Kin{Mode: "married-in", Down: 1}, "M", "pariente político"},
}

func TestKinshipWordsInEnglishAndSpanish(t *testing.T) {
	for code, cases := range map[string][]kinCase{"en": kinEnglish, "es": kinSpanish} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			for _, c := range cases {
				if got := c.k.Label(c.sex); got != c.want {
					t.Errorf("Kin%+v.Label(%q) = %q, want %q", c.k, c.sex, got, c.want)
				}
			}
		})
	}
}

// Every position the German words name has a word in the other languages, for a man,
// a woman and someone whose sex the tree does not say.
func TestEveryKinshipPositionHasAWord(t *testing.T) {
	for _, code := range languageCodes() {
		l, err := loadLanguage(code)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"blood", "inlaw", "married-in", "self", "spouse"} {
			for up := 0; up <= 12; up++ {
				for down := 0; down <= 12; down++ {
					for _, side := range []string{"", sidePaternal, sideMaternal} {
						for _, sex := range []string{"M", "F", ""} {
							k := Kin{Up: up, Down: down, Side: side, Mode: mode}
							if got := l.kin.Label(k, sex); strings.TrimSpace(got) == "" || got != strings.TrimSpace(got) || strings.Contains(got, "  ") {
								t.Errorf("%s: %+v, sex %q: %q", code, k, sex, got)
							}
						}
					}
				}
			}
		}
	}
}

// From the tree: the side, and who someone married in through.
func TestKinshipLabelsOfATreeInEnglishAndSpanish(t *testing.T) {
	for code, cases := range map[string]map[[2]string]string{
		"en": {
			{"I16", "I10"}: "grandfather on the father's side",
			{"I16", "I20"}: "grandfather on the mother's side",
			{"I16", "I14"}: "aunt on the father's side",
			{"I16", "I18"}: "uncle on the mother's side",
			{"I16", "I15"}: "husband",
			{"I17", "I15"}: "brother-in-law · husband of Jan Alt (brother)",
			{"I12", "I20"}: "father-in-law · through Hanna Berg",
		},
		"es": {
			{"I16", "I10"}: "abuelo paterno",
			{"I16", "I20"}: "abuelo materno",
			{"I16", "I14"}: "tía paterna",
			{"I16", "I18"}: "tío materno",
			{"I16", "I15"}: "esposo",
			{"I17", "I15"}: "cuñado · esposo de Jan Alt (hermano)",
			{"I12", "I20"}: "suegro · a través de Hanna Berg",
		},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			tr := parseKin(t)
			for pair, want := range cases {
				if _, got, ok := tr.KinshipLabel(pair[0], pair[1]); !ok || got != want {
					t.Errorf("KinshipLabel(%s, %s) = %q, want %q", pair[0], pair[1], got, want)
				}
			}
		})
	}
}

// --- what the tools write ---

func TestDatesInEnglishAndSpanish(t *testing.T) {
	for code, cases := range map[string]map[string]string{
		"en": {
			"3 MAR 1990":                  "3 March 1990",
			"ABT 1960":                    "about 1960",
			"BEF 1940":                    "before 1940",
			"AFT 7 JUL 1906":              "after 7 July 1906",
			"CAL OCT 1902":                "October 1902 (calculated)",
			"FROM AUG 1907 TO 9 SEP 1908": "from August 1907 to 9 September 1908",
			"BET JUN 2014 AND 1 JUN 2015": "between June 2014 and 1 June 2015",
			"TO NOV 1910":                 "until November 1910",
		},
		"es": {
			"3 MAR 1990":                  "3 de marzo de 1990",
			"ABT 1960":                    "hacia 1960",
			"BEF 1940":                    "antes de 1940",
			"AFT 7 JUL 1906":              "después de 7 de julio de 1906",
			"CAL OCT 1902":                "octubre de 1902 (calculado)",
			"FROM AUG 1907 TO 9 SEP 1908": "de agosto de 1907 a 9 de septiembre de 1908",
			"BET JUN 2014 AND 1 JUN 2015": "entre junio de 2014 y 1 de junio de 2015",
			"TO NOV 1910":                 "hasta noviembre de 1910",
			"5 MAY":                       "5 de mayo",
		},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			for in, want := range cases {
				if got := readableDate(in); got != want {
					t.Errorf("readableDate(%q) = %q, want %q", in, got, want)
				}
			}
		})
	}
	useLanguage(t, "en")
	p := &Person{Birth: Event{Date: "EST 1772"}, Death: Event{Date: "AFT 1842"}}
	if got := lifespan(p); got != "(about 1772-after 1842)" {
		t.Errorf("lifespan = %q", got)
	}
}

func TestMaterialInEnglishAndSpanish(t *testing.T) {
	for code, c := range map[string]struct{ circle, person, stoff, orte []string }{
		"en": {
			circle: []string{"# People of the story\n\nMade from `tree/family.ged`",
				"- @I2@ Karl Neumann — reference person of this list · born about 1960, Lindenau, Musterkreis, Deutschland · Occupation: Schlosser · Descent: documented · living",
				"- @I4@ Otto Neumann — father of Karl Neumann · died before 1940, Brückstadt, Musterkreis, Deutschland · Occupation: Meilerknecht · not living",
				"## Name only (other spouses)\n\n- @I3@ Berta Kraus, married to @I2@ Karl Neumann",
				"## Counter-evidence\n\nDo not tell as fact, only in raetsel or legende"},
			person: []string{"# Karl Neumann (@I2@)\n\n- Kinship: reference person of this list\n- Role: anchor of a story\n- Life status: living\n- Sex: male\n",
				"- Parents: @I4@ Otto Neumann and @I5@ Frieda Alt, family @F2@ · descent: documented (PROVEN)",
				"- Family @F1@: married to Berta Kraus (@I3@) · Children: Anna Neumann (@I1@)",
				"## Facts\n\n### Birth — about 1960, Lindenau, Musterkreis, Deutschland",
				"- Source: @S1@ Kirchenbuch Lindenau · Nr. 4 · QUAY 3 (primary source, strong)",
				"- Picture: @O5@ Eine Karte · Dokument · bilder.tsv: karte.png (file missing)",
				"### Marriage — 12 June 1985, Lindenau, Musterkreis, Deutschland"},
			stoff: []string{"# Material: Story about I2 I4\n\nExcerpt from RAW-MATERIAL.md (N)",
				"| Anchor | Origin | Reason | People | Note | Words | Lines |",
				"| names people | @I2@ @I4@ | status BELEG |", "> ATTENTION: ENTFALLEN (dropped)"},
			orte: []string{`"Birth: Karl Neumann (@I2@), about 1960; Marriage: Karl Neumann (@I2@) and Berta Kraus (@I3@), 12 June 1985"`},
		},
		"es": {
			circle: []string{"# Personas de la historia\n\nGenerado a partir de `tree/family.ged`",
				"- @I2@ Karl Neumann — persona de referencia de esta lista · nacimiento: hacia 1960, Lindenau, Musterkreis, Deutschland · Oficio: Schlosser · Filiación: documentada · vive",
				"- @I4@ Otto Neumann — padre de Karl Neumann · defunción: antes de 1940, Brückstadt, Musterkreis, Deutschland · Oficio: Meilerknecht · no vive",
				"## Solo mencionar (otros cónyuges)\n\n- @I3@ Berta Kraus, cónyuge de @I2@ Karl Neumann",
				"## Contrapruebas\n\nNo contar como hecho, solo en raetsel o legende"},
			person: []string{"# Karl Neumann (@I2@)\n\n- Parentesco: persona de referencia de esta lista\n- Papel: ancla de una historia\n- Situación: vive\n- Sexo: masculino\n",
				"- Padres: @I4@ Otto Neumann y @I5@ Frieda Alt, familia @F2@ · filiación: documentada (PROVEN)",
				"- Familia @F1@: matrimonio con Berta Kraus (@I3@) · Hijos: Anna Neumann (@I1@)",
				"## Datos\n\n### Nacimiento — hacia 1960, Lindenau, Musterkreis, Deutschland",
				"- Fuente: @S1@ Kirchenbuch Lindenau · Nr. 4 · QUAY 3 (fuente primaria, fuerte)",
				"- Imagen: @O5@ Eine Karte · Dokument · bilder.tsv: karte.png (falta el archivo)",
				"### Matrimonio — 12 de junio de 1985, Lindenau, Musterkreis, Deutschland"},
			stoff: []string{"# Material: Historia sobre I2 I4\n\nExtracto de RAW-MATERIAL.md (N)",
				"| Ancla | Procedencia | Motivo | Personas | Aviso | Palabras | Líneas |",
				"| nombra personas | @I2@ @I4@ | estado BELEG |", "> ATENCIÓN: ENTFALLEN (suprimido)"},
			orte: []string{`"Nacimiento: Karl Neumann (@I2@), hacia 1960; Matrimonio: Karl Neumann (@I2@) y Berta Kraus (@I3@), 12 de junio de 1985"`},
		},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			dir, src := writeMaterialFixture(t)
			out := filepath.Join(dir, "material")
			rep, err := WriteMaterial([]string{"I2", "I4"}, src, out)
			if err != nil {
				t.Fatal(err)
			}
			for file, wants := range map[string][]string{"personenkreis.md": c.circle, "personen/I2.md": c.person, "stoff.md": c.stoff, "orte.json": c.orte} {
				text := readFile(t, filepath.Join(out, filepath.FromSlash(file)))
				for _, want := range wants {
					if !strings.Contains(text, want) {
						t.Errorf("%s lacks %q:\n%s", file, want, text)
					}
				}
			}
			// the index of stoff.md points at its lines, however long the introduction is
			lines := strings.Split(readFile(t, filepath.Join(out, "stoff.md")), "\n")
			for _, u := range rep.Stoff {
				if !strings.HasPrefix(lines[u.From-1], "## ["+u.Anchor+"] ") {
					t.Errorf("line %d is %q, want the heading of %s", u.From, lines[u.From-1], u.Anchor)
				}
			}
			// data format: the columns of bilder.tsv and their values are the same in every language
			if tsv := readFile(t, filepath.Join(out, "bilder.tsv")); !strings.HasPrefix(tsv, mediaHeader+"\n") || !strings.Contains(tsv, "\tFoto\tja\t") {
				t.Errorf("bilder.tsv:\n%s", tsv)
			}
		})
	}
}

func TestSuggestionsInEnglishAndSpanish(t *testing.T) {
	for code, c := range map[string]struct{ one, list, none []string }{
		"en": {
			one: []string{"## Suggestion 12\n\n- ID: 12\n- Time: 21 December 2026 10:15:00\n- From: Erika Beispiel (ebeispiel)\n- Record: @I77@ INDI, Anna Muster\n- Kind: changed\n",
				"### Points to research\n\n- Check the claim: Anna Muster (@I77@), BIRT: DATE 1 JAN 1900 → DATE 2 JAN 1900\n",
				"### Source rule\n\nThe statement is itself a source: SOUR \"Oral information Erika Beispiel, 21 December 2026\", QUAY 1."},
			list: []string{"# Open suggestions from the family\n\nMade by `make suggestions`", "\n3 open suggestions.\n",
				"- Document: read, document, assign: @X12@ “Sterbeurkunde Oma Anna”\n  - Key: 20261221-ab12cd34\n  - Uploaded by: ebeispiel, 21 DEC 2026\n",
				"  - Linked: Anna Muster (@I77@), suggestion 41; task \"Taufe von Anna Muster anfragen\" at Anna Muster (@I77@), suggestion 42\n  - _STAT unassigned: no\n"},
			none: []string{"No open suggestions.\n"},
		},
		"es": {
			one: []string{"## Sugerencia 12\n\n- ID: 12\n- Fecha y hora: 21/12/2026 10:15:00\n- De: Erika Beispiel (ebeispiel)\n- Registro: @I77@ INDI, Anna Muster\n- Tipo: modificado\n",
				"### Puntos por investigar\n\n- Comprobar la afirmación: Anna Muster (@I77@), BIRT: DATE 1 JAN 1900 → DATE 2 JAN 1900\n",
				"### Regla de fuentes\n\nLa afirmación es en sí misma una fuente: SOUR «Información oral Erika Beispiel, 21/12/2026», QUAY 1."},
			list: []string{"# Sugerencias abiertas de la familia\n\nGenerado por `make suggestions`", "\n3 sugerencias abiertas.\n",
				"- Documento: leer, documentar, asignar: @X12@ «Sterbeurkunde Oma Anna»\n  - Clave: 20261221-ab12cd34\n  - Subido por: ebeispiel, 21 DEC 2026\n",
				"  - Enlazado: Anna Muster (@I77@), sugerencia 41; tarea «Taufe von Anna Muster anfragen» en Anna Muster (@I77@), sugerencia 42\n  - _STAT unassigned: no\n"},
			none: []string{"No hay sugerencias abiertas.\n"},
		},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			for text, wants := range map[string][]string{
				suggestionAt(0).Markdown():                   c.one,
				SuggestionsMarkdown(uploadSuggestions("")):   c.list,
				SuggestionsMarkdown(nil):                     c.none,
				SuggestionsMarkdown(pinSuggestions()) + "\n": nil, // every branch finds its text
			} {
				for _, want := range wants {
					if !strings.Contains(text, want) {
						t.Errorf("lacks %q:\n%s", want, text)
					}
				}
			}
		})
	}
}

func TestStoryNotesInEnglishAndSpanish(t *testing.T) {
	for code, c := range map[string][5]string{
		"en": {"This is how Anna Neumann remembers it, 2026.", "This is how the family tells it.",
			"Some of it is told by Anna Neumann and Die forschende Person, 2026.", "*Picture: Die Töpferei 1985.*", "Story"},
		"es": {"Así lo recuerda Anna Neumann, 2026.", "Así se cuenta en la familia.",
			"Parte de ello lo cuentan Anna Neumann y Die forschende Person, 2026.", "*Imagen: Die Töpferei 1985.*", "Historia"},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			w := storyWorld(t)
			s, _ := ParseStory("annas-garten.md", rememberedStory)
			if got := w.Herkunft(s); got != c[0] {
				t.Errorf("herkunft = %q, want %q", got, c[0])
			}
			if got := w.Herkunft(&Story{Grundlage: "ueberliefert"}); got != c[1] {
				t.Errorf("herkunft = %q, want %q", got, c[1])
			}
			if got := w.Herkunft(&Story{Grundlage: "gemischt", ErinnertVon: []string{"S2", "S3"}}); got != c[2] {
				t.Errorf("herkunft = %q, want %q", got, c[2])
			}
			g, _ := ParseStory("die-toepferei.md", goodStory)
			if n := w.StoryNote(g); !strings.Contains(n.Text, c[3]) || n.Type != c[4] || n.Refn != "G:die-toepferei" {
				t.Errorf("note = %+v", n)
			}
		})
	}
}

// The code and the packs name the same texts: every label and phrase the code asks
// for is in the German pack (asking for another would stop a run), and the pack has no
// text the code never asks for.
func TestTheCodeAndThePackNameTheSameTexts(t *testing.T) {
	// the pages of the booklet and the poster ask in their templates: {{t "key"}}, (tm "key" …)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	pages, err := filepath.Glob("*.html")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, pages...)
	literal := regexp.MustCompile(`"([a-z_]+(?:\.[a-z0-9_]+)*\.?)"`)
	asked := regexp.MustCompile(`(?:\b(?:tx|lang\.text)\(|[{(]-?\s*tm?\s+)"([^"]+)"`)
	literals := map[string]bool{}
	ref, _ := readPack("de")
	has := func(key string) bool {
		_, label := ref.texts[packLabels][key]
		_, phrase := ref.texts[packPhrases][key]
		return label || phrase
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src := readFile(t, f)
		for _, m := range literal.FindAllStringSubmatch(src, -1) {
			literals[m[1]] = true
		}
		for _, m := range asked.FindAllStringSubmatch(src, -1) {
			if key := m[1]; !strings.HasSuffix(key, ".") && !has(key) {
				t.Errorf("%s asks for %q, which is no label or phrase of lang/de.md", f, key)
			}
		}
	}
	for _, sec := range []string{packLabels, packPhrases} {
		for key := range ref.texts[sec] {
			used := literals[key]
			for l := range literals {
				// "living."+status, key+".many"
				used = used || (strings.Contains(l, ".") && strings.HasPrefix(key, strings.TrimSuffix(l, ".")+"."))
			}
			if !used {
				t.Errorf("lang/de.md, %s: the code never asks for %s", sec, key)
			}
		}
	}
}

// The generations of the ancestors as a group, for the booklet and the poster.
func TestGenerationTitlesInEnglishAndSpanish(t *testing.T) {
	for code, want := range map[string][]string{
		"en": {"", "Parents", "Grandparents", "Great-grandparents", "Great-great-grandparents", "Great-great-great-grandparents"},
		"es": {"", "Padres", "Abuelos", "Bisabuelos", "Tatarabuelos", "Trastatarabuelos", "Quintos abuelos", "Sextos abuelos"},
	} {
		t.Run(code, func(t *testing.T) {
			useLanguage(t, code)
			for g, w := range want {
				if got := generationTitle(g); got != w {
					t.Errorf("generationTitle(%d) = %q, want %q", g, got, w)
				}
			}
		})
	}
}

// The lists of the booklet and the poster: which file names tell a portrait or a
// cut-out, how a country follows "in", which states of today a former state covers.
func TestAncestorListsOfThePacks(t *testing.T) {
	for _, c := range []struct{ code, portrait, cut, country, in, region, state string }{
		{"de", "s1-portraet-karl.jpeg", "film-ausschnitt.png", "Slowakei", "der Slowakei", "Sowjetunion", "Russland"},
		{"en", "portrait-of-karl.jpeg", "film-crop.png", "Netherlands", "the Netherlands", "Soviet Union", "Russia"},
		{"es", "retrato-karl.jpeg", "recorte-pelicula.png", "Países Bajos", "los Países Bajos", "Unión Soviética", "Rusia"},
	} {
		t.Run(c.code, func(t *testing.T) {
			useLanguage(t, c.code)
			if !lang.isPortrait(c.portrait) || lang.isPortrait("brief.jpeg") {
				t.Errorf("portrait words")
			}
			if !lang.isCutOut(c.cut) || lang.isCutOut(c.portrait) {
				t.Errorf("cut-out words")
			}
			if got := lang.countryIn(c.country); got != c.in {
				t.Errorf("countryIn(%q) = %q", c.country, got)
			}
			if got := lang.countryIn("Polen"); got != "Polen" {
				t.Errorf("a country without an entry stays: %q", got)
			}
			if !lang.regionCovers(c.region, c.state) || lang.regionCovers(c.region, "Deutschland") {
				t.Errorf("%s covers %s, not Germany", c.region, c.state)
			}
			everyone := map[string]string{"de": "Europa", "en": "Europe", "es": "Europa"}[c.code]
			if !lang.regionCovers(everyone, "Irgendwo") {
				t.Errorf("%s covers everyone", everyone)
			}
		})
	}
	if _, err := parsePack(strings.Replace(readFile(t, "lang/de.md"), "- Europa: *", "- Europa *", 1)); err == nil ||
		!strings.Contains(err.Error(), `section "## Epoch regions": "Europa *"`) {
		t.Errorf("a broken region: err = %v", err)
	}
}

// A booklet for readers of another language names the states in their words, whatever language the tree writes them in.
func TestCountryNamesFollowTheReadersLanguage(t *testing.T) {
	for _, c := range []struct{ code, tree, name, in string }{
		{"de", "España", "Spanien", "Spanien"},
		{"de", "Spain", "Spanien", "Spanien"},
		{"de", "Países Bajos", "Niederlande", "den Niederlanden"},
		{"de", "estados unidos", "USA", "den USA"},
		{"en", "Slowakei", "Slovakia", "Slovakia"},
		{"en", "Niederlande", "Netherlands", "the Netherlands"},
		{"es", "Niederlande", "Países Bajos", "los Países Bajos"},
		{"es", "Deutschland", "Alemania", "Alemania"},
	} {
		t.Run(c.code+" "+c.tree, func(t *testing.T) {
			useLanguage(t, c.code)
			if got := lang.countryName(c.tree); got != c.name {
				t.Errorf("countryName(%q) = %q, want %q", c.tree, got, c.name)
			}
			if got := lang.countryIn(lang.countryName(c.tree)); got != c.in {
				t.Errorf("after \"in\": %q, want %q", got, c.in)
			}
		})
	}
}

func TestCountryNamesLeaveTheLanguagesOwnWordsAsWritten(t *testing.T) {
	for _, name := range []string{"Deutschland", "Tschechische Republik", "Großbritannien", "Atlantis", "Preußen", ""} {
		if got := lang.countryName(name); got != name {
			t.Errorf("countryName(%q) = %q in a German booklet", name, got)
		}
	}
}

func TestEveryPackNamesTheSameCountries(t *testing.T) {
	german, err := readPack("de")
	if err != nil {
		t.Fatal(err)
	}
	if len(german.countryNames) < 30 {
		t.Fatalf("only %d countries in the German pack", len(german.countryNames))
	}
	for _, code := range languageCodes() {
		pack, err := readPack(code)
		if err != nil {
			t.Fatal(err)
		}
		for c := range german.countryNames {
			if len(pack.countryNames[c]) == 0 {
				t.Errorf("lang/%s.md has no name for %s", code, c)
			}
		}
		for c := range pack.countryNames {
			if len(german.countryNames[c]) == 0 {
				t.Errorf("lang/%s.md names %s, the German pack does not", code, c)
			}
		}
	}
}

// The tree and epochs.tsv are written in the folder's words: which epochs concern a side is
// asked of the folder's pack, also when the poster is made for readers of another language.
func TestEpochsForAsksThePackOfTheFolder(t *testing.T) {
	german := lang
	epochs := []Epoch{{Name: "Aufklärung", Region: "Europa"}, {Name: "Weimarer Republik", Region: "Deutschland"}, {Name: "Gilded Age", Region: "Vereinigte Staaten"}}
	born := map[string]bool{"Deutschland": true}
	names := func(es []Epoch) string {
		var out []string
		for _, e := range es {
			out = append(out, e.Name)
		}
		return strings.Join(out, ", ")
	}
	if got := names(epochsFor(epochs, born)); got != "Aufklärung, Weimarer Republik" {
		t.Fatalf("in German: %s", got)
	}
	useLanguage(t, "en")
	folder = german
	t.Cleanup(func() { folder = nil })
	if got := names(epochsFor(epochs, born)); got != "Aufklärung, Weimarer Republik" {
		t.Errorf("for English readers of a German folder: %s", got)
	}
}

// The research word for a chain of evidence is the compound: the bare word is also an iron chain, a
// chain of hills or one around a neck, and a story may tell of those.
func TestTheWordForAChainOfEvidenceIsNotAnIronChain(t *testing.T) {
	for code, c := range map[string]struct{ story, research string }{
		"de": {"die kette am tor, zwei ketten aus eisen", "die beweiskette hält, eine indizienkette"},
		"en": {"the chain on the gate, two iron chains", "the proof chain holds, a chain of evidence"},
		"es": {"la cadena del portón, dos cadenas de hierro", "la cadena de pruebas, la cadena probatoria"},
	} {
		l, err := loadLanguage(code)
		if err != nil {
			t.Fatal(err)
		}
		found := func(text string) (n int) {
			for _, r := range l.forbidden {
				n += len(findWord(text, r))
			}
			return n
		}
		if n := found(c.story); n != 0 {
			t.Errorf("%s: %q is told of a chain of iron, %d words are forbidden in it", code, c.story, n)
		}
		if n := found(c.research); n < 2 {
			t.Errorf("%s: %q names the chain of evidence twice, %d found", code, c.research, n)
		}
	}
}
