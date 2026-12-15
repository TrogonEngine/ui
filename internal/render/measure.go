package render

import (
	"math"

	"github.com/trogonengine/canvas/text"
	"github.com/trogonengine/ui/widget"
)

// TextMeasurer measures text with the metrics of the font it is painted in.
//
// Widgets size themselves during Layout, where there is no canvas to ask. A
// TextMeasurer resolves the same face [Canvas] and [SceneCanvas] draw with, so
// a box sized from it holds the text that is painted into it later.
type TextMeasurer struct {
	face text.Face // nil when no font could be loaded
	size float32
}

// NewTextMeasurer returns a measurer for text painted in the given style.
// Color and Align do not affect measurement.
//
// An upright style without a FontFamily uses the embedded font, as
// [widget.Canvas.DrawText] does. Any other style resolves through the global
// [FontRegistry], as [widget.StyledTextDrawer] does.
func NewTextMeasurer(style widget.TextStyle) TextMeasurer {
	m := TextMeasurer{size: style.FontSize}
	if style.FontFamily == "" && !style.Italic {
		m.face = defaultCaretFace(style.FontSize, style.Bold)
	} else if source := resolveStyledFontSource(style); source != nil {
		m.face = source.Face(float64(style.FontSize))
	}
	return m
}

// TextWidth returns the width to reserve for s painted by
// [widget.Canvas.DrawText] at the given font size and weight.
func TextWidth(s string, fontSize float32, bold bool) float32 {
	return NewTextMeasurer(widget.TextStyle{FontSize: fontSize, Bold: bold}).Width(s)
}

// Width returns the width to reserve for s on a single line.
//
// The two canvases space glyphs differently: [SceneCanvas] records the shaped
// run, with kerning, while [Canvas] draws each glyph at its hinted advance.
// Layout cannot know which one will paint, so the wider advance is used and
// the text fits either way. They differ by a few percent at most.
//
// When a custom shaper is installed only its advance counts. It may join or
// reorder letters, and text.Measure ignores it (gogpu/gg#577), so the sum of
// the per-rune advances says nothing about the text it produces.
func (m TextMeasurer) Width(s string) float32 {
	if s == "" {
		return 0
	}
	if m.face == nil {
		return float32(len([]rune(s))) * m.size * approxCharWidthRatio
	}
	w := text.MeasureText(s, m.face)
	if _, builtin := text.GetShaper().(*text.OwnShaper); builtin {
		hinted, _ := text.Measure(s, m.face)
		w = math.Max(w, hinted)
	}
	return float32(w)
}

// LineHeight returns the font's natural line box: ascent, descent and line
// gap, rounded to a whole pixel because the canvases snap text to the pixel
// grid and a fractional pitch would space the lines unevenly.
func (m TextMeasurer) LineHeight() float32 {
	if m.face == nil {
		return m.size * approxLineHeightRatio
	}
	return float32(math.Round(m.face.Metrics().LineHeight()))
}

// approxLineHeightRatio is the line height, as a fraction of the font size,
// used when no font face is available.
const approxLineHeightRatio = 1.2
