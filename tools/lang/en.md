# Language pack: English (en)

First version, not yet used on real stories: have a native speaker read it before a family relies on it.

Everything in the tools that depends on the language the stories are written in. The story check, the material
package of a story, the suggestions file, the notes in the import file and the booklet and the poster of the
ancestors read this file; the model that writes a story reads the section "For the writer". The German pack
(`de.md`) is the reference: this pack has the same sections and the same keys (a test holds them against each
other).

How to read it: a list is `- entry` lines, and a `*` at the end of a word means "also with an ending"
(`database*` finds database and databases). A text is a `- key: text` line; `{name}` is filled in by the tool,
`\n` is a line break. The keys and the section headings are the same in every language: translate only what
follows the colon. What is data format and never shown to the family stays as it is in every language: file names, the keys and
values of a story's head, identifiers (`REFN WIDERLEGT`, `REFN K7`, `STAT DISPROVEN`). The words of the format
that the family does see are in "Format words" at the end of this pack.

## For the writer

This section is for the model that writes a story; the tool does not read it. `STORY-PROMPT.md` has the
rules, this section says how they sound in English.

- **Nobody is addressed.** A story is told in the third person, with names: "Anna", "Karl". Never "you", "your",
  "we", "our", and never a kinship word from a reader's point of view ("great-grandfather",
  "great-great-grandmother"). Kinship among the people of the story is fine ("his daughter Anna"). A letter may say
  "you": quotations stand in “…” or as a block `> …`, and the check leaves them alone. The check does not look for
  "us", because it reads "the US" the same way: watch it yourself.
- **The narrator's voice** may interpret, recognisably: "This is how a house becomes a home: stone by stone, in
  one summer."
- **Uncertain things sound uncertain:** "probably", "it seems", "much suggests that". In a time picture, what the
  sources do not say for certain: "mostly", "often", "presumably". In a lexicon entry, differences by region: "in
  some regions it was called …".
- **A gap is said plainly, once,** in the words of the situation: "Why he gave up the workshop, no paper says."
  Never as the state of the search ("not found yet").
- **Memory is marked** in every paragraph of a remembered story that has no documented year, with one of the
  narrative words below: "His daughter tells", "as Anna remembers it", "in the family it is said".
- **Material of other stories** only in a half sentence: "Her father had once been a carter and then a smith."
- **Quotation marks:** double, “…” or "…". The check knows no single marks as quotation marks, because ’ is also
  the apostrophe: use them only inside a quotation.
- **Dates:** day, month in words, year: "On 3 May 1902", "in the summer of 1893". No "03/05/1902" in the text.
- **Words of the lexicon** are found in the stories as written and with the endings -s -es -'s -s' (cottager,
  cottagers, the cottager's); any other form goes into `varianten` of the entry (a plural in -ies, an irregular
  plural).

## Forbidden words

Research words a story must not use, and kinship words from a reader's point of view. The check reports them
outside quotations, regardless of case. A family adds its own in `STORY-PROMPT.md`, "Forbidden words".

- text recognition
- OCR
- index
- indexes
- indices
- indexed
- scan
- scans
- scanned
- authority file*
- shelfmark*
- call number*
- proof chain*
- chain of evidence
- research*
- source citation*
- database*
- transcript*
- transcrib*
- we found
- we know this
- in the original
- misread*
- is recorded nowhere
- not yet found
- not found
- great-grand*
- great grand*
- great-great-*

## Narrative words

A paragraph of a remembered story without a documented year needs one of these. A family adds its own in
`STORY-PROMPT.md`, "Narrative words".

- tell*
- told
- remember*
- recall*
- recollect*
- memory
- memories
- in the family
- it is said
- was said
- the story goes
- according to
- reported
- heard
- says
- said
- knew

## Forms of address

Words that address the reader or speak as the family. The check reports them outside quotations, as whole words.
"us" is left out on purpose: the check ignores case and would report "the US".

- you
- your
- yours
- yourself
- yourselves
- we
- our
- ours
- ourselves

## Private words

Dramatic and private matters of a person. A story that has someone alive at its centre or beside it (`rolle: haupt`
or `neben`) does not tell them: the check reports these words there as an error, in the text, in a quotation and in
`kurz`, regardless of case (`STORY-PROMPT.md`, THE LIVING). The list is a net, not the rule: what is not on it is
out all the same.

- divorce*
- custody
- adoption
- adopted
- suicide*
- prison*
- jail*
- arrested
- convicted
- conviction*
- affair
- bankrupt*
- alcoholic*
- depression
- miscarriage*
- abortion*
- rape
- raped
- abuse*

## Doubt words

Words by which the narrator says that something is supposed and not known. A story that rests on a chain whose
status is not the documented one needs at least one of them outside quotations; the check reports an error
otherwise (`STORY-PROMPT.md`, DO NOT 5).

- probably
- perhaps
- likely
- presumably
- possibly
- apparently
- it seems
- seems to
- may have
- might have
- suggests
- not proven
- not certain
- uncertain

## Quantity words

A four-digit number is read as a year. The word after it says where it is an amount instead: money, a measure,
the people of a place counted ("1500 marks", "1840 inhabitants"). The check then leaves the number alone. A word that also
follows a year in a sentence (people, houses, days) is not listed: a year without an anchor would pass. With `*`
at the end also with an ending. A family adds its own (an old measure of its region) in `STORY-PROMPT.md`,
"Quantity words".

- mark
- marks
- reichsmark*
- thaler*
- taler*
- guilders
- dollars
- pounds
- shillings
- francs
- crowns
- roubles
- rubles
- pesos
- euros
- inhabitants
- souls
- metres
- meters
- kilometres
- kilometers
- miles
- feet
- yards
- acres
- hectares
- kilos
- kilograms
- tons
- tonnes
- litres
- liters

## Word endings

The endings a word of the lexicon may carry in a story (cottager: cottagers, the cottager's).

- s
- es
- 's
- ’s
- s'
- s’

## Name endings

The endings a surname of the tree may carry (the Lindners, the Joneses). A possessive needs no entry: the
apostrophe ends the name.

- s
- es

## Letters

Letters that are folded to compare names and to build file names: Jäger = Jaeger, Muñoz = Munoz.

- ä: ae
- ö: oe
- ü: ue
- ß: ss
- á: a
- à: a
- â: a
- å: a
- æ: ae
- ç: c
- č: c
- é: e
- è: e
- ê: e
- ë: e
- í: i
- î: i
- ï: i
- ł: l
- ñ: n
- ó: o
- ô: o
- ø: o
- š: s
- ú: u
- û: u
- ž: z

## Quotation marks

The opening mark, then the marks that close it. What stands between them is a quotation: the check for forms of
address and forbidden words skips it, and no word of the lexicon is linked there.

- “ ”
- " "

## Region words

What the tree writes before the name of a region and readers leave out: "County Cork" is Cork. A word after the
name ("Plovdiv Oblast") stays.

- Region
- Oblast
- County
- Province of
- State of
- Republic of

## Place words

Words in a place name that say nothing about the place: they never match a section of the narrative files to a
person.

- Germany
- England
- Scotland
- Ireland
- Wales
- United
- States
- Kingdom
- America
- Canada
- Australia
- county
- district
- parish
- township
- borough
- village
- province
- municipality

## Photo words

A picture with one of these in its file name or its title is a photograph (art `Foto` in bilder.tsv).

- photo
- portrait
- snapshot

## Portrait words

A picture of a person with one of these in its file name or its title shows that person alone: the booklet and the
poster of the ancestors (`make booklet`, `make poster`) put it on the person's card, before a picture that is
only called a photo.

- portrait

## Cut-out words

A picture with one of these in its file name is a part of a document (a cut-out of a page, the cover of a book),
never the portrait of a person.

- cut-out
- cutout
- crop
- cover

## Countries

A state of today as it follows "in", where the language puts an article before it: the places "lie in the
Netherlands today". A state without an entry stands as it is.

- Netherlands: the Netherlands
- United States: the United States
- USA: the USA
- United Kingdom: the United Kingdom
- Czech Republic: the Czech Republic
- Philippines: the Philippines

## Country names

What this language calls a state of today, by the state's two-letter code; the usual name first, other spellings
after a comma. A booklet or a poster made for readers of this language (`make booklet LANG=<code>`) names the
states with these words, whatever language the tree writes them in: the tree's word is looked up in every pack.
A name this language uses itself stays as the tree writes it, and so does a state no pack lists (add it to every
pack).

- DE: Germany
- AT: Austria
- CH: Switzerland
- PL: Poland
- CZ: Czech Republic, Czechia
- SK: Slovakia
- HU: Hungary
- FR: France
- IT: Italy
- ES: Spain
- PT: Portugal
- NL: Netherlands
- BE: Belgium
- LU: Luxembourg
- DK: Denmark
- SE: Sweden
- NO: Norway
- FI: Finland
- GB: United Kingdom, Great Britain
- IE: Ireland
- US: United States, USA
- CA: Canada
- MX: Mexico
- AR: Argentina
- BR: Brazil
- CL: Chile
- CU: Cuba
- RU: Russia
- UA: Ukraine
- BY: Belarus
- LT: Lithuania
- LV: Latvia
- EE: Estonia
- RO: Romania
- BG: Bulgaria
- RS: Serbia
- HR: Croatia
- SI: Slovenia
- GR: Greece
- TR: Turkey, Türkiye
- IL: Israel
- MA: Morocco
- AU: Australia

## Epoch regions

The states of today a region of `epochs.tsv` covers, where its name does not say it: the poster of the ancestors
draws an epoch on a side when the people of that side were born in one of them. A region whose name contains the
state needs no entry ("Eastern Germany" covers Germany); `*` covers everyone.

- Europe: *
- Austria-Hungary: Austria, Hungary, Czechia, Czech Republic, Slovakia, Slovenia, Croatia, Bosnia and Herzegovina, Poland, Ukraine, Romania, Italy, Serbia, Montenegro
- Czechoslovakia: Czechia, Czech Republic, Slovakia
- Yugoslavia: Slovenia, Croatia, Bosnia and Herzegovina, Serbia, Montenegro, Kosovo, North Macedonia
- Soviet Union: Russia, Ukraine, Belarus, Moldova, Lithuania, Latvia, Estonia, Georgia, Armenia, Azerbaijan, Kazakhstan, Uzbekistan, Turkmenistan, Kyrgyzstan, Tajikistan

## Months

- JAN: January
- FEB: February
- MAR: March
- APR: April
- MAY: May
- JUN: June
- JUL: July
- AUG: August
- SEP: September
- OCT: October
- NOV: November
- DEC: December

## Facts

The facts of the tree by their GEDCOM tag.

- BIRT: Birth
- BAPM: Baptism
- CHR: Christening
- CONF: Confirmation
- FCOM: First communion
- DEAT: Death
- BURI: Burial
- CREM: Cremation
- OCCU: Occupation
- RESI: Residence
- EDUC: Education
- RELI: Religion
- EVEN: Event
- FACT: Fact
- MARR: Marriage
- MARB: Marriage banns
- MARC: Marriage contract
- DIV: Divorce
- ENGA: Engagement
- EMIG: Emigration
- IMMI: Immigration
- NATU: Naturalisation
- CENS: Census
- GRAD: Graduation
- RETI: Retirement
- TITL: Title
- NATI: Origin
- PROP: Property
- WILL: Will
- PROB: Probate
- ADOP: Adoption
- WWW: Website
- DSCR: Description
- REFN: Identifier
- ORDN: Ordination

## Details

The lines below a fact by their GEDCOM tag.

- ADDR: Address
- TYPE: Type
- NOTE: Note
- CAUS: Cause
- AGE: Age
- TIME: Time
- AGNC: Office
- DATE: Date
- STAT: Status
- RELI: Religion
- PAGE: Where in the source
- QUAY: QUAY
- TEXT: Wording
- ROLE: Role
- EVEN: Event
- PHON: Phone
- EMAIL: E-mail
- WWW: Website
- SOUR: Source
- OBJE: Picture
- PLAC: Place

## Labels

Short words: names of fields, headings, states.

- unnamed: unknown
- and: and
- none: none
- living.yes: living
- living.no: not living
- living.unknown: not known whether living
- sex.m: male
- sex.f: female
- status.proven: documented
- status.challenged: contested
- status.disproven: disproven
- status.unrated: not rated
- status.none: no STAT
- quay.3: primary source, strong
- quay.2: secondary source, medium
- quay.1: family tradition, weak
- quay.0: uncertain
- quay.none: not rated
- role.anchor: anchor of a story
- role.mentioned: name only
- kin.reference: reference person of this list
- kin.unplaced: not placed
- circle.title: People of the story
- circle.mentioned: Name only (other spouses)
- circle.counter: Counter-evidence
- person.kinship: Kinship
- person.role: Role
- person.living: Life status
- person.sex: Sex
- person.also_known: Also known as
- person.call_name: Call name
- person.short_forms: Short form
- person.descent: Descent
- person.siblings: Siblings
- person.family: Family
- person.children: Children
- person.facts: Facts
- person.notes: Notes
- person.sources: Sources for the person
- person.pictures: Pictures
- stoff.title: Material
- stoff.anchor: Anchor
- stoff.origin: Origin
- stoff.reason: Reason
- stoff.persons: People
- stoff.note: Note
- stoff.words: Words
- stoff.lines: Lines
- stoff.dropped: ENTFALLEN (dropped)
- stoff.superseded: contains ÜBERHOLT (superseded)
- reason.rules: rules
- reason.people: names people
- reason.open_chains: open questions of the chains above
- sugg.title: Open suggestions from the family
- sugg.suggestion: Suggestion
- sugg.id: ID
- sugg.time: Time
- sugg.from: From
- sugg.record: Record
- sugg.kind: Kind
- sugg.changed: changed
- sugg.new: NEW RECORD
- sugg.deleted: DELETED
- sugg.points: Points to research
- sugg.rule: Source rule
- sugg.no_line: (no line changed)
- sugg.nothing: (nothing)
- sugg.check_claim: Check the claim
- sugg.check_deletion: Check the deletion
- task.status: Action: take the status tags over unchanged
- task.result: Information: check and work in
- doc.kind: Document: read, document, assign
- doc.key: Key
- doc.uploaded_by: Uploaded by
- doc.files: Files
- doc.linked: Linked
- doc.no_links: none in the open suggestions
- doc.assigned: no
- ahnen.eyebrow: From the family tree
- ahnen.side.father: Father's side
- ahnen.side.mother: Mother's side
- ahnen.born: born
- ahnen.baptised: baptised
- ahnen.died: died
- ahnen.buried: buried
- ahnen.sign.born: b.
- ahnen.sign.baptised: bap.
- ahnen.sign.died: d.
- ahnen.sign.buried: bur.
- ahnen.unknown_person: (unknown person)
- ahnen.father_unknown: father not known
- ahnen.mother_unknown: mother not known
- ahnen.parents_unknown: parents not known
- ahnen.more: continued on the large family tree
- ahnen.task.archive: request to an archive
- ahnen.task.certificate: order a certificate
- ahnen.task.photo: photo
- ahnen.task.ask: ask
- ahnen.task.visit: visit
- ahnen.task.read: read
- ahnen.known: What we know
- ahnen.fig.known: ancestors are known
- ahnen.fig.generations: generations back
- ahnen.fig.oldest: the oldest of them was born
- ahnen.fig.stories: stories tell of them
- ahnen.how_many: How many are known
- ahnen.col.gen: Gen.
- ahnen.col.who: Who
- ahnen.contents: In this booklet
- ahnen.glance: The tree at a glance
- ahnen.glance.what: the first generations; the large family tree shows them all
- ahnen.stories: Your stories
- ahnen.words: Dictionary
- ahnen.register: Index of persons
- ahnen.questions: Questions to the family
- ahnen.questions.what: where you can help
- ahnen.key.proven: parents and child documented
- ahnen.key.supposed: supposed, not yet documented
- ahnen.key.unknown: not known
- ahnen.era: Time picture
- ahnen.era_mark: T
- ahnen.story: Story
- ahnen.places: Places
- ahnen.further: Read on
- ahnen.sources: To read more
- ahnen.words.in: in
- ahnen.col.nr: No.
- ahnen.col.name: Name
- ahnen.col.life: Dates
- ahnen.col.places: Places
- ahnen.col.job: Occupation
- ahnen.col.line: Branch
- ahnen.questions.direct: For you and your parents
- ahnen.questions.ancestral: Open among your ancestors
- ahnen.q.for: for
- ahnen.q.about: about
- ahnen.q.why: Why:
- ahnen.q.ways: Possible through:
- ahnen.q.or: or:
- ahnen.tree_label: Family tree of the ancestors
- ahnen.legend.proven: Parents and child: documented or not in doubt
- ahnen.legend.unknown: Not known yet

## Phrases

Sentences and patterns. What stands in braces is filled in by the tool.

- date.about: about {date}
- date.calculated: {date} (calculated)
- date.before: before {date}
- date.after: after {date}
- date.from_to: from {from} to {to}
- date.from: from {date}
- date.to: until {date}
- date.between: between {from} and {to}
- date.day_month_year: {day} {month} {year}
- date.month_year: {month} {year}
- date.day_month: {day} {month}
- date.numeric: {d} {month} {yyyy}
- quote: “{text}”
- kin.of: {kin} of {name}
- kin.married_in: {kin} · {spouse} of {name}
- kin.married_in_as: {kin} · {spouse} of {name} ({relation})
- kin.through: {kin} · through {name}
- origin.family: This is how the family tells it.
- origin.year: , {year}
- origin.remembered.one: This is how {who} remembers it{when}.
- origin.remembered.many: This is how {who} remember it{when}.
- origin.mixed.one: Some of it is told by {who}{when}.
- origin.mixed.many: Some of it is told by {who}{when}.
- note.picture: *Picture: {text}*
- note.video: *Video: {text}* {url}
- material.title: Story about {ids}
- circle.intro: Made from `tree/family.ged` (tools/material.go). Everything about one person: `personen/<ID>.md`.
- circle.born: born {event}
- circle.died: died {event}
- circle.died_unknown: died (date unknown)
- circle.living: {status}
- circle.married: @{id}@ {name}, married to @{via}@ {via_name}
- circle.counter_intro: Do not tell as fact, only in raetsel or legende (knowledge/EVIDENCE.md §4a).
- counter.parentage: @{id}@ {name}: descent from {parents} (family @{family}@) is disproven (STAT DISPROVEN).
- counter.person: @{id}@ {name} ({kind}), in family @{family}@ with {members}.
- person.parents: Parents: {parents}, family @{family}@ · descent: {status} ({stat})
- person.parents_other: Other statement of parents: {parents}, family @{family}@ · {stat}
- person.parents_refuted: DISPROVEN statement of parents (do not tell as fact): {parents}, family @{family}@ · STAT DISPROVEN
- person.married_to: married to {name}
- fact.refuted: DISPROVEN (WIDERLEGT): {fact}
- fact.refuted_note: COUNTER-EVIDENCE (knowledge/EVIDENCE.md §4a): this statement is disproven, do not tell it as fact.
- detail.quay: QUAY {n} ({word})
- detail.file_missing: (file missing)
- detail.coordinates: (coordinates {lat} {lon})
- place.event: {what}: {who}
- place.event_dated: {what}: {who}, {date}
- place.more: {text} and {n} more
- reason.name: name: {word}
- reason.place: place: {word}
- reason.job: occupation: {word}
- stoff.intro: Excerpt from RAW-MATERIAL.md (N), PROOF-CHAINS.md (K, KO = open chains), CONTRADICTIONS.md (W) and TIME-PICTURES.md (Z):\nonly what names these people (the reason is in the table). Paragraphs about other lines are left out.\nÜBERHOLT (superseded) and ENTFALLEN (dropped) are marked: an old state, do not tell it. "Lines" are lines of this file (Read with offset/limit).
- stoff.dropped_warning: ATTENTION: ENTFALLEN (dropped) – this section no longer holds; read it only as a superseded state.
- stoff.superseded_warning: ATTENTION: contains ÜBERHOLT (superseded) marks. What stands in [ÜBERHOLT am …: …] is the old state and no longer holds.
- stoff.left_out: {n} paragraphs about people outside this circle left out
- stoff.status: status {status}
- sugg.intro: Made by `make suggestions` (do not edit by hand, it is rewritten on every run).\nHow to work them in: AGENTS.md §5a, "Suggestions from the family". IDs that are done: `make suggestions-done IDS="…"`.
- sugg.none: No open suggestions.
- sugg.count.one: {n} open suggestion.
- sugg.count.many: {n} open suggestions.
- sugg.no_change: No change of content found, only order or white space. Nothing to check, only report it as done.
- sugg.task_upload: {kind}: {label}, uploaded answer to a task: {file}. The file is in data/media/aufgaben/ of the app; take it over into your own media and adjust the path in FILE.
- sugg.doc_link: {kind}: {label}, link to the uploaded document {doc} (suggestion {id}); check it and work it in together with the document
- sugg.rule_doc: Link to an uploaded document: not a source of its own; it is checked with the document (the right person, the right task?) and worked in with it (AGENTS.md §5a, "Documents from the family").
- sugg.rule_status: Only status tags of a task (_WT_USER STAT _SENT _CDATE _FAIL _WAY _UPDT): take them over into the GEDCOM unchanged, without checking sources (AGENTS.md §5a).
- sugg.rule_claim: The statement is itself a source: SOUR "Oral information {who}, {date}", QUAY 1. If it contradicts the evidence, it is added as a NOTE, not silently put into the data (counter-evidence, knowledge/EVIDENCE.md §4a).
- point.task: {kind}: {label}, _TODO "{task}": {old} → {new}
- point.new: {verb}: {label}, {tag} new: {value}
- point.value: {verb}: {label}, {tag}: {value}
- point.removed: {verb}: {label}, {tag} removed (was: {value})
- point.changed: {verb}: {label}, {tag}: {old} → {new}
- doc.rule: The document is itself the source: read it, create a SOUR of its own with a QUAY according to its content and attach it to the right people. Take the `1 _UPL` block (key, who, when) and the FILE path over unchanged, otherwise "My documents" does not find the document. Delete `_STAT unassigned` only when the document is assigned correctly. A question back to the uploader: a new `_TODO` with `_FOR` and `2 OBJE` pointing to the document (AGENTS.md §5a, "Documents from the family").
- doc.at_task: task "{task}" at {at}
- doc.link: {where}, suggestion {id}
- doc.files_where: {files} (after `make media` in scratchpad/facsimiles/uploads/)
- doc.unassigned: yes (nobody chosen; the link to the uploader's own person is provisional)
- ahnen.title: The ancestors of {name}
- ahnen.stand: As of {date}
- ahnen.child_of: {child} of {parents}
- ahnen.parents_married: the parents married {married}
- ahnen.married: {event}
- ahnen.event: {date} in {place}
- ahnen.in: in {place}
- ahnen.born_name: née {name}
- ahnen.married_name: married name {name}
- ahnen.known_of: {known} of {all}
- ahnen.generation: generation {n}
- ahnen.about_year: around {year}
- ahnen.family_of: the family of {name}
- ahnen.line_of.m: {person} and his ancestors
- ahnen.line_of.f: {person} and her ancestors
- ahnen.line_of.u: {person} and the ancestors
- ahnen.see_number: see no. {n}
- ahnen.countries: The places where they were born and died lie today in {countries}.
- ahnen.lines: The branches of the grandparents: {lines}.
- ahnen.supposed.one: In one place a link between parents and child is only supposed, not yet documented by a record; the tree shows it as a red dashed line.
- ahnen.supposed.many: In {n} places a link between parents and child is only supposed, not yet documented by a record; the tree shows them as red dashed lines.
- ahnen.contents.stories: {n} stories, in order of time
- ahnen.contents.words: {n} words from the stories
- ahnen.contents.register: all {n} ancestors with their ancestor number
- ahnen.glance.intro: The first {n} generations. The large family tree shows the whole tree with all {all} generations.
- ahnen.part: Part {n}
- ahnen.stories.intro: Stories of your people: your ancestors, their brothers and sisters, your own family. They stand in order of time, the way you read them one after another in the app. In between, **time pictures** ({mark}) explain what was going on in the world then. Words underlined with dots are explained in the dictionary at the back.
- ahnen.words.intro: Words from the stories that hardly anyone knows today. The number tells in which story they come up.
- ahnen.register.intro: All known ancestors, generation by generation, with their ancestor number: the father has 2, the mother 3; the father of number n has 2n, the mother 2n + 1. b. born, bap. baptised, d. died, bur. buried. Places stand with their name of today.
- ahnen.supposed_link: link to {child} supposed
- ahnen.questions.intro: Something is still missing here. Whoever knows an answer, or has a paper or a photo, helps the whole tree. Small answers are enough; "I don't know" is an answer too.
- ahnen.questions.anyone: Anyone in the family can help with these.
- ahnen.key.number: The small number is the ancestor number (see the index of persons).
- ahnen.poster.summary: {known} ancestors in {generations} generations
- ahnen.poster.oldest: , the oldest born around {year}
- ahnen.legend.person: A person: name, birth name, years of life, place of birth (today's name), occupation
- ahnen.legend.supposed: **Supposed, not yet documented:** much speaks for it, but no record confirms it
- ahnen.legend.note: The small number on every card is the ancestor number: the father has 2, the mother 3; the father of number n has 2n, the mother 2n + 1. The years above the columns and the time bars below them are rough: they show when the people of a generation were born, about, and which times they lived through.
- transcript.head: {file} ({seconds} s, {language}): automatic transcription made on this machine ({model}, {date}), unchecked.
- transcript.family: The family checks it before a statement rests on it; the wording they have checked is kept beside it as {checked}.
- transcript.unsure: [?] after a word: the model is not sure of it (probability below {threshold}).
- transcript.readings: [? a | b]: the audio was heard {count} times ({passes}; plain: as recorded, clean: with the noise filtered out) and the hearings differ here; a is the reading of the surer one, – means nothing was heard.

## Format words

The words of the data format that the family sees in its app: the labels of a chain and its status, the marks in
notes, the type of a refuted statement and of the notes the tools write, the parts of a task's note. The research
writes them in this language, and the tools write theirs in it. Whatever is read in a family's files is accepted
in the words of every language pack, so a file may hold another language's words; `cd tools && make words` puts a
folder's files into its own. A task's note is read in one language: the one most of its headings are in.

- chain.status: Status
- chain.asof: As of
- chain.people: People
- chain.links: Links
- chain.says: Says verbatim
- chain.says_index: Says (index)
- chain.facsimile: Facsimile
- chain.connection: Connection
- chain.rejected: Rejected
- chain.would_fall: Would fall if
- chain.open: Open chains
- chain.dropped: dropped
- status.proven: DOCUMENTED
- status.indication: CLUE
- status.refuted: DISPROVEN
- status.open: OPEN
- mark.superseded: SUPERSEDED
- mark.superseded_on: SUPERSEDED on
- mark.check: TO BE CHECKED
- mark.helper: HELPER PERSON
- type.refuted: Disproven statement
- type.chain: Chain of evidence
- type.document: Research document
- type.story: Story
- source.oral: Oral information
- task.why: Why
- task.to: To
- task.subject: Subject
- task.text: Text
- task.enclose: Enclose
- task.after: Afterwards
- task.alternative: Alternative
