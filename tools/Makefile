#!make
SHELL := /bin/bash

# The tool of the family research: checks the stories and the lexicon against the tree, checks that
# everything shown has a source, builds the material package for a story, writes the import files
# for the app and the family's open suggestions.
# What depends on the language of the stories is in the language packs, lang/<code>.md. They are compiled
# into the tool (go:embed in lang.go) and `go run .` rebuilds it when a pack changed: editing a pack needs
# no extra step.
GED  ?= ../stammbaum/familie.ged

# LANGUAGE: the language the stories are written in, the code of a pack in lang/ (de, en, es). The research
# folder sets it in ../config.mk. Never taken from the environment: there LANGUAGE belongs to gettext.
-include ../config.mk
ifeq ($(origin LANGUAGE),environment)
LANGUAGE := de
endif
LANGUAGE ?= de
TOOL = go run . -lang "$(LANGUAGE)"

# webtrees import: GEDCOM plus evidence chains, research documents and coordinates.
IMPORT    ?= ../build/familie-import.ged
KETTEN    ?= ../BEWEISKETTEN.md
ORTE      ?= ../orte.geojson
DOKUMENTE ?= ../METHODIK.md,../ZEITBILDER.md,../WIDERSPRUECHE.md

# Stories (GESCHICHTEN-PROMPT.md): geschichten/<schluessel>.md, checked against the tree. PROMPT holds the
# family's own word lists; they add to those of the language pack.
GESCHICHTEN     ?= ../geschichten
GESCHICHTEN_OUT ?= ../build/geschichten
PROMPT          ?= ../GESCHICHTEN-PROMPT.md
ZEITBILDER      ?= ../ZEITBILDER.md
EPOCHEN         ?= ../epochen.tsv
LEXIKON         ?= ../lexikon
STORY_FLAGS = -ged "$(GED)" -geschichten-dir "$(GESCHICHTEN)" -ketten "$(KETTEN)" -orte "$(ORTE)" -prompt "$(PROMPT)" -zeitbilder "$(ZEITBILDER)" -epochen "$(EPOCHEN)" -lexikon "$(LEXIKON)"

# webtrees place data: one point per level of every PLAC, for Administration → Geographic data.
ORTSDATEN ?= ../build/places/familie-orte.geojson

# The ancestors of one person for relatives without an account in the app, as PDF: a booklet (A4) and a poster
# (every generation on one large page), ../build/export/<root>-vorfahren.pdf and <root>-stammbaum.pdf. The tool
# writes each as a page of HTML with its pictures, made smaller, into ../build/export/work/; Chromium in the
# Playwright image prints that page. The page is only the step before the PDF, nothing to hand out.
URKUNDEN    ?= ../scratchpad/urkunden
EXPORT      ?= ../build/export
WORK         = $(EXPORT)/work
AHNEN_HTML   = $(WORK)/$(ROOT)-vorfahren.html
AHNEN_PDF    = $(EXPORT)/$(ROOT)-vorfahren.pdf
POSTER_HTML  = $(WORK)/$(ROOT)-stammbaum.html
POSTER_PDF   = $(EXPORT)/$(ROOT)-stammbaum.pdf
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

# Suggestions of the family (webtrees, open changes) -> offen.md.
VORSCHLAEGE ?= ../build/pending-aktuell.json
# ARCHIV: the pending files this family's app archived (its backups/pending-*.json). No default: server/Makefile
# passes the app named in ../config.mk, so that another family's suggestions are never read by accident.
ARCHIV      ?=
ERLEDIGT    ?= ../scratchpad/vorschlaege/erledigt.txt
OFFEN       ?= ../scratchpad/vorschlaege/offen.md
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

.PHONY: personen
personen: ## List everyone in the GEDCOM with their id
	@$(TOOL) -ged "$(GED)" -list

.PHONY: geschichte-material
geschichte-material: ## Material package of a story run: make geschichte-material IDS="I2 I3" OUT=<folder>
	@test -n "$(IDS)" -a -n "$(OUT)" || { echo "IDS and OUT missing: make geschichte-material IDS=\"I2 I3\" OUT=<folder>"; exit 1; }
	@$(TOOL) -ged "$(GED)" -material "$(IDS)" -out "$(OUT)" -orte "$(ORTE)" -geschichten-dir "$(GESCHICHTEN)"

# The two pages before the print, without help texts: nobody asks for them, and `make example` of the framework
# builds them to check the tool without the Playwright image.
.PHONY: ahnen-page
ahnen-page:
	@test -n "$(ROOT)" || { echo "ROOT missing: make ahnen ROOT=I1" >&2; exit 1; }
	@$(TOOL) $(STORY_FLAGS) -urkunden "$(URKUNDEN)" -ahnen "$(ROOT)" -out "$(AHNEN_HTML)"

.PHONY: ahnen-poster-page
ahnen-poster-page:
	@test -n "$(ROOT)" || { echo "ROOT missing: make ahnen-poster ROOT=I1" >&2; exit 1; }
	@$(TOOL) -ged "$(GED)" -epochen "$(EPOCHEN)" -urkunden "$(URKUNDEN)" -ahnen-poster "$(ROOT)" -out "$(POSTER_HTML)"

.PHONY: ahnen
ahnen: ahnen-page ## Booklet of ROOT's ancestors as PDF (A4), for relatives without the app: what is known, the tree at a glance, their stories, dictionary, register, questions: make ahnen ROOT=I1
	@$(PRINT) "/work/$(notdir $(AHNEN_HTML))" "/pdf/$(notdir $(AHNEN_PDF))"
	@echo "$(AHNEN_PDF) written"

.PHONY: ahnen-poster
ahnen-poster: ahnen-poster-page ## Poster of ROOT's ancestors as PDF, every generation on one large page, for a print shop: make ahnen-poster ROOT=I1
	@$(PRINT) "/work/$(notdir $(POSTER_HTML))" "/pdf/$(notdir $(POSTER_PDF))"
	@echo "$(POSTER_PDF) written"

.PHONY: webtrees-import
webtrees-import: ## Write the webtrees import file: GEDCOM plus chains, stories (checked), documents and coordinates
	$(TOOL) $(STORY_FLAGS) -webtrees "$(IMPORT)" -dokumente "$(DOKUMENTE)"

.PHONY: webtrees-ortsdaten
webtrees-ortsdaten: ## Write webtrees geographic data (GeoJSON): a point for every level of every PLAC
	$(TOOL) -ged "$(GED)" -orte "$(ORTE)" -ortsdaten "$(ORTSDATEN)"

.PHONY: geschichten-check
geschichten-check: ## Check every story against the tree (anchors, years, names, words, length, basis, pictures, staleness), its translations against it, and the lexicon; SCHLUESSEL=x only one story and its translations
	@$(TOOL) $(STORY_FLAGS) -geschichten-check $(if $(SCHLUESSEL),-schluessel "$(SCHLUESSEL)",)

.PHONY: geschichten
geschichten: ## Check the stories and the lexicon, write them for webtrees to GESCHICHTEN_OUT (geschichten.json, epochen.json, lexikon.json, texte/ with the finished translations, bilder/; the texts link the words of the lexicon)
	@$(TOOL) $(STORY_FLAGS) -geschichten-out "$(GESCHICHTEN_OUT)"

# After a rebase the commits have new hashes, and stand.ged of the stories names one that is no longer on the
# branch (the check reports "the state cannot be read"). If the tree and the chains are the same at the new commit,
# this switches the stories to it; otherwise it stops, and the stories are read against the change.
.PHONY: stand-umstellen
stand-umstellen: ## After a rebase: switch stand.ged of the stories from ALT to NEU, only if the tree is the same at both: make stand-umstellen ALT=<hash> NEU=<hash>
	@test -n "$(ALT)" -a -n "$(NEU)" || { echo 'ALT and NEU missing: make stand-umstellen ALT=<old commit> NEU=<new commit>' >&2; exit 1; }
	@$(TOOL) -geschichten-dir "$(GESCHICHTEN)" -stand-alt "$(ALT)" -stand-neu "$(NEU)"

# A translation (geschichten/<schluessel>.<code>.md) names the state of the story's words it was made from; the check
# says when the story moved on. This prints the state of a story as it is now.
.PHONY: uebersetzung-stand
uebersetzung-stand: ## The state of a story's words, for stand.original of a translation: make uebersetzung-stand SCHLUESSEL=die-muehle
	@test -n "$(SCHLUESSEL)" || { echo 'SCHLUESSEL missing: make uebersetzung-stand SCHLUESSEL=<schluessel>' >&2; exit 1; }
	@$(TOOL) -geschichten-dir "$(GESCHICHTEN)" -uebersetzung-stand "$(SCHLUESSEL)"

.PHONY: suggestions
suggestions: ## Write the family's open suggestions to OFFEN (COUNT=1 prints only the number)
	@$(TOOL) -vorschlaege "$(VORSCHLAEGE)" -archiv "$(ARCHIV)" -erledigt "$(ERLEDIGT)" -offen "$(OFFEN)" $(if $(COUNT),-count,)

.PHONY: quellen
quellen: ## Every person and every shown claim needs a SOUR: list the gaps, exit 1 if there are any (WARN=1 only reports)
	@$(TOOL) -quellen "$(GED)" $(if $(WARN),-warn,)

.PHONY: test
test: ## Run the tests
	go test ./...

.PHONY: check
check: ## Everything before a commit: format, vet, test
	@test -z "$$(gofmt -l .)" || { echo "not gofmt-clean:"; gofmt -l .; exit 1; }
	go vet ./...
	go test ./...
