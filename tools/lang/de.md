# Language pack: German (de)

Everything in the tools that depends on the language the stories are written in. The story check, the material
package of a story, the suggestions file, the notes in the import file and the booklet and the poster of the
ancestors read this file; the model that writes a story reads the section "For the writer". German is the
language the framework grew up in: this pack is the reference, and every other pack has the same sections and the
same keys (a test holds them against each other).

How to read it: a list is `- entry` lines, and a `*` at the end of a word means "also with an ending" (`Scan*`
finds Scan, Scans, Scanner). A text is a `- key: text` line; `{name}` is filled in by the tool, `\n` is a line
break. The keys and the section headings are the same in every language: translate only what follows the colon.
What is data format and never shown to the family stays as it is in every language: file names, the keys and
values of a story's head, identifiers (`REFN WIDERLEGT`, `REFN K7`, `STAT DISPROVEN`). The words of the format
that the family does see are in "Format words" at the end of this pack.

## For the writer

This section is for the model that writes a story; the tool does not read it. `STORY-PROMPT.md` has the
rules, this section says how they sound in German.

- **Nobody is addressed.** A story is told in the third person, with names: "Anna", "Karl". Never "du", "dein",
  "euch", "unser", and never a kinship word from a reader's point of view ("Urgroßvater", "Ururgroßmutter"). Kinship
  among the people of the story is fine ("seine Tochter Anna"). A letter may say "Du": quotations stand in „…“ or as
  a block `> …`, and the check leaves them alone.
- **The narrator's voice** may interpret, recognisably: "So wird ein Haus zum Zuhause: Stein für Stein, in einem
  Sommer."
- **Uncertain things sound uncertain:** "wohl", "vermutlich", "vieles spricht dafür". In a time picture, what the
  sources do not say for certain: "meist", "oft", "vermutlich". In a lexicon entry, differences by region: "in
  manchen Gegenden hieß …".
- **A gap is said plainly, once,** in the words of the situation: "Warum er die Werkstatt aufgab, sagt kein Papier."
  Never as the state of the search ("noch nicht gefunden").
- **Memory is marked** in every paragraph of a remembered story that has no documented year, with one of the
  narrative words below: "Seine Tochter erzählt", "nach Annas Erinnerung", "in der Familie heißt es".
- **Material of other stories** only in a half sentence: "Ihr Vater war einmal Fuhrmann gewesen und dann Schmied."
- **Quotation marks:** „…“ (inside a quotation ‚…‘).
- **Dates:** day, month in words, year: "Am 3. Mai 1902", "im Sommer 1893". No "03.05.1902" in the text.
- **Words of the lexicon** are found in the stories as written and with the endings -s -es -n -en -e -er -ern
  (Hufner, des Hufners, die Hufnern); any other form goes into `varianten` of the entry (Hüfner).

## Forbidden words

Research words a story must not use, and kinship words from a reader's point of view. The check reports them
outside quotations, regardless of case. A family adds its own in `STORY-PROMPT.md`, "Forbidden words".

- Texterkennung
- OCR
- Index
- Indizes
- Scan*
- Normdatei*
- Archivsignatur*
- Signatur
- Beweiskette*
- Indizienkette*
- Belegkette*
- Recherche*
- recherchiert
- Fundstelle*
- Datenbank*
- Transkript*
- wir fanden
- wir wissen das
- am Original
- verlesen
- steht nirgends
- noch nicht gefunden
- nicht gefunden
- Urgroß*
- Urur*

## Narrative words

A paragraph of a remembered story without a documented year needs one of these. A family adds its own in
`STORY-PROMPT.md`, "Narrative words".

- erzähl*
- erinner*
- Erinnerung*
- in der Familie
- heißt es
- hieß es
- berichte*
- hörte*
- sagt
- sagte*
- wusste*
- weiß
- Gedächtnis

## Forms of address

Words that address the reader or speak as the family. The check reports them outside quotations, as whole words.

- du
- dich
- dir
- dein
- deine
- deinen
- deinem
- deiner
- deines
- euch
- euer
- eure
- euren
- eurem
- eurer
- unser
- unsere
- unseren
- unserem
- unserer
- unseres

## Private words

Dramatic and private matters of a person. A story that has someone alive at its centre or beside it (`rolle: haupt`
or `neben`) does not tell them: the check reports these words there as an error, in the text, in a quotation and in
`kurz`, regardless of case (`STORY-PROMPT.md`, THE LIVING). The list is a net, not the rule: what is not on it is
out all the same.

- Scheidung*
- geschieden*
- Sorgerecht*
- Adoption*
- adoptiert*
- Suizid*
- Selbstmord*
- Gefängnis*
- Haftstrafe*
- verhaftet*
- Verhaftung*
- vorbestraft*
- Affäre*
- Insolvenz*
- Alkoholiker*
- Depression*
- Fehlgeburt*
- Abtreibung*
- Vergewaltigung*
- Missbrauch*
- Entmündigung*

## Doubt words

Words by which the narrator says that something is supposed and not known. A story that rests on a chain whose
status is not the documented one needs at least one of them outside quotations; the check reports an error
otherwise (`STORY-PROMPT.md`, DO NOT 5).

- wohl
- vermutlich
- wahrscheinlich
- vielleicht
- möglicherweise
- offenbar
- anscheinend
- mutmaßlich
- spricht dafür
- dürfte*
- könnte*
- nicht bewiesen
- nicht belegt
- nicht sicher
- ungewiss*
- vermut*

## Quantity words

A four-digit number is read as a year. The word after it says where it is an amount instead: money, a measure,
the people of a place counted ("1500 Mark", "1840 Einwohner"). The check then leaves the number alone. A word that also
follows a year in a sentence (people, houses, days) is not listed: a year without an anchor would pass. With `*`
at the end also with an ending. A family adds its own (an old measure of its region) in `STORY-PROMPT.md`,
"Quantity words".

- Mark
- Reichsmark
- Rentenmark
- Goldmark
- Papiermark
- RM
- DM
- Pfennig*
- Taler*
- Thaler*
- Reichstaler*
- Groschen
- Gulden
- Kreuzer*
- Kronen
- Franken
- Rubel
- Dollar*
- Pfund
- Euro
- Einwohner*
- Seelen
- Stück
- Meter*
- Kilometer*
- Meilen
- Hektar
- Morgen
- Quadratmeter*
- Kilo
- Kilogramm
- Zentner*
- Tonnen
- Liter*

## Word endings

The endings a word of the lexicon may carry in a story (Büdner: Büdnern, des Büdners).

- s
- es
- n
- en
- e
- er
- ern

## Name endings

The endings a surname of the tree may carry (Lindners, die Neumanns).

- s

## Letters

Letters that are folded to compare names and to build file names: Jäger = Jaeger.

- ä: ae
- ö: oe
- ü: ue
- ß: ss

## Quotation marks

The opening mark, then the marks that close it. What stands between them is a quotation: the check for forms of
address and forbidden words skips it, and no word of the lexicon is linked there.

- „ “ ”
- » «
- " "
- “ ”

## Region words

What the tree writes before the name of a region and readers leave out: "Oblast Plowdiw" is Plowdiw.

- Region
- Oblast
- Republik
- Gebiet

## Place words

Words in a place name that say nothing about the place: they never match a section of the narrative files to a
person.

- Deutschland
- Kreis
- Landkreis
- Stadt
- Gemeinde
- Ortsteil

## Photo words

A picture with one of these in its file name or its title is a photograph (art `Foto` in bilder.tsv).

- foto
- portraet
- porträt
- portrat
- portrait

## Portrait words

A picture of a person with one of these in its file name or its title shows that person alone: the booklet and the
poster of the ancestors (`make booklet`, `make poster`) put it on the person's card, before a picture that is
only called a photo.

- portraet
- porträt
- portrat
- portrait

## Cut-out words

A picture with one of these in its file name is a part of a document (a cut-out of a page, the cover of a book),
never the portrait of a person.

- ausschnitt
- umschlag

## Countries

A state of today as it follows "in", where the language puts an article before it: the Orte "liegen heute in der
Slowakei". A state without an entry stands as it is.

- Slowakei: der Slowakei
- Ukraine: der Ukraine
- Schweiz: der Schweiz
- Türkei: der Türkei
- Mongolei: der Mongolei
- Republik Moldau: der Republik Moldau
- USA: den USA
- Vereinigte Staaten: den Vereinigten Staaten
- Niederlande: den Niederlanden

## Country names

What this language calls a state of today, by the state's two-letter code; the usual name first, other spellings
after a comma. A booklet or a poster made for readers of this language (`make booklet LANG=<code>`) names the
states with these words, whatever language the tree writes them in: the tree's word is looked up in every pack.
A name this language uses itself stays as the tree writes it, and so does a state no pack lists (add it to every
pack).

- DE: Deutschland
- AT: Österreich
- CH: Schweiz
- PL: Polen
- CZ: Tschechien, Tschechische Republik
- SK: Slowakei
- HU: Ungarn
- FR: Frankreich
- IT: Italien
- ES: Spanien
- PT: Portugal
- NL: Niederlande
- BE: Belgien
- LU: Luxemburg
- DK: Dänemark
- SE: Schweden
- NO: Norwegen
- FI: Finnland
- GB: Vereinigtes Königreich, Großbritannien
- IE: Irland
- US: USA, Vereinigte Staaten
- CA: Kanada
- MX: Mexiko
- AR: Argentinien
- BR: Brasilien
- CL: Chile
- CU: Kuba
- RU: Russland
- UA: Ukraine
- BY: Belarus, Weißrussland
- LT: Litauen
- LV: Lettland
- EE: Estland
- RO: Rumänien
- BG: Bulgarien
- RS: Serbien
- HR: Kroatien
- SI: Slowenien
- GR: Griechenland
- TR: Türkei
- IL: Israel
- MA: Marokko
- AU: Australien

## Epoch regions

The states of today a region of `epochs.tsv` covers, where its name does not say it: the poster of the ancestors
draws an epoch on a side when the people of that side were born in one of them. A region whose name contains the
state needs no entry ("Ostdeutschland" covers Deutschland); `*` covers everyone.

- Europa: *
- Österreich-Ungarn: Österreich, Ungarn, Tschechien, Slowakei, Slowenien, Kroatien, Bosnien und Herzegowina, Polen, Ukraine, Rumänien, Italien, Serbien, Montenegro
- Tschechoslowakei: Tschechien, Slowakei
- Jugoslawien: Slowenien, Kroatien, Bosnien und Herzegowina, Serbien, Montenegro, Kosovo, Nordmazedonien
- Sowjetunion: Russland, Ukraine, Belarus, Weißrussland, Republik Moldau, Moldau, Litauen, Lettland, Estland, Georgien, Armenien, Aserbaidschan, Kasachstan, Usbekistan, Turkmenistan, Kirgisistan, Tadschikistan

## Months

- JAN: Januar
- FEB: Februar
- MAR: März
- APR: April
- MAY: Mai
- JUN: Juni
- JUL: Juli
- AUG: August
- SEP: September
- OCT: Oktober
- NOV: November
- DEC: Dezember

## Facts

The facts of the tree by their GEDCOM tag.

- BIRT: Geburt
- BAPM: Taufe
- CHR: Taufe
- CONF: Konfirmation
- FCOM: Erstkommunion
- DEAT: Tod
- BURI: Begräbnis
- CREM: Einäscherung
- OCCU: Beruf
- RESI: Wohnort
- EDUC: Ausbildung
- RELI: Religion
- EVEN: Ereignis
- FACT: Angabe
- MARR: Heirat
- MARB: Aufgebot
- MARC: Ehevertrag
- DIV: Scheidung
- ENGA: Verlobung
- EMIG: Auswanderung
- IMMI: Einwanderung
- NATU: Einbürgerung
- CENS: Volkszählung
- GRAD: Abschluss
- RETI: Ruhestand
- TITL: Titel
- NATI: Herkunft
- PROP: Besitz
- WILL: Testament
- PROB: Testamentseröffnung
- ADOP: Adoption
- WWW: Webseite
- DSCR: Beschreibung
- REFN: Kennung
- ORDN: Ordination

## Details

The lines below a fact by their GEDCOM tag.

- ADDR: Adresse
- TYPE: Art
- NOTE: Notiz
- CAUS: Ursache
- AGE: Alter
- TIME: Uhrzeit
- AGNC: Stelle
- DATE: Datum
- STAT: Status
- RELI: Religion
- PAGE: Fundstelle
- QUAY: QUAY
- TEXT: Wortlaut
- ROLE: Rolle
- EVEN: Ereignis
- PHON: Telefon
- EMAIL: E-Mail
- WWW: Webseite
- SOUR: Quelle
- OBJE: Bild
- PLAC: Ort

## Labels

Short words: names of fields, headings, states.

- unnamed: unbekannt
- and: und
- none: keine
- living.yes: lebend
- living.no: nicht lebend
- living.unknown: unbekannt
- sex.m: männlich
- sex.f: weiblich
- status.proven: belegt
- status.challenged: angefochten
- status.disproven: widerlegt
- status.unrated: nicht bewertet
- status.none: ohne STAT
- quay.3: Primärquelle, stark
- quay.2: Sekundärquelle, mittel
- quay.1: Familienüberlieferung, gering
- quay.0: unsicher
- quay.none: ohne Bewertung
- role.anchor: Anker einer Geschichte
- role.mentioned: nur nennen
- kin.reference: Bezugsperson dieser Liste
- kin.unplaced: nicht eingeordnet
- circle.title: Personen der Geschichte
- circle.mentioned: Nur nennen (weitere Ehepartner)
- circle.counter: Gegenbeweise
- person.kinship: Verwandtschaft
- person.role: Rolle
- person.living: Lebt
- person.sex: Geschlecht
- person.also_known: Auch genannt
- person.call_name: Rufname
- person.short_forms: Kurzform
- person.descent: Abstammung
- person.siblings: Geschwister
- person.family: Familie
- person.children: Kinder
- person.facts: Angaben
- person.notes: Notizen
- person.sources: Belege zur Person
- person.pictures: Bilder
- stoff.title: Stoff
- stoff.anchor: Anker
- stoff.origin: Herkunft
- stoff.reason: Grund
- stoff.persons: Personen
- stoff.note: Hinweis
- stoff.words: Wörter
- stoff.lines: Zeilen
- stoff.dropped: ENTFALLEN
- stoff.superseded: enthält ÜBERHOLT
- reason.rules: Regeln
- reason.people: nennt Personen
- reason.open_chains: offene Fragen der Ketten oben
- sugg.title: Offene Vorschläge der Familie
- sugg.suggestion: Vorschlag
- sugg.id: ID
- sugg.time: Zeit
- sugg.from: Von
- sugg.record: Datensatz
- sugg.kind: Art
- sugg.changed: geändert
- sugg.new: NEUER DATENSATZ
- sugg.deleted: GELÖSCHT
- sugg.points: Recherchepunkte
- sugg.rule: Quellenregel
- sugg.no_line: (keine Zeile geändert)
- sugg.nothing: (nichts)
- sugg.check_claim: Behauptung prüfen
- sugg.check_deletion: Löschung prüfen
- task.status: Handlung: Status-Tags unverändert übernehmen
- task.result: Auskunft: prüfen und einarbeiten
- doc.kind: Dokument: lesen, belegen, zuordnen
- doc.key: Schlüssel
- doc.uploaded_by: Hochgeladen von
- doc.files: Dateien
- doc.linked: Verknüpft
- doc.no_links: keine in den offenen Vorschlägen
- doc.assigned: nein
- ahnen.eyebrow: Aus dem Familienstammbaum
- ahnen.side.father: Vaterseite
- ahnen.side.mother: Mutterseite
- ahnen.born: geboren
- ahnen.baptised: getauft
- ahnen.died: gestorben
- ahnen.buried: begraben
- ahnen.sign.born: *
- ahnen.sign.baptised: get.
- ahnen.sign.died: †
- ahnen.sign.buried: begr.
- ahnen.unknown_person: (unbekannte Person)
- ahnen.father_unknown: Vater unbekannt
- ahnen.mother_unknown: Mutter unbekannt
- ahnen.parents_unknown: Eltern unbekannt
- ahnen.more: weiter im großen Stammbaum
- ahnen.task.archive: Archivanfrage
- ahnen.task.certificate: Urkunde anfordern
- ahnen.task.photo: Foto
- ahnen.task.ask: Nachfragen
- ahnen.task.visit: Besuch
- ahnen.task.read: Lesen
- ahnen.known: Was wir wissen
- ahnen.fig.known: Vorfahren sind bekannt
- ahnen.fig.generations: Generationen zurück
- ahnen.fig.oldest: wurde der oder die Älteste geboren
- ahnen.fig.stories: Geschichten erzählen von ihnen
- ahnen.how_many: Wie viele bekannt sind
- ahnen.col.gen: Gen.
- ahnen.col.who: Wer
- ahnen.contents: In diesem Heft
- ahnen.glance: Der Baum auf einen Blick
- ahnen.glance.what: die ersten Generationen; alle zeigt das große Stammbaum-Blatt
- ahnen.stories: Deine Geschichten
- ahnen.words: Wörterbuch
- ahnen.register: Personenregister
- ahnen.questions: Fragen an die Familie
- ahnen.questions.what: wo ihr helfen könnt
- ahnen.key.proven: Eltern und Kind belegt
- ahnen.key.supposed: vermutet, noch nicht belegt
- ahnen.key.unknown: unbekannt
- ahnen.era: Zeitbild
- ahnen.era_mark: Z
- ahnen.story: Geschichte
- ahnen.places: Orte
- ahnen.further: Weiterlesen
- ahnen.sources: Zum Nachlesen
- ahnen.words.in: in
- ahnen.col.nr: Nr.
- ahnen.col.name: Name
- ahnen.col.life: Lebensdaten
- ahnen.col.places: Orte
- ahnen.col.job: Beruf
- ahnen.col.line: Linie
- ahnen.questions.direct: An dich und deine Eltern
- ahnen.questions.ancestral: Offen bei deinen Vorfahren
- ahnen.q.for: für
- ahnen.q.about: betrifft
- ahnen.q.why: Warum:
- ahnen.q.ways: Möglich über:
- ahnen.q.or: oder:
- ahnen.tree_label: Stammbaum der Vorfahren
- ahnen.legend.proven: Eltern und Kind: belegt oder nicht angezweifelt
- ahnen.legend.unknown: Noch unbekannt

## Phrases

Sentences and patterns. What stands in braces is filled in by the tool.

- date.about: ca. {date}
- date.calculated: errechnet {date}
- date.before: vor {date}
- date.after: nach {date}
- date.from_to: von {from} bis {to}
- date.from: ab {date}
- date.to: bis {date}
- date.between: zwischen {from} und {to}
- date.day_month_year: {day}. {month} {year}
- date.month_year: {month} {year}
- date.day_month: {day}. {month}
- date.numeric: {dd}.{mm}.{yyyy}
- quote: „{text}“
- kin.of: {kin} von {name}
- kin.married_in: {kin} · {spouse} von {name}
- kin.married_in_as: {kin} · {spouse} von {name} ({relation})
- kin.through: {kin} · über {name}
- origin.family: So erzählt man es in der Familie.
- origin.year: , {year}
- origin.remembered.one: So erinnert es {who}{when}.
- origin.remembered.many: So erinnern es {who}{when}.
- origin.mixed.one: Manches darin erzählt {who}{when}.
- origin.mixed.many: Manches darin erzählen {who}{when}.
- note.picture: *Bild: {text}*
- note.video: *Video: {text}* {url}
- material.title: Geschichte über {ids}
- circle.intro: Erzeugt aus `tree/family.ged` (tools/material.go). Alles über eine Person: `personen/<ID>.md`.
- circle.born: * {event}
- circle.died: † {event}
- circle.died_unknown: † (Datum unbekannt)
- circle.living: lebt: {status}
- circle.married: @{id}@ {name}, verheiratet mit @{via}@ {via_name}
- circle.counter_intro: Nicht als Tatsache erzählen, nur in raetsel oder legende (knowledge/EVIDENCE.md §4a).
- counter.parentage: @{id}@ {name}: Elternschaft von {parents} (Familie @{family}@) ist widerlegt (STAT DISPROVEN).
- counter.person: @{id}@ {name} ({kind}), in Familie @{family}@ mit {members}.
- person.parents: Eltern: {parents}, Familie @{family}@ · Abstammung: {status} ({stat})
- person.parents_other: Weitere Elternangabe: {parents}, Familie @{family}@ · {stat}
- person.parents_refuted: WIDERLEGTE Elternangabe (nicht als Tatsache erzählen): {parents}, Familie @{family}@ · STAT DISPROVEN
- person.married_to: verheiratet mit {name}
- fact.refuted: WIDERLEGT: {fact}
- fact.refuted_note: GEGENBEWEIS (knowledge/EVIDENCE.md §4a): diese Angabe ist widerlegt, nicht als Tatsache erzählen.
- detail.quay: QUAY {n} ({word})
- detail.file_missing: (Datei fehlt)
- detail.coordinates: (Koordinaten {lat} {lon})
- place.event: {what} {who}
- place.event_dated: {what} {who} {date}
- place.more: {text} und {n} weitere
- reason.name: Name: {word}
- reason.place: Ort: {word}
- reason.job: Beruf: {word}
- stoff.intro: Auszug aus RAW-MATERIAL.md (N), PROOF-CHAINS.md (K, KO = offene Ketten), CONTRADICTIONS.md (W) und TIME-PICTURES.md (Z):\nnur, was diese Personen nennt (Grund in der Tabelle). Absätze zu anderen Linien sind ausgelassen.\nÜBERHOLT und ENTFALLEN sind markiert: alter Stand, nicht erzählen. „Zeilen“ sind Zeilen dieser Datei (Read mit offset/limit).
- stoff.dropped_warning: ACHTUNG: ENTFALLEN – dieser Abschnitt gilt nicht mehr; nur als überholten Stand lesen.
- stoff.superseded_warning: ACHTUNG: enthält ÜBERHOLT-Vermerke. Was in [ÜBERHOLT am …: …] steht, ist der alte Stand und gilt nicht mehr.
- stoff.left_out: {n} Absätze zu Personen außerhalb des Personenkreises ausgelassen
- stoff.status: Status {status}
- sugg.intro: Erzeugt von `make suggestions` (nicht von Hand ändern, wird bei jedem Lauf neu geschrieben).\nAblauf: AGENTS.md, Abschnitt „Vorschläge der Familie“. Erledigte IDs: `make suggestions-done IDS="…"`.
- sugg.none: Keine offenen Vorschläge.
- sugg.count.one: {n} offener Vorschlag.
- sugg.count.many: {n} offene Vorschläge.
- sugg.no_change: Keine inhaltliche Änderung gefunden, nur Reihenfolge oder Leerraum. Nichts zu prüfen, nur als erledigt melden.
- sugg.task_upload: {kind}: {label}, hochgeladene Antwort zu einer Aufgabe: {file}. Die Datei liegt in data/media/aufgaben/ der App; in die eigenen Medien übernehmen und den Weg in FILE anpassen.
- sugg.doc_link: {kind}: {label}, Verknüpfung mit dem hochgeladenen Dokument {doc} (Vorschlag {id}); mit dem Dokument prüfen und einarbeiten
- sugg.rule_doc: Verknüpfung eines hochgeladenen Dokuments: keine eigene Quelle, sie wird mit dem Dokument geprüft (stimmt die Person, die Aufgabe?) und mit ihm eingearbeitet (AGENTS.md §5a, „Dokumente der Familie“).
- sugg.rule_status: Nur Status-Tags einer Aufgabe (_WT_USER STAT _SENT _CDATE _FAIL _WAY _UPDT): ohne Quellenprüfung unverändert ins GEDCOM übernehmen (AGENTS.md §5a).
- sugg.rule_claim: Die Aussage ist selbst eine Quelle: SOUR „Mündliche Auskunft {who}, {date}“, QUAY 1. Widerspricht sie Belegen, kommt sie als NOTE dazu, nicht still in die Daten (Gegenbeweis nach knowledge/EVIDENCE.md §4a).
- point.task: {kind}: {label}, _TODO „{task}“: {old} → {new}
- point.new: {verb}: {label}, {tag} neu: {value}
- point.value: {verb}: {label}, {tag}: {value}
- point.removed: {verb}: {label}, {tag} entfällt (bisher: {value})
- point.changed: {verb}: {label}, {tag}: {old} → {new}
- doc.rule: Das Dokument ist selbst die Quelle: lesen, eine eigene SOUR mit QUAY nach Inhalt anlegen und an die richtigen Personen hängen. Den `1 _UPL`-Block (Schlüssel, wer, wann) und den FILE-Pfad unverändert übernehmen, sonst findet „Meine Dokumente“ das Dokument nicht. `_STAT unassigned` erst löschen, wenn das Dokument richtig zugeordnet ist. Rückfrage an den Hochladenden: neue `_TODO` mit `_FOR` und `2 OBJE` auf das Dokument (AGENTS.md §5a, „Dokumente der Familie“).
- doc.at_task: Aufgabe „{task}“ bei {at}
- doc.link: {where}, Vorschlag {id}
- doc.files_where: {files} (nach `make media` in scratchpad/facsimiles/uploads/)
- doc.unassigned: ja (niemand gewählt; die Verknüpfung an die eigene Person des Hochladenden ist vorläufig)
- ahnen.title: Die Vorfahren von {name}
- ahnen.stand: Stand: {date}
- ahnen.child_of: {child} von {parents}
- ahnen.parents_married: die Eltern sind {married}
- ahnen.married: verheiratet {event}
- ahnen.event: {date} in {place}
- ahnen.in: in {place}
- ahnen.born_name: geb. {name}
- ahnen.married_name: verh. {name}
- ahnen.known_of: {known} von {all}
- ahnen.generation: {n}. Generation
- ahnen.about_year: um {year}
- ahnen.family_of: die Familie von {name}
- ahnen.line_of.m: {person} und seine Vorfahren
- ahnen.line_of.f: {person} und ihre Vorfahren
- ahnen.line_of.u: {person} und die Vorfahren
- ahnen.see_number: siehe Nr. {n}
- ahnen.countries: Die Orte, an denen sie geboren wurden und starben, liegen heute in {countries}.
- ahnen.lines: Die Linien der Großeltern: {lines}.
- ahnen.supposed.one: An einer Stelle ist eine Verbindung zwischen Eltern und Kind nur vermutet, noch nicht durch ein Papier belegt; der Baum zeigt sie rot gestrichelt.
- ahnen.supposed.many: An {n} Stellen ist eine Verbindung zwischen Eltern und Kind nur vermutet, noch nicht durch ein Papier belegt; der Baum zeigt sie rot gestrichelt.
- ahnen.contents.stories: {n} Geschichten, der Zeit nach
- ahnen.contents.words: {n} Wörter aus den Geschichten
- ahnen.contents.register: alle {n} Vorfahren mit Ahnennummer
- ahnen.glance.intro: Die ersten {n} Generationen. Den ganzen Baum mit allen {all} Generationen zeigt das große Stammbaum-Blatt.
- ahnen.part: Teil {n}
- ahnen.stories.intro: Geschichten von deinen Leuten: deinen Vorfahren, ihren Geschwistern, deiner eigenen Familie. Sie stehen in der Reihenfolge der Zeit, so wie man sie in der App nacheinander liest. Dazwischen erklären **Zeitbilder** ({mark}), was damals in der Welt los war. Gepunktet unterstrichene Wörter stehen hinten im Wörterbuch.
- ahnen.words.intro: Wörter aus den Geschichten, die man heute kaum noch kennt. Die Zahl sagt, in welcher Geschichte sie vorkommen.
- ahnen.register.intro: Alle bekannten Vorfahren, Generation für Generation, mit ihrer Ahnennummer: der Vater hat die 2, die Mutter die 3; der Vater von Nummer n hat 2n, die Mutter 2n + 1. * geboren, get. getauft, † gestorben, begr. begraben. Orte stehen mit ihrem heutigen Namen.
- ahnen.supposed_link: Verbindung zu {child} vermutet
- ahnen.questions.intro: Hier fehlt noch etwas. Wer eine Antwort weiß, ein Papier oder ein Foto hat, hilft dem ganzen Stammbaum. Kleine Antworten genügen; auch „weiß ich nicht“ ist eine Antwort.
- ahnen.questions.anyone: Dabei kann jede und jeder aus der Familie helfen.
- ahnen.key.number: Die kleine Zahl ist die Ahnennummer (siehe Personenregister).
- ahnen.poster.summary: {known} Vorfahren in {generations} Generationen
- ahnen.poster.oldest: , die ältesten geboren um {year}
- ahnen.legend.person: Eine Person: Name, Geburtsname, Lebensjahre, Geburtsort (heutiger Name), Beruf
- ahnen.legend.supposed: **Vermutet, noch nicht belegt:** vieles spricht dafür, aber kein Papier bestätigt es
- ahnen.legend.note: Die kleine Zahl auf jeder Karte ist die Ahnennummer: der Vater hat die 2, die Mutter die 3; der Vater von Nummer n hat 2n, die Mutter 2n + 1. Die Jahre über den Spalten und die Zeitbalken darunter sind grob: Sie zeigen, wann die Menschen einer Generation ungefähr geboren wurden und welche Zeiten sie erlebten.
- transcript.head: {file} ({seconds} s, {language}): automatische Abschrift, auf diesem Rechner gemacht ({model}, {date}), ungeprüft.
- transcript.family: Die Familie prüft sie, bevor sich eine Angabe auf sie stützt; der geprüfte Wortlaut liegt daneben als {checked}.
- transcript.unsure: [?] hinter einem Wort: Das Modell ist sich bei ihm nicht sicher (Wahrscheinlichkeit unter {threshold}).
- transcript.readings: [? a | b]: Die Aufnahme wurde {count}-mal gehört ({passes}; plain: wie aufgenommen, clean: Störgeräusche herausgefiltert), und hier weichen die Durchläufe voneinander ab; a ist die Lesart des sichereren, – heißt, es wurde nichts gehört.

## Format words

The words of the data format that the family sees in its app: the labels of a chain and its status, the marks in
notes, the type of a refuted statement and of the notes the tools write, the parts of a task's note. The research
writes them in this language, and the tools write theirs in it. Whatever is read in a family's files is accepted
in the words of every language pack, so a file may hold another language's words; `cd tools && make words` puts a
folder's files into its own. A task's note is read in one language: the one most of its headings are in.

- chain.status: Status
- chain.asof: Stand
- chain.people: Personen
- chain.links: Glieder
- chain.says: Sagt wörtlich
- chain.says_index: Sagt (Index)
- chain.facsimile: Faksimile
- chain.connection: Verbindung
- chain.rejected: Verworfen
- chain.would_fall: Würde kippen, wenn
- chain.open: Offene Ketten
- chain.dropped: entfallen
- status.proven: BELEG
- status.indication: INDIZ
- status.refuted: WIDERLEGT
- status.open: OFFEN
- mark.superseded: ÜBERHOLT
- mark.superseded_on: ÜBERHOLT am
- mark.check: ZU PRÜFEN
- mark.helper: HILFSPERSON
- type.refuted: Widerlegte Angabe
- type.chain: Beweiskette
- type.document: Forschungsdokument
- type.story: Geschichte
- source.oral: Mündliche Auskunft
- task.why: Warum
- task.to: An
- task.subject: Betreff
- task.text: Text
- task.enclose: Beilegen
- task.after: Danach
- task.alternative: Alternativ
