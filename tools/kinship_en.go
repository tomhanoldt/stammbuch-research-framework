package main

// English kinship words: "great-great-uncle on the father's side", "second cousin
// once removed", "mother-in-law". They name the same positions as the German words
// (kinship_de.go). First version, not yet used on real stories.

import (
	"fmt"
	"strings"
)

type kinshipEN struct{}

// Label turns the position into the word a person would actually use.
func (en kinshipEN) Label(k Kin, sex string) string {
	switch k.Mode {
	case "self":
		return "self"
	case "spouse":
		return bySex(sex, "husband", "wife", "spouse")
	case "inlaw":
		switch {
		case k.Up == 1 && k.Down == 0:
			return bySex(sex, "father-in-law", "mother-in-law", "parent-in-law")
		case k.Up == 1 && k.Down == 1:
			return bySex(sex, "brother-in-law", "sister-in-law", "sibling-in-law")
		case k.Up == 0 && k.Down == 1:
			return bySex(sex, "stepson", "stepdaughter", "stepchild")
		}
		return "spouse's " + en.blood(k, sex)
	case "married-in":
		switch {
		case k.Up == 1 && k.Down == 1:
			return bySex(sex, "brother-in-law", "sister-in-law", "sibling-in-law")
		case k.Up == 1 && k.Down == 0:
			return bySex(sex, "stepfather", "stepmother", "step-parent")
		}
		return "by marriage"
	}
	return en.blood(k, sex)
}

func (en kinshipEN) blood(k Kin, sex string) string {
	base := en.bloodBase(k, sex)
	switch {
	case k.Side == "" || k.Up < 2:
		return base
	case k.Side == sidePaternal:
		return base + " on the father's side"
	}
	return base + " on the mother's side"
}

// great builds great-grandfather, great-great-grandfather and so on.
func (kinshipEN) great(n int, word string) string {
	if n <= 0 {
		return word
	}
	return strings.Repeat("great-", n) + word
}

// ordinal counts cousins: first, second, third.
func (kinshipEN) ordinal(n int) string {
	words := []string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth"}
	if n >= 1 && n <= len(words) {
		return words[n-1]
	}
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

func (en kinshipEN) bloodBase(k Kin, sex string) string {
	switch {
	case k.Up == 0 && k.Down == 0:
		return "self"

	case k.Up == 0: // descendants
		if k.Down == 1 {
			return bySex(sex, "son", "daughter", "child")
		}
		return en.great(k.Down-2, bySex(sex, "grandson", "granddaughter", "grandchild"))

	case k.Down == 0: // ancestors
		if k.Up == 1 {
			return bySex(sex, "father", "mother", "parent")
		}
		return en.great(k.Up-2, bySex(sex, "grandfather", "grandmother", "grandparent"))

	case k.Up == 1 && k.Down == 1:
		return bySex(sex, "brother", "sister", "sibling")

	case k.Down == 1: // the subject's parents' siblings and further up
		uncle, aunt := en.great(k.Up-2, "uncle"), en.great(k.Up-2, "aunt")
		return bySex(sex, uncle, aunt, uncle+" or "+aunt)

	case k.Up == 1: // nieces and nephews
		nephew, niece := en.great(k.Down-2, "nephew"), en.great(k.Down-2, "niece")
		return bySex(sex, nephew, niece, nephew+" or "+niece)
	}

	// cousins: the degree is the shorter leg, removed by the difference
	degree, removed := min(k.Up, k.Down)-1, k.Up-k.Down
	if removed < 0 {
		removed = -removed
	}
	if degree == 1 && removed == 0 {
		return "cousin"
	}
	label := en.ordinal(degree) + " cousin"
	switch removed {
	case 0:
	case 1:
		label += " once removed"
	case 2:
		label += " twice removed"
	default:
		label += fmt.Sprintf(" %d times removed", removed)
	}
	return label
}

// Generation names the ancestors of generation g: Parents, Grandparents, Great-grandparents.
func (en kinshipEN) Generation(g int) string {
	if g == 1 {
		return "Parents"
	}
	return "G" + strings.TrimPrefix(en.great(g-2, "grandparents"), "g")
}
