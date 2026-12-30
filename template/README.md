# Research folder

The research of one family: the tree (`tree/family.ged`), the facsimiles (`scratchpad/facsimiles/`), the
reports of every search (`scratchpad/reports/`), the proof chains (`PROOF-CHAINS.md`) and the stories
(`stories/`). **Private**: it holds facts about living people.

Who the family is and what it decided: `FAMILY.md`. How agents work here: `AGENTS.md`. What is known about
sources, evidence and writing: `knowledge/` (a copy of the Stammbuch research framework; what this research learns
for every family goes into `knowledge/NOTES.md`).

**webtrees does not run here.** It runs in this family's own clone of the app, named in `config.mk`. This folder
only builds the data and loads it there:

```sh
cd server && make import
```

That builds into `build/` (git-ignored): `familie-import.ged` (the tree with proof chains, stories, documents and
coordinates), `places/` (place data), `media/` (the facsimiles the tree names) and `stories/`, and calls the
app's own import. Before that it checks the stories against the tree and that everything shown has a source, and
it backs up the app's data.

What relatives change in the app stays there as open suggestions: `make suggestions` collects them into
`scratchpad/suggestions/open.md`, and `make import` waits until they are worked in and ticked off with
`make suggestions-done IDS="…"` (`AGENTS.md` §5a).

| Command | What it does |
|---|---|
| `cd tools && make people` | everyone in the tree with their id |
| `cd tools && make check` | format, vet and tests of the tools |
| `cd server && make sources` | every person and every shown statement needs a source: lists the gaps, and the children whose year of birth does not fit a parent's years |
| `cd server && make stories-check` | every story against the tree |
| `cd tools && make story-materials [KEY=…]` | the material packages of the stories, without a model: the session's agents write the stories from them (`knowledge/STORY-BRIEF.md`) |
| `cd server && make story KEY=… IDS="…" TASK="…"` | with an API key: one paid run writes one story (never several in parallel) |
| `cd server && make transcribe FILE=… FROM=<who>` | write down a relative's voice message on this machine, without a network (`make transcribe-model` once); the family checks the text before a statement rests on it |
| `cd server && make pictures` | crop and straighten phone photos (look at every pair, then `make pictures-replace`) |
| `cd tools && make booklet ROOT=I12` / `make poster ROOT=I12` | booklet and poster (PDF) of a person's ancestors for relatives without the app (`build/export/`) |
| `cd server && make export PERSON=I12 OUT=/abs/folder ZIP=1` | the app for one relative as a folder and zip that open without a server (outside every repository; `PASSWORD=1` locks the zip) |
| `cd tools && make state-switch OLD=… NEW=…` | after a rebase: the stories' `stand.ged` to the new commit, if the tree is the same |
| `cd server && make help` | everything else |

Everything except Go runs in Docker.

The framework this folder was made from: https://github.com/tomhanoldt/stammbuch-research-framework. There:
`make app DEST=<this folder> PORT=<a free port>` makes this family's app and writes it into `config.mk`;
`make update DEST=<this folder>` refreshes `knowledge/`, `tools/`, `server/` and `nara-scrape/`.
