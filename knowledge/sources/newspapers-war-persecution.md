# Newspapers, address books and the sources on war, persecution and party membership in the 20th century

> Experience from a real piece of research (December 2026), generalised: it contains no details of the family it was
> learnt from. Portals and offices change their interface, prices, holdings and rules; observations therefore carry
> their date. Anyone who experiences it differently adds that here (with a date).

All observations come from sessions between 19 and 23 December 2026. Unless stated otherwise, an observation was made
once; "repeatedly" appears only where the same thing was confirmed on several days or by several queries. Portals
change: every statement about access is a snapshot, not a promise.

Grades of evidence that were used throughout in the raw notes and are taken over here: **BELEG** (documented: the
passage itself read on the image), **INDIZ** (indication: fits in at least two features, proves nothing),
**VERMUTUNG** (conjecture: a conclusion without a document), **NAMENSVETTER** (namesake: same name, ruled out or not
assigned), **negative finding** (with a control probe).

---

# Part 1: Newspapers

## ZEFYS (Staatsbibliothek zu Berlin): GDR press, image and ALTO text

**What for:** Neues Deutschland (ND, 1946–1990), Berliner Zeitung (BZ, 1945–1993), Neue Zeit (NZ, 1945–1994) as page
image and as recognised text, plus the free list of titles up to 1945 (among others Berlin daily papers, the
Spenersche Zeitung, the National-Zeitung). Good for family notices, honours, lists of decorations, district
parliaments, local news of the capital, street naming.

**Access:** Searching the GDR press ("DDR-Presse") requires logging in (library card, Google, ORCID or Shibboleth).
Image and ALTO full text, however, can be fetched without a login, also by script. The free list of titles ends in
1945; Berlin post-war papers other than the three named are not free there.

**How it works:**
- Search form (logged in): `https://zefys.staatsbibliothek-berlin.de/search/DDR-Presse/?query=…&startdate=DD.MM.YYYY&enddate=DD.MM.YYYY&sort=cron_asc&page=N`. The date filter works **only in the format `DD.MM.YYYY`**. The filter "only in picture captions" is called `text_field=images`; it really does take effect (cross-check: a technical term gave 540 hits in the text, 63 in picture captions and 22 in headlines for the same period). Proximity search works with `"first name surname"~3`.
- Page image: `https://content.staatsbibliothek-berlin.de/zefys/{identifier}-{YYYYMMDD}-{edition}-{page}-0-0/full/2400,/0/default.jpg`; recognised text: the same address ending in `.alto.xml`. Identifiers: ND `SNP2532889X`, BZ `SNP26120215`, NZ `SNP2612273X`. The edition number is mostly 0, for some volumes 1.
- Anyone who knows only a date but gets no hit through the search downloads **all pages of one day** (ALTO) and searches locally. In this way all pages of certain key dates over 45 volumes (about 3,300 pages) were evaluated for BZ, NZ and ND without using the index. That is worthwhile for anniversaries, where a commemorative notice is to be expected every year.
- **Cutting a detail out of the image:** multiply the coordinates from the ALTO (`HPOS`, `VPOS`, `WIDTH`, `HEIGHT`) by the ratio of image width to ALTO page width and fetch them as an IIIF region (`…/x,y,w,h/full/0/default.png`). The source gives at most 2400 pixels of width (`info.json`); there is no more resolution, it is a screened newspaper block.
- Whether an existing detail really comes from the stated page can be checked by partial-image search (look for the template in the page at 25 % resolution, small RMSE) and by comparing the ALTO text blocks. A byte comparison (`cmp`) shows whether an earlier filing is identical to today's retrieval.

**Pitfalls:**
- **A wrong identifier or edition returns an error message of 29 bytes with the ending `.jpg`.** Check every file with `file` before it is filed.
- **The text index covers family notices poorly**; even in the ALTO text they often appear only if one searches the page itself. A death notice that the search did not find was very much present in the ALTO of the same page.
- **Text recognition is noisy** (merged columns, swapped letters: "rn" for "m", "l" for "i"). The name variants of the search must therefore include misreadings typical of the recognition (for a short name the typical misreadings of the first letters were searched on purpose; the hits there were unrelated, but the test was necessary).
- **A hit of the search is the page, not the line.** Two words of a phrase query can stand in two different articles; the first look always goes to the page.
- **BZ and NZ have no freely accessible full-text index.** The ND search is free (see next section); for BZ and NZ one needs a login or a page-by-page look.
- **What is not in ZEFYS:** district press of the GDR (party newspapers of the districts, regional dailies), the Pioneer newspaper, youth and sports papers, BZ am Abend, West Berlin press. Many negative findings rest on these papers and therefore say nothing about the event. West Berlin press is nowhere free as full-text digitisation; it is available on microfilm in the newspaper reading rooms of the Staatsbibliothek and of the Zentral- und Landesbibliothek.

**Control probe:** Before every negative finding search for a term whose hits are already known (a family name found earlier, a known article), and one that must have thousands of hits. A search for a secondary person found the article in which the person sought appeared only in passing: **anyone who finds nothing on the main person searches for their parents, spouse and friends.**

**Filing and citation:** paper, date, page, issue number, headline, the author's mark (abbreviation at the end of the article), identifier `SNP…-YYYYMMDD-edition-page`, plus the page as a 2400-pixel image and a detail. A file-name pattern that has proved itself: `<paper abbreviation>-<YYYY-MM-DD>-S<page>_<what it is about>_<page|detail>.<extension>`.

**Observed:** 19–23 Dec 2026, repeatedly (several sessions, several kinds of access).

---

## nd-archiv.de (Neues Deutschland 1946–1990, free and scriptable)

**What for:** Full-text search in the ND to find articles, honours, obituaries, lists of decorations.

**Access:** No login; the article texts can only be read as a preview, the full text is behind a subscription wall. The page of the article can, however, be read as image and ALTO text through ZEFYS (see above).

**How it works** (the syntax is described elsewhere, here only what is additional):
- **From the hit list to the page:** the page number is not in the hit list but in the article HTML as an image link of the pattern `/pdfimgs/<year>/<running no.>_ND_<YYYY-MM-DD>_<SSS>.jpg`. From this the ZEFYS address follows directly.
- **Check the echo:** every answer repeats the search ("Ihre Suche: …", your search: …). If the echo and the hit counter are missing, the query is broken and the result is not "zero". This also applies to sister services: the search of another domain of the publisher answered "Keine Artikel" (no articles) to **every** request, even to one that must have thousands of hits: broken, not empty.
- **Search umlauts twice:** a term with an umlaut and zero hits is silently dropped in a multi-word search; also search the spelling with ae, oe, ue.
- **Weigh incidental findings:** anyone searching for a rare surname often gets a different bearer of the name (sportsman, functionary). That is not evidence; occupation, place or age must match the person sought. Even with a rare name and the right region (list of decorations of a district) it remains **INDIZ** until a second feature or a date of birth is added.

**Pitfalls:**
- From one shell the service answered "Keine Artikel" for everything, and from another environment (subagent) with real hits; in other sessions it again worked without problems from the shell. The behaviour depends on the client and is unpredictable: always do the control probe in the same session.
- Text recognition is very noisy; a negative result is an indication, not proof.
- Family notices are poorly indexed.

**Control probe:** A very common name (result: "100 oder mehr Artikel gefunden", 100 or more articles found) in the same session, plus a known find.

**Filing and citation:** article URL and page (via the image), not only the hit of the list.

**Observed:** 19–22 Dec 2026, repeatedly.

---

## Deutsches Zeitungsportal (DDB) and the image servers of the libraries behind it

**What for:** Historical newspapers up to about 1950 (depending on the title); regional papers, the Reichsanzeiger, party newspapers, the Berlin daily press into the 1940s.

**Access:** The portal's website is behind an Anubis block (proof of work), usable in the browser. The **Solr interface is open and needs no key**, unlike the general archive portal interface: `https://api.deutsche-digitale-bibliothek.de/search/index/newspaper-issues/select?q=plainpagefulltext:…`. Sorting by date is not possible.

**How it works:**
- Hit in the portal: `https://www.deutsche-digitale-bibliothek.de/newspaper/item/<ID>?issuepage=<N>`. Use the short form as the citation URL: links with the addition `-ALTO…_DDB_FULLTEXT` point to the text recognition and give 404 in the browser.
- **Full text and image by script:** `https://api.deutsche-digitale-bibliothek.de/2/items/<ID>/source/record` with `Accept: application/xml` returns the METS file, which holds the image and ALTO addresses of the providing library (Universitätsbibliothek Mannheim for the Reichsanzeiger, Friedrich-Ebert-Stiftung for the Vorwärts at 300 dpi, Universitäts- und Landesbibliothek Halle, Staatsbibliothek Berlin via the IIIF addresses). Image details from the Halle library came through the IIIF service `…/iiif-imgsrv/<…>/<x,y,w,h>/<width>,/0/default.jpg` without the Anubis block, while the image server of the viewer (`…/retrieve/…/0001.jpg`) was behind the block: the block applies to certain paths, not to the whole library.
- **Several words without quotation marks are an AND search over the whole issue**, not over the page or the paragraph. That produces thousands of hits ("family name and place name" gave 2,245 issues). The word `AND` in the search field gives 0. For persons: a phrase in quotation marks ("first name surname") and the place separately.
- `fromYear`/`toYear` do not filter reliably; instead evaluate the facet of places of distribution or the volume in the result.
- **The local paper is missing, the paper of the regional centre helps:** for a small town there was no digital local paper (control probe: search with the town's place of distribution: 0 hits, with the nearest large city: nearly 60,000). The papers of the regional centre did, however, print "Familien-Nachrichten" (family news) and provincial news with births, engagements, deaths and accidents of the surroundings. One find (death notice of a craftsman) came about only in this way.
- **Anchor date instead of name search:** where the name search yields thousands of issues, it is better to take the known date of the event (day of death from the register) and read the issues of the following days page by page (thanks of the bereaved, death notice).
- **Proximity search narrows an issue-wide search to a passage** (24 Dec 2026, once): the Solr field of the page text takes a phrase with a distance, `plainpagefulltext:("<place> <word>"~15)` (a place and a word of the matter, within 15 words of each other). It cut an AND search of 141 issues down to 7, the find among them. With `fl=plainpagefulltext` the full text comes along: a window of about 300 characters around the place name, filtered for subject words, makes a few hundred issues readable in one pass.

**Pitfalls:**
- **Fraktur, ligatures, swallowed letters.** Place names ending in -tz appear in print with a ß-like ligature ("Xyß" instead of "Xyz"); in one advertisement an abbreviated "W.'sche" had been shortened by the recognition to "'sche". The recognition then gives no hit on the name one is looking for. Read every important line on the page image; add word fragments to the search terms.
- **Merged advertisements:** the recognition merged two job advertisements standing one below the other into one, and a number of cattle was ascribed to the wrong advertiser. Check the advertisement boundaries (rule, paragraph, line break) on the image.
- **Supplements have their own page numbering.** In the citation give `issuepage` (running image page) and printed page separately; also name the supplement ("2. Beilage zu Nr. …", 2nd supplement to no. …) from the page head.
- **Do not take the date from the file name.** Two downloaded issues bore a wrong day's date (the file with one day in its name was the issue of the following day); only the page head may count. In a citation also name morning, midday or evening edition.
- **Misreadings of names from small advertisements:** the first letter of a form of address ("Frau", Mrs) can get into the index as the initial of the name.
- **A list of names without first names cannot be tied to a person.**
- **The ALTO file and the IIIF image can differ in height** (one page: 10,759 against 11,136 pixels): a cut-out placed by ALTO coordinates then sits a little off. Look at every cut-out before keeping it.

**Control probe:** A name that certainly occurs in the region (place name of the area of distribution, 177 hits) against the negative finding (the place name sought: 0). Plus a known find in the same paper and year ("the name is in the ALTO of the page and is found by the portal search").

**Filing and citation:** paper, edition (morning/evening), date, page (printed and `issuepage`), section, short portal URL, plus page image and detail. The whole issue as PDF (7 to 98 MB) does not belong in the repository; the page needed is extracted with `pdfseparate` (1–2 MB) and versioned, the issue stays local.

**Observed:** 19–23 Dec 2026, repeatedly.

---

## Reichsanzeiger (Deutscher Reichs- und Preußischer Staatsanzeiger)

**What for:** Official announcements: Aufgebote (public summonses: declaring lost documents void, excluding creditors), declarations of death, commercial register, land register matters, bankruptcies, casualty lists of the First World War, personnel news of the administration.

**Access:** Free through the Deutsches Zeitungsportal; the images are held by the Universitätsbibliothek Mannheim, partly as PDF **without a text layer** (a large issue of 24–28 pages).

**How it works:**
- Without a text layer, render every page with `pdftoppm` (100 dpi for an overview, 300 dpi for reading), enlarge finds with ImageMagick, everything in the container.
- **First clarify what kind of announcement it is.** An "Aufgebot" here is not a banns of marriage: it was a public summons for declaring lost debt instruments void, in which the family sought was only one of seven numbers. The Aufgebote appear three times verbatim at intervals of weeks, followed by the announcement of the exclusion judgment. Search all four issues.
- Look through the "Öffentlicher Anzeiger" (public advertiser) of the issue completely, not only the page of the hit; commercial register, balance sheets and the stock exchange supplement, going by the pattern of other issues, most likely contain names of merchants.

**Pitfalls:**
- **Kinship is not in the text.** From "A and B each have 300 marks to claim from C under a transfer contract" it does not follow that C is the father of A and B (brother, heir, farm successor are equally possible). Newspaper announcements name creditors, debtors, occupation, place of residence and land register sheet; kinship is **INDIZ** from common entitlement until a document names it.
- The place of the parties often contrasts with the place of the security (residence of the creditors versus land register district); record both.
- With the land register sheet (volume, sheet, date of contract) a route into the Staatsarchiv is mapped out; the printed file number and the advertisement number are the basis of citation.

**Control probe:** The negative finding holds only for the pages actually looked through. In the notes, therefore, it was recorded for each issue which page ranges were read and which (balance sheets, stock exchange section) were not.

**Filing and citation:** issue, number, date, page, advertisement number in square brackets, court, signatory; keep the four issues apart.

**Observed:** 19 Dec 2026, once.

---

## Newspapers and digitised material of other countries (Czechia, Austria, Hungary, Slovakia)

**What for:** Newspaper mentions of a man with the name sought in the interwar period in a successor state of the Habsburg monarchy.

**Access and behaviour of the portals (21 Dec 2026):**
- **Kramerius (National Library in Prague, API v5, page level only):** Search free. Full text for 1919–1930 is almost throughout **not delivered (HTTP 403, copyright protection)**; the number of hits and a short excerpt are visible. In the example only 50 of 270 hits were readable in the OCR. Diacritics are folded (the spelling without diacritics also finds the one with them). Proximity queries (name within 30 words of a place name) are possible. Anyone who wants to read the blocked pages needs the reading room.
- **ANNO (Austrian National Library):** Full-text REST; the page view answered scripts with a Cloudflare check (not bypassed). Holdings after 1919 thin (copyright periods), almost only German-language papers.
- **Arcanum (Hungarian newspapers, paid):** Without a subscription only a hit list with an excerpt. The date filter in the search line was not reliable; the facet "Jahrgang" (volume) counts. The Hungarian press writes first names, surnames and place names differently (first names in the Hungarian form, surnames in Hungarian spelling, villages under their Hungarian names); query every variant separately. An excerpt is not the page: **QUAY 1–2** (index snippet), never as evidence of a deed or a judgment.
- **DIKDA (Slovak National Library):** Search server repeatedly with server error 500 on 21 Dec 2026; announced there: from 1 Sep 2026 protected works are no longer accessible online.

**Pitfalls:**
- **The control probe must fit the negative finding.** For a Hungarian spelling a control term from a German-language portal is worthless; a negative finding in an almost purely German-language holding for a Hungarian form of a name has little probative force.
- **The phrase is missing, the word is there:** "first name" alone 495 pages, "first name surname" 0: that is a genuine negative finding for the phrase, not for the person (first name abbreviated, misspelled, set differently).
- **Criminal court reports with surname, first name and place of origin** (court day, co-defendants) are tempting, but without year of birth or occupation only **INDIZ** (common name; several bearers of the name in the district). The route to check is the court file in the Staatsarchiv, not more name searching.
- **Namesakes with a career (officer, functionary, teacher):** check closeness in time and part of the country; an officer of another army in the same area explains nothing.

**Control probe:** A place name of the region in the same portal and period (here: thousands of hits), plus a variant that is known to be in the holding.

**Filing and citation:** portal, paper, place, date, snippet verbatim, with the note "search-hit excerpt only, page not seen".

**Observed:** 21 Dec 2026, once.

---

## Full-text search in OCR newspapers: what applies to all portals

- **Fraktur and relatives of Kurrent:** s and f, ß and tz, Ch and G, rn and m, k and t, u and n can be confused. Names beginning with T appear as J (the same problem as in Kirchenbücher). Search both spellings, and in the portal word fragments instead of full names.
- **Spelling variants of places:** casualty lists and newspapers write the same place with other consonants or in the official spelling of the time (Hungarian, Austrian). The place filter works only if the place is printed as searched.
- **Also search umlauts as ae/oe/ue** and without diacritics; with Cyrillic and East Central European names mind the transliteration.
- **Hits are pages, not lines.** Even after a hit: open the image, read the line, check column boundaries.
- **Echo and hit counter:** if the echo of the search or the counter is missing, the query is broken.
- **A two-word search only checks occurrence in the same issue or on the same film**, not in the same line or on the same card.
- **Search one person under two spellings** (call name/first name, married name/birth name, abbreviations "Herm.", "H.") in separate runs.
- **Search for relatives:** parents, spouses, friends, employers.
- **Read small sets of hits completely:** 63 hits in picture captions were all read (not sampled); that permits the sentence "all 63 read, none fits" instead of "found nothing".
- **Typesetter's marks, asterisks, ciphers, box numbers** are not part of the name.
- **Abbreviation of the name in the local paper:** local papers named locally known persons only by initials ("das Anwesen des Herrn W.", the property of Mr W.). That is neither a mix-up nor a name; from the initial one must not infer the nearest family (VERMUTUNG).

---

## What advertisements and official announcements yield

- **Sale and job advertisements:** They contain: the advertiser with place, the object, extent ("mit Haus und Acker", with house and field, size in Morgen), the formula for the occasion ("veränderungshalber", owing to a change; as opposed to "Todesfalls halber", owing to a death, or "Krankheitshalber", owing to illness), a counter-deal ("gegebenenfalls gegen ein anderes Objekt zu vertauschen", if need be to be exchanged for another property). Not in them: price, condition, terms, conclusion. **An advertisement documents the intention, not the sale.** That the same advertiser is later still named as owner is a second, separate piece of evidence and the counter-finding to the intention; the connection is an obvious conclusion, not a document.
- **Repetitions:** The same advertisement in three issues or in two papers: compare verbatim, check line breaks; identical line breaks in two newspapers point to adoption from the same agency.
- **Additions to names:** "I", "II" after the name means: several farm owners of the same name in the village. The addition stands in all printings.
- **Casualty lists in newspapers** are an abridged version of the official list: "Res. Name aus Ort gefallen" (reservist, name, from place, fallen), often without first name and date of birth. The place is the **place of residence**, the district is not given; it is not the place of the deceased that one had inferred. The neighbouring line belongs to another man (see Verlustlisten).
- **Death notices** name the bereaved with a word of kinship ("von uns Kindern, Enkeln und Urenkeln", from us children, grandchildren and great-grandchildren; "Familie X, Familie Y"), place and time of burial, honours of the deceased ("Trägerin des … Ordens in Silber", bearer of the … Order in silver), home address. That is the quickest source for kinship and place of residence in the 20th century. The section ("Todes-Anzeigen" among obituaries of the trade unions) shows the social environment. The plural ("Kindern") may be a formula; the hint at further children is an open question, not a find.
- **Obituary notices after 1990:** For Berlin of the early 2000s there was no free full-text source (the publishers' portals showed only current or a few years old issues; the paging function ran through JavaScript and ignored `page=`); a negative finding here means "not reachable online", not "does not exist". The portal abschied-nehmen.de (obituary notices of regional newspapers) covers roughly from 2013, can be queried freely (`…/traueranzeigen-suche/<term>/seite-<n>`) and returns advertisement images; the bereaved are read on the image. Microfilm in the newspaper reading rooms is the route for 1990–2012; the death certificate is safer than the notice. Two limits seen on 23 Dec 2026: the portal finds only the deceased's name, **not the bereaved** (names read in known notices gave 0 hits), so a search for "the notice in which X mourns" is impossible; and a nationwide obituary portal did not carry the regional papers of one state at all (a notice known from the regional portal was missing there), so a zero there is no negative finding. Reading all notices of a small town (about 500, a hundred result pages) is feasible and was done once.
- **Gravestone and cemetery directories** (grabsteine.genealogy.net of the Verein für Computergenealogie, Find a Grave): first check whether the cemetery is recorded at all (the association lists its cemeteries by postcode area; several towns of one district were missing, 23 Dec 2026); on Find a Grave a small cemetery's memorial pages can be read completely (one cemetery, 55 pages, 23 Dec 2026). Name and dates on a gravestone photo are evidence of the stone, not of the register.
- **Selective reading instead of a list of names:** The death notice in the ND was found only through the page image because the index did not capture it: if the notice is expected as a find, read through the daily pages of the supposed date.

---

# Part 2: Address books

## Berliner Adreßbücher of the Zentral- und Landesbibliothek (ZLB)

**What for:** Place of residence, occupation and head of household 1929–1943 (digitised copies of older volumes also exist), tenants of a house, authorities, offices, firms.

**Access:** Free, no login; Solr interface, ALTO and IIIF. The collection of the Berliner Adreßbuch has the identifier `34115495_<year>`; images under `https://digital.zlb.de/viewer/image/34115495_<year>/<ORDER>/`.

**How it works:**
- **Search full text:** `POST https://digital.zlb.de/viewer/api/v1/index/query` with `PI_TOPSTRUCT:34115495_<year> AND DOCTYPE:PAGE AND FULLTEXT:<name>` returns the pages (field `ORDER` = running image number, **not the printed page**).
- **Page text:** `/viewer/api/v1/records/34115495_<year>/files/alto/<ORDER, 8 digits>.xml` (ALTO v2, text in the `CONTENT` attributes of the `<String>` elements).
- **Image detail:** `/viewer/api/v1/records/<PI>/files/images/<ORDER>.png/<x,y,w,h>/pct:100/0/default.jpg`; the page width was 2547 pixels.
- File one page with the line read on the image (detail); the ALTO line alone is only **QUAY 2**.
- **Gaps in volumes:** For some volumes there was no full text in the Solr index or no ALTO files, for others full-text files answered with HTTP 403. These gaps were not bypassed; they are "no statement". Every evaluation lists the volumes read and those not readable.
- **The street part by district** (23 Dec 2026): from about 1920 the street part lists the owner and every head of household per house, by administrative district. The structure index gives the first image of each district: `PI_TOPSTRUCT:<PI of the volume> AND DOCTYPE:DOCSTRCT` on the same index query. With it one can check whether two people of the same name lived in the same house, and read the neighbourhood.

**After 1943 there is no Berlin directory of residents for East Berlin** (only trade directories, telephone books and, for West Berlin from 1957, name and street parts). The ZLB offers the trade directories 1946–1956 and telephone books 1945–1955; the full text of individual volumes is blocked (403) or missing. Anyone looking for a dwelling in 1944–1955 must go to registration, housing office, pension, cemetery and party files (Landesarchiv, Bundesarchiv), not to address books. The absence is a **state of the sources**, not a negative finding about the person. (The statement that East Berlin had no address books for private persons comes from forum posts; the pages themselves were not retrieved.)

**Pitfalls:**
- **Fraktur OCR is weak**: first names are misread (d to b, u to n or i), street names become nonsense. The consequence: **negative findings are weak**; first names fail most often.
- **Street part versus name part:** The name part lists person, occupation, district, street and number; the street part (Teil IV, part IV) lists **all** tenants of each house (often only with initial and occupation) and marks owners. A house can be captured completely through the street part, a person through the name part. Lines in the name part that begin with "—" carry the family name of the line above: a text search for the family name does not find them. In addition read the pages with the heading line of the name block.
- **Call name versus first name:** A man with several first names is listed under his call name; anyone who searches only for the first first name does not find him. Also search the abbreviation ("P."), the call name and the second name.
- **Several bearers of the same name in the same house or street.** The occupation changes in the address book between years (Angestellter, Stereotypeur, Expedient: employee, stereotyper, dispatch clerk): either two bearers of the name lived in the house, or the entry is out of date. The street part clarifies how many tenants of the same family stood in the house.
- **Key date:** A volume gives the state of roughly the **end of the previous year** ("Jahrgang 1943 = Datenstand Ende 1942", volume 1943 = data status end of 1942). A move in the year of publication appears only in the next volume; a volume in which someone is missing does not prove his absence in the whole year.
- **District and delivery boundaries with year:** A street lay in 1929 in a different district than today; a street is assigned along its length to several post offices ("Nr. 1 bis n Postamt A, darüber Postamt B", nos. 1 to n post office A, above that post office B); the Ortsteil of 1943 is not the one of today. Always write **year and administrative state** next to the place ("1943: Ortsteil X; today: Ortsteil Y").
- **Street renamings, incorporations and renumberings** shift hits; where renumbering is possible, check across several volumes (and across trade and telephone directories) whether the same house numbers remain consistent.
- **The authorities part names only heads and offices**, not employees: the name of an employee in the labour office is not in it, and that is no statement. The authorities part was valuable for the **correct name and competence** of the office (head office, branch, territorial competence), in order then to search in personnel files.
- **Women** appear as widows or with birth names ("geb. …", née), which gives a second way into families.
- **The number of the ALTO file is not always the number of the page image** (23 Dec 2026): in one volume the ALTO file `n` held the text of image `n+1`, in another part of the same volume both matched (an offset of 0 or 1 per volume or part). A cut-out by ALTO coordinates then lands on the wrong page, and a citation by the ALTO number names the wrong page. Read the page head on the image before cutting; cite image and printed page by the image, never by the ALTO file.

**Control probe:** A known tenant of the same house number in the same year (example: found in the name part and the street part); the number of recognised lines of a page (e.g. 422 text lines) shows that the recognition ran. The block of the family name for each year is verified on 50–90 recognised lines and on the page heads (first and last headword of the page). Overall rating for Fraktur OCR: **weak to medium**.

**Filing and citation:** `Berliner Adreßbuch <year>, Teil <I–IV>, Bild <ORDER> (Druckseite <n>)` (part, image, printed page), plus URL and detail of the line read; the part (name part, street part, authorities part) is in the citation.

**Observed:** 19–23 Dec 2026, repeatedly.

---

## Address books of other cities and districts (genealogy.net, Yumpu)

**What for:** City and district address books; in practice often only individual volumes are free.

**Access:** The Verein für Computergenealogie runs DigiBib (images) and the Adressbuch project (`adressbuecher.genealogy.net`, `des.genealogy.net/<place><year>/search/index`) with finished name indexes. Further volumes are on Yumpu (images via `img.yumpu.com/<id>/<page>/1200x1700/…`, **without an index**). Gravestones and family-research portals of the association are behind an Anubis block; readable in the browser.

**How it works:**
- Index first, then read the page on the image; the index repeats errors: an index entry "surname, first name, occupation" was in print a different name with an appended "s" and a different first name. **The index does not merge spelling variants** (name and name with "s" are two names for it); search each spelling separately.
- **Clarify beforehand which volumes exist** (GenWiki category "Adressbuch für …"): for a medium-sized town only **one** volume between 1920 and 1950 was readable online, another only at the Bundesarchiv, a district address book lists only the villages, not the town. After 1945 there was mostly none.
- **Residents, house owners, trades** stand in separate parts. Women "geb. X" (née X) as widows carry the birth name. Heirs and widows as owners give hints of deaths.

**Pitfalls:** The name index records lists of names according to the spelling of the time; a page on the image is binding.

**Control probe:** The same search with a related name in the same town that must have hits (the spelling with appended "s" + town: 20 hits); a negative finding for the name sought then means "not present in the volume", not "never lived there".

**Filing and citation:** title, volume, part, page, line; for index hits keep "Index DES" and the check on the image apart.

**Observed:** 22 Dec 2026, once.

---

# Part 3: War, persecution, party

## Verlustlisten of the First World War (German Reich, Austria-Hungary)

**What for:** Fallen, wounded, missing and prisoners of the First World War; holdings 1914–1919, the Prussian, Bavarian, Saxon and Württemberg lists and the k. u. k. (imperial and royal) Verlustlisten.

**Access:** Free. The Verlustlisten index of the Verein für Computergenealogie (`des.genealogy.net`): the form `…/eingabe-verlustlisten/search/index` could be addressed **by GET with a cookie jar** (`…/search/index?lastname=…&value01=<place>&search=Search`); a request without a session returned nothing. Single hit: `…/search/show/<ID>` with a scan of the page. The lists exist twice, in the newspaper printings, in the Reichsanzeiger and in the association's capture. Austria-Hungary: subpage `…/ou1wk`.

**How it works:**
- Query every spelling separately (names and place names); the form has no wildcard for surnames and first names, only for the place (`*`). The place is compared **as a whole word** (the beginning of a word finds nothing; the name of the district town also hits the entry "Dorf, Kreisstadt" in the place field). Use the **place name as the list prints it**, not as it is called today.
- **Cap of 50 lines:** With common names ("Meyer") the form shows at most 50 lines; therefore also narrow down with place, regiment or first name. The hit count without the cap (place search for a village: 35, and 5 under a second spelling) is reliable only if it is below 50.
- Prussian lists print the **date of birth only in the second half of the war** (from about list 250); early reports (1914) carry none. From the end of 1917 the lists are alphabetical.
- **Austria-Hungary:** The home place is given in the official language of the time; a Slovak village appears under its Hungarian name (the place also changes with administrative reforms, e.g. 1907). The home-place filter works only with that spelling; control probe: names of other inhabitants of the same village (from a Heimatbuch, local history book) must appear under this place name.
- Through the names of the neighbours in a list (company, regiment, village) regiments and reservist year groups can be recognised; a man from the district town in the same regiment as a man from the village: **that does not make the man a villager** (in this way a fallen man was wrongly assigned to the village because the line before carried the place name).

**Pitfalls:**
- **The neighbouring line:** Place and addition stand after the respective name, not after the line before. Example of the mechanism: "Res. A aus X leicht verw. Res. B aus Y gefallen" (reservist A from X slightly wounded, reservist B from Y fallen): Y belongs to B, not to A; in the filing a file name "Res-B-X" was wrong.
- **The index has gaps:** A name present in the printed list was missing in the index; a control name from the same list was indexed. A negative index result does not rule out the print.
- **Rule out namesakes** through regiment, age, place of residence, time of death ("not the one sought: fell in a different year of the war than the one sought according to Kirchenbuch and list with date of birth").
- Verlustlisten contain only cases up to 1919.
- The entry gives the **time of the report**, not of the death: a date of death in the list may lie days to months after the Kirchenbuch entry.
- Always read scans back; check the date of birth of the list against the second source (Taufe): in the example it matched exactly.

**Control probe:** A name certainly present in the same area is found and the scan read; with a place filter also a second spelling of the place. After the check with the place, "no name X in the places A, B, C" is good, with reservations.

**Filing and citation:** country, list number, issue and date, page, regiment, company, line verbatim; ID and URL of the index.

**Observed:** 19–22 Dec 2026, repeatedly.

---

## Kriegerdenkmäler (war memorials), Gedenkbücher (books of remembrance), Heimatbücher (Denkmalprojekt and others)

**What for:** Fallen and victims on memorials and plaques; lists of victims in Heimatbücher of the communities of expellees; collective graves at camp sites.

**Access:** `denkmalprojekt.org` is plain HTML, free, sorted by place; the static index (`…/covers_de/d_<country>.htm`) suffices; the project's full-text search (`search.pl`) and a second index page were blocked or not used. Photos on the site are protected by copyright (only private and non-commercial use with source); do not use photos from the site in publications, use your own photos or Wikimedia Commons instead (no photo there: check against the category tree).

**How it works:** Read the pages of the family's places, of the neighbouring villages and of the garrison town. Note the places read and the control probes.

**Pitfalls:**
- **Transcriptions contain misreadings.** A name beginning with T is transcribed as J, a first name is missing, a whole surname reads "undeutlich" (illegible). On the stone one spelling stands, in the register another (vowels and consonants shifted): search both spellings. **The stone itself is the evidence, the transcription the pointer.**
- **Memorials are incomplete:** On the memorial of one village six names were legible, according to "another source" twelve men fell, the Verlustlisten name eight dead: the difference is the gap, not a contradiction.
- **Memorials of places other than the place of residence:** The memorial of the town where the man served or died, and the collective-grave plaque at the camp site (civilian and camp victims mixed, only name and age) are separate hits. **Name and age without a date are INDIZ**; a rare name and exact age make it strong, but not evidence.
- **Absence from the index is absence of the page**, not of the memorial: the project does not know every village. A negative finding here is a statement about the project.
- **Heimatbuch lists in the Denkmalprojekt are partial transcriptions** (here only fallen and "Opfer der Partisanen", victims of the partisans, no concentration-camp deportees): a list that carries only one category says nothing about the other.
- **Plaques and Gedenkbuch pages of different sponsorship have their own criteria.** A municipal memorial page of the anti-fascist association listed, under "für die Freiheit gaben sie ihr Leben" (they gave their lives for freedom), men who according to the tradition of the local history are among those who returned or among the dead; the local history of the same municipality writes: "die Mehrzahl kehrte nach dem Krieg zurück" (the majority returned after the war). A memorial list is a pointer, not a death certificate.
- The name plaques of a concentration-camp memorial stood on the web only as embedded data, not legible in the page text: **not findable is not the same as not present**.

**Control probe:** A known name of the same memorial is found in the saved page; for places without a page: control probe on a page that exists.

**Filing and citation:** page URL, date of transcription and editor according to the page, name verbatim as printed, source of the list on the page; photo only with permission.

**Observed:** 20–21 Dec 2026, once.

---

## Volksbund Gräbersuche (grave search), DRK-Suchdienst (Red Cross tracing service), Deutsche Dienststelle (WASt)

**What for:** War dead and missing of both world wars (Volksbund: about 5.4 million names, "etwa 450.000 Namen folgen noch", about 450,000 names still to follow); members of the Wehrmacht (WASt); missing and prisoners by unit (DRK Vermisstenbildlisten, picture lists of the missing).

**Access:**
- **Volksbund:** Pure POST form (TYPO3, no link to a results page, no programming interface). Fields on the person sought: first name (`*` as wildcard), surname, date of birth, place of birth (`*` allowed), date of death or going missing; mandatory: first name, surname **or** place of birth. Single hit as `…/graebersuche-online/detail/<ID>` with rank, place of death, grave location ("Grab, nicht geborgen, Gedenkbuch …", grave, not recovered, book of remembrance …). Whether a second form asks for the enquirer's details (salutation, name, address, e-mail) was stated **contradictorily** in the notes (see open points). The research request form for names not recorded asks for one's own details; it was not filled in. The queries typed on the screen were made by the family member himself or herself.
- **DRK-Suchdienst (Vermisstenbildlisten):** Search **only** by Feldpostnummer (field post number), camp number or camp location, unit address, **not** by name. Not usable without a unit.
- **WASt/Deutsche Dienststelle:** written request for information about members of the Wehrmacht, proof of kinship; free of charge for relatives (one case without proof of exemption from charges in the notes: check again). The Verlustkartei for the First World War is also there. Waffen-SS cards are in the Bundesarchiv.
- **Military archives of the state of origin** (e.g. the Military Archive of Slovakia): Stammblätter (personal record sheets) by year group at different places; written request with proof of kinship.

**How it works:** Write prepared queries beforehand as a table (first name, surname and variants, date of birth, place of birth, date of death) together with fallback variants (surname with a wildcard such as `M*er`, place of birth empty, place of birth with a wildcard). The control probe of the logic: take along one case where **no** hit is to be expected.

**Pitfalls:**
- **Places of birth are patchy:** Anyone who searches only with place of birth overlooks all records without a place. Continue searching with a first-name wildcard (`Joh*`) and surname and filter lines by age (58 hits read completely).
- **Date of going missing 01.01.1945** and similar key dates are collective dates, not a day of death.
- **First World War graves** are rarely recorded (Eastern Front without cemetery care); the statement "no hit" is weaker there than for the Second World War.
- **Concentration-camp victims are not "Kriegstote" (war dead) of the classic record**; absence says little.
- A man who was "verschollen im Krieg" (missing in the war) and never came back: hit lists give **candidates by age, region, occupation**. Several bearers of the name in the same region: no assignment without an additional feature (father's first name, date of birth, declaration of death); enter as "NEUE SPUR, nicht zugeordnet" (new lead, not assigned). **A Todeserklärung** (declaration of death; Amtsgericht, 1950s) in the Staatsarchiv names date of birth and wife and decides.

**Control probe:** The same search with the name that must have hits (name A + place of birth: 4 hits; name B + place of birth: "Die Recherche war leider erfolglos", the search was unfortunately unsuccessful): only the control confirms that "unsuccessful" is due not to the form but to the name.

**Filing and citation:** detail page (URL with ID), name, date and place of birth, date of death and going missing, place, rank, grave location, date of the query.

**Observed:** 20–22 Dec 2026, once per day.

---

## Arolsen Archives (online archive, holdings of the camps, card indexes, transport lists)

**What for:** Prisoner records of all camps (admission books, index cards, notices of change, transport lists, books of the dead), forced labour, displaced persons, the card index of the Reichsvereinigung der Juden (Reich Association of Jews), euthanasia institutions, the Berlin war-victims card index; total holdings: 43 million records.

**Access:** Free of charge, no login. The web interface `collections.arolsen-archives.org` (Angular SPA) answered mostly HTTP 503 on several days (on one day 25 of 25 attempts failed, also for static files). Enquiries by relatives are free of charge.

**How it works: the open backend service** (`https://collections-server.arolsen-archives.org/ITS-WS.asmx/<method>`, POST with JSON). The method names are in the lazy chunks of the Angular app (`1-es2015.*.js`, `2-es2015.*.js`, `9-es2015.*.js`).

| Method | Input | Result |
|---|---|---|
| `GetTreeNodeByDocId` | `{"id":"<DocID>"}` | holdings node (DescId) |
| `GetArchiveInfo` | `{"descId":N,"level":1,"lang":"en"}` | title, reference code, extent |
| `GetPersonListByDocId` | `{"lang":"en","docId":"<DocID>"}` | all indexed persons of this sheet (`LastName`, `FirstName`, `Dob`, `PlaceBirth`, `PrisonerNumber`, `Date_of_decease`) |
| `GetFileByObj` | `{"objId":N,"lang":"en"}` | image URLs of a document or a whole file |
| `GetFileByParent` | `{"parentId":DescId,"rowNum":0/180/360,"lang":"en"}` | all sheets of a folder |
| `BuildQueryGlobalForAngular`, then `GetCount`, `GetPersonList` | see below | name search |

- **Name search (state of 22 Dec 2026):** Within **one cookie session** three calls run in sequence: `BuildQueryGlobalForAngular` with `{"uniqueId":"<GUID>","lang":"en","archiveIds":[],"strSearch":"name place","synSearch":true}` (**`archiveIds` as an array**, not as a string), `GetCount` with `{"uniqueId":…,"lang":"en","searchType":"person","useFilter":false}`, `GetPersonList` with `{"uniqueId":…,"lang":"en","rowNum":0,"orderBy":"LastName","orderType":"asc"}`. Several words act as AND over name and place. **Without a cookie jar `GetCount` always returns the total number of the database** (43,458,172), and `GetPersonList` returns `[]`: that looked like a failed search index, but was a missing session. On earlier days the index was therefore wrongly taken to have failed.
- **Cap:** An old holding of 1,000 rows was cut off at the cap (statement unusable); lists of 705 or 411 rows were below it and are complete. Before any statement "complete", check whether the row count is exactly 1,000.
- **Images:** The address is in the field `image` (replace backslashes with slashes). Paths with `/G/SIMS/` and `/V/Ous_partitions/` delivered, paths with `/H/Ous_partitions/…/@Maint/` hung without a response (timeout, no 404); in the course of one day the image server failed completely, in the evening it ran again. **Make all calls with retries and growing pauses**: the service rarely answers on the first attempt, mostly on the third.
- **A whole file** is fetched with `GetFileByObj` on the **file DocID** (not on the image folder); that returns all images at once (e.g. 16).
- **Going through a whole folder completely:** `GetArchiveInfo` on the DescId (title, number of images) → `GetFileByParent` with `rowNum` 0, 180, 360, … until the page is shorter than 180, keeping only hits with `descId == <folder>` → `GetPersonListByDocId` per document → filter locally for name fragments (word fragments in several spellings, with umlaut and transcription, not full names). The DescIds of neighbouring folders of a series are consecutive (by date ranges).

**How a bundle is looked through completely** (examples: an admission book with a few hundred sheets and over ten thousand rows; several months of notices of change of a main camp with about a thousand documents and tens of thousands of rows):
1. Record holding, series and folder with title, period and number of images.
2. Query every document individually and load it into a table. Count rows, documents, images and state them in the note.
3. Filter for word fragments and OCR variants; also the place of origin in all spellings (Czech, German, Hungarian, camp spelling) as a search of its own.
4. **Control probe with neighbours:** The prisoner numbers show a cohort. The neighbours of those sought on the admission list were searched (adjacent numbers, same place of origin); they must appear in the **later** folders if the series covers this cohort. All neighbours were there, those sought were not: that makes the negative finding reliable. On the sheet itself there was also a death note for another prisoner: the dead are recorded in the source.
5. Read the neighbours found: they give dates of death of fellow prisoners (a find beyond the negative finding).
6. Write the **residual reservation** explicitly: reports that carry only numbers without names fall through the grid; transfers to outlying work parties are not departures.

**Pitfalls:**
- **A database row is not the card.** Before any textual statement ("murdered", date of death) read the card on the image. The rows almost never show a date of death: in a selection of 411 rows `Date_of_decease` was empty in **all**; that means "not recorded", not "was alive".
- **Place of birth empty in almost two thirds of the rows** (264 of 411): an evaluation by place of origin holds only for the rows with a place.
- **Same person, different spelling:** first name once Germanised, once Slavic, two different years of birth on two cards: the same **prisoner number** on a cash order and on the admission book is the hard evidence that both rows are one person. Consecutive numbers mean simultaneous admission.
- **Different cards, different events:** departure from camp A (stamp), arrival in camp B (personnel card, effects card), report in the notice of change (the day after): the dates differ by one to two days and are not "contradictory" but different points in time. Keep them apart in the filing and do not merge the day of transport.
- **The web interface cannot deliver individual image-server partitions:** keep URL lists for later.
- **A name search via synSearch ("synonymous spelling") returns more rows than an exact search.**
- **Euthanasia victims:** Anyone searching "name + place name" gets as first hits victims of a killing institution at the place who came from all over Germany: **no local connection** to the family.
- **Displaced-persons card indexes:** Volksdeutsche were mostly not registered as DPs in 1945; a missing DP entry speaks for nothing.
- **The book of the dead of a memorial site** returned HTTP 429 (Retry-After 30 s) even after it had expired: the server blocks automated access; open it in the browser. Such a book is, by the memorial's own statement, only part of those who died: a negative finding there proves little even when it can be read.

**Control probe:** At least three: (1) the known names are found, (2) a very common name returns a plausible number (not 0, not the total), (3) the neighbours of those sought are in the following folders.

**Filing and citation:** holding (reference code), series, folder/DescId, DocID, image number, card type, prisoner number; file the card as an image; transcribe stamps and handwriting verbatim, put anything uncertain in `[?]`.

**Observed:** 19–22 Dec 2026, repeatedly; the behaviour of the service changed from day to day.

---

## Reading camp files: card types, abbreviations, limits

**What for:** Deriving occupation, marital status, home address, transfers, infirmary times and work assignment from prisoner files.

**How it works** (what the cards of a concentration camp yield):
- **Zugangsbuch** (admission book; number block, place of origin as "V.D." for Volksdeutsche or another note) and **Schreibstubenkarte** (clerk's-office card): occupation, home address (house number in the village), date of admission, departure with stamp (destination), at the end a **four-part formula "marital status, number of children, religion, ethnic affiliation"** (e.g. "v., <number>., ohne, VD"). The third position is religion; "ohne" means "without denomination" and was at first misread as "without previous convictions". The house number of the village serves for comparison with census forms.
- **Häftlings-Personal-Karte** (prisoner personal card): wife, number of children, home address, reason for custody ("<category> <nationality>"), which office transferred him, physical features, languages. The **Effektenkarte** (effects card) names the wife and the date of delivery once more.
- **Revierkarte and Krankenkarte** (infirmary card and sick card): day of admission and discharge, findings (diagnosis, vaccinations against typhus and dysentery), sick reports: points in time at which the prisoner demonstrably lived.
- **Arbeitskarte** (work card): occupation, **"FA" = Facharbeiter (skilled worker)**, **Kdo** (Kommando, work party), followed by a fraction-like date and a number or an abbreviation for the outlying work party (abbreviated place name with umlaut; the reading "ö" versus "ü" is decided by the context). The glossary of the Arolsen Archives (eguide) explains "FA" and "Kdo"; the **list of Kommando numbers** in it dates from 1943 and is **not secured** for 1945.
- **File cover with checklist:** The documents present are ticked. The box "Todesmeldung" (death report) is empty: the camp recorded neither death nor release. That is a finding, but **not proof of survival**.
- **Veränderungsmeldungen** (notices of change): date, "Stärke am … abends" (strength on … in the evening), arrivals and **departures** (by category such as "Politisch"), with number, name, date of birth, place of assignment (outlying-camp abbreviation) and **cross with date of death** (`+ T.M`). A supplementary list names transport marks ("S" = outlying camp, letters for transports); anyone who carries **no** mark stayed in the main camp according to the legend ("Die in den Transportlisten nicht Genannten sind noch im Zeltlager", those not named in the transport lists are still in the tent camp).
- **Transport lists, Kassenanweisungen (cash orders, prisoners' money):** Reachable only as a database row if the image partition fails; the rows link numbers of different camps.
- **Berliner Kriegsopferkartei (Berlin war-victims card index):** Post-war printed-form cards (name, birthday, occupation, camp, number, nationality, "eingel. DD.MM.YY (Polit.)", admitted on …, political). They show the **reason for custody recorded by the camp**, not the reason for the arrest.
- **Reichsvereinigung der Juden in Deutschland (Zählkarte für Zuzug, Fortzug, Sterbefall, counting card for arrival, departure, death):** A woman with birth name and place of birth appears as a death; whether she was regarded as Jewish or lived in a "Mischehe" (mixed marriage) is not on the card.
- **Outlying work party:** The transfer to an outlying work party of the main camp is **not a departure**: the prisoner remained on the strength report of the main camp and is therefore missing in the departure lists. That explains a negative finding in departure lists without difficulty, without saying anything about survival or death.

**Pitfalls:**
- Memorial-site pages about outlying work parties give figures that can contradict each other (number of dead, time of evacuation). The original of the prisoner list of the Stadtarchiv decides, not the summary (see the section "Search-engine summaries").
- The **registration cards (Meldekarten) of a Stadtarchiv** are post-war registrations: if a page names them as a source, it is **not** to be concluded that the person survived.
- **Reading the handwriting:** Put every word in `[?]` when uncertain (month digit 2 or 3 on a card remained open).
- Take **date and place of the transfer** from the cards themselves, not from the file name of the scan.

**Control probe:** The same source records dead among neighbours (death note on the same sheet); so a death of those sought would be recorded there.

**Filing and citation:** card type, camp, prisoner number, DocID, image; wording of stamps and handwriting; record differing dates separately.

**Observed:** 19–20 Dec 2026.

---

## Party card indexes: NSDAP Zentralkartei and Ortsgruppenkartei (NARA, Bundesarchiv)

**What for:** Membership of the NSDAP: entry, membership number, occupation, dwelling, local group, notes on death, resignation, expulsion.

**Access:** The copy of the card indexes is held by the US National Archives (NARA, series 12044361; A3340 MFKL = Zentralkartei (central card index), MFOK = Ortsgruppenkartei (local-group card index)) and is **free, no login**, also as AWS Open Data with OCR. The Bundesarchiv has digitised the card index (holding R 9361, Zentralkartei and Gaukartei, 12.7 million cards) completely since 2016 but **does not make it available online because of closure periods**, only in the reading room in Berlin-Lichterfelde.

**How it works:**
- Image URL: `https://catalog.archives.gov/medialz/dc-metro/rg-242/12044361/A3340-MFKL/A3340-MFKL-<film>/A3340-MFKL-<film>-<image, 5 digits>.tif` (or `A3340-MFOK`); about 13–16 MB per image, convert to PNG and crop with ImageMagick. The image number corresponds to the page number in the film margin.
- **Which film?** The series search (`proxy/records/search?q=<film number>&ancestorNaId=12044361`) returns the naId of a film; the leader (`extractedText/<naId>?page=1&limit=6`) names the first name in "von:" (from:). With that, every stretch of names can be narrowed down in two to four queries. Then load the whole film as text and filter locally (Go scraper, 2–4 parallel downloads).
- **Read cards on the image**, not only the OCR text. The Zentralkartei has one card per page, the Ortsgruppenkartei two; two cards of the same person confirm each other. Two cards on one image: the text recognition saw only one.

**Pitfalls:**
- **12–28 % of the images of every film have no text recognition** (per film 600–800 of nearly 3,000 images without text were counted). The card sought can be among these images: **negative finding only for the legible images**. The text recognition often writes the place of the dwelling only as "B."; therefore also filter by Gau.
- **Handwriting:** A first name was read differently in the index than on the image (Kurrent) and an occupation remained empty in the index. A membership number was missing in the OCR.
- **Notes** were misread by the OCR: an "Ausschluss" (expulsion; with file number of the party court and date) became in the notes an "Austritt" (resignation) with a year that was in truth a running number. The number after the slash in "lt. Gau M.JJ/Nr." (according to Gau M.YY/no.) is a **running list number, not a year**; "M.JJ" presumably means month and year. A cross in the margin or the death rune (Y rune splayed downwards) means died; "Ausgetr." means resigned or struck off. The resolutions of the abbreviations are a **reading, not evidence from a manual**.
- **Membership numbers in a block** (20 numbers, entry on the same day) show a wave of entries (here a key date on which a whole local group was admitted), **not kinship**. Do not compare house numbers of the card with house numbers of other sources.
- **Two dates on the card:** that of the application and that of the admission ("beantragt" against "Aufn.", applied for against admitted).
- **Parents and wives are not on the card**; the cards do not help with the question of kinship. Anyone who is not in the card index (say a farmer in middle age) is thereby neither related nor not related.
- **Anyone born after 1925 was eligible for admission in 1944 at the latest**: the chance of a membership is small; caution in interpreting a negative finding.
- **The copy shows only the front sides.** Party court files (expulsion) and membership files are in the Bundesarchiv (R 9361-II, -IX).

**Control probe:** The same filtering finds cards of the same Gau from other places and the same names in film and Zentralkartei; the double card of the local index confirms the central card.

**Filing and citation:** series, film, image, card verbatim (name, occupation, date and place of birth, number, date of admission, dwelling, local group, Gau, notes), detail as PNG.

**Observed:** 20–22 Dec 2026, repeatedly.

---

## Landesarchiv finding aid, files of the persecuted (VdN/OdF) and what a "0 hits" means there

**What for:** Files of the Hauptausschuss Opfer des Faschismus und Verfolgte des Naziregimes (OdF/VdN; main committee for victims of fascism and persecutees of the Nazi regime) in the Landesarchiv Berlin: questionnaire with curriculum vitae, sometimes passport photo, periods of imprisonment, pensions, honours, death notice; plus a card index from 1945 (the card index is incomplete, not every card has a file; on moving away the file was handed on and the card remained).

**Access:** The finding aid of the Landesarchiv can be queried by cookie session (search forms by HTTP, no login). Inspection of the files: e-mail to the archive, application for shortening of the closure period, reading room with booking; several hundred files blocked under § 8 ArchGB.

**Pitfalls:**
- **Individual files are not catalogued online** (`lists.php` for the holding: "Verzeichnungseinheiten (0)", catalogue units (0)), although the holding comprises 32,000 files. All full-text searches (hundreds of hits for the name) produce **no** hit in this holding. **Control probe:** the same call for another holding returns 24 units: the query works, **the files are not recorded**. Result: "not ascertainable", not "no file".
- **Competence after 1948:** Recognition applied until the split of the city administration to the whole of Berlin, afterwards to East Berlin; a West Berlin persecutee would have been handled by the compensation authority and the Wiedergutmachungsämter (restitution offices).
- **Pension files were destroyed three years after death** (agreement with the pension insurance); maintenance files remained.
- **Cremation books** of a crematorium are not recorded in the finding aid (0 hits, control probe: another word returns hits); they are with the operator.
- State archives in the east (Brandenburgisches Landeshauptarchiv) answered with HTTP 403.

**Filing and citation:** holding with signature, finding-aid ID, date of the query; application as a suggestion, not as evidence.

**Observed:** 19–20 Dec 2026, once.

---

## Honours, lists of decorations, street names: local and political traces

- **Lists of decorations in the GDR press** (state holidays, 1 May, Tag der Republik) give name and function (office, occupational group, place). The **function in the author's note** of an article of the same time supplements them. Together with occupation, place of residence, publisher, family tradition this gives a **strong INDIZ, but no evidence** as long as a date of birth is missing: **the name was common** (at least four further bearers of the name among the 17 ND hits).
- **Refute machine-made links to persons:** The Deutsche Nationalbibliothek had automatically linked a title with a GND number; the number belonged to another man (shown via `lobid.org/gnd/search?q=preferredName:"Name, Vorname"&format=json`). Catalogues are not proofs of identity.
- **Archive holdings with names of family members** (e.g. a small Nachlass in a specialist archive, via the SRU interface of the catalogue with `recordSchema=MARC21-xml` and `tit="…"`) name relatives in the "contains" note: that is archival evidence of kinship; in the schema `oai_dc` the note is missing. Tables of contents for titles are at `d-nb.info/<IDN>/04` as PDF.
- **Street namings:** The press report of the naming often gives no first name and describes the honoured person only in general terms; the wording fits dozens of persons. Street-name lexicons and Kauperts (Wayback) give only the date and the report; the **council resolution in the Landesarchiv** (draft resolution) decides. A street name is a trace: naming and later renaming are in the official gazette and the press.
- **Lists of honour:** A name in a longer list of "Ehrenbürger" (honorary citizens) without first name is **INDIZ (strong)** if the context (occasion, role of the person) fits. Control probe: the official list of honorary citizens of the city does not carry this honour: a second list, the legal standing of the honour is open.
- **Contemporary party newspapers** (Vorwärts, digitised via the Friedrich-Ebert-Stiftung, 300 dpi) name speakers and meeting places of the branches: speaker "Gen. Name" (Genosse, comrade) in a quarter gives area of residence and activity, but without first name only INDIZ. **Trade-union lists of candidates** often show namesakes of other occupations.

---

# Part 4: Ways of working

## Turning a negative full-text search into a reliable finding

A "found nothing" becomes a finding only when **all** of the following questions are answered. In the notes every negative finding was kept in a table with the columns *search, result, control probe, assessment*; the assessments ranged from **good** through **weak to medium** to **no statement**.

1. **Is the query broken?** Echo of the search, hit counter, a term with thousands of hits in the same session. A broken query and a failed search (503, 429, 403, JSON error) are "no statement". Blocked areas (bot blocks, 403) were not bypassed and were reported as a gap.
2. **Does the holding cover the time, the place, the papers?** No local paper, 1923 and 1939 without full text, district press not digital, Volksdeutsche not in the DP card indexes, outlying work parties not in departure lists: the absence is due to the holding, not to the person.
3. **Is the hit list complete?** 1,000 rows = cap, 50 rows = cap, "100 or more" = cut off; page count against hit count; count images without text recognition.
4. **Is the control probe of the same kind?** Same portal, same period, same language and spelling. A positive test in a foreign-language holding says nothing about the spelling sought. Best control: **a known hit of the same source** (a second person of the same group, a neighbour in the number sequence, an earlier find).
5. **Were spelling variants searched?** Kurrent and Fraktur misreadings, umlauts, deviating place spellings, call name, birth name, Hungarian or Slavic form, abbreviation of the first name. The "exact" switch of a database may exclude precisely the variant that is in the index.
6. **How is the result worded?** "In X documents (Y rows) no hit; reservation: Z". Examples of well-worded findings: "The whole admission book (all its sheets) contains exactly four persons with this surname: the four known ones." "Up to the day before liberation no death, release or transfer is recorded anywhere; that does not mean that they survived, because outlying work parties are not departures."
7. **What follows for the hypothesis?** A negative finding refutes a tradition only if the source would necessarily have to record the event; otherwise it stays open.

**Grading** (taken over from the notes): *good* with a complete holding, positive control and a structurally fitting source; *weak to medium* with Fraktur OCR or incomplete recognition; *weak* with handwritten indexes in low resolution; *no statement* with blocked or failed sources.

---

## Checking summaries by search engines and AI against the original text

A case from the research: The page of a Stadtarchiv with the annotated prisoner list of an outlying work party could not be fetched automatically (HTTP 403). **Four summaries by a search engine** served as a substitute. They contradicted each other: once one of the two men sought was "sent back and presumably did not survive", once the other; a third spoke of a note "survived" for someone, the fourth of a high death rate. On this basis a report was written that ended with the sentence that one of the men had "very probably" survived because a descendant had written to the archive decades later. **The archive's original text said the opposite:** the family had never heard of them again; one had to assume that both had come to their deaths. The report was given a note of being superseded (ÜBERHOLT; the original version was left standing, the correction is at the top).

Rules drawn from it:
- **A summary is a pointer, not a quotation.** Where several summaries contradict each other, none of them is a source. Open the original in the browser (if the page returns 403 to scripts, it works in the browser) and take over **the sentence verbatim**.
- **Data derived from a summary** (names, assignments, sources of the page) are to be marked expressly as "from summary"; their numbers and dates of birth were partly swapped.
- **From the existence of descendants or later letters no survival follows:** A grandson can descend from survivors of a period or only know the story.
- **Registration cards and the like** (post-war registrations) are no indication of presence during the war if the page names them only as a source.
- **Other web pages (memorial sites, municipal pages) can contradict the original:** A memorial-site page reported that no prisoner had died in the outlying work party; the original of the list named nearly half as not transmitted or come to their deaths. Record both in the note and mark which is the original (and that the figures do not count the same thing).
- **Copies on other sites** (private archive with a certificate error) are not the original; some of them confused numbers and dates of birth.
- **Superseding one's own earlier statement** is normal: notes of being superseded (ÜBERHOLT) with date and place of finding, not silent changes.

---

## Checking identity of names: namesakes, famous person, family legend

**1. The name alone is not a feature.** The threshold in the notes: **two independent features** (name + place + time, name + occupation, name + date of birth) for INDIZ; one feature (year of birth, birthday, place name) was in several cases only chance (two obituary notices with a matching year of birth, but wrong year of death and place).

**2. Actively rule out namesakes and record them.** Every namesake gets an entry ("same name, different regiment, fell in 1914, with age and parents"; "same first name and surname, different place of residence and birth, convicted of tax fraud"). That protects future editors from confusion. Criteria: regiment, age, place of residence, occupation, time of death, first names in full, same section.

**3. A prominent person of the same name or in the tradition** (as guest, hero, victim, manufacturer) is checked in this way:
1. **Record exactly what is told, by whom, and when for the first time.** The tradition changes: one version was replaced after a conversation with the family by another (different occasion, different role of the family). Note every variant with date and narrator.
2. **Rough plausibility via dates of life:** If the famous person died before the alleged participant was born or of age, the story cannot be true as told. A shift of generation (to the parents instead of the children) is a typical pattern; it proves nothing.
3. **Chronology of the famous person with evidence** (where they were when; letters, memories of those involved), with places that make the tradition possible.
4. **Search the literature for the names of those involved:** full texts (Internet Archive, OAPEN, volumes of periodicals) with control probes: the name of a securely named host must be found; the name of the family is not found: neither evidenced nor refuted. Books that can only be borrowed are no statement (list "not searchable" separately).
5. **Primary sources of the time** (letter, newspaper article, press texts, memorial plaques) and **press of the following decades** (commemorative articles on anniversaries: all pages of these days searched locally): they name quarters, but not always names.
6. **Check the wandering legend:** The motif "the famous person was with us and left something behind" appears in films, screenplays and memoir literature and can have shaped family stories. That is back-projection as a possibility; its frequency in families was **not** evidenced.
7. **What could decide:** memoirs of contemporary witnesses (page numbers), Nachlässe (personal papers), curriculum vitae of the person involved in a file (affiliations at the time of the event), the address book of the year, memorial plaque, conversation with the family, objects only with a statement of provenance (without it they prove nothing), dating questions to specialist museums.
8. **Wording:** "It is told …", "Evidenced is …", "Open is …". The family's self-image is preserved as a finding in its own right, even if the story is not true.

**4. Identity of name with a famous person without kinship** (e.g. a researcher or holder of an order of the same name): With hits in specialist databases (Crossref, PubMed) first check the co-authors and institution and compare them with the curriculum vitae of the person sought. The evidence for "was still alive" can come from documents that have nothing to do with the family (two specialist texts with dates: co-author alive in June of one year, a year later "in Andenken an …" (in memory of …) → window of death).

**5. Two-source rule for official honours:** An official list (honorary citizens, medals) and the press must agree; if the honour is missing in the official list, its legal nature is open.

---

## Filing, citation and quality control for newspaper and archive finds

- **The page, not only the detail:** A whole page (1–2 MB) and a detail; the whole issue (7–98 MB) stays local. If a PDF has no text layer, add the file-name suffix `_OHNE-TEXTEBENE` (without text layer).
- **The file name is not the reading.** File names and notes came from earlier readings and were wrong (date, name, place): "the image counts". If the image deviates, note the difference at the object and keep it in the error log.
- **Transcription:** wording verbatim (Fraktur in ordinary type), line breaks as in the print, anything uncertain in `[?]`, anything illegible in `[unleserlich]`, typesetter's marks named as such, resolutions of abbreviations as "my reading".
- **Place of finding so exact that a third party finds the line:** paper, edition, date, page (printed page and image page), column, section, portal URL (short form), page head as evidence of the date.
- **Compare several printings:** verbatim or deviating; a third version in another paper as a counter-check of the reading.
- **Name all pages looked through** (e.g. "all 20 pages of no. 37 looked through") so that a later negative finding can be weighted.
- **Report corrections of errors at once:** Dozens of older readings had to be corrected after the check on the image (wrong advertiser through merging of columns, "Austritt" instead of "Ausschluss", wrong day of an incident through comparing the report with the statement of the weekday; a box said "Thursday", the Thursday newspaper already reported the incident with a dateline of Wednesday).
- **Mind the dateline and date of a report:** The dateline ("<place>, <day>. <month>") is the date of dispatch, not of publication.
- **Cross-check the weekday:** Date and weekday in the newspaper together give a plausibility check.
- **Notes for orders:** Prepare archive enquiries (finding aid, index card, file) with name, date of birth, date of death, holding, reference to descendants and a precautionary application for shortening of the closure period.

---

## Lessons that apply everywhere

- **Before every negative finding a control probe in the same session:** very common term, known find, neighbour of the person sought. A defective service answers "zero" just like an empty source (mechanism: search without a search-button field, without a cookie session, truncated answer, failed index).
- **Read the echo and counter of the query.** If they are missing, the query is broken.
- **Hits are pages; read the line on the image.** Recognition errors (Fraktur, merged columns, swallowed initial letters) change the sense; check advertisement boundaries and neighbouring lines.
- **The neighbouring line does not belong to the person sought** (Verlustliste, memorial plaque, index day of death of the line above).
- **Date from the page head, not from the file name;** name the morning or evening edition.
- **An advertisement documents the intention, a death notice the kinship, an Aufgebot the creditor, not the family relationship.** Extract what is printed, not what one expects.
- **Anyone who does not find the main person searches for the mother, the spouse, the girlfriend, the employer.**
- **Paper of the centre instead of the local paper:** If the local newspaper is missing, search the newspapers of the regional centre (family news of the surroundings).
- **Go through a whole folder completely,** do not trust the name search; count rows, documents and images; neighbours of the cohort as a control.
- **Outlying work party, collective transport, transfer are not a "departure":** A departure list can record a man only if he left the camp.
- **Rows of a database are not the card.** Before statements about death, reason for custody, occupation read the card on the image.
- **A summary (search engine, AI) is not a quotation;** if summaries contradict each other, only the original text in the browser counts. From the existence of descendants no survival follows.
- **Blocked sources are not bypassed** (bot block, 403, 429, subscription); they are noted as a gap and as an enquiry. Traps for bots ("link for AI only") are not clicked.
- **Rule out namesakes in writing,** whether by name, regiment or age; one feature is chance, two are an indication, a date of birth is evidence.
- **Record traditions first in their exact wording and with the narrator;** check verifiable dates of life before the archive work; leave the story standing as "possible, not evidenced" and preserve the family's self-image as a finding.
- **Always give places and districts with the year** (administrative state, post office, Ortsteil).
- **Include the key date of the address book** (state at the end of the previous year); list missing volumes as "no statement".
- **Check automatic links in catalogues** (GND number to a title) against the personal data.
- **Abbreviations, stamps and marks of a card are a reading** until a glossary or manual evidences them; mind the date of the source of the glossary (here: 1943).
- **Membership numbers and file numbers in blocks** say something about admission on the same day, not about kinship.
- **Separate negative finding and state of the sources:** There is no East Berlin address book after 1945; that is no finding about the person.

---

## What remained open or contradictory

- **Volksbund Gräbersuche: how much personal data does the form demand?** A report of 20 Dec 2026 read in the source text that the form asks only for data of the person sought and "no name, no address, e-mail"; another note (and the collective overview) states that after the first form a second one follows with salutation, name, address and e-mail before the results. On 22 Dec 2026 searches were made by hand and detail pages read; how that went is not recorded. Not decided.
- **Image server of the Halle library:** One session (19 Dec 2026) found the path `…/retrieve/…/0001.jpg` behind an Anubis block, a later one (22 Dec 2026) the IIIF service `…/iiif-imgsrv/…` without a block. Whether these are two paths with different protection or whether the block has changed has not been checked.
- **DDB interface:** An older note says "interface needs a key", the later sessions successfully queried the Solr index without a key. Presumably applies to different interfaces (general archive search versus newspaper index); not expressly clarified.
- **ND search from the shell:** Two notes contradicted each other (one: returns "Keine Artikel" for everything; the other: control probe passed). The behaviour apparently depends on the client or the session; the cause has not been determined.
- **Arolsen name search:** On several days described as "search index failed"; working on 22 Dec 2026 with a cookie session and array parameter. That the earlier diagnosis was wrong is probable, not proven; open whether the index also failed in between. Also open whether the cap is 1,000 rows (not recognisable with every query).
- **Date of transfer between camps:** Three dates (departure according to stamp, arrival according to personnel card, report in the notice of change) remained unclarified; the assumption that they fitted a journey overnight is a conjecture. The running-time statement of a transport list did not fit the cards.
- **Fate after an outlying work party:** A memorial site's general statement about a sub-camp or work party and an original municipal list of the same people can contradict each other (e.g. "no deaths there" against a list where many names are later missing). Record both as a contradiction with its mechanism; do not let the summary statement overrule the list, and do not infer where or when someone died from it.
- **Reading of an abbreviated work-party place (ö versus ü), month "2 or 3" on work cards, meaning of the Kommando numbers in 1945:** not decided; the glossary gives numbers from 1943.
- **Interpretation of the NSDAP card notes** ("As." = Ausschluss, "lt. Gau M.JJ/Nr." = report of the Gau in the month, running number) is a reading without a manual; the Roman numeral of a month could not be read with certainty.
- **Memorial page of an anti-fascist association** lists names under "gaben ihr Leben" (gave their lives), the local history of the same municipality writes that the majority of those deported returned: not resolved; the list may mix deportees and dead.
- **East Berlin address books after 1945:** The statement that there were none for private persons comes from forum posts (pages not retrieved). That Ancestry holds Berlin address books up to 1981 is taken over from a forum and not checked.
- **Frequency of "famous person was with us" stories** in families: not evidenced (film motif evidenced, families not).
- **Counter-finding on "wandering legend" against a true core:** A family story can have a true core in another generation (INDIZ from place, time, surroundings); the places of checking (memoirs, files, contemporary-witness archives) were not consulted.
- **WASt and Volksbund for relatives without proof:** the note "free of charge for relatives" was not checked.
- **Kramerius full texts 1919–1930 and the Slovak portals:** unread (403 or server error); the negative findings there hold only at snippet level.
- **District press of the GDR, Pioneer and youth newspapers, sports papers:** Where they are digitally accessible (archives, libraries) was not clarified; the finding "not digitised" holds for the freely accessible portals, state of December 2026.
