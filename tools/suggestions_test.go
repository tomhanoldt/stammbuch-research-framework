package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Synthetic fixtures only: no real family data in the suggestion tests.

const oldRec = "0 @I77@ INDI\n1 NAME Anna /Muster/\n2 GIVN Anna\n1 BIRT\n2 DATE 1 JAN 1900\n2 PLAC Musterdorf\n1 FAMS @F1@"

const pendingJSON = `[
 {"change_id":12,"change_time":"2026-12-21 10:15:00","xref":"I77","user_name":"ebeispiel","real_name":"Erika Beispiel",
  "old_gedcom":"0 @I77@ INDI\n1 NAME Anna /Muster/\n2 GIVN Anna\n1 BIRT\n2 DATE 1 JAN 1900\n2 PLAC Musterdorf\n1 FAMS @F1@",
  "new_gedcom":"0 @I77@ INDI\n1 NAME Anna /Muster/\n2 GIVN Anna\n1 BIRT\n2 DATE 2 JAN 1900\n2 PLAC Musterdorf\n1 FAMS @F1@"},
 {"change_id":13,"change_time":"2026-12-21 11:00:00","xref":"I78","user_name":"ebeispiel","real_name":"","old_gedcom":null,"new_gedcom":"0 @I78@ INDI\n1 NAME Bernd /Beispiel/"}
]`

func TestParseSuggestions(t *testing.T) {
	got, err := ParseSuggestions(strings.NewReader(pendingJSON))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 suggestions, got %d", len(got))
	}
	s := got[0]
	if s.ID() != "12" || s.Xref != "I77" || s.UserName != "ebeispiel" || s.RealName != "Erika Beispiel" {
		t.Errorf("fields read wrongly: %+v", s)
	}
	if got[1].OldGedcom != "" {
		t.Errorf("a null old_gedcom should be empty, was %q", got[1].OldGedcom)
	}
}

func TestParseSuggestionsEmpty(t *testing.T) {
	for _, in := range []string{"[]", "", "  \n"} {
		got, err := ParseSuggestions(strings.NewReader(in))
		if err != nil || len(got) != 0 {
			t.Errorf("%q: want an empty list, got %v, %v", in, got, err)
		}
	}
}

func TestParseSuggestionsBroken(t *testing.T) {
	if _, err := ParseSuggestions(strings.NewReader(`[{"change_id":`)); err == nil {
		t.Error("broken JSON must be an error")
	}
	if _, err := ParseSuggestions(strings.NewReader(`[{"xref":"I1"}]`)); err == nil || err.Error() != "entry 1 without change_id" {
		t.Errorf("a missing change_id must be an error, got %v", err)
	}
}

func TestParseDone(t *testing.T) {
	done := ParseDone(strings.NewReader("# Kopf\n\n12\n  13 # erledigt am 21.12.\n# 14\n"))
	if !done["12"] || !done["13"] || done["14"] || len(done) != 2 {
		t.Errorf("done list read wrongly: %v", done)
	}
}

func suggestion(id, time string) Suggestion {
	return Suggestion{ChangeID: json.Number(id), ChangeTime: time, Xref: "I1"}
}

func TestOpenSuggestionsDedupDoneSort(t *testing.T) {
	current := []Suggestion{suggestion("5", "2026-12-21 12:00:00"), suggestion("3", "2026-12-21 09:00:00")}
	archive := []Suggestion{suggestion("5", "2026-12-21 12:00:00"), suggestion("4", "2026-12-20 08:00:00"), suggestion("2", "2026-12-19 08:00:00")}
	got := OpenSuggestions([][]Suggestion{current, archive}, map[string]bool{"2": true})
	var ids []string
	for _, s := range got {
		ids = append(ids, s.ID())
	}
	if strings.Join(ids, ",") != "4,3,5" {
		t.Errorf("want 4,3,5 (each once, without the done ones, by time), got %v", ids)
	}
}

func TestOpenSuggestionsSortsIDsNumerically(t *testing.T) {
	same := "2026-12-21 09:00:00"
	got := OpenSuggestions([][]Suggestion{{suggestion("10", same), suggestion("9", same)}}, nil)
	if got[0].ID() != "9" {
		t.Errorf("want 9 before 10, got %s first", got[0].ID())
	}
}

func suggestionAt(i int) Suggestion {
	s, _ := ParseSuggestions(strings.NewReader(pendingJSON))
	return s[i]
}

func TestMarkdownChanged(t *testing.T) {
	md := suggestionAt(0).Markdown()
	for _, want := range []string{
		"## Vorschlag 12",
		"21.12.2026",
		"Erika Beispiel (ebeispiel)",
		"I77",
		"Anna Muster",
		"```diff",
		" 1 BIRT\n-2 DATE 1 JAN 1900\n+2 DATE 2 JAN 1900",
		"Behauptung prüfen:",
		"Mündliche Auskunft Erika Beispiel, 21.12.2026",
		"QUAY 1",
		"NOTE",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("the section lacks %q:\n%s", want, md)
		}
	}
	for _, not := range []string{"-1 NAME", "+1 NAME", "PLAC Musterdorf\n+", "NEUER DATENSATZ", "GELÖSCHT"} {
		if strings.Contains(md, not) {
			t.Errorf("the section must not contain %q:\n%s", not, md)
		}
	}
	if n := strings.Count(md, "Behauptung prüfen:"); n != 1 {
		t.Errorf("one research item per changed level-1 structure (want 1), got %d", n)
	}
}

func TestMarkdownOnePointPerLevel1Structure(t *testing.T) {
	s := Suggestion{ChangeID: "20", ChangeTime: "2026-12-21 10:00:00", Xref: "I77", RealName: "Erika Beispiel", UserName: "e",
		OldGedcom: oldRec,
		NewGedcom: "0 @I77@ INDI\n1 NAME Anne /Muster/\n2 GIVN Anne\n1 BIRT\n2 DATE 1 JAN 1900\n2 PLAC Neustadt\n1 OCCU Bäcker\n1 FAMS @F1@"}
	md := s.Markdown()
	if n := strings.Count(md, "Behauptung prüfen:"); n != 3 {
		t.Errorf("NAME, BIRT, OCCU: want 3 research items, got %d:\n%s", n, md)
	}
	for _, want := range []string{"-1 NAME Anna /Muster/\n-2 GIVN Anna\n+1 NAME Anne /Muster/\n+2 GIVN Anne", " 1 BIRT\n-2 PLAC Musterdorf\n+2 PLAC Neustadt", "+1 OCCU Bäcker"} {
		if !strings.Contains(md, want) {
			t.Errorf("the diff lacks %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "FAMS") {
		t.Errorf("the unchanged structure FAMS must not be in the diff:\n%s", md)
	}
}

func TestMarkdownRemovedStructure(t *testing.T) {
	s := Suggestion{ChangeID: "21", ChangeTime: "2026-12-21 10:00:00", Xref: "I77", RealName: "E", UserName: "e",
		OldGedcom: oldRec,
		NewGedcom: "0 @I77@ INDI\n1 NAME Anna /Muster/\n2 GIVN Anna\n1 FAMS @F1@"}
	md := s.Markdown()
	if !strings.Contains(md, "-1 BIRT\n-2 DATE 1 JAN 1900\n-2 PLAC Musterdorf") {
		t.Errorf("the diff lacks the removed structure:\n%s", md)
	}
	if !strings.Contains(md, "entfällt") {
		t.Errorf("the research item should say that something is dropped:\n%s", md)
	}
}

func TestMarkdownNewRecord(t *testing.T) {
	md := suggestionAt(1).Markdown()
	for _, want := range []string{"NEUER DATENSATZ", "Bernd Beispiel", "+1 NAME Bernd /Beispiel/", "ebeispiel", "Behauptung prüfen:"} {
		if !strings.Contains(md, want) {
			t.Errorf("new record: %q is missing:\n%s", want, md)
		}
	}
	if strings.Contains(md, "Mündliche Auskunft ebeispiel") == false {
		t.Errorf("without real_name the source line takes user_name:\n%s", md)
	}
}

func TestMarkdownDeletedRecord(t *testing.T) {
	s := Suggestion{ChangeID: "22", ChangeTime: "2026-12-21 10:00:00", Xref: "I77", RealName: "E", UserName: "e", OldGedcom: oldRec}
	md := s.Markdown()
	for _, want := range []string{"GELÖSCHT", "Anna Muster", "-1 NAME Anna /Muster/", "Löschung prüfen:"} {
		if !strings.Contains(md, want) {
			t.Errorf("deleted record: %q is missing:\n%s", want, md)
		}
	}
}

func TestMarkdownReorderOnly(t *testing.T) {
	s := Suggestion{ChangeID: "23", ChangeTime: "2026-12-21 10:00:00", Xref: "I77", RealName: "E", UserName: "e",
		OldGedcom: "0 @I77@ INDI\n1 NAME A /B/\n1 SEX F", NewGedcom: "0 @I77@ INDI\n1 SEX F\n1 NAME A /B/"}
	if md := s.Markdown(); !strings.Contains(md, "Reihenfolge") {
		t.Errorf("a mere reordering should be named:\n%s", md)
	}
}

func TestSuggestionsMarkdownEmpty(t *testing.T) {
	if md := SuggestionsMarkdown(nil); !strings.Contains(md, "Keine offenen Vorschläge") {
		t.Errorf("an empty list should be reported:\n%s", md)
	}
}

func TestSuggestionsMarkdownCount(t *testing.T) {
	md := SuggestionsMarkdown([]Suggestion{suggestionAt(0), suggestionAt(1)})
	if !strings.Contains(md, "2 offene Vorschläge") {
		t.Errorf("the head names the number:\n%s", md)
	}
}

func TestWriteSuggestions(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	current := write("pending-current.json", pendingJSON)
	// Archive: suggestion 13 once more, plus 14 (done) and 15 (open).
	write("pending-20261220-100000.json", `[{"change_id":13,"change_time":"2026-12-21 11:00:00","xref":"I78","user_name":"ebeispiel","real_name":"","old_gedcom":null,"new_gedcom":"0 @I78@ INDI\n1 NAME Bernd /Beispiel/"},
 {"change_id":14,"change_time":"2026-12-20 09:00:00","xref":"I79","user_name":"u","real_name":"U","old_gedcom":"0 @I79@ INDI\n1 SEX M","new_gedcom":"0 @I79@ INDI\n1 SEX F"},
 {"change_id":15,"change_time":"2026-12-20 10:00:00","xref":"I80","user_name":"u","real_name":"U","old_gedcom":"0 @I80@ INDI\n1 SEX M","new_gedcom":"0 @I80@ INDI\n1 SEX F"}]`)
	done := write("erledigt.txt", "# Kopf\n14\n")
	out := filepath.Join(dir, "unter", "offen.md")

	n, err := writeSuggestions(current, filepath.Join(dir, "pending-2*.json"), done, out)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("want 3 open ones (12, 13, 15), got %d", n)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	for _, want := range []string{"## Vorschlag 12", "## Vorschlag 13", "## Vorschlag 15"} {
		if !strings.Contains(md, want) {
			t.Errorf("%q is missing in %s", want, out)
		}
	}
	if strings.Contains(md, "## Vorschlag 14") {
		t.Error("the done suggestion 14 must not appear")
	}
	if strings.Count(md, "## Vorschlag 13") != 1 {
		t.Error("suggestion 13 is in the current file and the archive, it should appear only once")
	}
}

func TestWriteSuggestionsAllDoneClearsOldFile(t *testing.T) {
	dir := t.TempDir()
	current := filepath.Join(dir, "aktuell.json")
	done := filepath.Join(dir, "erledigt.txt")
	out := filepath.Join(dir, "offen.md")
	os.WriteFile(current, []byte("[]"), 0o644)
	os.WriteFile(done, []byte("# leer\n"), 0o644)
	os.WriteFile(out, []byte("alter Stand"), 0o644)
	n, err := writeSuggestions(current, filepath.Join(dir, "nichts-*.json"), done, out)
	if err != nil || n != 0 {
		t.Fatalf("want 0, got %d, %v", n, err)
	}
	b, _ := os.ReadFile(out)
	if strings.Contains(string(b), "alter Stand") || !strings.Contains(string(b), "Keine offenen Vorschläge") {
		t.Errorf("offen.md must be written anew:\n%s", b)
	}
}

func TestWriteSuggestionsMissingInputs(t *testing.T) {
	dir := t.TempDir()
	done := filepath.Join(dir, "erledigt.txt")
	os.WriteFile(done, nil, 0o644)
	if _, err := writeSuggestions(filepath.Join(dir, "gibt-es-nicht.json"), "", done, filepath.Join(dir, "o.md")); err == nil {
		t.Error("a missing pending file must be an error (otherwise a failed fetch passes for \"0 open\")")
	}
	current := filepath.Join(dir, "a.json")
	os.WriteFile(current, []byte("[]"), 0o644)
	if _, err := writeSuggestions(current, "", filepath.Join(dir, "fehlt.txt"), filepath.Join(dir, "o.md")); err == nil {
		t.Error("a missing done list must be an error")
	}
}

// Research tasks (_TODO): the family's status changes are actions, results are claims.

const taskRec = "0 @I77@ INDI\n1 NAME Anna /Muster/\n1 _TODO Taufe von Anna Muster anfragen\n2 _CAT archive\n2 _PRTY 2\n2 NOTE Warum: fehlt\n3 CONT An: Archiv Musterstadt"

func taskSuggestion(newRec string) Suggestion {
	return Suggestion{ChangeID: "30", ChangeTime: "2026-12-21 10:00:00", Xref: "I77", RealName: "Erika Beispiel", UserName: "e",
		OldGedcom: taskRec, NewGedcom: newRec}
}

func TestMarkdownTaskStatusOnly(t *testing.T) {
	for name, extra := range map[string]string{
		"übernommen": "\n2 _WT_USER e\n2 STAT open",
		"gesendet":   "\n2 _WT_USER e\n2 STAT open\n2 _SENT 22 DEC 2026",
		"mit Tag":    "\n2 _WT_USER e\n2 STAT open\n2 _UPDT 22 DEC 2026",
		"unmöglich":  "\n2 _WT_USER e\n2 STAT completed\n2 _CDATE 5 JAN 2027\n2 _FAIL Archiv hat keine Bücher\n3 CONT vor 1900\n2 _WAY 1",
	} {
		md := taskSuggestion(taskRec + extra).Markdown()
		if !strings.Contains(md, "Handlung: Status-Tags unverändert übernehmen") {
			t.Errorf("%s: a status change should be marked as an action:\n%s", name, md)
		}
		for _, not := range []string{"Behauptung prüfen:", "Auskunft:", "Mündliche Auskunft"} {
			if strings.Contains(md, not) {
				t.Errorf("%s: %q does not belong to a mere status change:\n%s", name, not, md)
			}
		}
		if !strings.Contains(md, "ohne Quellenprüfung") {
			t.Errorf("%s: the source rule should say that status tags are taken over without checking sources:\n%s", name, md)
		}
	}
}

func TestMarkdownTaskResult(t *testing.T) {
	for name, extra := range map[string]string{
		"DATA": "\n2 _WT_USER e\n2 STAT completed\n2 _CDATE 5 JAN 2027\n2 DATA Taufe am 5.3.1818 gefunden\n3 CONT Vater Gottlieb",
		"OBJE": "\n2 _WT_USER e\n2 _SENT 22 DEC 2026\n2 OBJE @M5@",
	} {
		md := taskSuggestion(taskRec + extra).Markdown()
		if !strings.Contains(md, "Auskunft: prüfen und einarbeiten") {
			t.Errorf("%s: a result should be marked as a statement:\n%s", name, md)
		}
		if strings.Contains(md, "Handlung:") {
			t.Errorf("%s: with a result it is no mere action:\n%s", name, md)
		}
		if !strings.Contains(md, "Mündliche Auskunft Erika Beispiel") {
			t.Errorf("%s: the source rule holds for the result:\n%s", name, md)
		}
	}
}

func TestMarkdownTaskOtherEditIsAClaim(t *testing.T) {
	md := taskSuggestion(strings.Replace(taskRec, "2 _PRTY 2", "2 _PRTY 0", 1)).Markdown()
	if !strings.Contains(md, "Behauptung prüfen:") || strings.Contains(md, "Handlung:") || strings.Contains(md, "Auskunft:") {
		t.Errorf("another change to the task stays an ordinary suggestion:\n%s", md)
	}
}

func TestMarkdownTaskStatusBesideOtherChange(t *testing.T) {
	newRec := strings.Replace(taskRec, "1 NAME Anna /Muster/", "1 NAME Anna /Muster/\n1 OCCU Bäckerin", 1) + "\n2 _WT_USER e\n2 STAT open"
	md := taskSuggestion(newRec).Markdown()
	for _, want := range []string{"Handlung: Status-Tags unverändert übernehmen", "Behauptung prüfen:", "OCCU", "Mündliche Auskunft Erika Beispiel"} {
		if !strings.Contains(md, want) {
			t.Errorf("mixed suggestion: %q is missing:\n%s", want, md)
		}
	}
}

func TestMarkdownTaskUpload(t *testing.T) {
	s := Suggestion{ChangeID: "31", ChangeTime: "2026-12-21 10:00:00", Xref: "M5", RealName: "Erika Beispiel", UserName: "e",
		NewGedcom: "0 @M5@ OBJE\n1 FILE aufgaben/20261221-100000-abcd1234.jpg\n2 FORM jpg\n2 TITL Antwort des Archivs"}
	md := s.Markdown()
	for _, want := range []string{"NEUER DATENSATZ", "Auskunft: prüfen und einarbeiten", "aufgaben/20261221-100000-abcd1234.jpg", "data/media/aufgaben/"} {
		if !strings.Contains(md, want) {
			t.Errorf("uploaded answer: %q is missing:\n%s", want, md)
		}
	}
	if strings.Contains(md, "Behauptung prüfen:") {
		t.Errorf("an uploaded answer is a statement, not a single claim:\n%s", md)
	}
}

// webtrees writes 1 CHAN itself on every edit; it is no claim of the family.
func TestMarkdownIgnoresCHAN(t *testing.T) {
	oldRec := taskRec + "\n2 _WT_USER e\n2 STAT open\n1 CHAN\n2 DATE 21 DEC 2026\n3 TIME 18:46:11\n2 _WT_USER e"
	newRec := taskRec + "\n2 _WT_USER e\n2 STAT completed\n2 _CDATE 21 DEC 2026\n1 CHAN\n2 DATE 21 DEC 2026\n3 TIME 18:56:00\n2 _WT_USER e"
	s := Suggestion{ChangeID: "30", ChangeTime: "2026-12-21 10:00:00", Xref: "I77", RealName: "Erika Beispiel", UserName: "e",
		OldGedcom: oldRec, NewGedcom: newRec}
	md := s.Markdown()
	for _, not := range []string{"CHAN", "TIME 18:", "Behauptung prüfen:", "Mündliche Auskunft"} {
		if strings.Contains(md, not) {
			t.Errorf("CHAN should appear neither in the diff nor as a claim, found %q:\n%s", not, md)
		}
	}
	if !strings.Contains(md, "Handlung: Status-Tags unverändert übernehmen") || !strings.Contains(md, "ohne Quellenprüfung") {
		t.Errorf("without CHAN a mere status change remains:\n%s", md)
	}
}

func TestMarkdownOnlyCHANIsNoChange(t *testing.T) {
	s := taskSuggestion(taskRec + "\n1 CHAN\n2 DATE 21 DEC 2026\n3 TIME 18:56:00")
	s.OldGedcom = taskRec + "\n1 CHAN\n2 DATE 20 DEC 2026\n3 TIME 09:00:00"
	md := s.Markdown()
	if !strings.Contains(md, "(keine Zeile geändert)") || strings.Contains(md, "Behauptung prüfen:") {
		t.Errorf("only CHAN changed: want no change of content:\n%s", md)
	}
}

func TestMarkdownShowsChangeID(t *testing.T) {
	md := suggestionAt(0).Markdown()
	if !strings.Contains(md, "- ID: 12\n") {
		t.Errorf("the section should name the change_id as \"- ID: 12\" (for make suggestions-done):\n%s", md)
	}
}

// Uploaded documents (1 _UPL, docs/operations.md of the app, "Dokumente"):
// one OBJE record per document, linked by separate changes at people and tasks.

const uploadRec = "0 @X12@ OBJE\n1 FILE uploads/20261221-ab12cd34-1.jpg\n2 FORM jpg\n3 TYPE document\n2 TITL Sterbeurkunde Oma Anna\n2 _SHA 0f0f\n" +
	"1 FILE uploads/20261221-ab12cd34-2.jpg\n2 FORM jpg\n3 TYPE document\n2 TITL Sterbeurkunde Oma Anna\n2 _SHA 1e1e\n" +
	"1 _UPL 20261221-ab12cd34\n2 _WT_USER ebeispiel\n2 DATE 21 DEC 2026"

func uploadSuggestions(extraUPL string) []Suggestion {
	return []Suggestion{
		{ChangeID: "40", ChangeTime: "2026-12-21 10:00:00", Xref: "X12", RealName: "Erika Beispiel", UserName: "ebeispiel",
			NewGedcom: uploadRec + extraUPL},
		{ChangeID: "41", ChangeTime: "2026-12-21 10:00:01", Xref: "I77", RealName: "Erika Beispiel", UserName: "ebeispiel",
			OldGedcom: oldRec, NewGedcom: oldRec + "\n1 OBJE @X12@"},
		{ChangeID: "42", ChangeTime: "2026-12-21 10:00:02", Xref: "I77", RealName: "Erika Beispiel", UserName: "ebeispiel",
			OldGedcom: taskRec, NewGedcom: taskRec + "\n2 OBJE @X12@"},
	}
}

// section is the part of offen.md for one change_id.
func section(md, id string) string {
	_, rest, ok := strings.Cut(md, "## Vorschlag "+id+"\n")
	if !ok {
		return ""
	}
	if i := strings.Index(rest, "\n## Vorschlag "); i >= 0 {
		return rest[:i]
	}
	return rest
}

func TestMarkdownUploadDocument(t *testing.T) {
	md := SuggestionsMarkdown(uploadSuggestions(""))
	doc := section(md, "40")
	for _, want := range []string{
		"Dokument: lesen, belegen, zuordnen",
		"@X12@",
		"Sterbeurkunde Oma Anna",
		"Schlüssel: 20261221-ab12cd34",
		"ebeispiel",
		"21 DEC 2026",
		"uploads/20261221-ab12cd34-1.jpg",
		"uploads/20261221-ab12cd34-2.jpg",
		"scratchpad/urkunden/uploads/",
		"Anna Muster (@I77@), Vorschlag 41",
		"Aufgabe „Taufe von Anna Muster anfragen“ bei Anna Muster (@I77@), Vorschlag 42",
		"_STAT unassigned: nein",
		"_UPL",
		"QUAY nach Inhalt",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("document section: %q is missing:\n%s", want, doc)
		}
	}
	for _, not := range []string{"Behauptung prüfen:", "Mündliche Auskunft", "data/media/aufgaben/"} {
		if strings.Contains(doc, not) {
			t.Errorf("the document section must not contain %q:\n%s", not, doc)
		}
	}
}

func TestMarkdownUploadLinksBelongToDocument(t *testing.T) {
	md := SuggestionsMarkdown(uploadSuggestions(""))
	for _, id := range []string{"41", "42"} {
		s := section(md, id)
		for _, want := range []string{"Dokument: lesen, belegen, zuordnen", "@X12@", "Vorschlag 40"} {
			if !strings.Contains(s, want) {
				t.Errorf("link %s: %q is missing:\n%s", id, want, s)
			}
		}
		for _, not := range []string{"Behauptung prüfen:", "Auskunft: prüfen und einarbeiten", "Mündliche Auskunft", "Handlung:"} {
			if strings.Contains(s, not) {
				t.Errorf("link %s belongs to the document, %q does not fit:\n%s", id, not, s)
			}
		}
	}
}

func TestMarkdownUploadUnassigned(t *testing.T) {
	doc := section(SuggestionsMarkdown(uploadSuggestions("\n2 _STAT unassigned")), "40")
	if !strings.Contains(doc, "_STAT unassigned: ja") {
		t.Errorf("an unassigned document should be marked as such:\n%s", doc)
	}
}

func TestMarkdownUploadWithoutLinks(t *testing.T) {
	doc := section(SuggestionsMarkdown(uploadSuggestions("")[:1]), "40")
	if !strings.Contains(doc, "Verknüpft: keine") {
		t.Errorf("without open links the section should say so:\n%s", doc)
	}
}

func TestMarkdownUploadLinkBesideClaim(t *testing.T) {
	list := uploadSuggestions("")
	list[1].NewGedcom = oldRec + "\n1 OCCU Bäckerin\n1 OBJE @X12@"
	s := section(SuggestionsMarkdown(list), "41")
	for _, want := range []string{"Dokument: lesen, belegen, zuordnen", "Behauptung prüfen:", "OCCU", "Mündliche Auskunft Erika Beispiel"} {
		if !strings.Contains(s, want) {
			t.Errorf("a link beside a claim: %q is missing:\n%s", want, s)
		}
	}
}

// A media pointer to something that is no upload in the open set stays an ordinary claim.
func TestMarkdownOtherMediaLinkIsAClaim(t *testing.T) {
	list := uploadSuggestions("")
	list[1].NewGedcom = oldRec + "\n1 OBJE @M99@"
	s := section(SuggestionsMarkdown(list), "41")
	if !strings.Contains(s, "Behauptung prüfen:") || strings.Contains(s, "Dokument:") {
		t.Errorf("a media pointer to something else stays a claim:\n%s", s)
	}
}
