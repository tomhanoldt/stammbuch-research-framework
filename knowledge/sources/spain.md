# Spain: registers, press, official bulletins, war and repression, the dead of recent years

> Experience from a real piece of research (23 and 24 December 2026), generalised: it contains no details about the
> family it was learnt from, and the names in the examples are made up. Portals and offices change their interface,
> prices, holdings and rules; observations therefore carry their date. Anyone who experiences it differently adds
> that here (with a date).

All observations come from sessions on 23 and 24 December 2026. "Once" means: seen in only one session. Almost
everything here was seen once; take a call that is written out as what worked that day. How people were named and
which of several given names was used: `knowledge/NAMES.md`.

---

## 1. Where the records are

| Record | Where | Caution |
|---|---|---|
| Parish books older than about 100 years | the diocesan archive | holdings differ widely: some dioceses publish only an inventory and answer by e-mail (parish, year, both surnames, parents), one had indexes online, one holds only microfilm copies of its parishes to 1900 |
| Younger parish books | the parish office | the inventory of the diocesan archive shows per parish which volumes were deposited: often baptisms to the 1930s, marriages and deaths only to the 1890s |
| Civil register (from 1871) | the civil registry of the town; old books of towns around the capital were moved to the central registry | the law of 2011 makes the old books historical heritage to be moved to the provincial historical archives; the first such order dates from 2025 |
| Notaries older than 100 years, courts, mortgage offices | Archivo Histórico Provincial | |
| Residents' lists (padrones), conscription (quintas) | the municipal archive | rarely an online catalogue; some towns publish them, one as a public cloud folder: the inventory's title shows the last year, read it before searching |
| Prison files of the Franco period | the provincial historical archive, or the prison | |
| Who holds what | the Censo-Guía de Archivos (censoarchivos.cultura.gob.es): address, hours and custodian of every archive and fonds | it also names who holds old civil-register books |

- **Check the diocese before the archive.** A village in the north of a province can belong to the archdiocese of
  the neighbouring province's capital. The archdiocese's own parish list decides. Addresses and opening days change
  (one archive had moved and opened two days a week, one receives visitors only by appointment, one answers requests
  at a separate address): confirm on the diocese's current page. An official PDF with a date in its file name beats a
  search excerpt or an older guide.
- **Prices seen:** 5 € per image and 31 to 43 € per literal copy at one diocesan archive (price list of 2022);
  3 € on site, 6 € remote, 15 € literal at another; a search by request about 10 € at a third.
- **There is no "100-year rule" in the law.** Guides repeat that civil-register entries open after 100 years
  (births) or 50 (marriages, deaths). Neither the civil-register law of 2011 (articles 80 to 84), nor the ministry's
  questions and answers, nor the regulation of 1958 (article 17) says so. What they say: certificates are free;
  spouse, partner and relatives in the direct line up to the second degree are presumed to have a legitimate
  interest; everybody else states a purpose, and family, historical or scientific research is expressly allowed; a
  judge is needed only for specially protected data of the dead. Ask for the *certificación literal* (the default is
  an extract). Online the ministry's site issues a PDF at once, with the state's electronic identification, only
  where the office is digitised; otherwise by post, and offices that are not computerised must be asked in person.
- **Censuses of the 18th century are counts**, per town (the statistics office publishes them); names are only in
  local lists. For people use the Ensenada cadastre of the 1750s: the general answers are digitised on PARES, the
  household books lie in the provincial historical archives on microfilm.
- **A company's archive can be the archive of a town's families.** One state company's historical archive holds over
  100,000 described units from the 17th century on and opens to researchers after an e-mail with topic and purpose.
  Whether staff or hospital series exist was not stated: ask before travelling.
- **The census series of a municipality** (every national census) stands in the raw text of its article in the
  Spanish Wikipedia.

## 2. FamilySearch for Spain

**What for:** indexed parish records to about 1900 (marriages into the 1930s), filmed parish books with machine
transcripts, some civil records. No civil registration of the 20th century for the capital; its cemetery collection
gives name, burial date and cemetery only. People born after about the 1910s are hidden as possibly living.

**Before anything else: is it there, and can it be read at home?**
- Some towns have no parish registers on FamilySearch at all (check the place page, also under the old province). A
  film series can have a gap of a decade in the middle: read the item's film list (`/search/catalog/<id>` lists every
  film with its DGS number).
- The tooltip on a film row's format icon says whether the images open at home or only at a FamilySearch Center.
  The "Images" place search lists only what opens at home: a quick test. Whole dioceses are locked (a large city's
  parishes in the south, the films of a rural municipality in the north-west), a neighbouring diocese open.
- The catalogue's place page hides its results under a collapsed heading "Church records (n)".

**Record search (index):**
- Every Spanish query needs a collection and an exact surname, otherwise records from the Americas flood the list:
  `f.collectionId=1784529` (Catholic Church Records), `1500692` (Baptisms), `4474509` (Civil Records);
  `q.surname=<X>&q.surname.exact=on`.
- A place filters only as `q.anyPlace=<Town>, <Province>, <Region>, España&q.anyPlace.exact=on`; without `.exact`
  it only sorts (the wanted entry was 19th of 1,310). With `.exact` an entry indexed under an old place name
  vanishes: try the old name and old spellings of the surname.
- **The strict parents search:** `q.fatherGivenName` + `q.fatherSurname` (+ `q.motherGivenName` +
  `q.motherSurname`) with `q.anyPlace` returns a handful of hits where loose queries return thousands.
  `q.motherSurname` alone does not filter; `q.birthLikePlace` misses christenings; spouse fields do not filter;
  `count=100` works in the address.
- **A bride can be filed under her second surname only** (a woman "García Pérez" as "Pérez"): search the father by
  his own name. Parent columns of marriage entries are sometimes scrambled; years like "1000" or "0921" are
  artefacts of the indexing.
- Results load late: read the page after about five seconds, or a false "0 results" appears.
- **Index coverage is not film coverage.** A parish whose film runs to 1900 showed mainly burials and marriages in
  the index. Small municipalities can be almost absent. Run a control with a common surname before an index zero
  counts as a negative.

**The films:**
- The viewer's names panel lists names per image where the record search finds nothing (a child read there: 0 hits
  with the exact place, garbled lines without). An index negative for such a parish is no negative: browse the
  film. Jump: `/en/search/catalog/film?dgs=<DGS, 9 digits>&cat=<catalogue id>&i=<image-1>`.
- The viewer has a machine transcript of each image (button "transcript"). The page-text tool does not return it;
  read the page's own text. Typing the image number into the image field jumps far. A film of about 1,300 images
  took about 40 minutes in a background loop; the viewer slows after about 100 images and a reload fixes it (the
  first image after a reload can be stale); a loop stops while its tab is in the background.
- **A transcript negative is no negative.** One transcript dropped the first given name, written large at a line
  end, and the whole margin with the child's name and a later note of the marriage; surnames come out as other
  words; transcripts of the 18th century are badly garbled, marginal headings read better. Search the transcript by
  the parents' names, then read the image with its margin. Margins of baptisms of the 1890s carry marriages up to
  the 1920s.
- **Full-text search over all films of a town** (`/search/full-text/results`): `q.place=` only adds the word to the
  keywords; filter with `q.anyPlace=Town, Province, Region, Spain` or, for one film, `q.groupName=<9-digit DGS>`.
  Several phrases are OR-ed: search one exact phrase as the entry writes it. "Couldn't complete" usually works on
  the second load. It found marriages, burials and baptisms in a few calls that a scan film by film had missed.
  Films locked to Centers show hits by title only. Civil death entries of one province, 1868 to 1911, sit inside
  files of "Government Pensions" and are found by town.
- Baptism books carry a handwritten index by first letter at the front of the volume (folio numbers, in folio order
  within each letter), or a child index of about fifty images at the end of each year: the cross-check for a
  transcript. Baptisms of the 1820s name no grandparents; by the 1850s they name all four, the father's trade and
  the street.
- Download: in the image view the toolbar icon saves the full-size picture at once (`<DGS>_<image>.jpg`); in the
  transcript view the same icon opened a dialog that delivered nothing. When it fails: full screen and a zoomed
  screenshot.
- **Take a film's number from the catalogue, not from an earlier report.** The catalogue's "Film/Digital Notes"
  list every film of a place with its DGS number; a number carried over from a report turned out to be a census
  of another country. A book without an index can be read image by image through the machine transcript
  (`view=fullText` on the image's address); it misreads surnames badly, so search for the second surname or the
  parents as well. The full-text search can fail on one film while others answer: a control search on another
  film tells a broken film from a broken service. The distance between folio and image number shifts within a
  book: check the date on the image. With the transcript panel open, a click by coordinates can land on "Save
  record": click by element reference.

## 3. Ancestry and MyHeritage for Spain

General experience: `sources/ancestry-myheritage.md`. What is particular:

- **Ancestry is thin for Spain:** index collections only (baptisms, marriages, deaths, masked without a
  subscription and without images), a few provincial sets, a cemetery index, a phone-book index of 1999 to 2015
  (living people: never search). The catalogue needs `limitToCountry=0` on the German site, which otherwise hides
  collections of other countries; `record_f=_5208` filters to Spain; `search/categories/42` with `name_x=1_1`
  searches trees with exact given name and surname. An exact search for a double surname finds nothing in trees:
  first surname exact, place and year as weights. `search/?name=_<surname>&birth=_<town>&birth_x=_1-0` gives an
  exact birthplace; prove it with a control surname.
- **MyHeritage drops the second surname** in the global search ("García Pérez" becomes "García", millions of hits),
  and its filters only rank; trees from the Americas outrank Spanish ones. What makes it usable:
  `exactSearch=1` with `fnmo.1` and `lnmo.1` plus a place (`qevents-event1=Event+et.any+ep.<town>+epmo.exact&qevents=List`;
  with `qevents=event1` the place is silently ignored) or a year. Lists shrink to 0 to 25 hits and "no result"
  becomes a real negative (control: a known person came back 1 of 1). The place filter matches the first word of a
  town's name. `ln.<surname>` plus place lists everyone of that surname, also as second surname. Spouse and parent
  fields still only rank. Search lists at 20 to 60 seconds apart met no throttle.
- MyHeritage mirrors the FamilySearch tree; tree records carry years without sources, and a misread year is copied
  from tree to tree. Its sidebar leads to trees on other platforms with the parents' names. **Small private trees
  write a birth year into the death field** (a man "died" a quarter of a century before his own wedding): read
  every date against the rest of the record. For a compound surname, search the rare second surname with a place;
  Ancestry takes compound surnames as they are.
- **Reading many result pages from a page script:** load them in an iframe that lies off screen (one hidden with
  `display:none` does not render) and keep every wait under about 25 seconds, because the tool call ends at 45.
  About 35 searches with gaps mostly over 45 seconds ran without throttling.
- **OldNews on MyHeritage** indexes the Gaceta de Madrid, the BOE and provincial bulletins. Court summonses there
  give age, trade, birthplace and the parents' first names. Its summary can misstate the court and the charge: read
  the image (section 5). It also covers regional papers of the 1920s and 1930s, whose notices name a married woman
  as "X de Y" with her husband's surname: a way to find a couple.
- Villages with similar names mix in prefix searches. Geneanet indexes the electoral rolls of 1946 per village;
  snippets appear in web searches, the pages need a login, and its anonymous search turns into a login wall after a
  few views.

## 4. Press

- **Hemeroteca Digital of the national library (BNE):** GET search; dates as ISO (`1955-01-01`; day/month/year
  silently gives 0); several quoted phrases are ANDed across a page. The address needs `p=0%7E0%7E0%7E0` and `g=e`,
  otherwise it reports nothing even for famous names; the short form
  `/hd/es/results?o=&w=<q>&f=text&d=date&d=<from>&d=<to>&l=50&t=date-asc` (paging `&s=`) worked where the long one
  returned 0. It answers in 30 to 60 seconds; fetching result pages from the page is much faster than clicking;
  large result sets can freeze the tab. Titles still in copyright (after about 1940) show the OCR snippet but the
  page only on computers in the library: such a hit stays an index (QUAY 2). **The OCR can join two neighbouring
  advertisements into one snippet**: never take a name from an advert snippet without the page or a second
  occurrence.
- **BVPH (prensahistorica.mcu.es):** refuses scripts (403); the search is a POST with `busq_general`,
  `general_ocr=on`, `secc_GEN=on`. Only quoted phrases are usable (unquoted words are ANDed anywhere on the page).
  One day is `busq_rangox_…`, a range `busq_rango0_…` + `busq_rango1_…`, dates as dd/MM/yyyy. Its date range
  filters by the span of the periodical, not the issue: filter the dates afterwards. The title field matches
  substrings. Page images: `/es/media/object-view.do` with the image id and `formato=jpg`. It holds many provincial
  bulletins and trade journals (a book-trade journal lists authors with their address) and few titles after 1953.
  **Measure a bulletin's coverage first** with one common word, the title filter and windows of two years: one
  bulletin had three stretches of a few years only, and a run can miss single years (`busq_periodo=<YYYY>` with
  a common word shows it) before a name is called absent. The OCR text of one page:
  `/es/catalogo_imagenes/descargarTextoOCR.do?path=<group>&posicion=<n>`. Searching the OCR of every hit page for
  the full name removes the namesakes and the chance hits, and serves as the control probe.
- **Regional portals:** the press of the Canary Islands on two university portals with a shared GET pattern (one
  partly restricted after about 1980). **Galiciana:** the metadata search on galiciana.gal does not search the text;
  the full-text press search is on biblioteca.galiciana.gal. Accents change the hits. The OCR of a page can be
  downloaded (`descargarTextoOCR.do?path=…&posicion=…`), a search restricted to a year (`busq_periodo=YYYY`) and
  sorted by date (`campoOrden=fechapublicacionorden`). The download of a page image asks for a robot check: do not
  pass it. From inside an open page of the portal a script can fetch the OCR text, the word coordinates (ALTO) and
  the search counts, and the full page image opens at `/gl/media/object-view.do?id=<image id>&formato=jpg`; the
  image id of page n is the id of page 1 plus n − 1, which gives exact crops without the download. Read boxed
  adverts on the image, never from the OCR: it dropped the second surname that identified the man. Provincial
  bulletins of the 1970s (electoral lists, tax lists, licences, candidate lists) place whole groups of siblings
  in one town.
- **A region's virtual library can hold what the national portals lack** (seen with the Biblioteca Virtual de
  Castilla-La Mancha, `ceclmdigital.uclm.es`, which is not the region's heritage portal): a daily from the 1940s
  to today with full text and open page images, titles still in copyright included, the provincial bulletin from
  the 1830s and town bulletins. Earlier rounds had concluded that the daily sat only behind the national
  library's copyright wall and that the bulletin was not digitised: look for the region's own library before
  writing that down. `curl` gets HTTP 403 (a browser check that passes silently in a normal tab): use the browser.
  Search: `/results.vm?o=&w=<query>&f=&l=50&t=%2Bcreation&g=pages&s=<offset>&c=1&lang=es&view=prensa`; a page as
  an image: `/pdf.raw?query=id:<id>&page=<n>&jpeg=true`, without `&jpeg=true` a one-page PDF with a text layer.
  Searches take 5 to 15 seconds. **Its word index misses a name with one wrong OCR letter.** The portal lists
  every issue of a title by date: download a run of issues (a few hundred pages) and search their text locally
  to find what the index misses.
- **What the local press and the bulletins carry:** the centenary column of a local paper ("a hundred years ago
  today") can hold a wedding that the surviving old press no longer has; edicts on the re-registration of land
  ("expedientes de dominio", "reanudación del tracto") list the old registered co-owners by full name, often a
  whole set of siblings; provincial bulletins print extracts of council minutes (appointments) and the
  subscription lists after a disaster, with every municipal employee and his post. They print no complete
  conscription lists, only edicts for absent conscripts.
- **Copyright pages of the national library's press portal give their text as search snippets:** further probe
  words in the query bring up further snippets of the same item.
- **The OCR turns surnames into other surnames.** Before a name counts as a different person, read the image or the
  same notice in another paper.
- **An interview that continues on another page** can go on at the top of the same block there, not at the foot
  of the column where the eye looks for it: read the whole page before the text counts as cut off.
- **Court columns around 1910:** a provincial court published its lists of jury trials three times a year, about a
  month before each four-month term, in the dailies of the region; a case absent from a list was not set for that
  term. Notices of files received name the court of origin and the first accused ("against X and others, for …").
- **Paywalls:** one large daily's archive returns dates and pages after a person passes the bot check, but every
  page needs a paid subscription: use it to find the day, then read that day elsewhere. With the subscription:
  its index matches words across commas, so line-ups and lists give many false hits; the yearly box "a year ago
  today" lists the city's deaths of a year earlier, a cheap source of death dates; the page PDFs lie on a
  separate host that answers 403 without the session, and their path changes with period and supplement: take it
  from the preview page and save in a tab on that host, never build it and never copy cookies. The bot check came
  after fast fetches by script and again after about 40 quick page views; at about 20 seconds per view more than
  50 went through. An empty HTTP 202 is the challenge, not zero hits. Two regional dailies show
  their archive only after accepting personalised advertising or subscribing (declining leads to a second wall).
  The printed issues are in the national library's reading rooms and in the regional conservation centres;
  provincial public libraries keep the paper: a visit task with the exact headline and page.
- **An event known only from family tradition** (a crime, an accident) stays unfound over decades of press without
  a year, a place or a ship's name: agency notes give first names or ages only. Ask the family for one fixed point
  before searching. Stage artists give their real name and birthplace in interviews: search the stage name as a
  phrase, also for adverts late in a career.
- **Parish and municipal bulletins**, local magazines: they list baptisms and weddings by name and parents. Their
  text layer is in columns and jumbled: read the page. Where a town's virtual museum is offline, see section 8.
- **The ISBN database** of the ministry of culture (advanced search by author) lists every registered book of a
  self-publishing author with year and publisher, not before about 1972.
- **The national library's linked data (datos.bne.es):** an author who published with a small press or alone often
  stands as the publisher with the own street address, so the editions give an address history. Every field of
  an edition is in `/resource/<id>.ttl`; the authority page of a co-author lists titles that are missing under the
  first author.

## 5. Official bulletins and court summonses

- **BOE:** the full-text search (`boe.es/buscar/boe.php`, text field `campo[3]=DOC`) covers only documents with a
  text version, practically from 1960. The historical collection (`boe.es/buscar/gazeta.php`, `campo[4]=DOC`, dates
  `campo[8]=FPU` with `dato[8][0]`/`dato[8][1]` as yyyy-mm-dd) searches the OCR of every page of the Gaceta de Madrid
  and of the BOE 1936 to 1959, with quoted phrases. The result list shows no snippet: download the PDF and read its
  text with `pdftotext -layout`; table OCR splits letters, search with wildcards. It can be scripted from a tab of
  the site (same-origin requests). In lists with several columns it can match across two neighbouring names: read
  the page before accepting a hit.
- Lists of civil servants and soldiers write "Surname Surname, Forename".
- **Court summonses** (edictos) name age, trade, birthplace and the parents' first names, and so reveal brothers and
  sons; some name people as "X, known as Y". Page PDFs of the Gaceta download with plain curl; find the column with
  `pdftotext -bbox`, cut it out with `pdftoppm -r 300 -x -y -W -H`. The court edicts of 1936 sit in a separate
  annex whose OCR is too poor for the phrase search: list the day's documents and search their text.
- **Lists of owners in expropriations** ("relación de afectados"), in the BOE and in newspapers, name land owners
  with their parcels.
- **Regional bulletins name staff:** when a public company's staff passes to the health service, and in lists of
  permanent staff, as "Surname Surname, Name | category"; a web search finds them in comma order. Identity-number
  columns are masked or must not be copied. No birth date: the identification stays "very probable". For living
  people this is evidence of work, to be used with the restraint the family's rules ask for.
- Some provincial bulletin servers refuse automated access altogether: a limit, not a negative; a person opens it.
- **The same court warrant in two prints can differ in a detail** (the provincial bulletin and the Gaceta gave a
  different civil status): read both prints before it counts as a contradiction about the person.

## 6. Army, civil war, repression

- **Whom to ask:** the army's institute of military history publishes a guide (February 2021) that assigns each kind
  of personnel paper to an archive: service records of officers and soldiers after 20 years to the general military
  archive in Segovia; troop files before the call-up of 1900 there too, from 1900 in Guadalajara; nominal lists of
  the civil war (no personal files) in Ávila; courts-martial at the territorial military court of the old captaincy
  (five courts), files before 1988 mostly in the general and historical archive of defence. A request needs name,
  date and place of birth, parents' names, call-up year and unit; personal data open 25 years after death or on
  proof of kinship, and what is older than 50 years is usually granted.
- **PARES** is a page built by script (read the rendered page); accents are not needed. Repression cards are titled
  "Ficha de <Forename> <Surname> <Surname>" and only point to a file, which the documentary centre of historical
  memory sends on request. The cards carry no birthplace; only the descriptions "Sumario contra X" carry place index
  terms. **The memorial book of Spaniards deported to Nazi camps:** never open the search address directly, and
  clear the field before typing (the browser refills old text and gives a false "no result").
- **The Causa General** is digitised per town without a name index: read the lists "Estado nº 1/2/3".
- **buscar.combatientes.es** (war dead, pensions, courts-martial) sits behind a bot check: a person passes it. After
  that the result pages can be read (`/resultados/<Forename>/<Surname1>/<SURNAME2>`, or `-` for none). Each record
  names its source and links to it; the regional archive portal behind many of them describes court-martial files
  with place index terms and the office that answers (`/opac/app/results?q=<words>&ob=re:1`).
- The air force's historical archive publishes its index of court cases as one searchable PDF. One capital's list
  of people shot after the war is a PDF that refuses scripts: read it in the browser, by page. One region's
  database of victims needs accents and matches substrings. Local memory associations publish victim lists checked
  against cemetery and civil registers. The ministry's virtual library of defence (official gazette, army yearbook)
  was down for maintenance on both days.
- **Emigrants who died in France:** the French deaths file since 1970 (deces.matchid.io) lists everyone born in a
  given foreign town: `birthCity=<town>` with spelling variants (the name is often garbled); free text with several
  words often returns 0; paging is `page=<n>`. Such a list shows the migration pattern and the family names of a
  village even without a direct hit. Naturalisations in the French official journal after 1947 are not searchable
  in full text. A memorial's research aids list the refugee series in French archives.

## 7. Cemeteries and the dead of recent years

- Many towns embed the same cemetery search (bacanti.com, "CementerioWeb"): the first surname is required and
  matches as a prefix; an empty result comes as a script alert and leaves the old list on the screen; a very common
  surname alone can return "no data": add the second. Two large cities' municipal cemeteries have no public name
  search (telephone, e-mail or in person). Find a Grave's country filter failed a control probe.
- **Recent obituaries (esquelas):** the aggregators show name, age and times; **the family is in the funeral home's
  own PDF** behind "Ver esquela": spouse, children, children-in-law, brothers and sisters. Search first name, first
  surname, place and month without quotation marks: a second surname the family remembers wrongly hides the record
  completely. The spouse's surnames in the esquela then unlock the press. Esquela portals keep only recent deaths.
- Esquelas of the 1940s in the regional dailies name the parent still alive, all children, children-in-law and
  siblings ("ausente": living away, often emigrated).

## 8. Lessons that hold everywhere

- **A bot check is for a person.** Where a portal asks for one (press archives, the combatants' search, an image
  download), a person passes it or the source waits; afterwards the pages can often be read. A browser tool that
  refuses to show a page's text is a limit as well: do not reshape the text to get past it; report the block and use
  what is visible.
- **A site that is down may be in the Wayback Machine.** `https://web.archive.org/web/2025id_/<address>` returns the
  raw file, and the CDX interface lists every archived file of a site (it is offline at times). One file at a time
  (parallel requests were refused). The raw replay cut files at exactly 1,048,576 bytes: check the size, a large
  PDF cannot be read this way. **Cap a bulk download:** a few hundred PDFs took over an hour, half the value came from a handful of
  titles, and about a fifth were images without text, which a text search misses. List the titles first, fetch the
  periodicals likely to name the family, keep the rest as a list.
- **A press archive that refuses scripts serves its PDFs to the browser:** open the PDF's address so that the
  browser's own viewer shows it, wait until it has rendered and click the viewer's download button (a fetch by
  script from inside the page returned the frame, not the PDF). The browser allows one automatic download per site
  and then blocks the rest until the person allows automatic downloads for that site: ask at once, do not change
  the setting yourself. Page PDFs arrive reliably, whole issues of tens of megabytes mostly do not: count the
  files (`knowledge/METHOD.md` §5).
- **Local blogs and a town's virtual museum can hold the only biography of a local figure, and blogs turn
  private:** take screenshots early. The prologue an author wrote for a local-history book can be autobiography
  (the year of arrival, the street, scenes of childhood), and the museum's scans carry a text layer. A web search restricted to a site's domain still returns its text while the
  site is down.
- **Check a video before citing it:** YouTube's public oEmbed address
  (`https://www.youtube.com/oembed?url=<video address>&format=json`) returns the title and the channel of one video
  without loading the page. Families keep a dead relative's recitals on a channel in his name, on YouTube or Vimeo.

## 9. What remained open

- Geneanet's anonymous search after the login wall; the Arolsen online search returned no rows on these days (see
  `sources/newspapers-war-persecution.md` for what helped before); provincial bulletin servers that refuse every
  automated request, to be tried from another network by a person.
