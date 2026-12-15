package textfx

import (
	"image"
	"image/draw"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/internal/render/fonts"
	"github.com/gogpu/ui/widget"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var boldFont = sync.OnceValue(func() *opentype.Font {
	f, err := opentype.Parse(fonts.InterBold)
	if err != nil {
		panic(err)
	}
	return f
})

// fine is how much larger than needed the letters are drawn, because the curves
// of the font package are a little rough.
const fine = 4

// textOf returns the letters of s, which may have lines.
func textOf(t testing.TB, s string, points, scale float32) *Text {
	t.Helper()
	return textWith(t, boldFont(), s, points, scale)
}

func textWith(t testing.TB, f *opentype.Font, s string, points, scale float32) *Text {
	t.Helper()
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(points * scale * fine), DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		t.Fatal(err)
	}
	m := face.Metrics()
	high := m.Ascent + m.Descent
	text := &Text{Scale: scale, Color: widget.ColorWhite}
	var wide fixed.Int26_6
	for n, line := range strings.Split(s, "\n") {
		dot := fixed.Point26_6{Y: m.Ascent + high*fixed.Int26_6(n)}
		last := rune(-1)
		for _, c := range line {
			if last >= 0 {
				dot.X += face.Kern(last, c)
			}
			last = c
			r, mask, at, advance, _ := face.Glyph(dot, c)
			large := image.NewAlpha(r)
			if mask != nil {
				draw.Draw(large, r, mask, at, draw.Src)
			}
			l := Letter{Line: n, Mask: shrink(large), Baseline: geometry.Pt(float32(dot.X+advance/2)/64/fine, float32(dot.Y)/64/fine)}
			text.Letters = append(text.Letters, l)
			dot.X += advance
		}
		wide = max(wide, dot.X)
		text.Size = geometry.Sz(float32(wide)/64/fine/scale, float32(dot.Y+m.Descent)/64/fine/scale)
	}
	return text
}

// shrink returns m at a size that is fine times smaller.
func shrink(m *image.Alpha) *image.Alpha {
	down := func(v int) int { return int(math.Floor(float64(v) / fine)) }
	up := func(v int) int { return int(math.Ceil(float64(v) / fine)) }
	out := image.NewAlpha(image.Rect(down(m.Rect.Min.X), down(m.Rect.Min.Y), up(m.Rect.Max.X), up(m.Rect.Max.Y)))
	for y := out.Rect.Min.Y; y < out.Rect.Max.Y; y++ {
		for x := out.Rect.Min.X; x < out.Rect.Max.X; x++ {
			sum := 0
			for i := range fine * fine {
				sum += int(m.AlphaAt(x*fine+i%fine, y*fine+i/fine).A)
			}
			out.Pix[out.PixOffset(x, y)] = uint8((sum + fine*fine/2) / (fine * fine))
		}
	}
	return out
}
