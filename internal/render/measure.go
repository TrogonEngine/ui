package render

import (
	"math"

	"github.com/trogonengine/ui/widget"
)

// TextMeasurer measures text with the metrics of the font it is painted in.
//
// Widgets size themselves during Layout, where there is no canvas to ask. A
// TextMeasurer resolves the same face [Canvas] and [SceneCanvas] draw with, so
// a box sized from it holds the text that is painted into it later.
type TextMeasurer struct {
	textFaces
}

// NewTextMeasurer returns a measurer for text painted in the given style under
// ctx, whose theme chooses the family of a style that has none and the
// fallback families. See [widget.TextFontsOf]. Color and Align do not affect
// measurement.
func NewTextMeasurer(ctx widget.Context, style widget.TextStyle) TextMeasurer {
	return TextMeasurer{resolveTextFaces(style, widget.TextFontsOf(ctx))}
}

// TextWidth returns the width to reserve for s painted by
// [widget.Canvas.DrawText] under ctx at the given font size and weight.
func TextWidth(ctx widget.Context, s string, fontSize float32, bold bool) float32 {
	return NewTextMeasurer(ctx, widget.TextStyle{FontSize: fontSize, Bold: bold}).Width(s)
}

// Width returns the width to reserve for s on a single line.
//
// The two canvases space glyphs differently: [SceneCanvas] records the shaped
// run, with kerning, while [Canvas] draws each glyph at its hinted advance.
// Layout cannot know which one will paint, so the wider advance is used and
// the text fits either way. They differ by a few percent at most.
//
// When a custom shaper is installed both paint its glyphs, so only its advance
// counts. It may join or reorder letters, and text.Measure ignores it
// (gogpu/gg#577), so the sum of the per-rune advances says nothing about the
// text it produces.
func (m TextMeasurer) Width(s string) float32 {
	if s == "" {
		return 0
	}
	if m.face == nil {
		return float32(len([]rune(s))) * float32(m.size) * approxCharWidthRatio
	}
	runs, _ := m.lineRuns(s)
	return float32(math.Max(shapedWidth(runs), drawnWidth(runs)))
}

// LineHeight returns the font's natural line box: ascent, descent and line
// gap, rounded to a whole pixel because the canvases snap text to the pixel
// grid and a fractional pitch would space the lines unevenly. It is that of the
// style's own font even where a fallback font paints some of the text.
func (m TextMeasurer) LineHeight() float32 {
	if m.face == nil {
		return float32(m.size) * approxLineHeightRatio
	}
	return float32(math.Round(m.face.Metrics().LineHeight()))
}

// approxLineHeightRatio is the line height, as a fraction of the font size,
// used when no font face is available.
const approxLineHeightRatio = 1.2
