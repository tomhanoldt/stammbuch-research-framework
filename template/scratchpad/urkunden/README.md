# Facsimiles

Every picture of a record the research rests on, one folder per source:

| Folder | What |
|---|---|
| `archion/bilder/`, `ancestry/`, `familysearch/`, `myheritage/`, `arolsen/`, … | screenshots and downloads from a portal |
| `zeitungen/<title-or-region>/` | newspaper pages (the page that was used; whole issues stay in `lokal/`) |
| `adressbuecher/`, `verlustlisten/`, `volkszaehlung/`, … | by kind of record |
| `von-<who>/` | what a relative brings: photos of certificates, letters, albums |
| `buch-<short-title>/` | pages of a printed book, photographed |
| `uploads/` | what the family uploads in the app (mirrored by `make media`; never rename) |

**File names say what the picture shows**, so that a search over names finds it: place, kind and years of the book,
image or page, year and number of the entry, the people, what it is.
`lindenau-taufen-1850-1870-bild104-1851-nr14-karl-muster.png`. If a later reading differs from the name, the
picture decides: note the difference at the media object in the tree, do not trust the name.

Rules:
- A `1 FILE` line in the tree is the path of the file below this folder. `make media` copies exactly those files
  into the import and stops when one is missing.
- Never delete a facsimile. Replace one only with a better picture of the same entry (sharper, complete, with the
  page head), then change every reference (tree, reports, chains).
- Phone photos: crop and straighten with `cd server && make pictures` before the commit (look at every before/after
  pair). Shrink screenshots with `make pictures-small`; a cut-out of a film exposure is cropped, not shrunk: mark
  it `voll` in `server/bilder-klein.txt` before the run.
- A scan with several photos: `cd tools && make pictures-split FILE=<path>` cuts it into one file per photo (preview
  in `build/bilder/teile/`, nothing here is touched); keep the sheet, and name the pieces by what they show.
- A downloaded file is not trusted: a file ending in `.jpg` can be an error page. Check with `file`.

## A video

A video that is on YouTube or Vimeo (an interview with a grandparent, a film about the village, recitals a relative
put there) has no file here. In the tree it is a media object like any other, with the video's address as its file,
linked from the person it shows:

```
0 @O31@ OBJE
1 FILE https://www.youtube.com/watch?v=<id>
2 FORM
3 TYPE video
2 TITL What the video shows, who speaks, when it was made
```

The address is the one YouTube or Vimeo gives for one video (`watch?v=<id>`, `https://youtu.be/<id>`,
`https://vimeo.com/<number>`, and `https://vimeo.com/<number>/<key>` for a video that is not listed there); a channel
or a playlist is no video. Before citing an address found on a blog, check that it is the video it claims to be:
`https://www.youtube.com/oembed?url=<address>&format=json` (Vimeo: `https://vimeo.com/api/oembed.json?url=<address>`)
returns its title and channel without loading the page. `make media` leaves it alone, the app shows it among the person's pictures and plays it only
when a reader clicks (nothing is loaded from YouTube or Vimeo before). A story can show it too (`GESCHICHTEN-PROMPT.md`).
Anyone can take a video down: where it carries evidence, write what it says into the tree with the video as the
source, as for a statement of a relative, and note the day it was seen.
