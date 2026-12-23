package main

// Stories point at other stories (GESCHICHTEN-PROMPT.md): a half sentence in
// the text links one, [die Briefe aus Lindenau](G:briefe-aus-lindenau), and the head
// field verwandt names what the text does not. webtrees gets the links as
// <a href="G:<schluessel>"> (the app turns them into its own addresses) and
// a list verwandt per story; a shared note of webtrees keeps only the words of a
// link.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	storyLinkPrefix = "G:"
	maxStoryLinks   = 3 // text links per story before the check warns
	maxRelated      = 5 // entries of verwandt in geschichten.json
)

// storyLinkRe is a link to another story: [text](G:schluessel).
var storyLinkRe = regexp.MustCompile(`\[([^\]]+)\]\(G:([a-z0-9]+(?:-[a-z0-9]+)*)\)`)

type storyLink struct {
	text, target string // target as written, e.g. G:der-brand or https://…
	off          int    // byte offset in the body
}

// textLinks are the links of a text that are not pictures, in order.
func textLinks(body string) []storyLink {
	var out []storyLink
	for _, m := range anyLinkRe.FindAllStringSubmatchIndex(body, -1) {
		if body[m[0]] == '!' {
			continue
		}
		out = append(out, storyLink{text: body[m[2]:m[3]], target: body[m[4]:m[5]], off: m[0]})
	}
	return out
}

// linkedKeys are the stories a text links, once each, in order.
func linkedKeys(body string) []string {
	var out []string
	for _, l := range textLinks(body) {
		if k, ok := strings.CutPrefix(l.target, storyLinkPrefix); ok && storyKeyRe.MatchString(k) && !contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// maskLinkTargets blanks out the targets of links and pictures, keeping
// offsets: a file name or a key is no word, year or name of the text.
func maskLinkTargets(body string) string {
	b := []byte(body)
	for _, m := range anyLinkRe.FindAllStringSubmatchIndex(body, -1) {
		for i := m[4]; i < m[5]; i++ {
			b[i] = ' '
		}
	}
	return string(b)
}

// checkStoryLinks holds the links and verwandt of every story against the
// stories there are.
func checkStoryLinks(stories []*Story) []Finding {
	keys := map[string]bool{}
	for _, s := range stories {
		keys[s.Schluessel] = true
	}
	var fs []Finding
	for _, s := range stories {
		add := func(kind string, line int, text string) {
			fs = append(fs, Finding{File: s.File, Line: line, Kind: kind, Text: text})
		}
		n := 0
		for _, l := range textLinks(s.Body) {
			k, ok := strings.CutPrefix(l.target, storyLinkPrefix)
			switch {
			case !ok || !storyKeyRe.MatchString(k) || l.text == "":
				add(kindError, s.lineAt(l.off), "link "+l.target+": in the text only [text](G:<schluessel>) to another story")
				continue
			case k == s.Schluessel:
				add(kindError, s.lineAt(l.off), "link to G:"+k+": a story does not link itself")
			case !keys[k]:
				add(kindError, s.lineAt(l.off), "link to G:"+k+": no story with this schluessel")
			}
			n++
		}
		if n > maxStoryLinks {
			add(kindWarning, 0, fmt.Sprintf("%d links to other stories: at most three, sparingly", n))
		}
		for _, k := range s.Verwandt {
			switch {
			case k == s.Schluessel:
				add(kindError, 0, "verwandt "+k+": a story is not related to itself")
			case !keys[k]:
				add(kindError, 0, "verwandt "+k+": no story with this schluessel")
			}
		}
	}
	return fs
}

// edgeKey writes an edge so that a couple is the same either way round.
func edgeKey(k string) string {
	if a, b, ok := strings.Cut(k, "="); ok && b < a {
		return b + "=" + a
	}
	return k
}

// sharesAnchor tells two stories with a common main person or a common edge.
func sharesAnchor(a, b *Story) bool {
	for _, id := range a.people("haupt") {
		if contains(b.people("haupt"), id) {
			return true
		}
	}
	for _, x := range a.Kanten {
		for _, y := range b.Kanten {
			if edgeKey(x) == edgeKey(y) {
				return true
			}
		}
	}
	return false
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// relatedStories gives every story its verwandt for webtrees: the stories its
// text links, then its head's verwandt, then the stories with a common main
// person or edge, the heaviest and then the nearest in time first; at most
// five, each once, never itself, only stories there are.
func relatedStories(stories []*Story) map[string][]string {
	byKey := map[string]*Story{}
	for _, s := range stories {
		byKey[s.Schluessel] = s
	}
	out := map[string][]string{}
	for _, s := range stories {
		list := []string{}
		add := func(k string) {
			if len(list) < maxRelated && k != s.Schluessel && byKey[k] != nil && !contains(list, k) {
				list = append(list, k)
			}
		}
		for _, k := range linkedKeys(s.Body) {
			add(k)
		}
		for _, k := range s.Verwandt {
			add(k)
		}
		var near []*Story
		for _, o := range stories {
			if o != s && sharesAnchor(s, o) {
				near = append(near, o)
			}
		}
		year := yearOfDate(s.Von)
		sort.SliceStable(near, func(i, j int) bool {
			a, b := near[i], near[j]
			if a.Gewicht != b.Gewicht {
				return a.Gewicht > b.Gewicht
			}
			if da, db := absInt(yearOfDate(a.Von)-year), absInt(yearOfDate(b.Von)-year); da != db {
				return da < db
			}
			return a.Schluessel < b.Schluessel
		})
		for _, o := range near {
			add(o.Schluessel)
		}
		out[s.Schluessel] = list
	}
	return out
}

// replaceStoryLinks rewrites every [text](G:schluessel) of a text: target
// returns the new link target, or "" for the words alone.
func replaceStoryLinks(text string, target func(key string) string) string {
	return storyLinkRe.ReplaceAllStringFunc(text, func(m string) string {
		sm := storyLinkRe.FindStringSubmatch(m)
		if t := target(sm[2]); t != "" {
			return "[" + sm[1] + "](" + t + ")"
		}
		return sm[1]
	})
}

// storiesTSV lists every story for the material package, so a run knows what
// it may link: schluessel, titel, kurz, the main people with their names.
func storiesTSV(t *Tree, stories []*Story) string {
	field := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	var b strings.Builder
	b.WriteString("schluessel\ttitel\tkurz\thauptpersonen\n")
	for _, s := range stories {
		var haupt []string
		for _, id := range s.people("haupt") {
			name := "@" + id + "@"
			if p := t.People[id]; p != nil {
				name += " " + p.Name()
			}
			haupt = append(haupt, name)
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", s.Schluessel, field(s.Titel), field(s.Kurz), strings.Join(haupt, ", "))
	}
	return b.String()
}
