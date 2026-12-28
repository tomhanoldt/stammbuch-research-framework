#!/bin/sh
# Shrink facsimiles under scratchpad/facsimiles without losing legibility. Runs in the
# ImageMagick container (make pictures-small), never on the host. File name and extension stay the same
# (the GEDCOM refers to them with FILE); the result replaces the file only if it is smaller
# (JPEG and PDF: at least 10 % smaller).
# Cropping and straightening is the job of pictures.sh, here things are only shrunk.
#
#   PNG   crops (ARCHION, FamilySearch, Ancestry, Poland, newspapers): alpha channel removed (all opaque),
#         8 bit, long edge at most 3000 px, PNG compression 9. Greyscale only if the picture is already grey,
#         sepia or tinted in one colour (microfilm blue): no pixel with colour outside red-yellow or blue.
#         Stamps, red ink and marks stay coloured. Exceptions checked by hand: pictures-small.txt.
#   JPEG  only scale, do not crop: long edge at most 2400 px, quality 85, metadata removed
#         (first rotate upright by EXIF). Only if longer than 2400 px or larger than 600 KB; a photo
#         cleaned by pictures.sh (comment "bereinigt (make pictures)") only if longer than 2400 px.
#         The JPEG comment is kept.
#   PDF   archion/bilder/*-volle-aufloesung.pdf and all other PDFs over 3 MB: Ghostscript rewrites
#         them, images to 330 dpi (long edge of the church book pages ~3500 px), JPEG ~ quality 80.
#         Text (source reference) and links stay. Whole newspaper issues (*/ganze-ausgaben/) never.
#   .tif and everything else stays as it is.
#
# Upright: a PNG or JPEG that lies on its side and is turned only by a note in its metadata (EXIF orientation)
# gets its pixels turned, whether shrinking it saves anything or not. Not every program reads that note, and
# the next one that touches the file may drop it and leave the picture lying on its side for good.
#
# Exceptions in pictures-small.txt (ANGABEN), one line per file or shell pattern (./familysearch/*-ausschnitt.png):
#   grau | farbig   PNG: greyscale or colour, instead of the measurement
#   voll            keep the size: a cut-out of a film exposure or a scan is kept at the resolution it was cut
#                   at, because shrinking it would make the handwriting unreadable. A PNG is still made
#                   8 bit and compressed (lossless); a JPEG or PDF is left as it is.
#
# Memory list $U/.verkleinert (sha256sum format): per file the checksum after processing,
# even if it stayed unchanged. If a file stands there with its current checksum, it is
# skipped; if the file changes later (new photo, pictures.sh), it is processed again.
#
# Call in the container: pictures-small.sh [./path ...] (without paths: all)   Environment: U=<the facsimiles> (default /u), ONLY=png|jpg|pdf (otherwise all),
# OUT=<folder>: trial, writes results only there, replaces nothing, does not maintain the memory list.
set -eu

U=${U:-/u}
ONLY=${ONLY:-}
OUT=${OUT:-}
LISTE=$U/.verkleinert
# (the list of exceptions: pictures-small.txt, or pictures-small.txt in a folder from before the names changed)
ANGABEN=${ANGABEN:-$([ -f /s/bilder-klein.txt ] && echo /s/bilder-klein.txt || echo /s/pictures-small.txt)}
MARKE="bereinigt (make pictures)"   # marker in the JPEG comment, written by pictures.sh: stays as it is
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
[ -n "$OUT" ] || touch "$LISTE"

# Share of coloured pixels (chroma > 10 %) whose hue is neither red-yellow (paper, sepia) nor blue (tinted
# microfilm); in each case the smaller of the two values. 0 means: one colour, greyscale loses nothing.
fremdfarbe() {
  magick "$1[0]" -alpha off -resize '600x600>' -colorspace HCL -separate -delete 2 \
    \( -clone 1 -threshold 10% \) \
    \( -clone 0 -threshold 3% \) \( -clone 0 -threshold 20% -negate \) \( -clone 3,4 -evaluate-sequence Min -negate \) \( -clone 2,5 -evaluate-sequence Min \) \
    \( -clone 0 -threshold 50% \) \( -clone 0 -threshold 72% -negate \) \( -clone 7,8 -evaluate-sequence Min -negate \) \( -clone 2,9 -evaluate-sequence Min \) \
    -delete 0-5,7-9 -format '%[fx:mean] ' info: | awk '{ print ($1 < $2 ? $1 : $2) }'
}

# The words of pictures-small.txt for a file: every line whose first column (the path as find prints it, ./…, or
# a shell pattern) fits it; up to a #.
angaben() {
  [ -f "$ANGABEN" ] || return 0
  while read -r muster rest; do
    case "$muster" in ''|'#'*) continue ;; esac
    # shellcheck disable=SC2254 # the column is a pattern on purpose
    case "$1" in $muster) printf '%s\n' "${rest%%#*}" ;; esac
  done < "$ANGABEN"
}

# voll in pictures-small.txt: the file keeps its size.
voll() {
  case " $(angaben "$1" | tr '\n' ' ') " in *" voll "*) return 0 ;; esac
  return 1
}

png() {
  art=
  for w in $(angaben "$1"); do case $w in grau|farbig) art=$w ;; esac; done
  groesse='3000x3000>'
  ! voll "$1" || groesse=
  if [ -z "$art" ]; then
    if awk -v f="$(fremdfarbe "$1")" 'BEGIN { exit !(f < 0.00005) }'; then art=grau; else art=farbig; fi
  fi
  if [ $art = grau ]; then
    magick "$1[0]" -auto-orient -alpha off -colorspace Gray -depth 8 ${groesse:+-resize "$groesse"} -strip \
      -define png:color-type=0 -define png:bit-depth=8 -define png:compression-level=9 -define png:compression-filter=5 "$T/neu.png"
  else
    magick "$1[0]" -auto-orient -alpha off -depth 8 ${groesse:+-resize "$groesse"} -strip \
      -define png:color-type=2 -define png:bit-depth=8 -define png:compression-level=9 -define png:compression-filter=5 "$T/neu.png"
  fi
  NEW=$T/neu.png
}

jpg() {
  if voll "$1"; then art=full; return; fi
  kommentar=$(magick identify -format '%c' "$1[0]")
  set -- "$1" $(magick identify -format '%w %h' "$1[0]")
  kante=$(( $2 > $3 ? $2 : $3 ))
  case "$kommentar" in
    "$MARKE"*) [ "$kante" -gt 2400 ] || { art=fits; return; } ;;
    *) [ "$kante" -gt 2400 ] || [ "$(wc -c < "$1")" -gt 614400 ] || { art=fits; return; } ;;
  esac
  art=jpeg
  if [ -n "$kommentar" ]; then
    magick "$1[0]" -auto-orient -resize '2400x2400>' -strip -set comment "$kommentar" -quality 85 "$T/neu.jpg"
  else
    magick "$1[0]" -auto-orient -resize '2400x2400>' -strip -quality 85 "$T/neu.jpg"
  fi
  NEW=$T/neu.jpg
}

pdf() {
  if voll "$1"; then art=full; return; fi
  case "$1" in
    */ganze-ausgaben/*) art=never; return ;;
    ./archion/bilder/*-volle-aufloesung.pdf) ;;
    *) [ "$(wc -c < "$1")" -gt 3145728 ] || { art=small; return; } ;;
  esac
  # A damaged PDF (aborted download) would give an empty, smaller file: then do nothing.
  vorher_seiten=$(seiten "$1")
  case "$vorher_seiten" in ''|*[!0-9]*|0) art=broken; return ;; esac
  art=pdf
  gs -q -dNOPAUSE -dBATCH -dSAFER -dPDFSTOPONERROR -sDEVICE=pdfwrite -dCompatibilityLevel=1.7 \
    -dDownsampleColorImages=true -dColorImageDownsampleType=/Bicubic -dColorImageResolution=330 -dColorImageDownsampleThreshold=1.0 \
    -dDownsampleGrayImages=true -dGrayImageDownsampleType=/Bicubic -dGrayImageResolution=330 -dGrayImageDownsampleThreshold=1.0 \
    -dAutoFilterColorImages=false -dColorImageFilter=/DCTEncode -dAutoFilterGrayImages=false -dGrayImageFilter=/DCTEncode \
    -sOutputFile="$T/neu.pdf" \
    -c '<< /ColorImageDict << /QFactor 0.4 /Blend 1 /HSamples [2 1 1 2] /VSamples [2 1 1 2] >> /GrayImageDict << /QFactor 0.4 /Blend 1 /HSamples [1 1 1 1] /VSamples [1 1 1 1] >> >> setdistillerparams' \
    -f "$1" || { art=broken; return; }
  if [ "$(seiten "$T/neu.pdf")" != "$vorher_seiten" ]; then art=broken; return; fi
  NEW=$T/neu.pdf
}

# Page count of a PDF; empty if Ghostscript cannot read it
seiten() {
  gs -q -dNODISPLAY -dNOSAFER -dPDFSTOPONERROR -c "($1) (r) file runpdfbegin pdfpagecount = quit" 2>/dev/null || true
}

cd "$U"
if [ $# -gt 0 ]; then printf '%s\n' "$@"; else
  find . -type f \( -iname '*.png' -o -iname '*.jpg' -o -iname '*.jpeg' -o -iname '*.pdf' \) ! -path './local/*' ! -path './lokal/*' | sort
fi | while IFS= read -r f; do
  case "$f" in
    *.[pP][nN][gG]) gruppe=png ;;
    *.[pP][dD][fF]) gruppe=pdf ;;
    *) gruppe=jpg ;;
  esac
  [ -z "$ONLY" ] || [ "$ONLY" = $gruppe ] || continue
  summe=$(sha256sum "$f" | cut -d' ' -f1)
  if [ -z "$OUT" ] && grep -qxF "$summe  $f" "$LISTE"; then continue; fi
  # Lying on its side, turned only by the note in its metadata: first of all its pixels are turned, in the
  # format and with everything else it has, whatever the shrinking below then does with it.
  if [ $gruppe != pdf ] && [ -z "$OUT" ]; then
    case "$(magick identify -format '%[orientation]' "$f[0]" 2>/dev/null)" in
      ''|Undefined|TopLeft) ;;
      *)
        magick "$f[0]" -auto-orient "$T/gedreht.${f##*.}"
        echo "turned	$(wc -c < "$f")	$(wc -c < "$T/gedreht.${f##*.}")	$f"
        cp "$T/gedreht.${f##*.}" "$f" ;;
    esac
  fi
  vorher=$(wc -c < "$f")
  NEW=
  $gruppe "$f" < /dev/null
  # PNG is lossless: every saving counts. JPEG and PDF lose image information: only if it saves
  # at least 10 % (recomputing a newspaper page at quality 33 saves almost nothing otherwise).
  grenze=$vorher
  [ $gruppe = png ] || grenze=$((vorher * 9 / 10))
  if [ -n "$NEW" ] && [ "$(wc -c < "$NEW")" -lt "$grenze" ]; then
    nachher=$(wc -c < "$NEW")
    if [ -n "$OUT" ]; then
      mkdir -p "$OUT/$(dirname "$f")"; cp "$NEW" "$OUT/$f"
    else
      cp "$NEW" "$f"
    fi
    echo "$art	$vorher	$nachher	$f"
  else
    echo "kept-$art	$vorher	$vorher	$f"
  fi
  if [ -z "$OUT" ]; then
    awk -v f="$f" 'substr($0, 67) != f' "$LISTE" > "$T/liste"
    sha256sum "$f" >> "$T/liste"
    cat "$T/liste" > "$LISTE"
  fi
done
