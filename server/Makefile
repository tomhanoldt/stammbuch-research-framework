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
GED   := ../stammbaum/familie.ged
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
media: ## Copy the facsimiles the tree names (1 FILE = path under ../scratchpad/urkunden) to ../build/media; stops if one is missing
	@# Documents of the family (Aufgaben → Dokumente) lie in the app under data/media/uploads/. Mirror them
	@# here first (backed up and versioned; only copy, never delete there): the FILE path
	@# uploads/<key>-<n>.<ext> then fits unchanged at the import. If the folder is missing: nothing to do.
	@if [ -n "$(THEME)" ] && [ -d "$(THEME)/data/media/uploads" ]; then \
		mkdir -p ../scratchpad/urkunden/uploads && cp -pR "$(THEME)/data/media/uploads/." ../scratchpad/urkunden/uploads/; fi
	@mkdir -p $(BUILD)/media
	@sed -n 's/^1 FILE //p' $(GED) | tr -d '\r' | sort -u | while IFS= read -r f; do \
		[ -f "../scratchpad/urkunden/$$f" ] || { echo "MISSING: scratchpad/urkunden/$$f (1 FILE in the tree)" >&2; exit 1; }; \
		mkdir -p "$(BUILD)/media/$$(dirname "$$f")" && cp -p "../scratchpad/urkunden/$$f" "$(BUILD)/media/$$f" || exit 1; \
	done
	@echo "$$(sed -n 's/^1 FILE //p' $(GED) | sort -u | wc -l | tr -d ' ') facsimiles of the tree in build/media"

# Shrinks facsimiles at the same path (name and extension stay, never larger); rules in bilder-klein.sh,
# exceptions checked by hand in bilder-klein.txt: colour (grau, farbig) and cut-outs of film exposures that keep
# their size (voll; patterns like ./familysearch/*-ausschnitt.png). Processes only what is not yet in
# ../scratchpad/urkunden/.verkleinert with its current checksum. NUR=png|jpg|pdf narrows it down.
.PHONY: bilder-klein
bilder-klein: ## Shrink facsimiles in ../scratchpad/urkunden (PNG 8 bit/grey, JPEG 2400 px Q85, PDF 330 dpi), only those not yet shrunk
	docker run --rm --entrypoint sh -e NUR=$(NUR) -v "$(abspath ../scratchpad/urkunden):/u" -v "$(CURDIR):/s:ro" \
		dpokidov/imagemagick /s/bilder-klein.sh

# Crop, straighten and brighten phone photos (book pages, certificates): bilder.sh in the ImageMagick container.
# Processed are the photos not yet committed and those released with "ersetzen" in bilder.txt
# (we replace a committed photo only if it becomes clearly better). First `make bilder`, look at the pairs in
# ../build/bilder/paare, set what fails to "aus" in bilder.txt, then `make bilder-ersetzen`.
# `make bilder PNG=1` also keeps the lossless version (../build/bilder/png), for dewarp/glatt.sh.
# Folders under ../scratchpad/urkunden with phone photos: what the family brings (von-<who>) and photographed
# books (buch-<short title>). Others in ../config.mk.
BILDER_ORDNER ?= $(notdir $(wildcard ../scratchpad/urkunden/von-* ../scratchpad/urkunden/buch-*))
BILDER_LISTE := $(BUILD)/bilder/liste.txt
BILDER_DOCKER = docker run --rm -e PNG=$(PNG) -v $(abspath ../scratchpad/urkunden):/u$(1) -v $(CURDIR):/s:ro -v $(BUILD)/bilder:/b \
	--entrypoint sh dpokidov/imagemagick /s/bilder.sh

.PHONY: bilder-liste
bilder-liste:
	@mkdir -p $(BUILD)/bilder
	@{ git -C .. -c core.quotepath=false status --porcelain --untracked-files=all -- $(addprefix scratchpad/urkunden/,$(BILDER_ORDNER)) \
		| sed -n 's|^.. scratchpad/urkunden/\(.*\.jpe\{0,1\}g\)$$|\1|p'; \
	  awk '!/^#/ { for (i = 2; i <= NF; i++) { if ($$i ~ /^#/) break; if ($$i == "ersetzen") print $$1 } }' bilder.txt; } | sort -u > $(BILDER_LISTE)
	@echo "$$(grep -c . $(BILDER_LISTE)) photos in the list (not committed or released in bilder.txt)"

.PHONY: bilder
bilder: bilder-liste ## Crop, straighten and brighten phone photos: preview and before/after pairs to ../build/bilder, replaces nothing
	@$(call BILDER_DOCKER,:ro) /b/liste.txt

.PHONY: bilder-ersetzen
bilder-ersetzen: bilder-liste ## Copy the versions you looked at from ../build/bilder/neu over the photos (originals to ../build/bilder/original)
	@$(call BILDER_DOCKER,) ersetzen /b/liste.txt

# Suggestions of the family: changes in webtrees stay open there (wt_change, pending), and
# the import deletes them. So `suggestions` fetches them together with those archived by tree-import
# into ../scratchpad/vorschlaege/offen.md; erledigt.txt lists what is already incorporated.
PENDING_JSON := $(BUILD)/pending-aktuell.json
SUGG = VORSCHLAEGE=$(PENDING_JSON) ARCHIV='$(if $(THEME),$(abspath $(THEME))/backups/pending-*.json)' \
	ERLEDIGT=$(abspath ../scratchpad/vorschlaege/erledigt.txt) OFFEN=$(abspath ../scratchpad/vorschlaege/offen.md)

# Fetches the open suggestions from webtrees. Through an intermediate file, and an error stops it:
# an empty or half file would otherwise count as "0 open". Plain `make`, not $(MAKE), like TOOLS below: make -n
# runs every line with $(MAKE) for real, and this one writes the file.
.PHONY: pending-aktuell
pending-aktuell: need-app
	@mkdir -p $(BUILD)
	@make -s --no-print-directory -C $(THEME) pending > $(PENDING_JSON).tmp 2> $(PENDING_JSON).err \
		&& [ ! -s $(PENDING_JSON).err ] \
		|| { echo "ERROR: make pending of the app failed:" >&2; cat $(PENDING_JSON).err >&2; rm -f $(PENDING_JSON).tmp $(PENDING_JSON).err; exit 1; }
	@mv $(PENDING_JSON).tmp $(PENDING_JSON) && rm -f $(PENDING_JSON).err

.PHONY: suggestions
suggestions: pending-aktuell ## Write the family's open suggestions (webtrees plus archive, without the done ones) to scratchpad/vorschlaege/offen.md
	@$(TOOLS) suggestions $(SUGG)

.PHONY: suggestions-done
suggestions-done: ## Tick off incorporated suggestions: make suggestions-done IDS="12 13"
	@[ -n "$(IDS)" ] || { echo 'IDS missing: make suggestions-done IDS="12 13"' >&2; exit 1; }
	@for id in $(IDS); do case $$id in ''|*[!0-9]*) echo "not a change_id: $$id" >&2; exit 1;; esac; done
	@for id in $(IDS); do echo "$$id # incorporated $$(date +%d.%m.%Y)" >> ../scratchpad/vorschlaege/erledigt.txt; done
	@echo "marked as done: $(IDS)"

.PHONY: geschichten-check
geschichten-check: ## Check every story against the tree (GESCHICHTEN-PROMPT.md); stops on ERROR, staleness is only reported
	@$(TOOLS) geschichten-check \
		|| { echo "ERROR: stories do not fit the tree: fix them first (GESCHICHTEN-PROMPT.md, Correction), then make import" >&2; exit 1; }

.PHONY: quellen
quellen: ## Every person and every shown claim needs a SOUR; lists the gaps, stops if there are any
	@$(TOOLS) quellen \
		|| { echo "ERROR: sources are missing: enter them first (AGENTS.md), then make import" >&2; exit 1; }

.PHONY: import
import: need-app geschichten-check quellen media ## Build GEDCOM (with chains, stories, documents, coordinates), stories, place data and media and load them into the app; stops while suggestions of the family are open
	@echo "Loading into the app in $(abspath $(THEME)): its tree is replaced by ../stammbaum/familie.ged (after a backup of its data)."
	$(MAKE) -C $(THEME) backup
	@$(MAKE) --no-print-directory pending-aktuell
	@n=$$($(TOOLS) suggestions COUNT=1 $(SUGG)) || exit 1; \
	case $$n in ''|*[!0-9]*) echo "ERROR: number of open suggestions unreadable: '$$n'" >&2; exit 1;; esac; \
	if [ "$$n" != 0 ]; then \
		echo "ERROR: $$n open suggestions of the family (see scratchpad/vorschlaege/offen.md)." >&2; \
		echo "First make suggestions, incorporate them, make suggestions-done IDS=\"…\", then make import." >&2; \
		exit 1; \
	fi
	$(MAKE) -C ../tools webtrees-import IMPORT=$(BUILD)/familie-import.ged LANGUAGE=$(LANGUAGE)
	$(MAKE) -C ../tools geschichten GESCHICHTEN_OUT=$(BUILD)/geschichten LANGUAGE=$(LANGUAGE)
	$(MAKE) -C $(THEME) geschichten-check DIR=$(BUILD)/geschichten
	@# A stage of its own, so that a format error in the tasks shows up here and not only in the middle of
	@# tree-import (which checks once more and stops on errors).
	$(MAKE) -C $(THEME) aufgaben-check GED=$(BUILD)/familie-import.ged
	$(MAKE) -C ../tools webtrees-ortsdaten ORTSDATEN=$(BUILD)/places/familie-orte.geojson LANGUAGE=$(LANGUAGE)
	@# PENDING=done is safe here: whatever is newly added in webtrees between the check above and the import,
	@# tree-import first archives to $(THEME)/backups/pending-<time>.json, and the next
	@# `make suggestions` finds it there.
	$(MAKE) -C $(THEME) tree-import GED=$(BUILD)/familie-import.ged MEDIA=$(BUILD)/media PENDING=done
	$(MAKE) -C $(THEME) orte-import GEOJSON=$(BUILD)/places/familie-orte.geojson
	@# The app reads the stories (geschichten.json, texte/, bilder/) itself.
	$(MAKE) -C $(THEME) geschichten-import DIR=$(BUILD)/geschichten

# Research tasks for the family (1 _TODO at INDI/FAM, format: docs/operations.md of the app,
# section "Aufgaben"). Only builds the import file and checks it, loads nothing.
.PHONY: aufgaben
aufgaben: need-app ## Check research tasks: build the import file into ../build and run aufgaben-check of the app
	$(MAKE) -C ../tools webtrees-import IMPORT=$(BUILD)/familie-import.ged LANGUAGE=$(LANGUAGE)
	$(MAKE) -C $(THEME) aufgaben-check GED=$(BUILD)/familie-import.ged

##@ Stories

# Deliberately not $(MAKE): make -n really runs every line with $(MAKE), and some of these lines
# start a model run. This way make -n only shows the steps.
TOOLS = make -s --no-print-directory -C ../tools LANGUAGE=$(LANGUAGE)
# What the model reads for everything that depends on the language of the stories (GESCHICHTEN-PROMPT.md).
SPRACHE = the language pack tools/lang/$(LANGUAGE).md (read its section “For the writer” first)
LAUF = $(CURDIR)/lauf.sh
# The last lines of the check: how many stories, translations and lexicon entries, with how many findings.
SUMME = grep -E '^[0-9]+ (stories|translations|lexicon entries)'
# For the runs that go through every story: the files of translations are not theirs.
OHNE_UEBERSETZUNGEN = The files geschichten/<schluessel>.<code>.md (two dots in the name) are translations: do not read or change them. \
	A story whose words change makes its translations stale; make geschichten-check says so, and make uebersetzung brings them up.
STAND = $(shell git -C .. rev-parse --short HEAD 2>/dev/null)
# $(1) log folder
KOSTEN = cat "$(1)"/*.json 2>/dev/null | grep -o '"total_cost_usd":[0-9.]*' | cut -d: -f2 \
	| awk '{s+=$$1} END {printf "Cost: %.2f USD (logs: $(1))\n", s}'

# One story is written by one `claude -p` run (GESCHICHTEN-PROMPT.md, "Tasks"): Go first writes the
# material package (IDS: the people of the story; or MATERIAL=<finished folder>), the model exactly one file
# geschichten/<SCHLUESSEL>.md, then make geschichten-check checks it. If it reports errors, the same run
# gets the messages once for correction. KAPITEL: chapters of old books as material (harvest); AUFTRAG: what is to
# be told. The run may write only this one file (lauf.sh, mode dontAsk).
# File rules absolute (Edit(//<path>)): a relative rule (./…) applies against the working folder of the session, and
# every `cd` of the model in Bash moves that; afterwards the run rejected its own Write. An Edit rule also applies
# to Write; own Write(…) rules do not take effect.
GESCHICHTEN_ORDNER = $(abspath ../geschichten)
GESCHICHTE_MODELL ?= opus
G_LOG = $(BUILD)/geschichten-laeufe/$(SCHLUESSEL)
G_MAT = $(or $(MATERIAL),$(BUILD)/geschichten-material/$(SCHLUESSEL))
G_WERKZEUGE = Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/$(SCHLUESSEL).md)" "Bash(wc *)" "Bash(ls *)" \
	"Bash(make -s -C tools geschichten-check SCHLUESSEL=$(SCHLUESSEL))" $(G_NETZ)
# G_ART: the task from GESCHICHTEN-PROMPT.md; G_NETZ: tools for the web (only make zeitbild).
G_ART = New or harvest
G_NETZ =
G_AUFTRAG = Read GESCHICHTEN-PROMPT.md completely and carry out the task “$(G_ART)”. \
	SCHLUESSEL = $(SCHLUESSEL), MATERIAL = $(G_MAT), STAND = $(STAND), \
	KAPITEL = $(or $(KAPITEL),none), AUFTRAG = $(or $(AUFTRAG),see the existing file or the material package). \
	Write exactly one file, geschichten/$(SCHLUESSEL).md. The story text itself is written in the language of $(SPRACHE). \
	You give your report as the answer.
G_KORREKTUR = Correction according to GESCHICHTEN-PROMPT.md, task “Correction”. make geschichten-check reports for \
	geschichten/$(SCHLUESSEL).md: $$(cat "$(G_LOG)/check.txt") Fix every finding; write only this file.

.PHONY: geschichte
geschichte: ## Write one story (Opus, about 1-2 USD): make geschichte SCHLUESSEL=die-toepferei IDS="I2 I3" [AUFTRAG="…" KAPITEL="…" MATERIAL=<folder>]
	@[ -n "$(STAND)" ] || { echo 'ERROR: this research folder has no commit yet. Commit it first: a story names the commit it was checked against.' >&2; exit 1; }
	@[ -n "$(SCHLUESSEL)" ] && [ -n "$(IDS)$(MATERIAL)" ] || { echo 'ERROR: make geschichte SCHLUESSEL=<schluessel> IDS="I2 I3" [AUFTRAG="…"]' >&2; exit 1; }
	@mkdir -p "$(G_LOG)"
	@[ -n "$(MATERIAL)" ] || $(TOOLS) geschichte-material IDS="$(IDS)" OUT="$(G_MAT)" > "$(G_LOG)/material.txt"
	@LAUF_MODELL=$(GESCHICHTE_MODELL) $(LAUF) schreiben "$(G_LOG)" "$(G_AUFTRAG)" $(G_WERKZEUGE)
	@$(TOOLS) geschichten-check SCHLUESSEL=$(SCHLUESSEL) > "$(G_LOG)/check.txt" 2>&1 \
		|| { LAUF_MODELL=$(GESCHICHTE_MODELL) $(LAUF) korrektur "$(G_LOG)" --resume schreiben "$(G_KORREKTUR)" $(G_WERKZEUGE) \
			&& $(TOOLS) geschichten-check SCHLUESSEL=$(SCHLUESSEL) > "$(G_LOG)/check.txt" 2>&1; } \
		|| { cat "$(G_LOG)/check.txt" >&2; exit 1; }
	@cat "$(G_LOG)/check.txt"
	@$(call KOSTEN,$(G_LOG))

# A translation (GESCHICHTEN-PROMPT.md, “Translations”) is one run as well: the model reads the story and the language
# pack of the target language and writes exactly one file geschichten/<SCHLUESSEL>.<ZIEL>.md; make geschichten-check
# then holds it to its story (years, names, words of that language, pictures, paragraphs), and the run corrects once.
# With a file already there the same run brings it up to the story (the check reported it as STALE). ZIEL: the code
# of the language, as the app writes it (en, es, pt-BR); a region is checked with the pack of its language.
UEBERSETZUNG_MODELL ?= opus
U_PACK = $(firstword $(subst -, ,$(ZIEL)))
U_DATEI = geschichten/$(SCHLUESSEL).$(ZIEL).md
U_LOG = $(BUILD)/geschichten-laeufe/$(SCHLUESSEL).$(ZIEL)
U_STAND = $(shell $(TOOLS) uebersetzung-stand SCHLUESSEL=$(SCHLUESSEL) 2>/dev/null)
U_WERKZEUGE = Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/$(SCHLUESSEL).$(ZIEL).md)" "Bash(wc *)" "Bash(ls *)" \
	"Bash(make -s -C tools geschichten-check SCHLUESSEL=$(SCHLUESSEL))"
U_AUFTRAG = Read GESCHICHTEN-PROMPT.md completely and carry out the task “Translation”. \
	SCHLUESSEL = $(SCHLUESSEL), ZIEL = $(ZIEL), STAND = $(U_STAND). The story is geschichten/$(SCHLUESSEL).md; the language you \
	write in is that of the language pack tools/lang/$(U_PACK).md (read its section “For the writer” first). \
	Write exactly one file, $(U_DATEI). You give your report as the answer.
U_KORREKTUR = Correction according to GESCHICHTEN-PROMPT.md, task “Translation”. make geschichten-check reports for \
	$(U_DATEI): $$(grep -F "$(SCHLUESSEL).$(ZIEL).md" "$(U_LOG)/check.txt") Fix every finding; write only this file.
# (the check prints the findings of the story and of all its translations: only those of this file count here)
U_FEHLER = grep -F "$(SCHLUESSEL).$(ZIEL).md" "$(U_LOG)/check.txt" | grep -q '^ERROR'

.PHONY: uebersetzung
uebersetzung: ## Translate one story for relatives who read another language (one run, Opus): make uebersetzung SCHLUESSEL=die-toepferei ZIEL=en
	@[ -n "$(SCHLUESSEL)" ] && [ -n "$(ZIEL)" ] || { echo 'ERROR: make uebersetzung SCHLUESSEL=<schluessel> ZIEL=<code of the language: en, es, pt-BR>' >&2; exit 1; }
	@[ -f "../geschichten/$(SCHLUESSEL).md" ] || { echo 'ERROR: no story geschichten/$(SCHLUESSEL).md' >&2; exit 1; }
	@[ "$(ZIEL)" != "$(LANGUAGE)" ] || { echo 'ERROR: $(ZIEL) is the language the stories are written in (LANGUAGE in config.mk): a translation is in another one' >&2; exit 1; }
	@[ -f "../tools/lang/$(U_PACK).md" ] || { echo 'ERROR: no language pack tools/lang/$(U_PACK).md: the words of a translation are checked with the pack of its language (the framework, README.md, “Language”, says how to add one)' >&2; exit 1; }
	@mkdir -p "$(U_LOG)"
	@LAUF_MODELL=$(UEBERSETZUNG_MODELL) $(LAUF) uebersetzen "$(U_LOG)" "$(U_AUFTRAG)" $(U_WERKZEUGE)
	@[ -f "../$(U_DATEI)" ] || { echo 'ERROR: the run wrote no $(U_DATEI), see $(U_LOG)' >&2; exit 1; }
	@$(TOOLS) geschichten-check SCHLUESSEL=$(SCHLUESSEL) > "$(U_LOG)/check.txt" 2>&1 || true
	@if $(U_FEHLER); then \
		LAUF_MODELL=$(UEBERSETZUNG_MODELL) $(LAUF) korrektur "$(U_LOG)" --resume uebersetzen "$(U_KORREKTUR)" $(U_WERKZEUGE) \
			&& { $(TOOLS) geschichten-check SCHLUESSEL=$(SCHLUESSEL) > "$(U_LOG)/check.txt" 2>&1 || true; }; \
	fi
	@cat "$(U_LOG)/check.txt"
	@! $(U_FEHLER)
	@$(call KOSTEN,$(U_LOG))

# Add cross-references (GESCHICHTEN-PROMPT.md, REFERENCES TO OTHER STORIES): one run goes through all stories and links where
# a story already touches another, or inserts at most one short half sentence of reference. It may edit only
# geschichten/*.md; afterwards make geschichten-check must be without errors.
VERLINKEN_MODELL ?= sonnet
V_LOG = $(BUILD)/geschichten-laeufe/_verlinken
V_MAT = $(BUILD)/geschichten-material/_verlinken
V_AUFTRAG = Read GESCHICHTEN-PROMPT.md (RULES, especially REFERENCES TO OTHER STORIES, and “Format”) and \
	$(V_MAT)/geschichten.tsv (all stories: schluessel, titel, kurz, hauptpersonen). Then go through every file \
	geschichten/*.md. Where the text already touches another story (background story, aftermath, the same \
	person elsewhere), turn the fitting words into a link [words](G:<schluessel>); only where nothing \
	fits and the relation is close, insert at most one short half sentence of reference with a link. At most three links per \
	story, none to itself, none in quotations, letter blocks or picture lines; many stories need \
	none. Change nothing else in the text and nothing in the front matter. The story text itself is written in the language of $(SPRACHE). $(OHNE_UEBERSETZUNGEN) \
	Afterwards make -s -C tools geschichten-check: no ERROR. \
	Report as the answer: per story the links set.

.PHONY: geschichten-verlinken
geschichten-verlinken: ## Add cross-references between the stories (one run, Sonnet); then check
	@mkdir -p "$(V_LOG)"
	@$(TOOLS) geschichte-material IDS=I1 OUT="$(V_MAT)" > "$(V_LOG)/material.txt"
	@LAUF_MODELL=$(VERLINKEN_MODELL) $(LAUF) verlinken "$(V_LOG)" "$(V_AUFTRAG)" \
		Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/*.md)" "Bash(make -s -C tools geschichten-check)"
	@$(TOOLS) geschichten-check | $(SUMME)
	@$(call KOSTEN,$(V_LOG))

# Add pictures (GESCHICHTEN-PROMPT.md, Format: usually two to four, at most five): one run goes through all
# stories and puts fitting pictures of their people from bilder.tsv (material package over all people of the
# stories) at the place the text tells about, and adds bilder: in the front matter. Not at the same time as
# geschichten-verlinken (same files).
B_LOG = $(BUILD)/geschichten-laeufe/_bebildern
B_MAT = $(BUILD)/geschichten-material/_bebildern
B_IDS = $(shell grep -ho 'id: "@I[0-9]*@"' ../geschichten/*.md 2>/dev/null | grep -o 'I[0-9]*' | sort -u)
B_AUFTRAG = Read GESCHICHTEN-PROMPT.md (RULES and “Format”, especially the paragraphs on pictures) and $(B_MAT)/bilder.tsv \
	(datei, path under scratchpad/urkunden/, objekt, personen, art, erlaubt, titel, notiz). Then go through every file \
	geschichten/*.md: Which pictures in bilder.tsv belong to its people (column personen against personen in the \
	front matter) and show something the text tells about? Portraits and family photos first, then letters, drawings, \
	special documents; only rows with erlaubt = ja. Look at every picture (Read on scratchpad/urkunden/<path>) \
	before you set it. Set it as a paragraph of its own ![Caption in one sentence.](bilder/<datei>) at the place \
	the text is just telling about, and enter it in the front matter under bilder: with datei = the path and text = the same \
	caption in double quotes. Together with the existing ones usually two to four, at most five pictures per story; no \
	motif twice, no picture without a relation to the text; where nothing fits, it stays as it is. The caption says only \
	what is to be seen and what the tree carries: no new year, no new surname, no method. The captions are written in the language of $(SPRACHE). $(OHNE_UEBERSETZUNGEN) Change nothing \
	else in the text and the front matter. Afterwards make -s -C tools geschichten-check: no ERROR, no WARNING about \
	pictures. Report as the answer: per story the new pictures.

.PHONY: geschichten-bebildern
geschichten-bebildern: ## Add pictures to the stories (one run, Sonnet); then check
	@mkdir -p "$(B_LOG)"
	@$(TOOLS) geschichte-material IDS="$(B_IDS)" OUT="$(B_MAT)" > "$(B_LOG)/material.txt"
	@LAUF_MODELL=$(VERLINKEN_MODELL) $(LAUF) bebildern "$(B_LOG)" "$(B_AUFTRAG)" \
		Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/*.md)" "Bash(make -s -C tools geschichten-check)"
	@$(TOOLS) geschichten-check | $(SUMME)
	@$(call KOSTEN,$(B_LOG))


# A time picture (GESCHICHTEN-PROMPT.md, “Time picture”) is a story with art: zeit: the same run as make geschichte,
# with the task “Time picture” and WebSearch/WebFetch for the general history. IDS: the family members it
# concerned (for the one sentence about them).
.PHONY: zeitbild
zeitbild: G_ART = Time picture
zeitbild: G_NETZ = WebSearch WebFetch
zeitbild: geschichte ## Write a time picture (Opus, with web for general history): make zeitbild SCHLUESSEL=kaiserreich IDS="I2" AUFTRAG="…"

# Cross-references to the time pictures (GESCHICHTEN-PROMPT.md, “Time picture”, last paragraph): one run goes through the stories;
# where a half sentence already fits a time picture, it becomes the link, otherwise the time picture goes under verwandt.
Z_LOG = $(BUILD)/geschichten-laeufe/_zeitbilder-verlinken
Z_AUFTRAG = Read GESCHICHTEN-PROMPT.md (RULES, REFERENCES TO OTHER STORIES, “Format” and “Time picture”) and \
	epochen.tsv. The time pictures are the files geschichten/*.md with art: zeit; read their front matter (titel, epochen, \
	zeit, orte) and their text. Then go through every other file geschichten/*.md: Which time pictures explain the \
	world it is set in (a common epoch and the same situation: the same camp, the same trade, the same city, \
	the same region)? For each such time picture: where a half sentence of the text already speaks of it, turn the \
	fitting words into a link [words](G:<schluessel>), at most one per time picture and never in quotations, \
	letter blocks or picture lines; write no new sentences and no new words. Otherwise put the key under \
	verwandt in the front matter (create it if it is missing: verwandt: [<schluessel>]). At most three links per story \
	in total (existing ones count). Change nothing else. $(OHNE_UEBERSETZUNGEN) Afterwards make -s -C tools geschichten-check: no ERROR. \
	Report as the answer: per story the time pictures as link or under verwandt.

.PHONY: zeitbilder-verlinken
zeitbilder-verlinken: ## Stories point to their time pictures: link where a half sentence fits, otherwise verwandt (one run, Sonnet)
	@mkdir -p "$(Z_LOG)"
	@LAUF_MODELL=$(VERLINKEN_MODELL) $(LAUF) verlinken "$(Z_LOG)" "$(Z_AUFTRAG)" \
		Read Grep Glob "Edit(/$(GESCHICHTEN_ORDNER)/*.md)" "Bash(make -s -C tools geschichten-check)"
	@$(TOOLS) geschichten-check | $(SUMME)
	@$(call KOSTEN,$(Z_LOG))

# Lexicon (GESCHICHTEN-PROMPT.md, “Lexicon”): one run writes, for a group of terms, one file each
# lexikon/<schluessel>.md, with WebSearch/WebFetch for the general sources. It may write only lexikon/*.md.
LEXIKON_ORDNER = $(abspath ../lexikon)
LEXIKON_MODELL ?= sonnet
ifndef LAUF_NAME
LAUF_NAME := $(shell date +%Y%m%d-%H%M%S)
endif
L_LOG = $(BUILD)/geschichten-laeufe/_lexikon/$(LAUF_NAME)
L_AUFTRAG = Read GESCHICHTEN-PROMPT.md completely and carry out the task “Lexicon”. BEGRIFFE = $(BEGRIFFE). \
	Do not change existing entries in lexikon/ and do not create a term twice. The entry text itself is written in the language of $(SPRACHE). \
	You give your report as the answer.

.PHONY: lexikon
lexikon: ## Write lexicon entries (Sonnet, with web): make lexikon BEGRIFFE="Hufner, Zunft, Seiler"
	@[ -n "$(BEGRIFFE)" ] || { echo 'ERROR: make lexikon BEGRIFFE="Hufner, Zunft"' >&2; exit 1; }
	@mkdir -p "$(L_LOG)" "$(LEXIKON_ORDNER)"
	@LAUF_MODELL=$(LEXIKON_MODELL) $(LAUF) lexikon "$(L_LOG)" "$(L_AUFTRAG)" \
		Read Grep Glob WebSearch WebFetch "Edit(/$(LEXIKON_ORDNER)/*.md)" "Bash(make -s -C tools geschichten-check)"
	@$(TOOLS) geschichten-check | $(SUMME)
	@$(call KOSTEN,$(L_LOG))
