# The brief for an agent that writes stories

Stories are written by the Claude Code session that does the research: its main thread hands a few stories to a
background agent, which writes the files itself with its own tools. Nothing is needed for this beyond the account
the session already runs on. This is the normal way since 29 December 2026, because very few families have an API
key, and because a round of about sixty rewrites over the paid run (`make story`) used up a key in one night.

The paid run stays for those who have a key (the last section). What its Makefile enforced around the model has no
enforcement for an agent of the session: **it has to stand in the brief.** This file is that brief, as a template.
It grew from a brief that worked: fifteen agents rewrote sixty stories with it in one afternoon, and two readers
who had not written found the faults that were left.

---

## How the main thread uses it

1. **Commit the tree.** A story names the commit it was checked against (`stand.ged`); the agents get that
   commit as STATE.
2. **Build the material packages, without a model:** `cd tools && make story-materials` writes one package per
   story that is there, each for the story's own people (the `id:` lines of its head), into
   `build/geschichten-material/<KEY>/`. One story: `make story-materials KEY=<key>`; a story that is not there
   yet: `make story-materials KEY=<key> IDS="I2 I3"`. A fraction of a second per story.
3. **Group the stories by strand of the family:** one agent per strand, with three to four stories. Stories that
   refer to each other go to the same agent, so that what one tells the other only touches. Fifteen such agents ran
   in parallel without getting in each other's way: each writes only its own files.
4. **Fill in the brief** below (everything in `<…>`), in the folder's working language, one per agent, and start
   the agents in the background. New stories and rewrites deserve the strongest model the session has; an update
   after a small change of the tree does with a cheaper one.
5. **Read every report.** Each new particular is looked up at the place in the material the report names; each
   word of doubt of an old text is looked for in the new one. A finding the agent could not fix in its file (a
   word that is also a surname and belongs on the family's list, a short form the tree does not know) is the main
   thread's to settle. Then `cd tools && make stories-check` once over everything.
6. **Two counter-readers on a sample.** Two fresh agents that wrote none of the stories read a sample against the
   material (their brief is below). They are not told what the writers reported. In the round where this was
   learnt they found real faults that the check and the writers' own reports had passed: a particular nobody had
   documented, a supposition told as a fact. What they find is fixed, and where one writer's stories show the same
   fault twice, all of that writer's stories are read.
7. **Commit, then the human reads.** The stories are `status: entwurf` until the person who does the research has
   read them and sets `fertig`. The agents never commit and never import.

## What the brief has to carry

| What the paid run enforced | What the brief says instead |
|---|---|
| the run could write exactly one file | "You write only your files `stories/<KEY>.md`. Touch nothing else." |
| a time picture could not be rewritten as a story | "A time picture stays a time picture, by its own task and length." |
| the check ran after the run, and a correction pass got its output | "Check each story and fix every ERROR and WARNING of your file until none comes." |
| the run had no git and no import | "Commit nothing. Never call `make import`." |
| the run gave its report as its answer | the report with both lengths, every new particular with its place, every word of doubt |
| one run at a time, paid for | "Never call `make story`, `make time-picture`, `make translation`, `make lexicon` or `claude`." |

The two rules that no check can hold completely stand in every brief word for word: no supposition told as a fact,
and nothing dramatic or private about anyone alive (`AGENTS.md` §3; `STORY-PROMPT.md`, DO NOT 5 and THE LIVING).

---

## The brief (fill in `<…>`)

```
# Brief: write stories from the material (<date>)

You work in <absolute path of the research folder>, the research folder of a family. From a documented family
tree (tree/family.ged) come stories (stories/<key>.md) that the family reads in its own app, children and
relatives without any background among them. You write <number> of them: <keys>.
<One sentence on why now: new stories after a report, a rewrite of old ones by new rules, an update after a
change of the tree.>

You write the files yourself, with Read, Write and Edit. Never call make story, make time-picture,
make translation, make lexicon, make import or claude.

## What you read

1. STORY-PROMPT.md completely (RULES, What makes a story, Format, Time picture, Tasks, the word lists at its
   end) and tools/lang/<code>.md, section "For the writer".
   <If the folder still has file names of before 28 December 2026: the prompt names the files as the template
   does; say here which name each has in this folder.>
2. Per story the material package build/geschichten-material/<KEY>/ (written by a program, current):
   personenkreis.md, personen/<ID>.md, stoff.md (through its table of contents, not entirely), bilder.tsv,
   orte.json, geschichten.tsv (every story there is now: the only targets for references).

## The task per story

One story after the other, each finished before the next begins.

<For a story that is there already:> The task "rewrite" from the section Tasks, in exactly this order:
1. Of the old file read only the head (anchors: people, edges, places, sources, pictures; kurz). Not its
   text yet (Read with a limit up to the second --- line).
2. Plan and write the story from the person files and stoff.md, as if there had never been one. Keep the
   anchors unless the new text needs others.
3. Then read the old text once, as an audit. What it said with doubt stays in doubt. A fact it had that the
   material carries and that yours lacks: does the story need it? Where its opening already stood in a moment
   the material gives, yours is at least as good or takes it.
4. Told better, not longer. What another story already tells stays a half sentence with a link.

<For a story that is not there yet:> The task "New or harvest". TASK: <what is to be told, kind, carrying
criteria, basis, weight>.

Then, for every story:
5. Head: stand.ged = <STATE, the short commit>, stand.geprueft = <today, in the format of the other stories>,
   status: entwurf.
6. Check it from the folder <absolute path>, exactly so: make -s -C tools stories-check KEY=<KEY>
   Fix every ERROR and every WARNING of your file until none comes. A finding whose remedy is not in your file
   (a word that is also a surname and no name here; a short form the tree does not know; a year the tree should
   carry) you do not write around: name it in your report.

A time picture (art: zeit) is written by the task "Time picture": 200 to 350 words, quellen, epochen. A time
picture never becomes a story. For general history you may use WebSearch and WebFetch, sparingly (three to five
good sources) and with general terms only: never a name from the tree in a search field.

## Hard rules (the check reports most of them as ERROR, and a person reads after you)

- No invented particular. Every statement (a year, a place, a trade, an age, the weather, a gesture, a feeling,
  a quotation) stands in the material package or it does not stand in the text. Rather one sentence less.
- A supposition is never told as a fact. Where a sentence rests on a chain whose status is not the documented
  one (stoff.md names the status), a word of doubt stands in that sentence (tools/lang/<code>.md, Doubt words).
  A chain documented only in part (BELEG (…) / INDIZ (…)): the sentence that tells the other part says so; if
  your story rests on the documented part alone and the check warns, name the warning in your report.
- Nothing dramatic or private about anyone alive: no divorce, separation, custody, adoption, illness, crime,
  arrest, prison, debt, love life or quarrel of a person who lives (no death in their person file) and stands as
  haupt or neben in the story; not as a quotation either. Never the health of a living person.
- One strand per story. The family also hands out its stories branch by branch, so not everyone is in every
  story: no more haupt and neben people than the old head had; who is only mentioned is genannt.
- References (verwandt: and links in the text) only to keys from geschichten.tsv.
  <Keys that were removed or merged, each with its successor or "dropped".>
- The quotation marks and the dates of the language pack. Never from the researcher's point of view ("our",
  "my grandfather").
- You write only your files stories/<KEY>.md. Touch nothing else (not the tree, not the working files, not the
  tools), commit nothing, and take no detail of the family outside this folder.

The stories of your package belong to one strand of the family: they may refer to each other, but each tells
its own; what one tells in full, the other only touches.

## Report (your answer; short, per story)

- Key; the old and the new number of words
  (awk '/^---$/{c++;next} c>=2' stories/<KEY>.md | wc -w); the last line of the check.
- What the old text had and the new one leaves out.
- Every word of doubt of the old text, and where it stands now.
- Every particular the old text did not have, with its place in the material (file, section).
- What is open: findings whose remedy is not in the story; doubt whether the story carries.
```

## The brief for a counter-reader

The sample: at least one story of each writing agent, and every story that has someone alive as `haupt` or
`neben`.

```
# Brief: read stories against their material (<date>)

You work in <absolute path of the research folder>. Stories (stories/<key>.md) were just written from material
packages (build/geschichten-material/<KEY>/). You wrote none of them. Read these against their material:
<keys>. You change nothing and write no file.

Read STORY-PROMPT.md, section RULES, first. Then per story: the material package (personenkreis.md, the person
files, stoff.md through its table of contents), and only then the story, sentence by sentence.

Report per story, each finding with the line of the story and the place in the material you looked at:
1. Every particular of the story that the material does not carry (a year, a place, an age, a trade, a gesture,
   a feeling, the weather, a quotation).
2. Every sentence that tells as a fact what the material marks as an indication (a chain whose status is not the
   documented one) and has no word of doubt.
3. Anything dramatic or private about a person who is alive.
4. People in the head as haupt or neben whom the story does not need: it could be told without them.
5. Where it reports instead of telling: an opening that stands in no moment, a paragraph that is a list of dates.
"Nothing found" is an answer; say then which particulars you looked up.
```

---

## With an API key: the paid run

`cd server && make story KEY=<key> IDS="I2 I3" TASK="…"` does the same task as one paid run of `claude -p`
(about 1 to 2 USD per story in December 2026), with the same prompt and the same check; `make time-picture`,
`make translation` and `make lexicon` likewise. A family that has a key may prefer it for a single story: the
Makefile holds the run to its one file.

**One run at a time, never several in parallel.** Parallel runs failed (`Error 1`, `Error 2`) and were charged
all the same. A round over many stories is the session's work, by the brief above.
