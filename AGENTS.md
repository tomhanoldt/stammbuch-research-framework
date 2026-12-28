# For agents: what this repository is and what to do in it

This is the **Stammbuch research framework**: the knowledge, the tools and an empty research folder for
researching a family's history with AI agents. **It holds no family and never will.** A family's research lives
in a folder of its own, made from this one, and that folder has its own `AGENTS.md`.

Read `README.md` (what it is) and `START.md` (the way from nothing to a research folder and a running app).

---

## If the person wants to start researching a family

Do these in order; each command says what it did and what comes next.

1. `make test` and `make example`: the tools work on this machine (Go, make, git; Docker for the app).
2. `make new DEST=<parent folder of the family>/research [LANGUAGE=de|en|es]`: the family's research folder.
   One parent folder per family; never put two families under one. Then commit the empty folder once
   (`git -C <research folder> add -A && git -C <research folder> commit -m "Empty research folder"`; check
   `git config user.email` there first if you keep a private and a work identity apart): a story names the commit it
   was checked against.
3. `make app DEST=<that research folder> PORT=<a free port>`: this family's own clone of the app beside it,
   with the port and a project name of its own, and the app's path written into the research folder's
   `config.mk`.
4. **Stop and hand over to the person:** they set `WT_PASS` (and the administrator's login, name and e-mail) in
   the app's `.env`. Never choose, type, read or store a password yourself. Do not open the app's `.env`: the port
   and the project name are in the output of `make app`, and `make up` itself says when `WT_PASS` is missing.
5. In the app's folder: `make up`, then `make configure` (the tree `familie` and the settings the app needs),
   then `make configure CHECK=1` (must say that nothing is to change). Step 6 needs no app: go on with it if the
   person postpones the password, and come back to step 5 before the first `make import`.
6. Continue **in the research folder**, not here: open it, read its `AGENTS.md`, and if its `FAMILY.md` still shows its
   placeholders (`<name>`, `<date>`), hold the questionnaire (`knowledge/QUESTIONNAIRE.md`) with the person. Everything after that is in
   the research folder's `AGENTS.md`.

Never run `make import` for a family against an app that is not that family's own clone: an import replaces the
tree in the app. `config.mk` of the research folder names the app; there is no default.

## If you work on the framework itself

- **English only**, in documents, comments and the tools' messages. German stays where it is a format between
  programs (the keys and values in a story's head, the marks in the tree, the files the tools write under
  `build/`; see README, "Language") and in the German language pack. The names of a research folder's files
  are English; `tools/names.mk` lists each with the German name it had, and the tools read both: a change to
  that list is tried with `make example` and `make example-old`. Everything a person or an agent types is English: make
  targets, their parameters, the flags of the tools.
- **No family data, ever**: no names of real people (not even first names or parts of names), no villages,
  streets, dates of life, record or film numbers of single persons, and no account of a case by which a person
  could be recognised. Examples use the invented Muster family of Lindenau. This repository is public.
- **What is learnt about sources and method goes into `knowledge/`**, dated (portals change), saying whether it
  was seen once or repeatedly. A research folder collects such lessons in its `knowledge/NOTES.md`; from there
  they come here.
- **Tools are changed here, test first**, never in the copy inside a research folder: `tools/` (Go, no
  dependencies), `server/` (make and shell; everything that is not Go runs in Docker), `nara-scrape/` (Go).
  Research folders get the change with `make update DEST=<research folder>`.
- **Whatever depends on the language of the stories** is in the language packs (`tools/lang/<code>.md`) and the
  kinship words of that language (`tools/kinship_<code>.go`), not in the code. A test holds every pack against
  the German one.
- **Before a commit:** `make test` and `make example` are green. Commit only when asked, with paths named
  (`git add <path>`), a message that says why, and a `Co-Authored-By:` trailer naming the model. Never push
  unless asked.

## What lies where

| Path | What |
|---|---|
| `knowledge/` | method, evidence, proofs, sources by question and by portal, offices and letters, accounts, stories, the questionnaire |
| `template/` | the files a new research folder starts with: its `AGENTS.md`, `FAMILY.md`, the working files, `STORY-PROMPT.md`, `config.mk` |
| `tools/` | Go: story check, source check, material package of a story, import files for the app, the family's suggestions; `lang/` language packs |
| `server/` | `make import` and the model runs that write stories; phone photos made readable |
| `nara-scrape/` | Go: full-text search in films of the US National Archives catalogue |
| `example/` | the invented family that `make example` runs through every check |
| `Makefile` | `new`, `app`, `update`, `test`, `example` |

The app (webtrees with the Stammbuch theme) is a repository of its own:
<https://github.com/tomhanoldt/webtrees-theme-stammbuch>. How it is run and which formats it takes in is in its
`docs/operations.md`.
