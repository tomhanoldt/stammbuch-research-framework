# The family

As of: <date>. This file comes out of the questionnaire (`knowledge/QUESTIONNAIRE.md`) and is kept up to date. It
is what an agent must know about **this** family before searching; everything general is in `knowledge/`.
It contains details about living people and does not leave this folder.

## Who does the research, who reads

- Research is led by: <name> (`@I…@`), starting person of the tree: `@I1@` <name>.
- Readers: <who, how old the youngest are>.
- Goal: <what matters most>.
- Language of this folder and of the stories: <German/English/…> (`LANGUAGE := <code>` in `config.mk`).

## Lines and spelling variants

| Line | Region and time | Denomination | Languages of the papers | Spelling variants (for every search) |
|---|---|---|---|---|
| <surname> | <region, from–to> | <Prot./Cath./…> | <…> | <variant 1, variant 2, ae/oe/ue, foreign-language form> |

## Informants and their sources

| Source | Who | Marker | What they know, from whose hand |
|---|---|---|---|
| `@S1@` | <person doing the research> | `REFN EIGENE-ANGABE` | own memory, papers in own possession |
| `@S2@` | <relative> | `REFN FAMILIENANGABE` | <…> |

Still to ask (urgent first): <oldest living relatives, what>.

## What the family has

| What | With whom | Photographed? | Filed at |
|---|---|---|---|
| <family record book (Familienstammbuch)> | <…> | no | `scratchpad/urkunden/von-<who>/` |

## Traditions and legends

Word for word, with narrator and date; they are checked later (`BEWEISKETTEN.md`), never improved.

- <"…" (told by …, on …)>

## Decisions of the family

Each with a date and who made it. They count as rules for all agents.

| Question | Decision | Who, when |
|---|---|---|
| Visibility of living people in the app | <in full for logged-in members / name only> | |
| Difficult topics | <tell / only in the tree / do not include; exceptions> | |
| Own memories of the person doing the research | <stay as tradition / are deleted as soon as documented or disproved> | |
| Weak circumstantial evidence as a visible line | <yes, with a note / no> | |
| Downloading and photographing from portals | <yes / no / per portal> | |
| Contact with strangers | <no / only by the person doing the research> | |
| DNA | <…> | |

## Accounts and means

No passwords in this file or anywhere in the folder. Humans do the logins.

| Portal | Account exists | Kind, valid until | Limits (downloads, searches) | What agents may do there |
|---|---|---|---|---|
| FamilySearch | <yes/no> | free | – | search and read; enter nothing about living people |
| ARCHION | | <monthly pass until …> | <…> | |
| Ancestry | | | | |
| MyHeritage | | | | only one agent at a time |

- Ceiling for a single request without asking back: <amount>.
- Ceiling for model runs: <per day / month>.
- Reading rooms and libraries within reach (FamilySearch centre, Ancestry Library Edition, archives): <where, who could go>.

## Operation

- App: clone in `<path>`, address `<http://localhost:PORT>`, project name `<COMPOSE_PROJECT_NAME>`.
- Reachable for the family via: <…>. Backups to: <…>.
- Accounts in the app: <who, linked to which person>.
