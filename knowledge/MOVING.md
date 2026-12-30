# Moving to another computer

A family's research lives in three folders, and moving it means copying them. No dump and no tool is needed:
the app's database is one file.

| Folder | What git does **not** carry, so a `git clone` is not enough |
|---|---|
| the research folder | `local/` (large raw files, the model that hears voice messages); `build/` is made anew |
| the family's app (`webtrees-theme-stammbuch`) | `data/` (the database `webtrees.sqlite`, media, what the family uploaded, suggested and ticked off), `.env` (port, account), `INSTANCE.md`; `backups/` if you want the older copies |
| the framework | nothing: copy it or clone it again |

## Three steps

1. **On the old computer:** stop the app, so the database file is not copied in the middle of a write:
   `cd <app> && make down`. Commit what is open in the research folder, and look whether relatives have made
   suggestions that are not worked in yet (`cd server && make suggestions`): they travel with `data/`, nothing
   is lost, but it is good to know.
2. **Copy the folders whole** (a disk, `rsync -a`, a file share; not a clone), and put them **where they lay to
   each other**: the research folder names its app by a relative path (`THEME` in `config.mk`), so the same
   layout needs no change. These folders hold living people's data: no cloud folder, no upload.
3. **On the new computer:** install Docker, git, Go and make; then `cd <app> && make up`. Open the app, sign
   in, look at the tree. In the research folder run the checks once: `cd tools && make check && make sources &&
   make stories-check`.

**Do not run `make import` to "fill" the new app.** The copied `data/` is the current state, with everything the
family did in the app; an import replaces the tree from the research folder.

## What is not in these folders

- **Static exports** handed to relatives lie wherever you put them, outside every repository.
- **The assistant's memory and past sessions** (for Claude Code: under `~/.claude/projects/`) are kept by the
  folder's absolute path. Copy them along and keep the same path on the new computer, or start without them:
  the research folder's own files (`AGENTS.md`, `TODO.md`, `knowledge/NOTES.md`) carry what matters.
- **Logins in the browser** to portals and archives.

## Copies of the app's data

The app's `make backup` copies `data/` to `backups/data-<time>` and keeps the newest five (`KEEP=<number>`).
`make import` makes one every time. For a safety copy elsewhere, stop the app and copy the app folder as in
step 2; there is no archive format of its own.
