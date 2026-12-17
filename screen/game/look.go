package game

import (
	"math"

	"github.com/trogonengine/ui/core/button"
	"github.com/trogonengine/ui/core/checkbox"
	"github.com/trogonengine/ui/core/gauge"
	"github.com/trogonengine/ui/core/radio"
	"github.com/trogonengine/ui/core/slider"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/screen"
	"github.com/trogonengine/ui/theme/material3"
	"github.com/trogonengine/ui/widget"
)

// Colors of the look: those of the Trogon brand.
var (
	night = widget.Hex(0x061B2A) // plates and panels
	deep  = widget.Hex(0x0B3450) // raised on them
	cream = widget.Hex(0xFFF3D9) // texts, and what is full
	amber = widget.Hex(0xFFCA3A) // where the focus is, and nothing else
	flame = widget.Hex(0xFF5A36) // what runs out
	mint  = widget.Hex(0x3CE7BD) // what went well
)

const (
	plateAlpha  = .78 // of what stands over the game without a panel
	cornerSmall = 2
	corner      = 4
)

// Look is how screens look in a game that has no look of its own: cream on
// dark plates that can be read over any scene, and amber for what has the
// focus, which is easy to find from a sofa. Change it, or give
// [Options.Look] another one.
func Look() *screen.Look {
	t := material3.NewDark(amber)
	c := &t.Colors
	c.Primary, c.OnPrimary, c.PrimaryContainer, c.OnPrimaryContainer = amber, night, deep, cream
	c.Secondary, c.OnSecondary, c.SecondaryContainer, c.OnSecondaryContainer = cream, night, deep, cream
	c.Tertiary, c.OnTertiary = mint, night
	c.Error, c.OnError = flame, night
	c.Background, c.OnBackground, c.Surface, c.OnSurface = night, cream, night, cream
	c.SurfaceVariant, c.OnSurfaceVariant = deep, cream.WithAlpha(.75)
	c.SurfaceContainerLowest, c.SurfaceContainerLow, c.SurfaceContainer = night, night, night
	c.SurfaceContainerHigh, c.SurfaceContainerHighest = deep, deep
	c.Outline, c.OutlineVariant = cream.WithAlpha(.4), cream.WithAlpha(.16)

	l := screen.MaterialLook(t)
	l.ListView, l.GridView = listPainter{}, gridPainter{}
	l.Text["display"] = screen.TextStyle{Size: 44, Bold: true, Color: cream}
	l.Text["heading"] = screen.TextStyle{Size: 30, Bold: true, Color: cream}
	l.Text["title"] = screen.TextStyle{Size: 24, Bold: true, Color: cream}
	l.Text["body"] = screen.TextStyle{Size: 16, Color: cream}
	l.Text["label"] = screen.TextStyle{Size: 15, Bold: true, Color: cream}
	l.Text["small"] = screen.TextStyle{Size: 12, Color: cream}
	l.Box["panel"] = screen.BoxStyle{Background: night.WithAlpha(.98), Radius: corner, Padding: 24, Gap: 12}
	l.Box["card"] = screen.BoxStyle{Background: cream.WithAlpha(.07), Radius: corner, Padding: 12, Gap: 8}
	l.Button, l.Checkbox, l.Gauge, l.Radio, l.Slider = buttonPainter{}, checkboxPainter{}, gaugePainter{}, radioPainter{}, sliderPainter{}
	plain := *t // what shows a value has no focus
	plain.Colors.Primary = cream
	l.ProgressBar = material3.ProgressBarPainter{Theme: &plain}
	return l
}

// buttonPainter fills the button that has the focus, as a thin ring is hard
// to see on a TV. One without a frame stands in a list, so its text starts at
// the left.
type buttonPainter struct{}

// PaintButton draws the button.
func (buttonPainter) PaintButton(canvas widget.Canvas, s button.PaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	back, text := widget.ColorTransparent, cream
	switch s.Variant {
	case button.Filled:
		back, text = cream, night
	case button.Tonal:
		back = cream.WithAlpha(.1)
	}
	if s.Background != nil {
		back = *s.Background
	}
	line := s.Variant == button.Outlined
	switch {
	case s.Disabled:
		if s.Variant == button.Filled {
			back = cream.WithAlpha(.1)
		}
		text = cream.WithAlpha(.4)
	case s.Focused:
		back, text, line = amber, night, false
		if s.Pressed {
			back = amber.Lerp(night, .2)
		}
	case s.Pressed || s.Hovered:
		strong := float32(.1)
		if s.Pressed {
			strong = .2
		}
		if s.Variant == button.Filled {
			back = back.Lerp(night, strong)
		} else {
			back = cream.WithAlpha(back.A + strong)
		}
	}
	radius := float32(corner)
	if s.Radius != nil {
		radius = *s.Radius
	}
	if s.Text == "" && s.Focused && !s.Disabled {
		// It has something else on it, which has to stay readable.
		canvas.DrawRoundRect(s.Bounds, deep, radius)
		canvas.StrokeRoundRect(s.Bounds.Expand(-1.5), amber, max(0, radius-1), 3)
		return
	}
	canvas.DrawRoundRect(s.Bounds, back, radius)
	if line {
		canvas.StrokeRoundRect(s.Bounds.Expand(-.5), cream.WithAlpha(.4), radius, 1)
	}
	at, align := s.Bounds, widget.TextAlignCenter
	if s.Variant == button.TextOnly {
		x, _ := buttonPainter{}.ButtonPadding(s.Size)
		at.Min.X, align = at.Min.X+x, widget.TextAlignLeft
	}
	canvas.DrawText(s.Text, at, buttonPainter{}.ButtonFontSize(s.Size), text, true, align)
}

// ButtonHeight returns how high it is.
func (buttonPainter) ButtonHeight(s button.Size) float32 { return [...]float32{32, 44, 52}[min(s, 2)] }

// ButtonPadding returns the space around the text.
func (buttonPainter) ButtonPadding(s button.Size) (x, y float32) {
	return [...]float32{12, 16, 16}[min(s, 2)], 8
}

// ButtonFontSize returns how large the text is.
func (buttonPainter) ButtonFontSize(s button.Size) float32 {
	return [...]float32{13, 16, 22}[min(s, 2)]
}

// ButtonRadius returns the radius of the corners.
func (buttonPainter) ButtonRadius() float32 { return corner }

const (
	markSize = 20 // of the box and the circle in front of a label
	markGap  = 12
	markText = 16
)

// option draws the row of a checkbox or a radio button, without its mark, and
// returns where that is and its color.
func option(canvas widget.Canvas, b geometry.Rect, label string, focused, hovered, disabled bool) (mark geometry.Rect, color widget.Color) {
	color = cream
	switch {
	case disabled:
		color = cream.WithAlpha(.4)
	case focused:
		color = amber
	case hovered:
		color = cream.Lerp(amber, .3)
	}
	mark = geometry.NewRect(b.Min.X, b.Center().Y-markSize/2, markSize, markSize)
	at := geometry.NewRect(mark.Max.X+markGap, b.Min.Y, b.Max.X-mark.Max.X-markGap, b.Height())
	canvas.DrawText(label, at, markText, color, false, widget.TextAlignLeft)
	return mark, color
}

type checkboxPainter struct{}

// CheckboxBoxSize returns how large the box is.
func (checkboxPainter) CheckboxBoxSize() float32 { return markSize }

// CheckboxLabelGap returns the space before the label.
func (checkboxPainter) CheckboxLabelGap() float32 { return markGap }

// CheckboxFontSize returns how large the label is.
func (checkboxPainter) CheckboxFontSize() float32 { return markText }

// PaintCheckbox draws the checkbox.
func (checkboxPainter) PaintCheckbox(canvas widget.Canvas, s checkbox.PaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	box, color := option(canvas, s.Bounds, s.Label, s.Focused, s.Hovered, s.Disabled)
	if !s.Checked && !s.Indeterminate {
		canvas.StrokeRoundRect(box.Expand(-1), color, cornerSmall, 2)
		return
	}
	canvas.DrawRoundRect(box, color, cornerSmall+1)
	c := box.Center()
	if s.Indeterminate {
		canvas.DrawRect(geometry.NewRect(c.X-5, c.Y-1.25, 10, 2.5), night)
		return
	}
	corner := geometry.Pt(c.X-1.5, c.Y+4)
	canvas.DrawLine(geometry.Pt(c.X-5.5, c.Y), corner, night, 2.5)
	canvas.DrawLine(corner, geometry.Pt(c.X+5.5, c.Y-4.5), night, 2.5)
}

type radioPainter struct{}

// RadioCircleRadius returns how large the circle is.
func (radioPainter) RadioCircleRadius() float32 { return markSize / 2 }

// RadioLabelGap returns the space before the label.
func (radioPainter) RadioLabelGap() float32 { return markGap }

// RadioFontSize returns how large the label is.
func (radioPainter) RadioFontSize() float32 { return markText }

// RadioItemPadding returns the space around an item.
func (radioPainter) RadioItemPadding() float32 { return 4 }

// PaintRadio draws one item.
func (radioPainter) PaintRadio(canvas widget.Canvas, s radio.PaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	mark, color := option(canvas, s.Bounds, s.Label, s.Focused, s.Hovered, s.Disabled)
	canvas.StrokeCircle(mark.Center(), markSize/2-1, color, 2)
	if s.Selected {
		canvas.DrawCircle(mark.Center(), markSize/2-5, color)
	}
}

// sliderPainter draws a line with a handle that stands.
type sliderPainter struct{}

// SliderThumbRadius returns half of the height that a finger needs.
func (sliderPainter) SliderThumbRadius() float32 { return 11 }

// SliderTrackHeight returns the width of the line.
func (sliderPainter) SliderTrackHeight() float32 { return 4 }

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
	color, thumb := cream, float32(6)
	switch {
	case s.Disabled:
		color = cream.WithAlpha(.4)
	case s.Focused:
		color, thumb = amber, 8
	case s.Hovered || s.Dragging:
		thumb = 8
	}
	at := long * s.Progress
	canvas.DrawRoundRect(piece(0, long, p.SliderTrackHeight()), cream.WithAlpha(.22), cornerSmall)
	if at > 0 {
		canvas.DrawRoundRect(piece(0, at, p.SliderTrackHeight()), color, cornerSmall)
	}
	for _, m := range s.Marks {
		if s.Max > s.Min && m.Value >= s.Min && m.Value <= s.Max {
			canvas.DrawRect(piece(long*(m.Value-s.Min)/(s.Max-s.Min)-.5, 1, 12), cream.WithAlpha(.4))
		}
	}
	canvas.DrawRoundRect(piece(at-thumb/2, thumb, 2*r), color, cornerSmall)
}

// gaugePainter draws the value inside a dark plate, so that both ends of it
// show on a bright scene as on a dark one.
type gaugePainter struct{}

const (
	gaugeEdge = 2 // of the plate around the value
	gaugeGap  = 2 // between segments
)

// PaintGauge draws the gauge.
func (gaugePainter) PaintGauge(canvas widget.Canvas, s gauge.PaintState) {
	if s.Shape == gauge.Circle || s.Shape == gauge.Arc {
		gaugeRound(canvas, &s)
		return
	}
	b, up := s.Bounds, s.Shape == gauge.Column
	if up {
		b = geometry.NewRect(b.Center().X-min(s.Thickness, b.Width())/2, b.Min.Y, min(s.Thickness, b.Width()), b.Height())
	} else {
		b = geometry.NewRect(b.Min.X, b.Center().Y-min(s.Thickness, b.Height())/2, b.Width(), min(s.Thickness, b.Height()))
	}
	canvas.DrawRoundRect(b, night.WithAlpha(plateAlpha), cornerSmall+1)
	in := b.Expand(-gaugeEdge)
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
		canvas.DrawRect(piece(each), s.Track)
		if part := float32(min(max(s.Value*float64(n)-float64(i), 0), 1)); part > 0 {
			canvas.DrawRect(piece(each*part), s.Color)
		}
	}
}

func gaugeRound(canvas widget.Canvas, s *gauge.PaintState) {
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
	arc(start-edge, sweep+2*edge, night.WithAlpha(plateAlpha), thick)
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
