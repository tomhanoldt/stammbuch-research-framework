package main

import (
	"strings"
	"testing"
)

// The words of the data format that a family sees in its app (the labels of a chain, its status,
// the marks in notes, the parts of a task's note) are the language pack's, "Format words". What
// is read in a family's files is accepted in the words of every pack; what the tools write is
// written in the folder's.

func TestAFormatWordIsThePacksAndIsReadInEveryLanguage(t *testing.T) {
	if got := lang.word("chain.people"); got != "Personen" {
		t.Errorf("German chain.people = %q", got)
	}
	useLanguage(t, "es")
	if got := lang.word("chain.people"); got != "Personas" {
		t.Errorf("Spanish chain.people = %q", got)
	}
	// read: the folder's own word first, then the others, each once
	if got := strings.Join(formatWords("chain.status"), "|"); got != "Estado|Status" {
		t.Errorf("formatWords(chain.status) = %q", got)
	}
	for _, s := range []string{"WIDERLEGT", "DISPROVEN", "refutado"} {
		if !isWord("status.refuted", s) {
			t.Errorf("%q is the status refuted in one of the languages", s)
		}
	}
	if isWord("status.refuted", "BELEG") {
		t.Error("BELEG is not the status refuted")
	}
	if rest, ok := cutLabel("Personas: @I1@, @I2@", "chain.people"); !ok || rest != "@I1@, @I2@" {
		t.Errorf("cutLabel = %q, %v", rest, ok)
	}
	if _, ok := cutLabel("Personal: x", "chain.people"); ok {
		t.Error("a word that only begins like the label is not the label")
	}
}

func TestAChainIsReadInTheWordsOfAnyLanguage(t *testing.T) {
	for _, md := range []string{
		"## K1. Anna ist die Tochter.\nStatus: BELEG · Stand: 1.1.2026\nPersonen: @I1@, @I2@\n\nGlieder:\n1. x\n",
		"## K1. Ana es la hija.\nEstado: DOCUMENTADO · Fecha: 1.1.2026\nPersonas: @I1@, @I2@\n\nEslabones:\n1. x\n",
		"## K1. Anna is the daughter.\nStatus: DOCUMENTED · As of: 1.1.2026\nPeople: @I1@, @I2@\n\nLinks:\n1. x\n",
	} {
		notes, err := ParseChains(md)
		if err != nil || len(notes) != 1 {
			t.Fatalf("ParseChains: %v, %d notes", err, len(notes))
		}
		if got := strings.Join(notes[0].People, " "); got != "I1 I2" {
			t.Errorf("people of the chain = %q in:\n%s", got, md)
		}
	}
}

func TestWhatTheToolsWriteIsInTheFoldersLanguage(t *testing.T) {
	notes, _ := ParseChains("## K1. x\nStatus: BELEG\n")
	if notes[0].Type != "Beweiskette" {
		t.Errorf("German chain note type = %q", notes[0].Type)
	}
	useLanguage(t, "es")
	notes, _ = ParseChains("## K1. x\nEstado: DOCUMENTADO\n")
	if notes[0].Type != "Cadena de prueba" {
		t.Errorf("Spanish chain note type = %q", notes[0].Type)
	}
	if got := lang.word("type.document") + "|" + lang.word("type.story"); got != "Documento de investigación|Historia" {
		t.Errorf("Spanish note types = %q", got)
	}
}

func TestTheMarksOfTheTreeAreReadInEveryLanguage(t *testing.T) {
	ged := "0 HEAD\n0 @I1@ INDI\n1 NAME Ana /Ejemplo/\n1 BIRT\n2 DATE 1900\n1 BIRT\n2 TYPE Dato refutado\n2 DATE 1899\n" +
		"0 @I2@ INDI\n1 NAME Luis /Ejemplo/\n1 NOTE PERSONA AUXILIAR: solo une dos fuentes.\n" +
		"0 @I3@ INDI\n1 NAME Karl /Beispiel/\n1 NOTE HILFSPERSON: verbindet zwei Quellen.\n0 TRLR\n"
	tree, err := Parse(strings.NewReader(ged))
	if err != nil {
		t.Fatal(err)
	}
	if got := tree.People["I1"].Birth.Date; got != "1900" {
		t.Errorf("a refuted birth in Spanish words filled the birth: %q", got)
	}
	for _, id := range []string{"I2", "I3"} {
		if !tree.People[id].Helper {
			t.Errorf("%s is a helper person, in whichever language the note says so", id)
		}
	}
}

func TestATasksNoteIsReadInTheLanguageItIsWrittenIn(t *testing.T) {
	// the language of the first heading is the language of the note: a line of the letter that
	// begins with a heading of another language is the letter's own
	es := "Por qué: Falta el bautismo.\nPara: Archivo de Ejemplo\nAsunto: Bautismo\nTexto: Estimados señores:\n\nWarum: no es un apartado.\nDespués: Subir el escaneo.\nAlternativa: Registro Civil\nPara: Registro Civil de Ejemplo"
	parts := taskParts(es)
	if parts.lang != "es" {
		t.Fatalf("language of the note = %q", parts.lang)
	}
	var got []string
	for _, p := range parts.lines {
		got = append(got, p.section+"="+p.text)
	}
	want := "why=Falta el bautismo.|to=Archivo de Ejemplo|subject=Bautismo|text=Estimados señores:|text=|text=Warum: no es un apartado.|after=Subir el escaneo.|alternative=Registro Civil|to=Registro Civil de Ejemplo"
	if strings.Join(got, "|") != want {
		t.Errorf("parts:\n got %s\nwant %s", strings.Join(got, "|"), want)
	}
	de := taskParts("Warum: fehlt\nAn: Archiv\nText: Guten Tag,\nPara: gehört zum Brief")
	if de.lang != "de" || de.lines[3].section != "text" {
		t.Errorf("German note: lang %q, last line %+v", de.lang, de.lines[3])
	}
	if none := taskParts("Nur ein Satz ohne Abschnitt."); none.lang != "" || none.lines[0].section != "" {
		t.Errorf("a note without headings has no language: %+v", none)
	}
}

func TestRewriteWordsPutsAFamilysFilesIntoItsLanguage(t *testing.T) {
	chains := "# Beweisketten\n\n## K1. Anna ist die Tochter von Karl.\nStatus: INDIZ (stark) · Stand: 1.1.2026 · Commit(s): abc\nPersonen: @I1@\n\n" +
		"Glieder:\n1. Taufbuch (@S1@)\n   Sagt wörtlich: „Anna, Tochter des Karl“ — Faksimile: keines\n\nVerbindung: Name und Ort.\n\nVerworfen: Ein Namensvetter. ÜBERHOLT am 2.1.2026: doch derselbe.\n\n" +
		"Würde kippen, wenn: ein zweiter Karl auftaucht.\n\n## K2. Eine alte Frage (entfallen)\nStatus: OFFEN\n\n# Offene Ketten\n\n| a | b |\n"
	useLanguage(t, "es")
	got, n := rewriteChains(chains)
	want := "# Beweisketten\n\n## K1. Anna ist die Tochter von Karl.\nEstado: INDICIO (stark) · Fecha: 1.1.2026 · Commit(s): abc\nPersonas: @I1@\n\n" +
		"Eslabones:\n1. Taufbuch (@S1@)\n   Dice literalmente: „Anna, Tochter des Karl“ — Facsímil: keines\n\nConexión: Name und Ort.\n\nDescartado: Ein Namensvetter. SUPERADO am 2.1.2026: doch derselbe.\n\n" +
		"Caería si: ein zweiter Karl auftaucht.\n\n## K2. Eine alte Frage (suprimida)\nEstado: ABIERTO\n\n# Cadenas abiertas\n\n| a | b |\n"
	if got != want {
		t.Errorf("chains rewritten:\n%s\nwant:\n%s", got, want)
	}
	if n != 10 {
		t.Errorf("%d lines changed, want 10", n)
	}
	// once more: nothing left to change, and back to German it is what it was
	if again, n := rewriteChains(got); again != got || n != 0 {
		t.Errorf("a second run changed %d lines", n)
	}
	useLanguage(t, "de")
	if back, _ := rewriteChains(got); back != chains {
		t.Errorf("back to German:\n%s", back)
	}
}

func TestRewriteWordsInTheTree(t *testing.T) {
	ged := "0 HEAD\n0 @I1@ INDI\n1 NAME Anna /Beispiel/\n1 NOTE HILFSPERSON: verbindet zwei Quellen.\n1 NOTE ÜBERHOLT am 1.1.2026: war ein Irrtum [INDIZ].\n" +
		"1 OCCU Müller\n2 TYPE Widerlegte Angabe\n1 _TODO Taufe suchen\n2 _CAT archive\n2 NOTE Warum: fehlt\n3 CONT An: Archiv\n3 CONT Betreff: Taufe\n3 CONT Text: Guten Tag,\n3 CONT An: gehört zum Brief? Nein, ein neuer Abschnitt.\n3 CONT Danach: hochladen\n" +
		"1 NOTE An: kein Abschnitt, nur eine Notiz\n0 @S1@ SOUR\n1 TITL Mündliche Auskunft Anna Beispiel, 1.1.2026\n0 TRLR\n"
	useLanguage(t, "es")
	got, n := rewriteTree(ged)
	want := "0 HEAD\n0 @I1@ INDI\n1 NAME Anna /Beispiel/\n1 NOTE PERSONA AUXILIAR: verbindet zwei Quellen.\n1 NOTE SUPERADO am 1.1.2026: war ein Irrtum [INDICIO].\n" +
		"1 OCCU Müller\n2 TYPE Dato refutado\n1 _TODO Taufe suchen\n2 _CAT archive\n2 NOTE Por qué: fehlt\n3 CONT Para: Archiv\n3 CONT Asunto: Taufe\n3 CONT Texto: Guten Tag,\n3 CONT Para: gehört zum Brief? Nein, ein neuer Abschnitt.\n3 CONT Después: hochladen\n" +
		"1 NOTE An: kein Abschnitt, nur eine Notiz\n0 @S1@ SOUR\n1 TITL Información oral Anna Beispiel, 1.1.2026\n0 TRLR\n"
	if got != want {
		t.Errorf("tree rewritten:\n%s\nwant:\n%s", got, want)
	}
	if n != 10 {
		t.Errorf("%d lines changed, want 10", n)
	}
	if again, n := rewriteTree(got); again != got || n != 0 {
		t.Errorf("a second run changed %d lines", n)
	}
}
