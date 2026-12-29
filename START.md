# Start: from nothing to a research folder and a running app

One family, one parent folder with two things in it:

```
$HOME/families/<name>/
  research/                    the research folder (from this framework, private)
  webtrees-theme-stammbuch/    this family's own clone of the app, with its own data and its own port
```

Keep families apart. The research folder loads its tree into the app that `config.mk` names, and that import
replaces the tree there. A research folder never shares an app with another family, and an app never shares its
`data/` folder with a second container.

---

## 1. What you need

| What | For |
|---|---|
| Docker | the app, and every tool that is not Go (ImageMagick, jq, node for the app's checks) |
| Go 1.25.14 or newer, `make`, `git`, `rsync`, `sqlite3` | the tools in `tools/`, `server/`, `nara-scrape/` and the app's make targets |
| Claude Code, signed in | the main thread and the background agents: they do the research and write the stories. No API key is needed (with one, `make story` runs `claude -p` for one story) |
| A browser the agent can use (Claude in Chrome) | portals that only work in a signed-in browser: you sign in, the agent reads |
| The companion app `webtrees-theme-stammbuch` | what the family reads |

Nothing else has to be installed, and no paid account is needed to begin (`knowledge/ACCOUNTS.md`).

## 2. The research folder

```sh
git clone https://github.com/tomhanoldt/stammbuch-research-framework.git && cd stammbuch-research-framework
make test                                   # the tools' tests
make example                                # an invented family through every check
make new DEST=$HOME/families/<name>/research    # refuses if the folder exists
git -C $HOME/families/<name>/research add -A && git -C $HOME/families/<name>/research commit -m "Empty research folder"
```

The stories are written in German unless you say otherwise: `make new DEST=… LANGUAGE=en` (packs: `de`, `en`, `es`). With another `LANGUAGE` than `de` the starter list of epochs (`epochs.tsv`) is still a
German list about German history: replace it before the first story.

`make new` copies the knowledge, the tools and the empty working files and makes the folder a git repository.
Keep that repository **private**: it will hold facts about living people. Do not push it anywhere without
deciding to.

Commit the empty folder once (the second command above; check `git config user.email` there first if you keep a
private and a work identity apart): a story names the commit it was checked against, and `make update` wants a
clean folder.

## 3. The app for this family

```sh
make app DEST=$HOME/families/<name>/research PORT=<a free port>
```

`make app` clones the app beside the research folder, prepares its `.env` with the port and a project name of its
own (`stammbuch-<name>`, so that two families' servers on one machine never take over each other's container),
and writes the app's path into the research folder's `config.mk` (`THEME`). It leaves the password empty: the app
refuses to start until a person has set one.

Now you, not an agent, edit `$HOME/families/<name>/webtrees-theme-stammbuch/.env`: `WT_PASS` (the administrator's
password) and the administrator's login, name and e-mail (`WT_USER`, `WT_NAME`, `WT_EMAIL`). They are used once,
when the database is created.

```sh
cd $HOME/families/<name>/webtrees-theme-stammbuch
make up                                     # webtrees on http://localhost:<port>; wait until the page answers before `make configure`
make configure TITLE="<title of the tree>" LANGUAGE=<de|en|…>   # the tree "familie" and the settings this app needs; safe to repeat
make configure CHECK=1                      # later: shows what differs from that, changes nothing
```

`LANGUAGE` defaults to `de`.

`make configure` creates the tree `familie` (the import loads into the tree of that name) and sets what the app
needs: visitors must sign in, no self-registration, the Stammbuch theme as default, webtrees' own menus and charts
switched off in favour of the app's pages, the Statistik block on the home page, the language, the GEDCOM-L tags
the research tasks use. What each setting is and where it lives: the app's `docs/operations.md`.

Accounts for the family come later, when there is something to read (`docs/operations.md`, "Accounts"): one per
person, linked to that person in the tree, with the right to suggest but not to accept. Each person sets their
own password.

## 4. The first session

Open Claude Code in the research folder. The agent reads `AGENTS.md`; if `FAMILY.md` still shows its placeholders
(`<name>`, `<date>`), it starts with the questionnaire (`knowledge/QUESTIONNAIRE.md`): who researches and for whom, what is known, what lies at
home, what is told in the family, what the family decides (who may see what, how hard subjects are told, what
agents may do in portals), and the means. It takes about half an hour. From your answers the agent

- fills in `FAMILY.md`,
- enters the first three generations into `tree/family.ged`, every statement with you (or the relative who
  said it) as its source and the lowest rating,
- writes a task for every "I don't know" and for every document at home that is not photographed yet,
- sets up the search matrix (`SEARCH-MATRIX.md`): the persons of the first three generations as rows, the sources that
  suit their regions as columns,
- proposes the three questions that open the most.

Then photograph what is at home and put the pictures into `scratchpad/facsimiles/von-<who>/`. The first real
documents usually name the next generation.

## 5. Accounts, when they are worth it

Start without paying. `knowledge/ACCOUNTS.md` gives the order: free sources without an account, then the free
accounts (FamilySearch first), then one paid pass at a time, and only once a list of questions is waiting for it.
A time-limited pass is prepared with a work plan (which volumes, which years, in which order), not tried out.

You create accounts, sign in and pay. Write into `FAMILY.md` which accounts exist and what agents may do there
(search and read always; download or screenshot only if you say so; never upload, confirm, message or buy).

## 6. The daily loop

1. **A question** ("who were the parents of …?"). The main thread checks what is already proven or disproven
   (`PROOF-CHAINS.md`, `SEARCH-MATRIX.md`) and sends one background agent per independent question, with the brief
   from `AGENTS.md` §4 and the experience for that source from `knowledge/sources/`.
2. **A report** comes back into `scratchpad/reports/`: what was read on the original, what is only a lead, what
   was not found (with the control probe), what failed technically.
3. **Working it in**, at four places: the tree (fact, source, rating), the proof chain, the raw material for
   stories, and the decision whether it becomes a story.
4. **A story**: the session writes it. A program builds the material (`cd tools && make story-materials
   KEY=<key> IDS="I2 I3"`), a background agent writes one file from it (its brief: `knowledge/STORY-BRIEF.md`), a
   program checks it against the tree, you read it and set `status: fertig`. No API key is needed for this.
5. **Into the app**: `cd server && make import`. It checks stories and sources, backs up the app's data, stops if
   relatives have made suggestions in the app that are not worked in yet (`make suggestions`), and then loads
   tree, pictures, places and stories.
6. **What the family does** in the app comes back the same way: suggestions, finished tasks, uploaded documents.

**Relatives without the app** (no account, no network access to it, or they prefer paper) get the same research
printed, for one person at a time:

```sh
cd tools
make booklet ROOT=I12           # the booklet of I12's ancestors, A4: what is known, the tree at a glance, the stories
                              # of their own people (as "My stories" in the app), a dictionary, the register and
                              # the open questions to the family
make poster ROOT=I12    # every known generation on one large page, for a print shop
```

Both are PDFs in `build/export/` (`<root>-vorfahren.pdf`, `<root>-stammbaum.pdf`). Only stories with `status: fertig` are printed. The words on the pages come
from the language pack; the PDF is printed by Chromium in Docker (the Playwright image, `PLAYWRIGHT=` to choose
another). A printout is a copy that does not update itself: it carries the day it was made; make a new
one after larger changes. It holds facts about living people: hand it on as you would the tree itself.

What is learnt along the way about a source or a trap, and holds for any family, goes into the research folder's
`knowledge/NOTES.md`, without names. That file is what flows back into this framework.

## 7. Updating a research folder

```sh
cd stammbuch-research-framework && git pull
make update DEST=$HOME/families/<name>/research
```

It refreshes `knowledge/`, `tools/`, `server/` and `nara-scrape/` there and leaves the family's files alone
(also `knowledge/NOTES.md` and the photo lists in `server/`). Look at the diff in the research folder, run
`make -C tools check stories-check`, then commit.

## 8. What this start does not cover yet

- **`make configure` has not yet run on an instance started with `make up`.** Its check was run against a
  configured instance, and it was applied on scratch databases; its first real run is the first new family. Run
  `make configure CHECK=1` afterwards (it should say that nothing is to change) and look at the home page before
  importing.
- **Reaching the app from outside the house** (a private network such as Tailscale) and a routine for backups off
  the machine are described in the app's docs as a plan, not as something that was run.
- **The whole path was run for one family.** A second fresh installation from these instructions is the test they
  still need: when a step does not work as written, fix the step here.
