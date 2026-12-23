package main

import (
	"strings"
	"testing"
)

// The head of a story uses a small part of YAML (geschichten/, GESCHICHTEN-PROMPT.md):
// scalars, flow and block lists, lists of maps in both spellings, one level of
// nested maps, folded and literal text, comments. This is all of it.
const frontmatterFixture = `---
schluessel: die-toepferei          # Dateiname
titel: "Die Töpferei: ein Anfang"
untertitel: 'Es war einmal, sagt man''s'
warum: [WENDE, MENSCH]
leer: []
personen:
  - id: "@I2@"
    rolle: haupt
  - {id: "@I3@", rolle: neben}
kanten:
  - "@I2@=@I3@"
  - "@I4@>@I2@"
belege: [K1, "@S1@"]   # Ketten und Quellen
zeit: {von: 1960, bis: 1990-03-03}
stand:
  ged: abc1234
  geprueft: 2026-12-22
kurz: >
  Erste Zeile
  zweite Zeile.

  Neuer Absatz.
gedicht: |
  eins
  zwei
gewicht: 3
---

Der Text # mit Raute.
`

func TestParseFrontmatter(t *testing.T) {
	head, body, line, err := parseFrontmatter(frontmatterFixture)
	if err != nil {
		t.Fatal(err)
	}
	if line != 29 || body != "\nDer Text # mit Raute.\n" {
		t.Errorf("body starts at line %d: %q", line, body)
	}
	str := func(n *yNode) string {
		if n == nil || n.Kind != yScalar {
			t.Fatalf("not a scalar: %+v", n)
		}
		return n.Str
	}
	checks := map[string]string{
		"schluessel": "die-toepferei",
		"titel":      "Die Töpferei: ein Anfang",
		"untertitel": "Es war einmal, sagt man's",
		"gewicht":    "3",
		"kurz":       "Erste Zeile zweite Zeile.\nNeuer Absatz.",
		"gedicht":    "eins\nzwei",
	}
	for k, want := range checks {
		if got := str(head.Map[k]); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if got := strings.Join(head.Keys, " "); got != "schluessel titel untertitel warum leer personen kanten belege zeit stand kurz gedicht gewicht" {
		t.Errorf("keys in order: %s", got)
	}
	if w := head.Map["warum"]; w.Kind != yList || len(w.List) != 2 || w.List[1].Str != "MENSCH" {
		t.Errorf("warum = %+v", w)
	}
	if l := head.Map["leer"]; l.Kind != yList || len(l.List) != 0 {
		t.Errorf("leer = %+v", l)
	}
	ps := head.Map["personen"]
	if ps.Kind != yList || len(ps.List) != 2 {
		t.Fatalf("personen = %+v", ps)
	}
	for i, want := range [][2]string{{"@I2@", "haupt"}, {"@I3@", "neben"}} {
		p := ps.List[i]
		if p.Kind != yMap || str(p.Map["id"]) != want[0] || str(p.Map["rolle"]) != want[1] {
			t.Errorf("person %d = %+v", i, p)
		}
	}
	if ps.List[0].Line != 8 || ps.List[1].Line != 10 {
		t.Errorf("lines of the persons: %d %d", ps.List[0].Line, ps.List[1].Line)
	}
	if k := head.Map["kanten"]; len(k.List) != 2 || k.List[1].Str != "@I4@>@I2@" {
		t.Errorf("kanten = %+v", k)
	}
	if b := head.Map["belege"]; len(b.List) != 2 || b.List[1].Str != "@S1@" {
		t.Errorf("belege = %+v", b)
	}
	if z := head.Map["zeit"]; z.Kind != yMap || str(z.Map["von"]) != "1960" || str(z.Map["bis"]) != "1990-03-03" {
		t.Errorf("zeit = %+v", z)
	}
	if s := head.Map["stand"]; s.Kind != yMap || str(s.Map["ged"]) != "abc1234" || str(s.Map["geprueft"]) != "2026-12-22" {
		t.Errorf("stand = %+v", s)
	}
}

func TestParseFrontmatterListAtKeyIndent(t *testing.T) {
	head, _, _, err := parseFrontmatter("---\nkanten:\n- a\n- b\ntitel: x\n---\n")
	if err != nil {
		t.Fatal(err)
	}
	if k := head.Map["kanten"]; k.Kind != yList || len(k.List) != 2 || head.Map["titel"].Str != "x" {
		t.Errorf("head = %+v", head)
	}
}

func TestParseFrontmatterErrors(t *testing.T) {
	for name, src := range map[string]string{
		"no start":        "titel: x\n---\n",
		"no end":          "---\ntitel: x\n",
		"double key":      "---\ntitel: x\ntitel: y\n---\n",
		"tab":             "---\ntitel:\n\t- x\n---\n",
		"open quote":      "---\ntitel: \"x\n---\n",
		"open flow":       "---\nwarum: [a, b\n---\n",
		"no colon":        "---\neinfach text\n---\n",
		"bad indent":      "---\nzeit:\n    von: 1\n  bis: 2\n---\n",
		"text after flow": "---\nwarum: [a] b\n---\n",
	} {
		if _, _, _, err := parseFrontmatter(src); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestParseFrontmatterErrorNamesTheLine(t *testing.T) {
	_, _, _, err := parseFrontmatter("---\ntitel: x\nwarum: [a, b\n---\n")
	if err == nil || !strings.Contains(err.Error(), "head, line 3: ] is not closed") {
		t.Errorf("err = %v", err)
	}
}
