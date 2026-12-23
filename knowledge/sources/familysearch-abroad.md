# FamilySearch and research outside Germany: Slovakia/Hungary, Poland and the former Prussian eastern provinces

> Experience from a real piece of research (December 2026), generalised: it contains no details about the family it was
> learnt from. Portals and offices change their interface, prices, holdings and rules; observations therefore carry
> their date. Anyone who experiences it differently adds that here (with a date).

All observations come from sessions between 19 and 21 December 2026, unless stated otherwise. Portals change; every statement is a snapshot, not a permanent state. "Once" means: seen in only one session. "Repeatedly" means: confirmed in several sessions or in several places.

---

## FamilySearch: record search (index)

**What for:** Indexed baptisms, marriages, burials, censuses and civil registers from many countries, plus the family tree (Family Tree) kept by users. For Central Europe the most important free source for church registers of the 17th to 19th centuries. Every collection has its own gaps in place and year.

**Access:** Free account, in the browser only, in the logged-in session of the person doing the research. The session expires (once in the middle of the work; after that only an image saved beforehand could still be evaluated). On 19.12.2026 the catalogue suddenly redirected to the login page. Images cannot be seen without a login; a directory view of the collections (folder per place, number of images), however, could be called up without a login through the public browse interface. Fetching the images that way would have bypassed the login barrier and was not done. Individual images are "restricted" (message "Aufnahme unterliegt Einschränkungen" [image is subject to restrictions]); then the only help is the archive or the parish.

**How it works:**
- Search through the address bar instead of the form; that is reproducible and brings whole family lists in one call: `…/search/record/results?q.surname=<Name>&q.surname.exact=on&q.givenName=…&q.spouseSurname=…&q.fatherGivenName=…&q.motherSurname=…&q.birthLikeDate.from=<Jahr>&q.birthLikeDate.to=<Jahr>&f.collectionId=<Sammlung>&count=100&offset=<n>`.
- Search with parents instead of the child (father and mother fields): that finds all the children of a couple at once, even if the place is wrong or empty in the index. Wildcards `*` work in the mother's surname (`Mu*ter`); in the father's surname with two asterisks it did not work (0 hits).
- Choose a collection deliberately (`f.collectionId`). An empty parameter `f.collectionId=` aborts the search.
- Collections that mattered for the Slovakia/Hungary area: "Slovakia, Church and Synagogue Books, 1592–1935" (collection number 1554443), "Hungary, Catholic Church Records, 1636–1895" (1743180), "Hungary Civil Registration 1895–1980" (1452460), "Slovakia, Census, 1869" (1986782). For Prussia: "Deutschland, ausgewählte evangelische Kirchenbücher 1500–1971" (Germany, selected Protestant church registers 1500–1971) and the Posen and West Prussian church register collections.
- The family tree search has its own address (`…/search/tree/results`), the full-text search a third one.
- After hits, what counts is not the hit list but the entry: "Originaldokument ansehen" (view original document) opens the image directly. The entry itself names the collection, the place according to the index, the volume and the image number.

**Pitfalls:**
- **Only the surname holds.** The free search is fuzzy (phonetics, neighbouring spellings). It is really limited only with `q.surname.exact=on`. Without it, relatives of the spelling (e.g. "Krueger" for "Krüger") and hundreds of thousands of hits come up. Remedy: search exactly, then each spelling individually (see the next point).
- **A single exact spelling produces false negative findings.** A family that the index showed as "nowhere before year X" was in fact there: under two other spellings by the Latin-writing priests. Only the exact search for each spelling (and reading the image lines) showed it. Remedy: search spelling variants individually and exactly, and only then claim "not before year X".
- **The place filter only sorts in advance.** "West Prussia" and "Pomerania" returned the same 1,090 hits; the filter with a place name returned 0 hits although the place is in the holdings. Better to narrow the years and read the place in the result list. Place details in the index such as the name of a district town often denote the district, not the village.
- **The day-level date breaks the search.** `birthLikeDate` takes only years; a full date ("TT Monat JJJJ", i.e. day, month name, year) produces "Es ist etwas schiefgelaufen" (something went wrong).
- **Free-text dates in the family tree are read the American way.** An input "04.07.1899" appears in the search form as 7 April. Look at the original on the person's page.
- **The index assigns places wrongly.** A parish church appears under another village of the same name; a film with two parishes is credited to the wrong one; for marriages often only the country is given, never the parish (the marriage index did not list the marriages of one parish under the place at all). Remedy: read church and volume in the entry, not the place; in the catalogue, look at the film with all its sub-volumes.
- **The index is not the original.** It attaches data from the line above to the entry (a death date from the neighbouring line), reads forenames in shortened form and resolves abbreviations wrongly. Only the image that has been read counts as evidence.
- **The family tree is a hint, not evidence.** A user tree with "exactly the name pair looked for" turned out to be a mere transcript of a public index; another tree was built from the same index entries as one's own research and was therefore not a second source. A person from "stub" entries (baptism entry without connections) is not confirmed by appearing in the tree. Remedy: look at the editor and the change history to see whether the entry comes from a family member; open the person's sources.
- **Two indexes of the same parish exist side by side.** A tree cited, next to the Slovak collection, a Hungarian collection with its own entries and Hungarian name forms. Search both.
- **The same baptism indexed twice.** An illegitimate child stood once under the father's and once under the mother's surname (one entry, two index lines). Search the mother's surname too; two hits with the same date and parish are one event (21.12.2026, once).
- **The date of the neighbouring line.** The index gave a burial the day of the entry above it; the image showed a day several days later (22.12.2026; the same slip seen in other indexes in December 2026). Take every date from the image.
- **The place normalisation of the former eastern provinces is unusable.** Places of a former Prussian province were normalised to places of the same name west of the Oder, in Baden or in East Prussia ("Königsberg in der Neumark" mostly meant Königsberg in Prussia), a parish to its district. Read the fields church, town and district of the record, never the normalised place (22–23.12.2026, many hits, one former province). A tight place search works where the place is unambiguous: `q.birthLikePlace=<place, province>&q.birthLikePlace.exact=on` (23.12.2026, once).
- **The search interface throttles.** Queries sent to the interface behind the search page were refused with HTTP 429 after about 15 quick calls (23.12.2026, once); the normal search page in the browser went on working. Several agents in one account should leave the interface alone.

**Control probe:** After every negative finding, the same form with a name that is certainly in the holdings (a known baptism entry of the same parish and years), and the number of hits without the restricting parameter (shows that the form is working). Further: the **oldest** and the **youngest** hit of the place show from when to when it is indexed; the end of the index is often the end of the filmed books, not of the family. And: "index available" does not mean "volume completely indexed" (many images have 0 index lines, see Viewer).

**Filing and citation:** Link in the pattern `https://www.familysearch.org/ark:/61903/1:1:<identifier>` to the line (index, quality "derived"), plus collection, place according to the index, volume, image number. File image crops (cut to the line) with file names made of place, event, date and source. Mark index and image separately: index = intermediate stage, image that has been read = evidence.

**Observed:** 19 to 21.12.2026, repeatedly, in seven sessions.

---

## FamilySearch: from the place through the catalogue to the film and the image

**What for:** The way to books that are not indexed or only badly indexed, and to checking whether a year was filmed at all. Decides whether a negative finding means "not in the source" or "source not online".

**Access:** Catalogue only with a login. The viewer delivers images in low resolution; zoom gives only screen resolution. No download.

**How it works:**
1. Catalogue, search by place. The place in the catalogue is the parish under its name at the time, not today's village; depending on country and period a village has a different name in the catalogue (Hungarian, Slovak before and after a renaming, German). For the catalogue entry, keep trying all name forms until the place hits. Alternative place trees in the browse view: denomination > district > parish.
2. The catalogue entry contains the titles of the **volumes (items)**, each with period and kind (baptisms, marriages, deaths), the film number and the number of the digital copy (DGS). **One film contains several items, often several parishes.** Read the items in the order of the catalogue: it states what the film contains and what it does not.
3. "Go to Image" (or "Bilder ansehen", view images). The viewer counts **across the whole film**, not within an item. Next to it there is the count within an item. Note both: "image N of M (item k)" and "image in the film". One and the same image bore the number 422 in one session and the number 10 in the next because the view had changed.
4. Jump to the image: type the number into the field and press Return. If the viewer then shows a grid of thumbnails, click the highlighted preview. The URL counts `i=N−1`. The jump occasionally lands one number off; afterwards always read the header line of the image (year, month).
5. At the bottom of the viewer there is the **Image Index** field with all indexed lines of the image (name, age, parents, date). It can be read out as text and paged through with the arrow key "Next Image": this is how a whole year was checked page by page for one name without reading handwriting.
6. For handwriting: close the side bar with the cross (not the account menu), zoom in three times, wait about 5 s (otherwise a blurred tile), drag the image with the mouse, then take a crop. Small images (printed forms) are easy to read, tight marriage registers only just.
7. Record the structure of a volume (which year begins on which image) and keep it: for books with one year per double page and for free text, that saves hours on the next pass.

**Pitfalls:**
- **The index place can be wrong because the film has several parishes.** Example: a film contained books of two neighbouring parishes; the index put a marriage in one, the original was in the other. Remedy: look at the items in the catalogue and look for the entry in the image where it should be before writing "negative finding".
- **The index follows the priest, not the village.** Until a village's own parish was founded, its inhabitants appear in the books of the **mother parish**; in the marriage book the home place stands in the column "Patria". The catalogue then lists nothing under the village before the founding year of the parish. Remedy: search the oldest volumes under the name of the mother parish (which can be read from the village's first entry, e.g. when a column in the marriages names the village).
- **The end of filming is not the end of the books.** Slovak Catholic baptism books are mostly filmed up to 1895, marriage books into the early 20th century. A younger volume is with the parish office and cannot be obtained online; a "no children of this couple in the index" is then structural if the marriage falls after the end of filming (logically compelling).
- **Images without an index are not a negative finding.** Many images have 0 index lines; the image-line method found nothing there because nothing was indexed.
- **Many viewer tabs of the same account** (also in other windows) lead to empty tiles. One tab, reload the page, pauses between the jumps.
- **The index links the image one exposure too early.** In one filmed duplicate register every index record pointed to the exposure before the entry: the sort key in the record (`…_00049_…`) counts from 0, the viewer from 1, so "49" in the record is image 50 in the viewer. A report had therefore called the image "burial register, illegible" while the marriage stood on the next one (21–23.12.2026, one film, every entry). Remedy: if the linked image shows another kind of entry or another year, open the neighbouring images before anything else; note the offset per film.
- **Locked films.** Some films show a lock symbol: the images are open only on the computers of a FamilySearch centre or an affiliate library, not at home (22–23.12.2026, several films; one finding aid had only some letters of a card index locked). Note film and DGS number as a task for a person; that is no negative finding. A card index filmed in several films can be locked in some films and open in others.
- **Downloading from the viewer** (arrow symbol, only if `FAMILY.md` allows downloads) saved the exposure as `<image ARK>.jpg`, 6300 × 10700 pixels, grey and pale; readable only after cutting out the entry at full resolution and a tone correction (`-level 15%,100%`, ImageMagick in Docker). Cut, do not shrink (23.12.2026, once).
- **Filmed duplicates have their own order.** A film titled "baptisms, marriages, burials" was the printed-form duplicate of a parish: per year a double page for marriages, one for baptisms, one for burials, each over two exposures, and the years not strictly in sequence (a marriage year bound behind older burials). Map the film once (year and kind per exposure) before reading (23.12.2026, once).
- **The priest's language changes within a volume.** One priest keeps the register in Hungarian, his successor in Latin. The index follows the spelling (see the next section).
- **Low film resolution for Posen and West Prussian films.** Crops by zoom; mark uncertain readings with [?].

**Control probe:** For "not in the volume", call up the entry of a neighbour from the same period in the same volume (line with name and date), to show that access and count are right. For "year not filmed", look at the last written page of the last volume (here: the running number at the page end, below it an empty page, two images later the death book begins). For "place missing in the catalogue", call up a neighbouring parish of the same district that has the same decade.

**Filing and citation:** Film or DGS number, item with title, image number (stating the way of counting), page or running number in the book, header line of the image. In the citation always give the running number of the entry, not only the image.

**Observed:** 20 and 21.12.2026, repeatedly.

---

## Latin and Hungarian church register forms (Catholic parishes of upper Hungary)

**What for:** Baptisms, marriages and burials of Catholic parishes in the Kingdom of Hungary (today's Slovakia) up to 1895; an explanation of what is in an entry and what is not.

**How it works:** Before interpreting a gap, read the header line of the form. Forms observed (for one parish; others may differ):
- Until about 1780: free Latin text. Marriage: "Juvenis N filius N et Ux. N cum Virgine N filia N et Ux. N" (young man N, son of N and his wife N, with the maiden N, daughter of N and his wife N), the Patria (home place) at the end of the line. The bridegroom is named with his parents, the bride likewise; for widows "relicta N" (widow of N). **Two lines** of Patria if the couple come from different places.
- About 1780 to 1843: tabular Latin (Dies [day], Sponsi [bridal couple], Aetas [age], Testes [witnesses], Examinans [the examining priest], Copulans [the officiating priest], Patria). Age yes, parents sometimes only for the bride.
- 1843 to 1850: Hungarian ("Krisztus Urunk születése után …", after the birth of Christ our Lord), columns name and age, status and place of residence, witnesses, priest, remark. **No parents.** "ugyanaz" (the same) = the same priest as in the entry before, "özvegy" (widowed) = widower/widow, "nőtlen/hajadon" (unmarried man / unmarried woman) = single, "pór/jobbágy" (peasant / serf) = farmer.
- 1850s to 1871: Latin, **no parents column** in the marriage (only name, house number, religion, age, status, witnesses, priest).
- From about the end of 1871 (new priest): parents again ("dfti" = defuncti [deceased], a cross before the name = deceased). 1896: printed form with house number, age, status ("coel." = coelebs [single]), three-fold banns ("ter promis." = ter promissi [proclaimed three times]), witnesses, religion.
- Baptism book from the 1850s: printed form with **house number**, godparents, baptiser; before that (into the 1830s) without house number, with the father's status ("colonus" [tenant farmer], "inquilinus" [lodger, cottager]) and godparents. For newcomers "ex <place>" (from <place>) may appear; in the home parish the addition is often missing.
- Death book: for adults **only the spouse** ("relictus/relicta N" [surviving husband/wife of N]), no parents; for children the parents. Cause of death in epidemic years (cholera 1831, 1855) in the entry.
- Notes of home and status ("<place adjective>", "Col.") are no evidence of the ancestors' origin, only of the status at the time of the entry.
- Marginal notes in the baptism book (marriage, legitimation, acknowledgement of the father) are on the volume and can be read online only if the volume has been filmed.

**Pitfalls:**
- **A change of form is not a gap.** A marriage without parents is not a reading error and no hint of illegitimacy; the form did not have the column. Remedy: note the header line of the volume and the year of the form before writing anything into the list of negative findings.
- **The age in marriages is imprecise.** Two different men of the same name in the same village can be separated by "20 and single" against "31 and widower", but not by age alone; the age figure is often uncertain to read ("20 or 30").
- **The language of the entry follows the priest, not the family.** A Hungarian baptism entry ("György" instead of "Georgius") proves nothing about the family's origin, and the Hungarian village book of the 1840s does not mean a Hungarian family.
- **"Hungarian" is ambiguous.** The Kingdom of Hungary included today's Slovakia; "from Hungary" in the family tradition can mean Magyar, Slovak or German.
- **Church wedding days:** Several couples on the same day are usual (two couples came before the same priest on the same day). A "double" date in two sources is then no contradiction but two marriages.
- **Youthful marriages** (brides aged 14 to 18) are not a reading error. In one parish in the early 1820s brides of 14 to 16 were frequent, and many couples were married on one day at the end of November, before Advent (23.12.2026, one parish).
- **The age given in the entry can be wrong** by a few years without being misread: an age at a later marriage that disagrees with the baptism is a contradiction to record, not a reason to change the person (December 2026, several entries).
- **Same name, same year, same month:** In the same month two families with identical father and son names and different mothers baptised. Assignment only via mother, godparents, house number or additional names.

**Control probe:** A known entry of the same volume on the same page, and a statement "read: images N to M" in the finding.

**Filing and citation:** Literal transcript with language, uncertain readings in [?], below it volume, image, running number, header line of the form.

**Observed:** 20 and 21.12.2026, repeatedly (four sessions, several volumes).

---

## Names in several languages and spellings

**What for:** Search terms that an index or holding would otherwise not find; avoiding false negative findings.

**How it works:**
- **Every priest writes by ear and in his own language.** Observed for one family name over 70 years in different books: seven spellings that differed only in one or two letters (s, sz, z, y, also a different initial letter), depending on priest, language (Latin, Hungarian) and year. Search every spelling separately and exactly; in addition include related names of the same root and by-names ("al." = alias).
- **By-name and house name:** In German villages of the Carpathians, families carry a house name or by-name next to the family name ("N alias M"); the name follows the farm, not the family, and can change within the book. Literature on this: Hanika (1933, 1952).
- **Forenames in several languages:** Georgius/György/Juraj/Georg, Joannes/János/Ján/Johann; women's names with three to four forenames, of which the name in daily use changes. Search with each forename individually.
- **Women's names:** Maiden name in the marriage entry; census sheets often give only the husband's family name. For women who appear in several sources as "Name geb. X" (née X), note every reading of X.
- **Names from the handwriting:** Spellings with W/V, e/o, n/u, c/e (handwriting, Kurrent) are confused with one another. Especially on Slovak census sheets in German Kurrent script.
- **Place names:** A village had four names (Hungarian, Slovak, later officially changed, German) and was renamed once more after 1945. Note the state of a name with the year: the census sheets still wrote the old name, the census stamp the new one. Wikipedia (Czech, Hungarian) and the Slovenský Lexikon give historical name forms.
- **Names in Poland:** German and Polish name forms, Polonised transcripts (transcripts of the 1950s and 1960s rewrite German names), place names: check German name ↔ Polish name through a gazetteer (Meyers Gazetteer, GOV, westpreussen.de).

**Pitfalls:** Anyone who searches only for the name of the family tradition (the corrupted form instead of the actual name) finds nothing: the tradition was a corruption. Set the name forms from marriage, baptism and census side by side.

**Control probe:** The same form with a common spelling (number of hits as a plausibility check) and the line reading in the image for all unusual spellings (in the example seven variants of one name).

**Observed:** 20 and 21.12.2026, repeatedly.

---

## House numbers as an identifying feature

**What for:** In small villages with few family names the house number separates persons who cannot otherwise be separated (many households with the same family name; two men with the same forename and family name in the same village).

**How it works:**
- House numbers appear in the baptism book (from the 1850s), in the marriage book (name, house number, age), in the death book (house of the deceased), in the baptism certificate of the 20th century (mother's place of residence) and in the census sheet (head: "Číslo domovné popisné", i.e. conscription house number).
- House and family often stay connected over decades: the same house number in a baptism entry and almost twenty years later in the daughter's marriage. The same house number in three sources plus two further features (names of sisters, occupation) is a reliable piece of evidence.
- Always note the house number **with the year** and the kind of source ("1930: no. n").

**Pitfalls:**
- **House numbers change.** Villages were renumbered several times (for one village the literature knows three numberings, the last around 1920). Whether number 1896 and number 1930 mean the same house was unresolved. Remedy: never conclude from the number alone across two decades; look for a bridge from both years with the same household.
- **A house number that does not exist in the census.** A map of 1944 names a house number that lies above the highest number of the 1930 census. The house was built in between or was renumbered. Control probe: all house numbers in the head of the census sheets read without gaps.
- **Sheet number is not house number.** In the box the sheets with the highest house numbers stood as a block in the middle of lower numbers. Remedy: build the key sheet ↔ house number from the heads of all sheets.
- **A house changed household.** A man lived in house A in 1930 and in house B in 1944, which in 1930 belonged to a family with a different name. Conclude only with date of birth, wife and number of children.
- **More than one household on a sheet.** Second households stood in lines 7 and later. Read every page, not only the head of household.
- Before the 1850s the house number is missing in the baptism book; then godparents and names remain.

**Control probe:** Set the house number in the census sheet against all households of the same family name in the village (list "all households with name X", with house number and head of household); the assignment holds only if no second family has the same combination.

**Filing and citation:** House number with year, source and running number; key table sheet ↔ house number as a file.

**Observed:** 19 and 20.12.2026, repeatedly.

---

## Census sheets as a source (Slovakia 1930, 1940; Hungary 1869; lost censuses)

**What for:** Household lists by name with full date of birth, marital status, date of marriage, number of children born and died, occupation, nationality, religion, arrival and absent persons; a rich resource for families that appear in no other directory. Period here: 1869, 1930, 1940.

**Access:** 1930 and 1940 online at slovakiana.sk (Slovenský národný archív), section "Sčítacie hárky" (census sheets). The 1930 sheets are **not blacked out** and free (licence "mimo autorsko-právnej ochrany", i.e. outside copyright protection); the 1940 sheets are mostly blocked as "blackened" (`blackened:true`, `objectUse: view_restrictions`) and accessible only through an application to the archive with proof of kinship in the direct line. Reading room free of charge, copies subject to a fee (according to a specialist article, appointment necessary). The 1869 census (Hungary) is at FamilySearch (folder per place, in one case a good 200 images), with a login.

**How it works:**
- The site has an open JSON interface which the web interface itself uses: `https://wcm.slovakiana.sk/censussheet/search?size=200&page=0&searchText=<Ort>` (with header `Referer: https://slovakiana.sk/` and `Origin`), plus `culturalobject/<Schlüssel>` and `digitalobject/<ID>`; the image comes from the IIIF server (`…/full/2400,/0/default.jpg`). Searched are **only place and sheet number**, **no personal names**.
- A person search is therefore possible only by reading. Proven: cut out the name column (surname and forename) from every sheet, assemble 20 sheets into a contact sheet and look at every line. For about 250 sheets, one evening.
- Read the head (parish, house number, name of the owner, census commissioner, census date) as the key from sheet to house number.
- From the sheet, spouses and children can be checked against each other: the marriage date on the sheet agreed to the day with the marriage entry and solved a puzzle ("two couples on the same day").
- The date of birth on the census sheet can differ from the church register (age in the marriage "19" against a date of birth that gives only 17). Note both, do not reconcile them.
- Census sheets give **no maiden names**.

**Pitfalls:**
- **OCR reads handwriting with gaps.** In the test the text search found the family name on 19 of 20 sheets; the manual reading found 20, plus second households on following lines. Remedy: OCR only for preselection; a negative finding needs the manual reading.
- **Only page 1 read.** Part A (present, 9 lines); larger households run onto a following page, the absent persons are on page 2 (part B). Someone absent on census evening is missing in a manual reading of page 1 only. Remedy: read part B and following pages for the important households and name the gap in the finding.
- **Misreading in Kurrent script** (some sheets written in German): V/W, e/o, n/u are confused; look separately at names with V and W and all names that sound similar.
- **An image can be filed wrongly.** A cached image did not show the expected sheet but a second picture of another one; a fresh retrieval of the same object delivered the right one. Remedy: check the head of every image against the expected sheet and house number, compare the checksum of the samples with a fresh retrieval.
- **House number and census stamp:** see the section on house numbers.
- **The census sheets say who was there on census evening, not who belongs.** A girl who in 1930 is not on the sheet and not as absent may have moved away. That is a hint, not evidence.
- **Missing censuses:** The Slovakia census of 1921 is not online; a specialist article names it in the archive, a forum names it lost (contradictory, see below). The Hungarian census of 1910: individual sheets destroyed; 1919 sheets of the district are missing, but a list of the seasonal workers from 31 parishes lies in the state archive (not online, with names and ages).

**Control probe:** In every pass, find again in the same pass a person who is certainly in the place (a known household). For "not in this village", all neighbouring places of the same district in the same procedure, each with its own control person (here the neighbouring places were in a table: place, number of sheets, read, hits, control person found again).

**Filing and citation:** Holding and census ("Sčítanie ľudu 1930", population census 1930), parish, box, sheet number, identifier of the object (`cair-…`), house number, census date. Do not file image links, but image and crop with file names made of place, house number and year.

**Observed:** 19 to 21.12.2026, repeatedly (reading of more than 3,000 sheets in three sessions).

---

## Competence of Matrikamt offices and archives in Slovakia

**What for:** Who keeps what, from which year, and who gets information. Applies to the formerly Hungarian areas of Slovakia, with the state of the law in 2025/2026.

**Access and periods:**
- **Church registers up to 1895** (baptisms, marriages, deaths) are in the state archive as duplicates (inventory of the "Druhopisy" [duplicates] 1827–1895 at the state archive) and are filmed at FamilySearch, partly indexed.
- **State registers (civil registers) in Hungary since 1.10.1895** (statute XXXIII/1894); continued in Slovakia until 1949. The state archives mostly have them only up to about 1906 (examples from two archives: 1895 to 1906 and up to 1922/23). The younger ones are with the Matrikamt (civil registry office) of the municipality or the town.
- **According to § 5 para. 3 of Act 154/1994 Z. z.** register books stay with the Matrikamt until **100 years have passed since the last entry of the volume**, then they go to the state archive. The count runs from the last entry in the book, not from the individual entry. A book is thus handed over only 100 years after its last entry, even if the entry sought is older.
- **Church books from 1896** (baptisms, marriages) are with the parish offices, not in the state archive, and are not filmed.
- Competent Matrikamt today: under Ordinance 529/2001 Z. z. (annex) several villages share one registry office; in 1895 the register district was often the seat of the district notary (the Hungarian registrars were as a rule the notaries); that was **not** documented for the concrete case.
- **Who receives inspection or an extract (§ 18 para. 2):** the person themselves, spouse, parents, children, grandchildren, great-grandchildren, great-great-grandchildren, **siblings and their children**; "other close persons" on proof of a legitimate interest. An authorised representative needs an **officially certified power of attorney**. A great-nephew is not in the list; anyone not entitled can only assert a legitimate interest or have an entitled relative sign. A literal extract (doslovný výpis) is issued only to authorities.
- **Rodný list (birth certificate, § 19)** reproduces father and mother only in the form in which they are entered. **Marginal notes** (acknowledgement, legitimation, change of name) can be seen only on **inspection** in the presence of the registrar (Matrikar). Therefore ask explicitly in the request for inspection of the entry including marginal notes.
- **Father field:** Under § 41 of Act XXXIII/1894 the father of an illegitimate child could be entered only if he declared before the registrar or if the acknowledgement was available in a public deed (court, notary). A father's name in the register is therefore hard evidence of acknowledgement; an empty field proves nothing.
- **Military registers** (Vojenský historický archív, Bratislava) record births in military hospitals and military chaplaincy (e.g. divisional hospital 1850–1932, military chaplaincy 1922–1939); name indexes per book, no overall index, not online (catalogue of the collection of 2009 as a PDF).
- **Municipal and notary files** (1871–1945) are in the state archive, in the inventory of the competent workplace. The notaries' holding is often "very fragmentary". Books such as "Evidencia vydaných pracovných potvrdení" (register of issued work certificates) or "Evidencia služobných dievok" (register of maidservants) can contain names and year of birth of seasonal workers and maids.
- **District office and district court:** District offices (from 1923, with card index) for passports and gendarmerie; district courts (from 1880) for guardianships and maintenance. In Hungary and Slovakia, guardianship ran through the orphans' authority or the district court, with the municipal office taking part.
- **Current assignment of the archives** changes: an archive site first belonged to a Kreisarchiv and today belongs as a "workplace" to another state archive. The list of holdings of 2001 (Informatívny sprievodca) and the list of 2021 differ in numbers. Before every request check the current page of the Ministry of the Interior (minv.sk, state archives).

**How it works (request):**
- Language: Slovak is the safe choice; requests in German or English are courteously included according to the draft ("Antwort auch auf Deutsch oder Englisch möglich", reply in German or English also possible). Whether the authorities reply that way was not tested (no draft was sent).
- Structure of a draft: subject line with matter and year; salutation; introduction (family research, degree of kinship); every question numbered, with names (spellings), year of birth or period, home parish, year; the question about **holding and signature** ("in which fond is this, and under what conditions do I get copies or inspection"), about **fees** and about **necessary proofs**; annex (copy of the existing document); sender block with degree of kinship.
- **Short requests** (one question, one holding) are answered by archives more readily than long lists. Do not steer the request (no guesses about names in the text); if in doubt ask only for place of birth and home parish.
- For the questions about persons before 1895: no application but FamilySearch; for the time after, the parish office or the Matrikamt.

**Pitfalls:**
- **Competence differs from expectation.** A village did not belong to the municipal notary of the nearest place but to a district notary in a third; a valley's holding bore the name of the district notary. Remedy: read the inventory of the holding (PDF of the archive); its introduction names the parishes of the notary district by year.
- **A list of holdings from 2001 is 25 years old.** Extent and signatures may change.
- **Municipal archives "are missing":** A separate municipality with files before 1945 was not listed in the directory; the files were lost in evacuation and expulsion or lie elsewhere.
- **The Matrikamt competent in 1895 to 1906 is not the same as today's.** Approach both.

**Control probe:** No absence of an entry in an archive is documented as long as the request does not ask about the holding. For "census sheets 1921 not available": a request to the national archive asking whether sheets for the district exist for 1921.

**Filing and citation:** Archive, workplace, fond (number and name), inventory number, signature, year of the list of holdings, date of the request and of the reply, reference number of the reply letter.

**Observed:** 19 to 21.12.2026; **all three draft letters (state archive, Matrikamt, military archive) were not sent**; there is no experience with response times, fees or actual competences.

---

## Competence and archives in Poland and the former Prussian eastern provinces

**What for:** Standesamt registers (from 1.10.1874 in Prussia; before that only church registers), Protestant and Catholic church registers of the provinces of Posen, West Prussia, East Prussia, Neumark, Pomerania; archives in Poland, in Berlin and the situation of losses since 1945.

**Access and structure:**
- The Polish state archive (Archiwum Państwowe, 33 archives) keeps registry offices (Urząd Stanu Cywilnego, USC) as a separate holding per registry office. Registry office and church are often in **different** archives: registry office in the archive of the voivodeship town, Protestant church in the archive of the provincial capital. Look at both.
- **Books per year in two series:** first copy (Pierwopisy, series 1.1, 2.1, 3.1 for births, marriages, deaths) and second copy (Wtóropisy, series 1.2, 2.2, 3.2). The second copies were, in the holding examined, throughout **without scans** (reading room only). For early registry office years sometimes only secondary registers (second copies) are online, the main register only later.
- **Town and rural district separate** ("miasto/wieś", town/village): two books for each year; the smaller volume is usually the town. Check before reading in the image.
- **Name indexes (Skorowidze)** per registry office and kind; they often exist but have 0 scans (especially for town districts). The register has no bound annual index.
- **Polish transcripts:** From a certain year on, surviving books are partly Polish transcripts of 1957–1963 ("przepisana w języku polskim z oryginału niemieckiego", transcribed into Polish from the German original), one entry per scan, names Polonised.
- **Gaps in the transmission are noted in the finding aid** ("brak lat …", years missing; birth volumes from a year on, but not before). Read the description of the holding first.
- **Gausippenamt Posen (1940–1945), in the state archive of the provincial capital:** The office has, per district, lists of church registers, civil registers and duplicates with years per volume (cards per parish: born, married, deceased; microfilm cards). That is a **contemporary record of what existed in 1940/41**: a volume that the list does not show was already no longer there at that time (not only a war loss). As a check: neighbouring parishes on the same card show complete series.
- **Evangelisches Zentralarchiv Berlin (EZA)** holds only parts of the Posen church registers; the page "Provinzen und Bestände" (provinces and holdings) has a negative list of the districts for which **no** church registers are in the EZA. The earlier URL of the church register search returns 404 today. Read this list before a request to the EZA.
- **ARCHION** (Protestant church registers, fee-based) shows the EZA holdings tree by province, district, parish; districts without digital copies are displayed with "Keine verfügbaren Digitalisate" (no digital copies available). Places that are listed under another name or another district can be found only through the place search and the district tree.
- **Landesarchiv Berlin, holding S Rep. 100 (3) "Standesämter der östlichen preußischen Provinzen"** (second registers), searchable at Ancestry as collection 60749 "Östliche preußische Provinzen, ausgewählte standesamtliche Einträge 1790–1945" (Eastern Prussian provinces, selected civil registry entries 1790–1945) and with images. A second route for places that no longer have civil registers in Poland. Ancestry 61238 holds Protestant church registers Berlin/Brandenburg up to 1874.
- **Finding aids and gazetteers:** westpreussen.de (pages "Standesamtsregister" and "Kirchenbücher" per place: "Es sind keine überlieferten Standesamtsregister bekannt" [no surviving civil registers are known], or holding and archive), Meyers Gazetteer and GOV (registry office/district of a village), place lists by year (1905), Archivportal-D (finding aid entries of the Landesarchiv Berlin), FamilySearch Wiki ("Inventory" per province).

**How it works (request to a Polish archive):**
- Name holding, unit and period, for instance the holding of the Protestant parish with the main books of the married (online only the first years, the rest only in the archive). Check address and current holding numbers on szukajwarchiwach.
- Information from the local registry office if books are under 100 years old (according to a forum hint; originals over 100 years are in the archive, younger ones with the registry office). **Not tested**; it is said that information is given only in Polish.
- Applications for name indexes that are not digitised: name the number of the holding unit ("Skorowidz urodzeń / małżeństw", index of births / marriages), years, letter.

**Pitfalls:**
- **The competent registry office is neither the municipality nor the district town.** A village belonged to an Amtsbezirk (office district) with its own registry office in a neighbouring place (gazetteer 1905); the registry office was not the district town. Remedy: Meyers Gazetteer/GOV, then the archive's list of holdings under the name of the registry office.
- **Marriage takes place at the bride's registry office.** A couple who could not be found in the bridegroom's district (no marriage in all three indexes and in the registers of the two years) had married at the bride's place of residence in another province. First look for the bride's places of residence in the years before.
- **Before 1874 there are only church registers.** For a marriage or birth before 1.10.1874, civil registers are no source.
- **Newcomers are missing from the index of the target district:** A name that in the whole province appeared in no marriage index for the district pointed to arrival shortly before the event (occupation railwayman: transferable). That speaks for a trail outside the province (railway personnel file, archive of the directorate).
- **Digital copies break off earlier than the volumes.** A main book of the married over eight decades was online only for the first years (a slip in the volume names the rest); a book of the deceased likewise. Anyone who asks only about the end of the digital copies takes the volume to be shorter than it is.
- **Two sources give different end years for the same volume** (FamilySearch Wiki: a baptism book up to one year; Gausippenamt card: up to a day eight years later). Always read the original list and the image slips.
- **Protestant baptism books of a district after a cut-off year** were already no longer there in 1940/41. The route via the godparents in this place is closed; the substitute trail is the baptism book of a later place of residence, because godparents are relatives and appear again for the children born later.

**Control probe:** For "not transmitted anywhere", a series of checks in this pattern: finding aid of the archive (units and scans), portal search in the entire holdings (all 33 archives), negative list of the EZA and ARCHION district tree (the **neighbouring district** is shown as a check, as are districts without digital copies), FamilySearch catalogue, Gausippenamt card (neighbouring parishes full).

**Filing and citation:** Archive, holding (number and name), unit with title and period, scan number, book page, running number, permalink of the scan; for second registers of the Landesarchiv: "S Rep. 100 (3) Nr. …" with image number.

**Observed:** 19 to 21.12.2026, repeatedly.

---

## szukajwarchiwach.gov.pl (state archives of Poland): search, scans, viewer

**What for:** Central portal of the Polish state archives with finding aids and scans of registry offices, church registers and files.

**Access:** Free, no login. **Bot barrier (Incapsula): pages cannot be loaded with curl**, only in the browser. **Images** at `photos.szukajwarchiwach.gov.pl/<hash>_max` (full resolution) and `_mid` (541 × 800) could be loaded directly, without a barrier. Without a suffix an image loads only on its own scan page.

**How it works:**
- **Search:** The portal search has no usable GET address (`/szukaj?q=…` gives "Not Found"). On the start page set the field `_Wyszukiwarka_keywords` and submit the form; the results are at `/en/wyszukiwarka`. For targeted questions use the **directory of the civil status books** (`wyszukiwanie-akt-metrykalnych`) with the place filter (enter parts of the place name, such as the first four letters).
- **Signature search:** Advanced search, field *Sygnatura* (signature; form `Bestand/…/Serie/Einheit`, i.e. holding/…/series/unit), then the scan number.
- **Unit page:** Page through the scan list with URL parameters: `…/jednostka/-/jednostka/<ID>?_Jednostka_delta=200&_Jednostka_resetCur=false&_Jednostka_cur=<n>` (at most 200 per page). The thumbnails are named `<hash>_mid` and are in scan order. From these build the **permalink** `…/skan/-/skan/<hash>`: a plain page with one large image, far easier to read than the viewer.
- **Relation scan ↔ entry:** each book has its own offset. Examples: birth book: scan = running no. + 4; marriage book: two scans per entry, entry n = scan 2 + 2n. Spot checks on the image.
- **Grid review:** From `_max` images build a grid in a page of the same domain, cropping each image to the same form field (for marriages the line "1. der …" at about 12 to 32 % of the image height, for births the father's name at about 20 to 26 %, date line at 7 to 30 %; different format for rural district). That way 8 to 24 entries can be checked at a glance; with 3 or 4 columns `_mid` is enough.
- **All entries of a year** (e.g. 26 marriages of a town district) recorded as a table (running no., occupation, bridegroom's name): that is the proof that the year was looked through.

**Pitfalls:**
- **The scan viewer is unreliable.** Arrow keys jump by a multiple on repetition; the thumbnail strip is virtualised, its order in the DOM does not correspond to the scan number. Do not navigate with it; go via the unit page and the permalink.
- **Percentages for height bands:** `padding-bottom` and `margin-top` in percent refer to the **width**, not to the height. Calculate with the aspect ratio (here about 1.5).
- **The tool masks 64-digit hex values** (hashes) in the return value ("BLOCKED: Base64 encoded data"). Keep hashes in the page context (`window.__H = …`) and build the grid there, then read it by screenshot.
- **Waiting times in the script** (`setTimeout` over 7 s) break the connection to the browser extension; better to set the grid, end the call and fetch the screenshot in the next call.
- **One scan per entry** (Polish transcripts) against **two scans per entry** (marriage book): check on the image before calculating.
- **The wrong file is returned with the file extension .jpg** if the identifier is wrong (observed at another portal; check all image downloads with `file`).

**Control probe:** The same search form for a place whose registry office is certainly online, and the description of the holding with "brak lat …" in the finding aid; the number of scans of the unit; the running number of the last entry at the end of the volume.

**Filing and citation:** Holding/unit/scan, permalink; table of all entries checked.

**Observed:** 19 to 21.12.2026, repeatedly.

---

## Geneteka, BaSIA and Poznan Project (indexes of Polish registers)

**What for:** Name indexes to civil registry office and church books in Poland. Geneteka: all of Poland by voivodeship; BaSIA: western Poland, indexes scans of the state archives; Poznan Project: marriages of the province of Posen 1800–1899.

**Access:** Free, no login. **Poznan Project expressly forbids automatic reading** ("Automated data scraping/extraction … are prohibited"): read only page by page in the browser, **do not build a scraper**. Geneteka and BaSIA have GET addresses and can be addressed by URL.

**How it works:**
- **Geneteka:** `https://geneteka.genealodzy.pl/index.php?op=gt&lang=pol&bdm=<B|S|D>&w=<Woiwodschaftscode>&rid=<…>&search_lastname=…&search_lastname2=…&from_date=…&to_date=…` (`B` births, `S` marriages, `D` deaths). Codes among others `15wp` Greater Poland, `05ld` Lodz, `02kp` Kuyavia-Pomerania, `12sl` Silesia. With `op=se` and empty `w` the overview of all voivodeships appears ("Razem n Geburten / n Sterbefälle / n Trauungen", total n births / n deaths / n marriages). Couple search via two surnames. The hit list is filled after loading (DataTable); search the text for `Rok\tAkt` (year, record). For civil registry office holdings the tooltip of the remarks column reads "Skan: <Nr> wpis: <Nr> [Skorowidz] <Standesamt> <Jahr>/<Nr>" (scan: <no.> entry: <no.> [index] <registry office> <year>/<no.>): the link leads to the **name index** of the register on szukajwarchiwach; the registers themselves are separate units.
- **BaSIA:** Search as POST to the start page (field `q`, syntax see `knowledge/sources/by-script.md`), or by GET: `https://www.basia.famula.pl/en/?search_ext=1&p_count=<n>&fname1=&lname1=&type1=any&sex1=any&sim1=100[&lname2=…&sim2=100][&od=<Jahr>&do=<Jahr>]`. `sim=100` = exact (otherwise hundreds of name variants come up), `p_count=2` = both persons in the same document. The output shows child and parents, **no godparents**. Hits link to the scan at the state archive. Every image carries indexer and date.
- **BaSIA coverage:** The page `skany.php?lang=de&placeid=<id>&arch=<archiv>&zespol=<bestand>` shows which books are indexed.
- **Poznan Project:** Fill in the form `#extendedsearch` and submit, wait 5 to 10 s, read the text. `threshold=100` = exact hits only. Above about 50 hits "Too many results" comes and nothing is displayed; then narrow years or forenames. The page "Database contents" per district gives, per type (S civil registry office, E Protestant, K Catholic), period and number of entries; town and rural district separate, rural district with "L". Both spouses and the mothers are indexed.

**Pitfalls:**
- **Geneteka: "Brak danych" (no data) can be wrong** because the table loads asynchronously. Control probe with a name that gives hits (a common surname in the same area and period). For negative findings always put the identical query with the control name next to it.
- **Geneteka does not list some parish districts** (e.g. for one area several places were missing; the selection list of the `<select name="w">` contains the parish districts of a voivodeship). If the place is missing from the list, the negative finding is no statement about the family.
- **BaSIA indexes only what is digitised.** "Indiziert wird nur, was digitalisiert ist" (only what is digitised is indexed): Protestant baptisms of a parish after a certain year are not online and therefore not indexed either. For a district 270 of 276 books were indexed, all marriage books 1874 to 1944; only this coverage page turns "no hit" into a negative finding.
- **The index shortens forenames:** It listed the mother with the first two of three forenames, the certificate with the name in daily use (the third). Search with each forename individually; the original on the image shows the full names.
- **Poznan Project ends in 1899.** For 1900 and later: registers on the image.
- **JS output in the browser is cut off after about 1,000 characters;** use narrow filters.
- **An index is not the evidence;** only the scan is.

**Control probe:** "Coverage check" (are the place, the kind and the year in the project's directory?), then the name query, then the control query with another name of the same place; for couple search a single search of both names.

**Filing and citation:** Portal, query (name, area, years, switches), date, number of hits, ID of the entry (BaSIA `record/<base64>`), archive, holding and scan.

**Observed:** 19 to 21.12.2026, repeatedly (three portals, several families).

---

## Proof that a holding was searched completely

**What for:** A negative finding is a result only if it is documented what was looked through and that access worked.

**How it works (pattern of the negative-finding table):**

| Sought | What exactly was looked through | Result | Control probe |
|---|---|---|---|

- **What exactly:** collection or holding, place or registry office, volume, years, images N to M, procedure (index, image lines, manual reading, name index of the volume), spellings, switches (exact/fuzzy), cut-off date.
- **Control probe:** (a) The form works: the same query with a name that is certainly present. (b) The index covers the case: coverage page or oldest/youngest hit of the place. (c) A neighbouring unit of the series (neighbouring district in ARCHION, neighbouring parish on the Gausippenamt card) is displayed, so missing places are not being suppressed.
- Clarify **coverage** before the result: Poznan Project (page "Database contents"), BaSIA (coverage page), Geneteka (list of parish districts), FamilySearch (catalogue, oldest/youngest hit), ARCHION (district tree), EZA (negative list).
- **Completeness on the image:** all entries of a year in one table (running number, bridegroom), check the number sequence for gaps, read the last entry of the volume.
- **Name a structural negative finding:** "books end 1895, event 1896" is logically compelling and needs no control probe, but does need the naming of the source for the end.
- **State the gaps of the check openly:** only bridegroom checked, only page 1, image not loadable, only index, not image.
- **Negative finding by spelling, not by name:** "exactly Krüger, not Krueger" is no negative finding for the family.

**Pitfalls:**
- **"Not in the index" ≠ "not in the book"** (images without index lines).
- **A negative finding does not last forever:** An earlier negative finding ("no name before year X") was refuted on the image because only one spelling had been searched. Keep old negative findings with date and spellings, and re-check them when there is new information.
- **The control probe must be independent:** A second database that copies from the same index (Geneteka does not cover a place) is no counter-check.

**Observed:** repeatedly, in every session, 19 to 21.12.2026.

---

## Bot barriers, logins and the way in the browser

**Observations:**
- **szukajwarchiwach.gov.pl:** Incapsula challenge; pages only in the browser. Images directly from the image domain (see above).
- **FamilySearch:** Login (free), expires; the catalogue redirected without a login; the image directories (folder structure) could be read without a login through the browse interface, images could not. Only one viewer tab per account. The interface behind the search page: HTTP 429 after about 15 quick queries (23.12.2026, once). Locked films: only in a FamilySearch centre (22–23.12.2026).
- **Poznan Project:** automatic reading forbidden; read in the browser.
- **namensindex.org:** finding aid without captcha, name search with captcha; captchas are not processed.
- **GenWiki, DNB, Eurobuch:** Anubis (automatic check); not bypassed. If the page matters, ask the person doing the research to open it in their own browser.
- **Czech digital library (Kramerius):** For newspapers and gazettes of the years 1919–1930 the full-text interface returns HTTP 403 (copyright); of 270 hit pages 50 could be read; not bypassed.
- **Arcanum (newspapers):** only hit list without login; full text fee-based; the decision about costs lies with the person doing the research.
- **agkff.de** (Arbeitsgemeinschaft für karpatendeutsche Familienforschung, working group for Carpathian German family research): on 20/21.12.2026 HTTP 500 for every address (web server answers, application fails); not a negative finding, but unreachable.
- **Time-limited services:** The death book of a concentration camp memorial and Arolsen returned 429 and 503 ("too many requests"); try again later, use locally saved answers beforehand.
- **Search engines throttle** from about the middle of a session (Bing, DuckDuckGo, Brave delivered nothing more); the Wikipedia API is the more reliable route.
- **ARCHION viewer:** Image jump via `document.querySelector('select').value='<n>'` plus a `change` event; occasionally lands one number off; the buttons under the image ("Ansicht zurücksetzen", reset view, before zooming); with too many tabs empty tiles. The ARCHION place search takes no GET parameters, only the form `#churchbookSearch` (field `location_name`, optionally `from`/`to`) by `form.submit()` or POST by `fetch` with `credentials:'include'`.
- **Ancestry:** Place filter and name filter act as similarity; an unknown place is not filtered out; always a counter-check with a common name at the same place. Search by URL is possible: `…/search/collections/<Sammlung>/?name=<Vorname>_<Nachname>&event=_<Ort>&event_x=1-0-0&name_x=ps_ps&count=50`. The hits carry the Landesarchiv signature and image number. A click on a tool icon ("Download") can open a download URL; no intervention in the account, but be careful.

**Rules that have proved themselves:**
1. Research only in the logged-in session of the person, in a **tab of your own**, do not touch other people's tabs, close the tab at the end.
2. Do not edit, link or save anything in the family tree; no purchases, no forms except search forms; do not process captchas.
3. Do not bypass a barrier. If the way is blocked (bot barrier, 403, login), note the finding ("not reachable", date, error message) and ask the person to look in the browser.
4. Scripts: only at portals that allow it, with a pause between queries (0.5 s at a number database was retrieved without objection; Poznan Project forbids it).

**Observed:** 19 to 21.12.2026, several barriers seen repeatedly, most only once on one day.

---

## Sources on an unknown person with a name only (candidate search)

**What for:** When only name and year of birth are known of a person (for instance the father of a child named in a document, without a place of residence).

**How it works:**
- Candidate list by plausibility: spelling (all forms), year of birth, age at the event (here: age in the year of conception), place of residence, denomination, marital status at the time, source, assessment; write "none is documented as the father" and for each candidate reasons for and against.
- Exclusions with reason (too old, too young, other part of the country, other family name with similar appearance in writing).
- Check the distribution of the name (linguistics institute, name database; Wikipedia on family names); a name that the family considers "Czech" may have been Slovak for centuries.
- Further sources: casualty lists of the First World War (k. u. k. [imperial and royal], VHA-Digitální studovna with Kramerius API and OCR text stream; phrase search in the OCR), Honvéd name books, legionnaire database of the Czechoslovak Legions (csol.cz, records numbered consecutively by name), card index of the fallen, newspaper archives (Kramerius, ANNO, Arcanum), family tree and indexes.
- Press reports seen (snippets) serve only as a hint to files (criminal files in the state archive), not as evidence.

**Pitfalls:**
- **Same name ≠ identity.** Two men of the same name in two places: "Taufe und Verlustliste gehören sicher zusammen (Ort, Jahr, Name). Ob auch der Angeklagte derselbe Mann ist, ist wahrscheinlich, aber nicht bewiesen." (Baptism and casualty list certainly belong together (place, year, name). Whether the accused is also the same man is probable but not proved.)
- **A census without a hit says nothing about the time before** (the man was not in the village in 1930, may have been years earlier, and vice versa).
- **OCR errors in the name** escape the phrase search (an "n" read as "u", a different initial letter).
- **The hypothesis steers the questions:** The letter to an archive must not steer; ask only for date of birth, place of birth and home parish.

**Observed:** 21.12.2026, once (one pass with several helper agents).

---

## Lessons that apply everywhere

- **Before interpreting a gap, read the header line of the form.** A marriage without parents can mean that the form of that year had no parents column.
- **A negative finding in an exact search holds only for that spelling.** Search every spelling of the priests individually; a "not before year X" statement collapsed on the image.
- **The index place is not the place of the entry.** Film with two parishes, wrong assignment to a village of the same name, district instead of village, a place of a former province normalised to a place of the same name far away: look at the film in the catalogue, read the church in the image.
- **The index link is not the image.** It can point one exposure off; open the neighbours before calling an entry illegible or absent.
- **Locked and throttled is not absent.** A locked film and a 429 are tasks for later, not negative findings.
- **The end of filming is the end of the negative finding.** Books after 1895 in Slovakia are mostly with the parish office; baptisms of children of a marriage after the end of filming cannot be found, structurally.
- **Clarify coverage before the result** (database page, catalogue, finding aid, negative list), only then write "not found", always with a control probe.
- **Only what is digitised is indexed.** An index cannot list a volume that is not online.
- **Only images decide.** Index, other people's trees, database and OCR are hints; the entry that has been read is the evidence.
- **Other people's family trees are not a second source** if they are built from the same index entries; check editor and history.
- **House number always with year, never equate across decades.** Numberings change, sheet number and house number are two different things, second households are in the following lines.
- **The language of an entry follows the priest.** Hungarian entries are no proof of Hungarian origin, Latin spellings no proof of mistakes.
- **The bride's Standesamt first** if the marriage cannot be found in the bridegroom's home district; before 1874 only church registers.
- **A third source for losses of holdings:** directories of the authorities (Gausippenamt 1940/41), negative lists (EZA), FamilySearch inventories. The proof "was already not there at the time" ends further searching.
- **Competences are rarely what the map suggests.** The notary's office of a valley was in a third place, the registry office of a village in a neighbouring place. Read it up in the inventory of the holding before you ask.
- **Requests contain holding and signature as a question,** name the proofs and the languages one is asked for, and do not steer.
- **Do not bypass bot barriers,** note the finding and ask the person to look in the browser.
- **If a source has two views (film and item count), note both.**
- **Check the count on the image** (head of the image against the expected number), because intermediate caches deliver wrong images.
- **Read the neighbours:** godparents, witnesses, place of residence of the witnesses lead to relatives and to origin.

---

## What remained open or contradictory

- **Census 1921 in Slovakia:** An article (geni.sk) names it in the national archive, only 1930 and 1940 online; a forum post (2013 and 2015) says the 1921 sheets went to Prague and were lost there. Not decided; only a request to the archive settles it.
- **Slovak baptisms after 1895 at FamilySearch:** One file rates them "practically not indexed", another found for another part of the country 183 baptisms 1896 to 1910, so the area would be covered after 1895 as well. Check both by parish; coverage differs from parish to parish.
- **Image count at FamilySearch:** The same page bore different numbers in two sessions (film image against item image); the older count was later corrected. No uniform way of counting was fixed.
- **Register district 1895** for a village (seat of the district notary or otherwise) and **which districts exactly lie in the archive of a workplace** was not established (only newspaper reports).
- **All Slovak requests and the request in Poland are drafts**, not sent; no experience with response times, fees, actual competences or languages. The statement "information only in Polish" comes from a forum hint (2008/2010), the division "over 100 years in the archive, younger with the registry office" likewise; neither tested.
- **Legal position:** § 5 and § 18 of Act 154/1994 Z. z. were read from the consolidated version of 2025, not checked legally; who is an "entitled person", especially the borderline cases (great-nephew), was not clarified. The application of Act XXXIII/1894 to paternity notes rests on a page of the statute text; the paragraph number was inferred from cross-references.
- **Two sources on the same volume (Posen church register):** one end year (FamilySearch Wiki) against one eight years later (Gausippenamt card); not decided.
- **Guardianship of an illegitimate child in Hungary:** The assumption that the guardianship authority of the mother's home parish was competent is a conjecture according to the state of knowledge; the legal basis was not checked.
- **The observations on the bot barriers** (Incapsula, Anubis, captcha) are states of a day; whether they turn out differently with another browser, account or time of day was not investigated.
- **Fees:** For Slovak and Polish authorities the files contain no fee rates; only "reading room free, copies subject to a fee" (SNA, according to a specialist article) and "request to a Landesarchiv in Berlin 30 €" (not a foreign archive).
