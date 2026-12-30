// Command tools is the tool of the family research: it checks the stories and the
// lexicon against the tree, checks that everything shown has a source, builds the
// material package for a story, writes the import files for the app and the family's
// open suggestions.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	in := flag.String("ged", "../tree/family.ged", "GEDCOM file to read")
	out := flag.String("out", "", "directory to write the material package into; with -booklet or -poster the HTML file to write")
	list := flag.Bool("list", false, "list everyone in the file with their id")
	webtrees := flag.String("import-file", "", "write a webtrees import file: the GEDCOM plus chains, documents and coordinates")
	ketten := flag.String("chains", "../PROOF-CHAINS.md", "proof chains for -import-file")
	orte := flag.String("places", "../places.geojson", "places with coordinates for -import-file")
	dokumente := flag.String("documents", "../METHODS.md,../TIME-PICTURES.md,../CONTRADICTIONS.md", "comma-separated research documents for -import-file")
	ortsdaten := flag.String("places-file", "", "write webtrees' geographic data as GeoJSON: a point for every level of every place")
	vorschlaege := flag.String("suggestions", "", "pending JSON of webtrees (make pending): write the family's open suggestions to -open")
	archiv := flag.String("archive", "", "archived pending JSON files of this family's app (glob, its backups/pending-*.json) for -suggestions; empty: none")
	erledigt := flag.String("done", "../scratchpad/suggestions/done.txt", "done list for -suggestions: one change_id per line, # comments")
	offen := flag.String("open", "../scratchpad/suggestions/open.md", "where -suggestions writes the open suggestions")
	count := flag.Bool("count", false, "with -suggestions: print only the number of open suggestions (for make)")
	quellen := flag.String("sources", "", "check that every person and every shown claim has a SOUR and that parents' years fit their children's: report the gaps of this GEDCOM file, exit 1 if there are any")
	warn := flag.Bool("warn", false, "with -sources: only report, always exit 0")
	transcript := flag.String("transcript", "", "what the model heard in a voice message (the JSON of server/transcribe): write the text the family checks to -out")
	threshold := flag.Float64("threshold", 0.7, "with -transcript: a word the model gave less than this is marked [?]")
	vocabulary := flag.String("vocabulary", "", "write the given names, surnames and places of -ged to this file, one per line, the most frequent first: they tell the model that hears a voice message how they are spelt")
	vocabularyFirst := flag.String("first", "", "with -vocabulary: names and places to put first, separated by commas (who speaks, whom they speak of)")
	material := flag.String("material", "", "write the material package of a story for these people (\"I2 I3\") into the directory -out")
	stoff := flag.String("raw", "../RAW-MATERIAL.md,../PROOF-CHAINS.md,../CONTRADICTIONS.md,../TIME-PICTURES.md", "comma-separated narrative files for -material")
	urkunden := flag.String("facsimiles", "../scratchpad/facsimiles", "where the pictures lie")
	geschichtenDir := flag.String("stories-dir", "../stories", "directory of the stories")
	geschichtenCheck := flag.Bool("stories-check", false, "check the stories against the tree: report, exit 1 on errors")
	geschichtenOut := flag.String("stories-out", "", "check the stories and write them for webtrees into this directory (geschichten.json, texte/, bilder/)")
	schluessel := flag.String("key", "", "with -stories-check: only this story")
	prompt := flag.String("prompt", "../STORY-PROMPT.md", "the rules of a story, with the word lists of the check")
	zeitbilder := flag.String("time-pictures", "../TIME-PICTURES.md", "time pictures a story may cite")
	epochen := flag.String("epochs", "../epochs.tsv", "the epochs a story may name")
	lexikon := flag.String("lexicon", "../lexicon", "directory of the lexicon: words of the stories explained")
	repo := flag.String("repo", "..", "the repo, for the state of the tree at a story's stand.ged (git show)")
	ahnen := flag.String("booklet", "", "write the page of the booklet of this person's ancestors (\"I1\") to -out, to be printed to PDF: what is known, the tree at a glance, their stories, a dictionary, the register and the open questions to the family")
	ahnenPoster := flag.String("poster", "", "write the page of the poster of this person's ancestors (\"I1\") to -out, to be printed to PDF: every generation on one large page")
	uebersetzungStand := flag.String("translation-state", "", "print the state of this story's words (schluessel), which a translation names as stand.original")
	splitFile := flag.String("split", "", "a sheet with several photos (JPEG or PNG): cut it into its photos, written to -out with a picture of the sheet that shows the pieces; nothing else is touched")
	splitCut := flag.String("cut", "", "with -split: the pieces by hand instead of found, each left,top,width,height in per cent of the sheet, separated by spaces")
	splitTurn := flag.String("turn", "", "with -split: set pieces upright, number:degrees clockwise (90, 180, 270), separated by spaces, e.g. \"2:90 5:180\"")
	stampKeys := flag.String("stories-stamp", "", "the schluessel of stories that were read against a change of the tree, separated by spaces: set their stand.ged to the current commit and stand.geprueft to today; only stories the check calls STALE")
	standAlt := flag.String("state-old", "", "after a rebase: the commit the stories' stand.ged names; with -state-new")
	standNeu := flag.String("state-new", "", "after a rebase: the commit that replaced -state-old; the stories are switched to it if the tree and the chains are the same at both")
	wordsRewrite := flag.Bool("words", false, "the format words of -chains and -ged (labels of chains, status, marks, the parts of a task's note) in the folder's language: tell how many lines would change; with -write, change them")
	wordsWrite := flag.Bool("write", false, "with -words or -names: write the files")
	names := flag.String("names", "", "a research folder: tell which of its files and folders still have the names from before 28 December 2026 and which of its texts name them; with -write, move the files and rewrite those names (the tree, the stories and the lexicon are never changed)")
	readerLang := flag.String("reader-lang", "", "with -booklet or -poster: the language of its readers, the code of a pack: the page's own words are that pack's, and a story is taken in its finished translation into that language where there is one")
	language := flag.String("lang", defaultLanguage, "the language the stories are written in: the code of a pack in tools/lang ("+strings.Join(languageCodes(), ", ")+")")
	flag.Parse()
	l, err := loadLanguage(*language)
	if err != nil {
		fail(err)
	}
	lang = l
	if *names != "" {
		report, err := renameFolder(*names, *wordsWrite)
		if err != nil {
			fail(err)
		}
		for _, line := range report {
			fmt.Println(line)
		}
		switch {
		case len(report) == 0:
			fmt.Println("the folder has the names of today, and its texts name nothing by an old one")
		case !*wordsWrite:
			fmt.Println("nothing was changed: run again with WRITE=1")
		}
		return
	}
	if *wordsRewrite {
		if err := rewriteWords(*ketten, *in, *wordsWrite); err != nil {
			fail(err)
		}
		return
	}
	si := storySources{ged: *in, ketten: *ketten, zeitbilder: *zeitbilder, epochen: *epochen, prompt: *prompt, orte: *orte, urkunden: *urkunden, repo: *repo}

	if *ahnen != "" || *ahnenPoster != "" {
		if *out == "" {
			fail(fmt.Errorf("-booklet and -poster need -out <file.html>"))
		}
		reader, err := readerPack(*readerLang)
		if err != nil {
			fail(err)
		}
		if *ahnen != "" {
			err = writeAhnen(si, *geschichtenDir, *lexikon, strings.Trim(*ahnen, "@"), *out, *readerLang, reader)
		} else {
			err = writePoster(si, strings.Trim(*ahnenPoster, "@"), *out, reader)
		}
		if err != nil {
			fail(err)
		}
		return
	}

	if *standAlt != "" || *standNeu != "" {
		if err := switchStand(*repo, *geschichtenDir, *standAlt, *standNeu); err != nil {
			fail(err)
		}
		return
	}

	if *splitFile != "" {
		if *out == "" {
			fail(fmt.Errorf("-split needs -out <folder>"))
		}
		report, err := SplitSheet(*splitFile, *out, *splitCut, *splitTurn)
		if err != nil {
			fail(err)
		}
		fmt.Println(strings.Join(report, "\n"))
		fmt.Printf("%d pieces of %s in %s; look at %s-uebersicht.jpg first\n", len(report), filepath.Base(*splitFile), *out,
			strings.TrimSuffix(filepath.Base(*splitFile), filepath.Ext(*splitFile)))
		return
	}

	if *stampKeys != "" {
		if err := stampStand(si, *geschichtenDir, strings.Fields(*stampKeys)); err != nil {
			fail(err)
		}
		return
	}

	if *uebersetzungStand != "" {
		state, err := originalStateOf(*geschichtenDir, *uebersetzungStand)
		if err != nil {
			fail(err)
		}
		fmt.Println(state)
		return
	}

	if *geschichtenCheck || *geschichtenOut != "" {
		if err := runStories(si, *geschichtenDir, *lexikon, *schluessel, *geschichtenOut); err != nil {
			fail(err)
		}
		return
	}

	if *material != "" {
		if *out == "" {
			fail(fmt.Errorf("-material needs -out <directory>"))
		}
		if err := writeMaterial(*in, strings.Fields(strings.ReplaceAll(*material, ",", " ")), strings.Split(*stoff, ","), *orte, *urkunden, *geschichtenDir, *out); err != nil {
			fail(err)
		}
		return
	}

	if *transcript != "" {
		tr, err := readTranscript(*transcript)
		if err != nil {
			fail(err)
		}
		if *out == "" {
			fail(fmt.Errorf("-transcript needs -out <file>"))
		}
		if err := os.WriteFile(*out, []byte(renderTranscript(tr, *threshold)), 0o644); err != nil {
			fail(err)
		}
		return
	}

	if *vocabulary != "" {
		f, err := os.Open(*in)
		if err != nil {
			fail(err)
		}
		tree, err := Parse(f)
		f.Close()
		if err != nil {
			fail(err)
		}
		words := treeVocabulary(tree, strings.Split(*vocabularyFirst, ","))
		if err := os.WriteFile(*vocabulary, []byte(strings.Join(words, "\n")+"\n"), 0o644); err != nil {
			fail(err)
		}
		return
	}

	if *quellen != "" {
		n, err := reportSources(*quellen, os.Stdout)
		if err != nil {
			fail(err)
		}
		if n > 0 && !*warn {
			fmt.Fprintf(os.Stderr, "%d findings (a missing SOUR, or years of parents and children that do not fit)\n", n)
			os.Exit(1)
		}
		return
	}

	if *vorschlaege != "" {
		n, err := writeSuggestions(*vorschlaege, *archiv, *erledigt, *offen)
		if err != nil {
			fail(err)
		}
		if *count {
			fmt.Println(n)
		} else {
			fmt.Printf("%s written: %d open suggestions\n", *offen, n)
		}
		return
	}

	if *ortsdaten != "" {
		if err := writeLocations(*in, *orte, *ortsdaten); err != nil {
			fail(err)
		}
		return
	}

	if *webtrees != "" {
		if err := writeImport(*in, *ketten, *orte, strings.Split(*dokumente, ","), si, *geschichtenDir, *webtrees); err != nil {
			fail(err)
		}
		return
	}

	if !*list {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	f, err := os.Open(*in)
	if err != nil {
		fail(err)
	}
	defer f.Close()

	tree, err := Parse(f)
	if err != nil {
		fail(err)
	}
	if len(tree.People) == 0 {
		fail(fmt.Errorf("no individuals found in %s", *in))
	}

	for _, id := range sortedPeople(tree) {
		p := tree.People[id]
		fmt.Printf("%-5s %s %s\n", id, p.Name(), lifespan(p))
	}
}

// usage is what a run without any mode prints.
const usage = `usage: tools <mode> [flags]

modes:
  -list                    list everyone in the GEDCOM with their id
  -sources <ged>           check that every person and every shown claim has a SOUR
  -stories-check       check the stories and the lexicon against the tree
  -stories-out <dir>   check the stories and write them for the app into <dir>
  -material "I2 I3"        write the material package of a story for these people (needs -out <dir>)
  -import-file <file>         write the import file for the app
  -places-file <file>        write the app's geographic data as GeoJSON
  -suggestions <file>      write the family's open suggestions from the app's pending JSON
  -booklet I1 -out <file>    write the booklet of a person's ancestors (HTML, for print); -reader-lang <code> for readers of another language
  -poster I1 -out <file>  write the poster of a person's ancestors (HTML, one large page)
  -split <file> -out <folder>    cut a sheet with several photos into its photos; -cut "l,t,w,h …" by hand, -turn "2:90" upright
  -stories-stamp "a b"           stories read against a change of the tree: set their stand.ged to the current commit
  -state-old <c> -state-new <c>  after a rebase: switch the stories' stand.ged from one commit to the other
  -translation-state <schluessel>  print the state of a story's words, which a translation names as stand.original

every mode takes -lang <code>, the language the stories are written in (a pack in tools/lang, default de)
all flags: tools -h
`

// writeImport builds the webtrees import file and says what it could not place.
func writeImport(ged, ketten, orte string, dokumente []string, si storySources, geschichten, out string) error {
	src, err := os.ReadFile(ged)
	if err != nil {
		return err
	}
	md, err := os.ReadFile(ketten)
	if err != nil {
		return err
	}
	notes, err := ParseChains(string(md))
	if err != nil {
		return err
	}
	for _, d := range dokumente {
		text, err := os.ReadFile(d)
		if err != nil {
			return err
		}
		notes = append(notes, DocumentNote(d, string(text)))
	}
	w, stories, err := loadCheckedStories(si, geschichten, "")
	if err != nil {
		return err
	}
	storyIDs := map[string]string{}
	for _, s := range stories {
		n := w.StoryNote(s)
		if other, dup := storyIDs[n.ID]; dup {
			return fmt.Errorf("stories %s and %s would get the same note ID %s", other, s.Schluessel, n.ID)
		}
		storyIDs[n.ID] = s.Schluessel
		notes = append(notes, n)
	}
	f, err := os.Open(orte)
	if err != nil {
		return err
	}
	defer f.Close()
	places, err := ParsePlaces(f)
	if err != nil {
		return fmt.Errorf("%s: %w", orte, err)
	}

	merged, rep, err := BuildImport(string(src), notes, places)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, []byte(merged), 0o644); err != nil {
		return err
	}

	fmt.Printf("%s written: %d notes, %d links at %d people, %d places with coordinates (%d lines)\n",
		out, rep.Notes, rep.Links, rep.People, rep.PlacesMapped, rep.PlaceLinesMapped)
	fmt.Printf("  %d RESN lines removed\n", rep.ResnRemoved)
	for _, u := range rep.Unknown {
		fmt.Printf("  unknown ID in chain: %s\n", u)
	}
	amb := make([]string, 0, len(rep.Ambiguous))
	for p := range rep.Ambiguous {
		amb = append(amb, p)
	}
	sort.Strings(amb)
	for _, p := range amb {
		fmt.Printf("  place is ambiguous: %q -> %s\n", p, strings.Join(rep.Ambiguous[p], ", "))
	}
	for _, p := range rep.Unmatched {
		fmt.Printf("  place without coordinates: %q\n", p)
	}
	return nil
}

// writeLocations builds webtrees' geographic data and says where each point
// came from and which places got none.
func writeLocations(ged, orte, out string) error {
	src, err := os.ReadFile(ged)
	if err != nil {
		return err
	}
	f, err := os.Open(orte)
	if err != nil {
		return err
	}
	defer f.Close()
	places, err := ParsePlaces(f)
	if err != nil {
		return fmt.Errorf("%s: %w", orte, err)
	}

	locs, rep := BuildLocations(string(src), places)
	data, err := LocationsGeoJSON(locs)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}

	perLevel, perSource := map[int]int{}, map[string]int{}
	for _, l := range locs {
		perLevel[l.Level()]++
		perSource[l.Source]++
	}
	var levels []string
	for lv := 1; len(levels) < len(perLevel); lv++ {
		if n, ok := perLevel[lv]; ok {
			levels = append(levels, fmt.Sprintf("level %d: %d", lv, n))
		}
	}
	fmt.Printf("%s written: %d places (%s); %s %d, %s %d, %s %d; without coordinates: %d\n",
		out, len(locs), strings.Join(levels, ", "),
		sourceMap, perSource[sourceMap], sourceOrte, perSource[sourceOrte], sourceCentre, perSource[sourceCentre],
		len(rep.Missing))
	for _, p := range rep.Conflicting {
		fmt.Printf("  different MAPs, took the most frequent: %q\n", p)
	}
	for _, p := range rep.Missing {
		fmt.Printf("  place without coordinates: %q\n", p)
	}
	return nil
}

// lessID compares I2 < I10 numerically rather than as text.
func lessID(a, b string) bool {
	na, oka := numOf(a)
	nb, okb := numOf(b)
	if oka && okb {
		return na < nb
	}
	return a < b
}

func numOf(s string) (int, bool) {
	i := 0
	for i < len(s) && (s[i] < '0' || s[i] > '9') {
		i++
	}
	n := 0
	digits := false
	for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		n = n*10 + int(s[i]-'0')
		digits = true
	}
	return n, digits
}

// lifespan is the short "1892-1955" that makes a list of names readable.
func lifespan(p *Person) string {
	b, d := yearLabel(p.Birth.Date), yearLabel(p.Death.Date)
	if b == "" && d == "" {
		return ""
	}
	return "(" + b + "-" + d + ")"
}

// yearLabel is the year for a short life span, with the word that marks a guess or a
// frame in front (German "ca. 1772", "nach 1842"). A range gives both years ("2014/2015").
func yearLabel(date string) string {
	year := yearOf(date)
	if year == "" {
		return ""
	}
	word, rest, _ := strings.Cut(strings.TrimSpace(date), " ")
	switch word {
	case "ABT", "EST":
		return tx("date.about", "date", year)
	case "CAL":
		return tx("date.calculated", "date", year)
	case "BEF":
		return tx("date.before", "date", year)
	case "AFT":
		return tx("date.after", "date", year)
	case "BET", "FROM":
		fields := strings.Fields(strings.NewReplacer(" AND ", " ", " TO ", " ").Replace(rest))
		first := ""
		for _, f := range fields {
			if _, ok := numOf(f); ok && len(f) == 4 {
				first = f
				break
			}
		}
		if first != "" && first != year {
			return first + "/" + year
		}
	}
	return year
}

func yearOf(date string) string {
	fields := strings.Fields(date)
	if len(fields) == 0 {
		return ""
	}
	last := fields[len(fields)-1]
	if _, ok := numOf(last); ok && len(last) == 4 {
		return last
	}
	return ""
}

// slug makes a filename out of a name, keeping the letters the language folds
// (German ä = ae) readable rather than dropping them.
func slug(name string) string {
	var b strings.Builder
	for _, r := range lang.fold.Replace(strings.ToLower(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			if n := b.String(); n != "" && !strings.HasSuffix(n, "-") {
				b.WriteRune('-')
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "tools:", err)
	os.Exit(1)
}

// writeMaterial reads the sources of a story run's material package and writes it.
func writeMaterial(ged string, ids []string, stoff []string, orte, urkunden, geschichten, out string) error {
	src, err := os.ReadFile(ged)
	if err != nil {
		return err
	}
	ms := MaterialSources{GED: string(src), Urkunden: urkunden}
	for _, f := range stoff {
		text, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		ms.Stoff = append(ms.Stoff, StoffFile{Name: filepath.Base(f), Text: string(text)})
	}
	f, err := os.Open(orte)
	if err != nil {
		return err
	}
	defer f.Close()
	if ms.Places, err = ParsePlaceFeatures(f); err != nil {
		return fmt.Errorf("%s: %w", orte, err)
	}
	// the heads are enough for geschichten.tsv; a story the check refuses is still a story to link
	if ms.Stories, _, err = ReadStories(geschichten); err != nil {
		return err
	}
	for i := range ids {
		ids[i] = strings.Trim(ids[i], "@")
	}
	rep, err := WriteMaterial(ids, ms, out)
	if err != nil {
		return err
	}
	fmt.Printf("%s written: %d people (plus %d only named); stoff.md %d sections, %d words; "+
		"bilder.tsv %d pictures (%d files missing); orte.json %d places, %d with coordinates; geschichten.tsv %d stories\n",
		out, rep.Members, rep.Mentioned, rep.StoffUnits, rep.StoffWords,
		rep.Pictures, rep.PicturesMissing, rep.Places, rep.PlacesWithPoint, len(ms.Stories))
	return nil
}

// storySources are the files the story check reads besides the stories.
type storySources struct {
	ged, ketten, zeitbilder, epochen, prompt, orte, urkunden, repo string
}

// gitShow reads a file of the repo as it was at a commit.
func gitShow(repo string) func(commit, file string) (string, error) {
	return func(commit, file string) (string, error) {
		out, err := exec.Command("git", "-C", repo, "show", commit+":"+file).Output()
		if err != nil {
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return "", fmt.Errorf("git show %s:%s: %s", commit, file, strings.TrimSpace(string(ee.Stderr)))
			}
			return "", err
		}
		return string(out), nil
	}
}

func loadStoryWorld(si storySources) (*StoryWorld, error) {
	in := StoryInputs{Urkunden: si.urkunden, Old: gitShow(si.repo)}
	for _, f := range []struct {
		path string
		dst  *string
	}{{si.ged, &in.GED}, {si.ketten, &in.Chains}, {si.zeitbilder, &in.Zeitbilder}, {si.epochen, &in.Epochen}, {si.prompt, &in.Prompt}} {
		b, err := os.ReadFile(f.path)
		if err != nil {
			return nil, err
		}
		*f.dst = string(b)
	}
	f, err := os.Open(si.orte)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if in.Places, err = ParsePlaceFeatures(f); err != nil {
		return nil, fmt.Errorf("%s: %w", si.orte, err)
	}
	return NewStoryWorld(in)
}

// loadCheckedStories reads every story and prints the findings; errors stop.
func loadCheckedStories(si storySources, dir, only string) (*StoryWorld, []*Story, error) {
	w, err := loadStoryWorld(si)
	if err != nil {
		return nil, nil, err
	}
	stories, fs, err := LoadStories(dir, w)
	if err != nil {
		return nil, nil, err
	}
	if only != "" {
		var kept []*Story
		for _, s := range stories {
			if s.Schluessel == only || s.File == only+".md" {
				kept = append(kept, s)
			}
		}
		var keptFs []Finding
		for _, f := range fs {
			// the story's own file and its translations (<only>.<code>.md): a key has no dot
			if strings.HasPrefix(f.File, only+".") {
				keptFs = append(keptFs, f)
			}
		}
		if len(kept) == 0 && len(keptFs) == 0 {
			return nil, nil, fmt.Errorf("no story %s in %s", only, dir)
		}
		stories, fs = kept, keptFs
	}
	count := map[string]int{}
	for _, f := range fs {
		fmt.Println(f)
		count[f.Kind]++
	}
	fmt.Printf("%d stories: %d errors, %d warnings, %d stale\n",
		len(stories), count[kindError], count[kindWarning], count[kindStale])
	if all, shown := translationCount(stories); all > 0 {
		fmt.Printf("%d translations, %d of them for the app (finished and made from the story as it is)\n", all, shown)
	}
	if hint := staleHint(stories); hint != "" {
		fmt.Println(hint)
	}
	if count[kindError] > 0 {
		return nil, nil, fmt.Errorf("%d errors in the stories (STORY-PROMPT.md)", count[kindError])
	}
	return w, stories, nil
}

// translationCount counts the translations of the stories, and those the app gets.
func translationCount(stories []*Story) (all, shown int) {
	for _, s := range stories {
		for _, t := range s.Translations {
			all++
			if t.shown() {
				shown++
			}
		}
	}
	return all, shown
}

// runStories checks the stories and, with out, writes them for webtrees. Checking
// all of them, it checks the lexicon too.
func runStories(si storySources, dir, lexDir, only, out string) error {
	w, stories, err := loadCheckedStories(si, dir, only)
	if err != nil || only != "" {
		return err
	}
	lex, err := loadCheckedLexicon(w, lexDir, stories)
	if err != nil || out == "" {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := w.WriteStories(stories, lex, out); err != nil {
		return err
	}
	fmt.Printf("%s written: %d stories, %d epochs, %d lexicon entries\n", out, len(stories), len(w.epochs), len(lex))
	return nil
}

// loadCheckedLexicon reads the lexicon, checks it and prints the findings; errors stop.
func loadCheckedLexicon(w *StoryWorld, dir string, stories []*Story) ([]*LexEntry, error) {
	lex, fs, err := ReadLexicon(dir)
	if err != nil {
		return nil, err
	}
	fs = append(fs, w.CheckLexicon(lex, stories)...)
	count := map[string]int{}
	for _, f := range fs {
		fmt.Println(f)
		count[f.Kind]++
	}
	fmt.Printf("%d lexicon entries: %d errors, %d warnings\n", len(lex), count[kindError], count[kindWarning])
	if count[kindError] > 0 {
		return nil, fmt.Errorf("%d errors in the lexicon (STORY-PROMPT.md, Lexikon)", count[kindError])
	}
	return lex, nil
}

// switchStand switches the stories from the commit oldC to the commit newC
// after a rebase (stand.go), both resolved in the repo.
func switchStand(repo, dir, oldC, newC string) error {
	if oldC == "" || newC == "" {
		return errors.New("-state-old and -state-new belong together: make state-switch OLD=<old commit> NEW=<new commit>")
	}
	oldFull, err := gitRevParse(repo, oldC)
	if err != nil {
		return err
	}
	newFull, err := gitRevParse(repo, newC)
	if err != nil {
		return err
	}
	newShort, err := gitRevParse(repo, "--short", newC)
	if err != nil {
		return err
	}
	changed, err := restandStories(dir, oldFull, newFull, newShort, gitShow(repo))
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		fmt.Printf("no story in %s stands on %s\n", dir, oldC)
		return nil
	}
	fmt.Printf("stand.ged %s -> %s in %d stories: %s\n", oldC, newShort, len(changed), strings.Join(changed, ", "))
	return nil
}

// stampStand sets the state of stories that were read against a change of the tree to the
// commit of today (stand.go, stampStories).
func stampStand(si storySources, dir string, keys []string) error {
	w, err := loadStoryWorld(si)
	if err != nil {
		return err
	}
	commit, err := gitRevParse(si.repo, "--short", "HEAD")
	if err != nil {
		return err
	}
	changed, current, err := stampStories(w, dir, keys, commit, time.Now().Format("2006-01-02"))
	if err != nil {
		return err
	}
	fmt.Printf("stand.ged -> %s in %d stories: %s\n", commit, len(changed), strings.Join(changed, ", "))
	if len(current) > 0 {
		fmt.Printf("not STALE, left as they are: %s\n", strings.Join(current, ", "))
	}
	return nil
}

// gitRevParse names a commit of the repo by its hash (git rev-parse; "--short" first for the short one).
func gitRevParse(repo string, args ...string) (string, error) {
	commit := args[len(args)-1]
	cmd := append([]string{"-C", repo, "rev-parse", "--verify", "--quiet"}, args[:len(args)-1]...)
	out, err := exec.Command("git", append(cmd, commit+"^{commit}")...).Output()
	if err != nil {
		return "", fmt.Errorf("%s is no commit of %s (git rev-parse)", commit, repo)
	}
	return strings.TrimSpace(string(out)), nil
}

// readerPack is the language pack of a booklet's or poster's readers: nil when they read the
// language the stories are written in (no code, or that language's own).
func readerPack(code string) (*Language, error) {
	if code == "" || code == lang.Code {
		return nil, nil
	}
	pack, err := packFor(code)
	if err != nil {
		return nil, fmt.Errorf("no language pack tools/lang/%s.md for the readers' language (packs: %s)", code, strings.Join(languageCodes(), ", "))
	}
	return pack, nil
}

// ahnenPage reads the tree and builds the page of root's ancestors, dated
// today, with a store for the pictures next to out (<root>-bilder/).
func ahnenPage(si storySources, root, out string) (*AhnenPage, pictureStore, error) {
	src, err := os.ReadFile(si.ged)
	if err != nil {
		return nil, pictureStore{}, err
	}
	stand := readableDate(strings.ToUpper(time.Now().Format("2 Jan 2006")))
	page, err := BuildAhnen(string(src), root, stand, si.urkunden)
	if err != nil {
		return nil, pictureStore{}, err
	}
	ps := pictureStore{urkunden: si.urkunden, dir: filepath.Join(filepath.Dir(out), root+"-bilder"), rel: root + "-bilder"}
	return page, ps, os.MkdirAll(filepath.Dir(out), 0o755)
}

// writePage renders into out.
func writePage(out string, render func(io.Writer) error) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := render(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// writeAhnen writes the booklet of root's ancestors: the stories checked as
// for the app, those of root's own people in the order of the reading mode.
//
// With `reader` (the pack of the readers' language, `readerCode` its code) the booklet is made
// for readers of another language than the one the stories are written in: the page's own words
// are that pack's, and each story is taken in its finished translation where there is one. The
// stories and the lexicon are still read, checked and linked in their own language.
func writeAhnen(si storySources, storiesDir, lexDir, root, out, readerCode string, reader *Language) error {
	own := lang
	if reader != nil {
		lang, folder = reader, own
		defer func() { lang, folder = own, nil }()
	}
	page, ps, err := ahnenPage(si, root, out)
	if err != nil {
		return err
	}
	withLanguage(own, func() {
		var w *StoryWorld
		var stories []*Story
		var lex []*LexEntry
		if w, stories, err = loadCheckedStories(si, storiesDir, ""); err != nil {
			return
		}
		if lex, err = loadCheckedLexicon(w, lexDir, stories); err != nil {
			return
		}
		if reader != nil {
			stories = w.forReader(stories, readerCode, reader)
		}
		hb := heftBuilder{lex: lex, names: w.names, herkunft: w.Herkunft, place: w.placeName, picture: ps.get}
		page.Stories, page.Words, err = hb.build(readingOrder(stories, w.tree.OwnPeople(root)), stories)
	})
	if err != nil {
		return err
	}
	page.Tree = LayoutPedigree(page, overviewOptions(page))
	if err := writePage(out, func(f io.Writer) error { return RenderAhnen(f, page) }); err != nil {
		return err
	}
	fmt.Printf("%s written: %d ancestors of %s, %d stories, %d words, %d questions to the family\n",
		out, page.Known, page.Name, len(page.Stories), len(page.Words), len(page.Direct)+len(page.Ancestral))
	return nil
}

// writePoster writes the poster of root's ancestors, with the epochs over it
// and the portraits on the cards.
func writePoster(si storySources, root, out string, reader *Language) error {
	if reader != nil {
		own := lang
		lang, folder = reader, own
		defer func() { lang, folder = own, nil }()
	}
	page, ps, err := ahnenPage(si, root, out)
	if err != nil {
		return err
	}
	b, err := os.ReadFile(si.epochen)
	if err != nil {
		return err
	}
	epochs, err := ParseEpochs(string(b))
	if err != nil {
		return err
	}
	photos := 0
	for _, c := range append([]*AhnenCard{page.Root}, page.People...) {
		if c.Portrait == "" {
			continue
		}
		if c.Photo, err = ps.get(c.Portrait, portraitSize); err != nil {
			return err
		}
		photos++
	}
	ped := BuildPoster(page, epochs)
	if err := writePage(out, func(f io.Writer) error { return RenderPoster(f, page, ped) }); err != nil {
		return err
	}
	fmt.Printf("%s written: %d ancestors of %s, %.0f × %.0f mm, %d portraits\n", out, page.Known, page.Name, ped.W, ped.H, photos)
	return nil
}
