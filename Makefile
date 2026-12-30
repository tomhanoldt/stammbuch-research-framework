#!make
SHELL := /bin/bash

# The framework itself holds no family. `make new` copies it into a research folder for one family;
# `make example` does the same for an invented family and runs every check on it.

# What the framework owns in a research folder: copied by `new`, refreshed by `update`.
# Everything else there (template/) belongs to the family and is copied once.
OWNED := knowledge tools server nara-scrape
# Files of those folders that were renamed: an update leaves no copy under the old name behind.
GONE := server/lauf.sh server/bilder.sh server/bilder-klein.sh server/dewarp/glatt.sh

# One way of copying the owned folders, for `new` and `update`. knowledge/NOTES.md is where a research folder
# collects what it learnt; server/bilder*.txt are its photo lists; the built programs (tools/tools,
# nara-scrape/nara-scrape, nara-scrape/out/) stay behind.
COPY_OWNED = for d in $(OWNED); do mkdir -p "$(DEST)/$$d" && rsync -a --exclude=/NOTES.md --exclude=/pictures.txt --exclude=/pictures-small.txt --exclude=/bilder.txt --exclude=/bilder-klein.txt --exclude=/tools --exclude=/nara-scrape --exclude=/out "$$d/" "$(DEST)/$$d/" || exit 1; done

STAMP   := $(shell date +%Y%m%d-%H%M%S)
EXAMPLE ?= $(CURDIR)/build/example-$(STAMP)
STORY   := stories/die-schmiede-von-lindenau.md
# The names of a research folder's files and folders, today's and the ones from before 28 December 2026.
include tools/names.mk

YELLOW := $(shell tput -Txterm setaf 3)
GREEN  := $(shell tput -Txterm setaf 2)
RESET  := $(shell tput -Txterm sgr0)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "\n$(YELLOW)Usage:$(RESET) make $(GREEN)<target>$(RESET)\n\n"} \
		/^[a-zA-Z0-9_-]+:.*?##/ {printf "  $(GREEN)%-8s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""

# LANGUAGE=<code> on the command line: the language the family's stories are written in, a language pack of
# the tools (tools/lang/<code>.md). Never taken from the environment: there LANGUAGE belongs to gettext.
NEW_LANGUAGE := $(if $(findstring command line,$(origin LANGUAGE)),$(LANGUAGE))

.PHONY: new
new: ## Start the research folder of a family: make new DEST=../muster/research [LANGUAGE=en]
	@case "$(DEST)" in '~'*) echo 'ERROR: DEST starts with ~ and the shell did not expand it: write $$HOME/… or an absolute path' >&2; exit 1;; esac
	@[ -n "$(DEST)" ] || { echo 'ERROR: DEST is missing: make new DEST=<folder that does not exist yet>' >&2; exit 1; }
	@[ ! -e "$(DEST)" ] || { echo "ERROR: $(DEST) exists. To refresh the tools and the knowledge of a research folder: make update DEST=$(DEST)" >&2; exit 1; }
	@[ -z "$(NEW_LANGUAGE)" ] || [ -f "tools/lang/$(NEW_LANGUAGE).md" ] \
		|| { echo "ERROR: no language pack tools/lang/$(NEW_LANGUAGE).md; there are: $(basename $(notdir $(wildcard tools/lang/*.md)))" >&2; exit 1; }
	@mkdir -p "$(DEST)"
	@$(COPY_OWNED)
	@cp -R template/. "$(DEST)/"
	@[ -z "$(NEW_LANGUAGE)" ] || { sed 's/^# LANGUAGE := de$$/LANGUAGE := $(NEW_LANGUAGE)/' template/config.mk > "$(DEST)/config.mk"; }
	@git -C "$(DEST)" init -q -b main
	@echo "Research folder created: $(DEST)"
	@echo "Next, in this order:"
	@echo "  1. Commit the empty folder once (a story names the commit it was checked against). If you keep a private and a work"
	@echo "     identity apart, check git -C \"$(DEST)\" config user.email first, then:"
	@echo "       git -C \"$(DEST)\" add -A && git -C \"$(DEST)\" commit -m \"Empty research folder\""
	@echo "  2. make app DEST=\"$(DEST)\" PORT=<a free port>"
	@echo "Then START.md, step 3 (the app) and step 4 (the first session with the questionnaire)."

# The app is a repository of its own. Every family gets its own clone beside its research folder, with its own
# data, its own port and its own project name: the app's compose file carries one fixed project name, and two
# clones under one name would take over each other's container.
APP_REPO ?= https://github.com/tomhanoldt/webtrees-theme-stammbuch.git
APP_DIR   = $(abspath $(DEST)/..)/webtrees-theme-stammbuch
APP_NAME  = $(shell printf '%s' "$(or $(NAME),$(notdir $(abspath $(DEST)/..)))" | tr '[:upper:]' '[:lower:]' | tr -c 'a-z0-9-' '-')

.PHONY: app
app: ## Clone the app beside a research folder and wire the two: make app DEST=../muster/research PORT=8090 [NAME=muster]
	@case "$(DEST)" in '~'*) echo 'ERROR: DEST starts with ~ and the shell did not expand it: write $$HOME/… or an absolute path' >&2; exit 1;; esac
	@[ -f "$(DEST)/tree/family.ged" ] || [ -f "$(DEST)/stammbaum/familie.ged" ] || { echo 'ERROR: DEST is no research folder (no tree/family.ged): make app DEST=<research folder> PORT=<free port>' >&2; exit 1; }
	@case "$(PORT)" in ''|*[!0-9]*) echo 'ERROR: PORT is missing: a free port on this machine for this family'"'"'s webtrees, e.g. PORT=8090' >&2; exit 1;; esac
	@[ ! -e "$(APP_DIR)" ] || { echo "ERROR: $(APP_DIR) exists already." >&2; exit 1; }
	@! grep -q '^THEME' "$(DEST)/config.mk" || { echo "ERROR: $(DEST)/config.mk names an app already (THEME)." >&2; exit 1; }
	@! docker ps --format '{{.Ports}}' 2>/dev/null | grep -q ":$(PORT)->" || { echo "ERROR: port $(PORT) is taken by a running container." >&2; exit 1; }
	@! docker compose ls -a --format json 2>/dev/null | grep -q '"Name":"stammbuch-$(APP_NAME)"' || { echo "ERROR: a compose project stammbuch-$(APP_NAME) exists already; give another NAME=." >&2; exit 1; }
	@git clone -q "$(APP_REPO)" "$(APP_DIR)"
	@# The password stays empty on purpose: the app refuses to start until a person has set one.
	@sed -e 's/^WEBTREES_PORT=.*/WEBTREES_PORT=$(PORT)/' -e 's/^WT_PASS=.*/WT_PASS=/' "$(APP_DIR)/.env.example" > "$(APP_DIR)/.env"
	@printf '\n# This clone is the server of one family: a project name of its own keeps it apart from other clones.\nCOMPOSE_PROJECT_NAME=stammbuch-%s\n' "$(APP_NAME)" >> "$(APP_DIR)/.env"
	@mkdir -p "$(APP_DIR)/data"
	@printf '\n# The app of this family (written by make app of the framework).\nTHEME := ../../webtrees-theme-stammbuch\n' >> "$(DEST)/config.mk"
	@echo "The app is in $(APP_DIR) (project stammbuch-$(APP_NAME), port $(PORT)); $(DEST)/config.mk names it."
	@echo "Now you, not an agent: set WT_PASS (and WT_USER, WT_NAME, WT_EMAIL) in $(APP_DIR)/.env."
	@echo "Then, in $(APP_DIR): make up && make configure   (START.md, step 3)"

.PHONY: update
update: ## Refresh the knowledge and the tools of a research folder; the family's files stay: make update DEST=../muster/research
	@case "$(DEST)" in '~'*) echo 'ERROR: DEST starts with ~ and the shell did not expand it: write $$HOME/… or an absolute path' >&2; exit 1;; esac
	@[ -f "$(DEST)/tree/family.ged" ] || [ -f "$(DEST)/stammbaum/familie.ged" ] || { echo 'ERROR: DEST is no research folder (no tree/family.ged): make update DEST=<research folder>' >&2; exit 1; }
	@[ -z "$$(git -C "$(DEST)" status --porcelain -- $(OWNED) 2>/dev/null)" ] \
		|| { echo "ERROR: $(DEST) has uncommitted changes in $(OWNED). Commit or revert them first, so that the update shows as one diff." >&2; exit 1; }
	@$(COPY_OWNED)
	@cd "$(DEST)" && rm -f $(GONE)
	@echo "Updated $(OWNED) in $(DEST). Look at the diff there (git diff), run its checks, then commit."

.PHONY: test
test: ## Run the tests of the tools (Go: format, vet, tests), of the picture scripts and of the transcription (in Docker)
	$(MAKE) -C tools check
	@$(MAKE) --no-print-directory -C server pictures-test
	@$(MAKE) --no-print-directory -C server transcribe-test
	@cd nara-scrape && { test -z "$$(gofmt -l .)" || { echo "not gofmt-clean:"; gofmt -l .; exit 1; }; } && go vet ./... && go test ./...

.PHONY: example-old
example-old: ## The same on a folder that still has the German names of before 28 December 2026: the tools read it as it is
	@$(MAKE) --no-print-directory example OLD_NAMES=1 EXAMPLE="$(EXAMPLE)-old-names"

.PHONY: example
example: ## Build an invented family in build/ and run every check and the import files on it (nothing is sent to an app)
	@$(MAKE) --no-print-directory new DEST="$(EXAMPLE)" > /dev/null
	@cp -R example/. "$(EXAMPLE)/"
	@# OLD_NAMES=1 (make example-old): every file and folder gets the name it had before 28 December 2026. The list
	@# names a folder before what lies in it, so a file is looked for where its folder has just been moved to.
	@[ -z "$(OLD_NAMES)" ] || { cd "$(EXAMPLE)" && for pair in $(foreach n,$(FAMILY_NAMES),'$(n)'); do now=$${pair%%|*}; old=$${pair##*|}; \
		at="$$now"; [ -e "$$at" ] || at="$$(dirname "$$old")/$$(basename "$$now")"; \
		[ ! -e "$$at" ] || [ "$$at" = "$$old" ] || mv "$$at" "$$old" || exit 1; done; }
	@# a story is checked against the tree as it stood at the commit named in its head (stand.ged)
	@git -C "$(EXAMPLE)" add -A && git -C "$(EXAMPLE)" -c user.name=example -c user.email=example@example.invalid commit -q -m "The invented example family"
	@sed "s/ged: STAND/ged: $$(git -C "$(EXAMPLE)" rev-parse --short HEAD)/" "example/$(STORY)" > "$(EXAMPLE)/$(if $(OLD_NAMES),geschichten,stories)/$(notdir $(STORY))"
	@# the tools' own tests where a family runs them: in the copy, without the framework's folders beside it
	$(MAKE) -C "$(EXAMPLE)/tools" check
	$(MAKE) -C "$(EXAMPLE)/tools" sources
	$(MAKE) -C "$(EXAMPLE)/tools" stories-check
	$(MAKE) -C "$(EXAMPLE)/tools" import-file
	$(MAKE) -C "$(EXAMPLE)/tools" stories
	$(MAKE) -C "$(EXAMPLE)/tools" places-file
	$(MAKE) -C "$(EXAMPLE)/server" media
	@# a rewrite's material is made for the story's own people (I1 to I5 here), whatever IDS names
	@$(MAKE) -n -C "$(EXAMPLE)/server" story KEY=$(basename $(notdir $(STORY))) IDS=I9 | grep -q 'story-material IDS="I1 I2 I3 I4 I5 I9"' \
		|| { echo "ERROR: the material of a rewrite does not hold the story's own people" >&2; exit 1; }
	@# the same packages without a model, for a session that writes the stories itself: one per story, of its own people
	$(MAKE) -C "$(EXAMPLE)/tools" story-materials
	@for id in I1 I2 I3 I4 I5; do [ -f "$(EXAMPLE)/build/geschichten-material/$(basename $(notdir $(STORY)))/personen/$$id.md" ] \
		|| { echo "ERROR: make story-materials: the package of the story lacks its person $$id" >&2; exit 1; }; done
	@$(MAKE) -s -C "$(EXAMPLE)/tools" story-materials KEY=a-story-to-come IDS="@I4@,I5" | grep -q '^1 material packages' \
		&& [ -f "$(EXAMPLE)/build/geschichten-material/a-story-to-come/personen/I5.md" ] \
		|| { echo "ERROR: make story-materials KEY=… IDS=…: no package for a story that is not there yet" >&2; exit 1; }
	@! $(MAKE) -s -C "$(EXAMPLE)/tools" story-materials KEY=a-story-to-come 2>/dev/null \
		|| { echo "ERROR: make story-materials for a story that is not there and without IDS must fail" >&2; exit 1; }
	$(MAKE) -C "$(EXAMPLE)/tools" booklet-page ROOT=I4
	$(MAKE) -C "$(EXAMPLE)/tools" poster-page ROOT=I4
	@echo ""
	@echo "The example is in $(EXAMPLE)"
	@echo "What an app would get is in its build/ folder: familie-import.ged, geschichten/, places/, media/;"
	@echo "the pages of the booklet and the poster of the ancestors of @I4@ are built in build/export/work/ (the PDFs: make booklet, make poster)."
