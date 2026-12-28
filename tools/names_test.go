package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The names of a research folder's files are English since 28 December 2026 (names.mk). A folder
// that still has the German ones keeps working, and `make names` puts it over.

func TestTheNamesComeFromTheListTheMakefilesUse(t *testing.T) {
	names := folderNames()
	if len(names) < 20 {
		t.Fatalf("%d names read from names.mk", len(names))
	}
	if got := earlierName("tree/family.ged"); got != "stammbaum/familie.ged" {
		t.Errorf("earlier name of the tree: %q", got)
	}
	if got := earlierName("PROOF-CHAINS.md"); got != "BEWEISKETTEN.md" {
		t.Errorf("earlier name of the chains: %q", got)
	}
	if got := earlierName("FAMILY.md"); got != "" {
		t.Errorf("a file that kept its name has no earlier one: %q", got)
	}
	// a folder comes before what lies in it, so that it can be renamed first
	seen := map[string]bool{}
	for _, n := range names {
		if dir := filepath.Dir(n.old); dir != "." && dir != "scratchpad" && dir != "server" && !seen[dir] {
			t.Errorf("%s stands before its folder %s", n.old, dir)
		}
		seen[n.old] = true
	}
}

func TestAFileOfAnEarlierCommitIsReadUnderTheNameItHadThen(t *testing.T) {
	// the tree as two commits have it: one from before the names changed, one from after
	show := func(commit, file string) (string, error) {
		have := map[string]string{"old:stammbaum/familie.ged": "the old tree", "new:tree/family.ged": "the new tree"}
		if s, ok := have[commit+":"+file]; ok {
			return s, nil
		}
		return "", errors.New("not in " + commit + ": " + file)
	}
	for commit, want := range map[string]string{"old": "the old tree", "new": "the new tree"} {
		if got, err := showEither(show, commit, "tree/family.ged"); err != nil || got != want {
			t.Errorf("at %s: %q, %v", commit, got, err)
		}
	}
	if _, err := showEither(show, "none", "tree/family.ged"); err == nil || !strings.Contains(err.Error(), "tree/family.ged") {
		t.Errorf("in neither spelling: the error names the file as it is called now: %v", err)
	}
}

func TestANarrativeFileIsKnownByEitherName(t *testing.T) {
	for name, want := range map[string]string{
		"STOFF.md": "RAW-MATERIAL.md", "RAW-MATERIAL.md": "RAW-MATERIAL.md", "../BEWEISKETTEN.md": "PROOF-CHAINS.md",
		"/x/PROOF-CHAINS.md": "PROOF-CHAINS.md", "WIDERSPRUECHE.md": "CONTRADICTIONS.md", "ZEITBILDER.md": "TIME-PICTURES.md",
		"README.md": "README.md",
	} {
		if got := nameNow(name); got != want {
			t.Errorf("nameNow(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestRenameInTextTouchesNamesOfFilesAndNothingElse(t *testing.T) {
	for in, want := range map[string]string{
		// files and paths, wherever they stand
		"Read BEWEISKETTEN.md and `GESCHICHTEN-PROMPT.md`.":                "Read PROOF-CHAINS.md and `STORY-PROMPT.md`.",
		"the tree (`stammbaum/familie.ged`, read only)":                    "the tree (`tree/family.ged`, read only)",
		"GED ?= ../stammbaum/familie.ged":                                  "GED ?= ../tree/family.ged",
		"Faksimile: `scratchpad/urkunden/lindenau/1902-taufe.jpg`":         "Faksimile: `scratchpad/facsimiles/lindenau/1902-taufe.jpg`",
		"scratchpad/vorschlaege/offen.md is generated":                     "scratchpad/suggestions/open.md is generated",
		"under scratchpad/recherche/<topic>.md, orte.geojson, epochen.tsv": "under scratchpad/reports/<topic>.md, places.geojson, epochs.tsv",
		"`server/bilder.txt` and bilder-klein.txt":                         "`server/pictures.txt` and pictures-small.txt",
		// a folder that is also an ordinary word: only as a folder
		"one file per story, `geschichten/<schluessel>.md`":       "one file per story, `stories/<schluessel>.md`",
		"write `lexikon/<schluessel>.md` and ../geschichten/*.md": "write `lexicon/<schluessel>.md` and ../stories/*.md",
		"whole issues stay in `lokal/`":                           "whole issues stay in `local/`",
		// … and never as a word, as part of a word, or as another program's folder
		"Die lokale Zeitung und das Lexikon der Familiengeschichten": "Die lokale Zeitung und das Lexikon der Familiengeschichten",
		"build/geschichten/ and data/geschichten/geschichten.json":   "build/geschichten/ and data/geschichten/geschichten.json",
		"$(BUILD)/geschichten-laeufe/_lexikon/":                      "$(BUILD)/geschichten-laeufe/_lexikon/",
		"lokal/politisch aktiv, stammbaum/ahnentafel im Gespräch":    "lokal/politisch aktiv, stammbaum/ahnentafel im Gespräch",
		// a name without its ending is a word: the mark of a note, a heading, a section of a generated file
		"as REFN METHODIK, in stoff.md (STOFF.md › Notes)":                  "as REFN METHODIK, in stoff.md (RAW-MATERIAL.md › Notes)",
		"build/familie-import.ged, bilder.tsv, places/familie-orte.geojson": "build/familie-import.ged, bilder.tsv, places/familie-orte.geojson",
		"XSTOFF.md and STOFF.mdx and my-epochen.tsv":                        "XSTOFF.md and STOFF.mdx and my-epochen.tsv",
	} {
		if got := renameInText(in); got != want {
			t.Errorf("renameInText:\n in   %s\n got  %s\n want %s", in, got, want)
		}
	}
	// what is already renamed stays
	once := renameInText("BEWEISKETTEN.md, geschichten/x.md, scratchpad/urkunden/a.jpg")
	if renameInText(once) != once {
		t.Errorf("a second pass changed %q", once)
	}
}

func TestRenameFolderMovesTheFilesAndRewritesWhatNamesThem(t *testing.T) {
	dir := t.TempDir()
	write := func(file, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(file)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(file string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	tree := "0 HEAD\n0 @I1@ INDI\n1 NOTE Die lokale Zeitung, siehe scratchpad/urkunden/zeitung.jpg\n0 TRLR\n"
	write("stammbaum/familie.ged", tree)
	write("BEWEISKETTEN.md", "## K1. x (Fehlerprotokoll der METHODIK, 1)\nFaksimile: `scratchpad/urkunden/a.jpg`\n")
	write("GESCHICHTEN-PROMPT.md", "one file per story, `geschichten/<schluessel>.md`\n")
	write("geschichten/die-muehle.md", "Die lokale Zeitung schrieb von den Familiengeschichten. (METHODIK)\n")
	write("scratchpad/urkunden/a.jpg", "picture")
	write("scratchpad/vorschlaege/erledigt.txt", "12\n")
	write("AGENTS.md", "Read BEWEISKETTEN.md; the tree is stammbaum/familie.ged.\n")
	write(".gitignore", "lokal/\nscratchpad/vorschlaege/offen.md\n")
	write("tools/main.go", "// the tools are the framework's: BEWEISKETTEN.md\n")
	write("FAMILY.md", "nothing to rename here\n")

	// asked without writing: it tells, and nothing moves
	report, err := renameFolder(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if !pathExists(filepath.Join(dir, "BEWEISKETTEN.md")) || pathExists(filepath.Join(dir, "PROOF-CHAINS.md")) {
		t.Error("a run that only tells moved a file")
	}
	if got := strings.Join(report, "\n"); !strings.Contains(got, "BEWEISKETTEN.md -> PROOF-CHAINS.md") || !strings.Contains(got, "AGENTS.md: 2 names") {
		t.Errorf("what it would do:\n%s", got)
	}

	report, err = renameFolder(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"tree/family.ged", "PROOF-CHAINS.md", "STORY-PROMPT.md", "stories/die-muehle.md", "scratchpad/facsimiles/a.jpg", "scratchpad/suggestions/done.txt"} {
		if !pathExists(filepath.Join(dir, f)) {
			t.Errorf("%s is missing", f)
		}
	}
	for _, f := range []string{"stammbaum", "BEWEISKETTEN.md", "GESCHICHTEN-PROMPT.md", "geschichten", "scratchpad/urkunden", "scratchpad/vorschlaege"} {
		if pathExists(filepath.Join(dir, f)) {
			t.Errorf("%s is still there", f)
		}
	}
	if got := read("AGENTS.md"); got != "Read PROOF-CHAINS.md; the tree is tree/family.ged.\n" {
		t.Errorf("AGENTS.md: %q", got)
	}
	if got := read(".gitignore"); got != "local/\nscratchpad/suggestions/open.md\n" {
		t.Errorf(".gitignore: %q", got)
	}
	if got := read("PROOF-CHAINS.md"); got != "## K1. x (Fehlerprotokoll der METHODIK, 1)\nFaksimile: `scratchpad/facsimiles/a.jpg`\n" {
		t.Errorf("the chains: %q", got)
	}
	if got := read("STORY-PROMPT.md"); got != "one file per story, `stories/<schluessel>.md`\n" {
		t.Errorf("the prompt: %q", got)
	}
	// in the tree only what is plainly the name of a file changes (a path in a citation), never a word
	if got := read("tree/family.ged"); got != "0 HEAD\n0 @I1@ INDI\n1 NOTE Die lokale Zeitung, siehe scratchpad/facsimiles/zeitung.jpg\n0 TRLR\n" {
		t.Errorf("the tree: %q", got)
	}
	// the stories are the family's words for its readers: not a letter of them changes; what they still
	// name is told, for a human to look at
	if got := read("stories/die-muehle.md"); !strings.Contains(got, "Die lokale Zeitung schrieb von den Familiengeschichten. (METHODIK)") {
		t.Errorf("a story was changed: %q", got)
	}
	// (a paper named by its mark, in a chain as in a story: a word, so it is told and not changed)
	if got := strings.Join(report, "\n"); !strings.Contains(got, "tree/family.ged: 1 names") || !strings.Contains(got, "stories/die-muehle.md still names METHODIK (1)") || !strings.Contains(got, "PROOF-CHAINS.md still names METHODIK (1)") {
		t.Errorf("what was done and what is left to look at:\n%s", got)
	}
	// the framework's own folders come with `make update`, not from here
	if got := read("tools/main.go"); !strings.Contains(got, "BEWEISKETTEN.md") {
		t.Errorf("a file of the tools was changed: %q", got)
	}
	// once more: nothing left to do but what is left for a human
	if report, err = renameFolder(dir, true); err != nil || len(report) != 2 {
		t.Errorf("a second run: %v, %v", report, err)
	}

	// a line of the tree that a longer name would push over GEDCOM's 255 characters: the tree stays as it
	// is, and the line is named
	long := "1 NOTE " + strings.Repeat("x", 222) + " scratchpad/urkunden/a.jpg"
	write("tree/family.ged", "0 HEAD\n"+long+"\n0 TRLR\n")
	report, err = renameFolder(dir, true)
	if got := strings.Join(report, "\n"); err != nil || !strings.Contains(got, "tree/family.ged: line 2 would be longer than 255 characters") {
		t.Errorf("a line that would grow too long: %v\n%s", err, got)
	}
	if got := read("tree/family.ged"); !strings.Contains(got, "scratchpad/urkunden/a.jpg") {
		t.Errorf("the tree was changed although a line would be too long: %q", got)
	}
	write("tree/family.ged", tree)

	// a folder that has a file under both names is not touched
	write("BEWEISKETTEN.md", "again")
	if _, err := renameFolder(dir, true); err == nil || !strings.Contains(err.Error(), "both") {
		t.Errorf("both names there: %v", err)
	}
}
