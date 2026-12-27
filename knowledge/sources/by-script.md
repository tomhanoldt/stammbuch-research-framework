# Sources that can be queried by script (and those that cannot)

> Experience from a real piece of research (December 2026), generalised. Endpoints change: every call here is a
> starting point, not a promise. Before any negative finding, run a control probe with a term that must have hits.

**Basic rule:** everything except Go runs in a container: `docker run --rm -i ghcr.io/jqlang/jq:latest` (JSON),
`dpokidov/imagemagick:latest` (TIFF/PNG), `alpine:3.20` with `apk add poppler-utils` (pdftotext) or `unzip`.
Raw data goes to `scratchpad/web/<topic>/`. Only the deceased appear in queries.

---

## 1. Works by script

### NARA, National Archives Catalog (e.g. the NSDAP-Kartei, the NSDAP membership card file, series 12044361)

The web interface is a React app, but it uses an open proxy interface without a key:

```
# Search within a series (ancestorNaId = naId of the series)
https://catalog.archives.gov/proxy/records/search?q=<term>&ancestorNaId=<naId>&abbreviated=true&limit=100&page=N
# Text recognition of all pages of a film (100 pages per request)
https://catalog.archives.gov/proxy/extractedText/<naId>?page=N&limit=100
# Single image (TIFF, about 19 MB): path from the film's record
https://catalog.archives.gov/medialz/<path from the record>.tif
```

- The series search only checks whether two words occur **anywhere in the same film**, not on the same card.
  So download the film as text and filter it page by page: `nara-scrape/`
  (`go run . -naid <id> -term <name> -dump out/<id>.jsonl`), then grep locally.
- At most two to four parallel downloads, otherwise the server answers with HTML instead of JSON.
- About a quarter of the pages have no recognised text, and handwriting is often misread. For important hits load
  the TIFF and look at it yourself: two cards can lie on one image while the text recognition sees one.
- Structure of the NSDAP-Kartei: MFKL = Zentralkartei (central file; by surname, first name, date of birth),
  MFOK = Ortskartei (local file). The last pages of a film show cards twice.

### Deutsche Nationalbibliothek (German National Library): SRU interface (no key; the portal itself blocks scripts)

```
https://services.dnb.de/sru/dnb?version=1.1&operation=searchRetrieve&recordSchema=MARC21-xml&maximumRecords=50&query=<q>
# Queries: per=surname · per="Name, Vorname" · tit=word · idn=<IDN> · jhr<1995 · combination with and/or
# recordSchema=oai_dc gives compact Dublin Core, MARC21-xml the details (call number, extent, holding)
```

Evaluation without an XML parser:
`tr '\n' ' ' | sed 's/<datafield/\n<datafield/g' | grep -E 'tag="(100|245|260|300|351|500|520|700)"'`

Authority data (GND) as JSON-LD: `https://d-nb.info/gnd/<GND number>/about/lds.jsonld`.
Papers and autographs: Kalliope (`https://kalliope-verbund.info/`); the XML version of a record worked where the
HTML page blocked, and it gives more than the National Library's short display, for example a life story as running
text.

### Wikipedia: interface instead of web search

```
https://de.wikipedia.org/w/api.php?action=query&list=search&srsearch=<q>&srlimit=12&format=json
https://de.wikipedia.org/w/api.php?action=query&prop=revisions&rvprop=content&rvslots=main&format=json&titles=<title>
```

Only for general matters (places, institutions, contemporary history) and for public figures.

**A village's history there is a secondary source, often without references** (24 Dec 2026, once): the article on a
village that has become part of another municipality redirects to the main place, and its history section usually
cites nothing (probably a local chronicle). Use it as a secondary source and say so. It can still overturn a family
memory (in one case: from which year the children of a village went to school elsewhere), and that is then a question
back to the family, not a correction made silently.

### Crossref and PubMed: scientific publications

```
https://api.crossref.org/works?query.author=<name>&rows=20&filter=until-pub-date:2000
https://api.crossref.org/works?query.bibliographic=<title words>&query.author=<name>
```

Co-authors and institute addresses lead to the workplace of a person who published.

### Internet Archive and Google Books: the full text of out-of-print books

```
# every book, the lending library included, with snippets and without login (leave out page_target)
https://archive.org/services/search/beta/page_production/?service_backend=fts&page_type=search_results&hits_per_page=50&user_query="<name>"
# one book: user_query=<word> AND identifier:<id>
# a free item: its files, and a page in full resolution
https://archive.org/metadata/<id>
https://archive.org/download/<id>/page/n<leaf>.jpg
```

- The older `/fulltext/inside.php` answers "Item not available" for lending books, and `advancedsearch.php` searches
  metadata and free texts only. After about twenty quick queries the full-text backend answered with errors (HTTP
  400): query slowly and stop at the first error. On another day it answered HTTP 502 on about half of the
  requests and correctly about six seconds later: that is a flaky server, to be retried (`METHOD.md` §5).
- Of a free item `…_djvu.txt` is the text recognition and `…_page_numbers.json` maps the leaf to the printed page.
  Read the decisive lines on the page image, not only in the recognised text.
- **Google Books:** the public interface (`googleapis.com/books/v1/volumes`) runs without a key on a quota shared with
  everyone and can answer 429 on the very first call; then it is closed for the day.
- **Private book sites** sometimes hold an out-of-print book as a complete scan with text recognition. Before a negative
  finding, check that the scan is complete by its page numbers (`pdftotext`; mind the form feed before the page number).
- **"He is in book X" can mean a photograph.** A family note that someone is "immortalised in" a book may point to an
  unnamed picture, not to the text: search the text, then go through the picture section and its captions separately.
- **A "register" in a library catalogue may be the book itself:** an index of a song book found in a national
  library's catalogue turned out to be the table of contents of a song book that is online; look up the catalogue
  record before counting two sources.
- **Song books of the 1950s and 1960s** often say in the foreword or the list of sources who sang or told a song and
  when: such a line can show that an author or a relative was still alive then.

Observed: 24 Dec 2026, once each.

### BaSIA: indexed registers of the Greater Poland region

The search is a **POST** to the start page, field `q`; a GET on `/de/search` returns only the form:

```bash
curl -X POST https://basia.famula.pl/de/ --data-urlencode "q=<name> 100%"
curl -X POST https://basia.famula.pl/de/ --data-urlencode "q=<name> - <name2>"
curl -X POST https://basia.famula.pl/de/ --data-urlencode "q=<name> 86%, 1890-1925, <place> 30km"
```

Syntax: `Name 100%` (exact) · `Name 86%` (similar spellings) · `, 1865-1890` (years) · `, place 20km` (radius) ·
`Name - Name2` (two persons in one entry). **Check completeness**, decisive for reliable negative findings:
`https://basia.famula.pl/skany.php?lang=de&placeid=<id>&arch=<archive>&zespol=<holding>` shows how many books of a
holding are indexed. Hits link to the scan at szukajwarchiwach.

### Poznan Project: marriages 1800–1899

Search form by POST (`getresults.php`, `action=simple&lastname=<name>&threshold=100`). **The project expressly
forbids automatic reading:** single queries yes, no scraper.

### Geneteka: Polish indexes by voivodeship

```
https://geneteka.genealodzy.pl/api/getAct.php?op=gt&lang=pol&bdm=B&w=<woj>&rid=<parafia>&search_lastname=<name>&exac=1&draw=1&start=0&length=100
# bdm: B = births, S = marriages, D = deaths
```

The web interface loads the table afterwards: "Brak danych" (Polish: no data) can be wrong; control probe with a
name that occurs there.

### Verlustlisten (casualty lists) of the First World War

`https://des.genealogy.net/search/show/<id>` shows the single hit with the scan. The search form answers only with a
session (cookie); details in `newspapers-war-persecution.md`. Always cross-read scans, with the neighbouring line.

### Denkmalprojekt (war memorials)

Plain HTML, directly retrievable, sorted by place. These are transcriptions with misreadings, not evidence.

### Landesarchiv finding aids

Several Landesarchive (state archives) have finding aids that can be queried (the Berlin one at
`landesarchiv-berlin.findbuch.net`). The date ranges of a holding can contradict each other. Individual files on
persons are often not indexed by name online: a zero there says nothing.

### Address books of large libraries (example Berlin, Zentral- und Landesbibliothek)

```
POST https://digital.zlb.de/viewer/api/v1/index/query
# Berliner Adressbuch: PI 34115495_<year>
```

The text recognition of Fraktur is weak, names get lost: negative findings are only conditionally reliable. Image
sections via IIIF. Always note the district with the year.

### Newspapers

- **Neues Deutschland 1946–1990** (`nd-archiv.de`), full text, can be queried by POST:

  ```bash
  curl -sS -X POST 'https://www.nd-archiv.de/suche/' -A 'Mozilla/5.0' \
    --data-urlencode 'and=<term>' \
    --data 'author=&rubricId=0&s0_d=1&s0_m=1&s0_y=1946&s1_d=31&s1_m=12&s1_y=1990&modus=2&sort=2&fieldSelected=-1&display=1&search=Suchen'
  ```

  **`search=Suchen` is mandatory.** Without this field the server answers "Keine Artikel gefunden" (no articles
  found) for every query: the classic silent failure. `modus`: 0 = AND, 2 = exact phrase; `sort=2` chronological.
  Umlauts as UTF-8. Every response contains `Ihre Suche: <term>` (your search: <term>): check the echo. Read the hit
  counter with `grep -ioE 'Keine Artikel gefunden|[0-9]+ Artikel gefunden|100 oder mehr Artikel gefunden'` ("no
  articles found", "n articles found", "100 or more articles found"); if neither appears, the query is broken and
  the result is not zero.
  Two traps: an empty `and=` returns "100 oder mehr" (everything). And a term with an umlaut that has zero hits is
  silently dropped in a multi-word search; so also check umlaut names in ae/oe/ue spelling. The call did not work
  from every client: a control probe is mandatory.
- **Deutsches Zeitungsportal** (Deutsche Digitale Bibliothek): the web interface is behind a block for scripts, the
  Solr index of the newspaper issues is open
  (`api.deutsche-digitale-bibliothek.de/search/index/newspaper-issues/select`). Year filters do not work reliably.
- **ZEFYS**: images and ALTO full text of the GDR press freely via fixed addresses; the search only with a login.

Details on all three: `newspapers-war-persecution.md`.

### Victims of Soviet terror

- **Открытый список** (Open List, `ru.openlist.wiki`): MediaWiki, the full-text search is switched off on the
  server. What works is the structured form `Special:OlSearch` (name, place of birth, place of detention,
  nationality, year ranges) and `api.php?action=query&list=allpages&apprefix=<prefix>&format=json`. Via `allpages`
  one can check without gaps whether a name is in the directory: a reliable negative finding. URL-encode Cyrillic.
- Sacharow-Zentrum (Sakharov Centre; `sakharov-center.ru/asfcd/martirolog/`, usable without JavaScript, encoding
  CP1251) and "Возвращённые имена" (Returned Names; `visz.nlr.ru/person`, POST with field `lname`).
- The Memorial databases were not reachable in December 2026 (no DNS entry); the data lives on in the Открытый
  список.
- OBD Memorial, Podvig Naroda and Pamjat Naroda concern only the Red Army.

---

## 2. Browser only (block for scripts, JavaScript or login)

| Source | Obstacle | Way in the browser |
|---|---|---|
| **szukajwarchiwach.gov.pl** | block for scripts | advanced search, field *Sygnatura* (call number), then the scan number; the images themselves (`photos.szukajwarchiwach.gov.pl/<hash>_max`) can be loaded directly |
| **FamilySearch** | login | catalogue → place → category → film → image |
| **Geneanet** | 403 for scripts | surname and place |
| **online-ofb.de** (Ortsfamilienbücher) | block for scripts | open the address in the browser |
| **Volksbund Gräbersuche** (war graves search) | asks for details about the person themselves | the human fills them in |
| **Arolsen Archives** | web interface at times unreachable | name and first name; otherwise document by document through the archive tree (`newspapers-war-persecution.md`) |
| **Archivportal-D, Archives Portal Europe, Monasterium, actapublica** | block for scripts | in the browser |
| **invenio.bundesarchiv.de** | 403 on all paths | advanced search, field *Person/Institution* (person/institution) or *Bestand* (holding) with full text |
| **Russian memorial portals** (Бессмертный барак (Immortal Barrack), regional books of remembrance) | session, JavaScript, 403 | in the browser |
| **ARCHION, Ancestry, MyHeritage** | login, subscription | own files in this folder |

**A block is not circumvented.** Where a portal blocks scripts or forbids automatic reading, one reads in the
browser, page by page, at a human pace.

**Scripts inside a signed-in tab are still a load on the account.** Reading a result table with `fetch` in one's
own tab of a signed-in portal (Ancestry, ARCHION) worked and saved clicks (December 2026). Calling the interface
behind a search page in quick succession did not: FamilySearch answered HTTP 429 after about 15 queries
(23 December 2026, once), and the limit then holds for every agent and the person in that account. Pause between
calls, stop at the first 429, and prefer the normal page.
