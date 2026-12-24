package main

// A sheet with several photos, cut into its photos (make pictures-split FILE=…). Relatives scan
// or photograph an album page or a handful of prints at once; the tree wants one file per photo.
//
// What it does, and what it leaves to the one who looks:
//
//	find     what is not the ground of the sheet (the paper, the album page, the scanner's lid):
//	         every connected patch of it large enough to be a photo; a patch is cut again
//	         wherever a strip of ground runs right across it (prints laid close together, a
//	         hair across the gap)
//	straighten  a photo that lies a few degrees askew is turned upright; one that lies on its side
//	         or head down cannot be told from its content: TURN says so after a look
//	border   a white border looks like the paper: each side is pushed out to where the border ends
//	         (the step up to the ground, or a shadow line), or by as much as the other sides
//	         found; a print without a border ends where its picture ends
//	preview  every piece as a file of its own and one picture of the sheet with the pieces drawn
//	         in and numbered; nothing in the folder of the facsimiles is touched
//
// Photos that touch, or that cover the rim of the sheet all round, cannot be told apart by their ground,
// and where one picture ends and the next begins cannot be told from an edge inside a picture.
// Then it says so and writes the picture of the sheet with a grid in per cent, and CUT names the
// pieces by hand, as the report prints them for what it does find.
//
// Plain Go with the standard library: it reads and writes JPEG and PNG. A phone photo of a sheet
// is first cropped and set upright by `make pictures` (it honours the camera's orientation; this
// does not).

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	splitWork       = 1000  // pixels of the longer side the sheet is searched at
	splitDiffer     = 0.08  // how far a pixel's brightness lies from the ground's to count as a photo's
	splitColour     = 0.12  // or its saturation above the ground's
	splitMinArea    = 0.012 // the share of the sheet a photo covers at least
	splitMinSide    = 0.05  // and of the sheet's shorter side its shorter side
	splitAskew      = 0.7   // degrees below which a photo counts as lying straight
	splitMaxAskew   = 25.0  // and above which its edges are not trusted: it is cut as it lies
	splitAgree      = 2.0   // degrees the four edges of a photo may disagree about how it lies
	splitBorder     = 0.10  // how far, as a share of its shorter side, a photo's white border may reach
	splitGroundLike = 0.012 // how near the ground's brightness, averaged along a side, counts as ground: a border differs by more
	splitPad        = 0.005 // the margin, as a share of the shorter side, where no border was found
	splitEven       = 0.06  // how far the ground of a sheet varies in brightness along its rim
	splitRim        = 0.35  // the share of the rim the ground must show at least, when photos run off the sheet
	splitGap        = 0.015 // the share of a strip across a patch that may be photo (a hair, a speck) and the strip still ground
	splitWhole      = 0.9   // a single piece that covers this share of the sheet in both directions is the sheet, no photo
	splitThin       = 0.03  // a row or column at the rim of a patch filled less than this is a hair or a speck, not the photo
	splitQuality    = 92
	splitOverview   = 1400 // pixels of the longer side of the picture of the sheet
	splitMaxPieces  = 60
)

// Piece is one photo on a sheet: an upright rectangle after turning the sheet by -Angle around
// the piece's middle. Everything in pixels of the sheet.
type Piece struct {
	CX, CY float64 // the middle
	HW, HH float64 // half its width and height
	Angle  float64 // degrees it lies askew, clockwise on the screen
	Turn   int     // quarter turns clockwise to set it upright, by hand (TURN)
}

// box is the piece's upright box on the sheet, in per cent of it: what CUT takes.
func (p Piece) box(w, h int) string {
	return fmt.Sprintf("%.1f,%.1f,%.1f,%.1f", 100*(p.CX-p.HW)/float64(w), 100*(p.CY-p.HH)/float64(h), 200*p.HW/float64(w), 200*p.HH/float64(h))
}

// plane is a sheet made small: brightness and saturation of each pixel, 0 to 1.
type plane struct {
	w, h     int
	lum, sat []float64
	scale    int // pixels of the sheet per pixel here
}

func lumSat(c color.Color) (float64, float64) {
	r, g, b, _ := c.RGBA()
	R, G, B := float64(r)/65535, float64(g)/65535, float64(b)/65535
	mx, mn := math.Max(R, math.Max(G, B)), math.Min(R, math.Min(G, B))
	return 0.299*R + 0.587*G + 0.114*B, mx - mn
}

// shrink averages the sheet down to the size it is searched at.
func shrink(img image.Image) *plane {
	b := img.Bounds()
	scale := (max(b.Dx(), b.Dy()) + splitWork - 1) / splitWork
	scale = max(scale, 1)
	p := &plane{w: b.Dx() / scale, h: b.Dy() / scale, scale: scale}
	p.lum, p.sat = make([]float64, p.w*p.h), make([]float64, p.w*p.h)
	// a few samples per cell are enough to tell paper from picture
	step := max(scale/4, 1)
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			var l, s, n float64
			for dy := 0; dy < scale; dy += step {
				for dx := 0; dx < scale; dx += step {
					cl, cs := lumSat(img.At(b.Min.X+x*scale+dx, b.Min.Y+y*scale+dy))
					l, s, n = l+cl, s+cs, n+1
				}
			}
			p.lum[y*p.w+x], p.sat[y*p.w+x] = l/n, s/n
		}
	}
	return p
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[len(s)/2]
}

// ground is the brightness and saturation of what the photos lie on: the one brightness most of
// the rim of the sheet has. Photos may run off the sheet and cover part of its rim; the ground is
// still what the rest of it shows. False when no brightness holds a fair share of the rim
// (splitRim): then photos cover it all round, and there is no ground to tell them by.
func (p *plane) ground() (float64, float64, bool) {
	rim := max(min(p.w, p.h)/50, 1)
	var l, s []float64
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			if x < rim || y < rim || x >= p.w-rim || y >= p.h-rim {
				l, s = append(l, p.lum[y*p.w+x]), append(s, p.sat[y*p.w+x])
			}
		}
	}
	// the densest stretch of brightness, splitEven wide
	sorted := append([]float64(nil), l...)
	sort.Float64s(sorted)
	best, at := 0, 0
	for i, j := 0, 0; i < len(sorted); i++ {
		for j < len(sorted) && sorted[j]-sorted[i] <= splitEven {
			j++
		}
		if j-i > best {
			best, at = j-i, i
		}
	}
	if float64(best) < splitRim*float64(len(sorted)) {
		return 0, 0, false
	}
	gl := sorted[at+best/2]
	var gs []float64
	for i, v := range l {
		if math.Abs(v-gl) <= splitEven {
			gs = append(gs, s[i])
		}
	}
	return gl, median(gs), true
}

// grow spreads a mask by r pixels (shrink: its opposite), in a square.
func grow(m []bool, w, h, r int, want bool) []bool {
	// in two passes, along the rows and along the columns
	pass := func(src []bool, dx, dy int) []bool {
		out := make([]bool, len(src))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				v := !want
				for d := -r; d <= r; d++ {
					xx, yy := x+d*dx, y+d*dy
					if xx < 0 || yy < 0 || xx >= w || yy >= h {
						continue
					}
					if src[yy*w+xx] == want {
						v = want
						break
					}
				}
				out[y*w+x] = v
			}
		}
		return out
	}
	return pass(pass(m, 1, 0), 0, 1)
}

// patches are the connected areas of a mask, each as the list of its pixels.
func patches(m []bool, w, h int) [][]int {
	seen := make([]bool, len(m))
	var out [][]int
	for s := range m {
		if !m[s] || seen[s] {
			continue
		}
		seen[s] = true
		patch := []int{s}
		for i := 0; i < len(patch); i++ {
			p := patch[i]
			x, y := p%w, p/w
			for _, n := range [4][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
				if n[0] < 0 || n[1] < 0 || n[0] >= w || n[1] >= h {
					continue
				}
				if q := n[1]*w + n[0]; m[q] && !seen[q] {
					seen[q] = true
					patch = append(patch, q)
				}
			}
		}
		out = append(out, patch)
	}
	return out
}

// apart cuts a patch wherever a strip of ground runs right across it, from one side of its box
// to the other: prints that lie close enough to count as one patch (a hair across the gap, the
// soft edges of a compressed scan) are separate photos again. A strip may hold a little that
// is not ground (splitGap), must be at least two pixels wide, and the widest one is cut first.
func apart(patch []int, w int) [][]int {
	x1, y1, x2, y2 := w, math.MaxInt, -1, -1
	for _, p := range patch {
		x, y := p%w, p/w
		x1, y1, x2, y2 = min(x1, x), min(y1, y), max(x2, x), max(y2, y)
	}
	cols, rows := make([]int, x2-x1+1), make([]int, y2-y1+1)
	for _, p := range patch {
		cols[p%w-x1]++
		rows[p/w-y1]++
	}
	// the widest strip of ground inside the box, as its first line and its width
	strip := func(counts []int, across int) (int, int) {
		allowed := int(splitGap * float64(across))
		best, at, start := 0, -1, -1
		for i, c := range counts {
			if c <= allowed {
				if start < 0 {
					start = i
				}
				continue
			}
			if start > 0 && i-start > best { // (a strip at the very rim of the box is its ragged edge)
				best, at = i-start, start
			}
			start = -1
		}
		return at, best
	}
	cx, cw := strip(cols, len(rows))
	cy, ch := strip(rows, len(cols))
	if max(cw, ch) < 2 {
		return [][]int{patch}
	}
	var a, b []int
	for _, p := range patch {
		x, y := p%w-x1, p/w-y1
		switch {
		case cw >= ch && x < cx, cw < ch && y < cy:
			a = append(a, p)
		case cw >= ch && x >= cx+cw, cw < ch && y >= cy+ch:
			b = append(b, p)
		}
	}
	if len(a) == 0 || len(b) == 0 {
		return [][]int{patch}
	}
	return append(apart(a, w), apart(b, w)...)
}

// trimmed is a patch without what hangs on its rim: a row or column at the edge of its box that
// is hardly filled (splitThin) is a hair or a speck that touches the photo, not the photo.
func trimmed(patch []int, w int) []int {
	for {
		x1, y1, x2, y2 := w, math.MaxInt, -1, -1
		for _, p := range patch {
			x, y := p%w, p/w
			x1, y1, x2, y2 = min(x1, x), min(y1, y), max(x2, x), max(y2, y)
		}
		if x2-x1 < 4 || y2-y1 < 4 {
			return patch
		}
		cols, rows := make([]int, x2-x1+1), make([]int, y2-y1+1)
		for _, p := range patch {
			cols[p%w-x1]++
			rows[p/w-y1]++
		}
		thinCol, thinRow := int(splitThin*float64(len(rows))), int(splitThin*float64(len(cols)))
		left, right, top, bottom := cols[0] <= thinCol, cols[len(cols)-1] <= thinCol, rows[0] <= thinRow, rows[len(rows)-1] <= thinRow
		if !left && !right && !top && !bottom {
			return patch
		}
		var kept []int
		for _, p := range patch {
			x, y := p%w, p/w
			if (left && x == x1) || (right && x == x2) || (top && y == y1) || (bottom && y == y2) {
				continue
			}
			kept = append(kept, p)
		}
		patch = kept
	}
}

// lie tells how a patch lies: the angle its four edges agree on, 0 when it lies straight, when
// they disagree (it is no rectangle) or when it lies too far askew to trust them.
func lie(patch []int, w int) float64 {
	type pt struct{ x, y float64 }
	var tl, tr, br, bl pt
	a1, a2, b1, b2 := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, p := range patch {
		x, y := float64(p%w), float64(p/w)
		if x+y < a1 {
			a1, tl = x+y, pt{x, y}
		}
		if x+y > a2 {
			a2, br = x+y, pt{x, y}
		}
		if x-y > b2 {
			b2, tr = x-y, pt{x, y}
		}
		if x-y < b1 {
			b1, bl = x-y, pt{x, y}
		}
	}
	deg := func(a, b pt) float64 { return math.Atan2(b.y-a.y, b.x-a.x) * 180 / math.Pi }
	angles := []float64{deg(tl, tr), deg(bl, br), deg(tl, bl) - 90, deg(tr, br) - 90}
	sort.Float64s(angles)
	if angles[3]-angles[0] > splitAgree {
		return 0
	}
	a := (angles[1] + angles[2]) / 2
	if math.Abs(a) < splitAskew || math.Abs(a) > splitMaxAskew {
		return 0
	}
	return a
}

// around is the smallest rectangle lying at `angle` that holds the whole patch.
func around(patch []int, w int, angle float64) Piece {
	c, s := math.Cos(angle*math.Pi/180), math.Sin(angle*math.Pi/180)
	u1, u2, v1, v2 := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, p := range patch {
		x, y := float64(p%w)+0.5, float64(p/w)+0.5
		u, v := x*c+y*s, -x*s+y*c
		u1, u2, v1, v2 = math.Min(u1, u), math.Max(u2, u), math.Min(v1, v), math.Max(v2, v)
	}
	u, v := (u1+u2)/2, (v1+v2)/2
	return Piece{CX: u*c - v*s, CY: u*s + v*c, HW: (u2-u1)/2 + 0.5, HH: (v2-v1)/2 + 0.5, Angle: angle}
}

// at is the point of the sheet at (u, v) from the piece's middle, in the piece's own directions.
func (p Piece) at(u, v float64) (float64, float64) {
	c, s := math.Cos(p.Angle*math.Pi/180), math.Sin(p.Angle*math.Pi/180)
	return p.CX + u*c - v*s, p.CY + u*s + v*c
}

// FindPieces finds the photos on a sheet, in reading order: row by row, each from the left.
func FindPieces(img image.Image) []Piece {
	small := shrink(img)
	gl, gs, even := small.ground()
	if !even {
		return nil
	}
	mask := make([]bool, small.w*small.h)
	for i := range mask {
		mask[i] = math.Abs(small.lum[i]-gl) > splitDiffer || small.sat[i]-gs > splitColour
	}
	// close pinholes inside a photo without joining two that lie apart
	mask = grow(grow(mask, small.w, small.h, 1, true), small.w, small.h, 1, false)

	var found []Piece
	minSide := splitMinSide * float64(min(small.w, small.h))
	for _, joined := range patches(mask, small.w, small.h) {
		for _, patch := range apart(joined, small.w) {
			if patch = trimmed(patch, small.w); len(patch) == 0 {
				continue
			}
			p := around(patch, small.w, lie(patch, small.w))
			if 4*p.HW*p.HH < splitMinArea*float64(small.w*small.h) || 2*math.Min(p.HW, p.HH) < minSide {
				continue
			}
			found = append(found, p)
		}
	}
	// a patch inside another's rectangle is part of that photo (a dark figure before a white sky)
	var pieces []Piece
	for i, p := range found {
		inside := false
		for j, q := range found {
			if i != j && math.Abs(p.CX-q.CX)+p.HW <= q.HW+1 && math.Abs(p.CY-q.CY)+p.HH <= q.HH+1 && q.HW*q.HH > p.HW*p.HH {
				inside = true
			}
		}
		if !inside {
			pieces = append(pieces, p)
		}
	}
	f := float64(small.scale)
	b := img.Bounds()
	for i := range pieces {
		p := &pieces[i]
		p.CX, p.CY, p.HW, p.HH = p.CX*f, p.CY*f, p.HW*f, p.HH*f
	}
	// one piece that is the sheet: a single print that fills it, or prints that touch all round
	if len(pieces) == 1 && 2*pieces[0].HW >= splitWhole*float64(b.Dx()) && 2*pieces[0].HH >= splitWhole*float64(b.Dy()) {
		return nil
	}
	for i := range pieces {
		p := &pieces[i]
		widen(img, p, gl, small.scale)
		// never beyond the sheet
		if p.Angle == 0 {
			x1, y1 := math.Max(p.CX-p.HW, 0), math.Max(p.CY-p.HH, 0)
			x2, y2 := math.Min(p.CX+p.HW, float64(b.Dx())), math.Min(p.CY+p.HH, float64(b.Dy()))
			p.CX, p.CY, p.HW, p.HH = (x1+x2)/2, (y1+y2)/2, (x2-x1)/2, (y2-y1)/2
		}
	}
	// reading order: pieces whose middles lie on one height form a row
	sort.SliceStable(pieces, func(i, j int) bool {
		a, c := pieces[i], pieces[j]
		if math.Abs(a.CY-c.CY) > math.Min(a.HH, c.HH) {
			return a.CY < c.CY
		}
		return a.CX < c.CX
	})
	if len(pieces) > splitMaxPieces {
		pieces = pieces[:splitMaxPieces]
	}
	return pieces
}

// widen pushes each side of a piece out to where the print ends. A white border looks like the
// ground, so the patch ends where the picture does; beyond it the brightness, averaged along the
// side, shows what follows (borderEnd): a border and its end, or the ground straight away. A side
// that shows a border ends there; a side that shows none takes what the sides with a border found
// (a print's border is as wide on every side), and ends at the picture when no side shows one: a
// print without a border, or one whose border cannot be told from the ground. It never takes
// ground it has no sign of a border for.
func widen(img image.Image, p *Piece, ground float64, scale int) {
	b := img.Bounds()
	short := 2 * math.Min(p.HW, p.HH)
	reach := int(splitBorder * short)
	skip := scale + 2 // the patch's own edge is known only to a few pixels
	// the four sides: the direction outwards (in the piece's own directions) and half the side's length
	sides := [4]struct{ du, dv, half, far float64 }{
		{-1, 0, p.HH, p.HW}, {1, 0, p.HH, p.HW}, {0, -1, p.HW, p.HH}, {0, 1, p.HW, p.HH},
	}
	mean := func(k, d int) (float64, bool) {
		s := sides[k]
		var sum, n float64
		for i := -40; i <= 40; i++ {
			t := float64(i) / 50 * s.half // the corners are left out
			u, v := s.du*(s.far+float64(d))+math.Abs(s.dv)*t, s.dv*(s.far+float64(d))+math.Abs(s.du)*t
			x, y := p.at(u, v)
			if x < 0 || y < 0 || x >= float64(b.Dx()) || y >= float64(b.Dy()) {
				return 0, false
			}
			l, _ := lumSat(img.At(b.Min.X+int(x), b.Min.Y+int(y)))
			sum, n = sum+l, n+1
		}
		return sum / n, true
	}
	var out [4]float64
	var kinds [4]int
	var borders []float64
	for k := range sides {
		var prof []float64
		for d := skip; d <= reach; d++ {
			m, ok := mean(k, d)
			if !ok {
				break
			}
			prof = append(prof, m)
		}
		at, kind := borderEnd(prof, ground)
		kinds[k] = kind
		switch kind {
		case endBorder:
			out[k] = float64(skip + at + 2)
			borders = append(borders, out[k])
		case endBare:
			// the ground begins at this sample at the latest: the picture ends just before it
			out[k] = float64(max(skip+at-1, 0))
		default:
			out[k] = splitPad * short
		}
	}
	if len(borders) > 0 {
		for k := range out {
			if kinds[k] != endBorder {
				out[k] = median(borders)
			}
		}
	}
	// left, right, top, bottom: the middle moves with what the sides gained
	du, dv := (out[1]-out[0])/2, (out[3]-out[2])/2
	p.CX, p.CY = p.at(du, dv)
	p.HW += (out[0] + out[1]) / 2
	p.HH += (out[2] + out[3]) / 2
}

// What a side's profile shows beyond the picture.
const (
	endNone   = iota // nothing to go by: the sheet ends, or the next print follows without ground between
	endBare          // the ground straight away: no border that could be seen
	endBorder        // a border, and where it ends
)

// borderEnd reads a side's profile (the brightness averaged along the side, going outwards from
// the picture) and says what follows the picture and where, as a sample of the profile.
//
// A border: after the picture's soft edge the profile stays for a stretch at one brightness that
// can be told from the ground, and the print ends where the profile then comes clearly nearer
// to the ground and stays there, with or without a shadow line before it. What lies beside the
// border need not be the ground's own brightness: paper between prints is often a little darker
// than a scanner's lid at the rim, so the border is told by the step, not by a fixed level. Or,
// where the border is as light as the ground, a shadow line alone: a short dip that comes back
// to the ground; the print ends after it.
//
// The ground straight away: the print has no border here that could be seen, and ends with its
// picture (the sample where the ground begins).
//
// What is off the ground further out and does not come back is the next print; it is never taken
// for this one's end.
func borderEnd(prof []float64, ground float64) (int, int) {
	const (
		stretch = 4     // samples in a row that make a border
		line    = 8     // samples a shadow line is wide at most
		clearly = 0.35  // the share of a border's distance from the ground the profile must come nearer by
		atLeast = 0.008 // and at least this much
	)
	off := func(i int) float64 { return math.Abs(prof[i] - ground) }
	i := 0
	for i < len(prof) && off(i) > splitDiffer { // the picture's soft edge
		i++
	}
	if i+stretch > len(prof) {
		return 0, endNone
	}
	levels := make([]float64, stretch)
	for k := range levels {
		levels[k] = off(i + k)
	}
	if border := median(levels); border > splitGroundLike && border <= splitDiffer {
		near := border - math.Max(atLeast, clearly*border)
		dark := 0
		for j := i + 1; j+2 < len(prof); j++ {
			if off(j) > splitDiffer {
				if dark++; dark > line {
					break
				}
				continue
			}
			if off(j) < near && off(j+1) < near && off(j+2) < near {
				return j, endBorder
			}
		}
		return 0, endNone
	}
	// on the ground: a shadow line within reach ends a border that cannot be seen itself
	isGround := func(i int) bool { return off(i) <= splitGroundLike }
	for j := i; j < len(prof); j++ {
		if isGround(j) {
			continue
		}
		k := j
		for k < len(prof) && !isGround(k) {
			k++
		}
		if k-j <= line && k+1 < len(prof) && isGround(k) && isGround(k+1) {
			return k, endBorder
		}
		break
	}
	return i, endBare
}

// CutPiece cuts one piece out of the sheet, set straight, and turned as Turn says.
func CutPiece(img image.Image, p Piece) *image.RGBA {
	b := img.Bounds()
	w, h := max(int(math.Round(2*p.HW)), 1), max(int(math.Round(2*p.HH)), 1)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	sample := func(x, y float64) color.RGBA {
		// between the four pixels around the point; beyond the sheet its rim
		x, y = math.Min(math.Max(x-0.5, 0), float64(b.Dx()-1)), math.Min(math.Max(y-0.5, 0), float64(b.Dy()-1))
		x0, y0 := int(x), int(y)
		x1, y1 := min(x0+1, b.Dx()-1), min(y0+1, b.Dy()-1)
		fx, fy := x-float64(x0), y-float64(y0)
		var c [4]float64
		for _, q := range [4]struct {
			x, y int
			f    float64
		}{{x0, y0, (1 - fx) * (1 - fy)}, {x1, y0, fx * (1 - fy)}, {x0, y1, (1 - fx) * fy}, {x1, y1, fx * fy}} {
			r, g, bl, a := img.At(b.Min.X+q.x, b.Min.Y+q.y).RGBA()
			c[0], c[1], c[2], c[3] = c[0]+q.f*float64(r), c[1]+q.f*float64(g), c[2]+q.f*float64(bl), c[3]+q.f*float64(a)
		}
		return color.RGBA{uint8(c[0]/257 + 0.5), uint8(c[1]/257 + 0.5), uint8(c[2]/257 + 0.5), uint8(c[3]/257 + 0.5)}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx, sy := p.at(float64(x)+0.5-p.HW, float64(y)+0.5-p.HH)
			if p.Angle == 0 {
				out.SetRGBA(x, y, color.RGBAModel.Convert(img.At(b.Min.X+min(max(int(sx), 0), b.Dx()-1), b.Min.Y+min(max(int(sy), 0), b.Dy()-1))).(color.RGBA))
			} else {
				out.SetRGBA(x, y, sample(sx, sy))
			}
		}
	}
	for t := 0; t < ((p.Turn%4)+4)%4; t++ {
		out = quarterTurn(out)
	}
	return out
}

// quarterTurn turns a picture by 90 degrees clockwise.
func quarterTurn(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.SetRGBA(b.Dy()-1-y, x, src.RGBAAt(x, y))
		}
	}
	return out
}

// parseCut reads the pieces named by hand: "left,top,width,height" in per cent of the sheet, one per piece.
func parseCut(cut string, w, h int) ([]Piece, error) {
	var out []Piece
	for _, f := range strings.Fields(cut) {
		parts := strings.Split(f, ",")
		if len(parts) != 4 {
			return nil, fmt.Errorf("CUT %q: a piece is left,top,width,height in per cent of the sheet, e.g. 5,4,42,30", f)
		}
		var v [4]float64
		for i, s := range parts {
			n, err := strconv.ParseFloat(s, 64)
			if err != nil || n < 0 || n > 100 {
				return nil, fmt.Errorf("CUT %q: %q is no per cent between 0 and 100", f, s)
			}
			v[i] = n / 100
		}
		if v[2] <= 0 || v[3] <= 0 || v[0]+v[2] > 1.0001 || v[1]+v[3] > 1.0001 {
			return nil, fmt.Errorf("CUT %q: the piece reaches beyond the sheet or has no size", f)
		}
		out = append(out, Piece{CX: (v[0] + v[2]/2) * float64(w), CY: (v[1] + v[3]/2) * float64(h), HW: v[2] / 2 * float64(w), HH: v[3] / 2 * float64(h)})
	}
	return out, nil
}

// applyTurns sets the quarter turns named by hand: "2:90 5:180", the number of the piece and the
// degrees it is turned clockwise (270: a quarter turn against the clock).
func applyTurns(pieces []Piece, turn string) error {
	for _, f := range strings.Fields(turn) {
		n, deg, ok := strings.Cut(f, ":")
		i, err1 := strconv.Atoi(n)
		d, err2 := strconv.Atoi(deg)
		if !ok || err1 != nil || err2 != nil || d%90 != 0 {
			return fmt.Errorf("TURN %q: number of the piece, a colon, and 90, 180 or 270 degrees clockwise (270: a quarter turn against the clock), e.g. 2:90", f)
		}
		if i < 1 || i > len(pieces) {
			return fmt.Errorf("TURN %q: there is no piece %d (%d pieces)", f, i, len(pieces))
		}
		pieces[i-1].Turn = d / 90
	}
	return nil
}

// --- the picture of the sheet with its pieces ---

// digits as they are drawn on the overview: five columns by seven rows each, a row per string.
var splitDigits = [10][7]string{
	{"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	{"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	{"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	{"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	{"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	{"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	{"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	{"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	{"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	{"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
}

// Overview is the sheet, made small, with every piece outlined and numbered. Without pieces it
// carries a grid instead, a line every ten per cent with its number at the top and on the left:
// what the pieces are read off by when they are named by hand.
func Overview(img image.Image, pieces []Piece) *image.RGBA {
	b := img.Bounds()
	scale := math.Min(1, float64(splitOverview)/float64(max(b.Dx(), b.Dy())))
	w, h := max(int(float64(b.Dx())*scale), 1), max(int(float64(b.Dy())*scale), 1)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.Set(x, y, img.At(b.Min.X+int(float64(x)/scale), b.Min.Y+int(float64(y)/scale)))
		}
	}
	line := color.RGBA{0xd0, 0x1c, 0x3a, 0xff}
	dot := func(x, y float64, r int, c color.RGBA) {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if px, py := int(x)+dx, int(y)+dy; px >= 0 && py >= 0 && px < w && py < h {
					out.SetRGBA(px, py, c)
				}
			}
		}
	}
	thick := max(w/500, 1)
	cell := max(w/260, 2)
	number := func(label string, lx, ly int) {
		draw.Draw(out, image.Rect(lx-cell, ly-cell, lx+len(label)*6*cell, ly+8*cell).Intersect(out.Bounds()), &image.Uniform{line}, image.Point{}, draw.Src)
		for i, ch := range label {
			for row, bits := range splitDigits[ch-'0'] {
				for col, bit := range bits {
					if bit == '1' {
						draw.Draw(out, image.Rect(lx+(i*6+col)*cell, ly+row*cell, lx+(i*6+col+1)*cell, ly+(row+1)*cell).Intersect(out.Bounds()),
							&image.Uniform{color.White}, image.Point{}, draw.Src)
					}
				}
			}
		}
	}
	if len(pieces) == 0 {
		for i := 1; i < 10; i++ {
			x, y := float64(w*i)/10, float64(h*i)/10
			for t := 0; t < max(w, h); t++ {
				dot(x, float64(t), 0, line)
				dot(float64(t), y, 0, line)
			}
			number(strconv.Itoa(i*10), int(x)+2*cell, 2*cell)
			number(strconv.Itoa(i*10), 2*cell, int(y)+2*cell)
		}
	}
	for n, p := range pieces {
		corners := [4][2]float64{{-p.HW, -p.HH}, {p.HW, -p.HH}, {p.HW, p.HH}, {-p.HW, p.HH}}
		for k := range corners {
			x1, y1 := p.at(corners[k][0], corners[k][1])
			x2, y2 := p.at(corners[(k+1)%4][0], corners[(k+1)%4][1])
			steps := int(math.Hypot(x2-x1, y2-y1)*scale) + 1
			for i := 0; i <= steps; i++ {
				t := float64(i) / float64(steps)
				dot((x1+(x2-x1)*t)*scale, (y1+(y2-y1)*t)*scale, thick, line)
			}
		}
		// the number on a filled field at the top left corner, inside the piece
		x0, y0 := p.at(-p.HW, -p.HH)
		number(strconv.Itoa(n+1), int(x0*scale)+2*cell, int(y0*scale)+2*cell)
	}
	return out
}

// --- files ---

func readPicture(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: no JPEG or PNG that can be read (%v)", path, err)
	}
	return img, nil
}

func writePicture(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if strings.EqualFold(filepath.Ext(path), ".png") {
		err = png.Encode(f, img)
	} else {
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: splitQuality})
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// SplitSheet cuts the sheet in `file` into its photos and writes them to `out`: <name>-<n><ext>
// for each piece and <name>-uebersicht.jpg, the sheet with the pieces drawn in. `cut` names the
// pieces by hand instead of finding them, `turn` sets pieces upright. It returns what it wrote,
// one line per piece.
func SplitSheet(file, out, cut, turn string) ([]string, error) {
	img, err := readPicture(file)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	var pieces []Piece
	if strings.TrimSpace(cut) != "" {
		if pieces, err = parseCut(cut, b.Dx(), b.Dy()); err != nil {
			return nil, err
		}
	} else {
		pieces = FindPieces(img)
	}
	if err := applyTurns(pieces, turn); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(file))
	if ext != ".png" {
		ext = ".jpg"
	}
	name := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	if len(pieces) == 0 {
		grid := filepath.Join(out, name+"-uebersicht.jpg")
		if err := writePicture(grid, Overview(img, nil)); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%s: no separate photos found on the sheet (they touch, they cover its rim all round, or there is none). %s shows the sheet with a grid in per cent: name the pieces by hand, CUT=\"left,top,width,height …\"", file, grid)
	}
	var report []string
	for i, p := range pieces {
		piece := CutPiece(img, p)
		path := filepath.Join(out, fmt.Sprintf("%s-%d%s", name, i+1, ext))
		if err := writePicture(path, piece); err != nil {
			return nil, err
		}
		line := fmt.Sprintf("%d: %s  %d × %d px  CUT %s", i+1, filepath.Base(path), piece.Bounds().Dx(), piece.Bounds().Dy(), p.box(b.Dx(), b.Dy()))
		if p.Angle != 0 {
			line += fmt.Sprintf("  set straight by %.1f°", p.Angle)
		}
		if p.Turn%4 != 0 {
			line += fmt.Sprintf("  turned %d°", (p.Turn%4)*90)
		}
		report = append(report, line)
	}
	if err := writePicture(filepath.Join(out, name+"-uebersicht.jpg"), Overview(img, pieces)); err != nil {
		return nil, err
	}
	return report, nil
}
