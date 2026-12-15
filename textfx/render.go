package textfx

import (
	"image"
	"image/color"
	"image/draw"
	"time"

	"github.com/gogpu/ui/geometry"
)

// Animated reports whether effects look different as time goes by.
func Animated(effects []Effect) bool { return false }

// Reach returns how far effects paint outside a text of the given size, in
// points: left, top, right and bottom. It does not depend on the time.
func Reach(effects []Effect, size geometry.Size) geometry.Insets { return geometry.Insets{} }

// Renderer paints effects on a text. It keeps what it has worked out about
// the letters, so that an animation only pays for the paint. The zero value
// is ready to use, by one goroutine at a time.
type Renderer struct{}

// Draw returns a picture with premultiplied alpha, and where its top left
// corner stands, in pixels from that of the text. now is the time since the
// text first showed. The picture is never changed afterwards. It is nil if
// there is nothing to paint.
func (r *Renderer) Draw(t *Text, effects []Effect, now time.Duration) (*image.RGBA, image.Point) {
	// TODO: the engine. This fills the letters.
	var all image.Rectangle
	for _, l := range t.Letters {
		all = all.Union(l.Mask.Rect)
	}
	if all.Empty() {
		return nil, image.Point{}
	}
	img := image.NewRGBA(image.Rectangle{Max: all.Size()})
	cr, cg, cb, ca := t.Color.RGBA8()
	src := image.NewUniform(color.NRGBA{cr, cg, cb, ca})
	for _, l := range t.Letters {
		draw.DrawMask(img, l.Mask.Rect.Sub(all.Min), src, image.Point{}, l.Mask, l.Mask.Rect.Min, draw.Over)
	}
	return img, all.Min
}
