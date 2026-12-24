package main

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A sheet as a scanner gives it: a ground with a little noise, and photos laid on it. Made up.
type testSheet struct {
	img  *image.RGBA
	seed uint32
}

func newSheet(w, h int, ground uint8) *testSheet {
	s := &testSheet{img: image.NewRGBA(image.Rect(0, 0, w, h)), seed: 7}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s.set(x, y, float64(ground)+s.noise())
		}
	}
	return s
}

// noise is a few grey levels up or down, the same on every run.
func (s *testSheet) noise() float64 {
	s.seed = s.seed*1664525 + 1013904223
	return float64(s.seed>>24)/255*4 - 2
}

func (s *testSheet) set(x, y int, grey float64) {
	g := uint8(math.Min(math.Max(grey, 0), 255))
	s.img.SetRGBA(x, y, color.RGBA{g, g, g, 255})
}

// testPhoto is a print on the sheet: its middle, its size with the border, how it lies, and what its border is like.
type testPhoto struct {
	cx, cy, w, h float64
	angle        float64 // degrees clockwise
	border       float64 // pixels of border on every side
	borderGrey   float64 // its grey
	shadow       bool    // a thin dark line along its right and lower edge, as a scanner's lamp throws it
	deckle       float64 // pixels its edge runs in and out, as old prints are cut
}

func (s *testSheet) lay(p testPhoto) {
	c, sn := math.Cos(p.angle*math.Pi/180), math.Sin(p.angle*math.Pi/180)
	b := s.img.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dx, dy := float64(x)+0.5-p.cx, float64(y)+0.5-p.cy
			u, v := dx*c+dy*sn, -dx*sn+dy*c
			au, av := math.Abs(u), math.Abs(v)
			// a deckled edge: the print ends a little earlier here, a little later there
			au += p.deckle * (0.5 + 0.5*math.Sin(v/6))
			av += p.deckle * (0.5 + 0.5*math.Sin(u/6))
			switch {
			case au <= p.w/2-p.border && av <= p.h/2-p.border:
				// the picture: mid greys with a pattern, never as light as paper
				grey := 70 + 60*(u/p.w+0.5) + 30*(v/p.h+0.5)
				if (int(math.Floor(u/40))+int(math.Floor(v/40)))%2 == 0 {
					grey += 25
				}
				s.set(x, y, grey+s.noise())
			case au <= p.w/2 && av <= p.h/2:
				s.set(x, y, p.borderGrey+s.noise())
			case p.shadow && ((u > p.w/2 && u <= p.w/2+3 && av <= p.h/2+3) || (v > p.h/2 && v <= p.h/2+3 && au <= p.w/2+3)):
				s.set(x, y, 212+s.noise())
			}
		}
	}
}

func near(got, want, tol float64) bool { return math.Abs(got-want) <= tol }

func TestFindPiecesOnAScan(t *testing.T) {
	s := newSheet(2400, 3200, 243)
	photos := []testPhoto{
		{cx: 1750, cy: 620, w: 640, h: 860},
		{cx: 1200, cy: 2100, w: 1500, h: 950},
		{cx: 680, cy: 560, w: 900, h: 620},
	}
	for _, p := range photos {
		s.lay(p)
	}
	// a speck of dust is no photo
	for y := 2900; y < 2925; y++ {
		for x := 300; x < 325; x++ {
			s.set(x, y, 90)
		}
	}
	got := FindPieces(s.img)
	if len(got) != 3 {
		t.Fatalf("%d pieces, want 3: %+v", len(got), got)
	}
	// in reading order: the upper row from the left, then the lower
	for i, want := range []testPhoto{photos[2], photos[0], photos[1]} {
		p := got[i]
		if !near(p.CX, want.cx, 12) || !near(p.CY, want.cy, 12) || !near(2*p.HW, want.w, 0.03*want.w) || !near(2*p.HH, want.h, 0.03*want.h) || p.Angle != 0 {
			t.Errorf("piece %d = %+v, want the photo %+v", i+1, p, want)
		}
	}
}

func TestFindPiecesKeepsTwoPhotosThatLieClose(t *testing.T) {
	s := newSheet(2400, 1600, 243)
	s.lay(testPhoto{cx: 640, cy: 800, w: 1000, h: 700})
	s.lay(testPhoto{cx: 1700, cy: 800, w: 1000, h: 700}) // 60 pixels of paper between them
	got := FindPieces(s.img)
	if len(got) != 2 {
		t.Fatalf("%d pieces, want 2: %+v", len(got), got)
	}
	// prints without a border: each piece ends where its picture ends, and takes none of the ground between them
	for i, cx := range []float64{640, 1700} {
		p := got[i]
		for side, d := range map[string]float64{
			"left": (cx - 500) - (p.CX - p.HW), "right": (p.CX + p.HW) - (cx + 500), "top": 450 - (p.CY - p.HH), "bottom": (p.CY + p.HH) - 1150,
		} {
			if d < -2 || d > 6 {
				t.Errorf("piece %d: its %s edge lies %.0f pixels outside the print", i+1, side, d)
			}
		}
	}
}

func TestFindPiecesKeepsTheWhiteBorder(t *testing.T) {
	for name, c := range map[string]testPhoto{
		"a border lighter than the paper":                       {borderGrey: 253},
		"a border lighter than the paper, with the shadow line": {borderGrey: 253, shadow: true},
	} {
		s := newSheet(2000, 1500, 243)
		c.cx, c.cy, c.w, c.h, c.border = 1000, 750, 1100, 760, 45
		s.lay(c)
		got := FindPieces(s.img)
		if len(got) != 1 {
			t.Errorf("%s: %d pieces: %+v", name, len(got), got)
			continue
		}
		p := got[0]
		if !near(p.CX, c.cx, 10) || !near(p.CY, c.cy, 10) || !near(2*p.HW, c.w, 22) || !near(2*p.HH, c.h, 22) {
			t.Errorf("%s: piece %+v, want the photo with its border (%v × %v around %v, %v)", name, p, c.w, c.h, c.cx, c.cy)
		}
	}
}

func TestFindPiecesOnADarkGround(t *testing.T) {
	s := newSheet(2000, 1500, 28)
	s.lay(testPhoto{cx: 1000, cy: 750, w: 1100, h: 760, border: 45, borderGrey: 250})
	got := FindPieces(s.img)
	if len(got) != 1 {
		t.Fatalf("%d pieces: %+v", len(got), got)
	}
	if p := got[0]; !near(2*p.HW, 1100, 25) || !near(2*p.HH, 760, 25) {
		t.Errorf("piece %+v, want the photo with its border", p)
	}
}

func TestAPhotoAskewIsSetStraight(t *testing.T) {
	for _, angle := range []float64{8, -5} {
		s := newSheet(2200, 1700, 243)
		s.lay(testPhoto{cx: 1100, cy: 850, w: 1200, h: 800, angle: angle})
		got := FindPieces(s.img)
		if len(got) != 1 {
			t.Fatalf("%v°: %d pieces: %+v", angle, len(got), got)
		}
		p := got[0]
		if !near(p.Angle, angle, 1) || !near(2*p.HW, 1200, 40) || !near(2*p.HH, 800, 40) {
			t.Errorf("%v°: piece %+v", angle, p)
		}
		cut := CutPiece(s.img, p)
		b := cut.Bounds()
		if !near(float64(b.Dx()), 1200, 40) || !near(float64(b.Dy()), 800, 40) {
			t.Errorf("%v°: the cut is %d × %d", angle, b.Dx(), b.Dy())
		}
		// its corners show the picture, not the paper beside a photo that still lies askew
		for _, c := range [4][2]int{{30, 30}, {b.Dx() - 30, 30}, {30, b.Dy() - 30}, {b.Dx() - 30, b.Dy() - 30}} {
			if l, _ := lumSat(cut.At(c[0], c[1])); l > 0.8 {
				t.Errorf("%v°: paper in the corner %v of the cut (brightness %.2f)", angle, c, l)
			}
		}
	}
}

// soften blurs a sheet a little, as a messenger does when it compresses a scan.
func (s *testSheet) soften() {
	b := s.img.Bounds()
	src := image.NewRGBA(b)
	copy(src.Pix, s.img.Pix)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			var sum, n float64
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if xx, yy := x+dx, y+dy; xx >= 0 && yy >= 0 && xx < b.Dx() && yy < b.Dy() {
						sum, n = sum+float64(src.RGBAAt(xx, yy).R), n+1
					}
				}
			}
			s.set(x, y, sum/n)
		}
	}
}

// What the first real sheets were like: a small, soft scan on a white lid, six prints in two
// columns with narrow gaps, their white borders as white as the paper.
func TestFindPiecesOnASmallSoftScanWithNarrowGaps(t *testing.T) {
	s := newSheet(1128, 1600, 246)
	var photos []testPhoto
	for row := 0; row < 3; row++ {
		for col := 0; col < 2; col++ {
			p := testPhoto{cx: 290 + float64(col)*545, cy: 270 + float64(row)*520, w: 520, h: 496, border: 14, borderGrey: 246}
			photos = append(photos, p)
			s.lay(p)
		}
	}
	// a hair across the gap between two prints must not make them one
	for x := 540; x < 570; x++ {
		s.set(x, 300, 60)
		s.set(x, 301, 60)
	}
	s.soften()
	got := FindPieces(s.img)
	if len(got) != 6 {
		t.Fatalf("%d pieces, want 6: %+v", len(got), got)
	}
	for i, want := range photos {
		p := got[i]
		if !near(p.CX, want.cx, 8) || !near(p.CY, want.cy, 8) {
			t.Errorf("piece %d lies around %.0f, %.0f, want %v, %v", i+1, p.CX, p.CY, want.cx, want.cy)
		}
		// a border as white as the ground, without a shadow line, cannot be seen: the piece is the
		// picture at least and the print at most, and never the ground beyond it
		if 2*p.HW < want.w-2*want.border-4 || 2*p.HH < want.h-2*want.border-4 || 2*p.HW > want.w+6 || 2*p.HH > want.h+6 {
			t.Errorf("piece %d is %.0f × %.0f, its picture %v × %v, the print with its border %v × %v", i+1, 2*p.HW, 2*p.HH,
				want.w-2*want.border, want.h-2*want.border, want.w, want.h)
		}
	}
}

// The same sheet as it really was: four of the six prints run off the edge of the scan, so most
// of its right rim is picture. The ground is still there, pure white and unbroken between them.
func TestFindPiecesWhenPrintsRunOffTheSheet(t *testing.T) {
	s := newSheet(1128, 1600, 253)
	var photos []testPhoto
	for row := 0; row < 3; row++ {
		// the left column: the middle print runs off the left edge; the right column: all off the right edge
		left := testPhoto{cx: 290, cy: 270 + float64(row)*520, w: 520, h: 480, border: 14, borderGrey: 245}
		if row == 1 {
			left.cx = 230
		}
		right := testPhoto{cx: 880, cy: 270 + float64(row)*520, w: 540, h: 480, border: 14, borderGrey: 245}
		photos = append(photos, left, right)
	}
	for _, p := range photos {
		s.lay(p)
	}
	s.soften()
	got := FindPieces(s.img)
	if len(got) != 6 {
		t.Fatalf("%d pieces, want 6: %+v", len(got), got)
	}
	for i, want := range photos {
		p := got[i]
		// what of the print is on the sheet
		x1, x2 := math.Max(want.cx-want.w/2, 0), math.Min(want.cx+want.w/2, 1128)
		if p.CX-p.HW < -0.5 || p.CX+p.HW > 1128.5 {
			t.Errorf("piece %d reaches beyond the sheet: %+v", i+1, p)
		}
		// the print with its border and no more: not the ground beyond it up to the next print's border
		if !near(p.CX-p.HW, x1, 8) || !near(p.CX+p.HW, x2, 8) || !near(p.CY-p.HH, want.cy-want.h/2, 8) || !near(p.CY+p.HH, want.cy+want.h/2, 8) {
			t.Errorf("piece %d = %.0f–%.0f × %.0f around y %.0f, want %.0f–%.0f × %v around y %v", i+1, p.CX-p.HW, p.CX+p.HW, 2*p.HH, p.CY, x1, x2, want.h, want.cy)
		}
	}
}

// A print with a deckled border above one with a straight border: the deckled edge is a soft
// step when it is averaged along the side, the neighbour's straight edge a crisp one. The piece
// ends at its own border all the same, not at the neighbour's.
func TestAPieceEndsAtItsOwnBorder(t *testing.T) {
	s := newSheet(1128, 1300, 254)
	upper := testPhoto{cx: 564, cy: 330, w: 700, h: 480, border: 14, borderGrey: 244, deckle: 9}
	lower := testPhoto{cx: 564, cy: 832, w: 700, h: 480, border: 14, borderGrey: 244}
	s.lay(upper)
	s.lay(lower)
	s.soften()
	got := FindPieces(s.img)
	if len(got) != 2 {
		t.Fatalf("%d pieces, want 2: %+v", len(got), got)
	}
	// between the two lie 22 pixels of ground: neither piece takes more than a little of it
	if bottom := got[0].CY + got[0].HH; bottom < upper.cy+upper.h/2-8 || bottom > upper.cy+upper.h/2+8 {
		t.Errorf("the upper piece ends at %.0f, its print at %.0f", bottom, upper.cy+upper.h/2)
	}
	if top := got[1].CY - got[1].HH; top < lower.cy-lower.h/2-8 || top > lower.cy-lower.h/2+8 {
		t.Errorf("the lower piece begins at %.0f, its print at %.0f", top, lower.cy-lower.h/2)
	}
	for i, p := range got {
		if 2*p.HW < 700-12 || 2*p.HW > 700+12 {
			t.Errorf("piece %d is %.0f wide, its print 700", i+1, 2*p.HW)
		}
	}
}

// A ground that is not one brightness, as on the real sheet: the scanner's lid at the rim is pure
// white, the paper between the prints a little darker, by about half of what a white border
// differs from the lid. A print still ends at its border: the border is told by the step up to
// what lies beside it, not by one brightness the whole sheet must have.
func TestAPieceEndsAtItsBorderOnAnUnevenGround(t *testing.T) {
	s := newSheet(1128, 1600, 255)
	b := s.img.Bounds()
	for y := 24; y < b.Dy()-24; y++ {
		for x := 24; x < b.Dx()-24; x++ {
			s.set(x, y, 250+s.noise())
		}
	}
	var photos []testPhoto
	for row := 0; row < 3; row++ {
		for col := 0; col < 2; col++ {
			p := testPhoto{cx: 290 + float64(col)*548, cy: 280 + float64(row)*520, w: 500, h: 470, border: 16, borderGrey: 244}
			photos = append(photos, p)
			s.lay(p)
		}
	}
	s.soften()
	got := FindPieces(s.img)
	if len(got) != 6 {
		t.Fatalf("%d pieces, want 6: %+v", len(got), got)
	}
	for i, want := range photos {
		p := got[i]
		for side, d := range map[string]float64{
			"left": (p.CX - p.HW) - (want.cx - want.w/2), "right": (p.CX + p.HW) - (want.cx + want.w/2),
			"top": (p.CY - p.HH) - (want.cy - want.h/2), "bottom": (p.CY + p.HH) - (want.cy + want.h/2),
		} {
			if math.Abs(d) > 9 {
				t.Errorf("piece %d: its %s edge lies %.0f pixels off the print's", i+1, side, d)
			}
		}
	}
}

// Profiles as they were measured on a real sheet (brightness of 0 to 255 averaged along a side,
// pixel by pixel outwards from where the picture was found to end; the ground is 255).
func TestBorderEndOnMeasuredProfiles(t *testing.T) {
	profile := func(levels ...float64) []float64 {
		out := make([]float64, len(levels))
		for i, v := range levels {
			out[i] = v / 255
		}
		return out
	}
	repeat := func(v float64, n int) []float64 {
		out := make([]float64, n)
		for i := range out {
			out[i] = v
		}
		return out
	}
	// a print without a border, the ground right behind its edge: it ends there, within a few pixels
	bare := profile(append([]float64{248, 253, 255}, repeat(255, 40)...)...)
	if at, kind := borderEnd(bare, 1); kind == endNone || at > 3 {
		t.Errorf("a print without a border: ends at sample %d (kind %d), want at the picture", at, kind)
	}
	// the same, with the next print 45 pixels on: its edge is not this print's end
	next := profile(append(append([]float64{250, 252, 253}, repeat(254, 40)...), 251, 237, 180, 120, 110, 100, 100, 100, 100, 100, 100)...)
	if at, kind := borderEnd(next, 1); kind == endNone || at > 3 {
		t.Errorf("a print without a border beside another: ends at sample %d (kind %d), want at the picture", at, kind)
	}
	// a white border of 12 pixels, 10 levels off the ground, paper beside it 4 levels off: it ends with the border
	bordered := profile(append(append([]float64{150, 230}, repeat(245, 12)...), append([]float64{248}, repeat(251, 30)...)...)...)
	if at, kind := borderEnd(bordered, 1); kind != endBorder || at < 13 || at > 17 {
		t.Errorf("a print with a border: ends at sample %d (kind %d), want after the border at about 14", at, kind)
	}
	// a faint band in the ground some way out (a fold, a shadow, 6 to 8 levels off): no border's end, the print ends at its picture
	band := profile(append(append(append([]float64{250, 254}, repeat(255, 32)...), 249, 247, 247, 248, 249, 253), repeat(255, 10)...)...)
	if at, kind := borderEnd(band, 1); kind != endBare || at > 2 {
		t.Errorf("a faint band in the ground: ends at sample %d (kind %d), want at the picture", at, kind)
	}
	// nothing to go by: the picture of the next print follows without ground between
	if _, kind := borderEnd(profile(repeat(90, 40)...), 1); kind != endNone {
		t.Errorf("no ground at all: kind %d", kind)
	}
	if _, kind := borderEnd(nil, 1); kind != endNone {
		t.Errorf("no profile (the sheet ends): kind %d", kind)
	}
}

// Prints that touch, or one print that fills the sheet: there is nothing to tell them apart by.
// That is said, with a picture of the sheet to read the pieces off; never one piece that is the sheet.
func TestPhotosThatTouchAreNotGuessed(t *testing.T) {
	s := newSheet(1200, 1600, 246)
	for row := 0; row < 2; row++ {
		for col := 0; col < 2; col++ {
			s.lay(testPhoto{cx: 300 + float64(col)*600, cy: 400 + float64(row)*800, w: 600, h: 800})
		}
	}
	if got := FindPieces(s.img); len(got) != 0 {
		t.Errorf("pieces on a sheet whose photos touch: %+v", got)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "album.jpg")
	if err := writePicture(file, s.img); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "teile")
	_, err := SplitSheet(file, out, "", "")
	if err == nil || !strings.Contains(err.Error(), "no separate photos") || !strings.Contains(err.Error(), "album-uebersicht.jpg") || !strings.Contains(err.Error(), "CUT=") {
		t.Errorf("error: %v", err)
	}
	if _, err := readPicture(filepath.Join(out, "album-uebersicht.jpg")); err != nil {
		t.Errorf("the picture of the sheet to read the pieces off: %v", err)
	}
	if rest, _ := filepath.Glob(filepath.Join(out, "album-[0-9]*")); len(rest) != 0 {
		t.Errorf("pieces were written although none was found: %v", rest)
	}
}

func TestAnEmptySheetHasNoPieces(t *testing.T) {
	if got := FindPieces(newSheet(1200, 900, 243).img); len(got) != 0 {
		t.Errorf("pieces on an empty sheet: %+v", got)
	}
}

func TestCutAndTurnByHand(t *testing.T) {
	pieces, err := parseCut("10,20,40,30 55,5,45,95", 2000, 1000)
	if err != nil || len(pieces) != 2 {
		t.Fatalf("%v, %v", pieces, err)
	}
	if p := pieces[0]; !near(p.CX, 600, 1e-6) || !near(p.CY, 350, 1e-6) || !near(p.HW, 400, 1e-6) || !near(p.HH, 150, 1e-6) {
		t.Errorf("piece = %+v", p)
	}
	if got := pieces[0].box(2000, 1000); got != "10.0,20.0,40.0,30.0" {
		t.Errorf("the report names the piece as CUT takes it: %s", got)
	}
	for cut, want := range map[string]string{
		"10,20,40":      "left,top,width,height",
		"10,20,x,30":    "no per cent",
		"80,20,40,30":   "beyond the sheet",
		"10,20,0,30":    "no size",
		"10,20,40,-3":   "no per cent",
		"10,20,40,30,5": "left,top,width,height",
	} {
		if _, err := parseCut(cut, 2000, 1000); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("CUT %q: %v, want an error with %q", cut, err, want)
		}
	}
	if err := applyTurns(pieces, "2:90 1:180"); err != nil || pieces[1].Turn != 1 || pieces[0].Turn != 2 {
		t.Errorf("turns %+v, %v", pieces, err)
	}
	for turn, want := range map[string]string{"3:90": "no piece 3", "1:45": "90, 180 or 270", "x": "number of the piece"} {
		if err := applyTurns(pieces, turn); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("TURN %q: %v, want an error with %q", turn, err, want)
		}
	}
	// a quarter turn clockwise: what was on the left is at the top
	s := newSheet(400, 200, 243)
	for y := 0; y < 200; y++ {
		for x := 0; x < 40; x++ {
			s.set(x, y, 20)
		}
	}
	turned := CutPiece(s.img, Piece{CX: 200, CY: 100, HW: 200, HH: 100, Turn: 1})
	if b := turned.Bounds(); b.Dx() != 200 || b.Dy() != 400 {
		t.Fatalf("turned: %v", b)
	}
	if top, _ := lumSat(turned.At(100, 10)); top > 0.2 {
		t.Errorf("the dark left edge is not at the top after the turn (brightness %.2f)", top)
	}
	if bottom, _ := lumSat(turned.At(100, 390)); bottom < 0.8 {
		t.Errorf("the bottom after the turn is not paper (brightness %.2f)", bottom)
	}
}

func TestSplitSheetWritesThePiecesAndThePictureOfTheSheet(t *testing.T) {
	s := newSheet(1600, 1100, 243)
	s.lay(testPhoto{cx: 420, cy: 550, w: 640, h: 820})
	s.lay(testPhoto{cx: 1180, cy: 550, w: 640, h: 820})
	dir := t.TempDir()
	file := filepath.Join(dir, "bogen.jpg")
	if err := writePicture(file, s.img); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "teile")
	report, err := SplitSheet(file, out, "", "2:90")
	if err != nil {
		t.Fatal(err)
	}
	if len(report) != 2 || !strings.HasPrefix(report[0], "1: bogen-1.jpg  ") || !strings.Contains(report[0], "CUT ") || !strings.Contains(report[1], "turned 90°") {
		t.Errorf("report:\n%s", strings.Join(report, "\n"))
	}
	for _, name := range []string{"bogen-1.jpg", "bogen-2.jpg", "bogen-uebersicht.jpg"} {
		img, err := readPicture(filepath.Join(out, name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		b := img.Bounds()
		switch name {
		case "bogen-1.jpg":
			if !near(float64(b.Dx()), 640, 25) || !near(float64(b.Dy()), 820, 25) {
				t.Errorf("%s is %d × %d", name, b.Dx(), b.Dy())
			}
		case "bogen-2.jpg":
			if !near(float64(b.Dx()), 820, 25) || !near(float64(b.Dy()), 640, 25) {
				t.Errorf("%s, turned, is %d × %d", name, b.Dx(), b.Dy())
			}
		default:
			if !near(float64(b.Dx())/float64(b.Dy()), 1600.0/1100, 0.01) {
				t.Errorf("the picture of the sheet is %d × %d", b.Dx(), b.Dy())
			}
		}
	}
	// the sheet itself is left as it was
	if after, _ := os.Stat(file); after == nil {
		t.Error("the sheet is gone")
	}
	// by hand: exactly the pieces named
	report, err = SplitSheet(file, out, "0,0,50,100", "")
	if err != nil || len(report) != 1 || !strings.Contains(report[0], "800 × 1100 px") {
		t.Errorf("by hand: %v, %v", report, err)
	}
	if _, err := SplitSheet(filepath.Join(dir, "leer.jpg"), out, "", ""); err == nil {
		t.Error("a missing file is no error")
	}
	empty := filepath.Join(dir, "leer.png")
	if err := writePicture(empty, newSheet(600, 400, 243).img); err != nil {
		t.Fatal(err)
	}
	if _, err := SplitSheet(empty, out, "", ""); err == nil || !strings.Contains(err.Error(), "no separate photos") || !strings.Contains(err.Error(), "CUT=") {
		t.Errorf("an empty sheet: %v", err)
	}
}
