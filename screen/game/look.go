package game

import (
	"math"

	"github.com/trogonengine/ui/core/button"
	"github.com/trogonengine/ui/core/checkbox"
	"github.com/trogonengine/ui/core/gauge"
	"github.com/trogonengine/ui/core/radio"
	"github.com/trogonengine/ui/core/slider"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/widget"
)

// buttonPainter fills the button that has the focus, as a thin ring is hard
// to see on a TV. One without a frame stands in a list, so its text starts at
// the left.
type buttonPainter struct{ *skin }

// PaintButton draws the button.
func (p buttonPainter) PaintButton(canvas widget.Canvas, s button.PaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	back, text, line := p.buttonColors(&s)
	radius := min(p.corner, s.Bounds.Height()/2)
	if s.Radius != nil {
		radius = *s.Radius
	}
	if s.Text == "" && s.Focused && !s.Disabled {
		// It has something else on it, which has to stay readable.
		canvas.DrawRoundRect(s.Bounds, p.raised, radius)
		canvas.StrokeRoundRect(s.Bounds.Expand(-1.5), p.focus, max(0, radius-1), 3)
		return
	}
	canvas.DrawRoundRect(s.Bounds, back, radius)
	if p.glassy && !back.IsTransparent() {
		p.rim(canvas, s.Bounds, radius)
	}
	if line {
		canvas.StrokeRoundRect(s.Bounds.Expand(-.5), p.ink.WithAlpha(.4), radius, 1)
	}
	at, align := s.Bounds, widget.TextAlignCenter
	if s.Variant == button.TextOnly {
		x, _ := p.ButtonPadding(s.Size)
		at.Min.X, align = at.Min.X+x, widget.TextAlignLeft
	}
	canvas.DrawText(s.Text, at, p.ButtonFontSize(s.Size), text, true, align)
}

// ButtonHeight returns how high it is.
func (p buttonPainter) ButtonHeight(s button.Size) float32 {
	return [...]float32{32, 44, 52}[min(s, 2)]
}

// ButtonPadding returns the space around the text.
func (p buttonPainter) ButtonPadding(s button.Size) (x, y float32) {
	return [...]float32{12, 16, 16}[min(s, 2)], 8
}

// ButtonFontSize returns how large the text is.
func (p buttonPainter) ButtonFontSize(s button.Size) float32 {
	return [...]float32{13, 16, 22}[min(s, 2)]
}

// ButtonRadius returns the radius of the corners.
func (p buttonPainter) ButtonRadius() float32 { return p.corner }

const (
	markSize = 20 // of the box and the circle in front of a label
	markGap  = 12
	markText = 16
)

// option draws the row of a checkbox or a radio button, without its mark, and
// returns where that is and its color.
func (p *skin) option(canvas widget.Canvas, b geometry.Rect, label string, focused, hovered, disabled bool) (mark geometry.Rect, color widget.Color) {
	color = p.ink
	switch {
	case disabled:
		color = p.ink.WithAlpha(.4)
	case focused:
		color = p.focus
	case hovered:
		color = p.ink.Lerp(p.focus, .3)
	}
	mark = geometry.NewRect(b.Min.X, b.Center().Y-markSize/2, markSize, markSize)
	at := geometry.NewRect(mark.Max.X+markGap, b.Min.Y, b.Max.X-mark.Max.X-markGap, b.Height())
	canvas.DrawText(label, at, markText, color, false, widget.TextAlignLeft)
	return mark, color
}

// buttonColors returns the colors of a button, and whether it has a frame.
func (p *skin) buttonColors(s *button.PaintState) (back, text widget.Color, line bool) {
	back, text = widget.ColorTransparent, p.ink
	switch s.Variant {
	case button.Filled:
		back, text = p.ink, p.on(p.ink)
	case button.Tonal:
		back = p.ink.WithAlpha(.1)
		if p.glassy {
			back = p.ground.WithAlpha(.24) // lighter glass would hide the text
		}
	}
	if s.Background != nil {
		back = *s.Background
	}
	line = s.Variant == button.Outlined
	switch {
	case s.Disabled:
		if s.Variant == button.Filled {
			back = p.ink.WithAlpha(.1)
		}
		text = p.ink.WithAlpha(.4)
	case s.Focused:
		back, text, line = p.focus, p.on(p.focus), false
		if s.Pressed {
			back = p.focus.Lerp(p.ground, .2)
		}
	case s.Pressed || s.Hovered:
		strong := float32(.1)
		if s.Pressed {
			strong = .2
		}
		if s.Variant == button.Filled {
			back = back.Lerp(p.ground, strong)
		} else {
			back = p.ink.WithAlpha(strong)
			if s.Variant == button.Tonal {
				back.A += .1
			}
		}
	}
	return back, text, line
}

// rim draws the light on the edge of a control that is a piece of glass.
func (p *skin) rim(canvas widget.Canvas, b geometry.Rect, radius float32) {
	light := widget.ColorWhite.WithAlpha(.3)
	if brightness(p.ground) > .5 { // it shows no light
		light = p.ink.WithAlpha(.28)
	}
	canvas.StrokeRoundRect(b.Expand(-.5), light, max(0, radius-.5), 1)
}

type checkboxPainter struct{ *skin }

// CheckboxBoxSize returns how large the box is.
func (p checkboxPainter) CheckboxBoxSize() float32 { return markSize }

// CheckboxLabelGap returns the space before the label.
func (p checkboxPainter) CheckboxLabelGap() float32 { return markGap }

// CheckboxFontSize returns how large the label is.
func (p checkboxPainter) CheckboxFontSize() float32 { return markText }

// PaintCheckbox draws the checkbox.
func (p checkboxPainter) PaintCheckbox(canvas widget.Canvas, s checkbox.PaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	box, color := p.option(canvas, s.Bounds, s.Label, s.Focused, s.Hovered, s.Disabled)
	if !s.Checked && !s.Indeterminate {
		canvas.StrokeRoundRect(box.Expand(-1), color, p.small, 2)
		return
	}
	canvas.DrawRoundRect(box, color, p.small+1)
	c := box.Center()
	if s.Indeterminate {
		canvas.DrawRect(geometry.NewRect(c.X-5, c.Y-1.25, 10, 2.5), p.on(color))
		return
	}
	corner := geometry.Pt(c.X-1.5, c.Y+4)
	canvas.DrawLine(geometry.Pt(c.X-5.5, c.Y), corner, p.on(color), 2.5)
	canvas.DrawLine(corner, geometry.Pt(c.X+5.5, c.Y-4.5), p.on(color), 2.5)
}

type radioPainter struct{ *skin }

// RadioCircleRadius returns how large the circle is.
func (p radioPainter) RadioCircleRadius() float32 { return markSize / 2 }

// RadioLabelGap returns the space before the label.
func (p radioPainter) RadioLabelGap() float32 { return markGap }

// RadioFontSize returns how large the label is.
func (p radioPainter) RadioFontSize() float32 { return markText }

// RadioItemPadding returns the space around an item.
func (p radioPainter) RadioItemPadding() float32 { return 4 }

// PaintRadio draws one item.
func (p radioPainter) PaintRadio(canvas widget.Canvas, s radio.PaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	mark, color := p.option(canvas, s.Bounds, s.Label, s.Focused, s.Hovered, s.Disabled)
	canvas.StrokeCircle(mark.Center(), markSize/2-1, color, 2)
	if s.Selected {
		canvas.DrawCircle(mark.Center(), markSize/2-5, color)
	}
}

// sliderPainter draws a line with a handle that stands.
type sliderPainter struct{ *skin }

// SliderThumbRadius returns half of the height that a finger needs.
func (p sliderPainter) SliderThumbRadius() float32 { return 11 }

// SliderTrackHeight returns the width of the line.
func (p sliderPainter) SliderTrackHeight() float32 { return 4 }

// PaintSlider draws the slider.
func (p sliderPainter) PaintSlider(canvas widget.Canvas, s slider.PaintState) {
	b, r := s.Bounds, p.SliderThumbRadius()
	up := s.Orientation == slider.Vertical
	long := b.Width() - 2*r
	if up {
		long = b.Height() - 2*r
	}
	if long <= 0 {
		return
	}
	// piece returns what is between two distances from the start.
	piece := func(from, length, wide float32) geometry.Rect {
		if up {
			return geometry.NewRect(b.Center().X-wide/2, b.Max.Y-r-from-length, wide, length)
		}
		return geometry.NewRect(b.Min.X+r+from, b.Center().Y-wide/2, length, wide)
	}
	color, thumb := p.ink, float32(6)
	switch {
	case s.Disabled:
		color = p.ink.WithAlpha(.4)
	case s.Focused:
		color, thumb = p.focus, 8
	case s.Hovered || s.Dragging:
		thumb = 8
	}
	at := long * s.Progress
	canvas.DrawRoundRect(piece(0, long, p.SliderTrackHeight()), p.ink.WithAlpha(.22), p.small)
	if at > 0 {
		canvas.DrawRoundRect(piece(0, at, p.SliderTrackHeight()), color, p.small)
	}
	for _, m := range s.Marks {
		if s.Max > s.Min && m.Value >= s.Min && m.Value <= s.Max {
			canvas.DrawRect(piece(long*(m.Value-s.Min)/(s.Max-s.Min)-.5, 1, 12), p.ink.WithAlpha(.4))
		}
	}
	if p.glassy { // a drop that the line runs into
		wide := 2*r - 4
		drop := piece(at-wide/2, wide, wide)
		canvas.DrawCircle(drop.Center(), wide/2+1, p.ground.WithAlpha(.35))
		canvas.DrawCircle(drop.Center(), wide/2, color)
		return
	}
	canvas.DrawRoundRect(piece(at-thumb/2, thumb, 2*r), color, p.small)
}

// gaugePainter draws the value inside a dark plate, so that both ends of it
// show on a bright scene as on a dark one.
type gaugePainter struct{ *skin }

const (
	gaugeEdge = 2 // of the plate around the value
	gaugeGap  = 2 // between segments
)

// PaintGauge draws the gauge.
func (p gaugePainter) PaintGauge(canvas widget.Canvas, s gauge.PaintState) {
	if s.Shape == gauge.Circle || s.Shape == gauge.Arc {
		p.gaugeRound(canvas, &s)
		return
	}
	b, up := s.Bounds, s.Shape == gauge.Column
	if up {
		b = geometry.NewRect(b.Center().X-min(s.Thickness, b.Width())/2, b.Min.Y, min(s.Thickness, b.Width()), b.Height())
	} else {
		b = geometry.NewRect(b.Min.X, b.Center().Y-min(s.Thickness, b.Height())/2, b.Width(), min(s.Thickness, b.Height()))
	}
	canvas.DrawRoundRect(b, p.ground.WithAlpha(p.plate), min(p.small+1, b.Width()/2, b.Height()/2))
	in := b.Expand(-gaugeEdge)
	radius := float32(0)
	if p.glassy {
		radius = min(p.small, in.Width()/2, in.Height()/2)
	}
	long := in.Width()
	if up {
		long = in.Height()
	}
	n := float32(max(1, s.Segments))
	each := (long - gaugeGap*(n-1)) / n
	if each <= 0 {
		n, each = 1, long
	}
	for i := range int(n) {
		from := float32(i) * (each + gaugeGap)
		piece := func(length float32) geometry.Rect {
			if up {
				return geometry.NewRect(in.Min.X, in.Max.Y-from-length, in.Width(), length)
			}
			return geometry.NewRect(in.Min.X+from, in.Min.Y, length, in.Height())
		}
		canvas.DrawRoundRect(piece(each), s.Track, radius)
		if part := float32(min(max(s.Value*float64(n)-float64(i), 0), 1)); part > 0 {
			canvas.DrawRoundRect(piece(each*part), s.Color, radius)
		}
	}
}

func (p gaugePainter) gaugeRound(canvas widget.Canvas, s *gauge.PaintState) {
	d := min(s.Bounds.Width(), s.Bounds.Height())
	thick := min(s.Thickness, d/2)
	radius, center := (d-thick)/2, s.Bounds.Center()
	arc := func(from, sweep float64, color widget.Color, wide float32) {
		if c, ok := canvas.(widget.ArcStroker); ok {
			c.StrokeArcStyled(center, radius, from, sweep, color, wide, widget.LineCapButt)
			return
		}
		canvas.StrokeArc(center, radius, from, sweep, color, wide)
	}
	n := max(1, s.Segments)
	start, sweep, gaps := -math.Pi/2, 2*math.Pi, n
	if n == 1 {
		gaps = 0
	}
	edge := 0.0 // at the open ends
	if s.Shape == gauge.Arc {
		start, sweep, gaps = .75*math.Pi, 1.5*math.Pi, n-1
		edge = gaugeEdge / float64(radius)
	}
	arc(start-edge, sweep+2*edge, p.ground.WithAlpha(p.plate), thick)
	gap := gaugeGap / float64(radius)
	each := (sweep - gap*float64(gaps)) / float64(n)
	if each <= 0 {
		n, gap, each = 1, 0, sweep
	}
	line := max(1, thick-2*gaugeEdge)
	for i := range n {
		from := start + float64(i)*(each+gap)
		arc(from, each, s.Track, line)
		if part := min(max(s.Value*float64(n)-float64(i), 0), 1); part > 0 {
			arc(from, each*part, s.Color, line)
		}
	}
}

var (
	_ button.Painter         = buttonPainter{}
	_ button.LayoutMetrics   = buttonPainter{}
	_ checkbox.Painter       = checkboxPainter{}
	_ checkbox.LayoutMetrics = checkboxPainter{}
	_ radio.Painter          = radioPainter{}
	_ radio.LayoutMetrics    = radioPainter{}
	_ slider.Painter         = sliderPainter{}
	_ slider.LayoutMetrics   = sliderPainter{}
	_ gauge.Painter          = gaugePainter{}
)
