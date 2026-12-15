package offscreen_test

import (
	"image"
	"testing"
	"time"

	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/textfx"
	"github.com/gogpu/ui/widget"
)

// An animation out of view lets the window rest, and goes on in view.
func TestEffects_AnimationOutOfView(t *testing.T) {
	for _, boundary := range []string{"none", "text", "wrapper"} {
		t.Run(boundary, func(t *testing.T) {
			f := fake(t)
			y := state.NewSignal[float32](0)
			text := primitives.Text("Hi").Effects(textfx.Shine{Every: time.Second})
			var kept widget.Widget = text
			switch boundary {
			case "text":
				text.SetRepaintBoundary(true)
			case "wrapper":
				kept = primitives.NewRepaintBoundary(text)
			}
			content := primitives.VBox(box(60, 20, kept), box(60, 400, primitives.Text(" ")))
			w := offscreen.NewWindow(box(100, 120, scrollview.New(content, scrollview.ScrollYSignal(y))))
			defer w.Close()
			w.Resize(200, 150, 1)
			for _, s := range []float32{0, 100, 0} {
				y.Set(s)
				w.RequestRedraw()
				w.Draw()
				calls := f.calls
				w.RequestRedraw()
				w.Draw()
				if moves := w.Window().NeedsAnimationFrame(); moves != (s == 0) || f.calls != calls && s != 0 {
					t.Errorf("scrolled by %v: asks for a frame %v, painted %d times", s, moves, f.calls-calls)
				}
			}
		})
	}
}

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
