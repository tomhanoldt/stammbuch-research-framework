package main

// Spanish kinship words: "tío abuelo paterno", "prima segunda", "sobrino nieto",
// "suegra". They name the same positions as the German words (kinship_de.go), the
// Spanish way: a cousin of another generation is a "tío segundo" or a "sobrino
// segundo", not a cousin "removed". Someone whose sex the tree does not say gets
// both forms ("tío o tía"). First version, not yet used on real stories.

import (
	"fmt"
	"strings"
)

type kinshipES struct{}

// Label turns the position into the word a person would actually use.
func (es kinshipES) Label(k Kin, sex string) string {
	switch k.Mode {
	case "self":
		return "la misma persona"
	case "spouse":
		return bySex(sex, "esposo", "esposa", "cónyuge")
	case "inlaw":
		switch {
		case k.Up == 1 && k.Down == 0:
			return es.bySex(sex, "suegro", "suegra")
		case k.Up == 1 && k.Down == 1:
			return es.bySex(sex, "cuñado", "cuñada")
		case k.Up == 0 && k.Down == 1:
			return es.bySex(sex, "hijastro", "hijastra")
		}
		return es.blood(k, sex) + " del cónyuge"
	case "married-in":
		switch {
		case k.Up == 1 && k.Down == 1:
			return es.bySex(sex, "cuñado", "cuñada")
		case k.Up == 1 && k.Down == 0:
			return es.bySex(sex, "padrastro", "madrastra")
		}
		return "pariente político"
	}
	return es.blood(k, sex)
}

// bySex picks the form for a man or a woman, or both.
func (kinshipES) bySex(sex, m, f string) string {
	return bySex(sex, m, f, m+" o "+f)
}

func (es kinshipES) blood(k Kin, sex string) string {
	base := es.bySex(sex, es.bloodBase(k, false), es.bloodBase(k, true))
	if k.Side == "" || k.Up < 2 {
		return base
	}
	// "abuelo paterno", "tía materna"; without a sex "abuelo o abuela por parte de padre"
	adjective, parent := "patern", "padre"
	if k.Side != sidePaternal {
		adjective, parent = "matern", "madre"
	}
	return base + " " + bySex(sex, adjective+"o", adjective+"a", "por parte de "+parent)
}

// gender ends a word in -o or -a.
func (kinshipES) gender(stem string, female bool) string {
	if female {
		return stem + "a"
	}
	return stem + "o"
}

// ordinal counts degrees: segundo, tercero; it follows its noun's gender.
func (es kinshipES) ordinal(n int, female bool) string {
	stems := []string{"primer", "segund", "tercer", "cuart", "quint", "sext", "séptim", "octav", "noven", "décim"}
	if n >= 1 && n <= len(stems) {
		return es.gender(stems[n-1], female)
	}
	if female {
		return fmt.Sprintf("%d.ª", n)
	}
	return fmt.Sprintf("%d.º", n)
}

// ancestor is the word for a forebear n generations up, from the grandparents on:
// abuelo, bisabuelo, tatarabuelo, trastatarabuelo, then quinto abuelo, sexto abuelo.
func (es kinshipES) ancestor(n int, female bool) string {
	switch n {
	case 2:
		return es.gender("abuel", female)
	case 3:
		return es.gender("bisabuel", female)
	case 4:
		return es.gender("tatarabuel", female)
	case 5:
		return es.gender("trastatarabuel", female)
	}
	return es.ordinal(n-1, female) + " " + es.gender("abuel", female)
}

// descendant is the word for an offspring n generations down, from the grandchildren
// on: nieto, bisnieto, tataranieto, chozno, then quinto nieto, sexto nieto.
func (es kinshipES) descendant(n int, female bool) string {
	switch n {
	case 2:
		return es.gender("niet", female)
	case 3:
		return es.gender("bisniet", female)
	case 4:
		return es.gender("tataraniet", female)
	case 5:
		return es.gender("chozn", female)
	}
	return es.ordinal(n-1, female) + " " + es.gender("niet", female)
}

func (es kinshipES) bloodBase(k Kin, female bool) string {
	switch {
	case k.Up == 0 && k.Down == 0:
		return "la misma persona"

	case k.Up == 0: // descendants
		if k.Down == 1 {
			return es.gender("hij", female)
		}
		return es.descendant(k.Down, female)

	case k.Down == 0: // ancestors
		if k.Up == 1 {
			if female {
				return "madre"
			}
			return "padre"
		}
		return es.ancestor(k.Up, female)

	case k.Up == 1 && k.Down == 1:
		return es.gender("herman", female)

	case k.Down == 1: // the subject's parents' siblings and further up: tío, tío abuelo, tío bisabuelo
		if k.Up == 2 {
			return es.gender("tí", female)
		}
		return es.gender("tí", female) + " " + es.ancestor(k.Up-1, female)

	case k.Up == 1: // nieces and nephews: sobrino, sobrino nieto, sobrino bisnieto
		if k.Down == 2 {
			return es.gender("sobrin", female)
		}
		return es.gender("sobrin", female) + " " + es.descendant(k.Down-1, female)
	}

	// cousins: the degree is the shorter leg. In the same generation a primo, primo
	// segundo, primo tercero; a generation up a tío segundo, two up a tío abuelo
	// segundo; a generation down a sobrino segundo, two down a sobrino nieto segundo.
	degree, apart := min(k.Up, k.Down), k.Up-k.Down
	switch {
	case apart == 0 && degree == 2:
		return es.gender("prim", female)
	case apart == 0:
		return es.gender("prim", female) + " " + es.ordinal(degree-1, female)
	case apart == 1:
		return es.gender("tí", female) + " " + es.ordinal(degree, female)
	case apart > 1:
		return es.gender("tí", female) + " " + es.ancestor(apart, female) + " " + es.ordinal(degree, female)
	case apart == -1:
		return es.gender("sobrin", female) + " " + es.ordinal(degree, female)
	}
	return es.gender("sobrin", female) + " " + es.descendant(-apart, female) + " " + es.ordinal(degree, female)
}

// Generation names the ancestors of generation g: Padres, Abuelos, Bisabuelos,
// Tatarabuelos, Trastatarabuelos, then Quintos abuelos.
func (es kinshipES) Generation(g int) string {
	if g == 1 {
		return "Padres"
	}
	words := strings.Fields(es.ancestor(g, false))
	for i := range words {
		words[i] += "s"
	}
	return strings.ToUpper(words[0][:1]) + strings.Join(words, " ")[1:]
}
