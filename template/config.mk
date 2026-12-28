# Settings of this research folder, read by server/Makefile and tools/Makefile.

# The app of THIS family: its own clone of webtrees-theme-stammbuch with its own data and its own port
# (START.md of the framework). A path relative to server/ or an absolute one. There is no default on purpose:
# `make import` replaces the tree in the app it is pointed at.
# THEME := ../../webtrees-theme-stammbuch

# The language the stories are written in: the code of a language pack of the tools, tools/lang/<code>.md
# (de, en, es); the default is German.
# LANGUAGE := de

# The language the working files are written in (research reports, RAW-MATERIAL.md, CONTRADICTIONS.md, METHODS.md,
# briefs for agents): what the family does not read. The default is LANGUAGE. No tool reads this: it is a
# rule for whoever writes these files (AGENTS.md, "Hard rules"). Set once and kept: changing it later means
# two languages in the working files.
# WORK_LANGUAGE := en

# Folders under scratchpad/facsimiles that hold phone photos for `make pictures`.
# Default: every folder named from-* (what relatives bring) or book-* (photographed books); von-* and buch-*,
# as they were called until 28 December 2026, count too.
# BILDER_ORDNER := from-grandma book-chronicle
