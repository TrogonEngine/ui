package game

import (
	"github.com/trogonengine/ui/core/gridview"
	"github.com/trogonengine/ui/core/listview"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/widget"
)

// Rows and tiles share a focus treatment. The check stays on the chosen
// item when the player moves focus to another control.
type choicePainter struct{}

func (choicePainter) PaintDivider(c widget.Canvas, s listview.DividerState) {
	c.DrawRect(s.Bounds, cream.WithAlpha(.13))
}

func (choicePainter) PaintEmptyState(c widget.Canvas, b geometry.Rect) {
	c.DrawText("No items", b, 15, cream.WithAlpha(.7), false, widget.TextAlignCenter)
}

func (choicePainter) PaintItemBackground(c widget.Canvas, s listview.ItemPaintState) {
	if !s.Selected && !s.Bounds.IsEmpty() {
		back := night
		if s.Hovered && !s.Disabled {
			back = deep
		}
		c.DrawRect(s.Bounds, back)
	}
}

func (choicePainter) PaintCellBackground(c widget.Canvas, s gridview.CellPaintState) {
	if s.Selected || s.Bounds.IsEmpty() {
		return
	}
	b := s.Bounds.Expand(-.5)
	back, line := deep, cream.WithAlpha(.2)
	switch {
	case s.Disabled:
		back, line = night, cream.WithAlpha(.1)
	case s.Hovered:
		back, line = deep.Lerp(cream, .12), cream.WithAlpha(.65)
	}
	c.DrawRoundRect(b, back, corner)
	c.StrokeRoundRect(b, line, corner, 1)
}

func choiceSelection(c widget.Canvas, b geometry.Rect, focused, disabled, tile bool) {
	if b.IsEmpty() {
		return
	}
	ink, fill := mint, deep.Lerp(mint, .12)
	switch {
	case disabled:
		ink, fill = cream.WithAlpha(.42), deep
	case focused:
		ink, fill = amber, deep.Lerp(amber, .11)
	}
	c.DrawRoundRect(b, fill, corner)
	c.StrokeRoundRect(b.Expand(-1), ink, corner, 2)
	if b.Width() >= 32 && b.Height() >= 20 && (!tile || b.Height() >= 48) {
		// The mark fits the trailing inset and leaves the label unobstructed.
		x, y := b.Max.X-14, b.Center().Y
		if tile {
			y = b.Min.Y + 11
		}
		c.DrawLine(geometry.Pt(x-5, y), geometry.Pt(x-1, y+4), ink, 2)
		c.DrawLine(geometry.Pt(x-1, y+4), geometry.Pt(x+6, y-4), ink, 2)
	}
}

// The selection methods have distinct state types in the two interfaces.
type listPainter struct{ choicePainter }
type gridPainter struct{ choicePainter }

func (listPainter) PaintSelection(c widget.Canvas, s listview.ItemPaintState) {
	choiceSelection(c, s.Bounds, s.Focused, s.Disabled, false)
}
func (gridPainter) PaintSelection(c widget.Canvas, s gridview.CellPaintState) {
	choiceSelection(c, s.Bounds, s.Focused, s.Disabled, true)
}
