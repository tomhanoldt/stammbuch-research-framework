# Stammbuch research framework

A way of researching a family's history with AI agents, and the tools for it: from the first questions to a
family tree in which every statement has a source, and to stories about the people in it that the family reads in
its own private web app, [webtrees](https://webtrees.net) with the [Stammbuch theme](https://github.com/tomhanoldt/webtrees-theme-stammbuch).
*Stammbuch* is the old German word for a family book.

This repository is the framework: knowledge, tools and an empty research folder to start from. It holds no
family. The research of a family lives in a folder of its own, made with `make new`, and stays private.

It was distilled from a real project in which one family was researched this way. What that project learnt about
sources, accounts, searching, traps and writing is here; the family itself is not.

## What you end up with

1. **A research folder** for one family (private, on your machine): the tree as a GEDCOM file, a proof chain for
   every link that was proven or disproven, the facsimiles, the reports of every search, and the stories.
2. **The family's app**: [webtrees](https://webtrees.net) with the Stammbuch theme (the companion repository
   `webtrees-theme-stammbuch`), into which the research folder loads tree, pictures, places and stories. Relatives
   sign in, read their stories, see how sure each link is, take over small research tasks and upload what they have
   at home.
3. **Printouts for relatives without the app**: for one person, a booklet of their ancestors (what is known, the
   tree at a glance, their stories, a dictionary, a register, the open questions to the family) and a poster with
   every known generation on one large page, both as PDF (`cd tools && make booklet poster ROOT=I1`).

## The idea in five sentences

- **Evidence before guess.** An index is not an original, a negative finding needs a control probe, a
  contradiction stays with its mechanism, and what was disproven goes into the data so that nobody checks it twice.
- **One source of facts.** The tree (`tree/family.ged`) carries every fact with its source and a rating;
  reasons live in the proof chains; narration lives in the stories; everything else points there.
- **Agents search, a person decides.** A main thread hands single questions to background agents, reads their
  reports and works them in. The person signs in to portals, sends letters, pays, and reads every story before
  the family sees it.
- **Stories, checked against the tree.** A story is one scene or one question, written by an agent of the
  session from a material package and checked by a program: every year and every surname in it must be anchored in the tree.
- **The data stays with the family.** Nothing about living people goes to a portal, a search engine or a public
  repository. A relative's voice message is written down by a model on the family's own machine, in a container
  without a network, and a statement rests only on the wording the family has checked.

## What is in this repository

| Folder | What |
|---|---|
| `knowledge/` | What was learnt: [method](knowledge/METHOD.md), [evidence in the tree](knowledge/EVIDENCE.md), [proof chains and contradictions](knowledge/PROOFS.md), [given names and the name a person went by](knowledge/NAMES.md), [sources by question](knowledge/SOURCES.md) with experience per portal and archive (`knowledge/sources/`), [closure periods and techniques](knowledge/HANDBOOK.md), [offices and letter templates](knowledge/REQUESTS.md), [accounts](knowledge/ACCOUNTS.md), [how research becomes stories](knowledge/STORIES.md), and the [questionnaire](knowledge/QUESTIONNAIRE.md) a new project starts with |
| `template/` | The empty research folder of a family: the instructions for agents (`AGENTS.md`), the family profile (`FAMILY.md`), the working files and the rules for stories (`STORY-PROMPT.md`) |
| `tools/` | Go: checks the stories against the tree, checks that everything shown has a source, builds the material package for a story, the import files for the app and the booklet and the poster of a person's ancestors for relatives without the app |
| `server/` | Make targets: build and load into the app, the family's suggestions coming back from the app, one model run per story, phone photos of documents made readable, voice messages written down locally (`server/transcribe/`: Python, pinned by hash, only in its container) |
| `nara-scrape/` | Go: full-text search in films of the US National Archives catalogue |
| `example/` | An invented family (the Musters of Lindenau) that runs through all checks |

## Start

```sh
make test       # the tools' tests
make example    # an invented family through every check, built into build/
make new DEST=$HOME/families/<name>/research              # the research folder of one family
make app DEST=$HOME/families/<name>/research PORT=8090    # its own clone of the app beside it
```

Then follow **[START.md](START.md)**: set up the app for this family, hold the first session with the
questionnaire, and decide which accounts are worth having. Moving a family to another computer is copying
three folders: **[knowledge/MOVING.md](knowledge/MOVING.md)**.

## Language

The framework is written in English, and so is everything a person or an agent types: the make targets and
their parameters (`make story-materials KEY=…`, `make sources`, `make booklet ROOT=I1 LANG=de`), the flags of
the tools, and the names of the files and folders of a research folder (`tree/family.ged`, `PROOF-CHAINS.md`,
`stories/`, `scratchpad/facsimiles/`, …). A family's research folder is written in the family's language.

The framework grew up on German records and German prose, and three things still show it:

- **The names of the files were German until 28 December 2026** (`stammbaum/familie.ged`, `BEWEISKETTEN.md`,
  `geschichten/`, …; `tools/names.mk` has both names of each). A folder that still has them keeps working: the
  tools read either. `cd tools && make names` tells what it would move and rewrite to put a folder over, and
  `WRITE=1` does it; it never changes the tree, the stories or the lexicon.
- **Format words** that the family sees in its app (the labels and the status of a chain, the marks ÜBERHOLT and
  HILFSPERSON, the headings of a task's note) are the language pack's: German, English or Spanish, read in all
  three.
- **Identifiers stay German in every language**, because they are a format between programs and nobody reads
  them as words: the keys and values in a story's head (`schluessel`, `art: szene`, `grundlage: belegt`, …),
  the marks in the tree (`REFN WIDERLEGT`, `REFN FAMILIENANGABE`, …), the marks on raw material
  (`[BELEG] [INDIZ] [ALLGEMEIN] [ZU PRÜFEN]`), and the files the tools write for the app and for a story run
  (`build/geschichten/geschichten.json`, `stoff.md`, `personenkreis.md`, …). Each is explained where it is used.

**The language of the stories** is the family's choice. Everything in the tools that depends on it is in one file
per language, a language pack `tools/lang/<code>.md`: the word lists of the story check, the endings of words and
names, dates, and every text the tools write for the family or for the model that writes a story (which reads the
pack's section "For the writer"). The rules for kinship words are beside it in `tools/kinship_<code>.go`.

- **Shipped:** German (`de`, the default and the reference), English (`en`) and Spanish (`es`). English and Spanish
  are first versions: no real stories have been written with them yet, so have a native speaker read the pack.
- **Choose:** `make new DEST=… LANGUAGE=en`, or later `LANGUAGE := en` in the research folder's `config.mk`.
- **More than one language in a family:** the stories are written in one language; single stories can be
  translated for relatives who read another (a file `stories/<schluessel>.es.md` beside the story, written
  like a story by the session or, with an API key, by `make translation KEY=… LANG=es`). A translation carries only words, the check holds it to its
  story with the pack of its language, and the app shows each reader the version in the language they chose for
  its pages, with the others one click away. The booklet and the poster are made for readers of another language
  with `LANG=<code>` (`make booklet ROOT=I1 LANG=de`): the page's own words come from that language's pack, each
  story in its finished translation where there is one, otherwise as it was written. The tree, the chains, the
  lexicon and the epochs stay in the folder's language.
- **Add a language:** copy a pack to `tools/lang/<code>.md` and translate what follows the colons; write
  `tools/kinship_<code>.go` and enter it in `kinships` (`tools/kinship.go`). `cd tools && make check` holds every
  pack against the German one, so that none lacks a text.

The knowledge about sources covers the regions the original research worked in: central Germany, Berlin, the
former Prussian eastern provinces, Slovakia and Hungary, the Soviet Union, the GDR. The method holds elsewhere;
the sources have to be opened up anew and written down: in the framework in `knowledge/sources/`, in a research
folder in `knowledge/NOTES.md`.

## What it does not do

- It does not sign in anywhere, pay, send letters or contact anyone. People do that.
- It does not replace reading the original. Machine reading of old handwriting is a help for finding the line,
  never evidence.
- It does not publish a family. The app requires a login and is meant to run inside a private network.

## License

MIT, see [LICENSE](LICENSE). The companion app is licensed separately (GPL-3.0, like webtrees).
