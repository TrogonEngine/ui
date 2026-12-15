package render_test

import (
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
