# Offene Vorschläge der Familie

Erzeugt von `make suggestions` (nicht von Hand ändern, wird bei jedem Lauf neu geschrieben).
Ablauf: AGENTS.md, Abschnitt „Vorschläge der Familie“. Erledigte IDs: `make suggestions-done IDS="…"`.

19 offene Vorschläge.

## Vorschlag 12

- ID: 12
- Zeit: 21.12.2026 10:15:00
- Von: Erika Beispiel (ebeispiel)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
 1 BIRT
-2 DATE 1 JAN 1900
+2 DATE 2 JAN 1900
```

### Recherchepunkte

- Behauptung prüfen: Anna Muster (@I77@), BIRT: DATE 1 JAN 1900 → DATE 2 JAN 1900

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 13

- ID: 13
- Zeit: 21.12.2026 11:00:00
- Von: ebeispiel
- Datensatz: @I78@ INDI, Bernd Beispiel
- Art: NEUER DATENSATZ

### Diff

```diff
+1 NAME Bernd /Beispiel/
```

### Recherchepunkte

- Behauptung prüfen: Bernd Beispiel (@I78@), NAME neu: Bernd /Beispiel/

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft ebeispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 14

- ID: 14
- Zeit: 21.12.2026 11:10:00
- Von: Erika Beispiel
- Datensatz: @I77@ INDI, Anna Muster
- Art: GELÖSCHT

### Diff

```diff
-1 NAME Anna /Muster/
-2 GIVN Anna
-1 BIRT
-2 DATE 1 JAN 1900
-2 PLAC Musterdorf
-1 FAMS @F1@
```

### Recherchepunkte

- Löschung prüfen: Anna Muster (@I77@), NAME: Anna /Muster/; GIVN Anna
- Löschung prüfen: Anna Muster (@I77@), BIRT: DATE 1 JAN 1900; PLAC Musterdorf
- Löschung prüfen: Anna Muster (@I77@), FAMS: @F1@

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 15

- ID: 15
- Zeit: 21.12.2026 11:20:00
- Von: 
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
-1 OCCU Bäckerin
-2 DATE 1920
```

### Recherchepunkte

- Behauptung prüfen: Anna Muster (@I77@), OCCU entfällt (bisher: Bäckerin; DATE 1920)

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft , 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 16

- ID: 16
- Zeit: 21.12.2026 11:30:00
- Von: Erika Beispiel (e)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
(keine Zeile geändert)
```

### Recherchepunkte

- Keine inhaltliche Änderung gefunden, nur Reihenfolge oder Leerraum. Nichts zu prüfen, nur als erledigt melden.

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 17

- ID: 17
- Zeit: 21.12.2026 11:40:00
- Von: Erika Beispiel (e)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
-1 NAME Anna /Muster/
-2 GIVN Anna
+1 NAME Anne /Muster/
+2 GIVN Anna
```

### Recherchepunkte

- Behauptung prüfen: Anna Muster (@I77@), NAME: Anna /Muster/; GIVN Anna → Anne /Muster/; GIVN Anna

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 18

- ID: 18
- Zeit: gestern
- Von: Erika Beispiel (e)
- Datensatz: @F1@ FAM
- Art: geändert

### Diff

```diff
 1 MARR
+2 PLAC Musterdorf
+1 NOTE Die Trauung war im Mai.
```

### Recherchepunkte

- Behauptung prüfen: Datensatz FAM (@F1@), MARR: (nichts) → PLAC Musterdorf
- Behauptung prüfen: Datensatz FAM (@F1@), NOTE neu: Die Trauung war im Mai.

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, gestern“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 19

- ID: 19
- Zeit: 21.12.2026 11:50:00
- Von: Erika Beispiel (e)
- Datensatz: @F2@ FAM
- Art: NEUER DATENSATZ

### Diff

```diff
+1 HUSB @I78@
```

### Recherchepunkte

- Behauptung prüfen: Datensatz FAM (@F2@), HUSB neu: @I78@

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 30

- ID: 30
- Zeit: 21.12.2026 10:00:00
- Von: Erika Beispiel (e)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
 1 _TODO Taufe von Anna Muster anfragen
+2 _WT_USER e
+2 STAT completed
+2 _CDATE 5 JAN 2027
+2 _FAIL Archiv hat keine Bücher
+3 CONT vor 1900
+2 _WAY 1
```

### Recherchepunkte

- Handlung: Status-Tags unverändert übernehmen: Anna Muster (@I77@), _TODO „Taufe von Anna Muster anfragen“: (nichts) → _WT_USER e; STAT completed; _CDATE 5 JAN 2027; _FAIL Archiv hat keine Bücher; CONT vor 1900; _WAY 1

### Quellenregel

Nur Status-Tags einer Aufgabe (_WT_USER STAT _SENT _CDATE _FAIL _WAY _UPDT): ohne Quellenprüfung unverändert ins GEDCOM übernehmen (AGENTS.md §5a).

## Vorschlag 31

- ID: 31
- Zeit: 21.12.2026 12:10:00
- Von: Erika Beispiel (e)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
 1 _TODO Taufe von Anna Muster anfragen
+2 DATA Die Taufe war 1899.
+2 STAT completed
```

### Recherchepunkte

- Auskunft: prüfen und einarbeiten: Anna Muster (@I77@), _TODO „Taufe von Anna Muster anfragen“: (nichts) → DATA Die Taufe war 1899.; STAT completed

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 32

- ID: 32
- Zeit: 21.12.2026 12:20:00
- Von: Erika Beispiel (e)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
 1 _TODO Taufe von Anna Muster anfragen
+2 STAT open
+1 OCCU Bäckerin
```

### Recherchepunkte

- Handlung: Status-Tags unverändert übernehmen: Anna Muster (@I77@), _TODO „Taufe von Anna Muster anfragen“: (nichts) → STAT open
- Behauptung prüfen: Anna Muster (@I77@), OCCU neu: Bäckerin

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 33

- ID: 33
- Zeit: 21.12.2026 12:30:00
- Von: Erika Beispiel (e)
- Datensatz: @X20@ OBJE
- Art: NEUER DATENSATZ

### Diff

```diff
+1 FILE aufgaben/antwort-1.jpg
+2 FORM jpg
+2 TITL Antwort des Archivs
```

### Recherchepunkte

- Auskunft: prüfen und einarbeiten: Datensatz OBJE (@X20@), hochgeladene Antwort zu einer Aufgabe: aufgaben/antwort-1.jpg. Die Datei liegt in data/media/aufgaben/ der App; in die eigenen Medien übernehmen und den Weg in FILE anpassen.

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 34

- ID: 34
- Zeit: 21.12.2026 12:40:00
- Von: Erika Beispiel (e)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
 1 _TODO Taufe von Anna Muster anfragen
-2 _PRTY 2
+2 _PRTY 1
```

### Recherchepunkte

- Behauptung prüfen: Anna Muster (@I77@), _TODO: _PRTY 2 → _PRTY 1

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 40

- ID: 40
- Zeit: 21.12.2026 10:00:00
- Von: Erika Beispiel (ebeispiel)
- Datensatz: @X12@ OBJE
- Art: NEUER DATENSATZ

### Diff

```diff
+1 FILE uploads/20261221-ab12cd34-1.jpg
+2 FORM jpg
+3 TYPE document
+2 TITL Sterbeurkunde Oma Anna
+2 _SHA 0f0f
+1 FILE uploads/20261221-ab12cd34-2.jpg
+2 FORM jpg
+3 TYPE document
+2 TITL Sterbeurkunde Oma Anna
+2 _SHA 1e1e
+1 _UPL 20261221-ab12cd34
+2 _WT_USER ebeispiel
+2 DATE 21 DEC 2026
```

### Recherchepunkte

- Dokument: lesen, belegen, zuordnen: @X12@ „Sterbeurkunde Oma Anna“
  - Schlüssel: 20261221-ab12cd34
  - Hochgeladen von: ebeispiel, 21 DEC 2026
  - Dateien: uploads/20261221-ab12cd34-1.jpg, uploads/20261221-ab12cd34-2.jpg (nach `make media` in scratchpad/facsimiles/uploads/)
  - Verknüpft: Anna Muster (@I77@), Vorschlag 41; Aufgabe „Taufe von Anna Muster anfragen“ bei Anna Muster (@I77@), Vorschlag 42; Bernd Beispiel (@I78@), Vorschlag 43
  - _STAT unassigned: nein

### Quellenregel

Das Dokument ist selbst die Quelle: lesen, eine eigene SOUR mit QUAY nach Inhalt anlegen und an die richtigen Personen hängen. Den `1 _UPL`-Block (Schlüssel, wer, wann) und den FILE-Pfad unverändert übernehmen, sonst findet „Meine Dokumente“ das Dokument nicht. `_STAT unassigned` erst löschen, wenn das Dokument richtig zugeordnet ist. Rückfrage an den Hochladenden: neue `_TODO` mit `_FOR` und `2 OBJE` auf das Dokument (AGENTS.md §5a, „Dokumente der Familie“).

## Vorschlag 41

- ID: 41
- Zeit: 21.12.2026 10:00:01
- Von: Erika Beispiel (ebeispiel)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
+1 OBJE @X12@
```

### Recherchepunkte

- Dokument: lesen, belegen, zuordnen: Anna Muster (@I77@), Verknüpfung mit dem hochgeladenen Dokument @X12@ (Vorschlag 40); mit dem Dokument prüfen und einarbeiten

### Quellenregel

Verknüpfung eines hochgeladenen Dokuments: keine eigene Quelle, sie wird mit dem Dokument geprüft (stimmt die Person, die Aufgabe?) und mit ihm eingearbeitet (AGENTS.md §5a, „Dokumente der Familie“).

## Vorschlag 42

- ID: 42
- Zeit: 21.12.2026 10:00:02
- Von: Erika Beispiel (ebeispiel)
- Datensatz: @I77@ INDI, Anna Muster
- Art: geändert

### Diff

```diff
 1 _TODO Taufe von Anna Muster anfragen
+2 OBJE @X12@
```

### Recherchepunkte

- Dokument: lesen, belegen, zuordnen: Anna Muster (@I77@), Verknüpfung mit dem hochgeladenen Dokument @X12@ (Vorschlag 40); mit dem Dokument prüfen und einarbeiten

### Quellenregel

Verknüpfung eines hochgeladenen Dokuments: keine eigene Quelle, sie wird mit dem Dokument geprüft (stimmt die Person, die Aufgabe?) und mit ihm eingearbeitet (AGENTS.md §5a, „Dokumente der Familie“).

## Vorschlag 43

- ID: 43
- Zeit: 21.12.2026 13:10:00
- Von: Erika Beispiel (e)
- Datensatz: @I78@ INDI, Bernd Beispiel
- Art: geändert

### Diff

```diff
+1 OCCU Bäcker
+1 OBJE @X12@
```

### Recherchepunkte

- Behauptung prüfen: Bernd Beispiel (@I78@), OCCU neu: Bäcker
- Dokument: lesen, belegen, zuordnen: Bernd Beispiel (@I78@), Verknüpfung mit dem hochgeladenen Dokument @X12@ (Vorschlag 40); mit dem Dokument prüfen und einarbeiten

### Quellenregel

Verknüpfung eines hochgeladenen Dokuments: keine eigene Quelle, sie wird mit dem Dokument geprüft (stimmt die Person, die Aufgabe?) und mit ihm eingearbeitet (AGENTS.md §5a, „Dokumente der Familie“).
Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).

## Vorschlag 44

- ID: 44
- Zeit: 21.12.2026 13:20:00
- Von: gast
- Datensatz: @X13@ OBJE
- Art: NEUER DATENSATZ

### Diff

```diff
+1 FILE uploads/20261221-ff-1.pdf
+1 _UPL 20261221-ff
+2 _WT_USER gast
+2 DATE 21 DEC 2026
+2 _STAT unassigned
```

### Recherchepunkte

- Dokument: lesen, belegen, zuordnen: @X13@
  - Schlüssel: 20261221-ff
  - Hochgeladen von: gast, 21 DEC 2026
  - Dateien: uploads/20261221-ff-1.pdf (nach `make media` in scratchpad/facsimiles/uploads/)
  - Verknüpft: keine in den offenen Vorschlägen
  - _STAT unassigned: ja (niemand gewählt; die Verknüpfung an die eigene Person des Hochladenden ist vorläufig)

### Quellenregel

Das Dokument ist selbst die Quelle: lesen, eine eigene SOUR mit QUAY nach Inhalt anlegen und an die richtigen Personen hängen. Den `1 _UPL`-Block (Schlüssel, wer, wann) und den FILE-Pfad unverändert übernehmen, sonst findet „Meine Dokumente“ das Dokument nicht. `_STAT unassigned` erst löschen, wenn das Dokument richtig zugeordnet ist. Rückfrage an den Hochladenden: neue `_TODO` mit `_FOR` und `2 OBJE` auf das Dokument (AGENTS.md §5a, „Dokumente der Familie“).

## Vorschlag 45

- ID: 45
- Zeit: 21.12.2026 13:30:00
- Von: Erika Beispiel (e)
- Datensatz: @I78@ INDI, Bernd Beispiel
- Art: geändert

### Diff

```diff
+1 OBJE @M99@
```

### Recherchepunkte

- Behauptung prüfen: Bernd Beispiel (@I78@), OBJE neu: @M99@

### Quellenregel

Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft Erika Beispiel, 21.12.2026“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).
