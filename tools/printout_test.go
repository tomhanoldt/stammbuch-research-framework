package main

import (
	"regexp"
	"strings"
	"testing"
)

// The printouts look like the app: its colours as tokens (--fb-*), its one
// font. They are printed without the net, so a page must not ask another host
// for anything.
var printouts = map[string]*string{
	"ahnen.html":    &ahnenTemplate,
	"pedigree.html": &pedigreeTemplate,
	"poster.html":   &posterTemplate,
}

func TestPrintoutsAskNoOtherHost(t *testing.T) {
	// a URL with a scheme, a protocol-relative one, and the two ways CSS pulls a sheet in
	foreign := regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://|["'(=]\s*//|@import|<link\b`)
	for name, tpl := range printouts {
		if got := foreign.FindString(*tpl); got != "" {
			t.Errorf("%s reaches for another host or sheet: %q", name, got)
		}
	}
}

// A colour or a font that is written out where it is used drifts away from the
// app: a page names a colour and a font only where it defines a token, and
// uses the token everywhere else.
func TestPrintoutsTakeColoursAndFontsFromTheTokens(t *testing.T) {
	colour := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\brgba?\(`)
	font := regexp.MustCompile(`font-family\s*:\s*([^;}]+)`)
	token := regexp.MustCompile(`^\s*--fb-[a-z0-9-]+\s*:`)
	for name, tpl := range printouts {
		for i, line := range strings.Split(*tpl, "\n") {
			if token.MatchString(line) {
				continue
			}
			if got := colour.FindString(line); got != "" {
				t.Errorf("%s:%d writes the colour %s out instead of using a token", name, i+1, got)
			}
			if m := font.FindStringSubmatch(line); m != nil && !strings.Contains(m[1], "var(--fb-font") && !strings.Contains(m[1], "inherit") {
				t.Errorf("%s:%d names the font %q instead of the token", name, i+1, strings.TrimSpace(m[1]))
			}
		}
	}
}

// A token a page reads and does not define draws nothing, silently: every
// var(--fb-…) is defined in the page that uses it. The pedigree is part of
// the booklet and of the poster and brings its own.
func TestPrintoutsDefineTheTokensTheyRead(t *testing.T) {
	read := regexp.MustCompile(`var\((--fb-[a-z0-9-]+)`)
	for name, tpl := range printouts {
		used := read.FindAllStringSubmatch(*tpl, -1)
		if len(used) == 0 {
			t.Errorf("%s reads none of the app's tokens", name)
		}
		for _, m := range used {
			if !regexp.MustCompile(regexp.QuoteMeta(m[1]) + `\s*:`).MatchString(*tpl) {
				t.Errorf("%s reads %s and does not define it", name, m[1])
			}
		}
	}
}
