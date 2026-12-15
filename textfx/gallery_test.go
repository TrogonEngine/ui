package textfx

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gogpu/ui/widget"
	"golang.org/x/image/font/opentype"
)

// colors returns a paint of hex colors.
func colors(kind Kind, angle float32, hex ...uint32) Paint {
	p := Paint{Kind: kind, Angle: angle}
	for _, h := range hex {
		p.Colors = append(p.Colors, widget.Hex(h))
	}
	return p
}

func solid(hex uint32) Paint { return Solid(widget.Hex(hex)) }

func (p Paint) with(change func(p *Paint)) Paint {
	change(&p)
	return p
}

type look struct {
	name, text string
	size       float32
	back       [2]uint32 // of the background, from top to bottom
	effects    []Effect
	at         time.Duration
}

// looks are strong combinations, as games and signs have them.
func looks() []look {
	return []look{
		{"neon", "NEON", 110, [2]uint32{0x0b0614, 0x1a0b2e}, []Effect{
			Glow{Size: 46, Strength: 1.1, Heat: 0.2, Paint: solid(0xff1f8f)},
			Fill{Paint: solid(0xff4fa8)},
			Glow{Size: 9, Inner: true, Strength: 0.1, Paint: solid(0xff1f8f)},
			Fill{Paint: colors(Contour, 0, 0xff6db6, 0xffd0e8, 0xffffff)},
		}, 0},
		{"tubes", "OPEN", 110, [2]uint32{0x070a12, 0x101a2b}, []Effect{
			Fill{Paint: Solid(widget.ColorTransparent)},
			Glow{Size: 34, Strength: 0.7, Paint: solid(0x19c8ff)},
			Glow{Size: 22, Strength: 0.35, Inner: true, Paint: solid(0x19c8ff)},
			Outline{Width: 5, Offset: -2.5, Soft: 0.4, Paint: solid(0x34d0ff)},
			Outline{Width: 2.4, Offset: -1.2, Soft: 0.6, Paint: solid(0xf2fdff)},
		}, 0},
		{"gold", "ROYAL", 110, [2]uint32{0x2a0d12, 0x12060a}, []Effect{
			Shadow{Y: 8, Blur: 18, Paint: Solid(widget.RGBA(0, 0, 0, 0.7))},
			Extrude{Depth: 7, Angle: 90, Shade: 0.4, Paint: colors(Linear, 0, 0x8a5410, 0x3d1f04)},
			Outline{Width: 2, Paint: solid(0x5a3206)},
			Fill{Paint: Paint{Angle: 90, Colors: []widget.Color{
				widget.Hex(0xfff6c8), widget.Hex(0xf7cf52), widget.Hex(0xc8860e), widget.Hex(0xffe98f), widget.Hex(0xd99a1c),
			}, Stops: []float32{0, 0.3, 0.52, 0.56, 1}}},
			Bevel{Depth: 5, Round: 0.6, Light: -110, Elevation: 40, Shine: 0.8, Highlight: widget.Hex(0xfffbe0), Shade: widget.Hex(0x6b3800)},
			Shine{Width: 60, Angle: 20, At: 0.32, Paint: Solid(widget.RGBA(1, 1, 0.9, 0.7))},
		}, 0},
		{"lava", "MAGMA", 110, [2]uint32{0x1b0a06, 0x060202}, []Effect{
			Glow{Size: 40, Strength: 0.8, Paint: colors(Contour, 0, 0xff7a1a, 0xff2a00, 0x8a0a00)},
			Outline{Width: 3, Paint: solid(0x1a0502)},
			Fill{Paint: colors(Linear, 90, 0xb01602, 0xff5a00, 0xffc21a)},
			Pattern{Figure: Noise, Size: 22, Amount: 0.36, Soft: 2.5, Angle: -90, Speed: 0.3, Paint: colors(Linear, 90, 0x230603, 0x4d0d04)},
			Bevel{Depth: 6, Round: 1, Light: -90, Elevation: 50, Shine: 0.4, Highlight: widget.Hex(0xffd27a)},
			Glow{Size: 8, Inner: true, Strength: 0.45, Paint: solid(0xff7a10)},
		}, 800 * time.Millisecond},
		{"ice", "FROST", 110, [2]uint32{0x0a2540, 0x1d5f8a}, []Effect{
			Glow{Size: 26, Strength: 0.5, Paint: solid(0x8fe3ff)},
			Outline{Width: 2.5, Paint: solid(0x2b7fb8)},
			Fill{Paint: colors(Linear, 90, 0xffffff, 0xbdf0ff, 0x4fb4e6, 0x2a7fc0)},
			Pattern{Figure: Noise, Size: 30, Amount: 0.45, Soft: 1, Paint: Solid(widget.RGBA(1, 1, 1, 0.35))},
			Bevel{Depth: 9, Light: -120, Elevation: 45, Shine: 0.9, Shade: widget.Hex(0x0b4f86)},
			Outline{Width: 1, Offset: -1, Paint: Solid(widget.RGBA(1, 1, 1, 0.8))},
		}, 0},
		{"chrome", "TURBO", 110, [2]uint32{0x1a1030, 0x46186b}, []Effect{
			Shadow{Y: 6, Blur: 12, Paint: Solid(widget.RGBA(0, 0, 0, 0.6))},
			Outline{Width: 2, Offset: 3, Paint: solid(0xeaf4ff)},
			Outline{Width: 3, Paint: solid(0x10162e)},
			Fill{Paint: Paint{Angle: 90, Colors: []widget.Color{
				widget.Hex(0x2c6fd1), widget.Hex(0xbfe6ff), widget.Hex(0xffffff), widget.Hex(0x1d1030), widget.Hex(0x8a4fb0), widget.Hex(0xffd9f2),
			}, Stops: []float32{0, 0.4, 0.5, 0.52, 0.75, 1}}},
			Bevel{Depth: 4, Round: 0.3, Light: -90, Elevation: 45, Shine: 0.9},
		}, 0},
		{"comic", "KAPOW!", 110, [2]uint32{0x35c4f0, 0x1583d8}, []Effect{
			Extrude{Depth: 16, Angle: 50, Spread: 5, Shade: 0.5, Paint: solid(0xc2121f)},
			Outline{Width: 5, Paint: solid(0x16121f)},
			Fill{Paint: colors(Linear, 90, 0xfff04a, 0xffa014)},
			Pattern{Figure: Dots, Size: 7, Amount: 0.35, Angle: 30, Paint: Solid(widget.RGBA(1, 0.35, 0.05, 0.55))},
			Outline{Width: 2, Offset: -2, Paint: Solid(widget.RGBA(1, 1, 1, 0.9))},
		}, 0},
		{"arcade", "PLAYER 1", 84, [2]uint32{0x10002b, 0x3c096c}, []Effect{
			Extrude{Depth: 8, Angle: 90, Spread: 3, Shade: 0.2, Paint: colors(Linear, 0, 0x2d7dff, 0x0b1f7a)},
			Outline{Width: 3, Paint: solid(0x0a0430)},
			Fill{Paint: colors(Linear, 90, 0xfff36b, 0xff8a1e, 0xff2e88)},
			Bevel{Depth: 4, Light: -90, Shine: 0.5},
			Move{Motion: Wave, Size: 8, Delay: 0.12},
		}, 300 * time.Millisecond},
		{"hologram", "HOLO-7", 100, [2]uint32{0x02121a, 0x03222b}, []Effect{
			Glow{Size: 30, Strength: 0.6, Paint: solid(0x21f3d6)},
			Fill{Paint: Paint{Colors: []widget.Color{widget.HexA(0x18d8ffb0), widget.HexA(0x3dffc890), widget.HexA(0xa07bffb0)}, Angle: 20}},
			Pattern{Figure: Stripes, Size: 4, Amount: 0.5, Soft: 0.5, Angle: 90, Paint: Solid(widget.RGBA(0, 0.1, 0.15, 0.5))},
			Outline{Width: 1.2, Offset: -1.2, Paint: solid(0xc9fff6)},
			Glitch{Size: 10, Seed: 4},
		}, 0},
		{"stone", "RUINS", 110, [2]uint32{0x6f7f52, 0x3a4a2c}, []Effect{
			Shadow{X: 3, Y: 6, Blur: 10, Paint: Solid(widget.RGBA(0, 0, 0, 0.55))},
			Extrude{Depth: 8, Angle: 70, Shade: 0.5, Paint: solid(0x5d564c)},
			Fill{Paint: colors(Linear, 90, 0xb9b1a2, 0x8b8374)},
			Pattern{Figure: Noise, Size: 9, Amount: 0.45, Soft: 1.5, Paint: Solid(widget.RGBA(0.25, 0.22, 0.18, 0.35))},
			Pattern{Figure: Noise, Size: 46, Amount: 0.3, Soft: 3, Paint: Solid(widget.RGBA(0.35, 0.45, 0.2, 0.5))},
			Bevel{Depth: 6, Round: 0.5, Light: -120, Elevation: 40, Shine: 0.1},
		}, 0},
		{"toxic", "TOXIC", 110, [2]uint32{0x0c120a, 0x1c2a10}, []Effect{
			Glow{Size: 34, Strength: 0.8, Paint: solid(0x7dff1a)},
			Outline{Width: 4, Paint: solid(0x0d1f05)},
			Fill{Paint: colors(Contour, 0, 0x1f8a0c, 0x9dff2e, 0xf4ffc0)},
			Pattern{Figure: Dots, Size: 16, Amount: 0.2, Angle: 25, Soft: 1, Paint: Solid(widget.RGBA(0.05, 0.3, 0.02, 0.5))},
			Bevel{Depth: 8, Round: 1, Light: -110, Elevation: 55, Shine: 1, Shade: widget.Hex(0x0a3a05)},
		}, 0},
		{"glitch", "SYSTEM_ERR", 80, [2]uint32{0x0a0a0c, 0x15151a}, []Effect{
			Fill{Paint: solid(0xf4f4f6)},
			Shadow{Y: 6, Blur: 0, Paint: Solid(widget.RGBA(0.5, 0.5, 0.6, 0.35))},
			Glitch{Size: 22, Seed: 9},
		}, 0},
		{"sunset", "SUNSET", 110, [2]uint32{0x1b0b3b, 0x7a1f5c}, []Effect{
			Glow{Size: 50, Strength: 0.55, Paint: solid(0xff5e62)},
			Outline{Width: 10, Paint: colors(Contour, 0, 0xffd36b, 0xff6b6b, 0x8f2d8c, 0x2b1055)},
			Fill{Paint: colors(Linear, 90, 0xfff3c4, 0xffb347, 0xff5e62)},
			Outline{Width: 1, Offset: -1, Paint: Solid(widget.RGBA(1, 1, 1, 0.7))},
			Reflection{Height: 0.5, Gap: 10, Opacity: 0.5},
		}, 0},
		{"burning", "EMBERS", 110, [2]uint32{0x140a08, 0x2a120a}, []Effect{
			Shadow{Y: 4, Blur: 14, Paint: Solid(widget.RGBA(0, 0, 0, 0.8))},
			Fill{Paint: colors(Linear, 90, 0xf2e6d0, 0xb89b74)},
			Bevel{Depth: 4, Round: 0.5, Light: -120, Shine: 0.3},
			Dissolve{Amount: 0.32, Size: 34, Edge: 5, Paint: colors(Contour, 0, 0xfff3b0, 0xff8a1a, 0xd11f00)},
		}, 0},
		{"candy", "Sugar", 120, [2]uint32{0xffe3ee, 0xffc2d9}, []Effect{
			Shadow{Y: 6, Blur: 10, Paint: Solid(widget.RGBA(0.7, 0.1, 0.35, 0.45))},
			Outline{Width: 5, Paint: solid(0xffffff)},
			Fill{Paint: solid(0xff5c9a)},
			Pattern{Figure: Stripes, Size: 16, Angle: 30, Paint: solid(0xffffff)},
			Bevel{Depth: 9, Round: 1, Light: -100, Elevation: 55, Shine: 0.9, Shade: widget.Hex(0xb0124f)},
		}, 0},
		{"rainbow", "PRISM", 110, [2]uint32{0x101018, 0x1c1c28}, []Effect{
			Glow{Size: 36, Strength: 0.8, Paint: colors(Linear, 0, 0xff3b5c, 0xffc83d, 0x3dff8f, 0x3db8ff, 0xb44dff)},
			Fill{Paint: colors(Linear, 0, 0xff3b5c, 0xffc83d, 0x3dff8f, 0x3db8ff, 0xb44dff)},
			Shadow{Inner: true, Y: 3, Blur: 5, Paint: Solid(widget.RGBA(0, 0, 0, 0.5))},
			Outline{Width: 1.5, Offset: -1.5, Paint: Solid(widget.RGBA(1, 1, 1, 0.75))},
		}, 0},
	}
}

func singles() []look {
	back := [2]uint32{0x2a3040, 0x2a3040}
	one := func(name string, e ...Effect) look {
		return look{name: name, text: "Sage Rx", size: 56, back: back, effects: e, at: 350 * time.Millisecond}
	}
	white := solid(0xf5f5f5)
	fill := Fill{Paint: solid(0x3fa7ff)}
	return []look{
		one("plain", Fill{}),
		one("linear", Fill{Paint: colors(Linear, 90, 0xffe259, 0xff5e62)}),
		one("radial", Fill{Paint: colors(Radial, 0, 0xffffff, 0x3fa7ff, 0x7a1fff)}),
		one("sweep", Fill{Paint: colors(Sweep, 0, 0xff3b5c, 0xffc83d, 0x3dff8f, 0x3db8ff, 0xff3b5c)}),
		one("contour", Fill{Paint: colors(Contour, 0, 0xff2a00, 0xffd000, 0xffffff)}),
		one("per letter", Fill{Paint: colors(Linear, 45, 0x00e5ff, 0xff00c8).with(func(p *Paint) { p.PerLetter = true })}),
		one("outline", Outline{Width: 3, Paint: solid(0xff7a1a)}),
		one("outlines", Outline{Width: 2, Offset: 4, Paint: solid(0x22d3ee)}, Outline{Width: 2, Paint: solid(0xff7a1a)}),
		one("outline gap", Outline{Width: 1, Offset: 3, Paint: white}, fill),
		one("outline soft", Outline{Width: 3, Offset: 1, Soft: 2, Paint: solid(0xff7a1a)}),
		one("outline inside", fill, Outline{Width: 1.5, Offset: -3, Paint: white}),
		one("hollow", Fill{Paint: Solid(widget.ColorTransparent)}, Outline{Width: 1.5, Paint: white}),
		one("outline contour", Outline{Width: 9, Paint: colors(Contour, 0, 0xffd36b, 0xff2f6b, 0x3b0a6b)}),
		one("shadow", Shadow{X: 4, Y: 5, Blur: 6, Paint: solid(0x000000)}),
		one("shadow hard", Shadow{X: 3, Y: 3, Paint: solid(0x000000)}),
		one("shadow spread", Shadow{Spread: 5, Blur: 8, Paint: solid(0x000000)}),
		one("shadow inner", Shadow{X: 2, Y: 3, Blur: 5, Inner: true, Paint: solid(0x000000)}),
		one("glow", Glow{Size: 24, Paint: solid(0x19c8ff)}),
		one("glow strong", Glow{Size: 24, Strength: 3, Heat: 1, Paint: solid(0xff3010)}),
		one("glow inner", Fill{Paint: solid(0x202840)}, Glow{Size: 12, Inner: true, Paint: solid(0x19c8ff)}),
		one("bevel", fill, Bevel{Depth: 4, Light: -120}),
		one("bevel round", fill, Bevel{Depth: 8, Round: 1, Light: -120, Shine: 0.8}),
		one("bevel chisel", Fill{Paint: solid(0xb0b0b8)}, Bevel{Depth: 20, Light: -120}),
		one("bevel sunken", fill, Bevel{Depth: 3, Light: -120, Sunken: true}),
		one("extrude", Extrude{Depth: 10, Angle: 35, Shade: 0.7, Paint: solid(0xff7a1a)}),
		one("extrude fade", Extrude{Depth: 26, Angle: 120, Paint: Paint{Colors: []widget.Color{widget.Hex(0xff7a1a), widget.Hex(0xff7a1a).WithAlpha(0)}}}),
		one("stripes", fill, Pattern{Figure: Stripes, Angle: 45, Paint: white}),
		one("dots", fill, Pattern{Figure: Dots, Size: 6, Paint: white}),
		one("checks", fill, Pattern{Figure: Checks, Size: 5, Paint: white}),
		one("clouds", fill, Pattern{Figure: Noise, Size: 12, Paint: white}),
		one("shine", fill, Shine{Width: 60, Angle: 25, At: 0.5, Paint: white}),
		one("wave", fill, Move{Motion: Wave, Size: 8}),
		one("shake", fill, Move{Motion: Shake, Size: 4}),
		one("swing", fill, Outline{Width: 2, Paint: white}, Move{Motion: Swing, Size: 20}),
		one("bounce", fill, Move{Motion: Bounce, Size: 16}),
		one("breathe", fill, Move{Motion: Breathe, Size: 20}),
		one("fade", fill, Outline{Width: 2, Paint: white}, Reveal{Entrance: Fade, Amount: 0.6, Overlap: 4}),
		one("rise", fill, Reveal{Entrance: Rise, Amount: 0.6, Overlap: 4}),
		one("drop", fill, Reveal{Entrance: Drop, Amount: 0.6, Overlap: 4}),
		one("zoom", fill, Reveal{Entrance: Zoom, Amount: 0.6, Overlap: 4}),
		one("type", fill, Reveal{Entrance: Type, Amount: 0.6}),
		one("focus", fill, Outline{Width: 2, Paint: white}, Reveal{Entrance: Focus, Amount: 0.6, Overlap: 4}),
		one("dissolve", fill, Dissolve{Amount: 0.4, Edge: 2, Paint: colors(Contour, 0, 0xffffff, 0xff7a1a)}),
		one("glitch", Glitch{Size: 10, Seed: 3}),
		one("reflection", fill, Reflection{}),
		one("func", Func{Reach: 14, Color: func(p Pixel) widget.Color {
			ring := 0.5 + 0.5*float32(math.Sin(float64(p.Distance*1.5)))
			if p.Distance > 0 {
				ring = 0
			}
			return widget.RGBA(0.5+0.5*p.EdgeX, 0.5+0.5*p.EdgeY, 1, ring*(1+p.Distance/14))
		}}),
	}
}

// show paints a look on its background, with room around it.
func (l look) show(t testing.TB, scale float32) *image.RGBA {
	t.Helper()
	return l.showWith(t, boldFont(), scale)
}

func (l look) showWith(t testing.TB, f *opentype.Font, scale float32) *image.RGBA {
	t.Helper()
	text := textWith(t, f, l.text, l.size, scale)
	var r Renderer
	img, at := r.Draw(text, l.effects, l.at)
	room := int(l.size / 2 * scale)
	w, h := int(text.Size.Width*scale)+2*room, int(text.Size.Height*scale)+2*room*2/3
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	top, bottom := widget.Hex(l.back[0]), widget.Hex(l.back[1])
	for y := range h {
		r, g, b, _ := top.Lerp(bottom, float32(y)/float32(h)).RGBA8()
		draw.Draw(out, image.Rect(0, y, w, y+1), image.NewUniform(color.RGBA{r, g, b, 255}), image.Point{}, draw.Src)
	}
	if img != nil {
		draw.Draw(out, img.Rect.Add(at).Add(image.Pt(room, room*2/3)), img, image.Point{}, draw.Over)
	}
	return out
}

// TestGallery writes pictures of all effects to the folder in TEXTFX_GALLERY.
// TEXTFX_FONT may name another font.
func TestGallery(t *testing.T) {
	dir := os.Getenv("TEXTFX_GALLERY")
	if dir == "" {
		t.Skip("TEXTFX_GALLERY names no folder")
	}
	f := boldFont()
	if path := os.Getenv("TEXTFX_FONT"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if f, err = opentype.Parse(data); err != nil {
			t.Fatal(err)
		}
	}
	for _, scale := range []float32{1, 2} {
		var one, all []*image.RGBA
		for _, l := range singles() {
			one = append(one, l.showWith(t, f, scale))
		}
		for _, l := range looks() {
			img := l.showWith(t, f, scale)
			all = append(all, img)
			save(t, filepath.Join(dir, fmt.Sprintf("look-%s@%gx.png", l.name, scale)), img)
		}
		save(t, filepath.Join(dir, fmt.Sprintf("singles@%gx.png", scale)), sheet(one, 6))
		save(t, filepath.Join(dir, fmt.Sprintf("looks@%gx.png", scale)), sheet(all, 4))
	}
}

// sheet puts pictures next to each other.
func sheet(all []*image.RGBA, columns int) *image.RGBA {
	var w, h int
	for _, m := range all {
		w, h = max(w, m.Rect.Dx()), max(h, m.Rect.Dy())
	}
	out := image.NewRGBA(image.Rect(0, 0, w*columns, h*((len(all)+columns-1)/columns)))
	draw.Draw(out, out.Rect, image.NewUniform(color.Gray{0x50}), image.Point{}, draw.Src)
	for i, m := range all {
		draw.Draw(out, m.Rect.Add(image.Pt(i%columns*w, i/columns*h)), m, image.Point{}, draw.Src)
	}
	return out
}

func save(t testing.TB, path string, img image.Image) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
