// Package render provides the public API for creating a [widget.Canvas]
// backed by a [gg.Context].
//
// This package is a thin wrapper around the internal render implementation.
// Host applications use it to bridge the gogpu/gg 2D rasterizer with the
// ui widget drawing pipeline.
//
//	cc := ggcanvas.Context()                       // *gg.Context
//	canvas := render.NewCanvas(cc, width, height)  // widget.Canvas
//	window.DrawTo(canvas)                          // draw widget tree
package render

import (
	gg "github.com/trogonengine/canvas"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/internal/render"
	"github.com/trogonengine/ui/widget"
)

// NewCanvas creates a [widget.Canvas] backed by the given [gg.Context].
//
// The width and height specify the canvas dimensions in logical pixels.
// The gg.Context should already be created with matching dimensions.
func NewCanvas(dc *gg.Context, width, height int) widget.Canvas {
	return render.NewCanvas(dc, width, height)
}

// MeasureText returns the size of s on a single line in the given style: the
// advance width, and the line height from the font's ascent, descent and line
// gap. Color and Align are ignored.
//
// It needs no canvas, so a custom widget can call it from Layout. The font is
// the one a [widget.Canvas] paints the style with. The width is enough for
// any canvas in this module, which can make it a few percent wider than what
// [widget.Canvas.MeasureText] reports for one of them.
func MeasureText(s string, style widget.TextStyle) geometry.Size {
	m := render.NewTextMeasurer(style)
	return geometry.Sz(m.Width(s), m.LineHeight())
}

// WrapText breaks s into the lines a [primitives.Text] of the given style
// would show in maxWidth. Newlines always break. Longer lines break at spaces,
// which are dropped, and a word wider than maxWidth is split between grapheme
// clusters. A maxWidth that is not positive breaks at newlines only.
//
// Each line fits maxWidth as measured by [MeasureText], give or take half a
// pixel.
//
// [primitives.Text]: https://pkg.go.dev/github.com/gogpu/ui/primitives#Text
func WrapText(s string, style widget.TextStyle, maxWidth float32) []string {
	return render.NewTextMeasurer(style).Break(s, maxWidth, 0).Lines
}
