package offscreen_test

import (
	"image"
	"testing"

	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/textfx"
	"github.com/gogpu/ui/widget"
)

// The letters stay on the same pixels however far an effect reaches.
func TestEffects_GrowDoesNotMoveLetters(t *testing.T) {
	for name, wrap := range map[string]func(*primitives.TextWidget) widget.Widget{
		"property": func(t *primitives.TextWidget) widget.Widget { t.SetRepaintBoundary(true); return t },
		"wrapper":  func(t *primitives.TextWidget) widget.Widget { return primitives.NewRepaintBoundary(t) },
	} {
		for _, scale := range []float64{1.1, 1.25, 1.5, 1.75} {
			fx := state.NewSignal[[]textfx.Effect](nil)
			w := offscreen.NewWindow(at(10, 14, box(60, 50, wrap(primitives.Text("H").FontSize(40).EffectsSignal(fx)))))
			w.Background = widget.ColorWhite
			w.Resize(200, 150, scale)
			var first *image.RGBA
			for size := range 20 {
				// Nothing but the fill can be seen.
				fx.Set([]textfx.Effect{textfx.Glow{Size: float32(size), Paint: textfx.Solid(widget.RGBA(0, 0, 0, 0))}, textfx.Fill{}})
				img, _ := w.Draw()
				if first == nil {
					first = image.NewRGBA(img.Rect)
					copy(first.Pix, img.Pix)
				} else if !near(img, first) {
					t.Errorf("%s at %v: a glow of %d moves the letter", name, scale, size)
				}
			}
			w.Close()
		}
	}
}

func near(a, b *image.RGBA) bool {
	for i := range a.Pix {
		if d := int(a.Pix[i]) - int(b.Pix[i]); d > 4 || d < -4 {
			return false
		}
	}
	return true
}
