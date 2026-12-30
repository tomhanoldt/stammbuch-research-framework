# Evidence: how certain a statement is, and how the tree records it

The family tree (`tree/family.ged`, GEDCOM 5.5.1) is the only source of facts. This file sets out how the
tree records **how well** something is documented, what has been **disproved**, and how places are written. None of
this needs inventions of our own: since 5.5.1 GEDCOM has had evidence quality and link certainty, and webtrees 2.2
displays both. The tools in `tools/` read exactly these conventions.

Closed results with all their load-bearing links are in `PROOF-CHAINS.md`; how a chain is built is in
`knowledge/PROOFS.md`.

---

## 1. Evidence quality per source citation: `QUAY 0–3`

`QUAY` hangs under **each source reference**, not on the source itself. The same source can be strong for one
statement and weak for another (a death entry is strong for the death and weak for the year of birth, which the
informant gave from memory). That is why the rating sits on the citation.

| Value | webtrees shows | Reading |
|---|---|---|
| **3** | primary evidence | **strong**: original record or its image, read yourself, made close to the event, first-hand |
| **2** | secondary evidence | **medium**: index, transcript, authority record, newspaper report, specialist literature, late copy |
| **1** | questionable evidence | **weak**: family tradition, interview, someone else's tree, error-prone text recognition |
| **0** | unreliable evidence | **uncertain**: estimate, mere sameness of name, the source of a disproved statement |

```gedcom
1 BIRT
2 DATE 12 MAR 1851
2 PLAC Lindenau, Brückstadt, Sachsen-Anhalt, Deutschland
2 SOUR @S4@
3 PAGE Taufen 1851, Nr. 14, Bild 212
3 QUAY 3
```

(`Taufen 1851, Nr. 14, Bild 212` is the citation as written in the German register: baptisms 1851, no. 14, image
212.)

## 2. Certainty of a parent-child link: `FAMC` + `STAT`

GEDCOM calls it Child Linkage Status:

| Value | Meaning |
|---|---|
| **PROVEN** | The link is documented. |
| **CHALLENGED** | The link is plausible, but neither proved nor disproved (an INDIZ, a clue). |
| **DISPROVEN** | Someone has claimed the link; it has been disproved. |

```gedcom
1 FAMC @F10@
2 STAT CHALLENGED
2 NOTE INDIZ: Name, Alter und Herkunftsort passen; der Traueintrag nennt keine Eltern. Kippt, wenn …
```

(The note reads: INDIZ: name, age and place of origin fit; the marriage entry names no parents. Would tip if …)

**A proven link cites what proves it.** Every `1 FAMC` with `2 STAT PROVEN` carries at least one `2 SOUR @S…@`
with its `3 QUAY`: the record that names the child together with the parent or parents, with the rating it has at
the child's birth or baptism. That is usually the child's own birth or baptism entry; a marriage entry or a
parent's burial entry that names the parents serves as well. A record that proves the link only at second hand (a
grandchild's entry that names the grandparents) is cited with the QUAY it has for this link, not for the event it
records, because that rating is what the app counts for the link (section 5). A `CHALLENGED` link may cite its
clue the same way. A note alone does not count: the app reads the
evidence for a link from the citation under the `FAMC`, not from text (section 5).

```gedcom
1 FAMC @F10@
2 PEDI birth
2 STAT PROVEN
2 SOUR @S12@
3 PAGE Taufen 1887, Nr. 11
3 QUAY 3
2 NOTE BELEG: Der Taufeintrag nennt beide Eltern mit Beruf und Wohnort.
```

(The note reads: BELEG: the baptism entry names both parents with occupation and residence.)

`cd tools && make sources` lists, as a warning, every proven link without such a citation, and every citation
there that lacks its `QUAY`.

**The gap in the standard:** there is no counterpart for marriage links (`FAMS`). The uncertainty of a marriage is
carried by the `QUAY` on the source reference of the `MARR` event, supplemented by a note. The same goes for
occupations, places and dates: the citation always carries the rating. `PEDI` names the kind of descent (`birth`,
`adopted`, `foster`).

## 3. Duty to cite sources

Everything the family sees in webtrees is documented at least once. **Every person and every statement shown**
(birth, baptism, death, also as `DEAT Y`, burial, marriage, occupation, residence, …) has its own `SOUR`; one on
the person is not enough for their events. A statement by the family counts as a source (section 4c).
`cd tools && make sources` lists the gaps; `make import` aborts as long as there are any. The same report names
parents and children whose years do not fit (section 4, rule 13).

Every source is a record of its own, `0 @S<n>@ SOUR`, with title, archive, call number and, where there is one, the
image as `OBJE`. A correct citation gives: archive, holding, call number or volume, leaf or entry number, date,
and for portals the date of access.

## 4. Rules for maintenance

1. **Every citation gets a QUAY.** No rating, no source.
2. **An index is not an original.** A hit in an index, an Ortsfamilienbuch (local family book) or someone else's
   tree is QUAY 2 at most. Only the image you have read yourself justifies QUAY 3; when upgrading, add the call
   number and the image.
3. **Family tradition is QUAY 1**, even if it is confirmed later. Then a second citation with QUAY 3 is added; the
   first stays. It often has a true core in the wrong place (right name, wrong generation; right place, wrong
   event).
4. **Create a positive link only when it deserves at least CHALLENGED; a disproved one always.** Mere sameness of
   name and place is not a link but a note. If a claimed connection has been checked and rejected, it goes into the
   data as counter-evidence (section 4a), so that nobody checks it a second time.
5. **When upgrading to PROVEN, cite the document that decided it under the `FAMC`** (section 2), and name it in
   the commit.
6. **A negative finding from machine recognition is not a negative finding.** It only says that the machine found
   nothing. Text recognition systematically misreads Kurrent and Fraktur (German handwriting and blackletter type),
   and precisely the letter sequences that are common in family names. Before any negative finding: a control probe
   with a term that must occur in the holding searched.
7. **A detail without a new name is still a detail.** A marriage entry whose couple and parents are already known
   still gives status, age, witnesses and, through the date, whether children are missing before the first known
   child. For a family tree, new names count; for the stories, everything else counts too.
8. **Do not clear away contradictions.** The counter-finding belongs in the record as much as the hit; two dates for
   the same event are both named, with their mechanism in `CONTRADICTIONS.md`.
9. **Mark what is superseded, do not delete it.** A statement that no longer holds stays with
   "ÜBERHOLT am <date>: …" (superseded on <date>), the valid version beside it with its chain.
10. **The original can be wrong, and it can have been corrected.** A clearly written age that does not fit is an
    error of the entry, not of the reader: the citation keeps QUAY 3 for "the entry says so", the date goes in as a
    contradiction (section 4a, `CONTRADICTIONS.md`). A later correction by the office (margin note, overwriting,
    court order) is cited with its date; the event takes the corrected version, the first version goes into the
    note ("Ortsangabe wörtlich" or a `NOTE` with both readings).
11. **An index citation names what was not seen.** `PAGE` says "nur Index" (index only) until the image is read;
    when the index links the wrong image or a place of the same name elsewhere, the note says so, so that the next
    reader does not take the index place for the place of the event.
12. **Given names in the order of the best record, the name in use marked.** A star after the call name in
   `1 NAME` (`Johann Friedrich* Wilhelm /Muster/`), a short form as `2 NICK`; both only with a paper or a
   statement that shows the use, cited at the name. A guess from the position is no evidence
   (`knowledge/NAMES.md`).
13. **Before a link to the parents is written, the years are held against each other:** the father's and the
    mother's year of birth against the child's, and their deaths. A child was once hung on a family whose father
    was born after the child: the name and the place fitted, the generation did not. `cd tools && make sources`
    names such pairs itself, as a finding where the years cannot be (a parent born after the child or younger than
    twelve at its birth, a mother dead before it, a father dead more than a year before it) and as a warning where
    they are rare (a mother over 55, a father over 80): there a namesake of another generation may have been
    taken. Dates that only say "before" or "after" are not held against anything.
14. **Before a find from a film is entered as new, look for the same film and frame.** The facsimile folder and
    `SEARCH-MATRIX.md` are searched for the film number and the frame number: the same entry was once entered a
    second time under another year, because a later run read the same frame differently. And the year is read
    **on the frame itself** (the head of the page, its foot, a pencil note) and the report names where it stands;
    it is never taken from the page before or after. Volumes are bound and filmed out of order (`knowledge/METHOD.md`,
    section 3).

## 4a. Counter-evidence in the data

What is disproved is not deleted but marked with standard means. When browsing it hardly gets in the way, but
anyone (any agent too) can check against it before a new search.

| What | How |
|---|---|
| **Disproved descent** | a real `1 FAMC` link with `2 STAT DISPROVEN` and `2 NOTE WIDERLEGT: …` (the reason, the decisive evidence, the chain number). The confidence model counts DISPROVEN as 0. |
| **Rejected candidate** (identity or parenthood disproved) | a person of their own with `1 REFN WIDERLEGT` / `2 TYPE Beweisstatus` and `1 NOTE WIDERLEGT: …` giving the reason, the decisive evidence and the chain as `K<n>` |
| **Disproved fact** (place, date, office, event) | an additional event of the same kind with `2 TYPE Widerlegte Angabe`, `2 NOTE WIDERLEGT: …` and a `2 SOUR` to the source of the claim with `3 QUAY 0`. The valid event comes first and stays unchanged. |
| **Candidate on a clue** (open) | `1 REFN INDIZ` / `2 TYPE Beweisstatus`, link `STAT CHALLENGED` |

If a candidate on a clue for parents is strong and the only one, it is linked as the **only parent family** with
`STAT CHALLENGED` (dashed in the tree), not as a second `FAMC` beside an empty or half-filled family: webtrees shows
only the first parent family, so the line behind it would stay invisible, and two parent families say that two
pairs of parents are claimed, which nobody does. (Rule of the original research since 22 December 2026: a person
hung on a half family with only the mother, the strong candidate family only as a second `FAMC`, and the
candidate's whole line stayed invisible in the app.) If the family names a parent only by name and the
candidate fits, the person is merged (the family's name as a further `NAME`, their citations and notes taken over,
a note on the merge with date and chain). A merge is the one change in which the number of records falls on purpose;
the commit says which IDs went where, so that the check "number of records only grows" is not taken for an
accident.

Even a **weak** INDIZ may be linked as the only parent family at the express wish of the person leading the
research, so that the line is visible. Then the `NOTE` on the link names the weakness explicitly:
„Schwaches INDIZ (<who>, <date>: zur Sichtbarkeit …)“ (weak INDIZ, for visibility), what matches, what is missing,
the tipping point. (Used once in the original research, 23 December 2026.)

Persons needed only as a reference point of a disproved link (for example the famous person of the same name from a
family legend) get a note `HILFSPERSON` (auxiliary person), but no `REFN WIDERLEGT`: nothing about them has been
disproved.

**Check command before every new thesis:**

```bash
grep -n "WIDERLEGT\|DISPROVEN\|REFN INDIZ" tree/family.ged
```

## 4b. Place names (`PLAC`)

webtrees builds the place tree from the commas of the `PLAC`. So that only states stand under the root, every
`PLAC` follows today's borders and today's official names:

- **Places only, small to large:** `[district,] municipality, region, state`, region and state in German. If the
  place is the municipality, it appears once. Germany without the Kreis (county): "Lindenau, Brückstadt,
  Sachsen-Anhalt, Deutschland". City states once, below that the official district: "<district>, Berlin,
  Deutschland". Abroad, the present place name in the local language and the region without a type word; regions
  named after their capital take the type word ("Region Banská Bystrica", "Oblast Kaliningrad", "Republik Karelien").
- **Write the same places the same way.** "near X", "on the river" and additions in brackets are dropped.
- **Street, house number, building, institution** (Standesamt, church, hospital, cemetery, camp, archive) go in
  `2 ADDR` on the event, as the source names them (anything uncertain with `[?]`).
- **History as a NOTE:** if an old name, a membership at the time (Kreis, province, county, state) or an
  uncertainty would be lost, the event gets `2 NOTE Ortsangabe wörtlich: „<text of the source>“` (place as written,
  verbatim: "<text of the source>").
- **Do not resolve what is uncertain.** `PLAC` is the certain common level ("A or B" becomes the federal state). If
  there is none (a place name read with doubt, only a vanished state), `PLAC` is left out; the text goes in the
  NOTE. For journeys ("from … to …") `PLAC` is the certain place of departure.
- **Coordinates directly on the PLAC:** `3 MAP` / `4 LATI` / `4 LONG`. The point comes from `places.geojson` (a
  building point if the `ADDR` has one, otherwise the place point), otherwise from a gazetteer such as Nominatim.
  Only the place name goes there, at most one request per second, never a person's name.
- **Always think of places with a year.** District, Kreis and municipality borders move; the same address lay in
  different districts in different years.

`PLACES.md` and `places.geojson` list every place with key, coordinate, persons and status; the two are always changed
together. Whoever moves a point there also changes the `MAP` of the events at that place.

## 4c. Statements by the family as a source

What relatives tell is a source of its own kind: QUAY 1, never a document. Each person (or group) who gives
information gets a source record with an identifier by which the tools recognise it:

```gedcom
0 @S2@ SOUR
1 TITL Angaben von Anna Muster, mündlich und per Nachricht, ab 2027
1 AUTH Anna Muster
1 REFN FAMILIENANGABE
2 TYPE Quellenart
1 NOTE Who is telling it, at first or second hand (experienced personally, heard from the father), how it was passed on.
```

(The title reads: statements by Anna Muster, oral and by message, from 2027.)

- `REFN FAMILIENANGABE` (family statement): what relatives tell. A title beginning with "Mündliche Auskunft" (oral
  information) is recognised as equivalent (that is how a single piece of information is entered, for instance
  from a suggestion in webtrees).
- `REFN EIGENE-ANGABE` (own statement): the memories of the person leading the research. A stricter rule applies to
  them if that person chooses it in the questionnaire (`FAMILY.md`): once an own memory is documented or disproved
  by documents, it is deleted everywhere and not kept as a contradiction or legend. Only what is undecided stays
  for review. The stories check reports stories that rest on this source until they are clarified.

The citation records when who said what (`3 PAGE` or `3 NOTE` with a date). If a statement contradicts a document,
it is added as a NOTE and goes to `CONTRADICTIONS.md`, not silently into the data. In the stories, a year that hangs
only on a family source must not appear as documented (`STORY-PROMPT.md`).

**An age told from memory is weak**, also between people who know each other well: "she is a few years older than
me" was thirteen years off in one case, and a document gave the date the same day (seen once, 24 Dec 2026). Enter
such a statement only as `EST` with a wide range and a `NOTE` that names who said it, and take it as a reason to
look for a document, not as a date.

**A voice message is heard on this machine only.** What a relative says into a phone is the family's own voice,
often about people who are alive. It never goes to an online transcription service, a chat or a portal.
`cd server && make transcribe FILE=<audio> FROM=<who sent it>` writes it down with a model that runs here, in a
container without a network (`LANG=<code>` where the message is not in the folder's language, `WORDS="…"` for the
names and places spoken of; the model is fetched once with `make transcribe-model`). Four rules follow from what
such a transcript is:

1. **The audio is the source**, the transcript points to it. The audio is filed as
   `scratchpad/facsimiles/from-<who>/<audio>`, the automatic transcript beside it as `<audio>.txt`. Its head says
   that it is automatic and unchecked.
2. **The marks are where the model guessed.** `[?]` follows a word the model was not sure of. The audio is heard
   twice, as recorded and with the noise filtered out; `[? a | b]` stands where the two hearings differ. In the
   first messages written down this way the model got the clear sentence right and guessed three words of a
   short, clipped one, exactly the three it had marked (30 December 2026). No setting of the model heard them
   reliably better: filtering the noise turned one of the three right in some runs and not in others, and two
   stayed wrong in every run. The marks are what can be relied on, not the words under them.
3. **A statement rests on the wording the family has checked**, never on the automatic one. Whoever spoke, or a
   relative who knows the voice, reads the transcript against the audio. Their wording is added beside the
   automatic one as `<audio>.checked.txt` (first line: who checked it, and when) and never replaces it:
   `make transcribe` refuses to write a transcript anew once it has been checked. In that first case the checked
   wording turned a statement into a probability ("he must have been working there"), which is what goes into
   the tree.
4. **The source says how its text was made.** A family source as above (`REFN FAMILIENANGABE`, QUAY 1 on every
   citation), with the method in `PUBL` and the files in a note:

```gedcom
0 @S7@ SOUR
1 TITL Sprachnachricht von Anna Muster an ihre Tochter Marie, 30.12.2026
1 AUTH Anna Muster
1 PUBL Automatische Abschrift auf dem eigenen Rechner, geprüft von Marie Muster am 30.12.2026
1 REFN FAMILIENANGABE
2 TYPE Quellenart
1 NOTE Aufnahme: from-anna/2026-12-30-toepferei.m4a; geprüfter Wortlaut: from-anna/2026-12-30-toepferei.m4a.checked.txt
```

(The `PUBL` reads: automatic transcript made on the family's own machine, checked by Marie Muster on 30 December
2026.) Whether the recording itself becomes a media object of the tree, where every member can hear it, is for
the person who speaks to say.

An answer from an AI or the summary of a search engine is **not** a source but a claim that has to be checked.

## 4d. Estimated and missing dates

- Every `DATE` line is valid under GEDCOM 5.5.1: `ABT`, `EST`, `CAL`, `BEF`, `AFT`, `BET … AND …`,
  `FROM … TO …`, months `JAN`–`DEC`. No free text; explanations belong in `NOTE`.
- `EST` = estimated from the family context, `CAL` = calculated from a documented statement of age; always with a
  `NOTE` giving the basis. Years of death only as `BEF`/`AFT` from a documented frame. Rules of estimating:
  `knowledge/REQUESTS.md`.
- Deceased with no known date: `1 DEAT Y`, otherwise webtrees takes them for living.

---

## 5. The confidence model

The app calculates from QUAY and STAT how reliable the chain is from a starting person to every other, and draws it
into the family tree (edge colour = status of the link, ring = reliability of the chain). The tools in `tools/` do
not calculate it.

The chain is a product. Each step multiplies two factors:

| Factor | Values |
|---|---|
| **Link** (`STAT`) | PROVEN 1.0 · none given 0.85 · CHALLENGED 0.5 · DISPROVEN 0.0 |
| **Evidence** (best `QUAY`) | 3 → 1.0 · 2 → 0.9 · 1 → 0.7 · 0 → 0.5 · no evidence 0.8 |

Where the link itself is cited, that citation is the evidence of the step: the best `QUAY` of a citation under
the child's `FAMC`. A parent named in a child's primary birth record counts fully on that step even where the
parent's own record holds nothing of that rank, and a link known only from a secondary record counts 0.9 however
well the parent is documented otherwise. Without a citation on the link, the evidence is the best `QUAY` anywhere
in the record of the person reached (at the person, under the name, an event or a residence). Only the first
`FAMC` of a person is followed.

The calculation runs over the **strongest** path, not the shortest. From this follows by itself: the further back,
the less certain, and an ancestor can never be more certain than their descendant. The figures are low at the start
because most links do not yet carry a `STAT`. That is their purpose: they show where work remains. Every
`STAT PROVEN` after a record raises the whole branch behind it.

## 6. What is added on import into webtrees

`tree/family.ged` stays unchanged. `cd server && make import` creates `build/familie-import.ged` and reads it
into the app. It additionally contains:

- **every proof chain as a shared note** `@NK23@` with `REFN K23` / `TYPE Beweiskette`, text from
  `PROOF-CHAINS.md`. Every person whose ID is in the chain's line "Personen:" gets `1 NOTE @NK23@`, including
  persons with `REFN WIDERLEGT` (counter-evidence stays visible).
- **`METHODS.md`, `TIME-PICTURES.md`, `CONTRADICTIONS.md`** as notes `@NMETHODIK@` and so on with
  `TYPE Forschungsdokument` (research document).
- **every story** as a shared note `REFN G:<schluessel>` on its main and secondary persons and families.
- **Coordinates** on every place name without a `MAP` that clearly matches a place from `places.geojson`; the run
  reports those it cannot assign.
- no `RESN` lines: the import generator removes them. Who sees what is regulated by the app through accounts
  (`FAMILY.md`, the section on visibility).

A chain is found in webtrees on the person page under "Notes" or directly under
`/tree/familie/note/NK23`.
