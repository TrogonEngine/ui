package style

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
)

// Sample carries UV at the pixel center in the original, unclipped bounds
// and the tinted texture sample, in straight-alpha sRGB.
type Sample struct {
	U, V  float64
	Color color.NRGBA
}

// Material stretches an optional texture over the box, multiplies it by
// the brush, then optionally runs a host-supplied CPU fragment shader.
// Time and other uniforms can be captured by the function per frame.
type Material struct {
	Texture image.Image
	Shade   func(Sample) color.NRGBA
}

// Materials maps authored names to trusted host resources. Documents never
// supply executable code. The map and its textures are read-only while drawing.
type Materials map[string]Material

// Draw composites the shadow, fill and border over dst. Clip limits writes,
// not alignment. The host draws text separately with its shaping engine.
// A missing material fails before this box writes any pixels.
func Draw(dst *image.RGBA, bounds, clip image.Rectangle, s Style, materials Materials) error {
	if dst == nil {
		return fmt.Errorf("style: nil target")
	}
	if bounds.Empty() {
		return nil
	}
	clip = clip.Intersect(dst.Bounds())
	if clip.Empty() {
		return nil
	}
	var mat Material
	if name := s.Fill.Material; name != "" {
		var ok bool
		mat, ok = materials[name]
		if !ok || (mat.Texture == nil && mat.Shade == nil) || (mat.Texture != nil && mat.Texture.Bounds().Empty()) {
			return fmt.Errorf("style: unavailable material %q", name)
		}
	}
	r := min(max(0, s.Radius), bounds.Dx()/2, bounds.Dy()/2)
	if s.Shadow.Color.A != 0 {
		shadow(dst, bounds, clip, r, s.Shadow)
	}
	area := bounds.Intersect(clip)
	if area.Empty() {
		return nil
	}
	w := max(0, s.Border.Width)
	if w == 0 && s.Fill.Material == "" && s.Fill.Top.A == 0 && s.Fill.Bottom.A == 0 {
		return nil
	}
	if w == 0 && r == 0 && s.Fill.Material == "" && s.Fill.Top == s.Fill.Bottom {
		draw.Draw(dst, area, image.NewUniform(s.Fill.Top), image.Point{}, draw.Over)
		return nil
	}
	inner := bounds.Inset(w)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		v := (float64(y-bounds.Min.Y) + 0.5) / float64(bounds.Dy())
		row := lerp(s.Fill.Top, s.Fill.Bottom, v)
		for x := area.Min.X; x < area.Max.X; x++ {
			outer := coverage(x, y, bounds, r)
			if outer <= 0 {
				continue
			}
			fill := outer
			if w > 0 {
				fill = min(outer, coverage(x, y, inner, max(0, r-w)))
			}
			col := row
			if s.Fill.Material != "" && fill > 0 {
				u := (float64(x-bounds.Min.X) + 0.5) / float64(bounds.Dx())
				col = mat.sample(u, v, row)
			}
			composite(dst, x, y, col, fill, s.Border.Color, outer-fill)
		}
	}
	return nil
}

func (m Material) sample(u, v float64, c color.NRGBA) color.NRGBA {
	if m.Texture != nil {
		b := m.Texture.Bounds()
		x := b.Min.X + min(b.Dx()-1, int(u*float64(b.Dx())))
		y := b.Min.Y + min(b.Dy()-1, int(v*float64(b.Dy())))
		tex := color.NRGBAModel.Convert(m.Texture.At(x, y)).(color.NRGBA)
		mul := func(a, b uint8) uint8 { return uint8((uint32(a)*uint32(b) + 127) / 255) }
		c = color.NRGBA{mul(c.R, tex.R), mul(c.G, tex.G), mul(c.B, tex.B), mul(c.A, tex.A)}
	}
	if m.Shade != nil {
		return m.Shade(Sample{u, v, c})
	}
	return c
}

func lerp(a, b color.NRGBA, t float64) color.NRGBA {
	if a == b {
		return a
	}
	f := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t + 0.5) }
	return color.NRGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), f(a.A, b.A)}
}

// distance returns the signed distance from a pixel center to a rounded box.
func distance(x, y int, b image.Rectangle, r int) float64 {
	dx := float64(max(b.Min.X-x, x-b.Max.X+1)+r) - 0.5
	dy := float64(max(b.Min.Y-y, y-b.Max.Y+1)+r) - 0.5
	if dx <= 0 || dy <= 0 {
		return max(dx, dy) - float64(r)
	}
	return math.Sqrt(dx*dx+dy*dy) - float64(r)
}

func coverage(x, y int, b image.Rectangle, r int) float64 {
	if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y {
		return 0
	}
	if r == 0 {
		return 1
	}
	return max(0, min(1, 0.5-distance(x, y, b, r)))
}

func shadow(dst *image.RGBA, b, clip image.Rectangle, r int, s Shadow) {
	b = b.Add(s.Offset)
	blur := max(0, s.Blur)
	area := b.Inset(-blur).Intersect(clip)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			t := max(0, min(1, (float64(blur)+0.5-distance(x, y, b, r))/(1+float64(blur))))
			composite(dst, x, y, s.Color, t*t*t, color.NRGBA{}, 0)
		}
	}
}

// Combine disjoint border and fill coverage before source-over blending.
// Different colors at the inner edge must not introduce a translucent seam.
func composite(dst *image.RGBA, x, y int, a color.NRGBA, ca float64, b color.NRGBA, cb float64) {
	if ca == 1 && a.A == 255 {
		dst.SetRGBA(x, y, color.RGBA{a.R, a.G, a.B, 255})
		return
	}
	if cb == 1 && b.A == 255 {
		dst.SetRGBA(x, y, color.RGBA{b.R, b.G, b.B, 255})
		return
	}
	wa, wb := ca*float64(a.A)/255, cb*float64(b.A)/255
	if wa+wb == 0 {
		return
	}
	keep := 1 - wa - wb
	d := dst.RGBAAt(x, y)
	mix := func(p, q, old uint8) uint8 { return uint8(float64(p)*wa + float64(q)*wb + float64(old)*keep + 0.5) }
	dst.SetRGBA(x, y, color.RGBA{mix(a.R, b.R, d.R), mix(a.G, b.G, d.G), mix(a.B, b.B, d.B), mix(255, 255, d.A)})
}
