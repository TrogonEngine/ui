package style_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/trogonengine/ui/style"
)

func TestResolve(t *testing.T) {
	base := style.Style{Radius: 4, Padding: image.Pt(8, 5), Shadow: style.Shadow{Blur: 4, Offset: image.Pt(0, -2)}}
	zero, rounded, flat := 0, 8, style.Shadow{}
	rules := []style.Rule{{When: style.Hovered, Radius: &rounded}, {When: style.Hovered | style.Focused, Radius: &zero, Shadow: &flat, Padding: &image.Point{}}}
	if base.Resolve(style.Focused, rules...) != base || base.Resolve(style.Disabled|style.Hovered, rules...) != base {
		t.Fatal("rule matched unrelated state")
	}
	if base.Resolve(style.Hovered, rules...).Radius != 8 || base.Resolve(style.Focused|style.Hovered, rules...) != (style.Style{}) {
		t.Fatal("cascade or explicit zero failed")
	}
	got := base.Scale(1.5)
	if got.Radius != 6 || got.Padding != image.Pt(12, 8) || got.Shadow.Offset.Y != -3 || base.Radius != 4 {
		t.Fatalf("scaled=%+v original=%+v", got, base)
	}
	for _, scale := range []float64{math.NaN(), math.Inf(1), -1, 0} {
		if base.Scale(scale) != (style.Style{}) {
			t.Fatal("invalid scale accepted")
		}
	}
}

func TestCoverage(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 30, 30))
	box := image.Rect(5, 5, 25, 25)
	s := style.Style{Radius: 5, Border: style.Stroke{Width: 2, Color: style.RGB(0x00ff00)}, Fill: style.Brush{Top: style.RGB(0xff0000), Bottom: style.RGB(0x0000ff)}}
	if err := style.Draw(dst, box, dst.Rect, s, nil); err != nil {
		t.Fatal(err)
	}
	if dst.RGBAAt(5, 5).A != 0 || dst.RGBAAt(15, 5).G != 255 || dst.RGBAAt(15, 8).R <= dst.RGBAAt(15, 8).B || dst.RGBAAt(15, 21).R >= dst.RGBAAt(15, 21).B {
		t.Fatal("corner, stroke or gradient")
	}
	for y := 7; y <= 22; y++ {
		for x := 7; x <= 22; x++ {
			if dst.RGBAAt(x, y).A != 255 {
				t.Fatalf("seam at %d,%d", x, y)
			}
		}
	}
	s.Shadow = style.Shadow{Color: color.NRGBA{A: 160}, Offset: image.Pt(0, 2), Blur: 2}
	if err := style.Draw(dst, box, image.Rect(0, 0, 30, 28), s, nil); err != nil {
		t.Fatal(err)
	}
	if dst.RGBAAt(15, 26).A <= dst.RGBAAt(15, 27).A || dst.RGBAAt(15, 27).A == 0 || dst.RGBAAt(15, 28).A != 0 {
		t.Fatal("shadow falloff or clipping")
	}
}

func TestMaterialSampling(t *testing.T) {
	// Non-zero image origins and clipped, non-zero destination bounds.
	src := image.NewNRGBA(image.Rect(5, 5, 7, 6))
	src.SetNRGBA(5, 5, style.RGB(0xff0000))
	src.SetNRGBA(6, 5, style.RGB(0x008000))
	b := image.Rect(10, 20, 18, 22)
	dst := image.NewRGBA(b)
	s := style.Style{Fill: style.Solid(style.RGB(0xffffff))}
	s.Fill.Material = "stripe"
	for _, bad := range []style.Materials{nil, {"stripe": {}}, {"stripe": {Texture: image.NewRGBA(image.Rectangle{})}}} {
		if style.Draw(dst, b, b, s, bad) == nil || dst.RGBAAt(14, 20).A != 0 {
			t.Fatal("invalid resource painted")
		}
	}
	calls := 0
	mat := style.Material{Texture: src, Shade: func(sample style.Sample) color.NRGBA {
		calls++
		if sample.U <= .5 || sample.V <= 0 || sample.V >= 1 {
			t.Fatal("cropping rescaled texture")
		}
		c := sample.Color
		c.A = 128
		return c
	}}
	if err := style.Draw(dst, b, image.Rect(14, 20, 18, 22), s, style.Materials{"stripe": mat}); err != nil {
		t.Fatal(err)
	}
	if calls != 8 || dst.RGBAAt(14, 20) != (color.RGBA{G: 64, A: 128}) || dst.RGBAAt(13, 20).A != 0 {
		t.Fatal("wrong material, alpha or clip")
	}
}

func TestCompositing(t *testing.T) {
	b := image.Rect(0, 0, 12, 8)
	dst := image.NewRGBA(b)
	if style.Draw(nil, b, b, style.Style{}, nil) == nil {
		t.Fatal("nil target")
	}
	if err := style.Draw(dst, b, b, style.Style{Fill: style.Solid(style.RGB(0xffffff))}, nil); err != nil {
		t.Fatal(err)
	}
	if err := style.Draw(dst, b, b, style.Style{Radius: 1, Fill: style.Solid(color.NRGBA{A: 128})}, nil); err != nil {
		t.Fatal(err)
	}
	if dst.RGBAAt(4, 4) != (color.RGBA{127, 127, 127, 255}) {
		t.Fatal("incorrect source over")
	}
}
