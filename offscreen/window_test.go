package offscreen_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/offscreen"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

func TestWindow(t *testing.T) {
	text, clicks := state.NewSignal("Go"), 0
	w := offscreen.NewWindow(primitives.Stack(
		primitives.Sized(primitives.Box().Background(widget.ColorRed), primitives.Fixed(20), primitives.Fixed(10)),
		button.New(button.TextReadonlySignal(text), button.OnClick(func() { clicks++ })),
	))
	defer w.Close()
	w.Resize(200, 100, 1.5)
	img, changed := w.Draw()
	if !changed || img.Rect.Max != image.Pt(300, 150) {
		t.Fatalf("drew %v, %v", changed, img.Rect)
	}
	if c := img.RGBAAt(299, 149); c != (color.RGBA{}) {
		t.Errorf("the background is %v", c)
	}
	for range 5 { // what a first frame starts, such as a pump, comes to rest
		w.Draw()
	}
	if _, changed := w.Draw(); changed {
		t.Error("it draws although nothing has changed")
	}
	text.Set("Stop")
	if again, changed := w.Draw(); !changed || again != img {
		t.Error("a changed value is not drawn into the same image")
	}
	// Nothing of the last frame is left behind.
	text.Set("Go")
	again, _ := w.Draw()
	fresh := offscreen.NewWindow(primitives.Stack(
		primitives.Sized(primitives.Box().Background(widget.ColorRed), primitives.Fixed(20), primitives.Fixed(10)),
		button.New(button.Text("Go")),
	))
	defer fresh.Close()
	fresh.Resize(200, 100, 1.5)
	if want, _ := fresh.Draw(); !bytes.Equal(again.Pix, want.Pix) {
		t.Error("a second frame differs from a first one")
	}
	p := geometry.Pt(10, 10)
	w.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, p, p, 0))
	w.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, p, p, 0))
	if clicks != 1 {
		t.Errorf("%d clicks", clicks)
	}
	w.Resize(0, -1, 0)
	if img, _ := w.Draw(); img.Rect.Max != image.Pt(1, 1) {
		t.Errorf("the smallest window is %v", img.Rect)
	}
}
