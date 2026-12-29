# Method: how to research a family with evidence

This file is the general knowledge about how to work. It grew out of a real piece of research: none of the rules was
there at the start, each one has a mistake as its occasion. The examples are generalised; each research project
keeps the mistakes and findings of its own family in its own `METHODS.md` (error log and chronicle), which the
family can also read in webtrees.

| File | Contents |
|---|---|
| `knowledge/EVIDENCE.md` | QUAY, STAT, counter-evidence, place names, family sources: how it is recorded in the tree |
| `knowledge/PROOFS.md` | building proof chains, proof patterns, contradiction mechanisms |
| `knowledge/SOURCES.md` | which source for which question, with the experience per portal and archive (`knowledge/sources/`) |
| `knowledge/HANDBOOK.md` | closure periods, who holds what, portals, techniques, DNA |
| `knowledge/REQUESTS.md` | offices one by one, letter templates, tasks for relatives, rules of estimating |
| `knowledge/ACCOUNTS.md` | which accounts are worth having and for what, costs, limits, what an agent may do there |
| `knowledge/STORIES.md` | how stories are made from evidence (the why; the rules are in `STORY-PROMPT.md`) |
| `knowledge/NAMES.md` | given names: which one a person went by, how to find it, how the tree says it (call name, short form) |
| `knowledge/QUESTIONNAIRE.md` | the questions a new research starts with |

---

## 1. Principles

1. **Evidence before conjecture.** What is secured and what is conjectured are kept apart, even if the conjecture
   would make the better story. In the raw material (`RAW-MATERIAL.md`, `PLACES.md`, `TIME-PICTURES.md`) every sentence
   carries a mark: **[BELEG]** (documented) read on the image or the original · **[INDIZ]** (clue) index, someone
   else's tree, family statement, or inference from several traces · **[ALLGEMEIN]** (general) general historical
   knowledge for placing something in context · **[ZU PRÜFEN]** (to be checked) open.
2. **An index is not an original.** A hit in an index is QUAY 2; only the image you have read justifies QUAY 3.
   Indexes assign places wrongly (often to a place of the same name in another region), swallow names, put two
   children on one line, give an entry the date of the neighbouring line and link the wrong image. The original
   itself can also be wrong, or corrected later by the office (section 3).
3. **A control probe before every negative finding.** "Not found" counts only when the same route finds a term that
   must occur, and when it is certain that the holding searched is complete. The occasion: a newspaper archive
   reported "no articles" for every query because a form field was missing; an archive's name search returned zero
   hits for days, which was taken for a failed search index until it turned out that the calls lacked the cookie
   session (December 2026, `knowledge/sources/newspapers-war-persecution.md`, Arolsen).
4. **Contradictions stay.** Every contradiction goes into `CONTRADICTIONS.md` with its mechanism, even once it is
   resolved. Two dates for the same event are both named.
5. **Counter-evidence goes into the data.** A connection that was checked and rejected is not deleted but written
   into the tree as `STAT DISPROVEN`, `REFN WIDERLEGT` or `TYPE Widerlegte Angabe` (`knowledge/EVIDENCE.md` §4a),
   so that nobody checks it a second time.
6. **What is superseded is marked, not deleted.** A statement that no longer holds stays, struck through or with
   "ÜBERHOLT am …" (superseded on …), the valid version beside it. That way it stays visible what was once believed
   and why no longer.
7. **Family tradition is a source with a rating of its own.** It counts as QUAY 1, even if it is confirmed later.
   It often has a true core in the wrong place. An AI answer, by contrast, is not a source but a claim that has to
   be checked.
8. **A detail without a new name is still a detail.** Status, age, witnesses, godparents, house number: for the
   stories all of that counts.
9. **No statement about kinship from memory.** How two people are related is looked up in the tree, not recalled.
   In shared files never write from one person's point of view ("our", "my grandfather"): the family reads it from
   different directions. Kinship is named with IDs.
10. **From the known to the unknown.** Every record names the next generation: the marriage record the place of
    birth, the baptism entry the parents, the marriage entry of the parents the grandparents. Whoever reverses the
    order and starts with an old bearer of the name collects strangers of the same name.

**What the mistakes have in common.** In the research these rules come from, almost no mistake was a misreading of
the original. Most arose because an index, a text recognition, a summary or a memory was taken for the original, or
because an elegant interpretation was quicker than the next piece of evidence. Each time a second, independent
document corrected it. That is how certainty arises: not through one find, but through an error getting caught on a
second document.

---

## 2. Search strategy

1. **Vary names.** Text recognition and indexers misspell. Always search with word fragments (the first five or six
   letters), not the whole name; umlauts also as ae/oe/ue, ß as ss; in foreign-language registers the local form
   (Latinised first names, women's names in -ová, Cyrillic transliteration). A list of variants per line is in
   `FAMILY.md`.
2. **Always search birth names and married names**, for women every married name, with several first names each
   one separately: the called name changes between registers, and an "exact" search with the whole name finds
   nothing.
3. **First the holding, then the name.** Where possible, download a whole holding as text and filter it locally.
   That saves requests and allows later searches without a network. Search forms across whole collections often
   check only whether two words occur somewhere in the same volume.
4. **Check hits against the original.** For every important find, load the image and read it yourself, with the line
   above and below and the page header.
5. **Record negative findings.** "Not found" is a result when the holding was demonstrably searched completely, and
   it prevents duplicate work. It goes in `SEARCH-MATRIX.md` and, when it rules out a claim, as a chain with control
   probe in `PROOF-CHAINS.md`.
6. **Cross-check generations.** Some legends can be disproved by life dates alone, before any database is asked.
   Any statement that makes someone a father at 99 is a misreading.
7. **Tell a negative finding from a technical failure.** A portal that shows an error message, an empty page, a
   limit, HTTP 403, 429 or 503, or a list cut off at a round number (50, 100, 1,000 rows) has ruled nothing out.
   That is reported as OFFEN (open) in the report, not as a negative finding.
8. **Restricted is not absent.** Some filmed volumes can be seen only in a reading room (on FamilySearch a lock
   symbol: only in a FamilySearch centre or an affiliate library, observed 22–23 December 2026). Such a volume goes
   into the tasks for a person, with the film number, not into the negative findings.
9. **Record the working call word for word** (URL, form fields, filters), so that the next run can repeat it. It
   belongs in `knowledge/NOTES.md` (general; in the framework itself `knowledge/sources/`) or in the report (for this
   family).
10. **The search window comes from the oldest entry read, not from an assumption.** A marriage looked for in the
    years before the "eldest" child was 18 years earlier; another, looked for at the bride's home, was at the
    groom's place of residence. When nothing turns up, suspect the window and the place before the source (`knowledge/PROOFS.md`,
    "Errors that repeated", 4).

---

## 3. Reading traps

| Trap | What it looks like | Remedy |
|---|---|---|
| **Kurrent: similar capitals** (T and J, Ch and G, S and L) | A family name appears in the index, in the text recognition and on a copied monument under a different initial letter | Read the name register under both letters; search both spellings |
| **Kurrent: a and e, n and u, endings** | A place name that does not exist in the area | A place that does not exist is usually a misreading: compare the same hand elsewhere, check places in the surroundings against the letter forms |
| **Mishearing in dictation** | An outsider's name appears in the Kirchenbuch (church register) of the place of residence in two or three similar-sounding forms | Look for the entry written at the place of origin |
| **Fraktur in text recognition** | Swallowed initial letters, S/G and ß/tz swapped, d instead of b at the end of a word | Read every important newspaper line on the page image |
| **Merged advertisements** | The text recognition pulls two small ads together; a detail from the neighbouring ad ends up with one's own family | Check the ad boundaries on the image |
| **The neighbouring line** | Lists (Verlustlisten (casualty lists), confirmands, death register indexes): a place, a date or the mother's name comes from the line above or below | Read the line above and below |
| **The index assigns the place wrongly** | An entry stands in the index under a village where the family never was | Read the church and volume in the index, not the place; for filmed books look at the catalogue of the film (one film, several parishes) |
| **Several first names, changing called name** | The same woman is named differently in the birth entry of the first child and of the second; a man appears now with the first, now with the second first name in the Adressbuch (address directory) | Search with each first name separately, never exact with the whole name |
| **Spelling of the surname** | Family and literature spell the name differently from all register entries | Search word fragments; the register spelling counts, the other is noted as a variant |
| **Borders of district and jurisdiction** | An address is attributed to today's district; a village was incorporated several times | Always give places with a year; establish the jurisdiction (parish, Standesamt (civil registry office), notary) for the year of the event |
| **Change of form** | In one period the marriages name no parents | Not a misreading: the form did not have the column. Read the form's header before interpreting a gap |
| **Digits** (1 and 7, 0 and 6, 3 and 5; 21 and 28) | Two dates for the same event that differ in one digit | Take the date from two independent sources; note both readings |
| **Day and month swapped** | Someone else's tree shows a "new" date that swaps day and month of a known one | That is a portal's normalisation (DD.MM. read as MM.DD.), not a second date: look at the original entry. Observed 22 December 2026 on MyHeritage (an entry copied from a FamilySearch tree; once secured, once suspected) |
| **One's own entry comes back** | A "foreign hit" in a family tree portal comes from a family member | For every tree hit check the editor and the change history before it counts as independent |
| **Abbreviations** | Abbreviated first names and occupations are completed to the nearest word | Cross-read an uncertain name in a second entry of the same person before it goes into the tree |
| **The file name is not the reading** | A facsimile is named after the first, wrong reading; a newspaper clipping is named after a person and its caption is guessed from that: an article by them, about them, or a reader's letter? | Where they differ the image counts; note the difference on the media object. Open the image before it is cited: one clipping turned out to be another page of another paper of the same day (29 December 2026) |
| **A volume filmed out of order** | Two halves of one frame belong to different years; a run takes the right half for the year after the one named at the foot of the left half, and a baptism is entered twice with two years | Read the year on the frame itself (head, foot, a pencil note) and say in the report where it stands; never take it from the neighbouring page. Before the find is entered as new, look for the same film and frame number in the facsimile folder and in `SEARCH-MATRIX.md`. A run that mixed up the years of a volume has not proved its negative findings for the other years either: they go back to "open". Observed 29 December 2026, one bound volume, although an earlier report had said it was out of order |
| **The parents of another generation** | A child is hung on a family whose father was born after the child, or whose mother was a child herself | Before a link to the parents is written: both parents' years of birth against the child's. `cd tools && make sources` names such pairs (`knowledge/EVIDENCE.md` §4, rule 13). Observed 29 December 2026 |
| **Summaries** | Search-engine summaries of a specialist page contradict themselves or claim the opposite of the original | Read the original text and quote it word for word |
| **Arithmetic errors** | An age or a span of time was calculated in the head and is wrong in the tree | Have every derived number recalculated; in the tree as `CAL` with its basis |
| **The index takes the neighbouring line's date** | An index gives a burial or a baptism a day that belongs to the entry above or below; the image shows another day a few days or weeks away | Read the date on the image, then the lines around it: the "wrong" date usually stands there. Observed repeatedly, December 2026 (a FamilySearch index, a confirmation register, a casualty list) |
| **The index links the wrong image** | The image a hit opens shows another kind of register or another year, and the entry is declared "illegible" or "not there" | Open the images before and after. On FamilySearch the link pointed one exposure too early for every entry of one film (21–23 December 2026, one film; the sort key in the record counts from 0) |
| **The index puts the place elsewhere** | A hit appears under a town of the same name in another province; for the former eastern provinces the normalised place was often a place west of the Oder or in another German state | Read parish, district and volume in the record, never the normalised place. Observed 22–23 December 2026 on FamilySearch, many hits for one former province |
| **An official correction** | The entry has a later margin note or overwritten words in another ink: a name spelt anew, a mother's name replaced, a legitimation, a court-ordered change of spelling | Not two sources contradicting each other but a correction by the office: transcribe the first text and the correction with its date; the corrected version holds unless a third document contradicts it (`knowledge/PROOFS.md`, "The sister in the Taufbuch"). Observed December 2026: a parish office corrected four baptisms years later; a registry office changed the spelling of a surname by court order decades later |
| **The illegitimate child** | A child is missing under the father's surname, or the same baptism appears in the index under two surnames | An illegitimate child is registered and indexed under the mother's surname: search with her name and her parents' household. Acknowledgement and a later marriage of the parents stand as margin notes, often years later. Observed repeatedly, December 2026 |
| **The age in the entry is wrong** | An age in a baptism, marriage or burial entry does not fit a birth documented elsewhere, and the digit is clearly written | Not a misreading: compare the digit with a sure digit of the same line (house number, date). Record it as a contradiction; two agreeing other entries prevail. Observed 23 December 2026, once on the image; ages one or two years off are common |

More traps per source are in `knowledge/sources/`.

---

## 4. Working with agents

The research runs with a **main thread** and many **background agents**.

- **Background agents** each get one independent question (a line, an archive, a legend), work with a cheap model
  and write their result to `scratchpad/reports/<topic>.md`. Every assignment repeats the rules (template in
  `AGENTS.md`): separate evidence from conjecture, control probe before every negative finding, tell a negative
  finding from a technical failure, report the working call back word for word, raw data to `scratchpad/web/`,
  images with a descriptive name to `scratchpad/facsimiles/`.
- **Background agents never touch the tree and never commit.** They report corrections ("not changed by me; please
  check").
- **The main thread** distributes the work, reads every report, enters the results (tree, chains, raw material,
  story) and commits. It reads important images itself.
- **Only one writes to the tree at a time**, the main thread or one agent it commissions for working in. Two
  writers on one GEDCOM file lose each other's changes or leave duplicate IDs. A long working-in run goes in parts
  (one report, one line or one chain at a time), checked and committed after each part, so that a run that hangs
  or is broken off loses at most the current part (learnt December 2026, when runs hung or sessions broke off).
- **Rewriting history moves the story states.** Each story names in `stand.ged` the commit it was checked against.
  Whoever rewrites commits (amend, rebase) after that must set `stand.ged` of every story that names an old hash to
  the new one, even if the tree's content did not change; otherwise the staleness check cannot read the old state
  once the old commit is gone (23 December 2026, eleven stories after one rewritten commit). Better: do not rewrite
  commits that stories name.
- **Logins are done by the human.** The agent works in the logged-in browser session and only reads
  (`knowledge/ACCOUNTS.md`). Several agents in the same portal each open a tab of their own, do not touch other
  tabs and close theirs at the end. Open records by their address in your own tab rather than by a click: a click
  on MyHeritage opened a second tab that the tool could not close (22 December 2026).
- **Say at once when a person is needed.** A step only the person can take is asked for the moment it comes up, in
  one message that can be followed as it stands (address, exact action, setting, which tab stays open), and the
  work goes on with the rest. Parked as OFFEN for the end of the round it costs the round: in December 2026
  downloads failed quietly, a robot check and a consent wall stood as OFFEN in the reports, and the person had to
  ask where to log in. Blocks a person lifts in a minute: a robot check (the person passes it, the agent then reads
  the open tab), the browser's block on several downloads from one site (in Chrome
  `chrome://settings/content/automaticDownloads`, allow `[*.]<domain>`), a free account that is missing (the
  person creates it). The agent never does any of these itself. **Ask for the download permission before the
  round, for every portal at once:** Chrome lets the first one or few downloads of a site through and then drops
  the rest without a word (on one portal only after about ten images), so each portal met the block in the middle
  of its run, five times in one day (27 December 2026). Before a round that downloads, the main thread gives the
  person the list of the portals the agents will use, to be added as `[*.]<domain>` under "Allowed to
  automatically download multiple files". Every agent still checks that each download left a file, by its exact
  name. **A report is too late for this.** A background
  agent's report reaches the main thread only when the agent has finished, often 20 to 40 minutes on: a robot
  check met in the third minute reached the person in the thirtieth, together with the rest of the round
  (December 2026). So the agent sends the step to the main thread as a message the moment it meets it and goes
  on, and the main thread passes it on before anything else; the report lists it once more.
- **The shared browser is for what needs a login; public sources are fetched without it.** All agents share one
  browser, and its actions run one after another: an agent that loads or stitches large scans there stalls every
  other one (December 2026, several agents, a public archive whose image server failed on about half the
  requests). So for sources without a login (public archive portals, digitised newspapers, address books) an
  agent takes the list of images once from the page of the unit and fetches the files with `curl` in a container:
  a plain, honest user agent and about one request every two to three seconds. Images, PDFs, archives and any
  other file a portal offers may always be downloaded or taken as screenshots for the private archive; what
  counts is the portal's limits. Files at full resolution go straight into `local/`; the browser stays free.
  A public portal that answers `curl` with HTTP 403 refuses scripts. That is a refusal, not something to get
  round with a borrowed user agent or copied headers: its files are taken in the browser (section 5).
- **A logged-in session never leaves the browser.** For a portal that needs a login the agent works only in the
  browser. Never copy session cookies or tokens out of the browser into `curl` or a script: that is handling the
  person's credentials, the same as typing their password. (A cookie that a public site hands to the script
  itself, without any login, is not that.)
- **Portals throttle per account, not per agent.** Limits add up across every agent and the person working in the
  same account. Observed in December 2026: MyHeritage broke off searches when several agents searched at once and
  ran without a message with one agent and 45 to 90 seconds between two result lists (22 December, three runs);
  the FamilySearch search interface answered HTTP 429 after about 15 quick queries (23 December, once). So: one
  agent per portal with a limit, pauses between searches, the normal search page instead of the interface behind
  it, and a 429 or a limit message is a stop and an OFFEN, never a negative finding.
- **One finding, one place.** If the same finding stands in several files, a correction does not reach all of
  them. Facts stand in the tree, reasons in the chain, narrative in the story; everything else refers. If a clean-up
  is needed after all, then with a list of the places.
- **Backup commits** when an interruption threatens: better an interim state in Git than a lost report.
- **Night runs** (several agents over hours) are written down beforehand with their questions and reasons
  (`scratchpad/reports/nachtlauf-<date>.md`), so that even the result "found nothing" stays traceable.
- **Nothing about the family goes outside.** Searches in portals name the deceased; nothing about living people goes
  into a search field, a form or a web search. General web searches (for time pictures and the lexicon) never name
  a name, a date or a place that points to the family.

## 5. Technique

- **Everything except Go runs in Docker**: `jq`, ImageMagick, `pdftotext`, Python (only with `-I`), the app. On the
  machine itself you need only Docker, Go, `make`, `git`, `sqlite3` and `rsync`.
- **Downloaded files are not trustworthy.** Each in a folder of its own, never start scripts from there; a file
  ending in `.jpg` can be an error page (check with `file`).
- **A picture is saved upright in its pixels.** A phone photo often lies on its side in its pixels and carries a
  note in its metadata (EXIF orientation) that says how to turn it. Whatever crops, converts or strips metadata
  without reading that note first (a crop by coordinates, a conversion to PNG, `-strip`) drops it and leaves the
  picture lying: in the app it stands rotated, and nothing in the file says so any more (December 2026, several
  pictures). So every ImageMagick call that writes a picture into `scratchpad/facsimiles/` begins with
  `-auto-orient` (`magick <in> -auto-orient …`, in Docker). `make pictures` does it; `make pictures-small` turns
  every PNG and JPEG that still carries such a note, whether it shrinks it or not.
- **Whoever files a picture turns it the right way up.** The agent that takes a photo or a scan into the archive
  reads it anyway, so it is the one who sees whether the writing stands: after `-auto-orient` it looks at the
  picture, and if the page still lies on its side or stands on its head (the note was missing or wrong, the
  book was photographed sideways) it turns it at once (`-rotate 90`, `180` or `270`) and files it upright. No
  picture is filed lying to be turned later: later nobody knows which way it belongs without reading it again.
  A picture that already lies in the archive without the note can only be found by looking: turn it by hand
  (`magick <file> -rotate 90 <file>`, or `drehen=90` in `pictures.txt` for `make pictures`).
- **Crop, do not shrink, what you read.** A large film or register image (a FamilySearch download was
  6300 × 10700 pixels, grey and pale) is cut to the page head and the entry at full resolution and in the
  quality of the original, not scaled down as a whole: shrinking destroys exactly the strokes a Kurrent reading
  depends on. A tone correction (ImageMagick `-level 15%,100%`, in Docker) makes pale films readable (23 December
  2026). Keep the page head (year, page number) as a crop of its own beside the entry.
- **A flaky server is retried, a limit is not.** A server that answers some requests with HTTP 502 or 503 and the
  next one correctly (several machines behind one address, one of them failing) is no limit: retry the same file a
  few times at once, 5 to 15 seconds apart and, where the portal offers them, alternating between image sizes;
  what still fails goes on a catch-up list that is gone through again at least every ten minutes, never later,
  until it is empty. Compare the number of files with the list at the end. HTTP 429 or a limit message stays what
  it is: stop at once and report it as OFFEN (section 4).
- **Where a portal refuses scripts, download through the browser's own viewer.** Open the address of the file so
  that the browser's PDF viewer shows it, wait until it has rendered, then click the viewer's download button. The
  person must have allowed automatic downloads for the site (section 4). A fetch by script from inside the page
  returned the page's frame, not the PDF. A click can leave no file and no error: compare the files that arrived
  with the list (number, size, `file`). Seen in December 2026 at two public press archives: single pages of 300
  to 500 KB arrived every time (21 of 21), whole issues of 35 to 65 MB one time in five. For large files take the
  single pages or the page images, or ask the person to save the file.
- **Read an unindexed register as contact sheets.** Where a register has no index, cut from every scan the band
  that holds the deciding line (the names of the couple in a marriage register, the line of the mother in a
  baptism register), at full resolution, and put the bands of many pages on one sheet (ImageMagick `montage`, in
  Docker). A sheet is read in the time one page takes; every hit is then read on its full page, and the citation
  names that page. A band shows only what was cut: a name outside it is not a negative finding (control probe
  with an entry known to be in the volume).
- **Keep the repository small** in other ways: `cd server && make pictures` crops and straightens phone photos (look
  first, then replace), `make pictures-small` shrinks phone photos and scans whose size carries nothing. Whole
  newspaper issues, whole film images and large raw files stay in `local/` (not in Git); the repository holds the
  crops and the single page that is used.
- **Do not delete evidence.** A facsimile is replaced only when the new shot is better (sharper, more complete, with
  the page header); then switch all references to the new file.
