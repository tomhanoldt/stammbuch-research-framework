# Questionnaire for the start

The agent asks these questions in the family's language (as set in `config.mk`, `LANGUAGE`, otherwise the language the
person speaks), as questions in plain spoken wording, not read out verbatim.

Before the first search, this conversation clarifies **who** the family is, **what is already there** and **what the
family wants**. The agent conducts it with the person who leads the research: one question after another, in this
order, taking notes. It takes half an hour. None of it has to be complete: "I don't know" is an answer and becomes a
task.

**What the agent makes of the answers** (at the end of the conversation, not during it):

1. Fill in `FAMILY.md` (sections as below).
2. Fill `stammbaum/familie.ged`: replace the placeholder person `@I1@` (the starting person) and the title of `@S1@`;
   add their parents and grandparents as far as named, with
   the family source of the informant (`REFN EIGENE-ANGABE` (own statement) for the person doing the research
   themselves, `REFN FAMILIENANGABE` (family statement) for others; `knowledge/EVIDENCE.md` §4c), QUAY 1, date of
   the conversation. Estimated years as `EST` with a note. Deceased people without a date with `DEAT Y`.
3. `TODO.md`: one line for each "I don't know" and for each existing document not yet photographed.
4. `PRUEFMATRIX.md`: the persons of the first three generations as rows, the sources that suit their regions and
   decades as columns (`knowledge/SOURCES.md`).
5. Propose a first work plan: the three questions that open up the most (usually: a marriage certificate of the
   grandparents' generation, the oldest family document, questioning the oldest living person).

Everything said here about living people stays in this folder.

---

## A. Who does the research, and for whom

1. What is your name, and from which person should the tree grow (yourself, a child, a parent)? This person
   becomes `@I1@`.
2. Who is going to read the stories later: only you, the closer family, distant relatives too? How old are the
   youngest readers? (The tone depends on this; `GESCHICHTEN-PROMPT.md`.)
3. Are there several branches of the family with readers of their own (lines married in, siblings with families of
   their own)? Who from these branches can give information?
4. What matters most to you: going back as far as possible, as many stories as possible from the 20th century, one
   particular open question ("What became of …?"), checking a family legend?

## B. What you know

For each person as much as there is: all first names, birth name, married names, birth, marriage, death (date and
place, even approximate), occupation, denomination, places of residence.

5. Yourself (or the starting person), siblings.
6. Parents: both, with the mother's birth name. Their siblings.
7. Grandparents: all four. Where did they live around 1900, 1930, 1950, 1970? Which denomination?
8. Great-grandparents, as far as anything is known, even just a name or a place.
9. Are there lines about which nothing at all is known? Illegitimate children, adoptions, foster children,
   stepparents, changes of name, several marriages?
10. Which regions does the family come from (present-day country and region, name at the time)? In which languages
    are the papers written (German, Latin, Polish, Hungarian, Russian, …)?
11. How is each family name spelled, and which other spellings have you come across?

## C. What there is at home

12. Certificates: birth, marriage and death certificates, baptismal certificates, Familienstammbuch (family record
    book), Ahnenpass (ancestry passport), identity papers, work books, school reports, Wehrpass (military service
    record), Soldbuch (soldier's pay book), discharge papers, refugee identity papers.
13. Photos (with an inscription on the back?), albums, letters, Feldpost (soldiers' field mail), diaries,
    Poesiealben (autograph albums), death notices, Sterbebilder (memorial cards), confirmation certificates.
14. Research already done: a pedigree chart, a family book, an entry at FamilySearch, Ancestry, MyHeritage or Geni
    (created by whom?), a local chronicle, a book in which someone from the family appears.
15. Who in the family keeps what? Who can photograph it? (Each becomes a task.)
16. Objects with a history: a piece of furniture, a tool, jewellery, a house, a grave.

## D. What is told

17. Which stories are told in the family? Please give them as they are told, with the name of the person you have
    them from. (They are recorded as tradition and checked, not improved.)
18. Is there a legend: kinship with a famous person, nobility, a lost fortune, an emigration, a secret?
19. What happened in the 20th century that was little talked about: war, captivity, flight and expulsion,
    persecution, camps, imprisonment, parties and organisations, emigration and return?
20. Whom can one still ask? Who are the oldest living relatives, and how urgent is it?

## E. What the family decides

These answers count as rules for all agents. They are recorded in `FAMILY.md`, with a date, and can be changed at
any time.

21. **Visibility:** Who gets an account in the app? Should living people appear there in full (the app requires
    login), or only with their names?
22. **Difficult topics:** Is there anything that should not be told, or only to certain people? How should
    perpetration, party membership, imprisonment, illegitimate birth, suicide, illness be handled: tell,
    keep only in the tree, not include at all?
23. **Your own memories:** If a document confirms or disproves one of your memories: should the memory then stay as
    tradition (as with all others), or be deleted so that only what is documented remains?
24. **Weak circumstantial evidence in the tree:** May a parental line that is only suspected be visible in the tree
    (dashed, with a note) so that the lead can be seen, or only what is at least well founded?
25. **Portals:** May agents download records, images and photos from portals into the private archive or
    photograph them? (Never allowed: uploading, confirming matches, messages, purchases.)
26. **Contact with strangers:** May owners of other people's family trees or local historians be written to? If so:
    only by you yourself, with a draft by the agent.
27. **DNA:** Has anyone taken a test, or is it being considered? (Supports or disproves a hypothesis up to about the
    fourth or fifth generation; does not replace a certificate.)

## F. Means

28. **Accounts:** Which already exist (FamilySearch, ARCHION, Ancestry, MyHeritage, library card)? Which would you
    create or pay for, and up to what amount per month? (`knowledge/ACCOUNTS.md`: what pays off when.)
29. **Fees:** Up to what amount may a single request to an office or archive cost without asking back?
30. **Model runs:** Stories are written by a model run (about $1 to $2 per story, as of December 2026), research
    runs with background agents. Is there a ceiling per day or month?
31. **Time:** How much do you want to do yourself (logging in, opening pages, asking relatives, sending letters,
    proofreading stories)? Every story needs your eyes once before the family sees it.
32. **Operation:** On which computer does the app run, and how does the family reach it (only at home, via a
    private network such as Tailscale)? Where do the backups go?
33. **Reading rooms nearby:** Is there a FamilySearch centre or affiliate library (some films are locked online and
    open only there), a library or archive with the Ancestry Library Edition, a state or church archive within
    reach? Who in the family could go there?
