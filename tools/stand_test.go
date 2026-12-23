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
	if !strings.Contains(out, "make stand-umstellen ALT=alt NEU=<") {
		t.Errorf("no hint at make stand-umstellen:\n%s", out)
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
