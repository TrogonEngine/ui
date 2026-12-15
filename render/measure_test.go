package render_test

import (
	"slices"
	"testing"

	gg "github.com/trogonengine/canvas"
	"github.com/trogonengine/ui/render"
	"github.com/trogonengine/ui/widget"
)

func TestMeasureText(t *testing.T) {
	dc := gg.NewContext(200, 40)
	defer func() { _ = dc.Close() }()
	canvas := render.NewCanvas(dc, 200, 40)

	size := render.MeasureText("Hello, GoGPU!", widget.TextStyle{FontSize: 14})
	painted := canvas.MeasureText("Hello, GoGPU!", 14, false)
	if size.Width < painted || size.Width > painted*1.05 {
		t.Errorf("width = %v, canvas paints %v", size.Width, painted)
	}
	if size.Height != 17 {
		t.Errorf("height = %v, want the font's line height 17", size.Height)
	}
}

func TestWrapText(t *testing.T) {
	style := widget.TextStyle{FontSize: 14}
	width := render.MeasureText("two words", style).Width
	got := render.WrapText("two words here\nand a newline", style, width)
	if want := []string{"two words", "here", "and a", "newline"}; !slices.Equal(got, want) {
		t.Errorf("WrapText = %q, want %q", got, want)
	}
	if got := render.WrapText("two words here\nand", style, 0); len(got) != 2 {
		t.Errorf("WrapText without a width = %q, want two lines", got)
	}
}
