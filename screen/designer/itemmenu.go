package designer

import (
	"fmt"
	"strconv"

	"github.com/trogonengine/ui/event"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/screen"
	"github.com/trogonengine/ui/widget"
)

// itemMenu belongs to the canvas, so even a collapsed dropdown can be
// rearranged without opening a live game widget or running its actions.
type itemMenu struct {
	node         *screen.Node
	first, focus int
	dragging     bool
	target       int
	local        geometry.Point
}

const (
	orderWidth = 96
	orderHead  = 42
	orderPad   = 8
)

func (c *Canvas) orderButton(n *screen.Node) geometry.Rect {
	if c.order != nil || len(c.ed.choices(n)) < 2 {
		return geometry.Rect{}
	}
	b, r := c.Bounds().Expand(-4), c.shown(n)
	if r.Intersection(b).IsEmpty() || b.Width() < orderWidth || b.Height() < orderHead+2*rowHeight+orderPad {
		return geometry.Rect{}
	}
	x := max(b.Min.X, min(r.Min.X, b.Max.X-orderWidth))
	y := r.Min.Y - 32
	if y < b.Min.Y {
		y = min(b.Max.Y-26, r.Max.Y+6)
	}
	return geometry.NewRect(x, y, orderWidth, 26)
}

func (c *Canvas) drawOrderButton(canvas widget.Canvas, button geometry.Rect) {
	ink := c.highlight
	canvas.DrawRoundRect(button, widget.Hex(0x1C2026), 5)
	canvas.StrokeRoundRect(button, c.highlight, 5, 1)
	named("ui-grip").paint(canvas, geometry.NewRect(button.Min.X+6, button.Min.Y, 16, button.Height()), 14, ink, ink)
	button.Min.X += 28
	canvas.DrawText("Reorder", button, rowFont, ink, true, widget.TextAlignLeft)
}

// Keep rows in editor units, independently of Fit, preview DPI or zoom.
func (c *Canvas) orderRows() geometry.Rect {
	m := c.order
	b := c.Bounds().Expand(-8)
	n := min(8, len(c.ed.choices(m.node)), max(1, int(b.Height()-orderHead-orderPad)/rowHeight))
	m.first = min(m.first, max(0, len(c.ed.choices(m.node))-n))
	r := c.shown(m.node)
	w, h := max(1, min(248, b.Width())), float32(n*rowHeight+orderHead+orderPad)
	x := max(b.Min.X, min(r.Min.X, b.Max.X-w))
	y := max(b.Min.Y, min(r.Min.Y, b.Max.Y-h))
	// Open next to the selection whenever there is enough room.
	if r.Max.X+12+w <= b.Max.X {
		x = r.Max.X + 12
	} else if r.Min.X-12-w >= b.Min.X {
		x = r.Min.X - 12 - w
	}
	return geometry.NewRect(x+orderPad, y+orderHead, w-2*orderPad, h-orderHead-orderPad)
}

func (m *itemMenu) index(rows geometry.Rect, at geometry.Point) int {
	if !rows.Contains(at) || at.Y >= rows.Max.Y {
		return -1
	}
	return m.first + int((at.Y-rows.Min.Y)/rowHeight)
}

func orderBox(rows geometry.Rect) geometry.Rect {
	box := rows.Expand(orderPad)
	box.Min.Y = rows.Min.Y - orderHead
	return box
}

func orderDone(rows geometry.Rect) geometry.Rect {
	return geometry.NewRect(rows.Max.X-52, rows.Min.Y-orderHead/2-13, 52, 26)
}

func (c *Canvas) drawOrder(canvas widget.Canvas) {
	m := c.order
	items := c.ed.choices(m.node)
	rows := c.orderRows()
	box := orderBox(rows)
	on := widget.Hex(0xEAEFF4)
	canvas.DrawRoundRect(box.TranslateXY(0, 3), widget.ColorBlack.WithAlpha(.32), 8)
	canvas.DrawRoundRect(box, widget.Hex(0x20242A), 8)
	canvas.StrokeRoundRect(box, on.WithAlpha(.24), 8, 1)
	// Keep Done inside the menu. At narrow widths it may cover the
	// entire selection, including the button that opened it.
	done := orderDone(rows)
	canvas.DrawRoundRect(done, c.highlight.WithAlpha(.14), 5)
	canvas.DrawText("Done", done, rowFont, c.highlight, true, widget.TextAlignCenter)
	title := geometry.NewRect(rows.Min.X+6, box.Min.Y, rows.Width()-70, orderHead)
	end := m.first + int(rows.Height())/rowHeight
	canvas.PushClip(title)
	canvas.DrawText("Drag to reorder", title, rowFont, on, true, widget.TextAlignLeft)
	if end-m.first < len(items) && title.Width() >= 158 {
		canvas.DrawText(fmt.Sprintf("%d–%d / %d", m.first+1, end, len(items)), title, 11, on.WithAlpha(.7), false, widget.TextAlignRight)
	}
	canvas.PopClip()
	for i := m.first; i < end; i++ {
		r := geometry.NewRect(rows.Min.X, rows.Min.Y+float32(i-m.first)*rowHeight, rows.Width(), rowHeight)
		ink := on
		if i == m.focus {
			ink = c.highlight
			canvas.DrawRoundRect(r, c.highlight.WithAlpha(.14), 4)
		}
		named("ui-grip").paint(canvas, geometry.NewRect(r.Min.X+4, r.Min.Y, 18, rowHeight), 14, ink.WithAlpha(.7), ink)
		nr := geometry.NewRect(r.Min.X+22, r.Min.Y, 28, rowHeight)
		canvas.DrawText(strconv.Itoa(i+1), nr, 11, ink.WithAlpha(.65), false, widget.TextAlignRight)
		r.Min.X += 60
		r.Max.X -= 8
		canvas.PushClip(r)
		canvas.DrawText(items[i].Text, r, rowFont, ink, false, widget.TextAlignLeft)
		canvas.PopClip()
	}
	if m.dragging && m.target >= m.first && m.target < end && m.target != m.focus {
		gap := m.target - m.first
		if m.target > m.focus {
			gap++
		}
		y := rows.Min.Y + float32(gap)*rowHeight
		canvas.DrawRect(geometry.NewRect(rows.Min.X, y-1, rows.Width(), 2), c.highlight)
		canvas.DrawCircle(geometry.Pt(rows.Min.X, y), 3, c.highlight)
	}
}

func (c *Canvas) toggleOrder() {
	if c.order != nil {
		c.order = nil
	} else if n := c.ed.Selected(); len(c.ed.choices(n)) >= 2 {
		c.order = &itemMenu{node: n}
		c.hover = nil
	}
	c.redraw()
}

// Rebuilds replace every node. Continue only after our own successful edit.
func (c *Canvas) placeItem(target int) {
	m := c.order
	m.dragging = false
	if target >= 0 && target != m.focus && c.ed.Selected() == m.node && c.ed.MoveItem(m.focus, target) == nil {
		m.node, m.focus = c.ed.Selected(), target
		c.order = m
	}
	c.redraw()
}

func (c *Canvas) orderMouse(ctx widget.Context, e *event.MouseEvent) bool {
	m := c.order
	if m != nil && m.dragging {
		m.target = m.index(c.orderRows(), e.GlobalPosition.Add(m.local))
		if e.IsRelease() {
			if pc, ok := ctx.(widget.PointerCapturer); ok {
				pc.ReleasePointer(c)
			}
			c.placeItem(m.target)
		}
		c.redraw()
		return true
	}
	if e.IsPress() && e.IsLeftButton() {
		if m != nil {
			c.pressOrderRow(ctx, e)
			return true
		}
		b := c.orderButton(c.ed.Selected())
		if !b.IsEmpty() && b.Contains(e.Position) {
			ctx.RequestFocus(c)
			c.toggleOrder()
			return true
		}
	}
	if b := c.orderButton(c.ed.Selected()); e.IsMove() && (m != nil || !b.IsEmpty() && b.Contains(e.Position)) {
		cursor := widget.CursorPointer
		if m != nil && c.orderRows().Contains(e.Position) {
			cursor = widget.CursorMove
		}
		ctx.SetCursor(cursor)
		return true
	}
	return false
}

func (c *Canvas) pressOrderRow(ctx widget.Context, e *event.MouseEvent) {
	rows := c.orderRows()
	if orderDone(rows).Contains(e.Position) || !orderBox(rows).Contains(e.Position) {
		c.toggleOrder()
		return
	}
	m := c.order
	i := m.index(rows, e.Position)
	if i < 0 {
		return
	}
	ctx.RequestFocus(c)
	m.focus, m.target, m.dragging = i, i, true
	m.local = e.Position.Sub(e.GlobalPosition)
	if pc, ok := ctx.(widget.PointerCapturer); ok {
		pc.CapturePointer(c)
	}
	c.redraw()
}

func (c *Canvas) orderWheel(e *event.WheelEvent) bool {
	if c.order == nil || e.Delta.Y == 0 {
		return false
	}
	m, rows := c.order, c.orderRows()
	if !m.dragging && !rows.Contains(e.Position) {
		return false
	}
	amount := 1
	if e.Delta.Y > 0 {
		amount = -1
	}
	m.first = max(0, min(m.first+amount, len(c.ed.choices(m.node))-int(rows.Height())/rowHeight))
	if m.dragging {
		m.target = m.index(rows, e.GlobalPosition.Add(m.local))
	}
	c.redraw()
	return true
}

func (c *Canvas) orderKey(e *event.KeyEvent) bool {
	m := c.order
	switch e.Key {
	case event.KeyEscape, event.KeyEnter:
		c.toggleOrder()
	case event.KeyUp, event.KeyDown:
		delta := 1
		if e.Key == event.KeyUp {
			delta = -1
		}
		to := max(0, min(m.focus+delta, len(c.ed.choices(m.node))-1))
		if e.IsAlt() {
			c.placeItem(to)
		} else {
			m.focus = to
		}
		count := int(c.orderRows().Height()) / rowHeight
		m.first = max(0, min(m.focus, max(m.first, m.focus-count+1)))
		c.redraw()
	default:
		return false
	}
	return true
}
