# Accounts: which there are, what they cost, when they pay off

State of the information: December 2026. Prices, terms and quotas change: check the provider's site before every
purchase. Which accounts this family has and what applies there is in `FAMILY.md`.

**Basic rule:** The human creates accounts, logs in, pays and cancels. The agent works in the logged-in browser
session, and only reads. Passwords appear in no file and no conversation.

---

## 1. In which order

At the start one needs **no** paid account. The order that has proved itself:

| Stage | When | What |
|---|---|---|
| **0. No account** | immediately | What is at home (questionnaire, section C), questioning the oldest relatives; free sources: Verlustlisten (First World War casualty lists), Adressbücher (address books) and the Ortsverzeichnis (gazetteer) of the Verein für Computergenealogie (Association for Computer Genealogy), Deutsches Zeitungsportal (German newspaper portal), Arolsen Archives, Polish state archives and indexes, Matricula (Catholic church registers), Denkmalprojekt (memorial project), authority data of the German National Library |
| **1. Free, with an account** | in the first week | FamilySearch; a library card or another login for the East German press at ZEFYS; Ancestry and MyHeritage as a free account (shows **whether** there are matches) |
| **2. Paid, time-limited** | only when a list of questions is ready for it | ARCHION pass for Protestant Kirchenbücher (church registers); trial subscription or a month at Ancestry (Standesamt (civil registry office) registers of large cities with images) and MyHeritage |
| **3. Offices and archives** | as soon as it is clear which certificate is missing | Standesamt, Kreis-, Stadt-, Landes- and Bundesarchiv (district, city, state and federal archives), church archives, archives abroad (`knowledge/REQUESTS.md`) |

**Agents share the account's limits.** Several agents in one account count together against its throttle
(MyHeritage, the FamilySearch search interface, December 2026). A portal with a search limit gets one agent at a
time; where several agents work in the same portal, each works in a tab of its own, never touches another's tab,
and leaves interfaces behind the page alone.

**A time-limited pass is prepared, not tried out.** Before the purchase there is a work plan: which volumes,
which years, in which order, and is every volume digitised at all and not closed? A pattern is in
`knowledge/sources/church-registers-archion.md` ("Work plan for a time-limited portal pass (pattern)"). In the initial research the bottleneck was never the quota but the time for reading.

## 2. The accounts one by one

| Account | What for | Costs and limits | For the agent |
|---|---|---|---|
| **FamilySearch** | worldwide indexes, microfilmed church registers and civil registers (many only as images via the catalogue), research wiki | free; browser only; the session expires. Some films are locked online and open only in a FamilySearch centre or affiliate library (22–23 Dec 2026). The search interface behind the page answered HTTP 429 after about 15 quick queries (23 Dec 2026, once) | search and read in the normal search page; enter nothing into the shared tree, enter nothing about living people; downloads from the viewer are allowed. `knowledge/sources/familysearch-abroad.md` |
| **ARCHION** | Protestant church registers of many regional churches, also of the former eastern provinces (Evangelisches Zentralarchiv), card indexes (Verkartungen) | pass from about €20 a month; observed quota of a monthly pass: 50 image downloads and 10 text recognition jobs; which years are online differs per volume | only in the logged-in tab; never order the text recognition yourself; downloads are allowed, within the quota. `knowledge/sources/church-registers-archion.md` |
| **Matricula** | Catholic church registers (parts of Germany, Austria, further countries) | free, no account | freely readable |
| **Ancestry** | Standesamt registers of large cities with images, address books, military and emigrant lists, user trees | free account: index with masked details. Subscription or trial subscription shows data and images (prices on 20 December 2026 according to the offer page: about €10 a month or €39 for six months after the trial). **Library Edition** free in the reading room of many libraries and archives | only search and read; images as screen captures or downloads are allowed; confirm no matches, send no messages. `knowledge/sources/ancestry-myheritage.md` |
| **MyHeritage** | user trees, newspaper clippings, register indexes | free account shows excerpts; trial subscription "Complete" 14 days. **Searches are throttled by time across the whole account**: with several agents at once the lists broke off after 15 to 20 searches ("daily limit reached"), with one agent and 45 to 90 s between two lists 33 searches ran the same day without a message (22 Dec 2026, three runs; the mechanism is not proved, but it is not a daily quota). Dates in trees copied from elsewhere can show day and month swapped | exactly one agent, 45 to 90 seconds between two search lists, record pages freely; never confirm "Smart Matches". `knowledge/sources/ancestry-myheritage.md` |
| **ZEFYS** (Staatsbibliothek zu Berlin, Berlin State Library) | newspapers; East German press in full text | search in the East German press only with login (library card, Google, ORCID or university login), free; images and full text of the pages are freely accessible | `knowledge/sources/newspapers-war-persecution.md` |
| **Verein für Computergenealogie** (genealogy.net) | Verlustlisten of the First World War, address books, Ortsfamilienbücher (local family books), gazetteer, GenWiki | free; membership voluntary | freely readable, some pages only in the browser |
| **Arolsen Archives** | people persecuted by National Socialism, camp files, transport lists, forced labour, displaced persons | free, no account; requests by relatives free of charge | freely readable; the web interface goes down at times (control probe!) |
| **Polish state archives** (szukajwarchiwach), **Geneteka, BaSIA, Poznan Project** | scans and indexes of Standesamt and church register records of the former Prussian eastern provinces and of Poland | free, no account | szukajwarchiwach only in the browser; Poznan Project forbids automatic scraping |
| **Volksbund Gräbersuche** (war graves search) | war dead and their graves | free; the search asks for details about one's own person | the human fills it in themselves |
| **Bundesarchiv** (federal archives; research application invenio) | finding holdings, ordering files | free account for orders; fees for research and copies | read finding aids; the human submits applications |
| **Transkribus** | handwriting recognition for Kurrent (old German handwriting) | 50 credits a month free; above that subscriptions (as of 18 December 2026: from €99 a year) | the result is a reading aid (QUAY 1), never evidence |
| **DNA providers** | hypotheses about kinship up to about the fourth or fifth generation | once per test | decision of the family; nothing for agents |

Further free sources without an account (newspaper portals of other countries, victim databases, library catalogues)
are in `knowledge/SOURCES.md`.

## 3. What operation needs

| What | What for | Note |
|---|---|---|
| **Claude Code** with an account at Anthropic | main thread and background agents: they do the research and write the stories (`knowledge/STORY-BRIEF.md`) | nothing beyond the account. An API key is optional: with one, `make story` calls `claude -p` for one story (about $1 to $2 in December 2026), one run at a time. Research agents run on a cheaper model |
| **Browser extension for the agent** (Claude in Chrome) | portals that work only in the logged-in browser | the human logs in, the agent works in tabs of its own |
| **Docker, Go, make, git** | tools and app | none of them needs an account |
| **Git hosting, private** (optional) | backup of the research folder | only a **private** repository: the folder contains details about living people. Pushing is a separate, explicit commission |
| **Private network** (e.g. Tailscale; optional) | the family reaches the app without it being on the internet | for each family member the provider's app and an invitation; planned in the initial research, not tried out |

## 4. What an agent does in no account

- log in, enter a password, solve a two-factor prompt or a CAPTCHA,
- take out, renew or cancel a subscription, buy anything or trigger a paid function (not even "order text
  recognition"),
- upload the family's data, create or extend a tree, confirm or reject matches,
- write messages, submit forms or requests,
- search for living people,
- get around a bot block. If a portal blocks scripts, read in the browser, page by page,
- keep querying after HTTP 429 or a limit message: that is the portal asking to stop. The limit counts for the whole
  account, so other agents and the person lose their searches too.

If a session expires or a portal reports a limit: stop, note it in the report as OFFEN (open), report it to the
human. A limit is not a negative finding.
