package main

// The years of parents and children (knowledge/EVIDENCE.md, section 2): a child hung on a family
// whose father was born after the child is a mistake of the tree that no record carries, and it
// is found by arithmetic. This part reads every link to the parents that counts (a disproven one
// is counter-evidence) and names the pairs whose years cannot be, and as a warning the pairs
// that are possible and rare: there a namesake of another generation may have been taken.

import (
	"fmt"
	"sort"
	"strings"
)

const (
	youngestParent = 12 // a parent younger than this at the birth of a child: a finding
	oldestMother   = 55 // a mother older than this: a warning
	oldestFather   = 80 // a father older than this: a warning
)

// yearSpan is the earliest and the latest year a date names. open says that the date leaves one
// side open: BEF has no earliest year, AFT no latest.
func yearSpan(date string) (first, last int, openBefore, openAfter, ok bool) {
	years := dateYears(date)
	if len(years) == 0 {
		return 0, 0, false, false, false
	}
	first, last = years[0], years[0]
	for _, y := range years {
		first, last = min(first, y), max(last, y)
	}
	word := strings.ToUpper(strings.TrimSpace(date))
	return first, last, strings.HasPrefix(word, "BEF"), strings.HasPrefix(word, "AFT"), true
}

// CheckParentYears names the children whose year of birth does not fit a parent's years (wrong)
// and those whose parent was of an unusual age (odd). A pair is only named where the dates leave
// no other reading: of a span the year that fits best counts.
func CheckParentYears(t *Tree) (wrong, odd []SourceGap) {
	var ids []string
	for id := range t.People {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return xrefLess(ids[i], ids[j]) })
	for _, id := range ids {
		child := t.People[id]
		cFirst, cLast, cBefore, cAfter, ok := yearSpan(child.Birth.Date)
		if !ok {
			continue
		}
		for _, link := range child.ParentLinks {
			fam := t.Families[link.Family]
			if _, counts := parentRank(link.Status); !counts || fam == nil {
				continue
			}
			for i, pid := range []string{fam.Husband, fam.Wife} {
				parent := t.People[pid]
				if parent == nil {
					continue
				}
				mother := parent.Sex == "F" || (parent.Sex == "" && i == 1)
				who := "father"
				if mother {
					who = "mother"
				}
				gap := func(what string, year int, text string, args ...any) SourceGap {
					born := fmt.Sprint(cFirst)
					if cLast != cFirst {
						born = fmt.Sprintf("%d/%d", cFirst, cLast)
					}
					return SourceGap{Xref: id, Name: child.Name(), Tag: "FAMC", Detail: fmt.Sprintf("born %s, the %s %s %s%s%d (%s): the %s ",
						born, who, pid, parent.Name(), what, year, fam.ID, who) + fmt.Sprintf(text, args...)}
				}
				if pFirst, pLast, pBefore, pAfter, ok := yearSpan(parent.Birth.Date); ok {
					// the largest age the dates allow, and the smallest
					most, least := cLast-pFirst, cFirst-pLast
					switch {
					case pBefore || cAfter:
						// the parent may be older than the date says, the child younger
					case most < 0:
						wrong = append(wrong, gap(" ", pFirst, "was born %s after the child", years(-most)))
					case most < youngestParent:
						wrong = append(wrong, gap(" ", pFirst, "was %s old", years(most)))
					}
					limit := oldestFather
					if mother {
						limit = oldestMother
					}
					if !pAfter && !cBefore && least > limit {
						odd = append(odd, gap(" ", pLast, "was %s old", years(least)))
					}
				}
				// a child is born at the latest in the year after its father's death, and not after its mother's
				if _, dLast, _, dAfter, ok := yearSpan(parent.Death.Date); ok && !dAfter && !cBefore {
					late := dLast
					if !mother {
						late++
					}
					if cFirst > late {
						wrong = append(wrong, gap(" died ", dLast, "died before the child was born"))
					}
				}
			}
		}
	}
	return wrong, odd
}

func years(n int) string {
	if n == 1 {
		return "1 year"
	}
	return fmt.Sprintf("%d years", n)
}
