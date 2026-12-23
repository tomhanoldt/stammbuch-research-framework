package main

// Kinship: who someone is to someone else, the way a family says it - German "Onkel
// väterlicherseits", "Ehefrau von Karl Neumann (Vater)". It runs over the
// closest common ancestor and follows only the parent links that count, so a
// disproven link or a rejected candidate never makes anyone a relative. The
// material package of a story uses it for its people.
//
// Where someone stands is worked out here, once for every language. The words for it
// need rules, not only a list (German builds "Ururgroßonkel", English "great-great-uncle",
// Spanish "tío bisabuelo"): one file per language, kinship_<code>.go.

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// Kin is the position of one person relative to another, expressed as the two
// legs of the path over their closest common ancestor.
type Kin struct {
	Up   int    // steps from the subject up to the common ancestor
	Down int    // steps from that ancestor down to the other person
	Side string // sidePaternal or sideMaternal, only from the grandparents on
	Mode string // self, spouse, blood, inlaw (relative of the subject's spouse), married-in
	Via  string // the person the relation runs through, for the two marriage modes
}

// The two lines of descent a relative can stand on.
const (
	sidePaternal = "paternal"
	sideMaternal = "maternal"
)

// kinshipWords names a relative in one language.
type kinshipWords interface {
	// Label is the word a person would use for someone at this position: German
	// "Großonkel väterlicherseits", "Schwiegermutter", "Cousine zweiten Grades".
	Label(k Kin, sex string) string
	// Generation names the ancestors of generation g (g >= 1) as a group, as a heading:
	// German "Eltern", "Großeltern", "Urgroßeltern".
	Generation(g int) string
}

// kinships are the languages that have kinship words; a language pack needs its entry here.
var kinships = map[string]kinshipWords{"de": kinshipDE{}, "en": kinshipEN{}, "es": kinshipES{}}

type ancStep struct {
	up   int
	side string
}

// ancestorsOf returns everyone above id, including id itself at zero, with the
// number of steps and which parental line the path took. It follows only the
// parent family each person resolved to, so a disproven link never makes an
// ancestor, and a rejected candidate is nobody's ancestor.
func (t *Tree) ancestorsOf(id string) map[string]ancStep {
	out := map[string]ancStep{}
	if p := t.People[id]; p == nil || p.Disproven {
		return out
	}
	out[id] = ancStep{}
	queue := []string{id}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		p := t.People[cur]
		if p == nil {
			continue
		}
		f := t.Families[p.FamC]
		if f == nil {
			continue
		}
		for _, parent := range []string{f.Husband, f.Wife} {
			if pp := t.People[parent]; pp == nil || pp.Disproven {
				continue
			}
			if _, seen := out[parent]; seen {
				continue
			}
			side := out[cur].side
			if cur == id {
				side = sideMaternal
				if parent == f.Husband {
					side = sidePaternal
				}
			}
			out[parent] = ancStep{up: out[cur].up + 1, side: side}
			queue = append(queue, parent)
		}
	}
	return out
}

// bloodKin finds the shortest path over a common ancestor. Without one the two
// are not related by blood, however long they have shared a kitchen.
func (t *Tree) bloodKin(from, to string) (Kin, bool) {
	fa := t.ancestorsOf(from)
	ta := t.ancestorsOf(to)
	if len(fa) == 0 || len(ta) == 0 {
		return Kin{}, false
	}

	best := Kin{Up: math.MaxInt32, Down: math.MaxInt32}
	found := false
	ids := sortedKeys(fa)
	for _, a := range ids {
		s, ok := ta[a]
		if !ok {
			continue
		}
		cand := Kin{Up: fa[a].up, Down: s.up, Side: fa[a].side, Mode: "blood"}
		if !found || cand.Up+cand.Down < best.Up+best.Down ||
			(cand.Up+cand.Down == best.Up+best.Down && cand.Up < best.Up) {
			best, found = cand, true
		}
	}
	if !found {
		return Kin{}, false
	}
	if best.Up < 2 {
		best.Side = "" // father and mother need no side, they are the side
	}
	return best, true
}

func (t *Tree) spousesOf(id string) []string {
	p := t.People[id]
	if p == nil {
		return nil
	}
	var out []string
	for _, fid := range p.FamS {
		f := t.Families[fid]
		if f == nil {
			continue
		}
		for _, s := range []string{f.Husband, f.Wife} {
			if sp := t.People[s]; sp != nil && !sp.Disproven && s != id {
				out = append(out, s)
			}
		}
	}
	sort.Strings(out)
	return out
}

// Kinship places `to` relative to `from`, trying blood first and marriage only
// when there is no blood path at all. A rejected candidate is counter-evidence,
// not family, and stands in no relation to anyone.
func (t *Tree) Kinship(from, to string) (Kin, bool) {
	fp, tp := t.People[from], t.People[to]
	if fp == nil || tp == nil || fp.Disproven || tp.Disproven {
		return Kin{}, false
	}
	if from == to {
		return Kin{Mode: "self"}, true
	}
	for _, s := range t.spousesOf(from) {
		if s == to {
			return Kin{Mode: "spouse"}, true
		}
	}
	if k, ok := t.bloodKin(from, to); ok {
		return k, true
	}
	// a blood relative of the person the subject married
	for _, s := range t.spousesOf(from) {
		if k, ok := t.bloodKin(s, to); ok {
			k.Mode, k.Via = "inlaw", s
			return k, true
		}
	}
	// someone who married a blood relative of the subject
	for _, s := range t.spousesOf(to) {
		if k, ok := t.bloodKin(from, s); ok {
			k.Mode, k.Via = "married-in", s
			return k, true
		}
	}
	return Kin{}, false
}

func bySex(sex, m, f, n string) string {
	switch strings.ToUpper(sex) {
	case "M":
		return m
	case "F":
		return f
	}
	return n
}

// Label turns the position into the word a person would actually use, in the
// language of the run.
func (k Kin) Label(sex string) string { return lang.kin.Label(k, sex) }

// KinshipLabel is Kinship plus its wording. Anyone who only
// belongs to the family by marriage is introduced through the relative they
// married, because "angeheiratet" (by marriage) on its own tells a reader nothing.
func (t *Tree) KinshipLabel(from, to string) (Kin, string, bool) {
	k, ok := t.Kinship(from, to)
	if !ok {
		return Kin{}, "", false
	}
	p := t.People[to]
	label := k.Label(p.Sex)

	if via := t.People[k.Via]; via != nil {
		switch k.Mode {
		case "married-in":
			spouse := Kin{Mode: "spouse"}.Label(p.Sex)
			if vk, ok := t.bloodKin(from, k.Via); ok {
				label = tx("kin.married_in_as", "kin", label, "spouse", spouse, "name", via.Name(), "relation", vk.Label(via.Sex))
			} else {
				label = tx("kin.married_in", "kin", label, "spouse", spouse, "name", via.Name())
			}
		case "inlaw":
			label = tx("kin.through", "kin", label, "name", via.Name())
		}
	}
	return k, label, true
}

// quayWord says in plain words how good a citation is, because "QUAY 2" is
// not something anyone reads out loud.
func quayWord(q int) string {
	if q >= 0 && q <= 3 {
		return tx("quay." + strconv.Itoa(q))
	}
	return tx("quay.none")
}

func statusWord(s string) string {
	switch strings.ToUpper(s) {
	case "PROVEN":
		return tx("status.proven")
	case "CHALLENGED":
		return tx("status.challenged")
	case "DISPROVEN":
		return tx("status.disproven")
	case "":
		return ""
	}
	return s
}

func sortedPeople(t *Tree) []string {
	ids := make([]string, 0, len(t.People))
	for id := range t.People {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return lessID(ids[i], ids[j]) })
	return ids
}

func sortedKeys(m map[string]ancStep) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
