#!/bin/sh
# Smooth the curvature of curved book pages with page-dewarp (Dockerfile next to it). By hand, not part of
# `make pictures`: without a margin the tool cuts off text, wrecks single pages completely and makes the writing
# somewhat thinner. Look at every result; take it over only where nothing is missing and the text does not get smaller.
# Worth it for curved text pages. Not for nearly empty pages (the edge only gets wavier), song sheets
# (notes and text shrink), single photos and certificates.
#
# Procedure, from server/ (U=../scratchpad/facsimiles, B=../build/bilder, both as absolute paths):
#   1. make pictures PNG=1            puts the lossless version of every cleaned page into $B/png/
#      (check, then make pictures-replace as usual)
#   2. docker run --rm -v $PWD:/s:ro -v $B:/b --entrypoint sh dpokidov/imagemagick /s/dewarp/flatten.sh rand
#   3. docker run --rm --network none -v $B/glatt/in:/w:ro -v $B/glatt/out:/o stammbuch-dewarp
#   4. docker run --rm -v $PWD:/s:ro -v $B:/b -v $U:/u:ro --entrypoint sh dpokidov/imagemagick /s/dewarp/flatten.sh fertig
#   5. Look at the pairs in $B/glatt/paare (left now, right smoothed); copy the good ones from $B/glatt/neu/<path>
#      over the photos by hand. Pages that fail: remove everything but them from glatt/in,
#      step 3 with -e X=60 -e Y=50, step 4 once more.
#
#   rand    white margin around the page: without it page-dewarp cuts off text on the left and right
#   fertig  detect failures by size, trim to the content, back to the scale of the shot,
#           as JPEG never larger than the original from the phone ($B/original/<path>, otherwise the photo itself)
set -eu
B=${B:-/b}; U=${U:-/u}; G=$B/glatt
MARKE="bereinigt (make pictures)"   # marker in the JPEG comment, written by pictures.sh and read by pictures-small.sh: stays as it is

seiten() { (cd "$B/png" && find . -name '*.png' | sed 's|^\./||' | sort); }
name() { echo "${1%.*}" | sed 's|/|__|g'; }   # buch/s30-x.jpeg -> buch__s30-x

case "${1:-}" in
rand)
  mkdir -p "$G/in" "$G/out"
  seiten | while IFS= read -r p; do
    rel=${p%.png}; n=$(name "$rel")
    [ -f "$G/in/$n.png" ] || magick "$B/png/$p" -bordercolor white -border 15%x10% "$G/in/$n.png"
  done ;;
fertig)
  mkdir -p "$G/paare"
  seiten | while IFS= read -r p; do
    rel=${p%.png}; n=$(name "$rel"); o="$G/out/${n}_thresh.png"
    [ -f "$o" ] || { echo "FAILED   $rel: no result"; continue; }
    set -- $(magick identify -format '%w %h ' "$B/png/$p" "$o")
    # with margin and -z 1.2 a good result is about 1.2 to 1.5 times as large as the page
    if [ "$3" -gt $(( $1 * 17 / 10 )) ] || [ "$4" -gt $(( $2 * 17 / 10 )) ] || [ "$3" -lt $(( $1 * 8 / 10 )) ] || [ "$4" -lt $(( $2 * 8 / 10 )) ]; then
      echo "FAILED   $rel: size $3x$4 instead of about $1x$2"; continue
    fi
    magick "$o" -bordercolor white -border 2 -fuzz 6% -trim +repage -filter Lanczos -resize 83.34% \
      -bordercolor white -border 3%x2.5% "$G/t.png"   # 83.34 % = 1/1.2: back to the scale of the shot
    orig="$B/original/$rel"; [ -f "$orig" ] || orig="$U/$rel"
    vorher=$(wc -c < "$orig"); mkdir -p "$(dirname "$G/neu/$rel")"
    for q in 85 80 75 70 65 60 55 50; do
      magick "$G/t.png" -colorspace Gray -resize '2400x2400>' -strip -set comment "$MARKE" -quality $q "$G/neu/$rel"
      nachher=$(wc -c < "$G/neu/$rel"); [ "$nachher" -le "$vorher" ] && break
    done
    if [ "$nachher" -gt "$vorher" ]; then rm "$G/neu/$rel"; echo "FAILED   $rel: larger than the original"; continue; fi
    magick "$U/$rel" -resize x1200 \( "$G/neu/$rel" -resize x1200 \) -background '#c33' +smush 10 -quality 85 "$G/paare/$n.jpg"
    echo "ok       $rel: $(magick identify -format '%wx%h' "$G/neu/$rel"), $vorher -> $nachher bytes (quality $q)"
  done
  rm -f "$G/t.png" ;;
*) echo "Usage: flatten.sh rand|fertig (procedure at the top of this file)" >&2; exit 1 ;;
esac
