package game

import (
	"github.com/trogonengine/ui/core/dropdown"
	"github.com/trogonengine/ui/core/textfield"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/widget"
)

const (
	fieldPad  = 16
	fieldText = 16
	smallText = 12
)

// field draws the plate of a text field or a dropdown, and returns the color
// of what stands on it.
func (p *skin) field(canvas widget.Canvas, b geometry.Rect, focused, hovered, disabled bool) widget.Color {
	radius := min(p.corner, b.Height()/2)
	back, edge, wide, text := p.ground.WithAlpha(.5), p.ink.WithAlpha(.4), float32(1), p.ink
	switch {
	case disabled:
		back, edge, text = p.ground.WithAlpha(.2), p.ink.WithAlpha(.2), p.ink.WithAlpha(.4)
	case focused:
		edge, wide = p.focus, 3
	case hovered:
		edge = p.ink
	}
	canvas.DrawRoundRect(b, back, radius)
	canvas.StrokeRoundRect(b.Expand(-wide/2), edge, max(0, radius-wide/2), wide)
	return text
}

type fieldPainter struct{ *skin }

// ContentPadding returns the space around the text.
func (p fieldPainter) ContentPadding() (x, y float32) { return fieldPad, 8 }

// TextFieldFontSize returns how large the text is.
func (p fieldPainter) TextFieldFontSize() float32 { return fieldText }

// TextFieldCursorWidth returns the width of the cursor.
func (p fieldPainter) TextFieldCursorWidth() float32 { return 2 }

// TextFieldCornerRadius returns the radius of the corners.
func (p fieldPainter) TextFieldCornerRadius() float32 { return p.corner }

// PaintTextField draws the field.
func (p fieldPainter) PaintTextField(canvas widget.Canvas, s *textfield.PaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	text := p.field(canvas, s.Bounds, s.Focused, s.Hovered, s.Disabled)
	if s.HasError {
		canvas.StrokeRoundRect(s.Bounds.Expand(-1), p.low, min(p.corner, s.Bounds.Height()/2), 2)
	}
	size := s.FontSize
	if size <= 0 {
		size = fieldText
	}
	canvas.PushClip(s.ContentRect)
	if s.DisplayText == "" && !s.Focused {
		canvas.DrawText(s.Placeholder, s.ContentRect, size, text.WithAlpha(.75*text.A), false, widget.TextAlignLeft)
	} else {
		if s.ShowSelection {
			canvas.DrawRect(s.SelectionRect, p.focus.WithAlpha(.35))
		}
		canvas.DrawText(s.DisplayText, s.TextRect, size, text, false, widget.TextAlignLeft)
	}
	canvas.PopClip()
	if s.ShowCursor {
		canvas.DrawRect(s.CursorRect, p.focus)
	}
	if s.HasError && s.ErrorMsg != "" {
		at := geometry.NewRect(s.Bounds.Min.X+fieldPad, s.Bounds.Max.Y+4, s.Bounds.Width()-fieldPad, smallText+4)
		canvas.DrawText(s.ErrorMsg, at, smallText, p.low, false, widget.TextAlignLeft)
	}
}

type dropdownPainter struct{ *skin }

// PaintTrigger draws the closed dropdown.
func (p dropdownPainter) PaintTrigger(canvas widget.Canvas, s *dropdown.TriggerPaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	b := s.Bounds
	text := p.field(canvas, b, s.Focused, s.Hovered, s.Disabled)
	arrow := geometry.Pt(b.Max.X-fieldPad-5, b.Center().Y)
	down := float32(2.5)
	if s.Open {
		down = -down
	}
	tip := arrow.Add(geometry.Pt(0, down))
	canvas.DrawLine(arrow.Add(geometry.Pt(-5, -down)), tip, text, 2)
	canvas.DrawLine(tip, arrow.Add(geometry.Pt(5, -down)), text, 2)
	if s.IsPlaceholder {
		text = text.WithAlpha(.75 * text.A)
	}
	at := geometry.NewRect(b.Min.X+fieldPad, b.Min.Y, arrow.X-b.Min.X-2*fieldPad, b.Height())
	canvas.DrawText(s.SelectedText, at, fieldText, text, false, widget.TextAlignLeft)
}

// PaintMenu draws the open list. It covers what is below, as that is part of
// the same picture.
func (p dropdownPainter) PaintMenu(canvas widget.Canvas, s *dropdown.MenuPaintState) {
	if s.Bounds.IsEmpty() {
		return
	}
	b, radius := s.Bounds, min(p.corner, s.ItemHeight/2)
	canvas.DrawRoundRect(b, p.ground.WithAlpha(.98), radius)
	canvas.StrokeRoundRect(b.Expand(-.5), p.ink.WithAlpha(.4), max(0, radius-.5), 1)
	for row := range s.VisibleCount {
		i := s.ScrollOffset + row
		if i >= len(s.Items) {
			return
		}
		at := geometry.NewRect(b.Min.X, b.Min.Y+float32(row)*s.ItemHeight, b.Width(), s.ItemHeight)
		text := p.ink
		switch {
		case s.Items[i].Disabled:
			text = p.ink.WithAlpha(.4)
		case i == s.HighlightedIndex:
			canvas.DrawRoundRect(at.Expand(-2), p.focus, max(0, radius-2))
			text = p.on(p.focus)
		}
		canvas.DrawText(s.Items[i].DisplayText(), geometry.NewRect(at.Min.X+fieldPad, at.Min.Y, at.Width()-2*fieldPad, at.Height()),
			fieldText, text, i == s.SelectedIndex, widget.TextAlignLeft)
	}
}

var (
	_ textfield.Painter       = fieldPainter{}
	_ textfield.LayoutMetrics = fieldPainter{}
	_ dropdown.Painter        = dropdownPainter{}
)
