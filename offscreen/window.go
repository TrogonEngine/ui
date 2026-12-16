package offscreen

import (
	"image"
	"image/draw"
	"math"
	"sync/atomic"

	gg "github.com/trogonengine/canvas"
	"github.com/trogonengine/ui/app"
	"github.com/trogonengine/ui/render"
	"github.com/trogonengine/ui/widget"
)

// Window is a window that draws into an image, for programs that show
// widgets inside something of their own, such as a game or an editor. It
// works like any other window: give it input with its HandleEvent, in the
// widgets' points, and call [Window.Draw] for every frame.
//
// SetScale makes the widgets larger in the same picture, as in any window, so
// that a program can show how its interface looks at another scale. Positions
// for HandleEvent are then divided by Zoom. The text size of the system has no
// say unless [app.WithSystemTextSize] turns it on: the scale given to
// [Window.Resize] mostly comes from a window that has it already.
//
// All methods but RequestRedraw belong to one goroutine.
type Window struct {
	*app.App

	// Background is behind the widgets. The default is transparent.
	Background widget.Color

	width, height int // in points
	scale         float64
	dirty         atomic.Bool
	img           *image.RGBA
	dc            *gg.Context // draws at the size of img
}

// NewWindow makes a window of 800 × 600 points.
func NewWindow(root widget.Widget, options ...app.Option) *Window {
	w := &Window{width: 800, height: 600, scale: 1}
	w.App = app.New(append([]app.Option{app.WithWindowProvider(w), app.WithSystemTextSize(false)}, options...)...)
	w.SetRoot(root)
	w.dirty.Store(true)
	return w
}

// Resize sets the size in points, and how many pixels a point has.
func (w *Window) Resize(width, height int, scale float64) {
	width, height = max(1, width), max(1, height)
	if scale <= 0 {
		scale = 1
	}
	if width != w.width || height != w.height || scale != w.scale {
		w.release()
		w.width, w.height, w.scale = width, height, scale
		w.dirty.Store(true)
	}
}

// Size returns the size in points.
func (w *Window) Size() (width, height int) { return w.width, w.height }

// ScaleFactor returns the pixels of a point.
func (w *Window) ScaleFactor() float64 { return w.scale }

// RequestRedraw makes the next [Window.Draw] draw a frame. Widgets do it
// when they change. It may be called from any goroutine.
func (w *Window) RequestRedraw() { w.dirty.Store(true) }

// Changed reports whether [Window.Draw] has something to draw.
func (w *Window) Changed() bool { return w.img == nil || w.dirty.Load() }

// Draw returns the picture of the window, and whether it has changed since
// the last call. The next call that changes it draws into the same image.
func (w *Window) Draw() (img *image.RGBA, changed bool) {
	if !w.Changed() {
		return w.img, false
	}
	w.dirty.Store(false)
	w.Frame()
	w.Window().ClearAnimationFrame() // what is animated asks for the next one
	size := image.Pt(int(math.Round(float64(w.width)*w.scale)), int(math.Round(float64(w.height)*w.scale)))
	if w.img == nil || w.img.Rect.Max != size {
		w.img = image.NewRGBA(image.Rectangle{Max: size})
	}
	units, scale := w.Window().WindowSize(), w.scale*float64(w.Zoom())
	width, height := int(units.Width), int(units.Height)
	// A context drops the last pixel if the units end inside of it.
	dw, dh := width, height
	if int(float64(dw)*scale) < size.X {
		dw++
	}
	if int(float64(dh)*scale) < size.Y {
		dh++
	}
	if w.dc != nil && (w.dc.Width() != dw || w.dc.Height() != dh || w.dc.DeviceScale() != scale) {
		w.release()
	}
	if w.dc == nil {
		w.dc = gg.NewContext(dw, dh, gg.WithDeviceScale(scale))
	}
	canvas := render.NewCanvas(w.dc, width, height)
	canvas.Clear(w.Background)
	w.Window().DrawTo(canvas)
	_ = w.dc.FlushGPU() // without a GPU there is nothing to wait for
	draw.Draw(w.img, w.img.Rect, w.dc.ResizeTarget().ImageView(), image.Point{}, draw.Src)
	return w.img, true
}

// Close ends the window's animations and timers.
func (w *Window) Close() {
	w.Window().Close()
	w.release()
}

func (w *Window) release() {
	if w.dc != nil {
		_ = w.dc.Close()
		w.dc = nil
	}
}
