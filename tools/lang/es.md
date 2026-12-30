# Language pack: Spanish (es)

First version, not yet used on real stories: have a native speaker read it before a family relies on it.

Everything in the tools that depends on the language the stories are written in. The story check, the material
package of a story, the suggestions file, the notes in the import file and the booklet and the poster of the
ancestors read this file; the model that writes a story reads the section "For the writer". The German pack
(`de.md`) is the reference: this pack has the same sections and the same keys (a test holds them against each
other).

How to read it: a list is `- entry` lines, and a `*` at the end of a word means "also with an ending"
(`transcrip*` finds transcripción and transcripciones). A text is a `- key: text` line; `{name}` is filled in by
the tool, `\n` is a line break. The keys and the section headings are the same in every language: translate only
what follows the colon. What is data format and never shown to the family stays as it is in every language: file names, the keys and
values of a story's head, identifiers (`REFN WIDERLEGT`, `REFN K7`, `STAT DISPROVEN`). The words of the format
that the family does see are in "Format words" at the end of this pack.

## For the writer

This section is for the model that writes a story; the tool does not read it. `STORY-PROMPT.md` has the
rules, this section says how they sound in Spanish.

- **Nobody is addressed.** A story is told in the third person, with names: "Anna", "Karl". Never "tú", "tu",
  "usted", "vosotros", "vuestro", "nosotros", "nuestro", and never a kinship word from a reader's point of view
  ("bisabuelo", "tatarabuela"). Kinship among the people of the story is fine ("su hija Anna"). A letter may say
  "tú": quotations stand in «…» or as a block `> …`, and the check leaves them alone. The check does not look for
  "su", "sus" or "nos": "su" is also his, her and their. Watch the formal address yourself.
- **The narrator's voice** may interpret, recognisably: "Así una casa se convierte en hogar: piedra a piedra, en
  un solo verano."
- **Tenses:** what happened in the pretérito indefinido ("se casó", "ardió"), the circumstances in the imperfecto
  ("vivían", "era herrero"); no historical present.
- **Uncertain things sound uncertain:** "probablemente", "al parecer", "todo indica que". In a time picture, what
  the sources do not say for certain: "por lo general", "a menudo", "presumiblemente". In a lexicon entry,
  differences by region: "en algunas comarcas se llamaba …".
- **A gap is said plainly, once,** in the words of the situation: "Por qué dejó el taller, ningún papel lo dice."
  Never as the state of the search ("aún no encontrado").
- **Memory is marked** in every paragraph of a remembered story that has no documented year, with one of the
  narrative words below: "Su hija cuenta", "según recuerda Anna", "en la familia se dice".
- **Material of other stories** only in a half sentence: "Su padre había sido carretero y después herrero."
- **Quotation marks:** «…» (inside a quotation “…”).
- **Dates:** day, month in words, year: "El 3 de mayo de 1902", "en el verano de 1893". No "03/05/1902" in the
  text.
- **Words of the lexicon** are found in the stories as written and with the endings -s -es -a -as (labrador,
  labradores, labradora); any other form goes into `varianten` of the entry (alfarero: alfarera, alfareras).

## Forbidden words

Research words a story must not use, and kinship words from a reader's point of view. The check reports them
outside quotations, regardless of case. A family adds its own in `STORY-PROMPT.md`, "Forbidden words".

- reconocimiento de texto
- OCR
- índice
- índices
- escáner*
- escane*
- registro de autoridades
- signatura*
- cadena de pruebas
- cadena probatoria
- investig*
- base de datos
- bases de datos
- transcrip*
- transcrit*
- encontramos
- hallamos
- lo sabemos
- en el original
- mal leído
- no consta en ninguna parte
- todavía no se ha encontrado
- aún no se ha encontrado
- no se ha encontrado
- bisabuel*
- tatarabuel*
- trastatarabuel*
- tataraniet*

## Narrative words

A paragraph of a remembered story without a documented year needs one of these. A family adds its own in
`STORY-PROMPT.md`, "Narrative words".

- contaba*
- contó
- contaron
- cuenta
- cuentan
- record*
- recuerd*
- según
- en la familia
- se dice
- se decía
- decía*
- dice
- dicen
- dijo
- relat*
- oyó
- oía*
- sabía*
- memoria

## Forms of address

Words that address the reader or speak as the family. The check reports them outside quotations, as whole words.
"su", "sus" and "nos" are left out on purpose: "su" is also his, her and their.

- tú
- tu
- tus
- ti
- te
- contigo
- tuy*
- usted
- ustedes
- vosotros
- vosotras
- os
- vuestr*
- nosotros
- nosotras
- nuestr*

## Private words

Dramatic and private matters of a person. A story that has someone alive at its centre or beside it (`rolle: haupt`
or `neben`) does not tell them: the check reports these words there as an error, in the text, in a quotation and in
`kurz`, regardless of case (`STORY-PROMPT.md`, THE LIVING). The list is a net, not the rule: what is not on it is
out all the same.

- divorci*
- custodia
- adopción
- adoptad*
- suicid*
- cárcel
- prisión
- detenid*
- arrestad*
- condenad*
- amante*
- bancarrota
- alcohólic*
- depresión
- aborto*
- violación
- violad*
- abuso*
- maltrat*

## Doubt words

Words by which the narrator says that something is supposed and not known. A story that rests on a chain whose
status is not the documented one needs at least one of them outside quotations; the check reports an error
otherwise (`STORY-PROMPT.md`, DO NOT 5).

- probablemente
- quizá
- quizás
- tal vez
- al parecer
- parece que
- posiblemente
- es probable
- todo indica
- puede que
- pudo ser
- no está probado
- no es seguro
- se supone
- supuestamente

## Quantity words

A four-digit number is read as a year. The word after it says where it is an amount instead: money, a measure,
the people of a place counted ("1500 pesos", "1840 habitantes"). The check then leaves the number alone. A word that also
follows a year in a sentence (people, houses, days) is not listed: a year without an anchor would pass. With `*`
at the end also with an ending. A family adds its own (an old measure of its region) in `STORY-PROMPT.md`,
"Quantity words".

- pesos
- pesetas
- reales
- duros
- escudos
- maravedís
- maravedíes
- ducados
- francos
- dólares
- libras
- euros
- habitantes
- almas
- metros
- kilómetros
- leguas
- varas
- hectáreas
- fanegas
- kilos
- kilogramos
- quintales
- toneladas
- litros

## Word endings

The endings a word of the lexicon may carry in a story (labrador: labradores, labradora, labradoras).

- s
- es
- a
- as

## Name endings

The endings a surname of the tree may carry (los Lindners, los Muñoces is not found: the stem changes).

- s
- es

## Letters

Letters that are folded to compare names and to build file names: Muñoz = Munoz, García = Garcia.

- á: a
- é: e
- í: i
- ó: o
- ú: u
- ü: u
- ñ: n
- ç: c

## Quotation marks

The opening mark, then the marks that close it. What stands between them is a quotation: the check for forms of
address and forbidden words skips it, and no word of the lexicon is linked there.

- « »
- “ ”
- " "

## Region words

What the tree writes before the name of a region and readers leave out: "Provincia de Burgos" is Burgos. The
longer form first.

- Provincia de
- Región de
- Departamento de
- Estado de
- Región
- Oblast

## Place words

Words in a place name that say nothing about the place: they never match a section of the narrative files to a
person.

- España
- provincia
- municipio
- ciudad
- pueblo
- comarca
- distrito
- parroquia
- departamento
- partido

## Photo words

A picture with one of these in its file name or its title is a photograph (art `Foto` in bilder.tsv).

- foto
- retrato

## Portrait words

A picture of a person with one of these in its file name or its title shows that person alone: the booklet and the
poster of the ancestors (`make booklet`, `make poster`) put it on the person's card, before a picture that is
only called a photo.

- retrato

## Cut-out words

A picture with one of these in its file name is a part of a document (a cut-out of a page, the cover of a book),
never the portrait of a person.

- recorte
- portada

## Countries

A state of today as it follows "in", where the language puts an article before it: the places "están hoy en los
Países Bajos". A state without an entry stands as it is.

- Países Bajos: los Países Bajos
- Reino Unido: el Reino Unido

## Country names

What this language calls a state of today, by the state's two-letter code; the usual name first, other spellings
after a comma. A booklet or a poster made for readers of this language (`make booklet LANG=<code>`) names the
states with these words, whatever language the tree writes them in: the tree's word is looked up in every pack.
A name this language uses itself stays as the tree writes it, and so does a state no pack lists (add it to every
pack).

- DE: Alemania
- AT: Austria
- CH: Suiza
- PL: Polonia
- CZ: Chequia, República Checa
- SK: Eslovaquia
- HU: Hungría
- FR: Francia
- IT: Italia
- ES: España
- PT: Portugal
- NL: Países Bajos
- BE: Bélgica
- LU: Luxemburgo
- DK: Dinamarca
- SE: Suecia
- NO: Noruega
- FI: Finlandia
- GB: Reino Unido, Gran Bretaña
- IE: Irlanda
- US: Estados Unidos, EE. UU.
- CA: Canadá
- MX: México
- AR: Argentina
- BR: Brasil
- CL: Chile
- CU: Cuba
- RU: Rusia
- UA: Ucrania
- BY: Bielorrusia
- LT: Lituania
- LV: Letonia
- EE: Estonia
- RO: Rumanía, Rumania
- BG: Bulgaria
- RS: Serbia
- HR: Croacia
- SI: Eslovenia
- GR: Grecia
- TR: Turquía
- IL: Israel
- MA: Marruecos
- AU: Australia

## Epoch regions

The states of today a region of `epochs.tsv` covers, where its name does not say it: the poster of the ancestors
draws an epoch on a side when the people of that side were born in one of them. A region whose name contains the
state needs no entry; `*` covers everyone.

- Europa: *
- Austria-Hungría: Austria, Hungría, Chequia, República Checa, Eslovaquia, Eslovenia, Croacia, Bosnia y Herzegovina, Polonia, Ucrania, Rumania, Rumanía, Italia, Serbia, Montenegro
- Checoslovaquia: Chequia, República Checa, Eslovaquia
- Yugoslavia: Eslovenia, Croacia, Bosnia y Herzegovina, Serbia, Montenegro, Kosovo, Macedonia del Norte
- Unión Soviética: Rusia, Ucrania, Bielorrusia, Moldavia, Lituania, Letonia, Estonia, Georgia, Armenia, Azerbaiyán, Kazajistán, Uzbekistán, Turkmenistán, Kirguistán, Tayikistán

## Months

- JAN: enero
- FEB: febrero
- MAR: marzo
- APR: abril
- MAY: mayo
- JUN: junio
- JUL: julio
- AUG: agosto
- SEP: septiembre
- OCT: octubre
- NOV: noviembre
- DEC: diciembre

## Facts

The facts of the tree by their GEDCOM tag.

- BIRT: Nacimiento
- BAPM: Bautismo
- CHR: Bautismo
- CONF: Confirmación
- FCOM: Primera comunión
- DEAT: Defunción
- BURI: Entierro
- CREM: Incineración
- OCCU: Oficio
- RESI: Residencia
- EDUC: Formación
- RELI: Religión
- EVEN: Acontecimiento
- FACT: Dato
- MARR: Matrimonio
- MARB: Amonestaciones
- MARC: Capitulaciones matrimoniales
- DIV: Divorcio
- ENGA: Compromiso
- EMIG: Emigración
- IMMI: Inmigración
- NATU: Naturalización
- CENS: Censo
- GRAD: Titulación
- RETI: Jubilación
- TITL: Título
- NATI: Origen
- PROP: Bienes
- WILL: Testamento
- PROB: Apertura del testamento
- ADOP: Adopción
- WWW: Sitio web
- DSCR: Descripción
- REFN: Identificador
- ORDN: Ordenación

## Details

The lines below a fact by their GEDCOM tag.

- ADDR: Dirección
- TYPE: Tipo
- NOTE: Nota
- CAUS: Causa
- AGE: Edad
- TIME: Hora
- AGNC: Organismo
- DATE: Fecha
- STAT: Estado
- RELI: Religión
- PAGE: Lugar en la fuente
- QUAY: QUAY
- TEXT: Texto literal
- ROLE: Papel
- EVEN: Acontecimiento
- PHON: Teléfono
- EMAIL: Correo electrónico
- WWW: Sitio web
- SOUR: Fuente
- OBJE: Imagen
- PLAC: Lugar

## Labels

Short words: names of fields, headings, states.

- unnamed: desconocido
- and: y
- none: ninguno
- living.yes: vive
- living.no: no vive
- living.unknown: no se sabe si vive
- sex.m: masculino
- sex.f: femenino
- status.proven: documentada
- status.challenged: impugnada
- status.disproven: refutada
- status.unrated: sin valorar
- status.none: sin STAT
- quay.3: fuente primaria, fuerte
- quay.2: fuente secundaria, media
- quay.1: tradición familiar, débil
- quay.0: insegura
- quay.none: sin valorar
- role.anchor: ancla de una historia
- role.mentioned: solo mencionar
- kin.reference: persona de referencia de esta lista
- kin.unplaced: sin clasificar
- circle.title: Personas de la historia
- circle.mentioned: Solo mencionar (otros cónyuges)
- circle.counter: Contrapruebas
- person.kinship: Parentesco
- person.role: Papel
- person.living: Situación
- person.sex: Sexo
- person.also_known: También figura como
- person.call_name: Nombre de uso
- person.short_forms: Forma familiar
- person.descent: Filiación
- person.siblings: Hermanos
- person.family: Familia
- person.children: Hijos
- person.facts: Datos
- person.notes: Notas
- person.sources: Fuentes sobre la persona
- person.pictures: Imágenes
- stoff.title: Material
- stoff.anchor: Ancla
- stoff.origin: Procedencia
- stoff.reason: Motivo
- stoff.persons: Personas
- stoff.note: Aviso
- stoff.words: Palabras
- stoff.lines: Líneas
- stoff.dropped: ENTFALLEN (suprimido)
- stoff.superseded: contiene ÜBERHOLT (superado)
- reason.rules: reglas
- reason.people: nombra personas
- reason.open_chains: preguntas abiertas de las cadenas de arriba
- sugg.title: Sugerencias abiertas de la familia
- sugg.suggestion: Sugerencia
- sugg.id: ID
- sugg.time: Fecha y hora
- sugg.from: De
- sugg.record: Registro
- sugg.kind: Tipo
- sugg.changed: modificado
- sugg.new: REGISTRO NUEVO
- sugg.deleted: ELIMINADO
- sugg.points: Puntos por investigar
- sugg.rule: Regla de fuentes
- sugg.no_line: (ninguna línea modificada)
- sugg.nothing: (nada)
- sugg.check_claim: Comprobar la afirmación
- sugg.check_deletion: Comprobar la eliminación
- task.status: Acción: copiar las etiquetas de estado sin cambios
- task.result: Información: comprobar e incorporar
- doc.kind: Documento: leer, documentar, asignar
- doc.key: Clave
- doc.uploaded_by: Subido por
- doc.files: Archivos
- doc.linked: Enlazado
- doc.no_links: ninguno en las sugerencias abiertas
- doc.assigned: no
- ahnen.eyebrow: Del árbol familiar
- ahnen.side.father: Lado paterno
- ahnen.side.mother: Lado materno
- ahnen.born: nacido
- ahnen.baptised: bautizado
- ahnen.died: fallecido
- ahnen.buried: sepultado
- ahnen.sign.born: n.
- ahnen.sign.baptised: baut.
- ahnen.sign.died: †
- ahnen.sign.buried: sep.
- ahnen.unknown_person: (persona desconocida)
- ahnen.father_unknown: padre desconocido
- ahnen.mother_unknown: madre desconocida
- ahnen.parents_unknown: padres desconocidos
- ahnen.more: sigue en el gran árbol familiar
- ahnen.task.archive: solicitud a un archivo
- ahnen.task.certificate: pedir un acta
- ahnen.task.photo: foto
- ahnen.task.ask: preguntar
- ahnen.task.visit: visita
- ahnen.task.read: leer
- ahnen.known: Lo que sabemos
- ahnen.fig.known: antepasados conocidos
- ahnen.fig.generations: generaciones atrás
- ahnen.fig.oldest: nació el o la mayor de ellos
- ahnen.fig.stories: historias hablan de ellos
- ahnen.how_many: Cuántos se conocen
- ahnen.col.gen: Gen.
- ahnen.col.who: Quiénes
- ahnen.contents: En este cuaderno
- ahnen.glance: El árbol de un vistazo
- ahnen.glance.what: las primeras generaciones; el gran árbol familiar las muestra todas
- ahnen.stories: Tus historias
- ahnen.words: Diccionario
- ahnen.register: Índice de personas
- ahnen.questions: Preguntas a la familia
- ahnen.questions.what: donde podéis ayudar
- ahnen.key.proven: padres e hijo documentados
- ahnen.key.supposed: supuesto, aún sin documentar
- ahnen.key.unknown: desconocido
- ahnen.era: Cuadro de época
- ahnen.era_mark: É
- ahnen.story: Historia
- ahnen.places: Lugares
- ahnen.further: Seguir leyendo
- ahnen.sources: Para saber más
- ahnen.words.in: en
- ahnen.col.nr: N.º
- ahnen.col.name: Nombre
- ahnen.col.life: Fechas
- ahnen.col.places: Lugares
- ahnen.col.job: Oficio
- ahnen.col.line: Rama
- ahnen.questions.direct: Para ti y tus padres
- ahnen.questions.ancestral: Abierto entre tus antepasados
- ahnen.q.for: para
- ahnen.q.about: sobre
- ahnen.q.why: Por qué:
- ahnen.q.ways: Posible a través de:
- ahnen.q.or: o:
- ahnen.tree_label: Árbol de los antepasados
- ahnen.legend.proven: Padres e hijo: documentado o sin dudas
- ahnen.legend.unknown: Aún desconocido

## Phrases

Sentences and patterns. What stands in braces is filled in by the tool.

- date.about: hacia {date}
- date.calculated: {date} (calculado)
- date.before: antes de {date}
- date.after: después de {date}
- date.from_to: de {from} a {to}
- date.from: desde {date}
- date.to: hasta {date}
- date.between: entre {from} y {to}
- date.day_month_year: {day} de {month} de {year}
- date.month_year: {month} de {year}
- date.day_month: {day} de {month}
- date.numeric: {dd}/{mm}/{yyyy}
- quote: «{text}»
- kin.of: {kin} de {name}
- kin.married_in: {kin} · {spouse} de {name}
- kin.married_in_as: {kin} · {spouse} de {name} ({relation})
- kin.through: {kin} · a través de {name}
- origin.family: Así se cuenta en la familia.
- origin.year: , {year}
- origin.remembered.one: Así lo recuerda {who}{when}.
- origin.remembered.many: Así lo recuerdan {who}{when}.
- origin.mixed.one: Parte de ello lo cuenta {who}{when}.
- origin.mixed.many: Parte de ello lo cuentan {who}{when}.
- note.picture: *Imagen: {text}*
- note.video: *Vídeo: {text}* {url}
- material.title: Historia sobre {ids}
- circle.intro: Generado a partir de `tree/family.ged` (tools/material.go). Todo sobre una persona: `personen/<ID>.md`.
- circle.born: nacimiento: {event}
- circle.died: defunción: {event}
- circle.died_unknown: defunción (fecha desconocida)
- circle.living: {status}
- circle.married: @{id}@ {name}, cónyuge de @{via}@ {via_name}
- circle.counter_intro: No contar como hecho, solo en raetsel o legende (knowledge/EVIDENCE.md §4a).
- counter.parentage: @{id}@ {name}: la filiación respecto de {parents} (familia @{family}@) está refutada (STAT DISPROVEN).
- counter.person: @{id}@ {name} ({kind}), en la familia @{family}@ con {members}.
- person.parents: Padres: {parents}, familia @{family}@ · filiación: {status} ({stat})
- person.parents_other: Otra indicación de padres: {parents}, familia @{family}@ · {stat}
- person.parents_refuted: Indicación de padres REFUTADA (no contar como hecho): {parents}, familia @{family}@ · STAT DISPROVEN
- person.married_to: matrimonio con {name}
- fact.refuted: REFUTADO (WIDERLEGT): {fact}
- fact.refuted_note: CONTRAPRUEBA (knowledge/EVIDENCE.md §4a): este dato está refutado, no contarlo como hecho.
- detail.quay: QUAY {n} ({word})
- detail.file_missing: (falta el archivo)
- detail.coordinates: (coordenadas {lat} {lon})
- place.event: {what}: {who}
- place.event_dated: {what}: {who}, {date}
- place.more: {text} y {n} más
- reason.name: apellido: {word}
- reason.place: lugar: {word}
- reason.job: oficio: {word}
- stoff.intro: Extracto de RAW-MATERIAL.md (N), PROOF-CHAINS.md (K, KO = cadenas abiertas), CONTRADICTIONS.md (W) y TIME-PICTURES.md (Z):\nsolo lo que nombra a estas personas (el motivo está en la tabla). Se omiten los párrafos sobre otras líneas.\nÜBERHOLT (superado) y ENTFALLEN (suprimido) están marcados: estado antiguo, no contarlo. «Líneas» son líneas de este archivo (Read con offset/limit).
- stoff.dropped_warning: ATENCIÓN: ENTFALLEN (suprimido): esta sección ya no es válida; leerla solo como estado superado.
- stoff.superseded_warning: ATENCIÓN: contiene marcas ÜBERHOLT (superado). Lo que figura en [ÜBERHOLT am …: …] es el estado antiguo y ya no es válido.
- stoff.left_out: {n} párrafos sobre personas ajenas a este círculo omitidos
- stoff.status: estado {status}
- sugg.intro: Generado por `make suggestions` (no editar a mano, se reescribe en cada ejecución).\nProcedimiento: AGENTS.md §5a, «Suggestions from the family». IDs ya incorporados: `make suggestions-done IDS="…"`.
- sugg.none: No hay sugerencias abiertas.
- sugg.count.one: {n} sugerencia abierta.
- sugg.count.many: {n} sugerencias abiertas.
- sugg.no_change: No se ha encontrado ningún cambio de contenido, solo de orden o de espacios. Nada que comprobar; basta con darla por incorporada.
- sugg.task_upload: {kind}: {label}, respuesta subida a una tarea: {file}. El archivo está en data/media/aufgaben/ de la aplicación; copiarlo a los medios propios y ajustar la ruta en FILE.
- sugg.doc_link: {kind}: {label}, enlace con el documento subido {doc} (sugerencia {id}); comprobarlo e incorporarlo junto con el documento
- sugg.rule_doc: Enlace con un documento subido: no es una fuente propia; se comprueba con el documento (¿la persona correcta, la tarea correcta?) y se incorpora con él (AGENTS.md §5a, «Documents from the family»).
- sugg.rule_status: Solo etiquetas de estado de una tarea (_WT_USER STAT _SENT _CDATE _FAIL _WAY _UPDT): copiarlas al GEDCOM sin cambios y sin comprobar fuentes (AGENTS.md §5a).
- sugg.rule_claim: La afirmación es en sí misma una fuente: SOUR «Información oral {who}, {date}», QUAY 1. Si contradice las pruebas, se añade como NOTE, no se introduce sin más en los datos (contraprueba, knowledge/EVIDENCE.md §4a).
- point.task: {kind}: {label}, _TODO «{task}»: {old} → {new}
- point.new: {verb}: {label}, {tag} nuevo: {value}
- point.value: {verb}: {label}, {tag}: {value}
- point.removed: {verb}: {label}, {tag} desaparece (hasta ahora: {value})
- point.changed: {verb}: {label}, {tag}: {old} → {new}
- doc.rule: El documento es en sí mismo la fuente: leerlo, crear una SOUR propia con el QUAY que corresponda a su contenido y vincularla a las personas correctas. Copiar sin cambios el bloque `1 _UPL` (clave, quién, cuándo) y la ruta de FILE; de lo contrario «Mis documentos» no encuentra el documento. Borrar `_STAT unassigned` solo cuando el documento esté bien asignado. Para preguntar a quien lo subió: una nueva `_TODO` con `_FOR` y `2 OBJE` que apunte al documento (AGENTS.md §5a, «Documents from the family»).
- doc.at_task: tarea «{task}» en {at}
- doc.link: {where}, sugerencia {id}
- doc.files_where: {files} (tras `make media`, en scratchpad/facsimiles/uploads/)
- doc.unassigned: sí (nadie elegido; el enlace con la persona de quien lo subió es provisional)
- ahnen.title: Los antepasados de {name}
- ahnen.stand: Estado: {date}
- ahnen.child_of: {child} de {parents}
- ahnen.parents_married: los padres se casaron {married}
- ahnen.married: {event}
- ahnen.event: {date} en {place}
- ahnen.in: en {place}
- ahnen.born_name: nacida {name}
- ahnen.married_name: de casada {name}
- ahnen.known_of: {known} de {all}
- ahnen.generation: generación {n}
- ahnen.about_year: hacia {year}
- ahnen.family_of: la familia de {name}
- ahnen.line_of.m: {person} y sus antepasados
- ahnen.line_of.f: {person} y sus antepasados
- ahnen.line_of.u: {person} y sus antepasados
- ahnen.see_number: véase n.º {n}
- ahnen.countries: Los lugares donde nacieron y murieron están hoy en {countries}.
- ahnen.lines: Las ramas de los abuelos: {lines}.
- ahnen.supposed.one: En un lugar, un vínculo entre padres e hijo solo se supone, aún no lo documenta ningún papel; el árbol lo muestra con una línea roja discontinua.
- ahnen.supposed.many: En {n} lugares, un vínculo entre padres e hijo solo se supone, aún no lo documenta ningún papel; el árbol los muestra con líneas rojas discontinuas.
- ahnen.contents.stories: {n} historias, por orden de tiempo
- ahnen.contents.words: {n} palabras de las historias
- ahnen.contents.register: los {n} antepasados con su número de antepasado
- ahnen.glance.intro: Las primeras {n} generaciones. El gran árbol familiar muestra el árbol entero con las {all} generaciones.
- ahnen.part: Parte {n}
- ahnen.stories.intro: Historias de tu gente: tus antepasados, sus hermanos, tu propia familia. Están por orden de tiempo, tal como se leen una tras otra en la aplicación. Entre ellas, los **cuadros de época** ({mark}) explican qué pasaba entonces en el mundo. Las palabras subrayadas con puntos se explican en el diccionario al final.
- ahnen.words.intro: Palabras de las historias que hoy casi nadie conoce. El número dice en qué historia aparecen.
- ahnen.register.intro: Todos los antepasados conocidos, generación por generación, con su número de antepasado: el padre tiene el 2, la madre el 3; el padre del número n tiene el 2n, la madre el 2n + 1. n. nacido, baut. bautizado, † fallecido, sep. sepultado. Los lugares llevan su nombre de hoy.
- ahnen.supposed_link: vínculo con {child} supuesto
- ahnen.questions.intro: Aquí todavía falta algo. Quien sepa una respuesta o tenga un papel o una foto ayuda a todo el árbol. Bastan respuestas pequeñas; también «no lo sé» es una respuesta.
- ahnen.questions.anyone: Cualquiera de la familia puede ayudar.
- ahnen.key.number: El número pequeño es el número de antepasado (véase el índice de personas).
- ahnen.poster.summary: {known} antepasados en {generations} generaciones
- ahnen.poster.oldest: , los mayores nacidos hacia {year}
- ahnen.legend.person: Una persona: nombre, apellido de nacimiento, años de vida, lugar de nacimiento (nombre de hoy), oficio
- ahnen.legend.supposed: **Supuesto, aún sin documentar:** mucho habla a favor, pero ningún papel lo confirma
- ahnen.legend.note: El número pequeño de cada tarjeta es el número de antepasado: el padre tiene el 2, la madre el 3; el padre del número n tiene el 2n, la madre el 2n + 1. Los años sobre las columnas y las barras de tiempo debajo son aproximados: muestran cuándo nacieron más o menos las personas de una generación y qué épocas vivieron.
- transcript.head: {file} ({seconds} s, {language}): transcripción automática hecha en este ordenador ({model}, {date}), sin revisar.
- transcript.family: La familia la revisa antes de que una afirmación se apoye en ella; el texto revisado se guarda al lado como {checked}.
- transcript.unsure: [?] detrás de una palabra: el modelo no está seguro de ella (probabilidad inferior a {threshold}).
- transcript.readings: [? a | b]: el audio se escuchó {count} veces ({passes}; plain: tal como se grabó, clean: con el ruido filtrado) y aquí las escuchas difieren; a es la lectura de la más segura, – significa que no se oyó nada.

## Format words

The words of the data format that the family sees in its app: the labels of a chain and its status, the marks in
notes, the type of a refuted statement and of the notes the tools write, the parts of a task's note. The research
writes them in this language, and the tools write theirs in it. Whatever is read in a family's files is accepted
in the words of every language pack, so a file may hold another language's words; `cd tools && make words` puts a
folder's files into its own. A task's note is read in one language: the one most of its headings are in.

- chain.status: Estado
- chain.asof: Fecha
- chain.people: Personas
- chain.links: Eslabones
- chain.says: Dice literalmente
- chain.says_index: Dice (índice)
- chain.facsimile: Facsímil
- chain.connection: Conexión
- chain.rejected: Descartado
- chain.would_fall: Caería si
- chain.open: Cadenas abiertas
- chain.dropped: suprimida
- status.proven: DOCUMENTADO
- status.indication: INDICIO
- status.refuted: REFUTADO
- status.open: ABIERTO
- mark.superseded: SUPERADO
- mark.superseded_on: SUPERADO el
- mark.check: POR COMPROBAR
- mark.helper: PERSONA AUXILIAR
- type.refuted: Dato refutado
- type.chain: Cadena de prueba
- type.document: Documento de investigación
- type.story: Historia
- source.oral: Información oral
- task.why: Por qué
- task.to: Para
- task.subject: Asunto
- task.text: Texto
- task.enclose: Adjuntar
- task.after: Después
- task.alternative: Alternativa
