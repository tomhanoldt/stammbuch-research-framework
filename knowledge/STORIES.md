# From documented research to stories that a family reads

> Experience from a real research project (December 2026), generalised: it contains no details about the family it was
> learnt from. Portals and offices change their interfaces, prices, holdings and rules; observations therefore carry
> their date. Whoever experiences it differently adds that here (with a date).
>
> This file tells how the way of writing stories came about in the original project. Where it differs from
> `STORY-PROMPT.md` and the template files, those hold.

This document describes how a family research project turns its stock (tree, proof chains, notes) into short texts that can be read on their own. It rests on a concept paper of 22.12.2026, two sample texts with annotations, the writing rules in force, the raw-material holdings (notes and time pictures) and about 60 finished stories. Where something is inferred from the rules and not documented in a text, it says so.

---

## Why stories and not books or chronicles

The project began differently: a model wrote a whole family book for each person, from the tree, the notes and a package of material, in stages (plan, chapters, editing, short version). Four such books were produced and then taken apart using examples. Three criticisms came out of that, and each led to a decision.

### The three faults of the books

**Too documentary.** The research path became the narrative: "Lange sah es so aus …" ["For a long time it looked as if …"], a misreading and its correction, an authority file that had been wrong, an archive that has recently received a personal archive, an afterword about the procedure, and under every chapter a line with the evidence numbers. All of that was true. But it belongs with the person in the tree, in the proof chain and in the list of contradictions. In the book only the person who did the research reads it; the family wants to know what happened.

**The personalisation was a sham.** The same story was rewritten and paid for again for each reader, with the only difference being "your great-grandfather" against "your grandfather". The form of address also forced a kinship word into every paragraph ("He is your great-great-uncle", "The two are your great-great-great-great-great-grandparents"). Two books for readers with the same circle of people had different chapter divisions, because the planning run rolled the dice anew each time.

**Bloated.** Everything that was in the package of material wanted into the chapter: six godmothers at a baptism, seven siblings with their years of birth, four home addresses one after another, a brooding over the names of two half-sisters. The mechanism: every stage is a model that mistakes length for diligence. The plan has to cut twelve chapters out of a mountain of material, every chapter run fills its package, and the editing cuts what it has not read. According to the concept paper the remedy is not a better prompt but a smaller unit, written once and from then on only compiled.

Then there were the costs: 25 to 33 USD per book, over 120 USD for four, and every change in the data cost everything again. A story, by contrast, cost about 1 to 2 USD, once.

### What was decided from this

| Decision | Reason |
|---|---|
| **The unit is the story**, not the book: one thing that one would tell at the kitchen table (a day, a document, a person at a turning point, a pattern, a village, a year). It stands on its own: readable without predecessors, complete without successors. | A small unit is written once, checked once and read by everyone. Compiling costs nothing and needs no model. |
| **One question per story.** Whoever cannot sum it up in one sentence has two stories. | Prevents the mountain of material. The field `kurz` (three, four sentences) is the test. |
| **One strand per story** (28 Dec 2026). The people at its centre and beside it (haupt, neben) are of one line or one household; anyone of another strand is `genannt`. Stories of different lines are never merged. | The app shows a story only to a reader who may see all its haupt and neben people, and a part of the family may be given the app with only its own strands. A story that gathers several strands is lost to every reader who sees one. Small stories reach more readers. |
| **Length by material, never by a number.** A story is as long as what is known and worth telling carries it; the measure is the paragraph (something new from a source, a moment told closely, or a turn). A time picture 200 to 350 words; over 1,500 are two stories. | Length is no mark of quality, in either direction. The first sixty stories ran long because background and descriptions of objects filled them (rule of 24 Dec 2026, below); the limit of 700 words that followed then cut stories whose material was rich (rule of 28 Dec 2026, below). The rule is there against filling, not against telling. |
| **Third person, names instead of kinship words, no form of address.** How people are related to each other is said by the tree or a line above the text, not by the paragraph. | The same story applies to all readers; the kinship word is the program's computing work, not narrative material. |
| **No method in the text** (misreadings, archive routes, databases, "not found", disputes over dates between sources). What a source is, the tree says. A document may appear in the story as a thing. | The research path is a different genre. It stays in the tree, the proof chain and the list of contradictions. |
| **No chains of names and dates.** Godparents, marriage witnesses and rows of siblings only if one of them acts; one year per turn. "Born then, married then, died then" is the tree. | Chains are a directory, not a narrative. When three dates stand in a row, they must be the punchline. |
| **No curriculum vitae, no chronicle.** A "life" is a person at a turning point. | A whole life cannot be told; a turning point can. |
| **Not every find becomes a story.** What is required is a carrying criterion, and no exclusion (see below). | Otherwise the collection grows by quantity of material instead of narrative value. |
| **No transitions between stories.** The order comes from place, year and person above the text, not from bridging sentences. | Transitions are filler and turn false with every other order. |
| **The tree stays the source of facts.** The story tells, the tree documents. Every story names its "anchors" in the head (people with a role, edges, lines, places, time span, sources, pictures), and a program checks every year and every surname in the text against these anchors. | That way the human read-through is needed only for the question whether an interpretation holds, not for every figure. |
| **One Markdown file per story with a head (YAML), not notes in the tree format.** Only the import turns it into notes on the tree. | The GEDCOM note format has no fields, poor diffs and only one writer; a small file per story allows parallel runs and readable changes. |
| **Stories arise when a find is worked in**, one per find, not fourteen at once per book. | The material is fresh, the context is at hand, and no pile builds up. |
| **Compiling without a model.** Preface, connecting line and map come from templates and the tree; a model writes only stories and their updates. | Cost zero, always current. A repetition of two sentences between two stories is not a fault in a reader. |
| **One short version per story** (field `kurz`), written by the author of the story. | An abridging editor cuts what it has not read. |

### Memories and handed-down accounts are stories

What the family tells may become a story even if no document supports it. It gets no warning, but an **origin**: a friendly note ("so erinnert es …" ["this is how X remembers it"], "so erzählt man es in der Familie" ["this is how it is told in the family"]). For this every story carries the field `grundlage` (basis: belegt = documented, erschlossen = inferred, erinnert = remembered, ueberliefert = handed down, gemischt = mixed). The reason for the decision: a family that gets its tales back only with warnings about errors stops telling them. And: the memory is the material, not the doubt about it.

If a document comes later, the rule is: if it confirms the memory, the basis changes (`belegt` or `gemischt`), and the memory stays as what was there first. If it refutes it, the story becomes a legend, `legende` (see "The kinds"). One exception applies when the researcher is the witness: the researcher's own memories are not told as soon as a document confirms or refutes them; the story is then rewritten as documented or deleted, never left standing as a legend.

### What was rejected

- **A family book per person** ("written once per person"): replaced, later struck out entirely. Webtrees filters the stories by a login's own people and leads through them in time order in reading mode. The decision was taken on 22.12.2026, the same day as the draft of the concept paper.
- **Chapters, the planning, editing and short-version stages:** struck out. No plan that rolls the dice anew every time.
- **The idea of taking side paths and dead ends into the book** ("We followed this name, and it did not lead to us"), to show the work: it remained as an exclusion (research path, namesakes). Such finds stay raw material, with the mark `GESCHICHTE: nein`. Only where a namesake carries a question himself can he be material for a riddle story (`raetsel`).
- **A chapter "What we do not know"** that retells open threads: replaced by independent short riddle and legend stories.
- **A form of address from a reader's point of view** ("your great-grandfather"): see above.
- **Transition sentences, an evidence line under the chapter, an afterword about the procedure.**
- **Historical context as a paragraph in the story.** At most two, three sentences per story, as the situation of the people. Everything further lives in time pictures of its own and in the lexicon.
- **Interpretations of proofs as "FUERS BUCH" notes ("for the book") in the tree.** There are no new ones; interpretations belong in stories, the tree stays sober.

### What makes material a story

At least **one carrying criterion** (field `warum`, one or two abbreviations) and **no exclusion**.

| Abbreviation | Carries when … | Test question |
|---|---|---|
| `WENDE` (turning point) | war, flight, loss, a new start, a decision | What was different afterwards from before? |
| `UNERWARTET` (unexpected) | something surprising | Would one begin it at the table with "Imagine that"? |
| `MENSCH` (person) | a person becomes tangible: character, occupation, everyday life, a wording, a surviving thing | Does one know afterwards how this person was or lived? |
| `WELT` (world) | the big history strikes the family | Is it in school textbooks? |
| `MUSTER` (pattern) | something recurring over generations or lines | Does it show only when three generations are laid side by side? |
| `ANSCHLUSS` (connection) | supplements an existing story | Does it make an existing story better? On its own it is only an insert, not a story of its own. |

**Exclusions**, even if a criterion seems to apply: bare life dates; pure lists of names (godparents, marriage witnesses, rows of siblings, the residents of a house in a census); research path and method (misreadings, negative findings, index finds, disputes over dates, archive routes); repetition without anything new (the third hasty wedding is a half-sentence in the first, not a story of its own); memory without a scene or a statement ("he was in the war, do not know where"; becomes a task until a scene is added); historical context without an event in the family (becomes a time picture).

**Weight** (`1` nice, but dispensable; `2` one criterion clearly met; `3` meets `WENDE` or `UNERWARTET` and `MENSCH`, or `WELT` with a scene) is an editorial number, not a measurement. The human may change it by hand after the read-through.

---

## From find to story

The material's path has eight stations. Every step has an owner, so that nobody takes a model for something that only a human can decide.

### 1. The find and the report (research agent)

A piece of research delivers a report in fixed parts: *newly documented*, *new lead*, *negative finding*, *side finds for the stories*. The report writes nothing into the tree and nothing into a story.

### 2. Working it in at four places (main agent, in the human's sight)

Every report is worked in, and at four places, not only in the tree:

1. **Tree** (GEDCOM): facts with source, quality level on the citation, status on parent-child edges, counter-evidence, place hierarchy.
2. **Proof chains:** a new or changed chain with the people involved.
3. **Raw material** (the notes file): side finds, namesakes, dead ends, historical context. **Every sentence marked** ([BELEG], [INDIZ], [ALLGEMEIN], [ZU PRÜFEN]; template in the section "Keeping the raw material"), with person IDs, only what is not yet a story.
4. **Story:** the decision below.

### 3. The decision: story, insert or no (main agent, the human can overrule)

The main agent checks the find against the table of carrying criteria and exclusions and writes the result as a mark on the section of the raw material:

- `GESCHICHTE: <schluessel>`: a new story is written (or the existing one is updated);
- `GESCHICHTE: <schluessel> (Einschub)`: the material is only `ANSCHLUSS` and goes into an existing story as a paragraph (Einschub = insert);
- `GESCHICHTE: nein (<exclusion>)`: with the reason (names without a scene, research path, side line without a scene, historical context without an event, same name only, attribution open).

If it becomes a story, the main agent at the same time fixes `art`, `warum`, `grundlage` and `gewicht`. A pure historical-context find becomes `GESCHICHTE: <schluessel> (Zeitbild)` or waits as time-picture material.

A find that is only a date gets no entry: it stands in the tree.

### 4. The package of material (a program, not a model)

For each story a program writes a small package: the overview of the circle of people and one file per named person (everything the tree knows about them), the sections of raw material, chains, contradictions and time pictures that belong to these people, with a table of contents, the people's pictures, the places with their keys and the list of all existing stories (key, title, short version, main people; these are the targets for cross-references). The run reads from it only what it needs; it does not get the whole stock.

### 5. The run (model; the strongest model for new work, a cheaper one for updates)

**Who runs it (rule of 29 December 2026).** The session that does the research writes the stories: its main thread
hands the task to a background agent with the brief of `knowledge/STORY-BRIEF.md`, one agent per strand of the
family with three to four stories. Very few families have an API key, and a round of about sixty rewrites over the
paid run (`make story`, one `claude -p` per story) used up a key in one night; runs started in parallel failed and
were charged all the same. The paid run stays for a family that has a key, one run at a time. What its Makefile
enforced (one file, the correction pass, no commit) has no enforcement for an agent of the session and stands in
its brief; and because nothing but the check reads a round of fifteen writers, two fresh agents read a sample
against the material afterwards. In the first such round they found faults the check had passed.

A run writes **exactly one** file. It reads the writing rules, the task (what is to be told, kind, carrying criteria, basis, weight) and the material, checks every fact against the people files and strikes whatever is not there. It starts the check itself and fixes every error message until none comes. It reports in three lines: what is told, what was struck, what is open. It writes only its one file; it commits nothing. As a guide value the concept paper gave 1 to 2 USD and 3 to 5 minutes per new story, 0.3 to 0.8 USD per update.

Runs come in four kinds: **new or harvest** (taking a piece over from an old chapter, striking the form of address, method and chains), **correction** (the check's messages are fixed; never keep a statement that the tree does not support), **update** (the story is stale because an anchor has changed) and the special runs for **time picture** and **lexicon**.

### 6. The check (program, with tests against synthetic data)

It checks every file by machine:

1. **Head:** mandatory fields, kind from the list, every person ID, edge, line, place key, every chain and source, every picture path exists; edges match the tree; no refuted person as an anchor (except in riddle and legend). A picture in the text is one of the listed files; an address on the web in a picture's place is a video on YouTube or Vimeo with a caption, nothing else.
2. **Year check:** every four-digit year and every date in the text occurs as a date on an anchored person or family, on a place anchor, in an anchored chain or source, or in a quoted time picture. A four-digit number before a word of quantity (money, a measure, counted inhabitants: the language pack's "Quantity words" and the family's) is an amount and is left alone.
3. **Name check:** every capitalised surname from the tree in the text belongs to an anchored person or line. A word at the start of a sentence that the same text also writes small is an ordinary word there (a conjunction that is also somebody's surname); a rank or a trade that is also a surname goes on the family's list. A compound surname (two surnames, a double name with a hyphen) is borne part by part: its bearer may be called by either. A list of surnames that are also ordinary words is passed over.
4. **Word check:** forbidden words (German, as the stories are German: Texterkennung [text recognition], OCR, Index, Scan, Normdatei [authority file], Signatur [shelfmark], Beweiskette [chain of evidence; the bare word Kette is also a chain of iron and is allowed], Recherche [research], Fundstelle [place where found], Datenbank [database], Transkript [transcript], "wir fanden" ["we found"], "am Original" ["at the original"], "verlesen" [misread], "nicht gefunden" [not found] and the kinship prefixes Urgroß- and Urur- [great-]) outside quotations; "dein" [your] and "unser" [our] outside quotations.
5. **Length check:** a time picture above 350 words: WARNING; any story above 1,500 words: ERROR (two stories); more than six anchored people with the role haupt or neben: WARNING. A story of another kind has no number (rule of 28 Dec 2026).
6. **Quotation check:** every quotation must stand word for word in a note, chain or report that the head names. It is the most expensive check and should at first only warn.
7. **Basis check:** with `belegt` no anchored statement may hang only on family sources; with `erinnert`, `ueberliefert`, `gemischt` the field `erinnert_von` (remembered by) must be filled, and every paragraph without a documented year carries a narrating word ("erzählt" [tells], "erinnert" [remembers], "in der Familie heißt es" [in the family it is said]).
8. **Staleness:** a hash over all records of the anchors reports when an anchor has changed since the state of the check. A new or completed research task does not count as a change: it is not a fact that a story tells.

What the check cannot do: tell whether an interpretation holds and whether something sounds invented.

### 7. The read-through (human)

The human reads the story, follows at least some of it to its anchors in the tree, and checks whether the interpretation holds, whether anything sounds like invention, whether an identification is told too strongly and whether living people become visible. Until then it is `status: entwurf` (draft). Only the human sets `status: fertig` (finished); only then do members see the story in webtrees.

### 8. Release and upkeep

After release the app shows the story on person, family and place, in "My stories" ("Meine Geschichten"), in reading mode and in the index. If the check later reports STALE, someone reads the story against the change, an update run adjusts it, and the state is set anew. A find that changes an existing story (a new date, a refuted assumption) takes the same route.

A family with readers of more than one language does not write its stories twice. A story is written once; a
translation is a second file beside it that carries only the words, one per language, and the check holds it to
the story: the same years, the same names, the same pictures, the words checked with the rules of that language.
The translation names the state of the story's words it was made from, so a story that is corrected later drops
its translations from the app until they are brought up, instead of showing two versions that disagree. A
translation has no status of its own: it is shown wherever its story is, so releasing a story releases what was
translated from it, and `status: entwurf` in a translation holds that one back for a reader of its language
(decided on 27 December 2026; before that every translation was a draft until someone set it to `fertig`, which
left finished stories without the translations made for them). This was
added on 23 December 2026, when a family with relatives who read another language was started from this
framework; no real story had been translated yet at that point, so the rules in `STORY-PROMPT.md` ("Translations") are a first version.

The state is a commit hash (`stand.ged`). Whoever rewrites history (amends or rebases a commit that a story names)
must set `stand.ged` of those stories to the rewritten commit, even when the tree's content is unchanged: once the
old commit is gone, the check cannot read the old state and stops the import with an error. In the original
research one rewritten commit meant eleven stories to move (23 December 2026). The simplest rule is not to rewrite
commits that stories name.

### Who decides what

| Role | Task | Not |
|---|---|---|
| **Human (researcher, family)** | asks questions; supplies the family's memories as a source; changes the weight; read-through; release; decision in borderline cases (namesakes, perpetration, the living) | does not write every sentence |
| **Main agent** | working in at four places; the decision "story / insert / no"; the material and the brief for the run (`knowledge/STORY-BRIEF.md`); reading the reports; starting updates and the counter-readers | does not write the story itself |
| **Run agent** | writes its few files, one per story; checks itself; reports per story (both lengths, new particulars with their place, words of doubt) | changes nothing outside its files, does not commit, does not decide on release |
| **Counter-reader** | reads a sample of a round against its material | wrote none of it, changes nothing |
| **Check program** | head, years, names, words, length, quotations, basis, staleness | does not judge any interpretation |

As a last rule on visibility: give the role `neben` in the head only to people who are part of the narrative. The app hides a story if a member may not see a `neben` person (data protection for the living). `genannt` is for a bare name.

---

## The kinds

**Short and human (rule of 24 Dec 2026).** After about seventy stories the family's verdict was: the historical
background is far too long, and so are the descriptions of objects; nobody wants that in a warm family story. Since
then: background in one or two sentences, only what the people's lives need at that point, the rest in a time picture
that is linked; an object, a document, a building or a place in one sentence, no inventory; people instead of facts
(who they were to each other, what a thing meant to them, what it changed, what ties them to the family that reads);
fewer dates in a row, nothing explained twice. Nothing is invented for it: warmth comes from choosing and ordering
what is known.

**Length by material (rule of 28 Dec 2026).** The limits per kind that came with "short and human" (700 words, 600
for a riddle or a legend) did what they were for and one thing more: a life with a row of newspaper articles,
letters and three generations of one trade in it did not fit into 500 words without losing what made it worth
telling. The verdict of the person who runs the research: where so much comes together, the length has to be defined
more softly; the rule is only there so that a story is not filled up with empty talk or with hard facts nobody
wants. Since then a story has no number. Its measure is the paragraph: each one brings something new from a source,
a moment told closely, or a turn, and one that does none of these goes. Padding is named (facts that change nothing
for the people, general history, repetition, sentences about how remarkable something is). The check keeps two
numbers: a time picture is warned about above 350 words, and any story above 1,500 is an error, because by then it
is two. The same day the prompt got what it had lacked, how a story is told and not only what it must not contain
("Told, not reported", below), and the stories of the folders are read again: rewritten, and looked at for whether
two belong together or one should go (the prompt, "Keep, merge or remove").

The field `art` (kind) determines tone, checking and length. The values below are derived from the rules and from the holdings; the lengths are word counts of the text without head and picture lines for the finished stories (range, mean). Of the 60 finished stories, 18 belong to `leben` (life), 16 to `szene` (scene), 12 to `zeit` (time picture), 8 to `muster` (pattern), 3 to `legende` (legend), 2 to `raetsel` (riddle) and 1 to `ort` (place).

### szene

**Material:** a day, a document, an action to which a date, a wording or a surviving thing can be tied: an entry with a time of day, a form, a newspaper page, a letter, a court decision, a list with numbers.
**Structure:** opening with the thing and its date, often a wording. Then the people and their situation, briefly. Then the turn: what does the thing reveal, what stands behind it? The close goes back to the thing or to its consequence, often with a number or a short sentence that closes the arc.
**Length:** by the material (24 to 28 Dec 2026: up to 700 words; before: up to 800); in the holdings 340 to 780, mean about 530.
**Typical faults:** the research path creeps in (how the document was found). Two scenes in one (the tell-tale sign is the phrase "and besides"). The background is told at length instead of being linked in a half-sentence. The thing is explained instead of being left standing. Invented additions: weather, clothing, thoughts.

### leben

**Material:** a person at a turning point, documented in two, three sources that show a break against each other: a change of occupation, a move across a national border, loss of a position, advancement after long years, a decision that a name in the register reveals. Never a whole curriculum vitae.
**Structure:** opening with the most exact moment of the turn (a day in the register, a wording), then a short look back at the before, then the after and, where it exists, the gap ("warum, sagt kein Papier" ["why, no paper says"]), finally a return to the opening picture or a contrast that interprets the turn.
**Length:** by the material (24 to 28 Dec 2026: up to 700 words; before: up to 1,200); in the holdings 280 to 950, mean about 580.
**Typical faults:** chronicle (date after date); lists of godparents and siblings; home addresses without action; a second life in the same text; the hero is idealised instead of interpreted.

### muster

**Material:** the same thing shows itself only when three or more generations or lines are laid side by side: an occupation over generations, fathers who die before their daughter's wedding, a family from which no one gets out, the rise and fall over a century.
**Structure:** a question that the pattern poses ("Wer verlässt die Schmiede?" ["Who leaves the smithy?"]), an opening with the most concrete case, then the other cases as counterparts, not as a series of curricula vitae, then the interpretation, at the end the open question or the break in the pattern.
**Length:** by the material (24 to 28 Dec 2026: up to 700 words; before: up to 1,200); in the holdings 440 to 780, mean about 620.
**Typical faults:** counting generations; name soup (the check demands "at most six names"); single lives one after another without the pattern being brought together; repetition without anything new (the second case brings nothing that the first did not show); material that would be a story of its own is taken along at length.

### ort

**Material:** a village, a street, a region as the family experienced it: many relatives in one place, an influx from the neighbouring valley, a family name that every scribe spells differently.
**Structure:** opening with an entry in which the place itself occurs, then distance, border, language, spelling of the name; then the people who arrived there; a close that shows how the newcomer became someone "from here".
**Length:** by the material (24 to 28 Dec 2026: up to 700 words; before: up to 1,200). The holdings contain only a single story of this kind (about 680 words, basis `erschlossen`), so the derivation is thin.
**Typical faults:** travel guide, local chronicle instead of people. The geography is explained instead of being told as the situation of the people. A time picture is disguised as a place story.

### raetsel

**Material:** an open question, told as a question: a name on a form with empty fields behind it, a father whom only the family names, a man who must have witnessed a wedding, a person whose attribution rests on a similarity of names.
**Structure:** opening with the little that is there (a line, an empty field). Then the family's account, if there is one, and why it cannot be pinned down. Then candidates with "what speaks for it" and "what speaks against it", explicitly as candidates. Then what would decide the question (a file, a single answer from a living person). The close names the gap and breaks off there ("… ein Name, und dahinter ein leeres Feld" ["… a name, and behind it an empty field"]).
**Length:** by the material (until 28 Dec 2026: up to 600 words); in the holdings 390 to 480, mean about 430.
**Typical faults:** the candidate becomes a fact. Three unknowns in one sentence without the text saying that there are three. The language of research ("noch nicht gefunden" ["not yet found"], "Archiv X ist zu prüfen" ["archive X is to be checked"]) instead of the language of the gap ("kein Papier nennt" ["no paper names"]). The riddle is solved before it is posed.

### legende

**Material:** an account of the family that can be checked against the data: a kinship with a famous person "over a few corners", an inherited thing with a great origin, a migration legend told in many places, an ending that the family tells as it needs it.
**Structure:** opening with the account, word for word and benevolent. Then what the data say about it. Then the true core or the place where the account could arise (a common first name that makes two men confusable), and why a family tells it so (a gap is hard to bear, a place or a famous name fills it). The close leaves the account its dignity: it was careful enough to be able to be true, or it said something true about the tellers.
**Length:** by the material (until 28 Dec 2026: up to 600 words); in the holdings 310 to 380, mean about 350.
**Typical faults:** exposure. The text knows better and says so loudly. Yet the memory is the material, not the doubt about it. The legend is confused with a riddle (legend: there is an account; riddle: there is a question). The source of the account is not named in the prose ("so erzählt es …" ["this is how X tells it"]).

### zeit

**Material:** the time picture: the big history in which the family lived, explained so that a teenager understands it (manorial lordship, guilds, a world war, a divided country, emigration). The family appears in one sentence. (In the concept paper `zeit` was still "a year that struck several lines"; in the holdings it then became the time picture; see "What stayed open".)
**Structure:** opening with a number, a law or a working day ("Bis zu zwölf Stunden stand der Geselle an der Esse" ["Up to twelve hours the journeyman stood at the forge"]), then who decides who works, then what changed and why, then numbers with an open dispute ("schwanken zwischen …" ["vary between …"]), at the end a sentence about the people of the family with a link to their story.
**Length:** rule 200 to 350 (until 24 Dec 2026: 300 to 500); in the holdings 440 to 500, mean about 465.
**Typical faults:** textbook language, pathos, unsupported numbers, an invented scene with invented people, the family at length instead of in one sentence. An epoch that is not in the fixed list.

---

## Craft

The two sample texts attached to the concept paper come with a comparison with the old book chapter: **Weg (Methodik)** [away (method)], **Weg (Recherchefrage als Erzählung)** [away (research question as narrative)], **Weg (Zeitkontext, der nur Länge macht)** [away (historical context that only makes length)], **Weg (gehört in eine andere Geschichte)** [away (belongs in another story)], **Weg (Anrede)** [away (form of address)], **Neu** [new]. From this and from the finished stories the following can be read off. Example sentences are invented (the Muster family).

### Told, not reported

Until 28 Dec 2026 the prompt said at length what a story must not contain and little about how one is told; the
stories were correct and read like research reports in prose. What it says since then comes from the craft of
narrative journalism and of writing family history, and from what is documented about instructing a model:

- **A report hands over what is known; a story lets the reader be there.** One or two moments are told closely, the
  years between them in a sentence (Jack Hart on the ladder of abstraction: down to the scene, up only for meaning).
  A string of names and dates is correct and dead.
- **Open inside a moment chosen from what is known**, then who, where, when. Chosen, not invented: once one detail
  is made up, every other is suspect.
- **One telling particular** ("get the name of the dog", Roy Peter Clark), concrete nouns, active verbs, the short
  sentence for the hard fact.
- **End on something to see or hear**, not on a summary or a moral: a good ending says "over" and fixes the point
  by implication (Chip Scanlan, "Putting Endings First").
- **What is not known is said once and plainly**; hedges are not stacked. Where the record of a person is silent,
  what is documented about people like them may stand in, named as that.
- **Feelings by what people did, wrote and kept**, or by what a relative tells. Writing guides that ask for the
  look on a face and the smell of a kitchen are followed only where a source supplies them.
- **For the model:** it is told what to do and why, more than what not to do; it gets a reader to write for; it
  plans before it writes; and it gets pairs of the same facts told twice, several and unlike each other, marked as
  showing a difference, so that it does not copy their surface (Anthropic's guidance on prompting: positive
  instructions, reasons, varied examples). The patterns that make a text sound machine-made in any language are
  named with their reason: the contrast set up to be knocked down, the reflex group of three, the sentence that
  states significance, the closing summary.
- **Length without a number:** a model follows short length targets and misses long ones, and a number says
  nothing about substance. Editors cut by asking what a paragraph or a word adds; that is the measure here.

Not settled by any source read: a lower bound for a story, and how much of this a model keeps to over a long text.
Read: Hart (Nieman Storyboard, interview on "Storycraft"); Clark, "Fifty Writing Tools" (Poynter); Scanlan,
"Putting Endings First" (Poynter); Lynn Palermo, The Family History Writing Studio; Anthropic, "Prompting best
practices"; Wikipedia, "Signs of AI writing"; LIFEBench (a benchmark of how models follow length instructions).

**What the first rewrites showed (review of 28 Dec 2026).** Eight rewrites were read against their old texts and
the material by a reviewer who knew nothing of how they had been received. Where the sources were registers the
rewrites were clean and better. Where the model had to find a moment it staged one: a weekday that was another
day, a manner of telling ascribed to someone alive, an indication retold as known, and a living man's divorce
taken from a newspaper. The person who runs the research set two rules as absolute on reading that: a supposition
is never told as a fact, and a story holds no dramatic matter of anyone alive. Both are in the prompt and in the
hard rules, and each has a net in the check (a list of private words for a story with someone alive in it; a word
of doubt where a story rests on a chain that is not documented). The nets catch the plain cases only. A rewrite
is told anew from the material since then, with the old text read afterwards as an audit of doubts and facts: the
old stories were written under older rules and should not shape the new ones, but they hold the research's
caution, and the review's worst findings were doubts that a rewrite had dropped.

### Opening

The story begins with the most concrete thing there is: a date with a time of day from a register, a wording, a thing with its features, a number. Never with the epoch ("Im 19. Jahrhundert …" ["In the 19th century …"]) and never with the occasion of the research. An opening with a quotation works if the quotation already contains the punchline. A small newspaper advertisement ("Werkstatt zu verkaufen, ev. gegen ein Haus auf dem Land zu vertauschen" ["Workshop for sale, possibly to be exchanged for a house in the country"]) can carry a whole story, because in one sentence it shows wish and situation; thin material carries if one sharpens it into a question.
Example (invented): "Am 2. Mai steht im Taufbuch von Lindenau ein Kind ohne Vater, und darunter ein Satz in anderer Tinte." ["On 2 May the baptism register of Lindenau has a child without a father, and beneath it a sentence in different ink."]

### Close

The close shuts the story without moralising. Three forms in the holdings:
- **Return to the opening thing.** The picture from the beginning returns with different weight.
- **Contrast.** The sentence that shows what has turned into its opposite ("Die Tochter des Schmieds, der Händler geworden war, starb als Schmiedin" ["The daughter of the smith who had become a trader died as a smith's wife"]).
- **The named gap.** The close says clearly what is not known and breaks off there.
Avoid: references to the next story, admonition, generalisation ("So war es damals" ["That is how it was back then"]), unless the data carry it. A single general sentence, in the narrator's voice and recognisable as interpretation, is allowed inside the story; since the review of 28 Dec 2026 it stands neither first nor last (a rewrite had moved its moral from the end to the opening).

### Interpretation

Interpretations are wanted and recognisable as the narrator's voice: "So lernt eine Großmutter ihr Enkelkind kennen: aus Briefen und Maßen." ["This is how a grandmother gets to know her grandchild: from letters and measurements."] They stand on what is documented and are stated with gradation: **sicher ist nur …** [only this is certain …], **vieles spricht dafür …** [much speaks for it …], **man darf vermuten …** [one may suppose …], **wohl** [probably]. Compassion yes, invented feelings and thoughts of the people no. Two proven techniques:
- **Reading from names and participants, not from feelings.** Whoever asks the same neighbour to be godfather for each of his children shows whom he relied on. The interpretation rests on the entry, godparents and names, not on the soul.
- **Reading a hostile document against its intention.** An official assessment that was meant to list faults reads decades later like a portrait. The text says so openly: first how it was meant, then how it sounds today. That works only if the assessment is quoted word for word and clearly introduced as an accusation.

### Quotations

- Word for word, in „…“ (German quotation marks), short. A quotation carries a punchline or a voice, not information that one could also tell.
- Letters and longer pieces as a block with `> `. Quotations may say "Du" (you); the rule on forms of address applies only to the narrative text.
- Language and spelling of the source stay. Foreign-language formulas (Latin notes in the Kirchenbuch (church register), official Russian) stand in the sentence with their translation, never as a footnote.
- Every quotation must stand word for word in a note, chain or report that the head names; the quotation check exists for this.
- A pointer to where something stands ("so steht es im Taufbuch" ["that is how it stands in the baptism register"]) is allowed and is not a research path, as long as it stays short and is not a place where something was found.

### Details: in measured doses

The concept paper first wanted stories free of evidence. On 22.12.2026 the researcher decided otherwise: a street name, a birthday, an exact date, the name of the pastor, a house number, a line from the Kirchenbuch or the remark that something stands so in a register or letter are **welcome if they make the scene tangible**. The yardstick applies to every single detail: does it contribute to the story? Then it goes in. Is it there because it is known? Then it stays in the tree. Words such as "Beleg" (evidence), "Quelle" (source), "Faksimile" (facsimile), "Stammbaum" (family tree) and "gelesen" (read) have not been method words since then; chains of names and dates and the research path remain forbidden.

### Pictures

Pictures make stories lively, where they exist: photos, letters, drawings, special documents of the people, extracts from books or newspapers. Rules: the picture stands alone in a paragraph, at the point the text is just telling about; portraits and family photos first; usually two to four, at most five; never a picture without a connection to the text, no motif twice. The caption says what can be seen (not how it was found). In the holdings the stories carry on average one and a half pictures.

### Dealing with gaps

A gap is told as a gap, not skipped and not filled. Formulas that carry: "Warum er die Werkstatt aufgab, sagt kein Papier." ["Why he gave up the workshop, no paper says."] "Wann sie starb, weiß niemand." ["When she died, nobody knows."] "Das Feld für den Wohnort bleibt leer." ["The field for the place of residence stays empty."] Two gradations of supposition: **sicher ist nur, dass …** [only this is certain, that …] (documented) and **vieles spricht dafür, dass …** [much speaks for it, that …] (inferred, with the reason for the suspicion). Whoever offers an explanation offers it as a possibility ("Einem jungen Paar fehlte wohl vor allem das Geld für einen eigenen Hausstand" ["A young couple probably lacked, above all, the money for a household of their own"]). An open question that is only the state of research ("noch nicht gefunden" [not yet found]) stays in the tree as a task, never in the text. The gap can be the punchline (a form whose field "Todesmeldung" [death notification] stayed empty) or the close.
The language of research is forbidden (the word check rejects it); the language of the situation is allowed: "kein Papier nennt …" ["no paper names …"], "darüber schweigt das Buch" ["the register is silent about it"].

### Memory against evidence

- **The origin stands in the prose:** "Seine Töchter erzählen" ["His daughters tell"], "nach Annas Erinnerung" ["by Anna's memory"], "in der Familie heißt es" ["in the family it is said"]. Every paragraph without a documented year carries a narrating word.
- **Say both when both exist:** when the family tells an ending one way and the papers show it differently, that is the pattern: the account is true on one point and not on another, both are said separately ("Wahr: sie kehrten nicht zurück. Falsch: der Ort." ["True: they did not return. False: the place."]), plus the reason why a place came out of an uncertainty (an open question is hard to bear). The memory is not exposed.
- **Two accounts that do not fit together** stand side by side, each with its narrator.
- **Account and proof together:** in a mixed story the head says which parts are remembered; the note under the title names who, when, to whom.
- **When a document comes:** it confirms (the basis changes) or refutes (legend). In the case of the researcher's own memory the story lapses.
- **Identifications** (the same person in two sources) are told only with gradation and carry the basis `erschlossen`. Namesakes do not appear as ancestors.

### Heavy subjects

The rules are general: invent nothing, interpretation recognisable, compassion yes, feelings of the people no. In addition, from the holdings:

**War, camp, persecution.** The hardness lies in the things and numbers, not in adjectives: a number, a list, a note, an empty field, a line in the form. The narrator may name the tone of the paper (matter-of-fact, cold), not replace it. If the source is silent, the story is silent; a letter without complaint is reported as a letter without complaint, not supplemented. Knowledge about the system (what a camp was, who persecuted) belongs in a time picture; the scene needs at most a half-sentence of it. Figures from the specialist literature only in the time picture and with a source. In a death the story gives date and time of day only if they are the thing that is told.

**Death of children.** Matter-of-fact and without embellishment: the pastor's entry with the cause of death in his word carries, the story adds at most one sentence of interpretation ("Es ist eine harte Rechnung, und sie ging in vielen Häusern jener Zeit auf" ["It is a hard sum, and it came out in many houses of that time"]). Not every child's death is a story (bare life dates). It becomes one if it carries a turning point: a house without a wife, the marriage from which the family continues, the repeated over generations. Child mortality as such is time-picture material.

**Perpetration.** In the stories read there is no case in which a family member is a perpetrator; the concept paper does not regulate it. Inferred from the rules: the story names what the documents show (membership, rank, place of deployment, period), and never what the person thought; it asserts no guilt that no paper carries and conceals none that one carries. Documents from the perpetrators' side (indictment, assessment, interrogation) are quoted word for word and introduced as such, never retold as fact; where they hand down the victims' view, that is said. For cases in one's own family the human, not a run, should make the decision (see "What stayed open").

**Living people who read their own story.** A story about someone alive is read first by that person: they are the
one who knows. No quotations from private papers (letters to an office, court or custody files), even where such a
paper is the source of a date. Divorce, custody, adoption, health and quarrels stay out unless the person wants them
told. What is open becomes a question to the person ("what do you remember of …"), a task for them, never a sentence
like "nobody knows today". A caption that only guesses who is in a picture ("probably her grandmother") is settled
with the family before the story is finished; to the person herself it reads oddly. (Learnt on 24 Dec 2026, when a
booklet was made as a present for a living relative.)

**Illegitimate birth.** The source's word ("unehelich" [illegitimate]) is quoted, not paraphrased; the story does not moralise and reads from godparents, names, recognition and marriage how those involved dealt with it. One legal half-sentence is enough ("Nach dem Recht jener Zeit machte die Heirat der Eltern ein solches Kind ehelich" ["By the law of that time the parents' marriage made such a child legitimate"]). The parents' hesitation is not explained but left as an open question, at most with a supposition ("wohl vor allem das Geld" ["probably above all the money"]). A father who stands only as a name on an official paper is a riddle, not a scandal. Every repetition of the pattern (the third early birth) is a half-sentence, not a new story. Living children and descendants stay outside the text: only people as `neben` who are part of the narrative.

---

## Time pictures and lexicon

**Why.** Whoever reads stories should learn history along the way. A story tells what happened to a family; what a Büdner (cottager, smallholder) was, why the village smithies disappeared, what a camp was, a reader without prior knowledge does not understand. If every story explains that, all become too long. Two building blocks of their own take this over, and the stories link them only where a half-sentence already fits.

### The raw material: the time-picture file

Before the time picture in the app there stands a collection of historical context for the documented data points: what an occupation meant, what happened in the same year, why somebody did what he did. Every paragraph is marked:

- **[BELEGT]**: stands so in a source that we have read ourselves;
- **[ALLGEMEIN]**: general historical knowledge, to be read against sources before printing;
- **[ZU PRÜFEN]**: plausible, but not yet looked up.

Every section carries a second line **"Warum das bei uns zählt"** ("why this matters to us"): it says whom in the family it concerned and with which documented statement. The rule: *historical context explains, it does not invent.* Never what a person thought or felt, only what his situation was ("Er war Geselle, und Gesellen zogen weiter" ["He was a journeyman, and journeymen moved on"] is classification, "Er träumte davon, Meister zu werden" ["He dreamt of becoming a master"] would be invented). **General historical knowledge is not evidence**; it is made recognisable as classification and checked before printing, like any record.

### The time picture as a story (`art: zeit`)

A time picture explains the big history in which the family lived (manorial lordship and the abolition of serfdom, railway, settlement region, camp, divided city) so that a teenager understands it. Structure and rules:

- **Content:** the situation of the people of that time, not the family: who decided, who worked, what one was allowed to do and what not, what changed and why. Concrete instead of abstract: a working day, a law, a price, a route, a figure from a source. Explain foreign words the first time, briefly and in the sentence. Warm and calm, third person, no form of address, no textbook language, no pathos. 300 to 500 words.
- **The family:** exactly one sentence, at most two, with names and only what the person file carries. These people stand in the head with the role `genannt` and without edges. The sentence links the story that tells of them.
- **Epochs:** the head carries names from a fixed list (name, from, to, region); a new epoch is entered there first. In reading mode the app places a time picture before the first story of its epoch. Years may stand within the frame of the epochs and the time span.
- **Sources (mandatory field):** every historical statement stands in a **general** source that is in the head with title and address (encyclopaedia article, memorial site, museum, Bundeszentrale (federal agency), specialist literature). Time-picture notes from the raw material marked [ALLGEMEIN] or [ZU PRÜFEN] are taken over only after a source. What the sources do not say with certainty sounds uncertain ("meist" [mostly], "oft" [often], "vermutlich" [presumably]). Numbers only from a source; where historians dispute, the ranges are named.
- **The run:** the model may search the web for time picture and lexicon, but **only with general terms** ("Bauernbefreiung Anhalt" [abolition of serfdom, Anhalt], "Arbeitsarmee" [labour army]). Never a name, a date or a place from the tree in a search if it points to the family. Usually three to five good sources are enough.
- **The check:** epochs and sources are present, people only `genannt`, no edges.

### The lexicon

A lexicon entry explains a word that stands in the stories or in the tree and that a teenager does not know (titles of rank and occupation, authorities, legal terms, abbreviations).

- **Head:** `schluessel`, `begriff` (term), `varianten` (other spellings; common endings are recognised by the program itself), `epoche`, `region`, `quellen` (sources), optionally `geschichten` (stories).
- **Text:** one to four sentences, understandable without prior knowledge, concrete (what did he do, what did he have, who stood above him). Numbers, dates and demarcations ("seit … beurkunden es die Standesbeamten" ["since … the registrars record it"]) from the source. Differences by region are named when the source names them ("in Anhalt hieß es …" ["in Anhalt it was called …"]).
- **Rules:** terms and variants are unique across all entries; only words that actually occur; **no family in the entry, no method**; every statement stands in one of the sources in the head. If a term stands neither in the stories nor in the tree, or if no explanatory source is found, no file is created and the report says so.
- **Display:** the program links the first occurrence in each story (not in quotations, links, picture lines and names). The app shows the word with its explanation and has a lexicon page.

### Where statements may come from

| Statement | Origin | Where it goes |
|---|---|---|
| What happened in the family | tree, chains, reports (documented sources) | story |
| What a word means | general sources in the head of the entry | lexicon |
| What the time was like | general sources in the head of the time picture | time picture |
| What stands in the raw material as [ALLGEMEIN] | only after a source | time picture or lexicon |
| Whom it concerned | the person file in the tree | one sentence in the time picture, `genannt` |

---

## Keeping the raw material

The raw material is a file with numbered sections ("XIV. …"), one per group of finds. Since the change of approach it is **frozen as a collection**, no longer as a book: only material that is not yet a story is added. The rules are the same as before; only the purpose is different. (The file is `RAW-MATERIAL.md`.)

**Principles**

1. **Secured and supposed stay separate.** What is undocumented stands in the section "Noch ungeklärt" (still unresolved), even if it would be the better story.
2. **Every sentence carries a mark.** A mark belongs to one statement; if different things hang on one sentence, both are stated: "[BELEG für das Datum, INDIZ für die Gleichsetzung]" ([BELEG for the date, INDIZ for the identification]).
3. **General knowledge is not evidence.** [ALLGEMEIN] classifies, it proves nothing.
4. **Delete nothing, supersede.** What is superseded is struck through (`~~ ~~`) and given "[ÜBERHOLT am <date>: …]" and the new text, never deleted.
5. **Namesakes and dead ends** begin with `NAMENSVETTER:` or `NEBENWEG:`, so that they stay findable and nobody later takes them for an ancestor.
6. **Every new section carries the mark** `GESCHICHTE: <schluessel>`, `GESCHICHTE: <schluessel> (Einschub)` or `GESCHICHTE: nein (<exclusion>)`.

**The marks**

| Mark | Meaning |
|---|---|
| `[BELEG]` | stands so in a source that was read (baptism register, certificate, letter); where possible with a reference (chain `K1`, source `@S1@`) |
| `[INDIZ]` | from an index, a foreign tree, a similarity or an inference; carries a supposition, proves nothing |
| `[ALLGEMEIN]` | general historical knowledge, to be read against sources before printing |
| `[ZU PRÜFEN]` | plausible, but not looked up; also oral information from the family, until it is documented |
| `NAMENSVETTER:` | same name, not related or attribution open |
| `NEBENWEG:` | a followed lead that does not lead to the family; with the sentence saying why not |
| `GESCHICHTE: …` | decision after working in |

The holdings also contain `[?]` after a word read with uncertainty, `[Deutung]` (interpretation), `[Schluss aus den Daten]` (inference from the data), `[Vermutung]` (supposition) and `[Vergleich]` (comparison); they help with the read-through but do not replace the four main marks.

### Example section (invented)

The following invented section of the raw material shows a smith and a fire insurance in Lindenau, with every sentence marked, a namesake, a dead end, a superseded statement and the closing decision mark. It stays in German, as it is content in the family's language.

```markdown
## XIV. Der Schmied und die Brandkasse – Lindenau 1893 (Nachtrag 23.12.2026)

*Linie Muster (@I1@, @I2@, @I3@, @I4@, @I5@; Kette K1). Bericht: `reports/lindenau-chronik.md`.*

- **Die Nacht vom 2. August.** Die Schulchronik von Lindenau vermerkt, dass in der Nacht auf den
  2.8.1893 die Schmiede des Meisters Muster bis auf die Grundmauern niederbrannte, das Wohnhaus
  blieb verschont [BELEG, Chronik S. 41]. Die Ursache nennt sie nicht [BELEG]. Dass Funkenflug
  vom Strohdach die Ursache war, ist eine verbreitete Annahme für Dorfbrände [ALLGEMEIN, ZU PRÜFEN].
- **Der dritte Tag.** Am 4.8. schmiedete Johann (@I1@) „unter freiem Himmel“ wieder Hufeisen
  [BELEG, Chronik]. Der Amboss des Vaters (@I5@) überstand den Brand [BELEG].
- **Die Entschädigung.** Die Brandkasse zahlte nach der Schätzung etwa 1.500 Mark [BELEG,
  Brandkassenakte, Kopie]. Ob das den Neubau deckte, sagt die Akte nicht [ZU PRÜFEN].
  ~~Der Neubau sei 1895 fertig gewesen [INDIZ, fremder Baum].~~ [ÜBERHOLT am 23.12.2026: Der
  Türsturz trägt 1894, Foto im Bericht; damit BELEG.]
- **Eine Hochzeit vor dem Brand.** Johann (* 1857) heiratete Anna (@I2@) am 3.5.1885 [BELEG,
  Trauungsbuch]; der Sohn Karl (@I3@) kam 1887, die Tochter Marie (@I4@) 1891 [BELEG].
  Die Familie hat die Heiratsdaten in der mündlichen Auskunft anders erzählt [ZU PRÜFEN,
  mündlich, 12.12.2026].
- **NAMENSVETTER:** Ein Johann Muster, Schmied in Ort B, starb 1894 an Typhus [BELEG für den
  Eintrag]; ohne Bezug zur Linie, die Berufe gleichen sich nur [INDIZ gegen Verwandtschaft].
- **NEBENWEG:** Die Spur zu einer Schmiedeinnung in der Kreisstadt führte ins Leere; kein
  Muster unter den Mitgliedern [BELEG für die Liste].

GESCHICHTE: die-schmiede-von-lindenau
```

---

## An invented example story

The following story about a freely invented Muster family and an invented village, Lindenau, keeps all the rules. It is not modelled on any text of the project. All identifiers (IDs, chains, sources, state) are placeholders. The story is content in the family's language and stays in German, including the head; the picture named in `bilder:` and in the picture line is left as it is.

````markdown
---
schluessel: die-schmiede-von-lindenau
titel: Die Schmiede von Lindenau
untertitel: Eine Nacht im August und ein Sturz über der Tür
art: szene
warum: [WENDE, MENSCH]
grundlage: belegt
erinnert_von: []
herkunft: ""
personen:
  - {id: "@I1@", rolle: haupt}
  - {id: "@I2@", rolle: neben}
  - {id: "@I3@", rolle: neben}
  - {id: "@I4@", rolle: neben}
  - {id: "@I5@", rolle: genannt}
kanten: ["@I5@>@I1@", "@I1@=@I2@", "@I1@>@I3@", "@I1@>@I4@"]
linien: [Muster]
orte:
  - {ort: lindenau, jahr: 1893, text: "In der Nacht zum 2. August brennt die Schmiede der Familie Muster nieder."}
  - {ort: lindenau, jahr: 1894, text: "Die neue Schmiede aus Ziegeln trägt über der Tür die Zahl 1894."}
zeit: {von: 1893-08-02, bis: 1894}
epochen: [Kaiserreich]
belege: [K1, "@S1@"]
zeitbilder: []
bilder:
  - {datei: muster/schulchronik-lindenau-1893.jpeg, text: "Die Seite der Schulchronik von Lindenau mit dem Eintrag vom 2. August 1893."}
verwandt: []
gewicht: 2
kurz: >
  In der Nacht zum 2. August 1893 brennt in Lindenau die Schmiede der Familie Muster ab. Schon am dritten
  Tag schmiedet Johann unter freiem Himmel wieder Hufeisen, und der Amboss seines Vaters, im Feuer
  geschwärzt, steht auf einem Baumstumpf. Ein Jahr später sitzt über der Tür der neuen Schmiede ein Stein
  mit seinen Initialen.
stand: {ged: a1b2c3d, geprueft: 2026-12-23}
status: entwurf
---

In der Schulchronik von Lindenau steht unter dem 2. August 1893 ein einziger langer Satz: „In der Nacht brannte die Schmiede des Meisters Muster bis auf die Grundmauern nieder; das Wohnhaus blieb verschont, und Menschen kamen nicht zu Schaden.“ Der Lehrer, der die Chronik führte, schrieb sonst von Ernten und Schülerzahlen.

![Die Seite der Schulchronik von Lindenau mit dem Eintrag vom 2. August 1893.](bilder/schulchronik-lindenau-1893.jpeg)

Johann Muster war sechsunddreißig und Schmiedemeister wie sein Vater Georg, der die Schmiede gebaut hatte und fünf Jahre zuvor gestorben war. Im Wohnhaus nebenan schliefen seine Frau Anna und die Kinder, der sechsjährige Karl und die zweijährige Marie. Die Ursache des Feuers nennt die Chronik nicht. Ein Funke im Strohdach, eine Esse, die über Nacht glomm, ein Blitz: Jede Erklärung wäre geraten.

Genau weiß die Chronik dagegen, was am dritten Tag danach geschah. Johann schmiedete unter freiem Himmel wieder Hufeisen, für die Pferde der Erntewagen, denn die Ernte wartete nicht. Zum Schmieden brauchte er kein Dach, nur Feuer, Eisen und einen Amboss. Der Amboss seines Vaters war im Brand schwarz geworden, aber nicht zerbrochen. Man hatte ihn aus der Asche gezogen und auf einen Baumstumpf gestellt.

Die Brandkasse zahlte nach der Schätzung ihres Beauftragten knapp anderthalbtausend Mark. Für eine neue Schmiede aus Ziegeln statt aus Fachwerk reichte das nicht ganz. Wie lange Johann an dem Rest zahlte, sagt die Chronik nicht.

Im Frühjahr darauf stand der Bau. Über der Tür setzten die Maurer einen Sturz aus Sandstein mit den Buchstaben J M und der Zahl 1894. So ein Stein ist für die Nachbarn gedacht: Hier wird weitergeschmiedet. Wer vorbeiging, las es. Über der Tür der Name des Sohnes, in der Werkstatt dahinter der Amboss des Vaters.
````

**How the story keeps the rules** (the invented tree that goes with it, so that the checks can be followed):

- **Year check:** the text contains only the years 1893 and 1894; both are the `jahr` of a place anchor. All other time statements are statements of age and duration in words ("sechsunddreißig" [thirty-six], "fünf Jahre zuvor" [five years before]); they must be correct in the invented tree: Johann (@I1@) born 12.5.1857, Georg (@I5@) died 14.2.1888, Karl (@I3@) born 3.4.1887, Marie (@I4@) born 8.11.1890, Anna (@I2@) married 1885.
- **Name check:** the only surname in the text is Muster; all people belong to the line.
- **Word check:** none of the forbidden words, no "dein", "unser", no kinship words from a reader's point of view.
- **Quotation check:** the only quotation stands word for word in the chronicle (in the invented report).
- **Limit of names:** five people, all with a first name in the text, no chain of names; "die Maurer" (the masons) and "der Lehrer" (the teacher) name nobody.
- **Gaps:** two, and both in the language of the situation ("nennt die Chronik nicht" [the chronicle does not name], "sagt die Chronik nicht" [the chronicle does not say]), not of research.
- **Interpretation:** two sentences in the narrator's voice ("Jede Erklärung wäre geraten" [Every explanation would be a guess]; "So ein Stein ist für die Nachbarn gedacht" [Such a stone is meant for the neighbours]), neither asserts a thought or a feeling of those involved.
- **Opening and close:** opening with the thing (the chronicle and its sentence), close with the picture that connects the thing with the consequence.
- **Method:** the chronicle appears as a thing in the story, not as a place where something was found.

---

## What stayed open

At the end the concept paper had left five decisions open. The researcher approved all five with yes (no form of address, Markdown with head instead of a note in the tree, compiling without a model, harvest of the existing books, freeze the raw material). What was undecided beyond that, or went differently later:

**Later changed against the concept paper**

- **Books:** the whole book compiling (circle of people, prologue, connecting line, short version from the `kurz` fields, map, "Unterwegs" [On the road], preface from a template) was superseded and struck out on the same day. In its place came the app: "My stories" filters to a login's own people, reading mode leads through them in time order. The fields `gewicht` and `kurz` therefore have less purpose than planned (sorting and map view); a field `bedingung` (condition) was dropped. How far the short version is still used in the app cannot be said from the files read.
- **Staleness:** instead of a file with the hash, the state of the anchors is compared with the state at the last check from version control.
- **Place names** in the stories output are those of the places in the tree, so that webtrees finds them on the place page.
- **Details:** the rule "no evidence in the text" became "details and evidence in measured doses" (22.12.2026). Consequence: words such as Beleg, Quelle, Faksimile, Stammbaum, gelesen are no longer method words; the stories have become longer than the samples (a sample of about 700 words became about 800 in the final version, one of about 850 became about 860, counted on the text without picture lines).
- **`zeit`:** in the concept paper `zeit` was a year or an epoch that struck several lines (a plague year that struck several households would have been the example). In the holdings such material was written as `szene`, and `art: zeit` has meanwhile become the time picture without family action. The concept paper (§1) does not yet reflect this.
- **Time pictures and lexicon** did not exist at the beginning; they were added in response to the wish that stories should also teach history. The list of epochs is fixed and is supplemented only there.
- **Sentence counting** in the check: ordinal full stops ("1. Oktober") counted as sentence ends and reported short lexicon entries as too long; a sign that the length check is not beyond all doubt.
- **Role `neben`:** defined narrowly only later, because the app hides stories if a member may not see a `neben` person.

**Never decided or only half**

- **Perpetration in one's own family.** No text of the holdings treats a case; the rules in the section "Craft" are inferred. Open: who decides how much is shown; whether an entry as a fellow traveller belongs in the story or only on the tree.
- **The kind `ort`** is thinly documented (one story in the holdings); length, tone and faults are estimated from the concept paper and a single example. The concept paper proposed more place stories (a village full of relatives, a village in which nothing happened in a thousand years); in the holdings they were written as other kinds, and whether that is intended remained undecided.
- **Lengths:** settled on 28 Dec 2026: no number per kind; the material decides (above, "Length by material").
- **Quotation check:** the concept paper names it as the most expensive and says it may at first only warn; whether it now reports errors is not in the files read.
- **The weight** is "an editorial number, not a measurement". How strictly level 3 is awarded is not fixed.
- **Cross-references:** concept paper and prompt differ slightly (a warning from four references; "sparingly, at most two, three"). In the holdings there are often three.
- **Inserts (`ANSCHLUSS`):** the procedure (the main agent enters the paragraph in the existing story and notes `(Einschub)`) is described; how often and with what effort inserts are brought up to date in practice is not in the files.
- **Display:** a story filter in the tree, a timeline, a map of the places and an origin symbol (speech bubble) were concept for another part of the project. Which of them are implemented cannot be read from the files read.
- **Costs:** all amounts (25 to 33 USD per book, 1 to 2 USD per story, 30 USD harvest) are measurements or estimates from December 2026 for a particular model and do not apply in general.
- **The researcher's own memories** are regulated as an exception (do not tell them as soon as a document confirms or refutes them). How to proceed when nobody else knows anything about the same scene is open.
