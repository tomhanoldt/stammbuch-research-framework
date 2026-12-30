#!make
SHELL := /bin/bash

# The tool of the family research: checks the stories and the lexicon against the tree, checks that
# everything shown has a source, builds the material package for a story, writes the import files
# for the app and the family's open suggestions.
# What depends on the language of the stories is in the language packs, lang/<code>.md. They are compiled
# into the tool (go:embed in lang.go) and `go run .` rebuilds it when a pack changed: editing a pack needs
# no extra step.
# The files and folders of the research folder, in the spelling this folder has (names.mk: they were German
# until 28 December 2026, and a folder that still has those names keeps working; `make names` puts it over).
include names.mk
GED  ?= $(call family,tree/family.ged)

# LANGUAGE: the language the stories are written in, the code of a pack in lang/ (de, en, es). The research
# folder sets it in ../config.mk. Never taken from the environment: there LANGUAGE belongs to gettext.
-include ../config.mk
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
TOOL = go run . -lang "$(LANGUAGE)"

# webtrees import: GEDCOM plus evidence chains, research documents and coordinates.
IMPORT    ?= ../build/familie-import.ged
KETTEN    ?= $(call family,PROOF-CHAINS.md)
ORTE      ?= $(call family,places.geojson)
DOKUMENTE ?= $(call family,METHODS.md),$(call family,TIME-PICTURES.md),$(call family,CONTRADICTIONS.md)

# Stories (STORY-PROMPT.md): stories/<schluessel>.md, checked against the tree. PROMPT holds the
# family's own word lists; they add to those of the language pack.
GESCHICHTEN     ?= $(call family,stories)
GESCHICHTEN_OUT ?= ../build/geschichten
PROMPT          ?= $(call family,STORY-PROMPT.md)
ZEITBILDER      ?= $(call family,TIME-PICTURES.md)
EPOCHEN         ?= $(call family,epochs.tsv)
LEXIKON         ?= $(call family,lexicon)
URKUNDEN        ?= $(call family,scratchpad/facsimiles)
# The narrative files a story's material is drawn from.
RAW             ?= $(call family,RAW-MATERIAL.md),$(KETTEN),$(call family,CONTRADICTIONS.md),$(ZEITBILDER)
STORY_FLAGS = -ged "$(GED)" -stories-dir "$(GESCHICHTEN)" -chains "$(KETTEN)" -places "$(ORTE)" -prompt "$(PROMPT)" -time-pictures "$(ZEITBILDER)" -epochs "$(EPOCHEN)" -lexicon "$(LEXIKON)" -facsimiles "$(URKUNDEN)"

# webtrees place data: one point per level of every PLAC, for Administration → Geographic data.
ORTSDATEN ?= ../build/places/familie-orte.geojson

# The ancestors of one person for relatives without an account in the app, as PDF: a booklet (A4) and a poster
# (every generation on one large page), ../build/export/<root>-vorfahren.pdf and <root>-stammbaum.pdf. The tool
# writes each as a page of HTML with its pictures, made smaller, into ../build/export/work/; Chromium in the
# Playwright image prints that page. The page is only the step before the PDF, nothing to hand out.
EXPORT      ?= ../build/export
WORK         = $(EXPORT)/work
# With LANG=<code> (above) they are made for readers of that language: the page's own words in it, each story in
# its finished translation where there is one, otherwise as it was written. Such a file carries the code in its
# name, so that it stands beside the one in the stories' own language.
FOR_READER   = $(if $(TO_LANG),-reader-lang "$(TO_LANG)")
IN_LANG      = $(if $(TO_LANG),.$(TO_LANG))
AHNEN_HTML   = $(WORK)/$(ROOT)-vorfahren$(IN_LANG).html
AHNEN_PDF    = $(EXPORT)/$(ROOT)-vorfahren$(IN_LANG).pdf
POSTER_HTML  = $(WORK)/$(ROOT)-stammbaum$(IN_LANG).html
POSTER_PDF   = $(EXPORT)/$(ROOT)-stammbaum$(IN_LANG).pdf
PLAYWRIGHT  ?= mcr.microsoft.com/playwright/mcp@sha256:2dfc17e08e8db54678ec965ce9ffb4100be0aa68135774d761bac9035ceb6668
# Loads the page and prints it with backgrounds in the page size the page asks for (@page size; A4 without one).
# A page asks no other host for anything (system fonts, the pictures beside it): the container runs without a network.
PRINT = docker run --rm --network none -v "$(abspath $(WORK)):/work:ro" -v "$(abspath $(EXPORT)):/pdf" \
	--entrypoint node "$(PLAYWRIGHT)" -e '$(PDF_JS)'
PDF_JS = const {chromium} = require("/app/node_modules/playwright-core"); \
	(async () => { const [src, dst] = process.argv.slice(1); \
	const b = await chromium.launch({channel: "chromium"}); const p = await b.newPage(); \
	await p.goto("file://" + src); \
	await p.pdf({path: dst, format: "A4", printBackground: true, preferCSSPageSize: true}); \
	await b.close(); })().catch(e => { console.error(e); process.exit(1); });

# Suggestions of the family (webtrees, open changes) -> open.md.
PENDING ?= ../build/pending-current.json
# ARCHIVE: the pending files this family's app archived (its backups/pending-*.json). No default: server/Makefile
# passes the app named in ../config.mk, so that another family's suggestions are never read by accident.
ARCHIVE      ?=
DONE    ?= $(call family,scratchpad/suggestions/done.txt)
OPEN       ?= $(call family,scratchpad/suggestions/open.md)
COUNT       ?=

YELLOW := $(shell tput -Txterm setaf 3)
GREEN  := $(shell tput -Txterm setaf 2)
RESET  := $(shell tput -Txterm sgr0)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "\n$(YELLOW)Usage:$(RESET) make $(GREEN)<target>$(RESET)\n\n"} \
		/^[a-zA-Z0-9_-]+:.*?##/ {printf "  $(GREEN)%-16s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""

.PHONY: people
people: ## List everyone in the GEDCOM with their id
	@$(TOOL) -ged "$(GED)" -list

.PHONY: story-material
story-material: ## Material package of a story run: make story-material IDS="I2 I3" OUT=<folder>
	@test -n "$(IDS)" -a -n "$(OUT)" || { echo "IDS and OUT missing: make story-material IDS=\"I2 I3\" OUT=<folder>"; exit 1; }
	@$(TOOL) -ged "$(GED)" -material "$(IDS)" -out "$(OUT)" -places "$(ORTE)" -stories-dir "$(GESCHICHTEN)" -raw "$(RAW)" -facsimiles "$(URKUNDEN)"

# The material packages of the stories that are there, for a session that writes the stories itself
# (knowledge/STORY-BRIEF.md): each holds the story's own people, the id lines of its head, as a rewrite needs it.
# With KEY one package; IDS adds people, and for a story that is not there yet they are its people. No model runs.
MATERIALS ?= ../build/geschichten-material
material_comma := ,
.PHONY: story-materials
story-materials: ## Material packages without a model, for every story that is there or for one: make story-materials [KEY=die-toepferei] [IDS="I2 I3"] (into ../build/geschichten-material/<key>)
	@n=0; for f in $(if $(KEY),"$(GESCHICHTEN)/$(KEY).md","$(GESCHICHTEN)"/*.md); do \
		key=$$(basename "$$f" .md); case "$$key" in *.*) continue;; esac; \
		ids="$(subst @,,$(subst $(material_comma), ,$(IDS)))"; \
		if [ -f "$$f" ]; then ids="$$ids $$(awk '/^---$$/{c++;next} c==1' "$$f" | grep -oE 'id: *"@I[0-9]+@"' | grep -oE 'I[0-9]+' | sort -u | tr '\n' ' ')"; \
		elif [ -z "$(KEY)" ]; then continue; fi; \
		[ -n "$${ids// /}" ] || { echo "ERROR: $$key names no people: no story $$f with people in its head, and no IDS" >&2; exit 1; }; \
		$(TOOL) -ged "$(GED)" -material "$$ids" -out "$(MATERIALS)/$$key" -places "$(ORTE)" -stories-dir "$(GESCHICHTEN)" -raw "$(RAW)" -facsimiles "$(URKUNDEN)" > /dev/null || exit 1; \
		n=$$((n+1)); \
	done; echo "$$n material packages in $(MATERIALS)"

# The two steps of `cd server && make transcribe` that need no model (transcript.go): the names and places of the
# tree, which tell the model how they are spelt, and the text the family checks, made from what the model heard.
.PHONY: vocabulary
vocabulary: ## The given names, surnames and places of the tree, one per line, the most frequent first: make vocabulary OUT=<file> [FIRST="Anna Muster, Lindenau"]
	@test -n "$(OUT)" || { echo "OUT missing: make vocabulary OUT=<file> [FIRST=\"names and places to put first, with commas\"]"; exit 1; }
	@$(TOOL) -ged "$(GED)" -vocabulary "$(OUT)" -first "$(FIRST)"

.PHONY: transcript
transcript: ## The text of a voice message as the family checks it, from what the model heard: make transcript JSON=<file> OUT=<file> [THRESHOLD=0.7]
	@test -n "$(JSON)" -a -n "$(OUT)" || { echo "JSON and OUT missing: make transcript JSON=<what the model heard> OUT=<text file>"; exit 1; }
	@$(TOOL) -transcript "$(JSON)" -threshold "$(or $(THRESHOLD),0.7)" -out "$(OUT)"

# The two pages before the print, without help texts: nobody asks for them, and `make example` of the framework
# builds them to check the tool without the Playwright image.
.PHONY: booklet-page
booklet-page:
	@test -n "$(ROOT)" || { echo "ROOT missing: make booklet ROOT=I1" >&2; exit 1; }
	@$(TOOL) $(STORY_FLAGS) -booklet "$(ROOT)" $(FOR_READER) -out "$(AHNEN_HTML)"

.PHONY: poster-page
poster-page:
	@test -n "$(ROOT)" || { echo "ROOT missing: make poster ROOT=I1" >&2; exit 1; }
	@$(TOOL) -ged "$(GED)" -epochs "$(EPOCHEN)" -facsimiles "$(URKUNDEN)" -poster "$(ROOT)" $(FOR_READER) -out "$(POSTER_HTML)"

.PHONY: booklet
booklet: booklet-page ## Booklet of ROOT's ancestors as PDF (A4), for relatives without the app: what is known, the tree at a glance, their stories, dictionary, register, questions: make booklet ROOT=I1 [LANG=en: for readers of another language]
	@$(PRINT) "/work/$(notdir $(AHNEN_HTML))" "/pdf/$(notdir $(AHNEN_PDF))"
	@echo "$(AHNEN_PDF) written"

.PHONY: poster
poster: poster-page ## Poster of ROOT's ancestors as PDF, every generation on one large page, for a print shop: make poster ROOT=I1 [LANG=en]
	@$(PRINT) "/work/$(notdir $(POSTER_HTML))" "/pdf/$(notdir $(POSTER_PDF))"
	@echo "$(POSTER_PDF) written"

.PHONY: import-file
import-file: ## Write the webtrees import file: GEDCOM plus chains, stories (checked), documents and coordinates
	$(TOOL) $(STORY_FLAGS) -import-file "$(IMPORT)" -documents "$(DOKUMENTE)"

.PHONY: places-file
places-file: ## Write webtrees geographic data (GeoJSON): a point for every level of every PLAC
	$(TOOL) -ged "$(GED)" -places "$(ORTE)" -places-file "$(ORTSDATEN)"

.PHONY: stories-check
stories-check: ## Check every story against the tree (anchors, years, names, words, length, basis, pictures, staleness), its translations against it, and the lexicon; KEY=x only one story and its translations
	@$(TOOL) $(STORY_FLAGS) -stories-check $(if $(KEY),-key "$(KEY)",)

.PHONY: stories
stories: ## Check the stories and the lexicon, write them for webtrees to GESCHICHTEN_OUT (geschichten.json, epochen.json, lexikon.json, texte/ with the finished translations, bilder/; the texts link the words of the lexicon)
	@$(TOOL) $(STORY_FLAGS) -stories-out "$(GESCHICHTEN_OUT)"

# A sheet with several photos (an album page, a handful of prints on the scanner), cut into one file per photo
# (split.go). It finds the photos, sets those straight that lie a little askew and keeps their white borders; the
# pieces and a picture of the sheet with the pieces drawn in and numbered go to ../build/bilder/teile, and nothing
# under ../scratchpad/facsimiles is touched. Look at <name>-uebersicht.jpg, then run it again where needed:
# TURN="2:90 5:180" sets a piece upright that lies on its side or head down (degrees clockwise; 270 is a quarter
# turn against the clock), CUT="5,4,42,30 …" names the pieces by hand, left,top,width,height in per cent of the
# sheet, as the run prints them for what it found. It finds photos by the ground between them; a print may run off
# the sheet. Prints that touch, or that cover the rim of the sheet all round, it does not guess at. Then it says so and writes the picture of the sheet with a
# grid in per cent, to read the pieces off for CUT.
# The good pieces are then copied into the folder of the facsimiles under names that say what they show.
# A phone photo of a sheet is cropped and set upright by `cd server && make pictures` first.
TEILE ?= ../build/bilder/teile
.PHONY: pictures-split
pictures-split: ## Cut a scan with several photos into its photos (preview in ../build/bilder/teile, replaces nothing): make pictures-split FILE=von-anna/album-seite-3.jpg [TURN="2:90"] [CUT="5,4,42,30 52,4,43,30"]
	@test -n "$(FILE)" || { echo 'FILE missing: make pictures-split FILE=<path of the sheet under scratchpad/facsimiles> [TURN="2:90"] [CUT="left,top,width,height …"]' >&2; exit 1; }
	@$(TOOL) -split "$(URKUNDEN)/$(FILE)" -out "$(TEILE)" $(if $(CUT),-cut "$(CUT)") $(if $(TURN),-turn "$(TURN)")

# A change of the tree makes the stories about its people STALE. Where the writer has read a story against the change
# and its text holds, this sets stand.ged to the current commit and stand.geprueft to today, instead of an edit by
# hand. It stamps only stories the check calls STALE, and none while the tree in the folder is not committed.
# make stories-check ends on the line with the stale keys, ready to hand over; a key in the list whose story is
# current is left as it is and named, so the list need not be trimmed after a first stamp.
.PHONY: stories-stamp
stories-stamp: ## A story read against a change of the tree, its text holds: set its stand.ged to the current commit: make stories-stamp KEYS="die-muehle der-brief"
	@test -n "$(KEYS)" || { echo 'KEYS missing: make stories-stamp KEYS="<schluessel> <schluessel>"' >&2; exit 1; }
	@$(TOOL) $(STORY_FLAGS) -stories-stamp "$(KEYS)"

# The format words (lang/<code>.md, "Format words": the labels of a chain and its status, the marks in notes, the
# type of a refuted statement, the headings of a task's note) are written in the folder's language. The tools read
# them in every language, so nothing breaks while a folder's files still hold another one's (German, from before
# the words were the pack's). This puts the chains and the tree into the folder's language: first it only tells
# how many lines would change; WRITE=1 writes. Then read the diff, run the checks and commit.
# The files and folders of a research folder were named in German until 28 December 2026 (names.mk has both
# names of each). The tools read a folder under either, so nothing has to be done. To put a folder over to the
# names of today: this tells which files and folders it would move and which of the folder's texts name them;
# WRITE=1 does it. The tree, the stories and the lexicon are never changed: what they still name is told, for a
# human to look at (a story that cites the note METHODIK: the note is called METHODS once its file is). Run it
# on a committed folder, read the diff, run the checks, commit. `make update` first: it brings the tools that
# know both names.
.PHONY: names
names: ## The names of this folder's files: which are still German, and which texts name them; WRITE=1 moves and rewrites them
	@$(TOOL) -names "$(abspath $(FAMILY_ROOT))" $(if $(WRITE),-write)

.PHONY: words
words: ## The format words of the chains and the tree in the folder's language: how many lines would change; WRITE=1 writes them
	@$(TOOL) -chains "$(KETTEN)" -ged "$(GED)" -words $(if $(WRITE),-write)

# After a rebase the commits have new hashes, and stand.ged of the stories names one that is no longer on the
# branch (the check reports "the state cannot be read"). If the tree and the chains are the same at the new commit,
# this switches the stories to it; otherwise it stops, and the stories are read against the change.
.PHONY: state-switch
state-switch: ## After a rebase: switch stand.ged of the stories from OLD to NEW, only if the tree is the same at both: make state-switch OLD=<hash> NEW=<hash>
	@test -n "$(OLD)" -a -n "$(NEW)" || { echo 'OLD and NEW missing: make state-switch OLD=<old commit> NEW=<new commit>' >&2; exit 1; }
	@$(TOOL) -stories-dir "$(GESCHICHTEN)" -state-old "$(OLD)" -state-new "$(NEW)"

# A translation (stories/<schluessel>.<code>.md) names the state of the story's words it was made from; the check
# says when the story moved on. This prints the state of a story as it is now.
.PHONY: translation-state
translation-state: ## The state of a story's words, for stand.original of a translation: make translation-state KEY=die-muehle
	@test -n "$(KEY)" || { echo 'KEY missing: make translation-state KEY=<schluessel>' >&2; exit 1; }
	@$(TOOL) -stories-dir "$(GESCHICHTEN)" -translation-state "$(KEY)"

.PHONY: suggestions
suggestions: ## Write the family's open suggestions to OPEN (COUNT=1 prints only the number)
	@$(TOOL) -suggestions "$(PENDING)" -archive "$(ARCHIVE)" -done "$(DONE)" -open "$(OPEN)" $(if $(COUNT),-count,)

.PHONY: sources
sources: ## Every person and every shown claim needs a SOUR: list the gaps, exit 1 if there are any (WARN=1 only reports); also a finding: a child whose year of birth does not fit a parent's years; proven links to the parents without a citation and parents of an unusual age are listed as a warning
	@$(TOOL) -sources "$(GED)" $(if $(WARN),-warn,)

.PHONY: test
test: ## Run the tests
	go test ./...

.PHONY: check
check: ## Everything before a commit: format, vet, test
	@test -z "$$(gofmt -l .)" || { echo "not gofmt-clean:"; gofmt -l .; exit 1; }
	go vet ./...
	go test ./...

# The targets and parameters were German until 2026-12-23. Each old name says its new one and stops, so that a
# command from an older note does not do something else or nothing.
RENAMED_TARGETS := personen:people geschichte-material:story-material ahnen:booklet ahnen-poster:poster webtrees-import:import-file webtrees-ortsdaten:places-file geschichten-check:stories-check geschichten:stories stand-umstellen:state-switch uebersetzung-stand:translation-state quellen:sources
RENAMED_PARAMS := SCHLUESSEL:KEY ALT:OLD NEU:NEW
define renamed_target
.PHONY: $(1)
$(1):
	@echo 'ERROR: make $(1) is now make $(2)' >&2; exit 1
endef
$(foreach r,$(RENAMED_TARGETS),$(eval $(call renamed_target,$(word 1,$(subst :, ,$(r))),$(word 2,$(subst :, ,$(r))))))
$(foreach r,$(RENAMED_PARAMS),$(if $(filter command line,$(origin $(word 1,$(subst :, ,$(r))))),$(error $(word 1,$(subst :, ,$(r)))=… is now $(word 2,$(subst :, ,$(r)))=…)))
