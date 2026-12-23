package main

// Epochs (epochen.tsv): the fixed list of times a story can belong to - the
// Kaiserreich, the Second World War, the GDR. A story names them in its head
// (epochen: [Kaiserreich]) and may name no other; the lexicon refers to them
// by key. webtrees draws them as bands on the time line (build/geschichten/
// epochen.json). One line per epoch, tab-separated:
//
//	schluessel  name  von  bis  region  kurz
//
// Empty lines and lines starting with # are left out.

import (
	"fmt"
	"strconv"
	"strings"
)

const epochHeader = "schluessel\tname\tvon\tbis\tregion\tkurz"

// Epoch is one line of epochen.tsv.
type Epoch struct {
	Schluessel string `json:"schluessel"`
	Name       string `json:"name"`
	Von        int    `json:"von"`
	Bis        int    `json:"bis"`
	Region     string `json:"region,omitempty"`
	Kurz       string `json:"kurz"`
}

// ParseEpochs reads epochen.tsv; any wrong line is an error.
func ParseEpochs(src string) ([]Epoch, error) {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	if strings.TrimSpace(lines[0]) != epochHeader {
		return nil, fmt.Errorf("epochen.tsv: the first line must be %q", epochHeader)
	}
	var out []Epoch
	keys, names := map[string]bool{}, map[string]bool{}
	for i, l := range lines[1:] {
		n := i + 2
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 6 {
			return nil, fmt.Errorf("epochen.tsv:%d: %d columns, expected 6 (%s)", n, len(f), epochHeader)
		}
		for j := range f {
			f[j] = strings.TrimSpace(f[j])
		}
		e := Epoch{Schluessel: f[0], Name: f[1], Region: f[4], Kurz: f[5]}
		var err1, err2 error
		e.Von, err1 = strconv.Atoi(f[2])
		e.Bis, err2 = strconv.Atoi(f[3])
		switch {
		case !storyKeyRe.MatchString(e.Schluessel):
			return nil, fmt.Errorf("epochen.tsv:%d: schluessel %q: only a-z, 0-9 and hyphens", n, e.Schluessel)
		case e.Name == "":
			return nil, fmt.Errorf("epochen.tsv:%d: name is missing", n)
		case err1 != nil || err2 != nil:
			return nil, fmt.Errorf("epochen.tsv:%d: von and bis are years", n)
		case e.Bis < e.Von:
			return nil, fmt.Errorf("epochen.tsv:%d: bis %d is before von %d", n, e.Bis, e.Von)
		case e.Kurz == "":
			return nil, fmt.Errorf("epochen.tsv:%d: kurz is missing (one or two sentences for readers)", n)
		case keys[e.Schluessel]:
			return nil, fmt.Errorf("epochen.tsv:%d: schluessel %s is there twice", n, e.Schluessel)
		case names[e.Name]:
			return nil, fmt.Errorf("epochen.tsv:%d: name %s is there twice", n, e.Name)
		}
		keys[e.Schluessel], names[e.Name] = true, true
		out = append(out, e)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("epochen.tsv: no epochs")
	}
	return out, nil
}
