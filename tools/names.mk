# The names of the files and folders of a research folder, as "name|the name it had until 28 December 2026".
# They were German and are English now, so that a family that reads no German can find its way. A folder
# that still has the old names keeps working: the Makefiles ask $(call family,<name>) for the path a file
# has in this folder, and the tool reads this list too (names.go: the tree as an earlier commit had it, the
# narrative files by their name, `make names`). A folder comes before what lies in it.
#
# What is made by the tools (build/) and what the app is handed keep their names: they are a format between
# programs, not something a family opens.
FAMILY_NAMES := \
	tree|stammbaum \
	tree/family.ged|stammbaum/familie.ged \
	stories|geschichten \
	lexicon|lexikon \
	local|lokal \
	scratchpad/facsimiles|scratchpad/urkunden \
	scratchpad/reports|scratchpad/recherche \
	scratchpad/suggestions|scratchpad/vorschlaege \
	scratchpad/suggestions/open.md|scratchpad/vorschlaege/offen.md \
	scratchpad/suggestions/done.txt|scratchpad/vorschlaege/erledigt.txt \
	server/pictures.txt|server/bilder.txt \
	server/pictures-small.txt|server/bilder-klein.txt \
	PROOF-CHAINS.md|BEWEISKETTEN.md \
	RAW-MATERIAL.md|STOFF.md \
	CONTRADICTIONS.md|WIDERSPRUECHE.md \
	TIME-PICTURES.md|ZEITBILDER.md \
	METHODS.md|METHODIK.md \
	SEARCH-MATRIX.md|PRUEFMATRIX.md \
	PLACES.md|ORTE.md \
	STORY-PROMPT.md|GESCHICHTEN-PROMPT.md \
	places.geojson|orte.geojson \
	epochs.tsv|epochen.tsv

# Where the research folder is, seen from the Makefile that asks (tools/ and server/ lie in it).
FAMILY_ROOT ?= ..

# $(call family,<name>): the path of a file or folder of this research folder, in the spelling the folder has.
# The name itself where it lies; the name it had where only that lies. Where neither lies yet (a file a tool
# writes), the old name if the folder it belongs in has only its old name, so that nothing is written beside
# the folder.
family_old = $(word 2,$(subst |, ,$(filter $(1)|%,$(FAMILY_NAMES))))
family_has = $(wildcard $(FAMILY_ROOT)/$(1))
family = $(FAMILY_ROOT)/$(strip $(if $(call family_has,$(1)),$(1),\
	$(if $(call family_old,$(1)),\
		$(if $(call family_has,$(call family_old,$(1))),$(call family_old,$(1)),\
			$(if $(call family_has,$(patsubst %/,%,$(dir $(1)))),$(1),\
				$(if $(call family_has,$(patsubst %/,%,$(dir $(call family_old,$(1))))),$(call family_old,$(1)),$(1)))),\
		$(1))))
