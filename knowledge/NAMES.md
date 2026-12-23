# Given names: which one a person went by

> Written on 23 December 2026, when a second family started from this framework and brought a second naming
> tradition with it. The reading rules in sections 3 and 4 come from the original research (repeatedly seen
> there; the cases are in `PROOFS.md`, pattern 23 and "Several first names, call name"). The statements about
> traditions in section 2 come from the pages listed in section 6, **from summaries of a search on that day,
> not from reading the pages in full**: take them as a map of what to expect and check the page before you rely
> on a number or a date.

Someone baptised with three or four given names was called by one of them, or by a short form of one. Registers
write all of them, later papers often only one, a family remembers the short form. Whoever does not know which
name a person went by searches under the wrong one, merges two brothers or splits one man in two, and writes a
story about "Johann" that nobody in the family recognises as Fritz.

## 1. The words

- **Given names**: all names given at baptism or birth, in the order of the entry.
- **Call name** (German *Rufname*, Spanish *nombre de uso*): the one of them the person was called by. It is a
  matter of use, not of law, and it can change in the course of a life.
- **Short form**: what the family made of it (Fritz, Lotte, Lola, Paco). It is in no register and often the only
  form a relative remembers.

## 2. What to expect

### German-speaking registers

- **Several given names are normal; the call name has no fixed place.** Researchers report it second or third
  as often as first, and in some regions the last name was the usual one. A rule "the first" or "the last" is
  wrong as often as right; it holds for a parish and a time at best.
- **An underlined name marks the call name, where and when a register did that.** Civil birth entries before
  about 1960 usually underline it; church registers did so in some regions and periods only (one researcher
  finds it in formerly Prussian Westphalia about 1820 to 1850). No underlining says nothing, and an underlined
  name still does not prove everyday use.
- **In law all given names have the same rank** (Federal Court of Justice, 15 April 1959): a person may go by
  any of them and change it. Identity papers list all of them in the order of the birth entry; since 2018 a
  person may have them re-ordered at the registry office.
- **A change in life happens**: from the first to the second or third name, at a confirmation to the name of the
  sponsor, after a move, in a trade.

### Spanish registers

- **Compound and multiple names are normal**: three or four baptismal names, of which one or two were used. The
  name in use can be any of the string, not necessarily the first.
- **Where the names come from**: grandparents (the first-born first, often with the same grandparents as
  godparents), godparents, parents, and the saint of the day of birth or baptism. How much the saint's calendar
  counted differs by region and time: an ethnographic atlas of the Basque Country and Navarre describes
  compound names of the day's saint plus a grandparent's or godparent's name, with the priest deciding in
  villages; a count for a parish near Córdoba (1775 to 1790) finds the saint of the day in about a quarter of
  the boys' compound names, behind grandparents' names and the parents' own choice. In the atlas's own sample of
  baptisms from 1983 no child was named after the saint of the day any more.
- **Seen in one family's registers** (central Spain, nineteenth century, about fifteen baptisms; reported from a
  research folder on 23 December 2026, one family, many entries): the name in use was the *first* given name in
  every case but one, where it was the last two of four, a Marian name; and the *second* given name was the
  saint of the day of birth in about half of the baptisms, twice the share of the Córdoba count (the dates were
  read on the images; the feast days were looked up in an online calendar of saints and not checked one by one). So the
  saint's name is often there and seldom the one used, and how often it is there differs by region and time.
- **A two-part name is used either way round** in the twentieth century: the family goes by one half, the press
  and the offices by the other. Both are the same person.
- **Court summonses in the official gazette name people as "X, conocido por Y"** (known as): a direct source for
  a short form or a name in use (seen in the same research).
- **Later papers are shorter than the baptism.** The civil register law of 8 June 1957 (article 54) allows no
  more than one compound name or two simple ones; an entry made under it, and many a paper before it, gives
  only the name in use. The same person is "Dolores" in one record and "María Dolores Ramona" in another.

### Everywhere

- **A name after the saint of a day is a hint at the day**, never proof of it: families also named after
  relatives, and a child was not always baptised on the day it was born.
- **The name of a dead child was given again** to a later child of the same sex (`PROOFS.md`): two entries with
  one name in one family are two children until a burial says otherwise.
- **Offices and newspapers use the call name, the family and books about it a short form of that name** (seen
  repeatedly in the original research). A search in registers under the short form alone finds nothing.
- **The scribe writes what he hears and how he spells**: Latin forms in Catholic registers (Joannes, Josephus),
  the language of the state in border regions, the short form where the informant used it.

## 3. Finding the call name

It is found in papers that name a person as others called them, not as they were baptised:

1. the marriage and death entries of their **children**, which usually give the parents by the name in use;
2. **address books, tax and membership lists, newspapers**: one name, with trade and street to identify;
3. their own **signature**, a gravestone, a death notice, letters;
4. an **underlined** name in a civil or church entry, where the register did that;
5. what the **family** calls them, as a statement of the person who says so (`EVIDENCE.md`, 4c), which gives the
   short form and usually the call name behind it.

One such paper makes the call name likely, two that agree make it sure. Where the papers disagree, the person
changed their name in life or two people are mixed up: that is a contradiction to work through (`PROOFS.md`),
not something to smooth over.

**Searching** follows from it: an index lists a person under the name the record has. Search each given name
alone, the call name, the short form and the Latin or other-language form in separate runs
(`sources/newspapers-war-persecution.md`), and do not report "not found" for a person searched only under the
first of four names.

## 4. Writing it in the tree

The tree keeps all given names in the order of the best record, and says which one was used:

```
1 NAME Johann Friedrich* Wilhelm /Muster/
2 GIVN Johann Friedrich Wilhelm
2 NICK Fritz
2 SOUR @S12@
3 PAGE marriage of the son 1911: "Sohn des Schmieds Friedrich Muster"
```

- **A star after the call name** in `1 NAME`. The app underlines that name, as registers do; the booklet does the
  same in its register of people, and neither prints the star. (`2 _RUFNAME Friedrich` says the same as a tag of
  its own; the app needs its additional tags switched on for it, `make gedcom-l` there.)
- **`2 NICK`** for a short form, one line each.
- **No star without a paper or a statement** that shows the use (section 3), cited at the name. A guess from the
  position in the entry is no evidence.
- **A different name in another record** (a Latin form, another spelling, the name after a change) is a second
  `1 NAME` with `2 TYPE aka` (or `birth`) and its own source, not a replacement. Its given names count as the
  person's: a story may use them, and the check knows them.
- **Nothing is marked** for someone with one given name, or whose first given name is the one in use.

## 5. In stories

A story calls a person by the name the family would know: the call name, or the short form where the story is a
memory. The material a writer gets for a story says both ("Call name", "Short form"), taken from the tree.

`make stories-check` warns when a story never names a person it is about by any given name the tree knows (those
of every name record, the call name, the short forms). That is nearly always this case: the story says Lola, the
tree only María Dolores. The remedy is in the tree (the `NICK`, with the person who remembers it as the source),
not in the story. Marking a call name or adding a short form does not make the stories about that person stale:
it says how someone was called, not what happened.

## 6. Where the statements of section 2 come from

Not read in full (see the note at the top); each line says what the page was taken to support.

- German Wikipedia, "Vorname (Deutschland)" <https://de.wikipedia.org/wiki/Vorname_(Deutschland)>: equal rank of
  all given names, the decision of 1959, underlining in birth entries and identity papers.
- Federal Administrative Court, decision 6 C 11.17 of 9 August 2018
  <https://www.bverwg.de/entscheidungen/pdf/090818B6C11.17.0.pdf>: identity papers without a marked call name,
  re-ordering at the registry office (§ 45a of the civil status act).
- Forum threads of researchers (experience, not studies): "Wie ist das mit mehreren Vornamen?"
  <https://forum.genealogy.net/index.php?page=Thread&threadID=55619>, "Die Sache mit dem Rufnamen"
  <https://forum.ahnenforschung.net/forum/thread/2903049-die-sache-mit-dem-rufnamen/>: the place of the call
  name, underlining by region and period, finding it through the children's entries and address books.
- Atlas Etnográfico de Vasconia, "El nombre de pila"
  <https://atlasetnografico.labayru.eus/index.php/El_nombre_de_pila>: saint of the day, grandparents and
  godparents, the role of the priest, the decline of the custom.
- "Historia desde la Jara", names in Villanueva de Córdoba 1775 to 1790
  <http://sibulquez.blogspot.com/2014/08/nombres-masculinos-1775-1790-en.html>: the share of the saint of the
  day among compound names (one parish, one author's count).
- Ley de 8 de junio de 1957 sobre el Registro Civil, article 54
  <https://noticias.juridicas.com/base_datos/Privado/lrc.t5.html>: no more than one compound or two simple names.

Other traditions (patronymics, name days in Orthodox registers, naming in Jewish families, Dutch and
Scandinavian patterns) are not covered: the original research did not meet them. Add them here when a family
does, with the date and how often it was seen.
