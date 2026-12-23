# Commercial portals: Ancestry and MyHeritage

> Experience from a real piece of research (December 2026), generalised: it contains no details about the family it was
> learnt from. Portals and offices change their interface, prices, holdings and rules; observations therefore carry
> their date. Anyone who experiences it differently adds that here (with a date).

All observations come from December 2026 (20 to 22 December), from agents working in the account holder's logged-in browser. Portals change their interface, prices and holdings; every statement is therefore given with a date and the number of observations. Grades of assessment as they apply in the project: BELEG (documented: read on the image), INDIZ (indication: index, someone else's tree, inference), negative finding (with control probe), NAMENSVETTER (namesake: another person of the same name).

## Ancestry: Standesamt registers (Berlin, Halle, Dresden, Magdeburg) with image

**What for:** Birth, marriage and death registers of large German cities with an image of the record, plus church register indexes. A record names parents, places of birth, occupations, witnesses and marginal notes and is thus the lever that turns a name into a family. Known collections (the IDs apply to whole cities or states and appear in the address, `dbid=`):
- Berlin, birth register (collection 5753, title "1874-1908"), marriage register (2957, title "1874–1944"), death register (2958, title "1874-1986"). With image, also suburbs that later became districts.
- Halle (Saale): marriage register 1874–1933 (61126), birth register 1874–1903 (61125), death register (61127). The source is the Stadtarchiv; image available.
- Dresden, death register 1876–1957 (9153), with image.
- Magdeburg, marriage register 1874–1923 and death register 1874–1950: found in the index, collection ID not noted.
- Anhalt/Saxony-Anhalt, Protestant church registers 1760–1890 (61132): index only, no image; it is the same index as at FamilySearch ("ausgewählte evangelische Kirchenbücher", selected Protestant church registers), so not an independent second source.
- Germany, soldiers fallen in battle 1939–1948 (61641): grave card index of the Bundesarchiv with image.
- First World War casualty lists (2124): only name, list date, list number, page image; no place of residence, no date of birth. A common name (here 187 hits) cannot be assigned with it.
- Find a Grave Germany (60533): cemetery index, in this case only namesakes.
- Arolsen extract "Registrierung von Ausländern und deutschen Verfolgten 1939–47" (registration of foreigners and German persecutees 1939–47): readable with a subscription.

**Access:** Account without a subscription: index visible, details masked (`xxx`), images lead to the advertising page for the trial subscription. Trial subscription or subscription: costs according to the offer page on 20.12.2026 were 39 EUR half-yearly or 9.99 EUR monthly after the trial phase; whether the trial phase demands payment details was written by an agent as a statement of the page, not as checked. Browser only. Holdings outside the subscription (US census, Canada, British passenger lists) stayed masked even with a subscription. Berlin registers under the Personenstandsgesetz (civil status act) have Sperrfristen (closure periods: 110 years births, 80 marriages, 30 deaths); the collection limits are narrower than these periods (see Pitfalls). The Library Edition is free in libraries and in the reading room of the Berlin Landesarchiv.

**How it works:**
1. First clarify the collection ID. A click on the collection title leads without a subscription to the trial subscription page, but the ID is in the address.
2. With a subscription open the hit line: Standesamt, record number, date, parents, spouse are readable in the index. Then open the image in the viewer and read the record completely (form head, marginal notes, witnesses, signatures).
3. In the Berlin death register the hit list shows the spouse for every entry. That presorts a candidate list (80 hits for a common name, all seen) before reading the image; the decision is made on the image.
4. Find siblings and parents through the parent search in the birth collection: enter father and mother in the form as they appear in the index.
5. Read marginal notes on the image: they name later events with Standesamt and number (death in another place, marriage) and are thus a signpost to the next record.
6. The index line of a marriage register carries two recordings (bridegroom and bride). Parent lines with the addition "ohne Primärquelle" (without primary source) are derived from the child's record; they are no source of their own, but they show that the record names exactly these parents.

**Pitfalls:**
- **The collection title does not name the real limit.** A count test with a very common name, year by year with an exact year setting, showed: birth registers reach to 1910 (not 1908), marriage registers to 1940 (not 1944), death registers to about 1986. Remedy: measure the limits yourself before a negative finding (common name, year by year, until the number falls to zero). A birth or marriage after the limit is "not checkable", not "not present".
- **Gaps in the holdings are the portal's intention, not chance.** Not present were Standesamt registers and church registers of small places, the GDR period outside Berlin, Hamburg registers after 1920 and 1950 respectively, passenger lists Prague/Bratislava–Germany, the 1939 census, the Volksbund grave search. Remedy: first read the overview of holdings per region, then search; note the gap as the reason for the negative finding.
- **The index assigns places wrongly.** A film can contain several parishes; for entries the index named a parish in which the images were not at all, or only the province. Remedy: read the place on the image (column "wohin begraben", i.e. where buried; church register head), do not take over the index place.
- **The Standesamt is exact only in the index.** The image of a record sometimes says only "Halle a/S", while the index names the sub-Standesamt; large cities had several Standesämter with Roman numerals and letters. Remedy: also note Standesamt and number from the index, otherwise one does not find the record in the archive.
- **Two numbers for one entry.** A post-war death entry bore the annual number of the record and in addition the number of the "listenmäßig geführten Sterbebuch" (death book kept in list form); another portal listed both as two entries. Remedy: with "duplicates", read the image before assuming two persons.
- **Equating through witnesses is only an indication.** "The marriage witness has the name of the bride's father" was used as an auxiliary assumption and stayed a candidate until an age or an entry for the bride's father supported it. Remedy: compare age, occupation and place of residence with the record.
- **The first access gets superseded.** Statements from the time without a subscription (year filter only) were replaced with the trial subscription by readings of the image; some were wrong (day of birth, spelling of the maiden name, place of birth). Remedy: mark old statements explicitly as "überholt" (superseded), do not delete.

**Completeness by Standesamt and year (23.12.2026, once):** The index of a register collection can be listed completely for one Standesamt and one year by address: `/search/collections/<collection>/?marriage=<year>&marriage_x=1-0-0&event=_<Standesamt place key>&event_x=1-0-0&count=50&pg=<n>`. The hits of the office stand first; the result table can be read in your own tab with `fetch` (columns name, birth, kind, year, Standesamt, number, relatives). A negative finding then names the number of entries read. The browse selection "Standesamt → years → register type" reacts only to real clicks or typing (type the year, Return), not to values set by script.

**Control probe:** A known record of the same collection must be findable by the same route (for example another known family member in the same year). For registers in addition: check the year before and after the one sought with the same filter. For "no marriage in Berlin" the search was run year by year over the whole possible period with the exact surname, also the other way round (woman with year of birth), with all spelling variants of the surname (two spellings with a different consonant stem) and with the forename variants of the man; plus the counter-check that the search delivers other marriages of the same name in every year. Even then only this holds: "not found in this index", inspection of the image is missing.

**Filing and citation:** Collection (name and ID), the portal's recording number, image number ("Bild N von M", image N of M), Standesamt, record number, year, entry date. Also the archive of the original (Landesarchiv, Stadtarchiv) with signature if the page names it (holding and main register number). File names of image crops carry register, year, number, content and the verdict (for example NAMENSVETTER); the image ID of the form `<Sammlung>_prep…^<…>-<…>` belongs in the report.

**Observed:** 20 to 22.12.2026, in more than ten runs of several agents; the collection limits measured once (Berlin), the masking and the effect of the trial subscription repeatedly.

## Ancestry without a subscription: masking and what the filters reveal anyway

**What for:** If there is no subscription, still narrow down years and kinship before anyone spends money.
**Access:** Account without a subscription, browser only.

**How it works:**
1. In the hit lists, date, place, parents and spouse are masked with `xxxx`; what stays visible are collection name, name, kind of event, individual forenames under "Verwandte" (relatives), country or federal state.
2. **The filters calculate on the unmasked data.** Year "exact" (`birth=<JJJJ>&birth_x=0-0-0`, for marriages `marriage_x=0-0-0`) delivers a hit only with the right year. By trial (bisecting) the year can be inferred; the neighbouring year must show "keine guten Übereinstimmungen" (no good matches).
3. Surname exact: `name_x=_1`; forename and surname exact: `name_x=1_1`.
4. Parents appear openly without a subscription if one enters father and mother exactly as they stand in the index.
5. The length of the masking often corresponds to the length of the word. That serves as a hint ("father: 6, 8, 8, 5 characters fits the presumed name"), not as evidence.

**Pitfalls:**
- **Place and spouse are only weighting.** A spouse filter left the number of hits unchanged, a place filter delivered 182,724 hits. Remedy: never use place and spouse details as an exclusion; only year filters and exact names.
- **A place name as keyword does not work** if the place is small; the portal does not index small-town names as a search word. Remedy: accept the negative finding only with a control probe (a known hit with the same keyword).
- **Inferences from masks and year filters are indications,** even if they are well checked. They replace no image.

**Control probe:** Neighbouring year empty, known year hits. For the word-length trick: note only as `[?]`.
**Filing and citation:** "BELEG-INDEX" (read at the hit, index only) or "INDIZ (Maskenschluss)" (indication, inferred from a mask); the year only as "inferred from year filter", without day and month.
**Observed:** 20.12.2026, repeatedly in two runs.

## Ancestry: spelling of names and the exact switch

**What for:** Every name search in indexes that were transcribed from handwriting.
**How it works:** The switch "exakt" (exact) finds exactly one spelling. The same family name stood in the index sometimes with an umlaut, sometimes as a transcription ("ae"), sometimes with a misread initial letter (Kurrent "T" as "J", plus double and single final consonants). A church register index had the marriage sought under the misread name. One therefore searches: (1) every spelling variant individually exact, (2) with parts of the surname or phonetically, (3) via spouse or parents' names, (4) via the year with "exact" and the forename.
**Pitfalls:**
- **A negative finding with only one spelling is worthless.** A "marriage not found" was later refuted; the marriage was in the index with a misread name. Remedy: re-check all negative findings from the time before the change of spelling (keep a list).
- **Name in daily use and baptismal name.** Anyone with several forenames appears sometimes with one, sometimes with the other. Remedy: search forenames individually and alternately.
- **Namesakes create noise.** Two families of the same name in the same city district, with four children who died young in one of them, explained why another index showed a "fitting" person. Remedy: verify every candidate via parents, occupation, spouse, not via the name.
**Control probe:** A known entry with the irregular spelling must be found by the same search.
**Observed:** 20.12.2026, discovered once (negative finding refuted), afterwards kept as a rule in later runs.

## Ancestry: Adressbücher (address books)

**What for:** Place of residence, occupation and head of household between census and register; period 1815–1974 (collection 60778, "Adressbücher aus Deutschland und Umgebung", address books from Germany and surroundings); plus Reichs-Adressbücher 1928/1931 (30964) and Kreis-Adressbücher (district address books) with full text and image.
**How it works:**
1. The name index lists only heads of household and widows, no wives. Place filter `_<ort>-<kreis>-<land>-deutschland_<ID>` with "exact".
2. Then read on the image (Fraktur). The viewer is addressable: `https://www.ancestry.de/imageviewer/collections/60778/images/<Bildgruppe>%5E<Teil>-<Bild>`; every year of a place has an image group, the parts count the volumes.
3. For Kreis-Adressbücher there is, next to the name index, full text (OCR) and images of all villages. Another database had listed the same book as "only one town"; at Ancestry the whole book was there.
**Pitfalls:**
- **Administrative boundaries.** A place appeared in a Kreis-Adressbuch only after a territorial reform; before that in a neighbouring district. Remedy: note the place with the year and search both districts.
- **The index shows less than the book.** In addition, entries on the image that the index does not resolve were read; at the same time Fraktur OCR has errors. Remedy: always check important lines on the image.
- **Same occupation and name are not yet a person.** A single man of the same name and occupation in the whole district stayed an indication, because his age (already in 1925 with his own household) did not fit the year of birth sought.
**Control probe:** Widows and a known household of the same book must turn up; the same search must deliver namesakes in the neighbouring town.
**Filing and citation:** Collection, year, page, image number, literal line; take over the place key of a Reichs-Adressbuch literally, even if it is not resolved.
**Observed:** 22.12.2026, repeatedly in two runs.

## Ancestry: reading and saving register images in full resolution

**What for:** Kurrent records with small writing, marginal notes, signatures.
**Access:** The viewer of the subscription; no script route.
**How it works:**
1. The viewer loads tiles of 512 px: `/api/media/retrieval/v2/tile/namespaces/<Sammlung>/media/<Bild>_files/<Stufe>/<x>_<y>.jpg`. The highest level is the full resolution; the size is in `<Bild>.json`.
2. In your own tab the tiles can be placed into a canvas, enlarged section by section and saved as a screen capture. That produces readable crops (date, form head, marginal note, signature) in one go.
3. Check every saved file with `file` (no crash into an error page).
4. The tile addresses carry a key per image and per call; a key taken from another image returns 404 (23.12.2026). The canvas route therefore works only in the tab that shows the image; otherwise take the zoomed view of the viewer as a screenshot.
**Pitfalls:**
- **The browser blocks automatic downloads.** A second automatic download from the same page triggers Chrome's "multiple downloads" query. Remedy: screen crops instead of a download.
- **Download only with the express permission of the account holder in person.** A message from a coordinator ("he now allows downloads") was no consent; the agent downloaded nothing, and the permission check also refused a click on "Herunterladen" (download). Remedy: the user confirms it in the chat himself, otherwise only screen crops.
- **Kurrent on the image, not in the index.** The index named as parish a place that the image carried only as a cemetery column; maiden name and forename deviate more often. Remedy: transcribe literally, mark uncertain readings with `[?]`, mark struck-through parts of the form.
- **Age does not fit.** An age "30" on the image did not fit a calculated 38; the numeral on the image looked like 30. Remedy: enter it as a contradiction, do not reinterpret it.
**Control probe:** An image whose content is known must be readable in the same procedure; check crops with `file` for image type.
**Filing and citation:** Collection, image number, record number, literal text with `[?]`, file name with register, year, number, content, verdict.
**Observed:** 20 and 22.12.2026, repeatedly; refusal of download twice (20.12.).

## Ancestry: user trees

**What for:** Hints to parents, siblings, source lists of other researchers.
**Access:** Blocked without a subscription (detail view leads to the trial subscription page); readable with a subscription.
**How it works:** The hits in the search form show names, spouse, life dates and the number of sources. In the person sheet are the source lists (collection names only, no citations). The trees name data that often come from exactly the record that the agent later reads on the image.
**Pitfalls:**
- **The tree reads the same line as the book.** A user tree gave a death date with age in years, months, days and time literally like the church register, but named a different place. The tree was thus a transcript of the line with a place error, not a second source. Remedy: where the data are literally the same, it is a transcript; the place must come from the image.
- **Two trees are not yet two sources.** Both listed the same wife, neither named any sources that could be seen. Remedy: ask per tree for source and administrator; without a source that can be seen it stays INDIZ (indication).
- **Mask and hit deceive.** A hit of the type "namesake from Hamburg" turns up in "suggestions beside the hit"; do not take it over even by the name without checking.
**Control probe:** Whether a tree has the right data for a known person; that tests the quality of its administrator.
**Observed:** 20.12.2026, once in detail (two trees), otherwise in passing.

## MyHeritage: access levels (free account, trial subscription "Komplett")

**What for:** Other people's family trees (MyHeritage, Geni, FamilySearch tree mirrored in a collection), newspaper clippings (OldNews), casualty lists, register indexes, emigrant lists.
**Access:** Browser; free account, trial subscription "Komplett" (complete) 14 days.

**How it works / what one sees:**
- **Free account:** The hit list shows name, collection, for trees the tree name and administrator, individual years and relatives' names. Almost all data and all places are veiled (field `blurred_value`, random letters). Every click on "Datensatz anzeigen" (show record) leads to `/paywall`, also for FamilySearch tree entries, Geni and newspaper pages.
- **Only exception in the free account:** The collection "Deutschland, Namen & Geschichten in Zeitungen von OldNews.com" (Germany, names and stories in newspapers from OldNews.com; colid 12034) shows in the result list the OCR excerpt, the newspaper title, the publication date and an AI summary; the page image is behind the paywall. In the overall category of all OldNews newspapers (catid-8000) the date is veiled.
- **Trial subscription "Komplett" (Data + PremiumPlus):** Records and tree profiles are open (all fields, family details, tree administrator, tab "Quellen" [sources]), relative filters work.
- **What the trial subscription does not open:** (1) the newspaper page images of OldNews; "Vollständige Zeitungsseite anzeigen" (show complete newspaper page) leads to oldnews.com with its own paywall ("7 Tage kostenlos testen", try free for 7 days); (2) images of passenger and emigrant lists (index only; Canada: image free at the archive; Bremen: reference to the Bremen passenger lists); (3) private family sites whose profiles cannot be viewed; (4) larger images of archive registers, which MyHeritage lists only as a 96 px preview (image free at the Landesarchiv).
- Prices on 22.12.2026: "Data" 9.08 EUR/month in the first year with annual billing (otherwise 13.25), "Komplett" 13.25 EUR/month (otherwise 21.58); 14 days trial.

**Pitfalls:**
- **Assessments from the free account are sightings.** What was read without a subscription is QUAY 2 or INDIZ (indication). Remedy: read OCR hits on the page image (see the newspaper section).
- **Collections are named differently from their content.** The category "Stammbäume" (family trees) alone renders no hits in the free account (only a count); tree hits appear only in the overall search. Remedy: use the overall search.
- **Additional subscriptions.** A separate OldNews subscription is not part of the account and was not taken out. Remedy: only the account holder decides on additional costs.
- **Tabs.** A click on "Datensatz anzeigen" opened a second tab that the tool could not close. Remedy: open records in your own tab (address instead of click), never touch other people's tabs.
**Control probe:** The same search must deliver a known entry; "Platzhalter-Silhouette" (placeholder silhouette) instead of a photo means: no photo (check: for another person of the same tree a photo is visible).
**Filing and citation:** Collection (colid and name), `itemId`, record address, newspaper with date and page, literal fields, uploader, date of access.
**Observed:** 22.12.2026, repeatedly (four runs).

## MyHeritage: search syntax and what filters really do

**How it works:**
- Overall search (pattern): `/research?s=1&formId=master&formMode=1&useTranslation=1&exactSearch=&action=query&p=1&view_mode=card&qname=Name+fn.<Vorname>+ln.<Nachname>+lnmo.3&qevents-event1=Event+et.birth+ey.<Jahr>+ep.<Ort>+epmo.similar&qevents=List`. `lnmo.3` means surname exact.
- Collection search (example newspapers): `/research/collection/germany-names-stories-in-newspapers-from-oldnewscom/colid-12034?formId=master&formMode=1&action=query&p=1&view_mode=card&qname=Name+ln.<Nachname>+lnmo.3&qevents-event1=Event+et.any+ep.<Ort>&qevents=List`.
- Relative filter: `&qrelatives-relative=Relative+rt.mother+rn.*qrelative_relativeName&qrelative_relativeName=Name+fn.<Vorname>+ln.<Nachname>+lnmsrs.false&qrelatives=List`; `rt.father` and `rt.spouse` correspondingly.
- Record directly: `/research/collection/<slug>/colid-<C>?itemId=<ID>&action=showRecord`.
- Important collections: newspapers 12034, Berlin death register index 21124, FamilySearch tree 40001, Geni 40000, family trees (colid 1), casualty lists Prussia 20922, prisoners of war (Red Cross) 20958, Canada passenger lists 20923, Bremen emigrant lists 10924, NRW marriage registers 20726.
- A tree of a family site can be searched without membership in the tree viewer ("Eine Person suchen …", search for a person …; `/family-trees/<name>/<siteKey>?rootIndividualID=<id>&familyTreeID=1`); behind it lies `/FP/API/individual-lookup.php?siteID=…&query=<Text>&maxResults=300…` with substring search in the name field (returns ID, birth and death as YYYYMMDD). Profiles: `/profile-<siteKey>-<id>/x`, tabs "Einzelheiten" (details) and "Quellen" (sources).

**Pitfalls:**
- **The place acts only as ranking.** Hits with the place come first; the field "Stichwörter" (keywords) has no effect in the newspaper collection. Even "place of residence, exact" filtered nothing (61 million hits for a surname plus a small town, 23.12.2026): such a search is no negative finding. Remedy: anyone who needs the place as an exclusion checks several pages or chooses forename and year.
- **The place is resolved wrongly.** The place entry of a small-town name was mapped to a rural district of the same word stem. Remedy: record such a search as "technically without a statement" and repeat it with forename plus year.
- **Hit counts are meaningless** (354 million for a common name); only the foremost pages (20 per page) count. Remedy: check at places 1 to 5 whether the control probe is there.
- **Spouse and mother filters do not always work.** In the control test the mother filter worked (all hits had the mother), but the spouse filter once delivered no hit with the name sought. Remedy: check beforehand whether the filter produces a known hit.
- **Substring.** The person search in the viewer also finds similar names (a short surname hit only longer names that contain it as a substring). Remedy: read every hit line.
**Control probe:** An expected hit must appear (for instance the known newspaper report at place 1 to 3). With the viewer: a common spelling of the tree (here dozens of hits for the most common name of the tree) proves that the search works.
**Observed:** 22.12.2026, repeatedly.

## MyHeritage: limits and several agents

**What for:** Planning how many searches one has and how not to burn them.
**Access:** One account, several agents at the same time.

**How it works:**
- **Observation 1 (runs 1 and 2):** After about 15 to 20 result lists MyHeritage reported: "Sie haben das maximale Tageslimit für diese Funktion erreicht." (You have reached the maximum daily limit for this function.) After that, search result lists showed only the first 4 hits; record and profile pages stayed readable without limit. Several agents were working in parallel with the same account. The same message came again in a later run after about 20 search lists.
- **Observation 2:** Instead of the limit message often only "Ups! Irgendwas lief schief" (oops, something went wrong) came, in fresh tabs, also without a place. After that even names that otherwise worked failed (six attempts, also after pauses, also with rare names); the main thread interpreted it as a limit that parallel agents had used up.
- **Observation 3 (run 3, on the same calendar day):** A single agent, 33 search lists in about 35 minutes at intervals of 45 to 90 seconds (twice only 20 to 25 s), plus a good 60 record pages, about 50 of them by background retrieval from the result list (1.2 to 2.5 s apart): no message. The searches that had broken off earlier now worked.
- **Conclusion (not proved, but the best reading of three runs on 22.12.2026):** MyHeritage throttles searches by time, summed over all agents and the person in the same account; it is **not a daily quota**, although the message says "Tageslimit" (a calendar-day quota would already have been used up the same day). Whether it is a rate or a sliding window of a few hours remains open. A later run on 23.12.2026 made five searches far apart; it reported no limit.
- **Rule:** Only one agent on MyHeritage at a time; 45 to 90 s between two search lists; record and profile pages from the result list do not disturb; tree viewer searches kept working even after the limit message (this is how a tree with 38,000 profiles was searched completely by substrings).

**Pitfalls:**
- **A technical failure is not a negative finding.** All searches after the limit message count as "not searched", even if the list was empty or cut to four lines. Remedy: keep a list "OFFEN für den nächsten Lauf (Suchlimit/Serverfehler, keine Fehlanzeigen)" (OPEN for the next run (search limit/server error, no negative findings)).
- **Cut-off list.** After the limit, lists show only the first 4 hits; a negative finding then rests on four lines. Remedy: mark it as "only 4 hits (limit)".
- **Order.** Anyone who puts the most important searches last loses them. Remedy: order by importance before the run; search lists sparingly (each with several filters), record pages by contrast generously.
- **Other people's searches count too.** Other agents, but also the account holder himself. Remedy: name one person responsible for the portal.
**Control probe:** Before every negative finding, a check of the same kind of search with a name that must hit; if a "full" line count (20 hits) is missing, the limit is active.
**Observed:** 22.12.2026, three runs with limit, one run without; cause not proved.

## MyHeritage: newspapers (OldNews, collection 12034)

**What for:** Death notices, banns, reports from German newspapers 1804–1944; also daily reports that are missing from registers.
**Access:** In the free account OCR excerpt and date; with the trial subscription all fields (persons, age, cause of death, dwelling). Not the page image.

**How it works:**
1. On the record page the origin is in the preview image path: `german_newspaper_portal/<zeitung>/<JJJJ>/<MM>/<TT>/<seite>/…`. These pages come from the **Deutsches Zeitungsportal** (German Newspaper Portal); the page number is that of the digital copy. Every report can be read there freely on the image: newspaper, issue, page.
2. The Reichsanzeiger material is with the Universitätsbibliothek Mannheim, other papers with the Landesbibliotheken.
3. Record date, newspaper and page number; the OCR excerpt stays QUAY 2 until the page has been read.
**Pitfalls:**
- **OCR merges advertisements and spoils words.** Remedy: read on the page image.
- **Index fields sometimes belong to the neighbour.** The field "Sohn: …" (son) of an entry was the next name in the list; remedy: check the field against the text.
- **Overlap.** The OldNews hits were largely already known from the newspaper portal. New was what lay before 1850 or had never been searched. Remedy: first the free sources, then MyHeritage.
- **Gaps in the holdings.** Local papers of one federal state seemed to be missing [conjecture]; Slovak and Hungarian newspapers are missing (the collection contains German papers). Remedy: name the reason in the holdings in the negative finding.
**Control probe:** An expected hit (known report) at place 1 to 3; place 1 was often the known report.
**Filing and citation:** Newspaper, date, page in the newspaper portal, itemId of the MyHeritage page, literal OCR text.
**Observed:** 22.12.2026, repeatedly.

## MyHeritage: register indexes, casualty lists, emigrants

**What for:** Candidate lists before reading the image.
**How it works:**
- **Berlin death register index 1874–1994** (collection 21124, 8.6 million entries, index only): fields name, death (month and year), district, entry number, line number; an age is rare. With it a list for one name can be built up (832 entries for one surname, 29 for a forename with exact spelling) and then checked on the image at Ancestry (2958) or in the Landesarchiv.
- **Casualty lists Prussia** (20922): the record names date, list number, page, line, place of residence; the page image is at `records/original/…` in full resolution (2038 to 2193 × 3072 px). A newly loaded image had the same MD5 sum as the one already saved: compare the checksum before saving.
- **Canada passenger lists** (20923) and **Bremen emigrant lists** (10924): index only, image free at Library and Archives Canada and Bremen respectively. The column "Wohnsitz" (place of residence) excluded a female namesake.
- **FamilySearch tree** (40001): mirrors the FamilySearch tree and refers to the FamilySearch ID.
- **Slovakia, church and synagogue books 1592–1910:** mirrors the FamilySearch index, offers nothing beyond it. A Czechoslovak census is missing.
**Pitfalls:**
- **Two indexes of the same register are not equally complete.** A fifth candidate was at Ancestry (80 hits for one name seen completely) that the MyHeritage list did not show as a death after the cut-off year. Remedy: compare both indexes, use MyHeritage only as presorting.
- **A missing age decides nothing.** The MyHeritage list cannot separate candidates. Remedy: read the image (age, place of birth, wife).
**Control probe:** A known entry of the same district and period must be in the index (here: a post-war death that evidenced the index up to then). Only after that does "no entry in district X" say anything.
**Observed:** 22.12.2026, once in detail (Berlin death register), otherwise repeatedly in passing.

## MyHeritage: images and downloads

**How it works:**
- With the express permission of the account holder in the chat, photos and record images were loaded into the repo directly through the image address (curl), not through the browser's download folder. Check by size and MD5.
- Photos in other people's trees are opened by the magnifier on the record; the original size (here 363 × 485 px) is often small. The FamilySearch memory image of a tree is the size of the upload (e.g. 1280 × 974).
- A placeholder silhouette means: no photo. Check: the same test finds a photo for another person.
**Pitfalls:**
- **MyHeritage does not offer OldNews newspaper pages for loading**: only a 96 px preview. Remedy: load the page from the newspaper portal.
- **Screenshot instead of image.** Where no image may or can be loaded, the screenshot of the record page remains the state.
- **Origin of the image.** A photo in the tree belongs to the uploader, not to the family, even if the person fits. Remedy: note uploader and date.
**Observed:** 22.12.2026, once in detail.

## Evaluating other people's family trees (Ancestry, MyHeritage, Geni, FamilySearch tree)

**What for:** Turn a tree hit into an indication without taking it for evidence.
**How it works:**
1. Always INDIZ (indication), never BELEG (documented). A tree entry counts only if it names a source that one can read on the image oneself. Tree profiles with an empty tab "Quellen" (sources) (also in large trees with church register extracts that obviously come from registers) stay QUAY 2 at most after a counter-check on the image.
2. **Who entered it?** For every tree hit look at the editor and the change history. An "outside hit" came from a family member himself (entered years earlier, without a source) and came back as an apparently independent confirmation. That is a circle, not a second witness.
3. **Independent or transcript?** Two trees of the same family, two platforms of the same uploader (FamilySearch tree, Geni, MyHeritage family site, also under another name) count as one source. Literally identical data (age in years, months, days; time of day) in tree and book mean: the tree has copied the same line.
4. **Check the date format.** An entry of the form "DD.MM." was displayed with day and month swapped: the normalisation read DD.MM the American way as MM.DD. A "new" date that swaps day and month of a known date is no second date. A similar suspicion arose for a marriage with a deviating display (day and month swapped against the register); the source in the tree was not readable. Remedy: look at the original input on FamilySearch, when in doubt note both dates.
5. **Check a tree completely, not only the hit.** The viewer substring search showed for a large tree that the family sought was missing: result "tree names no gap that would be there to close". A tree with other namesakes of the same name in the surroundings shows namesakes, not the family.
6. **Check places in the tree against the source.** One tree place was confirmed on the church register image, another could not be found, a third place name existed twice in different regions and the portal listed only the other. A woman's name (maiden name) in the tree deviated from the image; on the image there were, three times in three years, nearby entries with another form. Remedy: check dates and places from trees against the church register before changing a name.
7. **Several witnesses beat one.** One source, two indexes, three trees: only one source, as long as all three are derived from it.
8. **Tree owners as a source, not as evidence.** The agents noted tree owners with questions (Where does date X come from? Do you have documents?) as a suggestion for the human; they wrote to nobody.
**Pitfalls:**
- Family knowledge comes back through trees (one's own entry; "what the family knows") and then looks like outside confirmation. Remedy: document the chain of origin.
- Individual trees are mixtures of source and conjecture; in one family tree the life dates were without source and agreed within limits. Remedy: take consistent spot checks against other sources, but derive no blanket assurance.
**Control probe:** A person in the tree whose data one knows from one's own evidence; if it agrees, the tree is at least in order in this branch. A photo on a person one knows does not help with the question of the source.
**Filing and citation:** Tree name, administrator, date of last change, profile ID, platform, sources in the tree (yes/no, which), literal fields; grade INDIZ.
**Observed:** 20 to 22.12.2026, repeatedly (eight trees by four uploaders); the circle once, the date format once secured, once suspected.

## What an agent never does at Ancestry and MyHeritage

**What for:** Binding limits of action; each was kept in all reports and noted as "nothing created, confirmed, bought".
**Prohibitions:**
- **No subscription, no trial phase, no payment** (also no "start trial phase", no "apply for membership", no OldNews subscription). Only the account holder decides that, even if prices are visible. The agent names price and benefit (what would open up), the human decides.
- **Do not confirm or reject hits**, do not accept hints ("Hints", Smart Matches, Record Matches); never click "Aufzeichnung sichern" (save record), because that writes data into one's own tree.
- **No messages** to tree administrators. Agents suggest questions and recipients.
- **Do not upload data, do not create or change a tree, no entry in the account holder's own tree.**
- **Do not search for living persons.** Persons who might still be alive (descendants, a child overseas) were deliberately not searched for, even if the trail was close; as long as it is not documented that the person is dead, the search rests.
- **No download without the permission of the user in person.** A message from a coordinator is not enough; the user confirms in the chat. Saving through the image address (curl) for private research use was then allowed. In the original research the person later allowed downloads and screenshots from all portals into the private archive in general (22.12.2026); that is a decision each family writes into `FAMILY.md`, and it never covers uploading, confirming, messages or purchases.
- **Do not solve captchas, do not touch cookie banners**; tabs: your own tab, close at the end, do not touch other people's tabs.
- **Do not enter or save access data.**
**Control probe:** Every report carries at its head the list "nothing bought, confirmed, sent, uploaded, created".
**Observed:** 20 to 22.12.2026, throughout, in all reports; only friction: a coordinator's download instruction (refused twice, accepted twice after permission).

## Division of labour with a scarce trial subscription

**What for:** A free trial subscription has an expiry date, the agents share one account.
**How it works:** Fix the tasks beforehand as a numbered list with importance and collection; one agent per portal (a main thread holds the login and reads important images itself); the reports state for each task "NEU BELEGT / NEUE SPUR / FEHLANZEIGE mit Kontrollprobe / OFFEN (Limit)" (newly documented / new trail / negative finding with control probe / open (limit)). What an agent did not manage because of the limit stands as an OFFEN list for the next run. Finds that the main thread reads come into the report with the image.
**Observed:** 20 to 22.12.2026, repeatedly.

## Lessons that apply everywhere

- **An index is not an original; a tree is not a source.** One index attached to an entry the death date of the line above, put a film with two parishes into the wrong one, misread names in the initial letter; trees copy the line. Evidence exists only on the image.
- **Count a tree hit only once it is clear who entered it.** A family member's own entry came back as an "independent hit".
- **A date that swaps day and month of a known date is no second date.** Portals normalise formats.
- **Before every negative finding a control probe, and measure the collection limits yourself.** Collection titles name periods that are not right (limit 1910 instead of 1908, 1940 instead of 1944).
- **"Exact" finds one spelling.** Negative findings that were searched with only one spelling count as open.
- **Place and spouse as filters are weighting.** Exclusions only through year and exact name.
- **A technical failure is not a negative finding.** "Irgendwas lief schief" (something went wrong) and cut-off lists are kept as "not searched".
- **Only one agent per commercial portal, with pauses.** Searches add up across the account; MyHeritage throttles by time, not by day (45 to 90 s between search lists helped).
- **What a portal leaves visible is often already half.** Without a subscription year filters reveal years; in newspaper hits the image path shows the free original source; archive registers are partly free at the archive.
- **Every piece of new information is read on the record, including marginal notes.** Marginal notes point to the next document.
- **Living persons are left out; costs, confirmations, messages, downloads are decided by the human.**
- **What is superseded is marked, not deleted.** Statements from the time without a subscription were replaced with the trial subscription and stay as superseded.

## What remained open or contradictory

- **Nature of the MyHeritage limit.** Messages "maximales Tageslimit" (maximum daily limit; runs 1, 2 and a later one) and "Irgendwas lief schief" (other runs) occur with bundles of several agents; run 3 stayed without a message with one agent and pauses. Whether it is a daily quota, a sliding window or a rate, whether "Irgendwas lief schief" is always the limit and whether viewer search and background retrievals count too, is not proved. The run that hit the limit again after about 20 search lists does not say whether further agents were working at the time.
- **Ancestry download.** One report wrote there was "no download button"; another reported that a click on "Herunterladen" (download) was refused by the permission check. Whether and when the button appears is not clarified.
- **Ancestry trial subscription conditions.** Length of the trial phase and whether payment details are needed: noted only as a statement of the offer page, not checked.
- **Collection limits.** The limits 1910/1940/1986 were each measured once with a common name; title and measurement differ. Whether the portal now displays differently is unknown.
- **Place filter.** In one case the place filter in Ancestry with "exact" worked in the Adressbücher, in others only as weighting; the rule "filter is weighting" does not apply everywhere in the same way.
- **Second index, different completeness.** Why a candidate did not appear in the MyHeritage list as a death after the cut-off year but was at Ancestry was not clarified (index with gaps or processed differently).
- **The date format at Ancestry.** The deviating marriage day (day and month swapped against the register) was not cleared up; whether it is the same normalisation error remains conjecture.
- **Holdings.** Whether OldNews contains regional newspapers of particular states was only concluded from negative findings [conjecture].
- **Quality of large trees.** A tree of 38,000 profiles with church register extracts without a source was kept as INDIZ; its accuracy was measured only on one's own line (it was missing there), not in general.
- **Prices and offers** of 20 and 22.12.2026; they change.
