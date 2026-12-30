#!make
SHELL := /bin/bash

# This folder does not run webtrees. It builds GEDCOM, place data, stories and media into ../build
# (git-ignored) and loads them into the family's webtrees server, the app, which runs in a neighbouring
# folder (START.md). One clone of the app per family, each with its own data directory: two containers on
# one data directory overwrite each other's base_url in config.ini.php, because the image rewrites it on
# every start.
# THEME, the path of this family's app, has no default on purpose: an import replaces the tree in the app,
# so the research folder must name its app itself in ../config.mk. Otherwise a research folder that happens
# to lie beside another family's app would load its tree into that one.
-include ../config.mk
# LANGUAGE: the language the stories are written in, a language pack of the tools (../tools/lang/<code>.md),
# set in ../config.mk. Never taken from the environment: there LANGUAGE belongs to gettext.
ifeq ($(origin LANGUAGE),environment)
LANGUAGE := de
endif
LANGUAGE ?= de

# LANG=<code> on the command line: the language a translation, a booklet or a poster is made in. Only the command
# line counts: in the environment LANG is the locale of the shell. Given here, it is not handed on to the programs
# a recipe starts, which would take "de" for a locale.
ifeq ($(origin LANG),command line)
TO_LANG := $(LANG)
unexport LANG
endif
# The files and folders of the research folder, in the spelling this folder has (../tools/names.mk: they were
# German until 28 December 2026, and a folder that still has those names keeps working). The *_NAME ones are the
# same seen from the folder itself, as a model that works there is told them.
include ../tools/names.mk
GED         := $(call family,tree/family.ged)
FACSIMILES  := $(call family,scratchpad/facsimiles)
STORIES     := $(call family,stories)
LEXICON     := $(call family,lexicon)
SUGG_DONE   := $(call family,scratchpad/suggestions/done.txt)
SUGG_OPEN   := $(call family,scratchpad/suggestions/open.md)
PICTURES_TXT       := $(notdir $(call family,server/pictures.txt))
PICTURES_SMALL_TXT := $(notdir $(call family,server/pictures-small.txt))
FACSIMILES_NAME := $(patsubst ../%,%,$(FACSIMILES))
STORIES_NAME    := $(patsubst ../%,%,$(STORIES))
LEXICON_NAME    := $(patsubst ../%,%,$(LEXICON))
SUGG_OPEN_NAME  := $(patsubst ../%,%,$(SUGG_OPEN))
STORY_PROMPT    := $(notdir $(call family,STORY-PROMPT.md))
EPOCHS_NAME     := $(notdir $(call family,epochs.tsv))
BUILD := $(abspath ../build)

YELLOW := $(shell tput -Txterm setaf 3)
GREEN  := $(shell tput -Txterm setaf 2)
RESET  := $(shell tput -Txterm sgr0)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "\n$(YELLOW)Usage:$(RESET) make $(GREEN)<target>$(RESET)\n\n"} \
		/^[a-zA-Z0-9_-]+:.*?##/ {printf "  $(GREEN)%-12s$(RESET) %s\n", $$1, $$2} \
		/^##@/ {printf "\n$(YELLOW)%s$(RESET)\n", substr($$0, 5)}' $(MAKEFILE_LIST)
	@echo ""

##@ Data

.PHONY: need-app
need-app:
	@[ -n "$(THEME)" ] || { echo "ERROR: THEME is not set: in the framework run make app DEST=<this folder> PORT=<a free port> (its START.md, step 3), or write the path of this family's app into ../config.mk." >&2; exit 1; }
	@[ -f "$(THEME)/docker-compose.yml" ] || { echo "ERROR: THEME=$(THEME) is not the app (no docker-compose.yml there)." >&2; exit 1; }

.PHONY: media
media: ## Copy the facsimiles the tree names (1 FILE = path under ../scratchpad/facsimiles) to ../build/media; stops if one is missing
	@# Documents of the family (Aufgaben → Dokumente) lie in the app under data/media/uploads/. Mirror them
	@# here first (backed up and versioned; only copy, never delete there): the FILE path
	@# uploads/<key>-<n>.<ext> then fits unchanged at the import. If the folder is missing: nothing to do.
	@if [ -n "$(THEME)" ] && [ -d "$(THEME)/data/media/uploads" ]; then \
		mkdir -p $(FACSIMILES)/uploads && cp -pR "$(THEME)/data/media/uploads/." $(FACSIMILES)/uploads/; fi
	@mkdir -p $(BUILD)/media
	@# (a FILE that is an address on the web, a video of YouTube or Vimeo, is no file to copy)
	@sed -n 's/^1 FILE //p' $(GED) | tr -d '\r' | grep -v '^https*://' | sort -u | while IFS= read -r f; do \
		[ -f "$(FACSIMILES)/$$f" ] || { echo "MISSING: $(FACSIMILES_NAME)/$$f (1 FILE in the tree)" >&2; exit 1; }; \
		mkdir -p "$(BUILD)/media/$$(dirname "$$f")" && cp -p "$(FACSIMILES)/$$f" "$(BUILD)/media/$$f" || exit 1; \
	done
	@echo "$$(sed -n 's/^1 FILE //p' $(GED) | grep -v '^https*://' | sort -u | wc -l | tr -d ' ') facsimiles of the tree in build/media"

# Shrinks facsimiles at the same path (name and extension stay, never larger); rules in pictures-small.sh,
# exceptions checked by hand in pictures-small.txt: colour (grau, farbig) and cut-outs of film exposures that keep
# their size (voll; patterns like ./familysearch/*-ausschnitt.png). Processes only what is not yet in
# ../scratchpad/facsimiles/.verkleinert with its current checksum. ONLY=png|jpg|pdf narrows it down.
# What is shrunk cannot be enlarged again, and a cut-out of a film exposure keeps its size only if pictures-small.txt
# says so. A file without a single note (only the examples it came with) means that nobody has looked yet: then
# nothing is shrunk, unless ALL=1 says that there really is nothing to keep.
# (KLEIN: the file that is looked at; another one only for pictures-test.)
KLEIN ?= $(PICTURES_SMALL_TXT)
.PHONY: pictures-small
pictures-small: ## Shrink facsimiles in ../scratchpad/facsimiles (PNG 8 bit/grey, JPEG 2400 px Q85, PDF 330 dpi), only those not yet shrunk
	@[ -n "$(ALL)" ] || grep -q '^[[:space:]]*[^#[:space:]]' "$(KLEIN)" 2>/dev/null || { \
		echo 'ERROR: $(KLEIN) notes no picture that keeps its size. Every facsimile would be shrunk, also the cut-outs' >&2; \
		echo '       of film exposures and register scans, and what is shrunk cannot be enlarged again. Mark those' >&2; \
		echo '       folders or files "voll" there first (OUT=<folder> in pictures-small.sh tries a run without' >&2; \
		echo '       replacing anything), or say ALL=1 if nothing has to keep its size.' >&2; exit 1; }
	docker run --rm --entrypoint sh -e ONLY=$(ONLY) -e ANGABEN=/s/$(KLEIN) -v "$(abspath $(FACSIMILES)):/u" -v "$(CURDIR):/s:ro" \
		dpokidov/imagemagick /s/pictures-small.sh

# The shrinking tried on made-up pictures in a throwaway folder (run by the framework's `make test`): a picture
# that lies on its side with a note in its metadata saying how to turn it must come out upright in its pixels,
# whether shrinking saves anything or not. (The scripts have no other test; a renamed variable once stopped
# pictures-small.sh at its first file, and nobody ran it to notice.)
.PHONY: pictures-test
pictures-test:
	@t=$$(mktemp -d) && trap 'rm -rf "$$t"' EXIT && mkdir "$$t/u" && \
	docker run --rm --entrypoint sh -v "$$t/u:/u" -v "$(CURDIR):/s:ro" dpokidov/imagemagick -c ' \
		set -eu; \
		magick -size 3000x1800 gradient:white-gray40 -rotate 270 -orient right-top /u/large.png; \
		magick -size 300x180 xc:white -rotate 270 -orient right-top /u/small.png; \
		sh /s/pictures-small.sh > /u/out.txt; \
		for f in large small; do \
			set -- $$(magick identify -format "%w %h %[orientation]" /u/$$f.png); \
			[ "$$1" -gt "$$2" ] || { echo "pictures-test: $$f.png still lies on its side ($$1 x $$2)"; cat /u/out.txt; exit 1; }; \
			case "$$3" in TopLeft|Undefined) ;; *) echo "pictures-test: $$f.png still carries the note $$3"; exit 1 ;; esac; \
		done; \
		sh /s/pictures-small.sh > /u/again.txt; \
		[ ! -s /u/again.txt ] || { echo "pictures-test: a second run touched the pictures again:"; cat /u/again.txt; exit 1; }' && \
	{ ! $(MAKE) --no-print-directory pictures-small KLEIN=/dev/null 2>/dev/null || { echo "pictures-test: pictures-small ran although no picture is noted to keep its size"; exit 1; }; } && \
	printf '# an example only\n./familysearch/* voll\n' > "$$t/klein.txt" && \
	{ $(MAKE) --no-print-directory -n pictures-small KLEIN="$$t/klein.txt" | grep -q pictures-small.sh || { echo "pictures-test: pictures-small would not run with a note in the file"; exit 1; }; } && \
	echo "pictures-test: ok"

# Crop, straighten and brighten phone photos (book pages, certificates): pictures.sh in the ImageMagick container.
# Processed are the photos not yet committed and those released with "ersetzen" in pictures.txt
# (we replace a committed photo only if it becomes clearly better). First `make pictures`, look at the pairs in
# ../build/bilder/paare, set what fails to "aus" in pictures.txt, then `make pictures-replace`.
# `make pictures PNG=1` also keeps the lossless version (../build/bilder/png), for dewarp/flatten.sh.
# Folders under ../scratchpad/facsimiles with phone photos: what the family brings (from-<who>) and photographed
# books (book-<short title>). Others in ../config.mk.
BILDER_ORDNER ?= $(notdir $(wildcard $(FACSIMILES)/from-* $(FACSIMILES)/book-* $(FACSIMILES)/von-* $(FACSIMILES)/buch-*))
BILDER_LISTE := $(BUILD)/bilder/liste.txt
BILDER_DOCKER = docker run --rm -e PNG=$(PNG) -e ANGABEN=/s/$(PICTURES_TXT) -v $(abspath $(FACSIMILES)):/u$(1) -v $(CURDIR):/s:ro -v $(BUILD)/bilder:/b \
	--entrypoint sh dpokidov/imagemagick /s/pictures.sh

.PHONY: pictures-list
pictures-list:
	@mkdir -p $(BUILD)/bilder
	@{ git -C .. -c core.quotepath=false status --porcelain --untracked-files=all -- $(addprefix $(FACSIMILES_NAME)/,$(BILDER_ORDNER)) \
		| sed -n 's|^.. $(FACSIMILES_NAME)/\(.*\.jpe\{0,1\}g\)$$|\1|p'; \
	  awk '!/^#/ { for (i = 2; i <= NF; i++) { if ($$i ~ /^#/) break; if ($$i == "ersetzen") print $$1 } }' $(PICTURES_TXT); } | sort -u > $(BILDER_LISTE)
	@echo "$$(grep -c . $(BILDER_LISTE)) photos in the list (not committed or released in $(PICTURES_TXT))"

.PHONY: pictures
pictures: pictures-list ## Crop, straighten and brighten phone photos: preview and before/after pairs to ../build/bilder, replaces nothing
	@$(call BILDER_DOCKER,:ro) /b/liste.txt

.PHONY: pictures-replace
pictures-replace: pictures-list ## Copy the versions you looked at from ../build/bilder/neu over the photos (originals to ../build/bilder/original)
	@$(call BILDER_DOCKER,) replace /b/liste.txt

# Suggestions of the family: changes in webtrees stay open there (wt_change, pending), and
# the import deletes them. So `suggestions` fetches them together with those archived by tree-import
# into ../scratchpad/suggestions/open.md; done.txt lists what is already incorporated.
PENDING_JSON := $(BUILD)/pending-current.json
SUGG = PENDING=$(PENDING_JSON) ARCHIVE='$(if $(THEME),$(abspath $(THEME))/backups/pending-*.json)' \
	DONE=$(abspath $(SUGG_DONE)) OPEN=$(abspath $(SUGG_OPEN))

# Fetches the open suggestions from webtrees. Through an intermediate file, and an error stops it:
# an empty or half file would otherwise count as "0 open". Plain `make`, not $(MAKE), like TOOLS below: make -n
# runs every line with $(MAKE) for real, and this one writes the file.
.PHONY: pending-current
pending-current: need-app
	@mkdir -p $(BUILD)
	@make -s --no-print-directory -C $(THEME) pending > $(PENDING_JSON).tmp 2> $(PENDING_JSON).err \
		&& [ ! -s $(PENDING_JSON).err ] \
		|| { echo "ERROR: make pending of the app failed:" >&2; cat $(PENDING_JSON).err >&2; rm -f $(PENDING_JSON).tmp $(PENDING_JSON).err; exit 1; }
	@mv $(PENDING_JSON).tmp $(PENDING_JSON) && rm -f $(PENDING_JSON).err

.PHONY: suggestions
suggestions: pending-current ## Write the family's open suggestions (webtrees plus archive, without the done ones) to scratchpad/suggestions/open.md
	@$(TOOLS) suggestions $(SUGG)

.PHONY: suggestions-done
suggestions-done: ## Tick off incorporated suggestions: make suggestions-done IDS="12 13"
	@[ -n "$(IDS)" ] || { echo 'IDS missing: make suggestions-done IDS="12 13"' >&2; exit 1; }
	@for id in $(IDS); do case $$id in ''|*[!0-9]*) echo "not a change_id: $$id" >&2; exit 1;; esac; done
	@for id in $(IDS); do echo "$$id # incorporated $$(date +%d.%m.%Y)" >> $(SUGG_DONE); done
	@echo "marked as done: $(IDS)"

.PHONY: stories-check
stories-check: ## Check every story against the tree (STORY-PROMPT.md); stops on ERROR, staleness is only reported
	@$(TOOLS) stories-check \
		|| { echo "ERROR: stories do not fit the tree: fix them first ($(STORY_PROMPT), Correction), then make import" >&2; exit 1; }

.PHONY: sources
sources: ## Every person and every shown claim needs a SOUR, and parents' years fit their children's; lists the gaps, stops if there are any
	@$(TOOLS) sources \
		|| { echo "ERROR: sources are missing, or the years of parents and children do not fit: set that right first (AGENTS.md), then make import" >&2; exit 1; }

.PHONY: import
import: need-app stories-check sources media ## Build GEDCOM (with chains, stories, documents, coordinates), stories, place data and media and load them into the app; stops while suggestions of the family are open
	@echo "Loading into the app in $(abspath $(THEME)): its tree is replaced by $(GED) (after a backup of its data)."
	$(MAKE) -C $(THEME) backup
	@$(MAKE) --no-print-directory pending-current
	@n=$$($(TOOLS) suggestions COUNT=1 $(SUGG)) || exit 1; \
	case $$n in ''|*[!0-9]*) echo "ERROR: number of open suggestions unreadable: '$$n'" >&2; exit 1;; esac; \
	if [ "$$n" != 0 ]; then \
		echo "ERROR: $$n open suggestions of the family (see $(SUGG_OPEN_NAME))." >&2; \
		echo "First make suggestions, incorporate them, make suggestions-done IDS=\"…\", then make import." >&2; \
		exit 1; \
	fi
	$(MAKE) -C ../tools import-file IMPORT=$(BUILD)/familie-import.ged LANGUAGE=$(LANGUAGE)
	$(MAKE) -C ../tools stories GESCHICHTEN_OUT=$(BUILD)/geschichten LANGUAGE=$(LANGUAGE)
	$(MAKE) -C $(THEME) stories-check DIR=$(BUILD)/geschichten
	@# A stage of its own, so that a format error in the tasks shows up here and not only in the middle of
	@# tree-import (which checks once more and stops on errors).
	$(MAKE) -C $(THEME) tasks-check GED=$(BUILD)/familie-import.ged
	$(MAKE) -C ../tools places-file ORTSDATEN=$(BUILD)/places/familie-orte.geojson LANGUAGE=$(LANGUAGE)
	@# PENDING=done is safe here: whatever is newly added in webtrees between the check above and the import,
	@# tree-import first archives to $(THEME)/backups/pending-<time>.json, and the next
	@# `make suggestions` finds it there.
	$(MAKE) -C $(THEME) tree-import GED=$(BUILD)/familie-import.ged MEDIA=$(BUILD)/media PENDING=done
	$(MAKE) -C $(THEME) places-import GEOJSON=$(BUILD)/places/familie-orte.geojson
	@# The app reads the stories (geschichten.json, texte/, bilder/) itself.
	$(MAKE) -C $(THEME) stories-import DIR=$(BUILD)/geschichten

# The app for one relative, to pass on: a folder that opens by a double click, without a server and
# without an account (docs/operations.md of the app, "A static export"). It holds everyone PERSON
# can reach over family links, as the app shows them at the moment: so import first. The app makes
# it; this only names the family's app. An export is the family's data: OUT lies outside this folder
# and outside every other repository (the app refuses anything else), and the password of a locked
# zip is drawn by the app and written to a file beside it. Nobody chooses it, and no agent reads it.
# CONTACT is the address its readers write to (to hand a task in, to ask): the human names it.
# SCOPE=kin makes it the export of one branch: only the person's relatives by blood and the partner of each of
# them, not the families those partners come from. A story is in it only if everyone at its centre and beside it
# is (which is why a story stands on one strand).
# The export is read in the language of this folder (LANGUAGE in ../config.mk, the one the stories
# are written in); TITLE gives its pages a title in that language where the app's own is in another.
.PHONY: export
export: need-app ## The app for one relative as a folder (and zip) to pass on, without a server: make export PERSON=I12 OUT=/abs/folder [SCOPE=kin] [TITLE="…"] [CONTACT=name@example.org] [ZIP=1 [PASSWORD=1]]
	@$(MAKE) --no-print-directory -C $(THEME) export PERSON="$(PERSON)" OUT="$(OUT)" LANGUAGE=$(LANGUAGE) \
		$(if $(TITLE),TITLE="$(TITLE)") $(if $(CONTACT),CONTACT="$(CONTACT)") $(if $(ZIP),ZIP=$(ZIP)) $(if $(PASSWORD),PASSWORD=$(PASSWORD)) \
		$(if $(WIDTH),WIDTH=$(WIDTH)) $(if $(WIDTH_EVIDENCE),WIDTH_EVIDENCE=$(WIDTH_EVIDENCE)) $(if $(SCOPE),SCOPE=$(SCOPE))

# Research tasks for the family (1 _TODO at INDI/FAM, format: docs/operations.md of the app,
# section "Aufgaben"). Only builds the import file and checks it, loads nothing.
.PHONY: tasks
tasks: need-app ## Check research tasks: build the import file into ../build and run tasks-check of the app
	$(MAKE) -C ../tools import-file IMPORT=$(BUILD)/familie-import.ged LANGUAGE=$(LANGUAGE)
	$(MAKE) -C $(THEME) tasks-check GED=$(BUILD)/familie-import.ged

##@ Stories

# Deliberately not $(MAKE): make -n really runs every line with $(MAKE), and some of these lines
# start a model run. This way make -n only shows the steps.
TOOLS = make -s --no-print-directory -C ../tools LANGUAGE=$(LANGUAGE)
# What the model reads for everything that depends on the language of the stories (STORY-PROMPT.md).
SPRACHE = the language pack tools/lang/$(LANGUAGE).md (read its section “For the writer” first)
LAUF = $(CURDIR)/run.sh
# The last lines of the check: how many stories, translations and lexicon entries, with how many findings.
SUMME = grep -E '^[0-9]+ (stories|translations|lexicon entries)'
# For the runs that go through every story: the files of translations are not theirs.
OHNE_UEBERSETZUNGEN = The files $(STORIES_NAME)/<schluessel>.<code>.md (two dots in the name) are translations: do not read or change them. \
	A story whose words change makes its translations stale; make stories-check says so, and make translation brings them up.
STAND = $(shell git -C .. rev-parse --short HEAD 2>/dev/null)
# $(1) log folder
KOSTEN = cat "$(1)"/*.json 2>/dev/null | grep -o '"total_cost_usd":[0-9.]*' | cut -d: -f2 \
	| awk '{s+=$$1} END {printf "Cost: %.2f USD (logs: $(1))\n", s}'

# One story is written by one `claude -p` run (STORY-PROMPT.md, "Tasks"): Go first writes the
# material package (IDS: the people of the story; or MATERIAL=<finished folder>), the model exactly one file
# stories/<KEY>.md, then make stories-check checks it. If it reports errors or warnings about this file, the
# same run gets them once for correction (a warning whose remedy is not in the story it names in its report). The run
# fails only on errors of its own file: what the check says about the story's translations is theirs. CHAPTERS: chapters of old books as material (harvest); TASK: what is to
# be told. The run may write only this one file (run.sh, mode dontAsk).
# File rules absolute (Edit(//<path>)): a relative rule (./…) applies against the working folder of the session, and
# every `cd` of the model in Bash moves that; afterwards the run rejected its own Write. An Edit rule also applies
# to Write; own Write(…) rules do not take effect.
GESCHICHTEN_ORDNER = $(abspath $(STORIES))
STORY_MODEL ?= opus
G_LOG = $(BUILD)/geschichten-laeufe/$(KEY)
G_MAT = $(or $(MATERIAL),$(BUILD)/geschichten-material/$(KEY))
G_WERKZEUGE = Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/$(KEY).md)" "Bash(wc *)" "Bash(ls *)" \
	"Bash(make -s -C tools stories-check KEY=$(KEY))" $(G_NETZ)
# G_ART: the task from STORY-PROMPT.md; G_NETZ: tools for the web (only make time-picture).
G_ART = New or harvest
G_NETZ =
G_AUFTRAG = Read $(STORY_PROMPT) completely and carry out the task “$(G_ART)”. \
	KEY = $(KEY), MATERIAL = $(G_MAT), STATE = $(STAND), \
	CHAPTERS = $(or $(CHAPTERS),none), TASK = $(or $(TASK),see the existing file or the material package). \
	Write exactly one file, $(STORIES_NAME)/$(KEY).md. The story text itself is written in the language of $(SPRACHE). \
	You give your report as the answer.
G_KORREKTUR = Correction according to $(STORY_PROMPT), task “Correction”. make stories-check reports for \
	$(STORIES_NAME)/$(KEY).md: $$(grep -E '^(ERROR|WARNING) $(KEY)\.md' "$(G_LOG)/check.txt") Fix every ERROR and every \
	WARNING whose remedy is in the story; a WARNING whose remedy lies in the tree or with the family you name in your \
	report. Write only this file.
# (the check prints the findings of the story and of its translations: only those of the story's own file count here;
# a check that printed no sum did not run through)
G_BEFUND = grep -qE '^(ERROR|WARNING) $(KEY)\.md' "$(G_LOG)/check.txt"
G_FEHLER = { grep -q '^ERROR $(KEY)\.md' "$(G_LOG)/check.txt" || ! grep -qE '^[0-9]+ stories:' "$(G_LOG)/check.txt"; }

# The people of a story that is there already (its head): a rewrite gets the material of the story's own people,
# whatever IDS names. A review of the first rewrites found packages made for other people: the model then took
# the dates of the story's main person from the tree itself, without that person's file.
G_OWN_IDS = $(shell grep -hoE 'id: *"@I[0-9]+@"' "$(STORIES)/$(KEY).md" 2>/dev/null | grep -oE 'I[0-9]+' | sort -u)
G_IDS = $(sort $(subst @,,$(subst $(comma), ,$(IDS))) $(G_OWN_IDS))
comma := ,

.PHONY: story
story: ## Write one story (Opus, about 1-2 USD): make story KEY=die-toepferei IDS="I2 I3" [TASK="…" CHAPTERS="…" MATERIAL=<folder>]
	@[ -n "$(STAND)" ] || { echo 'ERROR: this research folder has no commit yet. Commit it first: a story names the commit it was checked against.' >&2; exit 1; }
	@[ -n "$(KEY)" ] && [ -n "$(G_IDS)$(MATERIAL)" ] || { echo 'ERROR: make story KEY=<schluessel> IDS="I2 I3" [TASK="…"] (IDS may be left out for a story that is there: its own people are taken)' >&2; exit 1; }
	@# a time picture that is there already is rewritten as one, by its own rules and length: as a story it doubles
	@if [ "$(G_ART)" != "Time picture" ] && grep -qsE '^art: *zeit *$$' "$(STORIES)/$(KEY).md"; then \
		echo 'ERROR: $(STORIES_NAME)/$(KEY).md is a time picture (art: zeit): rewrite it with make time-picture KEY=$(KEY) IDS="…" TASK="…"' >&2; exit 1; fi
	@mkdir -p "$(G_LOG)"
	@[ -n "$(MATERIAL)" ] || $(TOOLS) story-material IDS="$(G_IDS)" OUT="$(G_MAT)" > "$(G_LOG)/material.txt"
	@RUN_MODEL=$(STORY_MODEL) $(LAUF) schreiben "$(G_LOG)" "$(G_AUFTRAG)" $(G_WERKZEUGE)
	@$(TOOLS) stories-check KEY=$(KEY) > "$(G_LOG)/check.txt" 2>&1 || true
	@if $(G_BEFUND); then \
		RUN_MODEL=$(STORY_MODEL) $(LAUF) korrektur "$(G_LOG)" --resume schreiben "$(G_KORREKTUR)" $(G_WERKZEUGE) \
			&& { $(TOOLS) stories-check KEY=$(KEY) > "$(G_LOG)/check.txt" 2>&1 || true; }; \
	fi
	@cat "$(G_LOG)/check.txt"
	@$(call KOSTEN,$(G_LOG))
	@! $(G_FEHLER)

# A translation (STORY-PROMPT.md, “Translations”) is one run as well: the model reads the story and the language
# pack of the target language and writes exactly one file stories/<KEY>.<LANG>.md; make stories-check
# then holds it to its story (years, names, words of that language, pictures, paragraphs), and the run corrects once.
# With a file already there the same run brings it up to the story (the check reported it as STALE). LANG: the code
# of the language, as the app writes it (en, es, pt-BR); a region is checked with the pack of its language.
TRANSLATION_MODEL ?= opus
U_PACK = $(firstword $(subst -, ,$(TO_LANG)))
U_DATEI = $(STORIES_NAME)/$(KEY).$(TO_LANG).md
U_LOG = $(BUILD)/geschichten-laeufe/$(KEY).$(TO_LANG)
U_STAND = $(shell $(TOOLS) translation-state KEY=$(KEY) 2>/dev/null)
U_WERKZEUGE = Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/$(KEY).$(TO_LANG).md)" "Bash(wc *)" "Bash(ls *)" \
	"Bash(make -s -C tools stories-check KEY=$(KEY))"
U_AUFTRAG = Read $(STORY_PROMPT) completely and carry out the task “Translation”. \
	KEY = $(KEY), LANG = $(TO_LANG), STATE = $(U_STAND). The story is $(STORIES_NAME)/$(KEY).md; the language you \
	write in is that of the language pack tools/lang/$(U_PACK).md (read its section “For the writer” first). \
	Write exactly one file, $(U_DATEI), without a status line in its head (a translation follows its story; \
	a status line that is already there stays). You give your report as the answer.
U_KORREKTUR = Correction according to $(STORY_PROMPT), task “Translation”. make stories-check reports for \
	$(U_DATEI): $$(grep -F "$(KEY).$(TO_LANG).md" "$(U_LOG)/check.txt") Fix every finding; write only this file.
# (the check prints the findings of the story and of all its translations: only those of this file count here)
U_FEHLER = grep -F "$(KEY).$(TO_LANG).md" "$(U_LOG)/check.txt" | grep -q '^ERROR'

.PHONY: translation
translation: ## Translate one story for relatives who read another language (one run, Opus): make translation KEY=die-toepferei LANG=en
	@[ -n "$(KEY)" ] && [ -n "$(TO_LANG)" ] || { echo 'ERROR: make translation KEY=<schluessel> LANG=<code of the language: en, es, pt-BR>' >&2; exit 1; }
	@[ -f "$(STORIES)/$(KEY).md" ] || { echo 'ERROR: no story $(STORIES_NAME)/$(KEY).md' >&2; exit 1; }
	@[ "$(TO_LANG)" != "$(LANGUAGE)" ] || { echo 'ERROR: $(TO_LANG) is the language the stories are written in (LANGUAGE in config.mk): a translation is in another one' >&2; exit 1; }
	@[ -f "../tools/lang/$(U_PACK).md" ] || { echo 'ERROR: no language pack tools/lang/$(U_PACK).md: the words of a translation are checked with the pack of its language (the framework, README.md, “Language”, says how to add one)' >&2; exit 1; }
	@mkdir -p "$(U_LOG)"
	@RUN_MODEL=$(TRANSLATION_MODEL) $(LAUF) uebersetzen "$(U_LOG)" "$(U_AUFTRAG)" $(U_WERKZEUGE)
	@[ -f "../$(U_DATEI)" ] || { echo 'ERROR: the run wrote no $(U_DATEI), see $(U_LOG)' >&2; exit 1; }
	@$(TOOLS) stories-check KEY=$(KEY) > "$(U_LOG)/check.txt" 2>&1 || true
	@if $(U_FEHLER); then \
		RUN_MODEL=$(TRANSLATION_MODEL) $(LAUF) korrektur "$(U_LOG)" --resume uebersetzen "$(U_KORREKTUR)" $(U_WERKZEUGE) \
			&& { $(TOOLS) stories-check KEY=$(KEY) > "$(U_LOG)/check.txt" 2>&1 || true; }; \
	fi
	@cat "$(U_LOG)/check.txt"
	@! $(U_FEHLER)
	@$(call KOSTEN,$(U_LOG))

# Add cross-references (STORY-PROMPT.md, REFERENCES TO OTHER STORIES): one run goes through all stories and links where
# a story already touches another, or inserts at most one short half sentence of reference. It may edit only
# stories/*.md; afterwards make stories-check must be without errors.
LINK_MODEL ?= sonnet
V_LOG = $(BUILD)/geschichten-laeufe/_verlinken
V_MAT = $(BUILD)/geschichten-material/_verlinken
V_AUFTRAG = Read $(STORY_PROMPT) (RULES, especially REFERENCES TO OTHER STORIES, and “Format”) and \
	$(V_MAT)/geschichten.tsv (all stories: schluessel, titel, kurz, hauptpersonen). Then go through every file \
	$(STORIES_NAME)/*.md. Where the text already touches another story (background story, aftermath, the same \
	person elsewhere), turn the fitting words into a link [words](G:<schluessel>); only where nothing \
	fits and the relation is close, insert at most one short half sentence of reference with a link. At most three links per \
	story, none to itself, none in quotations, letter blocks or picture lines; many stories need \
	none. Change nothing else in the text and nothing in the front matter. The story text itself is written in the language of $(SPRACHE). $(OHNE_UEBERSETZUNGEN) \
	Afterwards make -s -C tools stories-check: no ERROR. \
	Report as the answer: per story the links set.

.PHONY: stories-link
stories-link: ## Add cross-references between the stories (one run, Sonnet); then check
	@mkdir -p "$(V_LOG)"
	@$(TOOLS) story-material IDS=I1 OUT="$(V_MAT)" > "$(V_LOG)/material.txt"
	@RUN_MODEL=$(LINK_MODEL) $(LAUF) verlinken "$(V_LOG)" "$(V_AUFTRAG)" \
		Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/*.md)" "Bash(make -s -C tools stories-check)"
	@$(TOOLS) stories-check | $(SUMME)
	@$(call KOSTEN,$(V_LOG))

# Add pictures (STORY-PROMPT.md, Format: usually two to four, at most five): one run goes through all
# stories and puts fitting pictures of their people from bilder.tsv (material package over all people of the
# stories) at the place the text tells about, and adds bilder: in the front matter. Not at the same time as
# stories-link (same files).
B_LOG = $(BUILD)/geschichten-laeufe/_bebildern
B_MAT = $(BUILD)/geschichten-material/_bebildern
B_IDS = $(shell grep -ho 'id: "@I[0-9]*@"' $(STORIES)/*.md 2>/dev/null | grep -o 'I[0-9]*' | sort -u)
B_AUFTRAG = Read $(STORY_PROMPT) (RULES and “Format”, especially the paragraphs on pictures) and $(B_MAT)/bilder.tsv \
	(datei, path under $(FACSIMILES_NAME)/, objekt, personen, art, erlaubt, titel, notiz). Then go through every file \
	$(STORIES_NAME)/*.md: Which pictures in bilder.tsv belong to its people (column personen against personen in the \
	front matter) and show something the text tells about? Portraits and family photos first, then letters, drawings, \
	special documents; only rows with erlaubt = ja. Look at every picture (Read on $(FACSIMILES_NAME)/<path>) \
	before you set it. Set it as a paragraph of its own ![Caption in one sentence.](bilder/<datei>) at the place \
	the text is just telling about, and enter it in the front matter under bilder: with datei = the path and text = the same \
	caption in double quotes. Together with the existing ones usually two to four, at most five pictures per story; no \
	motif twice, no picture without a relation to the text; where nothing fits, it stays as it is. The caption says only \
	what is to be seen and what the tree carries: no new year, no new surname, no method. The captions are written in the language of $(SPRACHE). $(OHNE_UEBERSETZUNGEN) Change nothing \
	else in the text and the front matter. Afterwards make -s -C tools stories-check: no ERROR, no WARNING about \
	pictures. Report as the answer: per story the new pictures.

.PHONY: stories-illustrate
stories-illustrate: ## Add pictures to the stories (one run, Sonnet); then check
	@mkdir -p "$(B_LOG)"
	@$(TOOLS) story-material IDS="$(B_IDS)" OUT="$(B_MAT)" > "$(B_LOG)/material.txt"
	@RUN_MODEL=$(LINK_MODEL) $(LAUF) bebildern "$(B_LOG)" "$(B_AUFTRAG)" \
		Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/*.md)" "Bash(make -s -C tools stories-check)"
	@$(TOOLS) stories-check | $(SUMME)
	@$(call KOSTEN,$(B_LOG))


# A time picture (STORY-PROMPT.md, “Time picture”) is a story with art: zeit: the same run as make story,
# with the task “Time picture” and WebSearch/WebFetch for the general history. IDS: the family members it
# concerned (for the one sentence about them).
.PHONY: time-picture
time-picture: G_ART = Time picture
time-picture: G_NETZ = WebSearch WebFetch
time-picture: story ## Write a time picture (Opus, with web for general history): make time-picture KEY=kaiserreich IDS="I2" TASK="…"

# Cross-references to the time pictures (STORY-PROMPT.md, “Time picture”, last paragraph): one run goes through the stories;
# where a half sentence already fits a time picture, it becomes the link, otherwise the time picture goes under verwandt.
Z_LOG = $(BUILD)/geschichten-laeufe/_time-pictures-link
Z_AUFTRAG = Read $(STORY_PROMPT) (RULES, REFERENCES TO OTHER STORIES, “Format” and “Time picture”) and \
	$(EPOCHS_NAME). The time pictures are the files $(STORIES_NAME)/*.md with art: zeit; read their front matter (titel, epochen, \
	zeit, orte) and their text. Then go through every other file $(STORIES_NAME)/*.md: Which time pictures explain the \
	world it is set in (a common epoch and the same situation: the same camp, the same trade, the same city, \
	the same region)? For each such time picture: where a half sentence of the text already speaks of it, turn the \
	fitting words into a link [words](G:<schluessel>), at most one per time picture and never in quotations, \
	letter blocks or picture lines; write no new sentences and no new words. Otherwise put the key under \
	verwandt in the front matter (create it if it is missing: verwandt: [<schluessel>]). At most three links per story \
	in total (existing ones count). Change nothing else. $(OHNE_UEBERSETZUNGEN) Afterwards make -s -C tools stories-check: no ERROR. \
	Report as the answer: per story the time pictures as link or under verwandt.

.PHONY: time-pictures-link
time-pictures-link: ## Stories point to their time pictures: link where a half sentence fits, otherwise verwandt (one run, Sonnet)
	@mkdir -p "$(Z_LOG)"
	@RUN_MODEL=$(LINK_MODEL) $(LAUF) verlinken "$(Z_LOG)" "$(Z_AUFTRAG)" \
		Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/*.md)" "Bash(make -s -C tools stories-check)"
	@$(TOOLS) stories-check | $(SUMME)
	@$(call KOSTEN,$(Z_LOG))

# Lexicon (STORY-PROMPT.md, “Lexicon”): one run writes, for a group of terms, one file each
# lexicon/<schluessel>.md, with WebSearch/WebFetch for the general sources. It may write only lexicon/*.md.
LEXIKON_ORDNER = $(abspath $(LEXICON))
LEXICON_MODEL ?= sonnet
ifndef LAUF_NAME
LAUF_NAME := $(shell date +%Y%m%d-%H%M%S)
endif
L_LOG = $(BUILD)/geschichten-laeufe/_lexikon/$(LAUF_NAME)
L_AUFTRAG = Read $(STORY_PROMPT) completely and carry out the task “Lexicon”. TERMS = $(TERMS). \
	Do not change existing entries in $(LEXICON_NAME)/ and do not create a term twice. The entry text itself is written in the language of $(SPRACHE). \
	You give your report as the answer.

.PHONY: lexicon
lexicon: ## Write lexicon entries (Sonnet, with web): make lexicon TERMS="Hufner, Zunft, Seiler"
	@[ -n "$(TERMS)" ] || { echo 'ERROR: make lexicon TERMS="Hufner, Zunft"' >&2; exit 1; }
	@mkdir -p "$(L_LOG)" "$(LEXIKON_ORDNER)"
	@RUN_MODEL=$(LEXICON_MODEL) $(LAUF) lexikon "$(L_LOG)" "$(L_AUFTRAG)" \
		Read Grep Glob WebSearch WebFetch "Edit(/$(LEXIKON_ORDNER)/*.md)" "Bash(make -s -C tools stories-check)"
	@$(TOOLS) stories-check | $(SUMME)
	@$(call KOSTEN,$(L_LOG))

##@ Voice messages

# The family's voice messages are heard on this machine only (knowledge/EVIDENCE.md, section 4c): by a Whisper model
# in a container that has no network, no capabilities and a read-only file system. Only `make transcribe-model`
# has a network: it fetches the model once into ../local/whisper-models (not in git). What the model heard is kept
# in ../local/transcribe/<audio>.json; the text the family checks is written beside the audio, in the language of
# the folder. LANG=<code> on the command line is the language spoken in this one audio (any language the model
# knows, with or without a pack; LANG=auto lets the model tell); without it, the language of the folder.
TRANSCRIBE_IMAGE ?= stammbuch-transcribe
WHISPER_MODELS   ?= $(abspath ../local/whisper-models)
TRANSCRIBE_WORK  := $(abspath ../local/transcribe)
THRESHOLD        ?= 0.7
T_LANG = $(if $(filter auto,$(TO_LANG)),,$(or $(firstword $(subst -, ,$(TO_LANG))),$(LANGUAGE)))
T_RUN  = docker run --rm --cap-drop ALL --security-opt no-new-privileges --read-only --tmpfs /tmp --user "$$(id -u):$$(id -g)" -e HOME=/tmp
T_NAME = $(notdir $(FILE))
# the folder of what this relative sent: from-<who>, or von-<who> where the folder has that one already
T_DIR  = $(abspath $(firstword $(wildcard $(FACSIMILES)/von-$(FROM)) $(FACSIMILES)/from-$(FROM)))
T_TEXT = $(T_DIR)/$(T_NAME).txt

.PHONY: transcribe-image
transcribe-image:
	@docker build -q -t $(TRANSCRIBE_IMAGE) transcribe > /dev/null \
		|| { echo 'ERROR: the image was not built. transcribe/requirements.txt holds the hashes of the wheels of one platform (linux/arm64): on another, write it anew with make transcribe-lock' >&2; exit 1; }

.PHONY: transcribe-test
transcribe-test: transcribe-image
	@out=$$($(T_RUN) --network none --entrypoint python $(TRANSCRIBE_IMAGE) -I /opt/test_transcribe.py 2>&1) \
		&& echo "transcribe-test: ok" || { echo "$$out"; echo "transcribe-test: failed"; exit 1; }

.PHONY: transcribe-model
transcribe-model: transcribe-image ## Fetch the model that hears voice messages, once (about 3 GB, the only step with a network): make transcribe-model [MODEL=large-v3]
	@mkdir -p "$(WHISPER_MODELS)"
	@$(T_RUN) -e MODEL=$(MODEL) -v "$(WHISPER_MODELS)":/models $(TRANSCRIBE_IMAGE) --download

.PHONY: transcribe
transcribe: transcribe-image ## Write down a relative's voice message on this machine, without a network: make transcribe FILE=<audio> FROM=<who sent it> [LANG=<language spoken>|auto] [WORDS="Anna Muster, Lindenau"]
	@[ -n "$(FILE)" ] && [ -f "$(FILE)" ] || { echo 'ERROR: make transcribe FILE=<audio, absolute or seen from server/> FROM=<who sent it> [LANG=<language spoken>|auto] [WORDS="names and places spoken of, with commas"] [THRESHOLD=0.7]' >&2; exit 1; }
	@[ -n "$(FROM)" ] || { echo 'ERROR: FROM=<who sent it> is missing: the audio is filed as $(FACSIMILES_NAME)/from-<who>/$(T_NAME)' >&2; exit 1; }
	@[ -n "$$(ls -A "$(WHISPER_MODELS)" 2>/dev/null)" ] || { echo 'ERROR: no model in $(WHISPER_MODELS) yet: make transcribe-model (once, about 3 GB, the only step with a network)' >&2; exit 1; }
	@[ ! -e "$(T_DIR)/$(T_NAME).checked.txt" ] || { echo 'ERROR: the family has checked this transcript ($(T_NAME).checked.txt): the text they saw stays as it is' >&2; exit 1; }
	@mkdir -p "$(T_DIR)" "$(TRANSCRIBE_WORK)"
	@[ -e "$(T_DIR)/$(T_NAME)" ] || cp "$(FILE)" "$(T_DIR)/$(T_NAME)"
	@cmp -s "$(FILE)" "$(T_DIR)/$(T_NAME)" || { echo 'ERROR: $(T_DIR)/$(T_NAME) is another audio of the same name: give this one its own name' >&2; exit 1; }
	@$(TOOLS) vocabulary OUT="$(TRANSCRIBE_WORK)/vocabulary.txt" FIRST="$(WORDS)"
	@$(T_RUN) --network none -e LANG_CODE=$(T_LANG) -e MODEL=$(MODEL) -e COMPUTE=$(COMPUTE) -e PASSES="$(PASSES)" -e VOCABULARY=/vocabulary.txt \
		-v "$(TRANSCRIBE_WORK)/vocabulary.txt":/vocabulary.txt:ro -v "$(WHISPER_MODELS)":/models:ro -v "$(T_DIR)":/in:ro -v "$(TRANSCRIBE_WORK)":/out \
		$(TRANSCRIBE_IMAGE) "/in/$(T_NAME)"
	@$(TOOLS) transcript JSON="$(TRANSCRIBE_WORK)/$(T_NAME).json" OUT="$(T_TEXT)" THRESHOLD=$(THRESHOLD)
	@cat "$(T_TEXT)"
	@echo ""
	@echo "Written: $(T_TEXT)"
	@echo "Next: the family reads it against the audio. Their wording goes beside it as $(T_NAME).checked.txt (first line: who checked it, and when);"
	@echo "a statement rests on that file, never on this one (knowledge/EVIDENCE.md, section 4c)."

# transcribe/requirements.lock names the versions; requirements.txt carries a sha256 for each wheel of this machine's
# platform. After a change of a version, or on another platform, write it anew here, then build.
.PHONY: transcribe-lock
transcribe-lock:
	docker run --rm --cap-drop ALL --security-opt no-new-privileges -v "$(CURDIR)/transcribe":/src --tmpfs /w:exec \
		--entrypoint sh "$$(sed -n 's/^FROM //p' transcribe/Dockerfile)" -c '\
		pip download -q --no-deps --only-binary=:all: -r /src/requirements.lock -d /w \
		&& cd /w && for f in *.whl; do n=$${f%%-*}; v=$$(grep -i "^$$(echo $$n | sed "s/_/[-_]/g")==" /src/requirements.lock); \
		echo "$$v --hash=sha256:$$(sha256sum $$f | cut -d" " -f1)"; done > /src/requirements.txt'

# The targets and parameters were German until 2026-12-23. Each old name says its new one and stops, so that a
# command from an older note does not do something else or nothing.
RENAMED_TARGETS := geschichte:story uebersetzung:translation zeitbild:time-picture lexikon:lexicon geschichten-check:stories-check quellen:sources geschichten-verlinken:stories-link geschichten-bebildern:stories-illustrate zeitbilder-verlinken:time-pictures-link aufgaben:tasks bilder:pictures bilder-klein:pictures-small bilder-ersetzen:pictures-replace
RENAMED_PARAMS := SCHLUESSEL:KEY AUFTRAG:TASK KAPITEL:CHAPTERS BEGRIFFE:TERMS ZIEL:LANG NUR:ONLY
define renamed_target
.PHONY: $(1)
$(1):
	@echo 'ERROR: make $(1) is now make $(2)' >&2; exit 1
endef
$(foreach r,$(RENAMED_TARGETS),$(eval $(call renamed_target,$(word 1,$(subst :, ,$(r))),$(word 2,$(subst :, ,$(r))))))
$(foreach r,$(RENAMED_PARAMS),$(if $(filter command line,$(origin $(word 1,$(subst :, ,$(r))))),$(error $(word 1,$(subst :, ,$(r)))=… is now $(word 2,$(subst :, ,$(r)))=…)))
