# For agents: procedure, filing, rules

This file is the entry point for every agent that works here without knowing the history. Details are in the linked
files; where they contradict this file, the linked file wins.

**Goal:** From a shared, documented body of data come **stories** that every family member reads in the app
(webtrees with the Stammbuch theme): "My stories" shows the stories of one's own people, and the reading mode leads
through them in order of time. Research is a means to an end: everything we find, including side finds, namesakes
and dead ends, is material for storytelling. The data stay **local**: they feed the family's own instance, there is
no central online version, and the family keeps control of its data.

**Who the family is**, who leads the research, which accounts there are and what this family has decided for
itself is in `FAMILY.md`. If it still shows its placeholders (`<name>`, `<date>`): first conduct the questionnaire (`knowledge/QUESTIONNAIRE.md`).

---

## 1. Read first

1. This file and `FAMILY.md`.
2. `README.md`: overview and how the data get into the app.
3. `knowledge/EVIDENCE.md`: QUAY, STAT, counter-evidence (§4a), place details (§4b), family sources (§4c).
4. `knowledge/METHOD.md`: principles, search strategy, reading pitfalls, working with agents. Also `METHODS.md` in
   the root folder: the error log and chronicle of this family (which mistakes have already happened here).
5. `PROOF-CHAINS.md`: table of contents and "open chains". Do not re-prove what is recorded there as proven.
6. Depending on the task: `knowledge/SOURCES.md` (which source for which question, experience per portal),
   `knowledge/HANDBOOK.md` and `knowledge/REQUESTS.md` (deadlines, offices, letter templates),
   `knowledge/PROOFS.md` (building chains), `knowledge/NAMES.md` (several given names: which one a person went by,
   and how the tree says it), `knowledge/ACCOUNTS.md` (what one may do in which portal), `TODO.md`
   (requests, orders), `SEARCH-MATRIX.md` (who has already been searched for where), `STORY-PROMPT.md`
   (writing a story; why it is done this way: `knowledge/STORIES.md`).

---

## 2. Filing: what lies where

| Location | Content | Who writes |
|---|---|---|
| `FAMILY.md` | who the family is, lines and spelling variants, accounts, the family's decisions | main thread, after the questionnaire and at every new decision |
| `tree/family.ged` | **the only source of facts** (GEDCOM 5.5.1): persons, families, sources, media, counter-evidence, tasks | only the main thread or an agent expressly commissioned to work a report in, never more than one at a time |
| `PROOF-CHAINS.md` | every proven or rejected connection as a chain `## K<n>.` with links, status, tipping point | working a report in |
| `stories/<schluessel>.md` | **stories**, what the family reads: one file per story with a header that names the anchors in the tree; also **time pictures** (`art: zeit`) | working a report in (`make story`, `make time-picture`) |
| `stories/<schluessel>.<code>.md` | **translations**: a story in another language for relatives who read that one (`.en.md`, `.es.md`); only its words, held to the story by the check | when the family asks for a language (`make translation`) |
| `RAW-MATERIAL.md` | **raw material**: storytelling material that is not yet a story; every sentence marked ([BELEG] documented, [INDIZ] circumstantial evidence, [ALLGEMEIN] general knowledge, [ZU PRÜFEN] to be checked), plus `NAMENSVETTER:` / `NEBENWEG:` (namesake / side path); per section the mark `GESCHICHTE: …` (story) | working a report in |
| `TIME-PICTURES.md` | time context (what was going on then), marked | working a report in |
| `epochs.tsv` | fixed list of epochs: the only values for `epochen:` in the stories, time bands in the app | main thread |
| `lexicon/<schluessel>.md` | **lexicon**: words from the stories and the tree, one to four sentences each with a general source | the task "Lexicon" of `STORY-PROMPT.md` (the paid run: `make lexicon TERMS="…"`) |
| `CONTRADICTIONS.md` | contradictions between sources, with mechanism, numbered | working a report in |
| `PLACES.md` + `places.geojson` | every place with coordinates, person IDs, status; always change both files together | working a report in |
| `METHODS.md` | principles in brief, error log and chronicle of this family (in the app the note `REFN METHODS`) | main thread |
| `SEARCH-MATRIX.md` | who was searched for in which source, with what result | main thread |
| `TODO.md` | open steps that humans have to take: requests, orders, questions to the family | main thread |
| `scratchpad/reports/<topic>.md` | **research reports** by the agents: finds, transcriptions, negative findings with control probe. Intermediate states, not the current state | research agents |
| `scratchpad/facsimiles/<source>/` | facsimiles with descriptive file names (`scratchpad/facsimiles/README.md`) | research agents, main thread |
| `scratchpad/web/<topic>/` | raw data from queries | research agents |
| `scratchpad/suggestions/` | suggestions from the family out of the app (`open.md` generated, `done.txt` maintained) | `make suggestions` |
| `local/` | large raw files (whole newspaper issues), the model that hears voice messages (`whisper-models/`) and what it heard (`transcribe/`), not in git | `make transcribe-model`, `make transcribe` |
| `knowledge/` | the general knowledge of the framework, a copy that the framework's `make update` replaces. What is newly learnt here and holds for every family goes into `knowledge/NOTES.md` (with a date, without the family), not into the family's files | main thread |
| `config.mk` | the settings of this folder: the app of this family (`THEME`), the language of the stories (`LANGUAGE`), the folders with phone photos | `make app` writes `THEME`; the person the rest |
| `README.md` | what this folder is and its commands, for people | – |
| `server/Makefile` | `make import`: builds into `build/` and loads into the app | – |
| `build/` | generated import data and the printouts for relatives (`build/export/`), git-ignored | `make import`, `make booklet` |
| `tools/` | Go: stories check, material package, import generators, source requirement, tests | development with TDD |
| `nara-scrape/` | Go: full-text search in films of the US National Archives catalogue, a copy of the framework like `tools/` | development with TDD |
| `tools/lang/<code>.md` | **language packs**: everything in the tools that depends on the language of the stories (word lists of the check, endings, dates, the texts the tools write, "For the writer"); `LANGUAGE` in `config.mk` chooses one (`de`, `en`, `es`) | a copy of the framework, like `tools/` |
| `STORY-PROMPT.md` | rules, format and commissions for a story; the family's own word lists, which the check adds to those of the language pack | main thread |

In working files, persons are named by their ID (`@I12@`); check before use with `cd tools && make people`.
`@I1@` is the starting person. Family statements are sources of their own with `REFN FAMILIENANGABE`
(family statement; `knowledge/EVIDENCE.md` §4c); which ones exist is in `FAMILY.md`.

---

## 3. Hard rules

- **Never give family data to external services** (models other than the one you run in, translators, text
  recognition, uploads to tree portals), never copy it into tests or other repositories, not even into the
  framework. Searching for a deceased person in a portal or an archive is the work itself; nothing about living
  people goes into a search field (below). Place names may be looked up for coordinates (Nominatim in Docker, at most one request per second,
  user agent `stammbuch-research`), but only place names.
- **Forms and requests are prepared, never sent.** A form (an archive's order form, an application) may be filled
  in and a request written out, and filed as a file for the human; the human checks it, signs it and sends it.
  Never insert a signature, never submit, never confirm.
- **Humans do the logins.** Never enter, choose or store passwords, never solve CAPTCHAs, buy nothing, take out or renew no subscription, change nothing on accounts or on other people's
  family trees. If a session expires: stop, report, the human logs in again. Which accesses exist and what applies
  there: `FAMILY.md` and `knowledge/ACCOUNTS.md`.
- **A step that needs a human is asked for at once.** When the work meets something only the person can do (a
  login, a robot check, a consent wall, a browser setting such as automatic downloads, a free account that is
  missing, a download that leaves no file), the main thread tells the person immediately, in one message that can
  be followed as it stands: the address, the exact action, the setting and its pattern, which tab to leave open.
  Then it goes on with everything that does not depend on it. A line under OFFEN at the end of the round is not
  enough, and stopping quietly is a fault. A background agent does not keep such a step for its report, which
  arrives only when the agent has finished: it sends it to the main thread as a message the moment it meets it
  (in Claude Code `SendMessage` to `main`), and the main thread passes it on to the person as soon as it arrives,
  before anything else (`knowledge/METHOD.md` §4).
- **In portals only search and read.** Never upload family data, confirm matches, write messages to tree owners,
  make entries in other people's trees. Records, images and any other file a portal offers (PDFs, archives,
  pictures) may always be downloaded or taken as screenshots for the private archive. Respect quotas.
- **Public sources by `curl`, logged-in portals only in the browser.** Images and files of sources without a
  login are fetched with `curl` in a container (about one request every two to three seconds), so the shared
  browser stays free. A logged-in session is used only through the browser: never copy its cookies or tokens
  into `curl` or a script (`knowledge/METHOD.md` §4).
- **Stop at HTTP 429 or a limit message**, at once, and report it as OFFEN (open), never as a negative finding. A
  limit counts for the whole account, across all agents and the person: one agent that keeps querying uses up the
  searches of everyone (`knowledge/ACCOUNTS.md`).
- **Only one agent writes `tree/family.ged`**: the main thread or the one agent commissioned to work a report
  in. Agents running in parallel write reports, never the tree.
- **Nothing about living people goes outside**: not into search fields, forms, archive requests or web searches.
- **The family's voice stays on this machine**: a voice message is never given to an online transcription
  service, a chat or a portal. It is written down here, without a network (`cd server && make transcribe`, §7),
  and a statement rests only on the wording the family has checked.
- **Everything except Go runs in Docker** (jq, ImageMagick, pdftotext, Python only with `-I`, the app).
- **Commit only with targeted paths** (`git add <path>`, never `git add -A`), and check
  `git diff --cached --name-only` beforehand. The commit message gives the why and ends with the model's
  `Co-Authored-By:` trailer. Never push without an explicit commission. Do not commit other people's uncommitted
  changes along with yours. Research agents never commit.
- **No sentence about kinship from memory.** Always look it up in the tree. Never write from one person's point of
  view ("our", "my grandfather") in shared files.
- **Keep documentation and conjecture apart.** Every negative finding needs a control probe. Text recognition
  systematically misreads Kurrent (old German handwriting) and Fraktur (blackletter). An index is not the original
  (QUAY 2; only the image that has been read is QUAY 3).
- **A printed text is evidence only with its text.** A newspaper article, a page of a book or a printed list that
  is cited as a source is filed as a facsimile: the whole article, every page it runs over, under
  `scratchpad/facsimiles/<source>/` with a descriptive name. Its title, date and page number in a note are a
  lead, not evidence: what the article says is the source, and a portal may be gone tomorrow. Where a portal
  offers no download, a screenshot at a zoom that leaves the text readable serves.
- **A supposition is never told as a fact**, in the tree, in a chain or in a story. What is only probable carries
  its word of doubt where it is said; an indication does not become documented by being retold. The check of the
  stories reports a story that rests on a chain that is not documented and has no word of doubt, and warns where
  the chain is documented only in part (`knowledge/PROOFS.md`, "Status").
- **No dramatic or private matter of anyone alive in a story**: divorce, separation, custody, adoption, illness,
  a crime done or suffered, arrest, debts, love life, quarrels. Not because a newspaper printed it, not in a
  quotation, not on a wish. Such a story is not written. The check reports the plain words (language pack,
  "Private words") in a story with someone alive at its centre or beside it; the rule is wider than the list.
- **Do not delete evidence.** A facsimile is replaced only if the new shot is better; then change all references
  (OBJE/FILE, reports, chains) to the new file.
- **Do not tidy contradictions away.** What is superseded stays, marked "ÜBERHOLT am <date>: …" (superseded on
  <date>); what is rejected goes into the data as counter-evidence (`knowledge/EVIDENCE.md` §4a). The only
  exception is where `FAMILY.md` provides for it for the own memories of the person who does the research
  (`REFN EIGENE-ANGABE`, own statement; `knowledge/EVIDENCE.md` §4c).
- **What the family reads is written in the family's language** (`LANGUAGE` in `config.mk`, the language of the
  stories), from the first line on: in the tree the notes at people, events and families, the titles of the
  sources and their `PUBL` lines, the pages of the citations, the texts of the tasks (`_TODO`), the chains in
  `PROOF-CHAINS.md`; and the stories and the lexicon. All of it is shown in the app and in an export exactly as it
  was written: nothing translates it on the way. A tree with notes in one language beside stories in another
  shows the family a mixed app, and putting that right afterwards means going through every line of the tree.
  A quotation from a source stays in the words of the source. The words of the format itself that the family
  sees (the labels and status of a chain, the marks ÜBERHOLT and HILFSPERSON, the type of a refuted statement,
  the headings of a task's note) are written in the family's language too: each language's words stand in
  `tools/lang/<code>.md`, "Format words". The tools and the app read them in every language, and
  `cd tools && make words` puts a folder's chains and tree into its own. Identifiers stay as they are in every
  language: `REFN WIDERLEGT`, `REFN K7`, `STAT DISPROVEN`, the keys and values of a story's head.
- **Working files are written in the folder's working language** (`WORK_LANGUAGE` in `config.mk`; without it the
  family's language): the research reports, `RAW-MATERIAL.md`, `CONTRADICTIONS.md`, `METHODS.md`, the briefs for agents.
  The family does not read them. A family whose language is not the one the agents and the framework share may
  set English here, so that a report can be read and reused across families; a folder that has worked in the
  family's language keeps it. A transcription keeps the words of its source in either case.
- **Visibility** (who sees what in the app, whether living people are shown in full) is a decision of the family and
  is recorded in `FAMILY.md`. Without a decision this applies: the app requires login, living people are shown to
  members, and nothing goes outside.

---

## 4. Procedure: research with background agents

The **main thread** distributes, reads, records and commits. The actual searching is done by
**background agents**, one per independent question (one line, one archive, one legend). Every agent works in a
browser tab of its own, opens it at the start, never touches another tab and closes its own at the end. Portals with
a search limit get exactly one agent (`knowledge/ACCOUNTS.md`). When it starts several agents, the main thread
tells the person in one line that steps for them will come in as they arise, not at the end. Before a round that
downloads, it gives the person the list of the portals the agents will use and asks for Chrome's permission for
automatic downloads for all of them at once (`[*.]<domain>` under `chrome://settings/content/automaticDownloads`):
otherwise each portal stops in the middle of its run (`knowledge/METHOD.md` §4).

### Template: research commission

```text
Family research in <absolute path of this folder> (reports are written in the folder's working language,
`WORK_LANGUAGE` in `config.mk`, else `LANGUAGE`; a transcription keeps the words of its source). <Portal> is logged in in the browser, read only.
GOAL: <one question, e.g. "parents of Anna Muster (@I7@)">.

PRIOR WORK: <reports in scratchpad/reports/…, sections>, PROOF-CHAINS.md <K numbers>,
in the GEDCOM <IDs> (read, do not change). State of the search: SEARCH-MATRIX.md.
KNOWLEDGE: read knowledge/sources/<file>.md on this portal beforehand.

TASKS: <numbered, with holdings, years, spelling variants from FAMILY.md>.

RULES: Transcribe entries word for word, mark uncertain readings with [?]. Save images to
scratchpad/facsimiles/<source>/ with a descriptive name, the right way up: every ImageMagick call begins with
-auto-orient, and you read the picture anyway, so if the writing still lies on its side or stands on its head,
turn it (-rotate 90, 180 or 270) before you file it. Crop a film exposure or a scan to the entry at full
resolution, never shrink it. A newspaper article, a page of a book or a printed list you cite: file the whole
article as an image, every page it runs over (no download: a screenshot at a zoom that leaves the text readable);
title, date and page number alone are a lead, not evidence. Every negative finding with a control probe; report a technical failure (error message,
limit, empty page) as OFFEN (open), not as a negative finding. On HTTP 429 or a limit message stop at once: the limit
counts for the whole account. Mark namesakes. Note the working call (URL, filter) word for word. Own tab, close it
at the end. No logins, no forms, no purchases, upload nothing, confirm nothing. If the session expires: stop, report.
A step only a person can take (login, robot check, consent wall, browser setting, missing account, a download that
leaves no file): do not try around it. Send it to the main thread AT ONCE as a message (SendMessage to "main"; one
line: the address, the exact action, the tab to leave open), go on with the rest, and list it again under NEEDS A
HUMAN in the report.
Do NOT touch tree/family.ged, commit nothing.

RESULT: scratchpad/reports/<topic>.md. Report briefly: NEEDS A HUMAN (first, if anything), NEWLY DOCUMENTED,
NEW LEAD, NEGATIVE FINDING, OPEN, SIDE FINDINGS FOR THE STORIES, and what was learnt about the source itself (for
knowledge/NOTES.md).
```

### Template: working a report in

Every report is entered in **four places**, not only in the GEDCOM. A long report is worked in in parts (one chain,
one line or one person at a time), each part with its checks and its own commit: a failed check or a lost session
then costs one part, not the whole report.

1. **GEDCOM**: facts with a source (`0 @S<n>@ SOUR` with title, archive, shelfmark, image), `QUAY` on the
   citation, `STAT` on parent edges, counter-evidence, places, media as `OBJE` (`knowledge/EVIDENCE.md`).
2. **PROOF-CHAINS.md**: a new or changed chain `## K<n>.` with a line `Personen:` (IDs); structure and patterns in
   `knowledge/PROOFS.md`.
3. **RAW-MATERIAL.md** (raw material): side finds, namesakes, dead ends, time context, each sentence marked and with
   person IDs, only what is not yet a story. Also, where needed, `TIME-PICTURES.md`, `CONTRADICTIONS.md`,
   `PLACES.md` + `places.geojson`, `SEARCH-MATRIX.md`.
4. **Story**: Test the find against the criteria (`STORY-PROMPT.md`, "What makes a story", i.e. what
   becomes a story) and write the decision into RAW-MATERIAL.md at the section: `GESCHICHTE: <schluessel>`,
   `GESCHICHTE: <schluessel> (Einschub)` (insertion) or `GESCHICHTE: nein (<reason for exclusion>)`.
   - **The session writes the stories**, not a paid run: the main thread builds the material without a model
     (`cd tools && make story-materials KEY=<schluessel> IDS="I2 I3"`, or without KEY for every story that is
     there) and hands the task to a background agent with the brief of `knowledge/STORY-BRIEF.md` (what is to be
     told, kind, load-bearing criteria, basis, weight). The brief holds what no program enforces there: the agent
     writes only `stories/<schluessel>.md`, checks it (`make -s -C tools stories-check KEY=<schluessel>`),
     commits nothing and reports every new particular with its place in the material. One agent per strand of the
     family with three to four stories; after a round over many stories two fresh agents read a sample against
     the material. Then `make stories-check`.
   - With an API key the same task can be a paid run (`cd server && make story KEY=<schluessel> IDS="I2 I3"
     TASK="…"`; `make time-picture`, `make translation`, `make lexicon`): one run at a time, **never several in
     parallel** (they failed and were charged all the same).
   - If the find changes an existing story (or the check reports it as STALE): bring it up to date, the same
     task with "Nachführung: <what has changed>" (update), or by hand; then set `stand.ged` to the current
     commit. Where the change does not touch the story's text (you have read the story against it), commit the
     tree and run `cd tools && make stories-stamp KEYS="<schluessel> <schluessel>"`: it sets `stand.ged` and
     `geprueft` for stories the check calls STALE. `make stories-check` ends on that command with the keys of
     all stale stories; a key whose story is current is left as it is and named. The stamp is your word that
     you read each story against the change: take a key out of the list rather than stamp a story unread.
   - A story in another language (`STORY-PROMPT.md`, "Translations"): the task "Translation", given to an
     agent the same way (the paid run: `cd server && make translation KEY=<schluessel> LANG=<code>`), writes
     `stories/<schluessel>.<code>.md`; only when the family has readers of that language, and only of stories
     that are `fertig`. A story whose words change afterwards makes its translations STALE: the same task brings
     them up. A translation has no status of its own: it is shown
     wherever its story is. `status: entwurf` in its head holds it back for someone who reads that language.
   - The family's memories become stories with `grundlage: erinnert` and their origin, not warnings.
   - After proofreading, the person who does the research sets `status: fertig`; only then do members see it.

What has been learnt about a **source** in the process (a trick, a limit, a trap) goes, with a date, into
`knowledge/NOTES.md`, without the family's names and places: it holds for every family, and from there it flows
back into the framework.

### Editing the GEDCOM safely

- Work on a copy in the scratchpad, insert at unambiguous anchors, then copy back.
- Check against counter-evidence first: `grep -n "WIDERLEGT\|DISPROVEN\|REFN INDIZ" tree/family.ged`.
- A strong candidate for the parents that is the only one is linked as the **only parent family** with
  `STAT CHALLENGED`, never as a second `FAMC` beside an empty or half family: the app shows only the first parent
  family, and the line behind it would stay invisible (`knowledge/EVIDENCE.md` §4a).
- Free IDs: `grep -o "^0 @I[0-9]*@" tree/family.ged | sort -V | tail -1` (likewise `@F`, `@S`, `@O`).
- Checklist afterwards: number of records only growing; no duplicate IDs; no dangling reference; FAMC/FAMS
  and CHIL/HUSB/WIFE on both sides; `QUAY` only under `SOUR`; no blank lines; exactly one `TRLR`; every
  `DATE` line valid under GEDCOM 5.5.1 (`knowledge/EVIDENCE.md` §4d).
- Source requirement: `cd tools && make sources` reports no finding (`knowledge/EVIDENCE.md` §3). It also
  names every child whose year of birth does not fit a parent's years (a parent born after the child or younger
  than twelve at its birth, a mother dead before it) as a finding, and parents of an unusual age as a warning.
- **Before a link to the parents is written:** the father's and the mother's year of birth against the child's
  (`knowledge/EVIDENCE.md` §4, rule 13). A child hung on a namesake of the wrong generation shows here first.
- **Before a find from a film is entered as new:** look for the same film and frame number in
  `scratchpad/facsimiles/` and `SEARCH-MATRIX.md`, and read the year on the frame itself, never from the page
  beside it (`knowledge/EVIDENCE.md` §4, rule 14).
- A link to the parents with `STAT PROVEN` cites the record that names child and parents: `2 SOUR @S…@` with
  `3 QUAY` under the `FAMC`, not only a note (`knowledge/EVIDENCE.md` §2). `make sources` lists the links that
  lack it, as a warning.
- Place details as in `knowledge/EVIDENCE.md` §4b, each with `3 MAP`/`4 LATI`/`4 LONG`.
- Deceased people without a known date: `1 DEAT Y` (otherwise webtrees takes them for living).
- Media: `1 FILE <path>` is the path of the file under `scratchpad/facsimiles/`; `make media` copies exactly
  these files and aborts if one is missing.
- Then `cd tools && make check && make stories-check` (reports stories whose anchors have
  changed), then `cd server && make import`.
- After a rebase or any other rewritten history, `stand.ged` of the stories names commits that are gone, and the
  check reports "the state cannot be read". If the tree and the chains are the same at the new commit:
  `cd tools && make state-switch OLD=<old commit> NEW=<new commit>`. It refuses when they differ: then read the
  stories against the change and set `stand.ged` by hand.

---

## 5. Data into the app

```bash
cd server && make import
```

Builds `build/familie-import.ged` (GEDCOM plus chains, stories, documents, coordinates),
`build/places/familie-orte.geojson`, `build/geschichten/` and `build/media/`, and loads everything into the family's
webtrees server, the app named by `THEME` in `config.mk`.
Beforehand the run checks the stories and the source requirement and backs up the app's data (`make backup`
there). What is added during the import: `knowledge/EVIDENCE.md` §6.

**The import replaces the tree in the app.** It runs only against this family's app: before the first import,
check that `THEME` in `config.mk` points to this family's own clone of the app. There is no default: without
it `make import` refuses to run, so that one family's tree never lands in another family's app.

---

## 5a. Suggestions from the family

Family members edit in the app; their changes stay there as open suggestions, and the import would delete them.
That is why `make import` stops as long as some are open and not marked done.

1. `cd server && make suggestions`: fetches the open suggestions (from the app and from the
   `backups/pending-*.json` archived there by `tree-import`, minus `scratchpad/suggestions/done.txt`) and writes
   them to `scratchpad/suggestions/open.md`: for each suggestion the diff, research points "Behauptung prüfen: …"
   (check the claim: …) and the source rule.
2. One research agent per suggestion, using the template in §4 (goal: check the claim).
3. Working in as in §4. The statement is itself a source: SOUR "Mündliche Auskunft <name>, <date>" (oral
   statement), QUAY 1. If it contradicts evidence, it is added as a NOTE, not silently into the data; what is
   rejected becomes counter-evidence.
4. `make suggestions-done IDS="12 13"` enters the change_ids that have been worked in into the done list.
5. `make import`. What is newly added between the check and the import is archived by `tree-import`; the next
   `make suggestions` finds it there.

**Tasks** (`1 _TODO` on INDI/FAM; format, check and return path: `docs/operations.md` of the app, section
"Aufgaben"; check with `cd server && make tasks`). What the family does on a task comes back as a suggestion.
`open.md` labels it:
- "Handlung: Status-Tags unverändert übernehmen" (action: take over the status tags unchanged): `_WT_USER STAT _SENT
  _CDATE _FAIL _WAY _UPDT` are actions, not claims (`_UPDT`: the day of the family's last action on the task). They go into the GEDCOM without a source check and unchanged.
- "Auskunft: prüfen und einarbeiten" (information: check and work in): `DATA` and uploaded files are information and
  are checked like any other. Take the files over into the own media (`scratchpad/facsimiles/<source>/`, descriptive
  name) and adjust the path in `FILE`.
- Completed tasks stay in the GEDCOM, with status and result.
- Completed by working in: if we work the result of a task in, we close it, unless the family has already done so:
  `2 STAT completed`, `2 _CDATE <today>`, `2 DATA <result in one sentence, without jargon> (eingearbeitet <date>)`
  (worked in on <date>). Never overwrite a status set by the family.

We write only the title, `_CAT`, `_PRTY`, `DATE`, `_COST`, `NOTE` and attachment `OBJE`; never the family's tags
(`_WT_USER STAT _SENT _CDATE DATA _FAIL _WAY _UPDT`). The family reads the `NOTE`: no file paths, no chain abbreviations,
no repo or agent jargon. References `@I…@` may appear in `Warum:` and `Danach:` (the app turns them into links with
names), never in `Text:` (letters to archives): spell out names there.

Every task for humans names at least one alternative (another contact, another archive, another way to the same
information), so that it does not get stuck on one person. `2 _FOR @I…@` only if really only this person can do
the task (own memory, an item in their own possession). Requests ask for scans by e-mail, not for copies by post; for
research purposes a scan of the register entry is enough instead of a certified certificate. Rules and letter
templates: `knowledge/REQUESTS.md`.

A letter (`Text:`) is plain text and arrives as it is written, in a mail program or on paper. It is set out to be
read: short paragraphs with an empty line between them (the salutation; who writes and why; what is asked for;
what is known; costs and thanks; the closing), and a list wherever several things of one kind are named (the
people with their dates, the records asked for, the enclosures): one to a line, each line beginning with "- ".
Never one block of text.

A task that needs a form or a letter that is more than its `Text:` (an archive's own order form, an application
with fields to fill) gets it prepared: filled in as far as the tree and `FAMILY.md` allow, filed under
`scratchpad/facsimiles/anfragen/<key>.pdf` (or `.txt`), and attached to the task as `2 OBJE`, so that it lies with
the task in the app. The `NOTE` says in plain words what is left for the person to do with it: check it, sign it,
enclose a copy of an identity document where the archive asks for one, send it. No file path in the `NOTE`; and
nothing is signed or sent by an agent (§3).

**Documents from the family** (format: `docs/operations.md` of the app, section "Dokumente"). What the family
uploads comes back as suggestions: a new `OBJE` with `1 _UPL` per document and a suggestion of its own per link.
`open.md` sums them up as "Dokument: lesen, belegen, zuordnen" (document: read, document, assign; `open.md` is
written in the language of the language pack).
- Take the `_UPL` block and the `FILE` path (`uploads/<key>-<n>.<ext>`) over unchanged. `make media` mirrors
  the files to `scratchpad/facsimiles/uploads/` and from there to `build/media/uploads/`.
- Read the content and document it: the document is the source, with its own `SOUR` and `QUAY` according to its
  content.
- Attach it to the right persons; the uploader's choice is a suggestion that the document confirms or does not.
  Delete `_STAT unassigned` only when the document has been assigned correctly.
- Follow-up question: a new `_TODO` on the person concerned with `2 _FOR @I…@` of the uploader and `2 OBJE @X…@`.

## 6. Reading: stories in the app

The app shows the stories itself: "My stories" filters to one's own people (the account's person, ancestors and
their siblings, partners, descendants), the reading mode leads from one story to the next in order of time, plus map,
timeline and the stories on person, family and place. This folder only supplies the stories. If a person lacks a
story, write one (§4, point 4).

Relatives without the app get it on paper, for one person: `cd tools && make booklet ROOT=I12` (a booklet of the
ancestors with their finished stories and the open questions) and `make poster ROOT=I12` (every generation
on one large page), both as PDF in `build/export/`. For relatives who read another language than the stories are
written in, add `LANG=<code>` (`make booklet ROOT=I12 LANG=en`): the page's own words are in that language, each
story in its finished translation where there is one, and the file carries the code in its name.

Relatives who should walk through the tree on a screen, without an account on the family's server, get a
static export for one person: `cd server && make export PERSON=I12 OUT=/abs/folder ZIP=1` (add `PASSWORD=1` to
lock the zip). It is the app as a folder that opens by a double click: the tree, the people with their pictures,
the stories, the tasks to read, everyone's own page with the evidence, and the GEDCOM of that part. It holds
everyone the person can reach over family links and nobody else, as the app shows them at that moment, so
import first. That follows every marriage into the next family; `SCOPE=kin` makes it one branch instead: the
person's relatives by blood and the partner of each of them. A story is in an export only if everyone at its
centre and beside it is. What it cannot do is whatever needs the server: taking a task, uploading, suggesting a change.
It is read in the language of this folder (`LANGUAGE` in `config.mk`): the app's own words exist in English,
German and Spanish; what the research wrote (notes, chains, tasks, sources) stays in the language it was
written in, and so do the stories unless they have a version in that language. `TITLE="…"` gives its pages a
title in that language where the app's own title is in another.
- `OUT` lies outside this folder and outside every repository: an export is the family's data, and the app
  refuses a folder a commit could pick up. It is never committed, attached to an issue or uploaded anywhere by
  an agent; the human passes it on.
- The password of a locked zip is drawn by the app and written to a file beside the zip. Do not open that file,
  do not repeat its content, and never choose or set a password yourself: tell the human where the file lies.
- `CONTACT=<an e-mail address>` is whom its readers write to: a task's page then offers to hand the task in
  and to ask about it, by a link that opens the reader's own mail program. The address stands on every page of
  the export, so the human names it; never take one from an account or from the tree.
- Whether to make one, and for whom, is the human's decision: it puts living people into a file that leaves
  the server.

---

## 7. What the family contributes

The person who does the research keeps passing on photos (certificates, book pages) and statements of the family.
Photos are saved under `scratchpad/facsimiles/from-<who>/` and evaluated; statements go into the GEDCOM with QUAY 1,
date and their family source and, if they contradict a source, into `CONTRADICTIONS.md`.

**A voice message** is written down on this machine and nowhere else: `cd server && make transcribe FILE=<audio>
FROM=<who> [LANG=<language spoken>|auto] [WORDS="names and places spoken of"]` files the audio under
`scratchpad/facsimiles/from-<who>/` and writes an automatic transcript beside it (`<audio>.txt`; `[?]` and
`[? a | b]` mark what the model guessed). The family reads it against the audio; their wording goes beside it as
`<audio>.checked.txt` (first line: who checked it, and when) and never replaces the automatic one. A statement
rests on the checked wording only; the source is the audio (`REFN FAMILIENANGABE`, QUAY 1), and its `PUBL` says
how the text was made (`knowledge/EVIDENCE.md` §4c). The model is fetched once: `make transcribe-model`.

Crop and straighten phone photos before committing: `cd server && make pictures` writes previews and
before/after pairs to `build/bilder/`; look at every pair (nothing cut off: page number, footnotes,
caption), set failures to `aus` (off) in `server/pictures.txt`, then `make pictures-replace`. The
originals stay in `build/bilder/original/`: do not delete them until the human says so. Curved book pages
can be flattened afterwards (`server/dewarp/`, procedure at the top of `flatten.sh`); check every result before and
after.

A scan with several photos (an album page, a handful of prints on the scanner) becomes one file per photo with
`cd tools && make pictures-split FILE=<path under scratchpad/facsimiles>`: it writes the pieces and a picture of the
sheet with the pieces drawn in and numbered to `build/bilder/teile/` and touches nothing else. Look at the
`…-uebersicht.jpg` first. A piece that lies on its side or head down: run again with `TURN="2:90 5:180"` (degrees
clockwise; 270 is a quarter turn against the clock). It tells photos apart by the ground between them; a print may run
off the sheet. Prints that touch, or cover the rim of the sheet all round, it does not guess at: it says so and writes the picture of the sheet with a grid
in per cent. Then, and where it found a photo wrongly (a sky as white as the paper), name the pieces by hand,
`CUT="left,top,width,height …"` in per cent of the sheet, as the run prints them for what it finds. Then copy the good pieces into the folder of the
facsimiles under names that say what they show; the sheet itself stays as the source.

Film exposures and scans from portals are cropped to the entry, not shrunk: a whole exposure is large and pale, the
entry cut out at full resolution stays readable. `make pictures-small` shrinks facsimiles; mark cut-outs `voll` in
`server/pictures-small.txt` (a path or a pattern) before it runs, because what was shrunk cannot be enlarged again.
While that file notes nothing, `make pictures-small` refuses to run (`ALL=1` if nothing has to keep its size).
A picture is filed the right way up, by whoever files it: a phone photo is turned only by a note in its metadata,
and a crop or a conversion that drops the note leaves it lying on its side in the app. Begin every ImageMagick
call that writes a picture with `-auto-orient`, look at the result (you read it anyway), and turn what still
lies or stands on its head (`-rotate 90`, `180`, `270`) before it is filed. `make pictures-small` turns what
still carries the note (`knowledge/METHOD.md` §5).

Open requests to the family (missing pages, requests to archives, questions to older relatives) are in `TODO.md` and
as tasks (`_TODO`) in the tree, so that the family finds them in the app.
