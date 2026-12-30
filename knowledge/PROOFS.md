# Proof patterns and contradiction mechanisms

> Experience from a real piece of research (December 2026), generalised: it contains nothing about the family it was
> learnt from. Portals and offices change their interface, prices, holdings and rules; observations therefore carry
> their date. Whoever experiences it differently adds it here (with a date).

Basis: well over a hundred closed and open proof chains and about forty documented contradictions from the research of one family, revised several times.

The assessment of sources (QUAY 0 to 3, STAT PROVEN/CHALLENGED/DISPROVEN, counter-evidence in the data) is not repeated here. This document shows how it was applied in chains.

---

## Structure of a proof chain

A proof chain records one single result so that it can be cited later without proving it again. The narrative, the contradiction analysis and the assessment of sources are kept in separate documents; the chain refers to them.

### Parts of the file

- **Head:** definition of the four statuses, abbreviations for paths and volumes, a note on where things are kept.
- **Table of contents:** number, result in one sentence, status. Grouped by family line. Numbers are assigned in the order of creation and never reused; the order in the file follows the line. Chains that lapsed stay as "(entfallen, date)" (lapsed, date), so that references do not lead nowhere.
- **Count line:** number per status, with the earlier wording in ÜBERHOLT brackets (ÜBERHOLT = superseded).
- **Chains**, according to the template below.
- **Open chains:** a table with the columns "question", "what is available", "missing link". The missing link names the concrete document and the place where it ought to be (archive, holding, volume, image area, Standesamt (civil registry office)). Answered rows are struck through and marked "ÜBERHOLT, BEANTWORTET" (superseded, answered) with a reference to the new chain, not deleted.
- **Appendix:** places in other files that no longer match the current state (see the section "Errors that repeated").
- **Clean-up log:** for each appendix item the decision with its reason and the strongest source; separately "still open or not decidable", and a list of the places in the main file that are to be changed, with record identifier and new wording (the assistant does not change the main file itself).

### Template of a chain (example entirely invented)

```markdown
## K1. Johann Muster, Töpfer in Ort A, ist der am 12.3.1815 in Ort A getaufte Sohn des Georg Muster und der Anna geb. Beispiel.
Status: ~~INDIZ, stark~~ BELEG (Gleichsetzung Täufling 1815 = Bräutigam 1840) [ÜBERHOLT am 15.3.2030: Sterbeeintrag, Glied 5] / BELEG, Fehlanzeige (kein weiterer lebender Johann Muster im Taufbuch Ort A 1810–1820; der Täufling 1813 starb 1814) · Stand: 15.3.2030
Personen: Johann Muster, Georg Muster, Anna Beispiel, Maria Probe
Glieder:
1. Taufbuch ev. Kirchengemeinde Ort A 1800–1830, Archiv X, Bild 45, Eintrag 12 (QUAY 3, am Bild gelesen)
   Faksimile: ablage/ort-a-taufen-1815-nr12.png
   Sagt wörtlich: „Den zwölften März … Johann, ehelicher Sohn des Töpfers Georg Muster und der Anna geb. Beispiel; Paten: …“
2. Trauungsbuch Ort B 1840, Eintrag 7, nur Index (QUAY 2). Faksimile: keins.
   Sagt (Index): „Johann Muster, 25, Töpfer, ⚭ 4.5.1840 Maria Probe; Vater Georg Muster, Ort A“
3. Taufbuch Ort A 1810–1820, Namensverzeichnis unter M und alle Einträge Muster Seite für Seite gelesen.
   Sagt: zwei Johann: Eintrag 1813 (Vater Peter Muster) und Eintrag 1815 (Glied 1). Kontrollprobe: der Eintrag der Nachbarfamilie Probe wird am selben Verzeichnis gefunden.
4. Sterbebuch Ort A 1814, Eintrag 3 (am Bild)
   Sagt wörtlich: „Johann Muster, 1 Jahr, Sohn des Peter Muster“
5. [Nachtrag 15.3.2030] Sterbebuch Ort B 1880, Eintrag 19 (am Bild)
   Sagt wörtlich: „Johann Muster, Töpfer, 65 Jahre, geboren in Ort A, Sohn des † Georg Muster und der † Anna geb. Beispiel“
Verbindung: Glied 1 ↔ 2: Vorname, Vater Georg, Vaterberuf Töpfer, Ort A; Alter 25 im Jahr 1840 ergibt 1814/15. Glied 3 ↔ 4: der andere Johann (1813) starb 1814. Glied 5 nennt beide Eltern und den Geburtsort und schließt die Lücke zwischen Taufe und Trauung (Brückendokument).
Verworfen: Täufling 1813 als Bräutigam (starb 1814, Glied 4). Herkunft aus Ort C laut einem Online-Baum: kein Eintrag, Baum ohne Quellen (QUAY 0). Der erste Bericht, die Eltern seien „wahrscheinlich Georg und Anna“: Schluss aus dem Index, vor Glied 5.
Würde kippen, wenn: das Trauungsbild von 1840 (bisher nur Index) einen anderen Vater oder einen anderen Herkunftsort nennt [ÜBERHOLT am 2.3.2030: Bild gelesen, nennt Vater Georg]; wenn ein zweiter Johann Muster mit Vater Georg im Nachbarort Ort D getauft wurde (nur für die Fehlanzeige).
Offen: Trauung der Eltern; Todestag des Vaters.
Nachtrag 2.3.2030: Trauungsbild gelesen; Eintrag lautet „Johann Muster, Töpfer zu Ort A, Sohn des Töpfers Georg Muster daselbst“; Mutter nicht genannt; Glied 2 jetzt am Bild.
```

Key to the structure words. A family writes its chains in its own language, the structure words included: those the tools and the app read (Status, Stand, Personen, the four status words, Glieder, Verbindung, Verworfen, Würde kippen, wenn, Sagt wörtlich, Sagt (Index), Faksimile) have their word for each language in `tools/lang/<code>.md`, "Format words". The German words below are the German template, and these are the meanings of the words in it:

| Structure word | Meaning |
|---|---|
| `## K1.` | the heading: the number and the citable statement of the chain |
| `Status:` | the status of the statement and the date of the state (`Stand:`) |
| `Personen:` | the persons of the chain |
| `Glieder:` | the links: the numbered pieces of evidence (`Glied 1`, `Glied 2`, …) |
| `Faksimile:` | the file with the image of the entry, or "keins" (none) |
| `Sagt wörtlich:` | says verbatim: the wording read on the image, in the original language |
| `Sagt (Index):` | says (index): the wording of an index hit, not read on an image |
| `Sagt:` | says: a finding that is not a quotation (here the result of reading a whole register) |
| `Verbindung:` | the connection: which features agree from link to link |
| `Verworfen:` | rejected: alternative readings, claims and earlier assumptions, with the reason |
| `Würde kippen, wenn:` | would tip if: the concrete find that would overturn the statement (the tipping point) |
| `Offen:` | open: what is missing, without influence on the statement |
| `Nachtrag` | addendum: an addition with a date, appended and never replacing |

Other German words in the example: *Fehlanzeige* (negative finding), *Kontrollprobe* (control probe), *Brückendokument* (bridge document), *Taufbuch* (baptism register), *Trauungsbuch* (marriage register), *Sterbebuch* (burial or death register), *Täufling* (the person baptised), *Bräutigam* (bridegroom), *Paten* (godparents), *Namensverzeichnis* (name index of a register), *am Bild gelesen* (read on the image). The four status words, in German (each language pack has its own, "Format words"): BELEG (documented: read on the image or the original), INDIZ (clue: index, someone else's tree, family statement, or inference from several traces), WIDERLEGT (disproved) and OFFEN (open: not decided). "INDIZ, stark" means a strong clue.

How a reader uses the template: the title is the citable statement. Status and date of the state show at a glance what holds and since when. Each link stands for itself and can be checked. "Verbindung" is the reasoning, "Würde kippen, wenn" is the test of one's own statement.

### The individual fields and what they do

- **Statement (title):** one complete sentence with person, event, place and date. Negations ("X is not Y", "negative finding in holding Z") and attributions ("this event belongs to the other person") are statements too. The statement is so narrow that it can be wrong.
- **Status:** one of the four statuses, for mixed statements one per part. In brackets it says what carries or limits the status ("index only", "only source is oral, but unambiguous in it", "on the basis of clues; final only with …"). Then the date of the state.
  **The status line is read by programs**, so it is kept current. The app shows the first status of the head line. The check of the stories reads the last status line of the chain (an addendum may give the status anew in a line of its own, `Status jetzt: BELEG`; bring the head line up to it in the same change, two chains had drifted apart from their addenda) and leaves out what the line marks as superseded: a status struck through (`~~INDIZ~~`) and a bracket that begins with the mark (`[ÜBERHOLT am …: …]`). A story on a chain that is not documented needs a word of doubt (an error). A story on a chain that is documented **in part** (`BELEG (…) / INDIZ (…)`) gets a warning that names the part that is not: a program cannot tell which part a story tells. Where stories rest on the documented part alone, **give the other part a chain of its own**: the story then anchors a chain that is documented throughout, and the open question keeps its own tipping point. A part that is a person's account of themselves (a CV, an autobiography) is such a chain of its own: every sentence that uses it says who claims it (rule of 30 December 2026, after the stricter check stopped an import over six chains read wrongly and two read rightly).
- **Commit(s)** (left out of the template): a reference to the change in the data that triggered the chain; this way a jump in status can be traced back.
- **Personen:** all persons of the chain, including those deliberately not taken into the tree ("not in the tree, deliberately") and helper persons for disproved edges.
- **Glieder (links):** numbered pieces of evidence. For each link: where it was found (archive or portal, book, year, entry, image or recording), the grade of assessment, a note on the facsimile or "keins", then "Sagt wörtlich" in the original language with [?] for uncertain readings. "Sagt (Index)" and "Sagt wörtlich (am Bild)" are told apart. Links added later keep being numbered on and are marked with a date.
- **Verbindung (connection):** which features agree from link to link. Split into "Verbindung (Fund)" (positive agreement) and "Verbindung (Ausschluss)" (incompatibility with the rival candidate). One's own inferences carry marks such as [Schluss] (inference), [Deutung] (interpretation), [Vermutung] (conjecture), [ALLGEMEIN] (general: background knowledge, not from the sources), [ZU PRÜFEN] (to be checked).
- **Verworfen (rejected):** alternative interpretations, common claims from family tradition, literature and the internet, and one's own earlier assumptions, with a note of when and by what they were withdrawn. This prevents the same trail from being checked a second time.
- **Würde kippen, wenn (would tip if):** the concrete find that would overturn the statement. See the section "Tipping points".
- **Offen (open):** what is missing, with where it can be found, but without influence on the statement.
- **Nachträge (addenda):** appended, never replacing. They carry a date and, where it matters, a mark such as "zweiter Stand" (second state), "KIPPUNKT" (tipping point), "GEGENBEWEIS UND NEUER KIPPUNKT" (counter-evidence and new tipping point). What is superseded is marked with `~~struck through~~` and `[ÜBERHOLT am date: früher stand hier „…“; jetzt …]` (superseded on date: formerly it said "…" here; now …).

### Good and weak chains

A good chain shows:

- One statement per chain. Whoever asserts reading, identification and kinship in one sentence gets one status for things that are supported with different strength. Better to split, or to write the status per part.
- The load-bearing link read on the original; index, census sheet, tree and memory support but replace nothing. Where only the index is available, it is said in the status, in the link and in the tipping point.
- Verbatim quotations in the original language and references down to the level of the entry, so that a third person can look it up in minutes.
- A connection that names features (name, date, age, place, occupation, house number, godparents, parents' names) and says which links it connects. A "same name" is not a connection.
- A negative finding with the extent of the holding, the period, the spelling variants checked and a control probe.
- A concrete, testable tipping point and an open list that tells the next worker where to look.
- Everything rejected left standing, including one's own errors.
- Addenda that check themselves for logic (a report wrote that a new find "decides" a question; the addendum established that this holds only under an assumption which is itself open).

A weak chain shows:

- A load-bearing link only as index, text recognition, online tree or memory, but status BELEG.
- A connection from name and place alone, for a name that occurred several times in the village.
- "Würde kippen, wenn: –" although essential links are unread; or a tipping point so vague ("if someone finds something different") that nothing can test it.
- A negative finding without a control probe, or searched with only one spelling.
- Several statements under one status.
- Reasoning that was not carried along after an addendum: the head line says "GED is still on CHALLENGED" although the record had already been switched; "the marriage window was placed after the birth of the children" although the parents had married twenty years before the birth.
- Several copies of the same source counted as "confirmed several times".
- A report that words an inference as a finding.

---

## Proof patterns

The following forms of inference came back in the chains again and again. For each it says when it holds, when it does not and what status it produced in practice. Source examples are kept neutral.

### 1. Identity of a person across two independent entries

**Inference:** Two entries from different registers or years concern the same person because several details agree at once.

**Holds when:** at least first name, birthday or age, and place agree, at least one further feature is added (both parents, occupation, wife, a rare sequence of first names, the same house) and a rival candidate in the holding is excluded. An exactly matching birthday and birthplace for a name that is not common were enough for the person in the chains, even if no document names both entries together.

**Does not hold when:** only name and place fit, the name occurs several times in the village, the age agrees only roughly or the features come from a single copied tree.

**Status:** BELEG (documented: read on the image or the original) when birthday, place and parents are read on the image; INDIZ, stark (clue, strong) for a rare name, fitting age and place, but without a document that names both sides; INDIZ (clue) for name and place. A sentence often found in the chains: "For the full proof a document with both spellings is missing."

### 2. Bridge document

**Inference:** A document that names the birth data, birthplace and parents of a person (marriage register, Sterbeeintrag (death entry), Konfirmationsbuch (confirmation register)) connects the early Taufeintrag (baptism entry) with the later life.

**Holds when:** the document is read on the original and several details in it coincide with the Taufeintrag. A Heiratsurkunde (marriage certificate) with birthday, birthplace, names of both parents and the note "mother deceased" resolved a whole INDIZ identification in one chain; the earlier doubt ("the baptism names neither the later place of residence nor the wife") was left standing as ÜBERHOLT (superseded).

**Does not hold when:** the entry rests on information from a late informant (a Sterbeeintrag after decades) and collides with contemporary entries.

**Status:** BELEG; in a conflict with contemporary entries the contemporary one prevails (see pattern 14).

### 3. Parentage via a Trauung entry giving the parents, plus the Taufe

**Inference:** The Trauungseintrag (marriage entry) says "son/daughter of A and B" (often with the remark "deceased"), the Taufeintrag of a person of the same name names the same parents; the age according to the Trauung and the year of the Taufe fit.

**Holds when:** the Trauung is read on the image and the parents' names agree with the Taufe (even only as an index), the age fits within one to two years and no second child of the same name in the same place comes into question. One chain graded it BELEG this way, but named "Taufe image only index" explicitly as its tipping point and later extended it to the image.

**Does not hold when:** the Trauungsbücher of a period do not name parents (many forms do not; one range of a decade was explicitly excluded as "Trauungsbuch without a parents' column"), or when only the father or only the mother is named.

**Status:** BELEG; with only one parent and a fitting age INDIZ, stark.

### 4. Parentage via household, house number and siblings' names

**Inference:** The person belongs to a household because house number, siblings' names, the mother's maiden name and a godparent's name fit the family's memories.

**Holds when:** several independent features coincide (house, at least two siblings' names, a godmother, the mother's maiden name in a tradition, the number of living children).

**Does not hold when:** the person himself or herself is missing from the household document (census sheet) because he or she lived elsewhere, and no Taufeintrag or birth register is available. Then it stays a plausibility without a document for the person.

**Status:** INDIZ; the edge in the tree as "questionable" (CHALLENGED), naming the missing document. A chain of this kind names as its tipping point exactly the Taufbuch or the state birth register that is missing.

### 5. Siblings via common parents

**Inference:** Two baptised children are siblings because both entries name the same parents, the same origin and the same godmother.

**Holds when:** the parents' names agree in all entries and at least one further feature (godmother, place of origin, the father's occupation) is added. With an interval of about 15 months, the same pair of parents and a name register that lists only these two entries under the family name, it was BELEG.

**Does not hold when:** several couples of the same names live in a parish, or when the inference jumps to another generation ("these brothers are the sons of that man who later married in another village"): the brotherhood stays BELEG, the identification of the brothers with the known men INDIZ.

**Status:** BELEG (brothers) / INDIZ (identification with later persons). A chain on this states explicitly: "no persons and no edge, because even the step to the starting man is not proved."

### 6. Completeness of a series of children via name register and counting numbers

**Inference:** All Taufen of a family in a period are captured, because every line of the name register under the family name is assigned to an entry and a household.

**Holds when:** every register line has been viewed and assigned, households have been separated by father, occupation and mother, and the count ("1st, 2nd, … child of the mother's first marriage") runs without a gap. A Taufbuch that numbers the children of one mother consecutively proves that it was one mother, even if her name in the entry is sometimes wrong, sometimes right.

**Does not hold when:** the name register begins later than the period or further children may have been baptised in the neighbouring parish.

**Status:** BELEG for the children of this household; INDIZ for the assignment of the remaining Taufen to other households without a parents' statement in the entry.

### 7. Exclusion via dates of life

**Inference:** The alleged connection is impossible because dates of life, places or generations do not fit together.

**Holds when:** the exclusion rests on hard data: year of birth, parents' names and place of origin of the candidate differ from those of the person sought; the only brother of a famous bearer of the name died as a child and childless, so a "nephew" cannot exist; an event lies decades before the event from which the tradition derives it; proof of residence lies after the alleged day of death.

**Does not hold when:** only one spelling differs or the data are transmitted imprecisely (ages from newspapers, rounding).

**Status:** WIDERLEGT (disproved). Where the exclusion rests on clues of several kinds but the proof from a document of the person himself or herself is missing: "WIDERLEGT (auf Indizienbasis; endgültig erst mit Taufe oder Sterbeurkunde)" (disproved on the basis of clues; final only with Taufe or death certificate).

### 8. Exclusion by the death of the rival candidate

**Inference:** The candidate cannot be the father (or the person), because he was buried before the event, or because in the same entry that would have to name him his death is not noted, while the same pastor marks other fathers as deceased.

**Holds when:** the scribe demonstrably notes "deceased" systematically (same pastor, same page) and the Begräbniseintrag (burial entry) gives name, age and origin.

**Does not hold when:** several men of the same name were buried in the same year. In one case four burials of the same name stood in the index for one year; the exclusion then applies only to the one whose age and origin fit the entry.

**Status:** WIDERLEGT for the one excluded. The follow-up question whether the baptised child himself was still alive remains a question of its own with its own tipping point ("Sterbebuch of the following years shows the baptised child as dead").

### 9. Exclusion via a holding searched completely, with a control probe

**Inference:** A person or an event is not in the holding.

**Holds when:** (a) the holding is named by period, parish and part-volume, (b) every page has been read or the register has been gone through without a gap, (c) spelling variants were searched too (a family name with a double spelling, similar sounds), (d) a control probe shows that the method of reading or searching finds entries that are there: a neighbouring name, a known entry on the same page, a relative, a child of the same family who demonstrably stands in the same book, or the same register finds other Taufen of the same page.

**Does not hold when:** only the full-text search or the text recognition was consulted (a negative finding of the machine is no negative finding), the page count on the image is not confirmed, parts were only "seen in overview" (then the unread pages stand explicitly in the tipping point), or the search used only one spelling.

**Status:** BELEG (negative finding) for the holding and period, never for the person in general. The sentence of the chain then reads "not in register X, volumes A to B", not "did not die".

### 10. Exclusion of a group by a counter-test on neighbours

**Inference:** Whoever is absent from a list in which members of the same group appear who actually died did not die (here: death in an institution).

**Holds when:** the list documents the death (notices of departure), a number of members of the same group demonstrably stand in it (control probe), the file cover of the person sought shows the field "death notice" empty, and a second source documents the whereabouts after the cut-off date (transport list, list of skilled workers).

**Does not hold when:** the third, publicly viewable directory (a memorial site with a few hundred entries) is missing: this link was marked "weak".

**Status:** WIDERLEGT for the thesis "died there"; the question "what happened later" stays OFFEN (open) in a row of its own in the open chains.

### 11. Negative finding as a statement about the source, not about the person

**Inference:** A route does not lead to the goal because the holding is missing, not preserved or not online.

**Holds when:** several independent bodies deny the holding (archive holdings list with a gap, negative list of a central office, portal catalogue), closure periods (Sperrfristen) and the portal's denomination argue against the route, and the last reachable year of the portal has been checked (control probe: the last image of a nearby volume).

**Does not hold when:** the gap stands only on an index card or the volume might exist elsewhere; hence the tipping point "the volume turns up elsewhere".

**Status:** BELEG (negative finding). The chain always ends with the alternative route ("Standesamt of the place of death").

### 12. Narrowing down an immigration (terminus post and ante quem)

**Inference:** A family moved into the place between date A and date B.

**Holds when:** A is an entry read on the image that names the earlier place of residence ("farmhand at place X"), B is an entry in the new place (Taufe of a child) and the marriage register of the new place does not list the name in the meantime (control probe); to this come occupations that change in the new place (journeyman, later master). Adressbücher (address directories) also give a window: the edition of one year without an entry, the next edition with an entry; the immigration then lay between the two editorial deadlines. The editorial deadline itself was only assumed, not checked on the volume.

**Does not hold when:** the register begins only after the immigration: a name register of burials that begins decades later proves nothing for the time before.

**Status:** BELEG for the window if both limits are read; INDIZ if one limit is an estimate or a purchase date at second hand. A local chronicle ("since about year X") is put beside the window as a statement without a source, not counted into it.

### 13. Time window for death or life from signs of the time

**Inference:** A person was still alive on one date and died before another.

**Holds when:** both limits come from documents that name the person ("in memoriam" note, death notice).

**Does not hold when:** the lower limit comes from a co-authorship (a co-author does not prove that the person was alive on the day of dating), or the upper from a commemorative volume.

**Status:** INDIZ (window).

### 14. Closeness in time before lateness: a contemporary entry, a plurality of entries of the same kind

**Inference:** Where statements differ (maiden name, birth date, a parent's name) the contemporary entry prevails, especially if several contemporary entries agree.

**Holds when:** the differing entry arose after decades and rests on information from the informant (Sterbeeintrag, Trauung of the grandchildren's generation), several contemporary entries agree and the differing name is explained as a neighbouring line or a common name.

**Does not hold when:** the differing entry is likewise contemporary but rests on hearsay. Then both stay.

**Status:** The evidence for the contemporary version holds (BELEG); the differing version stands beside it as "CHALLENGED" or "Widerlegte Angabe". In one case the mother's name was the same three times in contemporary entries and different once 50 years later; the first name in the late entry remained an open riddle, "where did it come from?"

### 15. Identity with a common name: a second feature

**Inference:** In a place where the same name occurs several times (a Roman numeral in the name as a sign), only a second feature decides.

**Holds when:** statement of parents, spouse, exact birth date, house or occupation fit.

**Does not hold when:** the entry gives only name and place, or when "only one in the holding" has been checked only in the index.

**Status:** INDIZ. Added to it the explicit list of namesakes, which stands as "Verworfen" in the chain so that nobody checks the namesakes again ("NAMENSVETTER" is also a label for records created only in order to be rejected).

### 16. Identification via house number, occupation and godparents (household continuity)

**Inference:** The same head of household appears over decades because first name, station, place and recurring godparents agree.

**Holds when:** the same godparents appear over 20 years in several Taufen, the station ("potter", "farmer") and the place stay the same and no second man of the same name appears in the material read. A career (journeyman, later master) and the same street in the Konfirmationsbuch and the Adressbuch carried a sequence of addresses as BELEG.

**Does not hold when:** an entry is missing that explicitly names the second marriage as the continuation of the same man.

**Status:** INDIZ, stark ("there is no remark of kinship, hence INDIZ for the identification"); BELEG for the Taufen and the presence itself.

### 17. One candidate as the only possibility in the holding

**Inference:** There is exactly one fitting candidate in a holding searched.

**Holds when:** the search names period and area, the index shows the pages visibly and in the list of candidates all alternatives are rejected one by one (a head of household, the labourer, the soldier, the man of another age or with another wife).

**Does not hold when:** the holding has gaps (index from a certain year, later volumes not online) or only name and region fit the candidate.

**Status:** INDIZ, stark, never BELEG. The chain states: "No document read names both sides." It also states what would firm up the candidate: the file that names birth date and parents' names of the person sought, for example a guardianship, maintenance or criminal file.

### 18. List of candidates for "Who was X?"

**Inference:** When only a name and one document exist (a line in a decree), a list of candidates with place and dates of life is built up, ordered by strength, and a strategy emerges from it.

**Holds when:** every candidate has a chain of its own of documented entries and negative findings with control probe (Verlustlisten (casualty lists), census sheets, index) and the statement is cautious: "candidate A is best documented; that A is the one sought is documented by nothing".

**Status:** OFFEN (identity) / BELEG (each single entry) / INDIZ (identification of the entries). The tipping point here is a decision point: "Only when document 1 points to A and document 2 names A's year of birth does candidate A become the one sought." A further negative finding concerned a transmitted label (a branch of the army): the family tale stays "not documented, not disproved".

### 19. Negative evidence from Verlustlisten and card indexes

**Inference:** A tale ("he served in a certain branch of the army") is weakened by the absence from lists read completely.

**Holds when:** all pages of the Verlustlisten were read by full text for the name and its variants (number of pages given) and a control probe shows that the branch of the army appears in the lists (an example with another name).

**Does not hold when:** wounded and prisoners are not recorded completely or the man served only later.

**Status:** BELEG (negative finding), but the tale counts only as "not documented", not "disproved".

### 20. Family and eyewitness statement against an official source

**Inference:** An oral statement is accepted, corrected or rejected after it has been checked against the document.

**Holds when:** the literal sense of the memory is looked for first (a "foreign-sounding name" that was in truth a family name, rather than explained away as a foreign word); a second source is added (an official document whose date makes a transmitted cause impossible).

**Does not hold when:** the statement comes at second or third hand, the speaker did not know the generation (hearsay). Then it stays INDIZ or family statement, even if it is "unambiguous".

**Status:** "INDIZ (einzige Quelle ist die mündliche Überlieferung, darin aber eindeutig)" (the only source is the oral tradition, but unambiguous within it); WIDERLEGT if a dated document makes the statement impossible; "Familienangabe" (family statement) as a status of its own for oral details that cannot be checked and are taken over without conflict.

### 21. Self-report and a plurality of file extracts

**Inference:** A date holds because three mutually independent testimonies agree (staff of an institution, authority, party file; or three extracts of the same proceedings), or because the person gave it himself or herself in a curriculum vitae.

**Holds when:** the testimonies come from different hands and archives, take different routes to the date and are not copied from one another.

**Does not hold when:** only translations or reprints in secondary literature exist whose copy is not signed in the person's own hand: the chain kept the status INDIZ here, even though month and year were confirmed in the person's own statement.

**Status:** BELEG for the day; INDIZ for the place, if the sources allow it to be inferred only through other persons. A self-report (curriculum vitae, application) is BELEG with QUAY 2 for what the person says about himself or herself; incidental statements ("with his brother") are assessed separately as a family statement.

### 22. Identification numbers as a bridge

**Inference:** A consecutive identification number (register number, file number) connects cards, lists and notices more reliably than the name.

**Holds when:** the same number stands on all sheets and birth data and occupation agree.

**Status:** BELEG; the number is quoted verbatim in each link.

### 23. Identifying two forms of a name (call name, short form, change of scribe)

**Inference:** Two forms of a name are the same person if parents, date and household fit together.

**Holds when:** both forms appear in entries that share parents or birth date; the call name is the underlined third first name; the spelling changes with the scribe ("A → B → C") and a second bearer does not occur in this place.

**Does not hold when:** the same call names designate two women in the same village.

**Status:** BELEG if parents or date coincide; otherwise INDIZ.

### 24. Cross comparison across two generations

**Inference:** The pair of parents in the Begräbnis or Taufe entry of the child is the bridal pair of an earlier Trauungseintrag.

**Holds when:** both entries are read on the image and occupation, origin and first names fit. This is how a woman who had been attributed to another line was assigned to the right line, through the Trauungseintrag (parents of the bride named) and the Begräbniseintrag of the son; the rival candidate was excluded through her age at the Trauung.

**Status:** BELEG.

### 25. Recognising a place name as a misreading

**Inference:** A place name that is on no map is a misreading; the right place is determined through the same run of letters in several entries, the district and the proximity to a known place.

**Holds when:** three entries bear the same form, the district fits and a gazetteer (background knowledge, marked with [ALLGEMEIN]) knows the place.

**Status:** BELEG (reading) / WIDERLEGT (wrong reading).

### 26. Following up through marginal notes

**Inference:** A marginal note in the Taufeintrag ("married to …", "died at …") points to the later register with number and year.

**Holds when:** the note is read with the number of the target register; it serves as a search target ("marriage register no. 12/year"), not as proof of the event.

**Status:** The note itself is a link with QUAY 3 for "the note reads like this"; the event stays INDIZ until the target register has been read.

### 27. Splitting rather than deciding

**Inference:** When two readings or interpretations cannot be decided, both stay.

**Holds when:** both stand in the record with source and grade of assessment and each solution leaves the line of parents or children untouched. A father who appears in two entries with different series of first names is kept as one person with two versions of the name, because a second person would create two husbands of the same woman without evidence.

**Does not hold when:** the split itself contains an undocumented assertion (two husbands).

**Status:** INDIZ, with the deciding document in the tipping point.

---

## When BELEG, when INDIZ, when OFFEN, when WIDERLEGT

### The definitions in the head of the file

- **BELEG** (documented): all load-bearing links read on the original or on an official list.
- **INDIZ** (clue): the features fit, a decisive document is missing.
- **WIDERLEGT** (disproved): a claim or an earlier assumption is excluded.
- **OFFEN** (open): begun, one link is missing (list at the end of the file).

### How the limits were actually drawn

**Levels of statement.** Almost every chain carries several statements of different strength, and the status is written per level:

1. *The entry reads like this* (reading): BELEG if read on the image. Index alone: "nur Index" (index only).
2. *The reading is correct* (uncertain letters): stays marked with [?].
3. *The entry belongs to this person* (identification): BELEG or INDIZ.
4. *Kinship* (parents, siblings, marriage): BELEG if a document names the relationship; otherwise INDIZ.
5. *Exclusion* (negative finding): BELEG (negative finding) for holding and period, with a control probe.
6. *Interpretation*: [Deutung] (interpretation), [Vermutung] (conjecture), [ALLGEMEIN] (general), [ZU PRÜFEN] (to be checked).

Typical status lines: "BELEG (Taufen und Anwesenheit) / INDIZ, stark (derselbe Vater in beiden Ehen) / OFFEN (Herkunft)" (documented: Taufen and presence / clue, strong: the same father in both marriages / open: origin); "BELEG (Lesung) / WIDERLEGT (die frühere Lesung) / INDIZ (dass die Patin die Frau war)" (documented: reading / disproved: the earlier reading / clue: that the godmother was the wife); "BELEG (Einträge) / OFFEN (Zusammenhang mit der späteren Familie)" (documented: entries / open: connection with the later family). Where the chain is counted in the count line, the first status named is the one that counts.

**Bridge document as a threshold.** Almost all transitions from INDIZ to BELEG hang on a document that names both sides of an identification. Evidence for this in the wording of the chains: "No document names both sides"; "For the full proof a document with both spellings is missing"; "no document with a birth date". One exception: birthday and birthplace agreed to the day for a name that is not common; that sufficed for BELEG of the person, even without a document that names both.

**One source, many copies.** Several online trees of identical wording count as one statement (QUAY 0), and so does an index from a duplicate that contains the same figure as the original. An agreement of two sources counts only if they are not copied from one another.

**When INDIZ is "strong" and when "weak".** The chains use gradations:

- *INDIZ, stark (strong):* rare name, fitting statement of age, fitting place and occupation; the only candidate after going through the holdings; church registers (Kirchenbücher), Adressbücher and directories contain no counterpart; no counter-indication. But "no document read names the person himself or herself".
- *INDIZ (mittel, medium):* name, age and place fit; no counter-indication.
- *INDIZ, schwach (weak):* only name and place, no age, other bearers of the name in the area not excluded.
- *"Weak INDIZ for visibility" ("schwaches INDIZ zur Sichtbarkeit"):* a decision about presentation, not about the state of the evidence. At the wish of the head of the family, a weakly documented father was nevertheless linked as the only family of parents with the mark "questionable" (fraglich), so that the line behind him stays visible in the tree. The note on the edge names the weakness explicitly ("what agrees, what is missing, tipping point"). The proof statement of the chain did not change as a result.
- *Family statement* (Familienangabe: oral information, QUAY 1), *self-report* (Selbstauskunft: QUAY 2) and *inference, strong* (Schluss, stark: derived, for example the death of a wife from the date of remarriage) stand as marks of their own beside the status.

**When BELEG in spite of "index only" in a link.** If the central statement rests in an entry read on the image and the index confirms only a secondary feature, it stays BELEG, but the tipping point names the index part explicitly ("Taufe image, so far only index"). If, on the other hand, the statement itself is only in the index, the part is shown separately in the status ("BELEG (Taufe, Begräbnis) / nur Index (Trauung)"). With the image it is then upgraded; in the case of the Trauung "nur Index" became BELEG in this way, and the reference to the new chain stands in an ÜBERHOLT bracket.

**When BELEG for a negative finding.** When the going-through was complete and the control probe passed. Head line: "BELEG (Fehlanzeige mit vollständiger Durchsicht)" (documented: negative finding with complete examination). One chain counted four such negative findings separately in the count line. Without a control probe, or with years read only hastily, the statement explicitly reads "no statement for the years X to Y".

**When OFFEN.**

- For questions of identity ("Who was X?") and for connections between families, even if the entries themselves are BELEG: "BELEG (Einträge am Bild) / OFFEN (Zusammenhang mit …)".
- For origin before the earliest entry read. If the origin is found later, the row is struck through with "BEANTWORTET" (answered) and the new chain.
- An OFFEN chain stands in the table "open chains" with the missing document.

**When WIDERLEGT.**

- A claim from family tale, literature or the internet that a documented entry contradicts (place, parents, circumstances of death).
- One's own earlier assumption ("withdrawn own assumption"), with the commit or state of the withdrawal.
- An assignment of hits that proves to be a namesake.
- An old reading ("WIDERLEGT, alte Lesung" (old reading)).
- Only for the narrow version: "WIDERLEGT (Neffe) / OFFEN (entferntere Verwandtschaft über zwei benannte Wege)" (disproved: nephew / open: more distant kinship via two named routes). The wider question stays open, with the gap through which it would have to run.
- WIDERLEGT can have an addition: "on the basis of clues; final only with …".

### How chains were later weakened, superseded or replaced

- **Weakened:** a counter-proof changes "INDIZ, stark" into "INDIZ, weakened since date", the edge stays on "questionable", and the addendum names the new tipping point ("the Sterbebuch of the following years shows the baptised child as dead"). The same addendum holds a logic check: a report had written that the new find decided the question in favour of one side; what was right was that it decides only under an assumption that is itself the open question. Both versions and the logic error stayed standing.
- **Upgraded (superseded):** INDIZ → BELEG as soon as the image is read (Trauung on the image instead of an inference from the death date of the first wife); "nur Index" → on the image; a blurred date ("around <month>") → exact date. The old wording stands beside it, struck through.
- **Answered:** OFFEN → answered in a new chain; the old row is struck through and refers to the new one.
- **Replaced:** a chain becomes "entfallen" (lapsed) when its statement was absorbed into another; the number stays. The contradictions file proceeds in the same way ("entfallen" with a date).
- **Withdrawn:** a chain became WIDERLEGT because one's own earlier assignment was wrong. This stands in the head, together with the state of the assignment and the state of the withdrawal.
- **Superseded reasoning:** the sentences "Verbindung" and "Verworfen" can also be superseded: a calculation "the man would then have been well over sixty" was wrong (he was younger); the exclusion stayed, the reasoning was exchanged.
- **Fifteen states in one count line:** the head line counts the chains per status and carries each earlier state in brackets with a date; each new state names the new chains and the source of the trigger.

### Levels of decision for contradictions

The contradictions file knows levels that were used in practice:

- *solved* (read on the original, both sides explained);
- *decided by closeness to the source, residual doubt* (the contemporary entry prevails, duplicate not inspected);
- *probably solved, not decided* (a new source speaks for one side, but the image is missing);
- *decided for one version* (with a second, independent source and information from the family);
- *not decided, both versions in the tree* with the note WIDERSPRUCH (contradiction) and the document that would decide;
- *not checkable* (a wandering legend).

---

## Tipping points

Every chain ends with the line "Würde kippen, wenn: …" (would tip if). It says which find, not yet seen or not yet found, would overturn the statement, and so turns the status into a task of checking.

### Typical wordings and what they do

| Wording | What it does |
|---|---|
| "… if the Taufe image (so far only index) names other parents" | Names the unread part on which the status rests; assigns the chain a concrete working step. |
| "… if a second man of the same name turns up in the place" | Names the assumption of uniqueness (frequent: "second X with father Y", "second baptised child in the same year"). Protects against a tacit identity of names. |
| "… if the Sterbebuch of the following years shows the baptised child as dead" | Test of existence or death for an identification. |
| "… if the death certificate names a date outside the window" | Checks a time window with a document that concerns the person himself or herself. |
| "… if file Z names birth date and home parish; only when A points to B and C names the year of birth does candidate A become the one sought" | Two-stage: first partial conditions, then the decision. Only for OFFEN chains with a list of candidates. |
| "… if the marginal column shows another year (date, not persons)" | Limits the reach: the risk concerns the date, not the identification. |
| "… (only for the negative finding)", "(only for 'only child')", "(only for the identification)" | Restricts the tipping point to one part of the statement; the rest stands firm. |
| "… if the family says the person never …" | For statements that rest on a family statement: the family can refute them. |
| "… if a purchase contract or land register entry turns up" | Open statement about property relations, for which only a document comes into question. |
| "Route: Standesamt of the place of death" (`Weg: Standesamt des Sterbeorts`) | When the source is missing, the alternative route stands in place of a tipping point. |
| "—" | Only for statements read on the original and whose load-bearing points are all covered; even so, "Offen: …" almost always follows. |
| `Würde kippen, wenn (neu): …` (would tip if (new)) | After a counter-proof a new condition replaces the old; the old one stays standing as ÜBERHOLT. |
| "[ÜBERHOLT am <date>: formerly it said 'X' here; it names the same parents]" | The check is done, the result recorded. The tipping point becomes a log entry. |

### Properties of good tipping points

- It names a **document** and a **place** (archive, holding, volume, Standesamt, year), not just "more research".
- It says **what the document would have to show** ("names other parents", "shows a second man of the same name", "names another date").
- It is directed at the **weakest point**, usually what was available only as an index or was read only hastily.
- It distinguishes **parts** of the statement ("only for the negative finding").
- It is **carried forward** with new finds; conditions that are settled stay visible as checked.
- It helps to fill the **table "open chains"**: tipping point and missing link are two sides of the same task.

### Typical weaknesses

- The tipping point is "—" although pages were only seen in overview.
- The tipping point describes something that has already occurred and was only not read.
- The tipping point cannot be checked ("if somebody else finds something").
- A tipping point presupposes a wrong search assumption: a search for the Trauung in the years after the birth of the children found nothing, because the parents had married twenty years before the birth. The negative findings stayed correct, the search assumption was wrong.

---

## Contradiction mechanisms

Guiding principle of the collection: sources contradict one another constantly, almost never because someone lied. A contradiction is the trace of a person who wrote down something he did not know exactly; most of the time it can be reconstructed what he knew and what he did not. Contradictions are entered even when they are solved; the solution belongs with them.

Outline: scribes and names; machine, index and reading; copy and transfer; closeness in time and witnesses; tradition and legend; peculiarities of official entries; rules of decision.

### Scribes and names

**The distant place of origin.** *Arises:* The writer does not know the distant place of origin and adds the nearest larger town that he knows. The person concerned can no longer explain it to anyone (refugees, expellees). *Recognisable:* The origin in a late official paper is coarser than in an early church one; the town named lies far from the village. *What to do:* take the place from the earliest document of the person, check the distance to the town named, treat late places as the writer's administrative statements. The further the origin, the coarser the statement, until only "from the East" is left.

**The mishearing in dictation.** *Arises:* Kirchenbücher (church registers) came about in conversation; somebody said the name, the pastor wrote it down. Foreign names of newcomers were misheard. The pastor corrects in the margin ("must read …"). *Recognisable:* name in the entry, a different name in the margin; the person appears under the misheard name in no further entry. *What to do:* always read the marginal notes too; they are often more valuable than the line. But the correction can itself be a mishearing: a pastor who knew the father personally wrote the name differently in several entries in the same way. So check the correction against a third, independent entry.

**Names without a fixed spelling.** *Arises:* Before binding registers of civil status (in Germany 1874) there was no fixed spelling; even afterwards every office wrote what it heard. *Recognisable:* The same name in one family in three or four spellings, also with and without lengthening letters ("ae/ä", "th/t"). *What to do:* always search the variants too, use wildcards, and with negative findings ask whether the wrong form was searched. A variant of a name is not another person.

**Several first names, call name.** *Arises:* People had three or four first names; which one landed in the paper depended on the occasion and on the official. The call name is often the third, underlined in the Kirchenbuch. Indexes pick up one each. *Recognisable:* Two records with the same parents and the same age, but different first names. *What to do:* keep both forms in the record (full name, call name); lay the original entries side by side.

**Short form against official name.** *Arises:* Biographies take over the name the family uses; offices use the name on the certificate. *Recognisable:* The literature gives the short form, all registers the long form; in the newspaper database zero hits under the short form, several under the official one. *What to do:* search both forms, guess the official form or take it from death notices.

**One father, two series of first names.** *Arises:* Someone who is called by his call name says at a Trauung whatever occurs to him; the pastor writes down what the son knows about his father. The longer version is not more correct because it is longer. *Recognisable:* The same son, the same mother, the same occupation and place, only the father's series of first names differs; an age is rounded up by one year. *What to do:* keep one person with both versions of the name, do not create two husbands of the same woman as long as no evidence shows it; name the Taufeintrag or the Begräbnis as the decider.

**The namesake who is none, and the relative who is overlooked.** *Arises:* In a village of a few hundred inhabitants there were several households of the same name at the same time; a Roman numeral in the name (byname "I") shows it. At the same time the other families are related all the same: the same names recur in every generation. *Recognisable:* Several index cards, Taufen and marriages with the name in the same year; recurring family names among the godparents. *What to do:* sameness of name proves nothing; only statements of parents and dates decide. The neighbouring families belong in the search space all the same. A family tree in such a village is a network, not a tree.

**Men of the same name in the same year.** *Arises:* In a village with few farm names and few baptismal names, several adult men bore the same name at the same time; in one year four burials of the same name stood in the index. *Recognisable:* One Begräbnis fits in time, but another entry names the man as living. *What to do:* assign an entry to a person only if a second feature fits (wife, age, farm, godparent); name and village alone do not suffice, not even three days' distance.

**The name of a dead child, given to a later one.** *Arises:* If a child died, the next child of the same sex often received its name [ALLGEMEIN]; if the older one was still alive, the family distinguished by the call name, the Kirchenbuch wrote all the first names. *Recognisable:* Two sons of the same parents with the same first names, a gap in the series of children. *What to do:* keep both as persons of their own until the death or whereabouts of the elder is clarified; name the solution (two brothers against an error in the later entry) with the deciding document.

**The sister in the Taufbuch.** *Arises:* Two sisters bear the same family name and stand one beneath the other in the name register; whoever presented the bride's papers or gave her data reached for the wrong daughter, or the pastor looked up the wrong line. The error migrated from the Trauung into the next Taufen, until the Pfarramt (parish office) checked the Taufen against the register and corrected them in a later marginal note. *Recognisable:* Mother in the children's Taufen first under one name, later corrected in the same handwriting; the count of children runs on without a gap. *What to do:* count through all children of the couple, read the marginal notes of the Pfarramt's correction, lay the birth entries of both sisters side by side; a person account with the other name as "further name" and the wrong birth date as "Widerlegte Angabe" (disproved statement).

### Machine, index and reading

**The machine that cannot read the name.** *Arises:* Text recognition reads Kurrent (German cursive script) wrongly, systematically at letter sequences that are frequent in family names (an "ae" as "ac" or "är"), and in the Fraktur (German blackletter) of the Adressbücher. *Recognisable:* Hundreds of images with zero hits for a name that stands several times in a name register. *What to do:* A negative finding from machine recognition is no negative finding. Before every negative finding a control probe with a term that must occur. Read the name register and the page view. A consequence: from "no bearer of the name until year X" it was inferred that "the family was in the place long before year X"; wrong, because the Begräbnis register consulted begins only decades later, and the beginning of a register says nothing about the time before.

**The place that does not exist.** *Arises:* Kurrent "a" and "e" look alike; from the name of a place A a name B was made that does not exist in the area. A reading that fitted no known place became the starting point of a search. *Recognisable:* Several places of the same name in other regions, none in the expected one; a portal does not find the place. *What to do:* A place name that cannot be found on any map is first checked as a misreading before it is made the starting point of a search; read parallel passages in the same entry, neighbouring parishes, the bride's banns (Aufgebot).

**Reading against reading.** *Arises:* Two copies of the same event differ in one word ("gestorben" (died) against "geschieden" (divorced), same word length, Kurrent). *Recognisable:* One reading is one's own, the other from a third party. *What to do:* first check one's own reading, only then the source; draw on further entries (remarriage of the man as "divorced", marginal note "married to X"). Occupations that read differently are no contradiction if they belong to the same trade [Deutung].

**The banns that the index took for the Trauung.** *Arises:* A Kirchenbuch also lists marriages of others if the banns were called there; the index captures the line, not its kind. *Recognisable:* An index names a Trauung at a place, the image shows "proclaimed by …" without a marriage note; the bride's age fits the day of the banns. *What to do:* open the image and check whether "getraut den …" (married on …) stands there; keep the banns as an event of its own and look for the place of the Trauung in the Kirchenbuch of the bride or the bridegroom.

**The copied tree.** *Arises:* An error or a conjecture is passed on when taking over from tree to tree and then looks like several confirmations. Here the first tree had almost everything right and only miswrote one digit; all copies carried the digit on. Placeholder dates such as "1 January" show a tree without a source. *Recognisable:* Trees of identical wording without sources with the same error. *What to do:* Four trees of identical wording count as one (QUAY 0); the registers prevail, the tree is a note.

**The image link next door.** *Arises:* An index record points to an image of the film, and the pointer is off by one exposure (the record counts its images from 0, the viewer from 1). *Recognisable:* Every hit of the film opens an image of another kind of register or another year; a report calls the entry "illegible" or "not on this image". *What to do:* open the images before and after before writing any negative finding; once the offset is known for a film, note it in the report so that every later reading applies it. Observed 21–23 December 2026 on FamilySearch, every entry of one film.

**The place of the same name elsewhere.** *Arises:* The index normalises a place name to a modern place list; a village of a former province is mapped to a place of the same name in another region, or a district town is taken for the district. *Recognisable:* A family suddenly appears in a region it never lived in; the parish or district field of the same record names the right place. *What to do:* the parish, district and volume of the record count, never the normalised place; check every hit of the former province by hand. Observed 22–23 December 2026 on FamilySearch.

### Copy and transfer

**The register and the entry.** *Arises:* Registers were compiled afterwards, often by another hand and decades later; copies do not inherit accuracy, they lose some. *Recognisable:* The name index names a name, the entry reads differently. *What to do:* The entry beats the register, always.

**The neighbouring line.** *Arises:* Lists are transferred line by line; the most frequent error is not misreading but slipping. A pastor entered birthplaces from the Taufbuch into a Konfirmandenbuch (confirmands' register) and slipped into the wrong line; an indexer took over the data of the entry above; a scribe took the mother's maiden name from the entry below; text recognition drew two notices together. *Recognisable:* Two adjacent entries bear similar names (one letter of difference, same call name); the erroneous value fits the neighbouring line. *What to do:* Whoever finds a contradiction in a list reads first the line above and the line below; the Taufeintrag that lies closer to the event prevails.

**Copy of the copy.** *Arises:* A date stands twice in the original (word and digit); a later Trauung names the same date differently; the index comes from the duplicate of the Kirchenbuch. Two sources with the same figure can be a single source. *Recognisable:* Original and duplicate not both seen; a later source names a plausible deviation (day 4 instead of 11). *What to do:* the contemporary original, written twice, prevails, with the note "residual doubt" (Restzweifel); look at the duplicate in order to clarify where the deviating digit comes from.

**The copy without a source.** *Arises:* A printed genealogical table names dates without a reference to a source; for older generations the days deviate from the Kirchenbuch. A date deviates in two digits from the oral information, as happens when copying handwritten originals [Deutung]. *Recognisable:* Month agrees, day and year do not. *What to do:* draw on the spoken statement of the person from the closest circle and a second, independent source (a website of one's own); leave the table standing as "Widerlegte Angabe" with QUAY 0; give dependent dates of the same table line the note "to be checked against certificates".

**The digit in the reference.** *Arises:* A year is taken over, when copying a reference, from the neighbouring line or from a second reference of the same booklet title. *Recognisable:* The same book dates the same publication differently in the text and in the document appendix. *What to do:* keep both versions as events of their own; inspection of the booklet decides.

**The chronicle that rounds.** *Arises:* A local chronicle names the year a workshop was built or the start of a previous owner and attributes it to the family with which the village connected the place [Vermutung]. *Recognisable:* Statement without a source against Kirchenbücher. *What to do:* the Kirchenbücher prevail; the chronicle's statement stays as "without source"; files (site plan, purchase contract) would be the decider.

**The late attribution.** *Arises:* A later publication names the well-known name as the author of the whole work; the contributor who supplied one part drops out. *Recognisable:* First and later publication name different authors. *What to do:* the first publication is the closest source in time; both statements as events of their own with the note WIDERSPRUCH (contradiction).

**The anniversary year.** *Arises:* Whoever labels a family photo decades later names the year he remembers, or counts from the year of the wedding; if the celebration falls at the beginning of the year, the party sits in memory slightly in the previous year. *Recognisable:* The caption names an anniversary year that by calculation lies one year earlier than the marriage in the register requires (so the celebration was in the following year). *What to do:* The register prevails; the photo as an event of its own with the span `BET year AND year+1`.

### Closeness in time and witnesses

**The late informant.** *Arises:* Sterbeeinträge name the parents on the informant's information; a grandson often knows the grandmother only under the name by which she was called in the house, or confuses step-grandmother and grandmother; an index reads "alias" where the image shows the birth name in another form. *Recognisable:* Two mothers for the same son; the deviating version stands in an entry decades after the event. *What to do:* the contemporary entries count (in one case the same three times, once deviating 50 years later); the late version stays as a CHALLENGED trace; the origin of the wrong first name stays open.

**The estimated age.** *Arises:* Newspapers estimate ages, especially of children; pastors write a round number for a father who has been a master for years. *Recognisable:* The statement of age deviates by two years; the newspaper may mean a person of the same name. *What to do:* An age in the press is a pointer, not a date: useful for narrowing down, never for proving. If a misreading is suspected, check the digit against a comparison digit of the same line (house number); if it is not a misreading, the value that two agreeing other entries name prevails.

**Death without a contemporary notice.** *Arises:* In deaths in custody or in a camp there was no contemporary official notice to the relatives; data come from lists reconstructed later, files created afterwards or memories; a digit slips, both variants circulate for decades. *Recognisable:* Two death dates in different reference works and databases; third sources contradict one another. *What to do:* name the file of the institution as the decider; hold documented testimonies (witnesses, authority) against lists; if three independent testimonies name the day, BELEG; keep the deviating statement as "no document for it".

**Memory under pressure.** *Arises:* A statement under pressure (interrogation, indictment) names years from memory, long after the events; successive stages of life merge into one point in time. Likewise: a season from memory against a dated letter; the duration can still be right if there were two journeys. *Recognisable:* Own statement and dated archive source differ by months. *What to do:* both versions in the tree, the dated letter as the closer in time; whether it was one or two stays remains an open question.

**The founding year as the starting year.** *Arises:* Whoever knows that someone took part in an institution or a business easily sets its beginning as his. *Recognisable:* Beginning of the collaboration corresponds exactly to the founding year, an archive report names later years. *What to do:* both versions as events; a single trace already in the founding year does not yet make the person a permanent employee.

**Resolution and execution.** *Arises:* A renaming is decided in one year and takes effect in the next; the tale names the resolution, the directory the date of effect [Deutung, not checked]. *Recognisable:* Two adjacent years for the same process. *What to do:* both years in the note; keep the event as "before <date>".

**The famous address.** *Arises:* A contemporary witness connects a person with the best-known institution of the place, with which she really had to do; the unknown place where she was last stands only in her own statement. *Recognisable:* Both statements stand in different sources, neither is officially documented. *What to do:* reduce the famous statement to INDIZ (quotation QUAY 1), the person's own statement beside it (QUAY 2); both can be right if the person was at several places one after another.

**House number and dwelling after decades.** *Arises:* A woman witness remembers the house and the celebration, not the number; several removals within a few years merge into "his dwelling"; a woman visitor remembers the position and the scene, not the year. *Recognisable:* Statements from an official protocol, a contemporary testimony and a visit report name different quarters or house numbers. *What to do:* the protocol is closer in time, but exists only as a copy at second hand; keep the statements as dwelling events of their own with a time window; "both can be right if the family lived elsewhere before".

**Place of birth, place of Taufe, place of residence.** *Arises:* In the Sterbeeintrag stands what the informant knows. Children often know the place where the family lived when the father was young better than his place of birth; in soldiers' families that moved with the garrison, places of birth, Taufe and residence lie apart [ALLGEMEIN]. *Recognisable:* Taufbuch in a garrison parish, a later entry names the place of residence. *What to do:* set the place of the Taufe in the tree; keep the birth without a place until an entry names the place.

**The border that existed only then.** *Arises:* Names of districts and boundaries of districts change. Writing a present-day assignment into a historical address creates contradictions that are none. *Recognisable:* An Adressbuch names an administrative district, the record another; both are right for their time. *What to do:* note the statement of the time ("district then, today part of the town X"), check the Adressbuch of the year with the street head.

### Tradition and legend

**The legend with a true core.** *Arises:* A family legend is seldom invented. It is mostly a true piece of information that was docked onto the best-known bearer of the name (the person with this name was really significant and really stood in the encyclopedia, only she lived in another time and had another occupation than the bearer of the name in the tale). A more cautious variant ("related over a few corners") cannot be disproved. *Recognisable:* A famous bearer of the name in the tale, one of the few known. *What to do:* Disprove the narrow part (the only brother died as a child, a nephew in the name is impossible), name the true core and keep the more distant kinship as an open question, with the gap through which it would have to run (the unknown origin of the great-grandfather). Whoever only disproves the legend stops too early; in the text it must not stand as a result, but as an open question.

**The migratory legend.** *Arises:* For a senseless, early death there is no form that can be told; a migratory legend supplies one, and it attaches itself to the dead person of whom one otherwise knows nothing to tell. *Recognisable:* The story is told in many families and towns without name and date. *What to do:* not checkable; it is not false, but weighs nothing as evidence as long as there is no death certificate.

**The word explained away.** *Arises:* An oral statement ("née X, at any rate a foreign-sounding name") is replaced by a plausible explanation ("that is a foreign word for an occupation"); the explanation fits another detail of the tale and is therefore believed. *Recognisable:* A machine or a third party declares the name a common noun; the Kirchenbuch names it as a family name. *What to do:* A plausible explanation that "explains away" a memory is no better documented than the memory itself. First look for the literal sense, then for the figurative one. Hearsay at second hand: even if the name is right, the generation may have slipped (grandmother instead of mother); put three interpretations side by side (generation slipped, another woman, roles exchanged) and have the notebook read against the original. A quoted version ("grandmother of X") cannot be confirmed on the image; it was only the reading that fitted the solution.

### Peculiarities of official entries

**Occupations that only seem to contradict.** Different names of occupations for the same man in three entries can all belong to the same industry [Deutung]; no edge hangs on it.

**Rounded-up statements of age.** An age of "21" for a calculated 20 years 9 months is no contradiction in the proper sense.

**The wrong age, clearly written.** *Arises:* The pastor or the informant gives a wrong age; the scribe writes it cleanly. *Recognisable:* The digit agrees with a sure digit of the same line (the house number, the date), so it is not misread; two other entries of the same person agree with each other and not with this one. *What to do:* not a reading error and not a second person: record it as a contradiction with the mechanism "wrong age in the entry", keep the citation (the entry does say so), and let the two agreeing entries carry the date. Observed 23 December 2026, once on the image (an age several years too low against two agreeing entries).

**The correction by the office.** *Arises:* A parish office or a registry office corrects its own entry years or decades later: a margin note with a reference ("N.-R.: …"), words struck through and overwritten in another ink, a change of spelling ordered by a court and entered in the birth and in the parents' marriage entry. *Recognisable:* two inks, a date in the margin, the same correction in several entries of one family. *What to do:* transcribe both texts; date the correction (it can be dated by the entries it refers to); the corrected version holds as long as no third document contradicts it; check whether the same correction stands in the neighbouring entries of the family. Observed in December 2026: four baptisms corrected by the same hand years later; a surname spelling changed by court order half a century after the birth.

**The child under the mother's name.** *Arises:* An illegitimate child is entered under the mother's surname; the father, if named at all, only as having acknowledged paternity. The index follows the entry. *Recognisable:* A child "missing" under the father's name; the same baptism indexed twice, once under each surname; a margin note of a later legitimation. *What to do:* search under the mother's name and in her parents' household; read the margin for acknowledgement and legitimation; enter the child with the parent link the documents carry, not the one the later family name suggests. Observed repeatedly, December 2026 (Protestant registers in Germany, a Catholic register in upper Hungary, a civil register).

### Rules of decision that follow from the cases

- The entry beats the register.
- The original beats the index; the index beats the tree.
- Contemporary beats late; several contemporary entries of the same kind beat a late one.
- The document beats memory; the memory stays as QUAY 1.
- Two copies of identical wording count as one.
- Not decidable: both versions in the record, each with source, assessment and the document that would decide.
- Contradictions and solutions are documented, even when they are solved.
- A solution that rests on a plausible but undocumented explanation is marked [Vermutung] or [Deutung].

---

## Errors that repeated

The patterns come from the appendix of the proof chains (twenty places in other files that no longer matched the current state), from the clean-up decisions and from the ÜBERHOLT notes (about 100 in the file).

**1. The old state stays standing elsewhere.** A result is corrected in the chain, but the main record, a report, a list of finds, a check matrix, a notebook keep the old version. Consequence: the same question is answered twice, or two notes in the same record contradict each other (a note "strong clue, the sheet is missing" beside a result that has long since read the sheet). *Remedy:* After every round of corrections an appendix lists the places that no longer fit; what is superseded is not deleted but marked ("ÜBERHOLT am date", struck through, with the valid version beside it); a clean-up task decides each point with reasoning and strongest source and names what stays open; a list of the places in the main file goes to the owner of that file. Before a new thesis, a search command across the counter-evidence in the data.

**2. Index read, image not.** An entry is taken over at index level and later read differently on the image: banns as a Trauung; a place that is called so only in the index (the film contains several parishes); "alias" in the index, another byname in the image; a place of Trauung "in the town X" that was only the banns. *Remedy:* The index is a pointer, never the link; "nur Index" in the link and in the status; upgrade only with the image; the tipping point names the index part.

**3. Negative finding with the wrong search form.** The search used only one spelling (the second, usual in the index, found the entries); the search used the wrongly read form ("negative finding: no person with this spelling in the town", yet the name read differently in the original); a place was searched that did not exist. *Remedy:* Search variants and similar sounds too; control probe with a term that must occur; before concluding "not present", check the search term against the original.

**4. Wrong search assumption.** The window of the Trauung was placed after the birth of the children; the parents had married twenty years earlier. Or: "the next place is the bride's home", the right one was the bridegroom's place of residence. The negative findings stayed correct, only the assumption was wrong. *Remedy:* Calculate the search window backwards from the oldest child read; name the assumption in the chain, so that a negative finding is not read as a statement about the person.

**5. Over-inference from a register gap.** "In the name register since 1815 no person of this name, so arrived later": the Begräbnis register from which the inference came began only decades after the period in question. "Six bearers of the name" in the Begräbnis register proved nothing for the time before. *Remedy:* Note the beginning and extent of every register beside the negative finding; formulate an immigration as a window between two entries read (pattern 12).

**6. Identified too early.** A namesake of the hit was taken over as the hit into a check matrix; a family history across five generations was built around a woman who, by mother, birthplace and year of birth, was not the one sought; three infants were assigned to a man's first marriage but belonged to the elder brother; two children (sister and daughter) merged into one person; a window of death was made from a co-authorship. *Remedy:* An identification needs a second feature; a rejected candidate is kept as a marked person or note of its own in the data (disproved mark, reasoning, decisive evidence), so that nobody checks it again; an edge that rests only on sameness of name and place is a note, not an edge.

**7. Reading errors on the image.** Examples from the ÜBERHOLT notes: diocese and county mixed up; a pastor's name in three versions; an occupation whose reading turned into its opposite (low station against an office); a maiden name in three readings, the right one was a fourth; a first name that proved to be another after the Taufeintrag; a "5" that was a "15"; an age digit that after comparison with the digit of the same line was no misreading at all; a wrong volume ("collected volume" instead of single volume). *Remedy:* The first reading is a hypothesis; uncertain places with [?]; look for the same letter form at another place in the same hand (comparison digit, comparison letter); parallel passages of other entries by the same scribe; look at the reading again at full resolution; check references (volume, image) against the viewer before citing.

**8. Arithmetic errors.** Age calculated from years of life and miscalculated; an age at death that the woman witness corrected the same evening; a reasoning "the man would then have been well over sixty", although he was much younger; an age that deviated by two years from the calculation; a year of birth "around X" that was wrongly calculated back from a family statement. *Remedy:* Write out the calculation and cross-check the date; a day of the week can check a date (if the weekday of the newspaper issue fits the date, the date of the page-head reading is covered); with family statements ask about the occasion (age in a named year).

**9. One's own inference written as a finding.** A report wrote that a new find "decides the question in favour of B"; that held only under an assumption which was itself open. A report graded a person as "very probably survived" until the original quotation of a specialist source showed the opposite (it assumed death). A note "strong clue, no evidence, the sheet is missing" stayed standing when the sheet was available. *Remedy:* Mark inferences with [Schluss], [Deutung], [Vermutung], [ZU PRÜFEN]; check the logic of the addendum and name the error in the addendum; check reports that word results against the chain.

**10. The plausible explanation replaces the source.** A tool (here an AI) declared a transmitted name a common noun; the Kirchenbuch named it as a family name. A foreign-sounding spelling was read as proof of origin; what was right: the pastor's official language was not the language of the family. A street name was read as a trace of the family; it was a field name for centuries. *Remedy:* A sameness of name or place is a note, not an edge. Literal sense first. Separate the written language of the pastor and the language of the family.

**11. Quotations travel from source to source without returning to the original.** A notebook version ("grandmother of X") was taken over into the record, the evidence overview and the chain, although the photo of the notebook said something else; a pastor's spelling stood in three files in three forms. *Remedy:* The original or its photo is the source; quotations name the page; if versions cannot be confirmed on the image, that goes into the chain, even if it shifts the answer.

**12. Present-day terms in historical statements.** District or part of town in today's form written into an old address. *Remedy:* Note the time stand of the statement ("then district A, today part of town B"); the Adressbuch of the year as evidence.

**13. Several versions of the same date in one's own files.** A date of a newspaper advertisement stood in three files in three versions (one day, its two neighbouring days, a double date); the check at the page head of the original decided (the weekday fitted). *Remedy:* Check the date on the original page, the weekday as a counter-test; note in the chain which page shows the head and which does not.

**14. Merged advertisements and newspaper clippings.** Text recognition had joined two adjacent advertisements into one (a job advertisement did not belong to the advertiser of the neighbouring text); an initial letter in a Fraktur reading became another (the owner of a workshop named by initial was not the family that was suspected there). *Remedy:* Read the advertisement on the image, observe dividing lines, compare the Fraktur form of the initial letter with a word of the same line (control probe).

**15. Status in the head line lags behind the record.** A chain said "record still on CHALLENGED" although it had long been switched; the head of a chain named a reasoning that an addendum had superseded. *Remedy:* Addenda carry the status and the reasonings in the head line along; ÜBERHOLT bracket instead of deleting; count line with all earlier states.

**16. A contradiction becomes "evidently an error".** A correction by the pastor in the margin was first taken over as right, later recognised as wrong itself; the lesson "read marginal notes" stayed right, only the inference "the marginal note prevails" did not. *Remedy:* Separate the lesson from the inference; check every correction against a third, independent entry.

---

## Lessons that hold everywhere

- **One statement per chain, one status per level of statement.** Reading, identification, kinship, exclusion and interpretation are documented with different strength.
- **The index is a pointer.** Upgrade only on the image; "nur Index" belongs in the status, the link and the tipping point.
- **BELEG requires a document that names both sides of an identification** (or a birthday and birthplace to the day for a name that is not common); otherwise INDIZ, even with strong plausibility.
- **A negative finding needs holding, period, variants and a control probe**, and it concerns the holding, not the person.
- **Calculate the search window backwards from the oldest entry read**; a wrong search assumption makes correct negative findings worthless.
- **The beginning of a register says nothing about the time before.**
- **Contemporary beats late; the document beats memory; the entry beats the register; several copies are one source.**
- **Whoever finds a contradiction in a list reads first the line above and the line below.** Indexes take the neighbouring line's date, and their image links can sit one exposure off.
- **The original can be wrong or corrected.** A clearly written wrong age is a contradiction, not a misreading; a later correction by the office is dated and normally holds.
- **A place name that no map knows is a misreading until the opposite is shown.**
- **A plausible explanation is no better documented than the memory it replaces**; first the literal sense, then the figurative one.
- **A legend often has a true core.** The narrow version is disproved; the wider one stays an open question with a named gap.
- **What is disproved is marked, not deleted**, with reasoning and decisive evidence, so that nobody checks it twice.
- **What is superseded is struck through and dated**, with the valid version beside it; after every round an appendix with the places in other files that no longer fit.
- **Every chain ends with a testable tipping point** that names a document and a place.
- **A report that words an inference as a finding is checked for logic in the addendum.**
- **Visibility in the tree and status of proof are two things**; a link "for visibility" does not change the statement of the chain.

## What remained open or contradictory

- The thresholds "INDIZ, stark", "medium", "weak" are defined nowhere with numbers; they result from the practice and reasoning of each single chain. The descriptions given here are generalisations, not a rule of the file.
- The file defines BELEG as "all load-bearing links read on the original or on an official list", but has chains with BELEG in the head in which individual links are only index; the demarcation ("load-bearing") is at the discretion of the chain and stands only in the brackets.
- The figure of 112 chains and the division by status come from a count line whose last version dates from the revision of 22.12.2026; later addenda (23.12.2026) are not carried forward everywhere in the count line.
- The decision in several cases (for example two sons of the same name, died or divorced, one form of the father's name, a place of birth at second hand) was explicitly left open; in the contradictions file they stand as "nicht entschieden" (not decided).
- Some kinds of error are generalised from single cases (patterns in "Errors that repeated"); they were not named as patterns in the file itself, but result from the accumulation of the ÜBERHOLT notes.
- Several mechanisms of the contradictions file (for example "Resolution and execution", "The name of a dead child", "The sister in the Taufbuch") are marked by the authors as [Vermutung] or [Deutung]; they explain plausibly but are not documented for every single case.
- The contradictions file carries gaps in the numbering ("entfallen"); what stood there cannot be seen from the files.
- The distinction between general knowledge and a family-specific detail was difficult in a few places (gazetteer statements, hints at language habits of certain regions); such places are formulated here only as a mechanism.
