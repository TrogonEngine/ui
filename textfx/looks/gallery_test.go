package looks

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/textfx"
	"github.com/trogonengine/ui/textfx/internal/glyphs"
	"github.com/trogonengine/ui/widget"
)

// textOf returns the letters of s, with the masks that the antialiasing needs.
func textOf(t testing.TB, s string, points, scale float32, smooth textfx.Antialias) *textfx.Text {
	t.Helper()
	fine := scale
	if smooth == textfx.High {
		fine *= 2
	}
	all, size, err := glyphs.Of(glyphs.Bold(), s, float64(points*fine))
	if err != nil {
		t.Fatal(err)
	}
	text := &textfx.Text{Scale: scale, Color: widget.ColorWhite, Antialias: smooth, Size: geometry.Sz(size.Width/fine, size.Height/fine)}
	for _, g := range all {
		text.Letters = append(text.Letters, textfx.Letter{Mask: g.Mask, Baseline: g.Baseline, Line: g.Line})
	}
	return text
}

// sample is a word that shows a look, and what stands behind it.
type sample struct {
	word      string
	top, down uint32
	at        time.Duration
}

var samples = map[string]sample{
	"Arcade":   {"PLAYER 1", 0x10002b, 0x3c096c, 300 * time.Millisecond},
	"Broken":   {"SYSTEM", 0x0a0a0c, 0x15151a, 1200 * time.Millisecond},
	"Burning":  {"EMBERS", 0x140a08, 0x2a120a, 0},
	"Candy":    {"Sugar", 0xffe3ee, 0xffc2d9, 0},
	"Chrome":   {"TURBO", 0x1a1030, 0x46186b, 0},
	"Comic":    {"KAPOW!", 0x35c4f0, 0x1583d8, 0},
	"Engraved": {"Pressed", 0x9aa3ad, 0x7f8994, 0},
	"Glass":    {"Clear", 0x1f6f8b, 0x7a3b8f, 0},
	"Gold":     {"ROYAL", 0x2a0d12, 0x12060a, 0},
	"Hologram": {"HOLO-7", 0x02121a, 0x03222b, 400 * time.Millisecond},
	"Ice":      {"FROST", 0x0a2540, 0x1d5f8a, 0},
	"Lava":     {"MAGMA", 0x1b0a06, 0x060202, 800 * time.Millisecond},
	"Lifted":   {"Chapter", 0x3d6b8e, 0x2b4d6b, 0},
	"Neon":     {"NEON", 0x0b0614, 0x1a0b2e, 0},
	"Outlined": {"Harbor", 0x7fb069, 0xd9c27a, 0},
	"Rainbow":  {"PRISM", 0x101018, 0x1c1c28, 0},
	"Silver":   {"KNIGHT", 0x1d2533, 0x0d1119, 0},
	"Stone":    {"RUINS", 0x6f7f52, 0x3a4a2c, 0},
	"Sunset":   {"SUNSET", 0x1b0b3b, 0x7a1f5c, 0},
	"Toxic":    {"TOXIC", 0x0c120a, 0x1c2a10, 0},
	"Tubes":    {"OPEN", 0x070a12, 0x101a2b, 0},
}

// TestGallery writes pictures of the looks to the folder in TEXTFX_GALLERY.
// TEXTFX_BACK is a color to show them on, as ffffff, or "busy".
func TestGallery(t *testing.T) {
	dir := os.Getenv("TEXTFX_GALLERY")
	if dir == "" {
		t.Skip("TEXTFX_GALLERY names no folder")
	}
	kinds := []textfx.Antialias{textfx.Off, textfx.Normal, textfx.High}
	for _, scale := range []float32{1, 2} {
		looks := All()
		all, small := make([]*image.RGBA, 0, len(looks)), make([]*image.RGBA, 0, len(looks))
		for _, l := range looks {
			img := show(t, l, 100, scale, textfx.Normal)
			all = append(all, img)
			save(t, filepath.Join(dir, fmt.Sprintf("look-%s@%gx.png", strings.ToLower(l.Name), scale)), img)
			small = append(small, enlarge(show(t, l, 32, scale, textfx.Normal), 2))
		}
		save(t, filepath.Join(dir, fmt.Sprintf("looks@%gx.png", scale)), sheet(all, 4))
		save(t, filepath.Join(dir, fmt.Sprintf("small@%gx.png", scale)), sheet(small, 5))
	}
	var smooth []*image.RGBA
	for _, l := range All() {
		if slices.Contains([]string{"Arcade", "Chrome", "Comic", "Gold", "Ice", "Outlined", "Broken"}, l.Name) {
			for _, k := range kinds {
				smooth = append(smooth, enlarge(show(t, l, 48, 1, k), 3))
			}
		}
	}
	save(t, filepath.Join(dir, "antialias@1x.png"), sheet(smooth, len(kinds)))
}

// enlarge shows every pixel as a square.
func enlarge(m *image.RGBA, by int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, m.Rect.Dx()*by, m.Rect.Dy()*by))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			out.SetRGBA(x, y, m.RGBAAt(x/by, y/by))
		}
	}
	return out
}

// show paints a sample of a look with room around it.
func show(t testing.TB, l Look, size, scale float32, smooth textfx.Antialias) *image.RGBA {
	t.Helper()
	s := samples[l.Name]
	text := textOf(t, s.word, size, scale, smooth)
	var r textfx.Renderer
	img, at := r.Draw(text, l.Effects(size), s.at)
	room := image.Pt(int(size*scale/2.5), int(size*scale/4))
	out := background(s, image.Rect(0, 0, int(text.Size.Width*scale)+2*room.X, int(text.Size.Height*scale)+2*room.Y))
	if img != nil {
		draw.Draw(out, img.Rect.Add(at).Add(room), img, image.Point{}, draw.Over)
	}
	return out
}

func background(s sample, r image.Rectangle) *image.RGBA {
	out := image.NewRGBA(r)
	top, bottom := widget.Hex(s.top), widget.Hex(s.down)
	back := os.Getenv("TEXTFX_BACK")
	if hex, err := strconv.ParseUint(back, 16, 32); err == nil {
		top, bottom = widget.Hex(uint32(hex)), widget.Hex(uint32(hex))
	}
	for y := range r.Dy() {
		for x := range r.Dx() {
			c := top.Lerp(bottom, float32(y)/float32(r.Dy()))
			if back == "busy" {
				u, v := float64(x), float64(y)
				c = widget.RGBA(wave(u/31+v/17), wave(u/13-v/23), wave(u/47+v/9), 1)
			}
			red, green, blue, _ := c.RGBA8()
			out.SetRGBA(x, y, color.RGBA{red, green, blue, 255})
		}
	}
	return out
}

func wave(v float64) float32 { return float32(0.5 + 0.4*math.Sin(v)) }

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
