package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// After a rebase the commits of the history get new hashes: a story's
// stand.ged then names a commit that is no longer on the branch. If the tree
// and the chains are the same at the new commit, the stories are switched to
// it; otherwise they have to be read against the change.

const (
	oldFull  = "1111111aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	newFull  = "2222222bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	newShort = "2222222"
)

// fakeHistory answers git show for two commits; files maps commit -> path -> content.
func fakeHistory(files map[string]map[string]string) func(commit, file string) (string, error) {
	return func(commit, file string) (string, error) {
		if s, ok := files[commit][file]; ok {
			return s, nil
		}
		return "", errors.New("git show " + commit + ":" + file + ": no such commit")
	}
}

func sameHistory() map[string]map[string]string {
	state := map[string]string{gedPath: "0 HEAD\n0 TRLR\n", chainsPath: "# Ketten\n"}
	return map[string]map[string]string{oldFull: state, newFull: state}
}

func storyWithStand(stand string) string {
	return "---\nschluessel: x\nkurz: \"ged: 1111111 bleibt\"\n" + stand + "status: entwurf\n---\n\nText mit ged: 1111111.\n"
}

func TestRestandSwitchesTheStoriesOfTheOldCommit(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"flow.md":   storyWithStand("stand: {ged: 1111111, geprueft: 2026-12-23}\n"),
		"long.md":   storyWithStand("stand: {ged: \"" + oldFull + "\", geprueft: 2026-12-23}\n"),
		"block.md":  storyWithStand("stand:\n  ged: 1111111a\n  geprueft: 2026-12-23\n"),
		"other.md":  storyWithStand("stand: {ged: 3333333, geprueft: 2026-12-23}\n"),
		"notes.txt": "stand: {ged: 1111111}\n",
	}
	writeFiles(t, dir, files)

	changed, err := restandStories(dir, oldFull, newFull, newShort, fakeHistory(sameHistory()))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(changed, " "); got != "block.md flow.md long.md" {
		t.Errorf("changed = %q", got)
	}
	want := map[string]string{
		"flow.md":   storyWithStand("stand: {ged: 2222222, geprueft: 2026-12-23}\n"),
		"long.md":   storyWithStand("stand: {ged: \"2222222\", geprueft: 2026-12-23}\n"),
		"block.md":  storyWithStand("stand:\n  ged: 2222222\n  geprueft: 2026-12-23\n"),
		"other.md":  files["other.md"],
		"notes.txt": files["notes.txt"],
	}
	for name, w := range want {
		if got := readFile(t, filepath.Join(dir, name)); got != w {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, w)
		}
	}
}

func TestRestandRefusesWhenTheTreeDiffers(t *testing.T) {
	for _, file := range []string{gedPath, chainsPath} {
		dir := t.TempDir()
		story := storyWithStand("stand: {ged: 1111111, geprueft: 2026-12-23}\n")
		writeFiles(t, dir, map[string]string{"a.md": story})
		h := sameHistory()
		h[newFull] = map[string]string{gedPath: h[oldFull][gedPath], chainsPath: h[oldFull][chainsPath]}
		h[newFull][file] += "0 @I9@ INDI\n"

		_, err := restandStories(dir, oldFull, newFull, newShort, fakeHistory(h))
		if err == nil || !strings.Contains(err.Error(), file) || !strings.Contains(err.Error(), "differs") {
			t.Errorf("%s changed: err = %v", file, err)
		}
		if got := readFile(t, filepath.Join(dir, "a.md")); got != story {
			t.Errorf("%s changed: the story was written:\n%s", file, got)
		}
	}
}

func TestRestandNeedsBothCommits(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"a.md": storyWithStand("stand: {ged: 1111111, geprueft: 2026-12-23}\n")})
	h := sameHistory()
	delete(h, oldFull)
	if _, err := restandStories(dir, oldFull, newFull, newShort, fakeHistory(h)); err == nil || !strings.Contains(err.Error(), "no such commit") {
		t.Errorf("err = %v", err)
	}
}

// The check of a story whose stand.ged cannot be read says how to switch it.
func TestUnreadableStandPointsToRestand(t *testing.T) {
	si, dir := storyFiles(t, map[string]string{"die-toepferei.md": goodStory})
	out := printed(t, func() { _, _, _ = loadCheckedStories(si, dir, "") })
	if !strings.Contains(out, "make state-switch OLD=alt NEW=<") {
		t.Errorf("no hint at make state-switch:\n%s", out)
	}
}

func TestRestandLeavesOtherFilesAlone(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	story := storyWithStand("stand: {ged: 1111111, geprueft: 2026-12-23}\n")
	writeFiles(t, filepath.Join(dir, "sub"), map[string]string{"a.md": story})
	changed, err := restandStories(dir, oldFull, newFull, newShort, fakeHistory(sameHistory()))
	if err != nil || len(changed) != 0 {
		t.Errorf("changed %v, err %v", changed, err)
	}
	if got := readFile(t, filepath.Join(dir, "sub", "a.md")); got != story {
		t.Errorf("a story below a subfolder is no story of the folder")
	}
}

// A story that was read against a change of the tree is stamped: its stand.ged names the commit
// of today, and the day it was read. Only a story the check calls stale is stamped.
func TestStampSetsTheStateOfAStaleStory(t *testing.T) {
	changed := strings.Replace(storyGed, "1 OCCU Töpfer\n2 DATE BET 1985 AND 1987", "1 OCCU Töpfermeister\n2 DATE BET 1985 AND 1987", 1)
	if changed == storyGed {
		t.Fatal("the tree of the test has changed")
	}
	base := storyWorld(t)
	w, err := NewStoryWorld(StoryInputs{GED: changed, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen,
		Places: storyPlaces, Urkunden: base.urkunden,
		Old: func(commit, file string) (string, error) {
			switch {
			case file == "BEWEISKETTEN.md":
				return storyChains, nil
			case commit == "neu1234":
				return changed, nil
			}
			return storyGed, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "die-toepferei.md")
	if err := os.WriteFile(file, []byte(goodStory), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, _ := checkOne(t, w, goodStory); !s.Stale {
		t.Fatal("the story of the test is not stale")
	}
	done, left, err := stampStories(w, dir, []string{"die-toepferei"}, "neu1234", "2026-12-24")
	if err != nil || len(done) != 1 || done[0] != "die-toepferei.md" || len(left) != 0 {
		t.Fatalf("stamped %v, %v", done, err)
	}
	b, _ := os.ReadFile(file)
	if !strings.Contains(string(b), "stand: {ged: neu1234, geprueft: 2026-12-24}") {
		t.Errorf("the head after the stamp:\n%s", b)
	}
	if want := strings.Replace(goodStory, "stand: {ged: alt, geprueft: 2026-12-22}", "stand: {ged: neu1234, geprueft: 2026-12-24}", 1); string(b) != want {
		t.Error("the stamp changed more than the state")
	}
	if s, fs := checkOne(t, w, string(b)); s.Stale {
		t.Errorf("stale after the stamp: %v", fs)
	}
	// a second stamp finds nothing to do and says so
	if _, _, err := stampStories(w, dir, []string{"die-toepferei"}, "neu1234", "2026-12-25"); err == nil || !strings.Contains(err.Error(), "die-toepferei is not STALE") {
		t.Errorf("a story that is current: %v", err)
	}
}

// A list of keys may name stories that are current beside stale ones (the keys of a whole folder,
// or a list from before another stamp): the stale ones are stamped, the current ones are left as
// they are and named. Only a list with nothing to stamp at all is an error.
func TestStampLeavesCurrentStoriesAlone(t *testing.T) {
	changed := strings.Replace(storyGed, "1 OCCU Töpfer\n2 DATE BET 1985 AND 1987", "1 OCCU Töpfermeister\n2 DATE BET 1985 AND 1987", 1)
	base := storyWorld(t)
	w, err := NewStoryWorld(StoryInputs{GED: changed, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen,
		Places: storyPlaces, Urkunden: base.urkunden,
		Old: func(commit, file string) (string, error) {
			switch {
			case file == "BEWEISKETTEN.md":
				return storyChains, nil
			case commit == "neu1234":
				return changed, nil
			}
			return storyGed, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	current := strings.Replace(goodStory, "stand: {ged: alt, geprueft: 2026-12-22}", "stand: {ged: neu1234, geprueft: 2026-12-23}", 1)
	current = strings.Replace(current, "schluessel: die-toepferei", "schluessel: der-brennofen", 1)
	if current == goodStory || !strings.Contains(current, "schluessel: der-brennofen") {
		t.Fatal("the story of the test has changed")
	}
	writeFiles(t, dir, map[string]string{"die-toepferei.md": goodStory, "der-brennofen.md": current})

	done, left, err := stampStories(w, dir, []string{"der-brennofen", "die-toepferei"}, "neu1234", "2026-12-24")
	if err != nil {
		t.Fatal(err)
	}
	if len(done) != 1 || done[0] != "die-toepferei.md" {
		t.Errorf("stamped %v, want the stale story only", done)
	}
	if len(left) != 1 || left[0] != "der-brennofen" {
		t.Errorf("left alone %v, want the current story", left)
	}
	if got := readFile(t, filepath.Join(dir, "der-brennofen.md")); got != current {
		t.Error("a current story was written")
	}
	if got := readFile(t, filepath.Join(dir, "die-toepferei.md")); !strings.Contains(got, "stand: {ged: neu1234, geprueft: 2026-12-24}") {
		t.Errorf("the stale story was not stamped:\n%s", got)
	}

	// a story that does not exist still stops everything: a typing mistake must not pass as "current"
	writeFiles(t, dir, map[string]string{"die-toepferei.md": goodStory})
	if _, _, err := stampStories(w, dir, []string{"die-toepferei", "gibt-es-nicht"}, "neu1234", "2026-12-24"); err == nil || !strings.Contains(err.Error(), "no story gibt-es-nicht") {
		t.Errorf("a key without a story: %v", err)
	}
	if got := readFile(t, filepath.Join(dir, "die-toepferei.md")); got != goodStory {
		t.Error("a refused stamp wrote a file")
	}
}

// The check names the stale stories in one line that can be handed to make stories-stamp.
func TestStaleKeysForTheStamp(t *testing.T) {
	stories := []*Story{{Schluessel: "die-muehle", Stale: true}, {Schluessel: "der-brief"}, {Schluessel: "am-fluss", Stale: true}}
	if got := staleHint(stories); got != `stale stories, to read against the change: make stories-stamp KEYS="am-fluss die-muehle"` {
		t.Errorf("the hint: %q", got)
	}
	if got := staleHint([]*Story{{Schluessel: "der-brief"}}); got != "" {
		t.Errorf("no stale story, but a hint: %q", got)
	}
}

func TestStampRefusesWhatItCannotStamp(t *testing.T) {
	w := storyWorld(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "die-toepferei.md"), []byte(goodStory), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		keys []string
		want string
	}{
		"no key":          {nil, "KEYS"},
		"no such story":   {[]string{"gibt-es-nicht"}, "no story gibt-es-nicht"},
		"a current story": {[]string{"die-toepferei"}, "die-toepferei is not STALE"},
	} {
		if _, _, err := stampStories(w, dir, c.keys, "neu1234", "2026-12-24"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "die-toepferei.md")); string(b) != goodStory {
		t.Error("a refused stamp wrote the file")
	}
}

// The tree in the folder is ahead of the commit: the story would still be stale after the stamp.
func TestStampRefusesWhileTheTreeIsNotCommitted(t *testing.T) {
	changed := strings.Replace(storyGed, "1 OCCU Töpfer\n2 DATE BET 1985 AND 1987", "1 OCCU Töpfermeister\n2 DATE BET 1985 AND 1987", 1)
	base := storyWorld(t)
	// every commit, the newest too, still has the old tree
	w, err := NewStoryWorld(StoryInputs{GED: changed, Chains: storyChains, Zeitbilder: storyZeitbilder, Prompt: storyPrompt, Epochen: testEpochen,
		Places: storyPlaces, Urkunden: base.urkunden, Old: base.old})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "die-toepferei.md"), []byte(goodStory), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stampStories(w, dir, []string{"die-toepferei"}, "neu1234", "2026-12-24"); err == nil || !strings.Contains(err.Error(), "still STALE at neu1234") {
		t.Errorf("an uncommitted tree: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "die-toepferei.md")); string(b) != goodStory {
		t.Error("a refused stamp wrote the file")
	}
}
