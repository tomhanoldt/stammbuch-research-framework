# Handbook: closure periods, who holds what, techniques

> Working knowledge from a real research project (December 2026), generalised. It was learnt on German records;
> laws and fees change, and what is marked *(uncertain)* was not checked against the law or a fee schedule. Letter
> templates, the offices one by one, the rules for estimating dates and for tasks given to relatives are in
> `knowledge/REQUESTS.md`.

---

## 1. Closure periods: what one may see at all

**Personenstandsgesetz (PStG, the German civil status act) § 5 (5):** after these periods the registers of a
Standesamt (civil registry office) go to an archive and are open to everyone:

| Register | Period |
|---|---|
| births | **110 years** |
| marriages and civil partnerships | **80 years** |
| deaths | **30 years** |

**§ 62 (1) PStG is the sentence that matters most:** certificates are issued to the person, to spouses and to
**ancestors and descendants in the direct line, without showing any interest**. A child, grandchild or
great-grandchild is entitled whatever the period. Brothers and sisters need a legitimate interest, everyone else
a legal one.

**§ 62 (3) PStG** also opens a register *before* the period ends once 30 years have passed since the death of the
last person involved. For a birth these are the parents and the child, for a marriage the spouses.

**Kirchenbücher (church registers)** follow church archive law, not a statute: in practice baptisms are often
closed for 90 to 120 years, marriages and burials for 30 to 40 years after the last entry. It differs between the
regional churches; ask the church archive. *(uncertain)* What a portal shows online is narrower still and differs
volume by volume (`knowledge/sources/church-registers-archion.md`).

**Stasi records, § 15 StUG:** close relatives are spouses, children, grandchildren, parents, brothers and sisters;
more distant relatives only when there are no close ones. The application must make the purpose credible
(clearing up a fate, rehabilitation, protecting the person's memory) **and** prove the kinship. A contrary wish
of the dead person closes the file. The records are now part of the Bundesarchiv; whether the paragraphs still
apply unchanged was not checked. *(uncertain)*

**Outside Germany** every country has its own rule, usually stricter for the young volumes: registers younger
than about 100 years often stay with the registry office of the place, older ones go to a state archive
(`knowledge/sources/familysearch-abroad.md`).

---

## 2. Who holds what, and in which order to ask

| Office | Holds |
|---|---|
| **Standesamt** of the place where the event was recorded | registers within the closure periods; a certified copy costs roughly 12 to 15 € *(set by the municipality, uncertain)* |
| **Kreisarchiv, Stadtarchiv** (district or town archive) | civil registers handed over, residents' registers, school records |
| **Landesarchiv** (state archive) | what the state produced: courts, estates, land and mortgage registers, files of persecution and compensation |
| **Kirchenbuchamt, landeskirchliches Archiv** (church archive) | originals and films of the church registers |
| **Bundesarchiv** (federal archive) | military personnel records up to 1945, party and state records, the Stasi records, the Lastenausgleichsarchiv (expellees) |

**Order:** online index → Kreisarchiv → Standesamt → Landesarchiv. The place that recorded an event is the place
where it happened (the hospital's town, the bride's parish), not where the family lived.

**Expellees and refugees from the East:** the Heimatortskartei (a card index by home place, about 40 million
cards) lies with the Bundesarchiv in Bayreuth, Lastenausgleichsarchiv, with the Ost-Dokumentation and the files of
the equalisation of burdens. Whether it takes genealogical requests at the moment: `knowledge/REQUESTS.md`.

**How long it takes:** Standesamt 1 to 4 weeks, Kreisarchiv and Landesarchiv 4 to 12 weeks, the Stasi records
archive often more than a year. *(uncertain: from the offices' own pages, hardly any request of the original
research was actually sent)*

---

## 3. Portals worth knowing beside the big ones

- **Matricula Online** (`data.matricula-online.eu`): Catholic Kirchenbücher, free, no account; Germany in parts,
  Austria, Slovenia, Luxembourg and more. For Protestant families a cross-check at best.
- **Archivportal-D**, **Archives Portal Europe**, **Monasterium** (charters before 1700), **actapublica**: finding
  aids across archives; all four shut out scripts and work in the browser only.
- **Finding aids of the Landesarchive**: full text, by field and by the archive's plan; single files on persons
  are often not indexed by name, so a zero there says nothing.
- **Portafontium** and the Czech regional archives for Bohemia and Moravia; **Hungaricana** for estates and tax
  lists of the Kingdom of Hungary. Slovakia has **no central portal** for its registers.
- **Ancestry Library Edition** in the reading rooms of many town and state libraries and archives: the full data
  without trees, DNA and messages. The cheapest way to the indexes of the big towns' civil registers.
- **FamilySearch centres and affiliate libraries**: some filmed volumes are locked online (lock symbol) and open
  only on the computers there (observed 22–23 December 2026 for several films). Which centre is nearest and its
  hours are on the FamilySearch site; a visit is a task for a person, with film and image numbers prepared.

## 3a. Where a downloaded image is too pale or too large

Film images from the big portals come as large grey files (a FamilySearch download was 6300 × 10700 pixels,
23 December 2026). Cut the page head and the entry at full resolution and keep the original quality; lighten
with a tone correction (`-level 15%,100%` in ImageMagick, in Docker) instead of scaling the whole image down. Page
by page in the viewer, a screenshot after enough zoom steps is often as good and costs no download quota.

Experience with each big portal: `knowledge/SOURCES.md`.

---

## 4. Techniques

**Reading Kurrent and Sütterlin:** alphabet tables and exercises at `wiki.genealogy.net/Kurrentschrift` and
`suetterlinschrift.de`. A reading is safe when a second entry about the same person, written by the same hand,
confirms it (`knowledge/METHOD.md`, reading traps).

**Handwriting recognition:** Transkribus (`transkribus.org`) reads Kurrent with general models (as of 18 December
2026: 50 credits a month free, subscriptions from €99 a year; not tried in the original research); open-source
alternative: eScriptorium with Kraken. What a machine reads is a help for finding the line (QUAY 1), never
evidence, and "the machine found nothing" is no negative finding.

**Name variants, systematically:** write down for each line the spellings met so far and search with each:
umlauts as ae/oe/ue, ß as ss, doubled and single consonants, the forms of the neighbouring languages (in Slovak
registers women carry -ová, in Polish and Latin registers first names are translated, in Russian sources names are
transliterated back in several ways). Use wildcards and Soundex where a portal has them, and pieces of the name
where it has not.

**DNA:** autosomal tests carry reliably to about fourth or fifth cousins, that is back to around **1850**; they
are worthless for the 17th century. Y-DNA tests one pure male name line, mtDNA yields almost nothing. **DNA
supports or refutes a hypothesis and uncovers adoptions and unknown fathers; it replaces no document.** Matching
across companies goes through GEDmatch. A test is a decision of the family (`FAMILY.md`).

**Illegitimate children:** they stand under the mother's surname, in registers and indexes; the father appears, if
at all, as having acknowledged paternity, and a later marriage of the parents is a margin note. Under Hungarian law
(upper Hungary until 1950) a father's name in the civil register means he declared it before the registrar or in a
public deed; an empty father field proves nothing (`knowledge/sources/familysearch-abroad.md`). Guardianship and
maintenance files of the district court are the route to the father.

**Citing correctly:** archive, holding, shelf mark or volume, leaf or entry number, date; for portals the date of
access and the image number. Ask every archive for the shelf mark of what it found.

---

## 5. Books

- **Ribbe/Henning, Taschenbuch für Familiengeschichtsforschung** (Degener): the standard handbook in German.
- **GenWiki** (`wiki.genealogy.net`) and the **FamilySearch Research Wiki**: per region, which registers exist,
  where they lie, which years are lost.
- Local family books (Ortsfamilienbücher) and village chronicles: indexes with reading errors, never evidence,
  but the fastest map of a village.
