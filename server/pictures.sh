#!/bin/sh
# Crop, straighten and make phone photos of book pages and documents more legible. Runs in the
# ImageMagick container (make pictures), never on the host. Two steps, so that every result is looked at
# first:
#   pictures.sh <list>            processes into build/bilder/neu/<path>, plus a before/after pair
#                                into build/bilder/paare/; replaces nothing. What is already there stays.
#   pictures.sh replace <list>   copies the versions from neu/ over the photos (the repo should stay
#                                small); the original goes to build/bilder/original/ first.
# <list> is a file with one path per line, relative to scratchpad/facsimiles. A replaced picture
# carries the JPEG comment "bereinigt" and is never processed a second time.
#
# Per picture: find the page (bright, colourless paper, largest connected area), straighten it at its
# four corners and crop, then depending on the kind:
#   text   greyscale, paper evenly white, writing darker, slightly sharpened
#   bild   (page with a photo) only brighten paper and tonal values, sharpen nothing
#   farbe  (coloured document) only crop and tonal values, colours stay
# If it does not find the page reliably, it does not crop (better table in the picture than text gone).
#
# Notes per file are in pictures.txt. The result is never larger than the original: otherwise
# lower JPEG quality, and if that does not help, the original stays.
set -eu

SRC=${SRC:-/u}
B=${B:-/b}
# (the list of notes: pictures.txt, or pictures.txt in a folder from before the names changed)
ANGABEN=${ANGABEN:-$([ -f /s/bilder.txt ] && echo /s/bilder.txt || echo /s/pictures.txt)}
MARKE="bereinigt (make pictures)"   # marker in the JPEG comment, also read by pictures-small.sh: stays as it is
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT

# Note from pictures.txt: angabe <path> <key> [default]
angabe() {
  awk -v p="$1" -v k="$2" -v d="${3:-}" '
    $1 == p { for (i = 2; i <= NF; i++) { if ($i ~ /^#/) break; if ($i == k) { v = "yes" } else if (index($i, k "=") == 1) { v = substr($i, length(k) + 2) } } }
    END { print (v == "" ? d : v) }' "$ANGABEN"
}

# The page in the mask: largest area, holes filled, four corners such that the whole area fits in.
# Output: "ok x1,y1 x2,y2 x3,y3 x4,y4 width height" in pixels of the original, or "no <reason>".
ECKEN='
function push(i) { q[++qn] = i }
BEGIN { n = 0 }
NR == 1 { next }
NR == 2 { W = $1; H = $2; next }
NR == 3 { next }
{ for (i = 1; i <= NF; i++) m[n++] = ($i > 127) }
END {
  # largest connected area
  best = 0
  for (s = 0; s < n; s++) {
    if (!m[s] || s in lab) continue
    qn = 0; qh = 0; push(s); lab[s] = s; c = 0
    while (qh < qn) {
      p = q[++qh]; c++; x = p % W; y = int(p / W)
      if (x > 0 && m[p-1] && !((p-1) in lab)) { lab[p-1] = s; push(p-1) }
      if (x < W-1 && m[p+1] && !((p+1) in lab)) { lab[p+1] = s; push(p+1) }
      if (y > 0 && m[p-W] && !((p-W) in lab)) { lab[p-W] = s; push(p-W) }
      if (y < H-1 && m[p+W] && !((p+W) in lab)) { lab[p+W] = s; push(p+W) }
    }
    if (c > best) { best = c; bl = s }
  }
  if (best < 0.2 * n) { print "no page too small (" int(100 * best / n) " %)"; exit }
  for (p = 0; p < n; p++) pg[p] = ((p in lab) && lab[p] == bl)
  # fill holes: what cannot be reached from the picture edge belongs to the page
  qn = 0; qh = 0
  for (x = 0; x < W; x++) { if (!pg[x]) { out[x] = 1; push(x) } p = (H-1) * W + x; if (!pg[p] && !(p in out)) { out[p] = 1; push(p) } }
  for (y = 0; y < H; y++) { p = y * W; if (!pg[p] && !(p in out)) { out[p] = 1; push(p) } p = y * W + W - 1; if (!pg[p] && !(p in out)) { out[p] = 1; push(p) } }
  while (qh < qn) {
    p = q[++qh]; x = p % W; y = int(p / W)
    if (x > 0 && !pg[p-1] && !((p-1) in out)) { out[p-1] = 1; push(p-1) }
    if (x < W-1 && !pg[p+1] && !((p+1) in out)) { out[p+1] = 1; push(p+1) }
    if (y > 0 && !pg[p-W] && !((p-W) in out)) { out[p-W] = 1; push(p-W) }
    if (y < H-1 && !pg[p+W] && !((p+W) in out)) { out[p+W] = 1; push(p+W) }
  }
  area = 0
  a1 = 1e9; a2 = -1e9; b1 = 1e9; b2 = -1e9
  for (p = 0; p < n; p++) {
    if (p in out) continue
    area++; x = p % W; y = int(p / W)
    if (x + y < a1) { a1 = x + y; X[1] = x; Y[1] = y }   # top left
    if (x - y > b2) { b2 = x - y; X[2] = x; Y[2] = y }   # top right
    if (x + y > a2) { a2 = x + y; X[3] = x; Y[3] = y }   # bottom right
    if (x - y < b1) { b1 = x - y; X[4] = x; Y[4] = y }   # bottom left
  }
  # push every edge outwards until the whole area lies inside, plus a little margin
  for (k = 1; k <= 4; k++) {
    j = k % 4 + 1; dx = X[j] - X[k]; dy = Y[j] - Y[k]; l = sqrt(dx * dx + dy * dy)
    if (l < 0.2 * (W < H ? W : H)) { print "no corners coincide"; exit }
    nx[k] = dy / l; ny[k] = -dx / l; off[k] = 0
  }
  for (p = 0; p < n; p++) {
    if (p in out) continue
    x = p % W; y = int(p / W)
    for (k = 1; k <= 4; k++) { d = (x - X[k]) * nx[k] + (y - Y[k]) * ny[k]; if (d > off[k]) off[k] = d }
  }
  for (k = 1; k <= 4; k++) { px[k] = X[k] + nx[k] * (off[k] + pad); py[k] = Y[k] + ny[k] * (off[k] + pad); ex[k] = -ny[k]; ey[k] = nx[k] }
  # new corner k = intersection of the previous edge with edge k
  for (k = 1; k <= 4; k++) {
    i = (k + 2) % 4 + 1
    den = ex[i] * ey[k] - ey[i] * ex[k]
    if (den == 0) { print "no edges parallel"; exit }
    t = ((px[k] - px[i]) * ey[k] - (py[k] - py[i]) * ex[k]) / den
    cx[k] = px[i] + t * ex[i]; cy[k] = py[i] + t * ey[i]
  }
  quad = 0
  for (k = 1; k <= 4; k++) { j = k % 4 + 1; quad += cx[k] * cy[j] - cx[j] * cy[k] }
  quad = (quad < 0 ? -quad : quad) / 2
  if (area < 0.72 * quad) { print "no area is no quadrilateral (" int(100 * area / quad) " %)"; exit }
  f = FW / W
  for (k = 1; k <= 4; k++) { cx[k] *= f; cy[k] *= f }
  wt = sqrt((cx[2]-cx[1])^2 + (cy[2]-cy[1])^2); wb = sqrt((cx[3]-cx[4])^2 + (cy[3]-cy[4])^2)
  hl = sqrt((cx[4]-cx[1])^2 + (cy[4]-cy[1])^2); hr = sqrt((cx[3]-cx[2])^2 + (cy[3]-cy[2])^2)
  printf "ok %.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f %d %d\n", cx[1], cy[1], cx[2], cy[2], cx[3], cy[3], cx[4], cy[4], (wt > wb ? wt : wb), (hl > hr ? hl : hr)
}'

eins() {
  rel=$1
  in="$SRC/$rel"
  [ -f "$in" ] || { echo "MISSING  $rel"; return; }
  if [ "$(angabe "$rel" aus)" = yes ]; then echo "skipped  $rel"; return; fi
  case "$(magick identify -format %c "$in" 2>/dev/null)" in "$MARKE"*) echo "done     $rel"; return ;; esac
  [ -f "$B/neu/$rel" ] && return

  # upright (EXIF, plus the note drehen=)
  magick "$in" -auto-orient -rotate "$(angabe "$rel" drehen 0)" +repage "$T/a.png"
  FW=$(magick identify -format %w "$T/a.png")

  # Paper: little colour and not dark. The table (wood) has colour, the control bars of a
  # screenshot are black.
  wie="crop"
  if [ "$(angabe "$rel" rand)" = kein ]; then
    ecken="no rand=kein"
  else
    magick "$T/a.png" -resize 400x400 "$T/k.png"
    magick "$T/k.png" -colorspace HSB -channel G -separate +channel -threshold 24% -negate "$T/s.png"
    magick "$T/k.png" -colorspace Gray -threshold 22% "$T/v.png"
    magick "$T/s.png" "$T/v.png" -compose Multiply -composite -morphology Close Disk:3 -morphology Open Disk:4 -compress none pgm:- \
      | awk -v FW="$FW" -v pad=2 "$ECKEN" > "$T/ecken"
    ecken=$(cat "$T/ecken")
  fi
  case "$ecken" in
    ok*)
      set -- $ecken
      magick "$T/a.png" -virtual-pixel White -define distort:viewport="${6}x${7}+0+0" -filter Lanczos \
        -distort Perspective "$2 0,0 $3 $6,0 $4 $6,$7 $5 0,$7" +repage "$T/b.png" ;;
    *) wie="no crop (${ecken#no })"; cp "$T/a.png" "$T/b.png" ;;
  esac

  # Kind: a photo in the book has dark areas; writing disappears when everything narrow is removed.
  art=$(angabe "$rel" art)
  if [ -z "$art" ]; then
    dunkel=$(magick "$T/b.png" -resize 240x -colorspace Gray \( +clone -statistic Maximum 5x5 -blur 0x12 \) -compose Divide_Src -composite \
      -gravity Center -crop 86%x86%+0+0 +repage -threshold 55% -negate -morphology Open Disk:2 -format '%[fx:int(1000*mean)]' info:)
    if [ "$dunkel" -gt 15 ]; then art=bild; else art=text; fi
    wie="$wie, dark areas $dunkel ‰"
  fi

  W=$(magick identify -format %w "$T/b.png"); H=$(magick identify -format %h "$T/b.png")
  case "$art" in
    text)
      # Lighting: the paper without writing (maximum on a small scale), softened; the picture divided by it
      magick "$T/b.png" -colorspace Gray \
        \( +clone -resize 12.5% -statistic Maximum 5x5 -blur 0x8 -resize "${W}x${H}!" \) -compose Divide_Src -composite \
        -level 10%,93% -unsharp 0x1.1+0.6+0.02 "$T/c.png" ;;
    bild)
      magick "$T/b.png" \
        \( +clone -resize 6.25% -statistic Maximum 5x5 -blur 0x12 -resize "${W}x${H}!" \) -compose Divide_Src -composite \
        -colorspace Gray -level 4%,100% "$T/c.png" ;;
    farbe)
      magick "$T/b.png" -contrast-stretch 0.3%x0.3% "$T/c.png" ;;
    *) echo "ERROR    $rel: unknown art=$art" >&2; exit 1 ;;
  esac
  # PNG=1: keep the lossless version, as input for dewarp/flatten.sh
  if [ -n "${PNG:-}" ]; then mkdir -p "$(dirname "$B/png/$rel")"; cp "$T/c.png" "$B/png/$rel.png"; fi
  # at most 2400 px, quality 85; never larger than the original
  vorher=$(wc -c < "$in"); nachher=$((vorher + 1))
  for q in 85 80 75 70 65 60 55 50; do
    magick "$T/c.png" -resize '2400x2400>' -strip -set comment "$MARKE" -sampling-factor 4:2:0 -quality $q "$T/c.jpg"
    nachher=$(wc -c < "$T/c.jpg")
    [ "$nachher" -le "$vorher" ] && break
  done
  if [ "$nachher" -gt "$vorher" ]; then echo "kept     $rel: result larger than the original ($nachher > $vorher bytes)"; return; fi
  mkdir -p "$(dirname "$B/neu/$rel")" "$B/paare"
  cp "$T/c.jpg" "$B/neu/$rel"
  magick "$in" -auto-orient -resize x1300 \( "$T/c.jpg" -resize x1300 \) -background '#888' +smush 30 -quality 85 \
    "$B/paare/$(echo "$rel" | tr / _ | sed 's/\.[a-z]*$//').jpg"
  echo "$art     $rel: $wie, $vorher -> $nachher bytes (quality $q)"
}

# Copy the version that was looked at over the photo; the original stays in build/bilder/original.
ersetzen() {
  rel=$1
  neu="$B/neu/$rel"
  [ -f "$neu" ] || return 0
  if [ "$(angabe "$rel" aus)" = yes ]; then rm -f "$neu"; echo "skipped  $rel"; return; fi
  mkdir -p "$(dirname "$B/original/$rel")"
  [ -f "$B/original/$rel" ] || cp -p "$SRC/$rel" "$B/original/$rel"
  cp "$neu" "$SRC/$rel" && rm -f "$neu"
  echo "replaced $rel"
}

tun=eins
if [ "${1:-}" = replace ]; then tun=ersetzen; shift; fi
while IFS= read -r rel; do [ -n "$rel" ] && $tun "$rel"; done < "$1"
