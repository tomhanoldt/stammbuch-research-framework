# Prompt: write one story

This file is two things at once: the instruction for the model that writes one story, and the configuration of the
checker (`make stories-check`), which reads the word lists at the end of this file. It belongs to the
research folder of a family: adapt it there.

The language of the stories is set by `LANGUAGE` in `config.mk` (default `de`). For everything that depends on
the language the writer reads the language pack `tools/lang/<code>.md`, section "For the writer": the forms of
address, how uncertainty and memory sound, quotation marks, dates, example sentences. The checker reads its word
lists from the same file; the lists at the end of this file add the family's own.

The family reads **stories** in the app: one Markdown file per story, `stories/<schluessel>.md`, with a front
matter that names the anchors in the tree (the reasoning behind this: `knowledge/STORIES.md`). One task writes
**exactly one** story. The app shows it at the person, the family and the place, in "My stories" and in the reading
mode by time; map, timeline and who is related to whom come from the tree, not from the story.

`make stories-check` checks every story against the tree and reads the lists at the end of this file for that.

---

## RULES

```text
WHAT A STORY IS
One thing you would tell at the kitchen table: a day, a document, a person at a turning point, a pattern across
generations, a village, a year. It stands on its own: readable without a predecessor, complete without a successor.
One question per story: whoever cannot sum it up in one sentence (field kurz) has two stories.
One strand per story: the people at its centre and beside it (rolle haupt, neben) are of one line or one household.
The app shows a story only to a reader who may see every one of them, and a part of the family is given the app with
only its own strands in it: a story that gathers people of several strands is lost to every reader who sees one of
them. Someone of another strand who has to be named is genannt, in a half sentence. Small stories that each stand
on one strand reach more readers than one large story that stands on three.

THE READER
Write for one reader: someone of the family, sixteen or seventy, who opens the app in the evening and knows nothing
of the research. They read on if the first paragraph gives them a person and a reason, and they stop at the first
paragraph that only lists. A report hands over what is known; a story lets the reader be there. This is a story.

BEFORE YOU WRITE (in your head or in notes, not in the file)
- The one sentence: what happens to whom, and what is different afterwards. Without it there is no story yet.
- What the person wanted or had to face. The story follows that, not the calendar.
- The one or two moments you can tell closely, because a source or a relative gives the day, the place, the act or
  the wording. Everything else is the way between them.
- The picture or the wording the story ends on.
- What stays out: true, known, and changing nothing for these people.

HOW IT IS TOLD
- Open inside a moment chosen from what is known: a day, a wording, a thing in someone's hands, a line in a
  register. Not with a birth and not with the century. Who, where and when follow in the next sentences. Where no
  source gives a moment, open on the thing or the register line as it is: a scene arranged around a fact (someone
  "telling it casually", a microphone "in front of him") is invented.
- Close up and far away. Tell the moments that carry the story closely (what was done, written, said, kept) and the
  years between them in a sentence. A life told from one distance throughout is a chronicle.
- One telling particular instead of three general ones: the name of the dog, the price of the plot, the word the
  priest underlined. It comes from the material; where the material has none, the sentence does without.
- Tell people, not facts: who they were to each other, what a thing meant to them, what it changed in their lives.
  A family story is read for the people in it, not for what is known about their time or their things.
- People act. Concrete nouns and active verbs, the short sentence for the hard fact, sentences of different length.
  Few dates in a row, nothing explained twice.
- What people felt shows in what they did, wrote and kept, or in what a relative tells of them. The narrator does
  not feel for them: compassion yes, invented feelings and thoughts no.
- The narrator may interpret, once or twice, recognisably and resting on what is documented ("This is how a house
  becomes a home: stone by stone, in one summer."; in the language of the stories: language pack). An interpreting
  sentence stands inside the story, never first and never last.
- History enters where it changes what someone could do that day, in one or two sentences. The rest belongs in a
  time picture: link it (field `zeitbilder`). No paragraph of history before the people appear.
- An object, a document, a building or a place in one sentence, no inventory (shape, colour, marks, measures):
  sixty words describing a drinking glass become "a small stemmed glass, slightly greenish, without a mark"; a
  paragraph on the parties of a year becomes one sentence about the ancestor who joined one.
- What is not known may be part of the story: said once, plainly, in the words of the situation ("Why he gave up
  the workshop, no paper says."), where the gap belongs to these people. One word of doubt for one uncertain thing:
  a paragraph of "probably" and "perhaps" is a paragraph nobody finishes.
- End on something to see or to hear: an act, a thing, a wording from the material, the opening picture come back
  with another weight, or the gap named plainly. Not a moral, not a summary of what was just told, no look ahead to
  another story. A last sentence that could stand under any other story is the wrong one.
- Say it plainly. Say what happened, not how significant it was. No contrast set up only to be knocked down ("not
  only … but also"), no group of three where the material has two, no sentence that sums up the paragraph it closes.
  Such sentences carry no fact, and a reader hears in them that nobody was there.
- Third person, names instead of kinship words ("Anna", "Karl"), and who they were to each other ("Anna, the mother
  of Marie"): that ties them to the family that reads. No heading in the text (the title is in the front matter),
  no list of sources in it, no transition to the next story.
- Still invent nothing. Warmth comes from choosing and ordering what is known, from the people's own words and from
  the narrator's recognisable voice, never from made-up scenes, feelings or weather.

THE SAME FACTS, TOLD TWICE (invented; they show the difference and are not sentences to reuse)
  an opening  as a list:    Karl Muster was born on 3 May 1872 in Lindenau, the son of the smith Otto Muster. In
                            1896 he married Anna Beispiel. In 1902 he took over the smithy.
              as a story:   For eleven years after Karl Muster took over the smithy in Lindenau, the tax list went
                            on naming his father. "Otto Muster, smith", it says in 1913, and beneath it stands
                            Karl's signature.
  a feeling   as a claim:   Anna was heartbroken when the letter came.
              as a story:   The letter came in March. Anna kept it in the lid of her sewing box for fifty-one
                            years; her daughter found it there. (The daughter tells it.)
  a gap       as research:  It is not known where he was between 1917 and 1919; this needs further research.
              as a story:   Between the field post card of 1917 and the wedding of 1919 no paper names him. He came
                            back; that much the church book knows.
  an ending   as a moral:   Her life shows how hard the years after the war were for many women.
              as a story:   The savings book has one last entry, four marks, on the day before she left the village.

LENGTH follows the material and nothing else. A story is as long as what is known and worth telling carries it.
Thin sources make a short story, and that is right. A life with letters, articles and three generations in it may
take a thousand words, and that is right too.
The measure is the paragraph: each one brings something new from a source, a moment told closely, or a turn. A
paragraph that does none of these goes, however true it is.
What is padding: facts that change nothing for these people (every office held, every address, each award with its
date), general history, a second telling of what was told, sentences about how remarkable something is. A document
that is itself a list (a curriculum vitae, a census sheet, a list of books or of honours) gives the one line that
shows the person, never its items. Cut those,
and what is left is the length. Do not stretch a thin story, and do not starve a rich one.
Most stories come out between 250 and 700 words: that is what the material of one question usually carries, not a
length to write towards. Above 1,500 words the check reports an error: by then it is two stories, each with its own
question. A time picture (zeit) explains one thing in 200 to 350 words, and the check warns above that.

DETAILS IN MEASURE
Stories need not be free of particulars or evidence. A street name, a birthday, an exact date, the name of the
priest, a house number, a line from the church book, or the short note that something stands so in the baptism
register or in a letter: welcome if it makes the scene tangible or carries the story. The yardstick is each single
particular: does it contribute to the story? Then it goes in. Is it there only because it is known? Then it stays
in the tree.

DO NOT (the check tests part of this)
1. No research path: no misreadings, archive shelfmarks, databases, text recognition, quarrels between sources about
   a date, nothing "not found yet". A document may appear as a thing in the story ("The priest copied down
   everything the field post had reported") or as a short note on how we know something ("so it stands in the church
   book"), never as a find spot.
2. No chains of names: names yes, where people act. Godparents, wedding witnesses, rows of siblings only if one of
   them acts; otherwise "all their relatives stood at the font". Never a written-out row of siblings or children:
   their number, and the one or two who act. Rarely more than six names in a story.
3. No chronicle: "born then, married then, died then" is the tree. An exact date gladly, if it matters (a birthday,
   the day of a letter), but no sequence of life dates.
4. No address of the reader: never "you", "your", "our", never "great-grandfather" from a reader's point of view
   (the words of the language: language pack, "Forms of address" and "Forbidden words"). Kinship among the people
   yes ("his daughter Anna"). Quotations from letters may address their reader, in the quotation marks of the
   language or as a block "> …".
5. Invent nothing: no dialogue, no weather, no clothing without a source; no weekday, hour, gesture, manner of
   speaking, prop or room that the source does not give (a date is not a weekday). What a source says is not made
   sharper than it says it (a cause of death is not "no bullet"). A supposition is never told as a fact: what
   rests on a chain that is not documented, or on a reading that is only probable, carries its word of doubt in
   the sentence that says it (the check reports a story on such a chain without any; language pack, "Doubt
   words"). Uncertain things sound uncertain
   ("probably", "much suggests that"; in the language of the stories: language pack). A family tale is called a
   family tale.
6. Material of other stories only in a half sentence ("Her father had once been a carter and then a smith."). A
   particular that stands in another story's kurz (geschichten.tsv) belongs to that story: here a half sentence
   and a link, never the particular itself.

SELF-REPORTS AND FAMILY RECOLLECTIONS
A person's own CV, autobiography, party form, or letter of application is their claim, not a fact. Attribute it
("he wrote", "she stated in 1952") wherever no second document supports it, and keep visible where their
versions differ. A family recollection in the narrator's indicative voice reads as fact: attribute it ("she
says") or use reported speech.

HEAD AND BODY
The head fields (untertitel, kurz, orte text, bilder text) must not state a detail more firmly than the body
does. A place that the body leaves open does not stand as certain in the summary; a year that the body calls
approximate is not bare in the subtitle.

THE LIVING (the check tests part of this)
No dramatic or private matter of anyone who is alive, in any story: divorce and separation, custody, adoption,
illness, a crime done or suffered, arrest and prison, debts, love life, quarrels. Not because a newspaper printed
it, not because a letter says it, not because an older story told it, not in a quotation, and not on anybody's wish
in a TASK. A story whose core is such a matter of someone alive is not written (say so in the report); one that only
touches it leaves it out. The check reports the plain words for these matters (language pack, "Private words") in a
story that has someone alive at its centre or beside it; what the list does not name is out all the same.
A story about someone alive is read first by that person. No quotations from private papers (letters to an office,
court or custody files), even where such a paper gives a date. A manner, a feeling, a habit or an anecdote is not ascribed to someone
alive ("she tells it as if nobody had ever doubted it"), even a harmless one. A gap about a living person is never the ending. What is
open is not told as lost ("nobody knows today"): leave it out and name it in the report as a question to that
person. A caption does not guess who is in a picture: name in the report what the family has to settle before the
story is finished.

REFERENCES TO OTHER STORIES
Where a story touches another (background story, aftermath, the same person elsewhere), it may point to it in a half
sentence and link: [die Töpferei am Bach](G:die-toepferei). Sparingly, two or three per story at most. The keys are in
geschichten.tsv in the material package. What the text does not name but belongs together goes into the field
verwandt.

ONLY WHAT IS DOCUMENTED (the check tests it)
- Every year in the text stands as a DATE at an anchored person or family, as the jahr of a place anchor, in an
  anchored chain (belege), in an anchored source, or in an anchored time picture (zeitbilder). Otherwise: leave the
  year out or add the anchor.
- A year of general history (an event the people did not take part in) is anchored by a time picture, not by a
  person who happens to have a date in that year.
- Every surname from the tree in the text belongs to an anchored person (haupt, neben or genannt) or to a line
  (linien) in the front matter.
- grundlage belegt: no year in the text may rest only on family sources. Family sources are recognised by the REFN
  marks on the SOUR record (`REFN FAMILIENANGABE` for relatives, `REFN EIGENE-ANGABE` for the researcher's own
  memories) or by a title starting "Mündliche Auskunft" ("oral information"), never by fixed source numbers.
- Where a chain (PROOF-CHAINS.md) holds differently from an older note, the chain holds. ÜBERHOLT (superseded),
  ENTFALLEN (dropped), REFN WIDERLEGT (disproved), STAT DISPROVEN: not as a fact, only in raetsel or legende.
- No sentence about kinship without a look at the person file.

MEMORIES (grundlage erinnert, ueberliefert, gemischt)
What the family tells may become a story, even without a document. It gets no warning but a provenance:
erinnert_von names the family sources (for example `@S2@`, a relative's account), and in the text every paragraph
without a documented year carries a narrative word ("His daughter tells", "as Anna remembers it", "in the family it
is said"; the words of the language: language pack, "Narrative words"). The note under the title comes from the tree
or from the field herkunft.
Tone as usual: the memory is the material, not the doubt about it.
The researcher's own memories (sources marked `REFN EIGENE-ANGABE`, for example `@S1@`) are the exception, if FAMILY.md says so: once
documents prove or disprove one, it is not told as a legend; the story is rewritten as documented or deleted
(AGENTS.md).
```

## What makes a story

At least one **carrying criterion** (field `warum`, one or two) and no exclusion. The format words are German and
stay as they are:

| warum | carries when | Test question |
|---|---|---|
| `WENDE` (turning point) | war, flight, loss, a new start, a decision | What was different afterwards than before? |
| `UNERWARTET` (unexpected) | something surprising | Would you begin it with "Imagine"? |
| `MENSCH` (person) | a person becomes tangible: character, trade, everyday life, a wording, a surviving thing | Do you know afterwards what he or she was like? |
| `WELT` (world) | the big history meets the family | Is it in school books? |
| `MUSTER` (pattern) | something recurring across generations or lines | Do you see it only across three generations? |
| `ANSCHLUSS` (connection) | adds to an existing story | not a story alone but an insert |

**Not a story:** mere life dates, pure lists of names, research path and method, repetition without anything new, a
memory without a scene or a point (becomes a task), historical context without an event in the family (becomes a
time picture, `art: zeit`, see below).

**Keep, merge or remove.** The stories of a folder are read against each other from time to time, and whenever the
rules change:
- **Keep** a story whose one sentence can be said and that meets a carrying criterion.
- **Merge** two stories that answer the same question, that tell the same turn from two sides, or of which one is
  only the background or the aftermath of the other (it was split off to stay short), and only where both stand
  on the same strand: the same people or the same household at their centre. Two stories of different lines stay
  two, however alike their subject, and link each other (`verwandt`): merged, the story would be hidden from every
  reader who sees only one of the lines. The merged story has one question, no more people as haupt or neben than
  the larger of the two had, and stays under 1,500 words; it keeps the key the other stories link more often, and the links to the
  other key (`G:<schluessel>` in texts, `verwandt`) are moved to it.
- **Remove** a story that falls under "Not a story", or that tells nothing another story does not tell. Its file is
  deleted (git keeps it), and the links to it go.
Merging and removing are decided in the main thread and named to the human, who can overrule
(`knowledge/STORIES.md`, "3. The decision").

**Weight (`gewicht`):** `3` meets `WENDE` or `UNERWARTET` and `MENSCH`, or `WELT` with a scene. `2` one criterion
clearly met. `1` nice, but dispensable. The app puts the heavier ones first when sorted by weight and among stories of
the same year.

## Format

```yaml
---
schluessel: die-toepferei              # = file name without .md; a-z, 0-9, hyphens
titel: Die Töpferei
untertitel: Ein Sommer, in dem das Mühlrad stillstand
art: szene                          # szene leben muster ort raetsel legende; zeit = time picture (below)
warum: [WENDE, MENSCH]
grundlage: belegt                   # belegt (documented) erschlossen (inferred) erinnert (remembered) ueberliefert (handed down) gemischt (mixed)
erinnert_von: []                    # for erinnert/ueberliefert/gemischt: ["@S2@"], the family sources
herkunft: ""                        # optional: own note, e.g. "Die Kindheit im Dorf erzählte Anna 2020 ihrer Nichte."
personen:                           # haupt: the story is about them; neben: part of the narrative (the app shows the story only to whoever may see all haupt and neben persons); genannt: only a name
  - {id: "@I1@", rolle: haupt}
  - {id: "@I2@", rolle: haupt}
kanten: ["@I1@>@I3@", "@I1@=@I2@"]   # parent>child, couple=couple; only edges the story carries
linien: [Muster]                    # surnames of the line (or a family "@F1@")
orte:                               # only ids from places.geojson (in orte.json: koordinaten_quelle places.geojson), a year, one sentence for the map
  - {ort: lindenau, jahr: 1902, text: "Im Sommer steht das Mühlrad in Lindenau still."}
zeit: {von: 1902-05-01, bis: 1902-09-30}  # YYYY, YYYY-MM or YYYY-MM-DD
epochen: [Kaiserreich]              # only names from epochs.tsv (fixed list; enter a new epoch there first)
belege: [K1, K2, "@S3@"]            # chains and sources; the app shows them beside the text
zeitbilder: []                      # ### headings from TIME-PICTURES.md whose years the text names (never the key of a time-picture story: that goes under verwandt)
bilder:                             # path under scratchpad/facsimiles/
  - {datei: von-anna/foto-toepferei.jpeg, text: "Ein Satz Bildunterschrift."}
verwandt: [der-brief]               # optional: stories that belong with this one without the text linking them
gewicht: 3
kurz: >
  Drei, vier Sätze: die Kurzfassung dieser Geschichte, selbst eine kleine Geschichte.
stand: {ged: abc1234, geprueft: 2026-01-15}   # commit (git rev-parse --short HEAD) the story was checked against
status: entwurf                     # entwurf (draft) fertig (done) veraltet (stale)
---

Am 3. Mai 1902 …
```

- Pictures stand in the text alone in their paragraph: `![Bildunterschrift.](bilder/<file name>)`, the file name is
  the last part of `datei`. Pictures make stories lively: where there are photos, letters, drawings or special
  documents of the people (bilder.tsv), they belong in, at the place the text is just telling about; portraits and
  family photos first. Usually two to four, no more than five; never a picture without a relation to the text, no
  motif twice.
- A video of YouTube or Vimeo about the people (bilder.tsv, kind `Video`) stands in the text like a picture, alone
  in its paragraph, with its address in the picture's place: `![What the video shows.](https://www.youtube.com/watch?v=<id>)`
  (also `https://youtu.be/<id>`, `https://vimeo.com/<number>` and, for a video not listed on Vimeo,
  `https://vimeo.com/<number>/<key>`). It is not listed under `bilder`. The caption says what is to be seen or heard and
  when it was made; the story must read complete without it, because on paper only its name and address stand, and
  a video can disappear. At most one or two, where the text is just telling about what it shows. No other address
  on the web can be shown.
- The text is plain Markdown: paragraphs, *italic*, **bold**, `> quotation`, links only to other stories
  (`[link text](G:<schluessel>)`, see REFERENCES TO OTHER STORIES). No headings, lists, tables, other links,
  footnotes, ids.
- `verwandt` (optional): keys of other stories that belong to further reading without the text linking them. The
  app shows at most five under each story: first the links in the text, then `verwandt`, then automatically stories
  with a common main person or a common edge. The check tests that every link and every entry points to an existing
  other story, and warns from four links in the text.

## Time picture (`art: zeit`)

A time picture explains the big history the family lived in, so that a teenager understands it and learns history on
the way: serfdom and its abolition, what a master potter needed, why a village lies where it lies, what a guild was,
how a railway changed a region. In the reading mode the app puts it before the first story of its epoch. It has the
same format as a story, with these rules:

```text
CONTENT
The situation of the people of that time, not the family: who decided, who worked, what one could do and what not,
what changed and why. Concrete instead of abstract: a working day, a law, a price, a road, a figure from a source.
Explain foreign words at first mention, briefly and within the sentence. Warm and calm, third person, no address of
the reader, no textbook language, no pathos. 200 to 350 words.

THE FAMILY
Exactly one sentence (two at most) says who of the family was affected: by name, without a kinship word from a
reader's point of view, only with what the person file carries. These people stand in the front matter with
rolle: genannt, nobody else; no kanten. The sentence links the story that tells about them, if there is one:
[text](G:<schluessel>).

INVENT NOTHING
Every historical statement stands in a general source that is listed in the front matter under quellen (titel and
url): Wikipedia, a memorial site, a museum, a federal agency for civic education, specialist literature.
TIME-PICTURES.md sections are material (name them under zeitbilder); take over their statements marked [ALLGEMEIN]
(general) or [ZU PRÜFEN] (to check) only after a source. What the sources do not say for certain sounds uncertain
("mostly", "often", "presumably"; in the language of the stories: language pack). Figures only from a source. No
feelings, no scene with invented people.

ONLY GENERAL TERMS ON THE WEB
WebSearch and WebFetch only with general terms ("Zunftzwang", "Zunftwesen"). Never a name, a date or a place from
the tree in a search if it points to the family.
```

Front matter: `art: zeit`, `warum: [WELT]`, `grundlage: belegt`, `epochen` (required, names from `epochs.tsv`), `zeit`
(the span it tells about), `orte` only if the region is in `places.geojson`, `quellen` (required):

```yaml
quellen:
  - {titel: "Töpferei", url: "https://de.wikipedia.org/wiki/Töpferei"}
```

The check tests: epochen and quellen are there, personen only genannt, no kanten. Years may stand within the epochs and
the time span; the other rules (names, words, length, address) apply as usual. A story that touches an epoch links
its time picture only where a half sentence already fits, and otherwise names it under `verwandt`. The field
`zeitbilder` is not for this: it takes `###` headings of `TIME-PICTURES.md` (material whose years the text names),
never the key of a time-picture story.

## Lexicon (`lexicon/<schluessel>.md`)

A lexicon entry explains a word that stands in the stories or in the tree and that a teenager does not know
(German examples: Hufner, Zunft, Seiler, Zehnt). The app shows it as an explanation at the word and on a
lexicon page; Go links the first occurrence in the text of every story (not in quotations, links, picture lines and
names).

```yaml
---
schluessel: hufner                  # = file name; a-z, 0-9, hyphens
begriff: Hufner                     # as it stands in the stories or in the tree
varianten: [Hüfner, Hufners]        # other spellings and forms; the endings of the language are recognised by Go itself (language pack, "Word endings")
epoche: [kaiserreich]               # schluessel from epochs.tsv
region: Umgebung von Lindenau
quellen:
  - {titel: "Hufe", url: "https://de.wikipedia.org/wiki/Hufe"}
geschichten: []                     # optional: stories that need the word without writing it
---

Ein Hufner hatte im Dorf einen Hof mit einer ganzen Hufe Land und ein eigenes Gespann. …
```

One to four sentences, understandable without prior knowledge, concrete (what did he do, what did he have, who stood
above him). Invent nothing: every statement stands in one of the sources; say differences by region when the source
names them ("in some regions it was called …"). Terms and variants are unique across all entries; only
words that occur (otherwise the check warns). No family in the entry, no method.

## Translations (`stories/<schluessel>.<code>.md`)

A story is written once, in the language of this folder. Relatives who read another language get the same story
in theirs: one file per language beside the story, named with the code of the language as the app writes it
(`die-toepferei.en.md`, `die-toepferei.es.md`, `die-toepferei.pt-BR.md`). The app shows a reader the version in the
language they have chosen for its pages, where there is one, and offers the others at the head of the story.

```yaml
---
schluessel: die-toepferei              # the story it translates = file name up to the first dot
sprache: en                         # = the code in the file name; a language with a pack in tools/lang/
titel: The pottery
untertitel: A summer in which the mill wheel stood still
kurz: >
  Three or four sentences: the short version, in this language.
herkunft: ""                        # only if the story writes its own herkunft: the same note in this language
orte:                               # optional: the sentence for the map at a place of the story; jahr where the story names the place twice
  - {ort: lindenau, jahr: 1902, text: "In summer the mill wheel in Lindenau stands still."}
bilder:                             # optional: the caption of a picture of the story, datei as in the story
  - {datei: von-anna/foto-toepferei.jpeg, text: "One sentence of caption."}
stand: {original: 0123456789ab}     # the state of the story's words it was made from: make -C tools translation-state KEY=…
# status: entwurf                   # optional. Without the line the translation follows its story: it is shown
                                    # wherever the story is. entwurf (draft) holds it back until someone has read it
---

On 3 May 1902 …
```

- **Only words.** A translation has no people, edges, places of its own, time, sources or pictures of its own:
  all of that is the story's, and the check refuses any other field. What the tree anchors is the same in every
  language.
- **Translate, do not retell.** Paragraph for paragraph, the same pictures at the same places (the same file, the
  caption in this language), the same links to other stories, nothing added and nothing left out. No sentence
  that explains the story to foreign readers; where a word has no counterpart (an office, a measure, a trade), it
  stays as it is and gets two or three words beside it once.
- **Names stay.** People and places are written as the tree writes them, never translated; years and dates are the
  story's, written the way this language writes them. A quotation from a document is translated and stands in the
  quotation marks of this language (language pack).
- **The rules of the story hold in this language too:** no research words, no address of the reader, the narrative
  words for what is remembered. They are in the pack of this language, `tools/lang/<code>.md` (a region is checked
  with the pack of its language: `en-GB` with `en`). The family's own lists further down are for the language of
  this folder.
- **The check** (`make stories-check`) holds a translation to its story: every year and every surname of the
  tree in the text must be anchored by the story, the pictures are the story's in the story's order, a different
  number of paragraphs is a WARNING, links lead only to stories.
- **When the story changes**, its translations are STALE: the check names the state the story is at now. Until
  the translation is brought up and `stand.original` is set to that state, the app shows the story without it.
  Only the words count: a moved anchor makes no translation stale.
- **A translation follows its story.** It has no status of its own: once the story is `fertig`, its translations
  are shown with it, and a draft story keeps them back. Where someone who reads that language is to read a
  translation first, `status: entwurf` in its head holds it back until the line is removed.

## Tasks

**Who writes.** The stories are written by the Claude Code session that does the research: its main thread hands
a task below, with its values, to a background agent, which writes the file itself. The brief for that agent is
`knowledge/STORY-BRIEF.md`; it says what no program enforces there (write only your own file, check it, commit
nothing, what the report holds), and how two readers who did not write go over a sample afterwards. Nothing is
needed for this but the account the session runs on. A family that has an API key can have the same task done by
a paid run (`cd server && make story KEY=… IDS="I1 I2" [CHAPTERS="…"] [TASK="…"]`, and `make time-picture`,
`make translation`, `make lexicon` for the tasks of those names): one run at a time, never several in parallel,
which failed and were charged all the same.

Whoever writes receives the task below with its values. MATERIAL is a folder written by Go, without a model
(`cd tools && make story-materials` for every story that is there, `KEY=…` for one, `KEY=… IDS="I1 I2"` for a
new one; into `build/geschichten-material/<KEY>/`): `personenkreis.md`,
`personen/<ID>.md` (everything about one person), `stoff.md` (the sections from RAW-MATERIAL.md, chains, contradictions and
time pictures about these people, with a table of contents of lines at the top), `bilder.tsv` (pictures with a path
under `scratchpad/facsimiles/`), `orte.json` (places with `schluessel` = id from places.geojson), `geschichten.tsv` (all
existing stories: schluessel, titel, kurz, hauptpersonen; the targets for references). For a story that is there
already the package holds the story's own people, whatever IDS names. The package is the material: a facsimile that
`bilder.tsv` lists may be read for what it shows, and a particular taken from it that no person file carries is
named in the report, so that it can be entered in the tree; other files of the folder are not material.

**New or harvest** (Neu oder Ernte). Read this file completely, then the TASK, then from MATERIAL what you need
(stoff.md through the table of contents, not entirely). If there is CHAPTERS (chapters from an older family book): they
are the material and the tone; take over what carries, and strike address, method, chains of names and dates,
transitions, the line of references and everything another story tells. Check every fact against the person files;
what is not there drops out or is marked as a memory. Write exactly one file, `stories/<KEY>.md`, with the
full front matter (`stand.ged` = STATE, `status: entwurf`). Read your draft once as the reader it is for: does the
first sentence put them somewhere, does every paragraph pass the measure of LENGTH, could the last sentence stand under
another story? Then check it with `make -s -C tools stories-check KEY=<KEY>` and fix every finding until no ERROR
comes any more. The main thread checks once more afterwards.

If `stories/<KEY>.md` is there already, the task is a **rewrite**: the story is told anew from the material, not
from the old text. The old text does not shape the new one, and what it knew is not lost:
1. Of the old file read only the front matter: its anchors (people, families, places, chains, sources) and its one
   sentence (kurz). Do not read its text yet.
2. Plan and write the story from the person files and stoff.md by these rules, as if there had never been one. Keep
   the anchors unless the new text needs others.
3. Then read the old text once, as an audit, and take nothing over because it was there. What it said with doubt
   ("probably", "much suggests that") stays in doubt in yours unless a chain in stoff.md now proves it: a rewrite
   never turns an indication (a chain whose status is not the documented one) into a fact, and never states more
   than the material does. A fact it had that the material carries and that your story lacks: does the story need
   it? Where its opening already stood inside a moment the material gives, yours is at least as good or takes it.
4. A rewrite is told better, not longer: each paragraph passes the measure of LENGTH, and what another story of the
   folder already tells stays a half sentence with a link (`geschichten.tsv` in the material package lists them).
`stand.ged` = STATE, `status: entwurf`: the family reads it again before it is shown. Say in the report both
lengths, what the old text had that the new one leaves out, every word of doubt the old text had and where it
stands now, and every particular that the old text did not have, with its place in the material.

**Correction** (Korrektur). The findings of the check are in the task, errors and warnings. Fix each in
`stories/<KEY>.md`: add an anchor if the tree carries the statement (look it up in the person file), otherwise
change or strike the sentence. Never keep a statement the tree does not carry. A warning is fixed like an error where
its remedy is in the story (too many pictures: keep those closest to the text; a time picture that is too long; a
paragraph without a narrative word). Where its remedy lies in the tree or with the family (a short form the tree does not know), leave the
story and name the warning in the report.

**Update** (Nachführung; the check reports STALE). Read the story and the changed records (person files), adapt the
text, set `stand.ged` to STATE. If a memory is now documented: `grundlage` changes, the memory stays as what was there
first. If it is disproved: `art: legende`. For a source marked `REFN EIGENE-ANGABE` (the researcher's own memory, if
FAMILY.md says so): not as a legend, but rewrite it as documented or delete the story.

**Translation** (Übersetzung; the paid run: `cd server && make translation KEY=… LANG=<code>`). Read this file completely
(especially "Translations"), the story `stories/<KEY>.md` and the language pack of LANG (first its
section "For the writer", then its word lists). Write exactly one file, `stories/<KEY>.<LANG>.md`, with
the front matter of a translation (`stand.original` = STATE, no `status` line: it follows its story). If the file
is there already, the story has moved on: read both, bring the translation up to the story and change only what
the story changed; a `status` line that stands there stays as it is. Then
check with `make -s -C tools stories-check KEY=<KEY>` (exactly so) and fix every finding of your
file until no ERROR comes any more; never change the story. Report as answer, three lines: what was hard to carry
over, which words stayed in the original, what a reader of that language should look at.

**Time picture** (Zeitbild; the paid run: `cd server && make time-picture KEY=… IDS="…" TASK="…"`). Read this file completely
(especially "Time picture"), the TASK, `epochs.tsv`, the matching sections of `TIME-PICTURES.md` and from MATERIAL
the person files of the family members (IDS) for the one sentence about them, `geschichten.tsv` for the link to their
story. Look up the general history with WebSearch and WebFetch (general terms only); sparingly: usually three to five
good sources, do not read every page found. Write exactly one file, `stories/<KEY>.md`, with the full
front matter (`art: zeit`, `quellen`, `stand.ged` = STATE, `status: entwurf`); if the file is there already, this
is a rewrite by the same rules and within the same length (a time picture is never rewritten as a story: it would
grow into one). Check it with `make -s -C tools
stories-check KEY=<KEY>` (exactly so, with the relative path and without cd: only this call is
allowed) and fix every finding. Report as answer, three lines: what the time picture explains, which sources, what
stayed uncertain.

**Lexicon** (Lexikon; the paid run: `cd server && make lexicon TERMS="…"`). Read the section "Lexicon" of this file and
`epochs.tsv`. For every term in TERMS: look up how it stands in `stories/*.md` and in the tree
(`tree/family.ged`, read only) (spelling, forms, meaning in the sentence); look it up with WebSearch and WebFetch
(only the term, never a name or place from the tree); write `lexicon/<schluessel>.md`. If a term stands neither in the
stories nor in the tree, or you find no source that explains it: no file, name it in the report. Then `make -s -C
tools stories-check`: no ERROR in the lexicon. Report as answer: one line per term (written, with source, or why
not).

Tools: Read, Grep, Glob, Write, Edit and the check; write only `stories/<KEY>.md` (Translation: only
`stories/<KEY>.<LANG>.md`; Lexicon: only `lexicon/*.md`). No commit, no import, and never one of the paid runs
(`make story`, `make time-picture`, `make translation`, `make lexicon`, `claude`). Research only for time picture
and lexicon: WebSearch and WebFetch for general history. A finding of the check whose remedy is not in your file
(a word that is also a surname and belongs on the list below; a short form the tree does not know) you do not
write around: name it in the report.
Report as answer, three lines: what the story tells, what was struck, what is open.

---

## Forbidden words

Entries here add to the forbidden words of the language pack (`tools/lang/<code>.md`, "Forbidden words"): a list
like the one of the surnames below, with `*` at the end of a word for "also with an ending".

## Words that are also surnames

Surnames from the tree that are at the same time ordinary words or first names; the name probe skips them. The entries
below are neutral examples: replace them with the surnames of your own tree that are also words or first names.

- Töpfer
- Becker
- Zimmermann
- Wagner
- Sattler

## Narrative words

Entries here add to the narrative words of the language pack (`tools/lang/<code>.md`, "Narrative words"): a list
like the one of the surnames above, with `*` at the end of a word for "also with an ending".

## Quantity words

A four-digit number in a story is read as a year. The word after it says where it is an amount instead ("1500
Mark", "1840 Einwohner"): the language pack lists money, measures and counted inhabitants (`tools/lang/<code>.md`,
"Quantity words"). Entries here add to that list, for a coin or a measure of the family's region; with `*` at the
end of a word for "also with an ending". Do not list a word that also follows a year in a sentence (people, houses):
a year without an anchor would pass.
