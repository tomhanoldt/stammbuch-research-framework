package main

// German kinship words: "Ururgroßonkel väterlicherseits", "Cousine zweiten Grades,
// 1 Generation versetzt", "Schwiegermutter".

import (
	"fmt"
	"strings"
)

type kinshipDE struct{}

// urPrefix builds Urgroßvater, Ururgroßvater, Urururgroßvater and so on.
func urPrefix(n int) string {
	if n <= 0 {
		return ""
	}
	return "Ur" + strings.Repeat("ur", n-1)
}

func ordinal(n int) string {
	switch n {
	case 1:
		return "ersten"
	case 2:
		return "zweiten"
	case 3:
		return "dritten"
	case 4:
		return "vierten"
	}
	return fmt.Sprintf("%d.", n)
}

// Label turns the position into the word a person would actually use.
func (de kinshipDE) Label(k Kin, sex string) string {
	switch k.Mode {
	case "self":
		return "du selbst"
	case "spouse":
		return bySex(sex, "Ehemann", "Ehefrau", "Ehepartner")
	case "inlaw":
		switch {
		case k.Up == 1 && k.Down == 0:
			return bySex(sex, "Schwiegervater", "Schwiegermutter", "Schwiegerelternteil")
		case k.Up == 1 && k.Down == 1:
			return bySex(sex, "Schwager", "Schwägerin", "angeheiratetes Geschwister")
		case k.Up == 0 && k.Down >= 1:
			return bySex(sex, "Stiefsohn", "Stieftochter", "Stiefkind")
		}
		return de.blood(k, sex) + " des Ehepartners"
	case "married-in":
		switch {
		case k.Up == 1 && k.Down == 1:
			return bySex(sex, "Schwager", "Schwägerin", "angeheiratetes Geschwister")
		case k.Up == 1 && k.Down == 0:
			return bySex(sex, "Stiefvater", "Stiefmutter", "Stiefelternteil")
		}
		return "angeheiratet"
	}
	return de.blood(k, sex)
}

func (de kinshipDE) blood(k Kin, sex string) string {
	base := de.bloodBase(k, sex)
	if k.Side != "" && k.Up >= 2 {
		return base + " " + de.side(k.Side)
	}
	return base
}

// side names the line of descent.
func (kinshipDE) side(side string) string {
	if side == sidePaternal {
		return "väterlicherseits"
	}
	return "mütterlicherseits"
}

func (kinshipDE) bloodBase(k Kin, sex string) string {
	switch {
	case k.Up == 0 && k.Down == 0:
		return "du selbst"

	case k.Up == 0: // descendants
		switch k.Down {
		case 1:
			return bySex(sex, "Sohn", "Tochter", "Kind")
		case 2:
			return bySex(sex, "Enkel", "Enkelin", "Enkelkind")
		}
		return urPrefix(k.Down-2) + bySex(sex, "enkel", "enkelin", "enkelkind")

	case k.Down == 0: // ancestors
		switch k.Up {
		case 1:
			return bySex(sex, "Vater", "Mutter", "Elternteil")
		case 2:
			return bySex(sex, "Großvater", "Großmutter", "Großelternteil")
		}
		return urPrefix(k.Up-2) + bySex(sex, "großvater", "großmutter", "großelternteil")

	case k.Up == 1 && k.Down == 1:
		return bySex(sex, "Bruder", "Schwester", "Geschwister")

	case k.Down == 1: // the subject's parents' siblings and further up
		if k.Up == 2 {
			return bySex(sex, "Onkel", "Tante", "Onkel oder Tante")
		}
		return grandCollateral(k.Up-3, bySex(sex, "onkel", "tante", "onkel oder tante"))

	case k.Up == 1: // nieces and nephews
		if k.Down == 2 {
			return bySex(sex, "Neffe", "Nichte", "Geschwisterkind")
		}
		return grandCollateral(k.Down-3, bySex(sex, "neffe", "nichte", "neffe oder nichte"))
	}

	// cousins: the degree is the shorter leg, the offset the difference
	degree := k.Up
	if k.Down < degree {
		degree = k.Down
	}
	label := bySex(sex, "Cousin", "Cousine", "Cousin oder Cousine")
	if degree > 2 {
		label += " " + ordinal(degree-1) + " Grades"
	}
	if d := k.Up - k.Down; d != 0 {
		if d < 0 {
			d = -d
		}
		if d == 1 {
			label += ", 1 Generation versetzt"
		} else {
			label += fmt.Sprintf(", %d Generationen versetzt", d)
		}
	}
	return label
}

// grandCollateral builds Großonkel, Urgroßonkel, Ururgroßnichte and so on,
// keeping the capital letter on the first syllable only.
func grandCollateral(extra int, word string) string {
	if extra <= 0 {
		return "Groß" + word
	}
	return urPrefix(extra) + "groß" + word
}

// Generation names the ancestors of generation g: Eltern, Großeltern, Urgroßeltern.
func (kinshipDE) Generation(g int) string {
	switch g {
	case 1:
		return "Eltern"
	case 2:
		return "Großeltern"
	}
	return urPrefix(g-2) + "großeltern"
}
