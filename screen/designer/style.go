package designer

import (
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/screen"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// Style is how the editor itself looks, apart from the screen in it. The
// zero value is dark.
type Style struct {
	Look *screen.Look     // colors, buttons and scrollbars
	Tree treeview.Painter // of the structure
}

func (s Style) withDefaults() Style {
	if s.Look == nil {
		s.Look = screen.DefaultLook()
	}
	if s.Tree == nil {
		s.Tree = material3.TreeViewPainter{Theme: material3.NewDark(widget.Hex(0x6750A4))}
	}
	return s
}

func (s Style) color(name string) widget.Color { return s.Look.Colors[name] }

func (s Style) text(text string, size float32) *primitives.TextWidget {
	return primitives.Text(text).FontSize(size).Color(s.color("onSurface"))
}

// heading is the title of a panel, with a line below it.
func (s Style) heading(text string) widget.Widget {
	return primitives.VBox(
		primitives.Box(s.text(text, 13).Bold()).PaddingXY(12, 8),
		primitives.Box().Height(1).Background(s.color("onSurface").WithAlpha(.1)),
	).CrossAlign(primitives.CrossAxisStretch)
}

// section is the title of a group in a panel.
func (s Style) section(text string) widget.Widget {
	return primitives.Box(s.text(text, 12).Bold().Color(s.color("onSurface").WithAlpha(.7))).PaddingTop(8).PaddingBottom(2)
}

func (s Style) button(text string, variant button.Variant, do func()) *button.Widget {
	o := []button.Option{button.Text(text), button.SizeOpt(button.Small), button.VariantOpt(variant), button.OnClick(do)}
	if p := s.Look.Button; p != nil {
		o = append(o, button.PainterOpt(p))
	}
	return button.New(o...)
}

func (s Style) scroll(content widget.Widget) widget.Widget {
	var o []scrollview.Option
	if p := s.Look.ScrollView; p != nil {
		o = append(o, scrollview.PainterOpt(p))
	}
	return scrollview.New(content, o...)
}

// scrollToFocus is like scroll, and shows the control that gets the focus.
func (s Style) scrollToFocus(content *follower) widget.Widget {
	y := state.NewSignal[float32](0)
	o := []scrollview.Option{scrollview.ScrollYSignal(y)}
	if p := s.Look.ScrollView; p != nil {
		o = append(o, scrollview.PainterOpt(p))
	}
	view := scrollview.New(content, o...)
	content.focused = func(r geometry.Rect) {
		const room = 12 // for what stands around it
		if h := view.ViewportSize().Height; h > 0 {
			y.Set(max(0, min(r.Min.Y-room, max(y.Get(), r.Max.Y+room-h))))
		}
	}
	return view
}

// The inspector shows many properties at once, so its controls are lower
// than those of a theme.
const (
	rowHeight = 26
	rowFont   = 12
)

func (s Style) menu(width primitives.Extent, index state.Signal[int], items []string, change func(i int, word string)) widget.Widget {
	return primitives.Sized(dropdown.New(
		dropdown.Items(items...), dropdown.SelectedSignal(index), dropdown.OnChange(change), dropdown.PainterOpt(menuPainter{style: s}),
	), width, primitives.Fixed(rowHeight))
}

// fieldPainter draws text fields that fit into a row.
type fieldPainter struct {
	textfield.DefaultPainter
	style Style
}

func (fieldPainter) ContentPadding() (horizontal, vertical float32) { return 8, 4 }
func (fieldPainter) TextFieldFontSize() float32                     { return rowFont }

func (p fieldPainter) PaintTextField(canvas widget.Canvas, st *textfield.PaintState) {
	c, on := *st, p.style.color("onSurface")
	c.ColorScheme = textfield.TextFieldColorScheme{
		Background: on.WithAlpha(.06), Border: on.WithAlpha(.2), FocusBorder: accent, ErrorBorder: warn, TextColor: on,
		Placeholder: on.WithAlpha(.35), CursorColor: on, DisabledBg: on.WithAlpha(.02), DisabledFg: on.WithAlpha(.3),
		SelectionBg: accent.WithAlpha(.35), ErrorText: warn,
	}
	p.DefaultPainter.PaintTextField(canvas, &c)
	if c.Focused && c.DisplayText == "" { // what it is without a text, as before
		canvas.DrawText(c.Placeholder, c.ContentRect, rowFont, on.WithAlpha(.25), false, widget.TextAlignLeft)
	}
}

// menuPainter draws dropdowns that fit into a row. The open menu is the
// theme's.
type menuPainter struct{ style Style }

// MenuStyle is that of the theme, in the sizes of the inspector.
func (p menuPainter) MenuStyle() dropdown.MenuStyle {
	m := dropdown.DefaultPainter{}.MenuStyle()
	if d, ok := p.style.Look.Dropdown.(dropdown.MenuStyler); ok {
		m = d.MenuStyle()
	}
	m.ItemHeight, m.FontSize, m.Padding, m.Radius = rowHeight, rowFont, 8, 4
	return m
}

// frame draws the border and the arrow.
func (p menuPainter) frame(canvas widget.Canvas, st *dropdown.TriggerPaintState) {
	b, on := st.Bounds, p.style.color("onSurface")
	border := on.WithAlpha(.2)
	if st.Focused || st.Open {
		border = accent
	}
	canvas.DrawRoundRect(b, on.WithAlpha(.06), 4)
	canvas.StrokeRoundRect(b, border, 4, 1)
	x, y := b.Max.X-13, b.Center().Y
	canvas.DrawLine(geometry.Pt(x-4, y-2), geometry.Pt(x, y+2), on.WithAlpha(.6), 1.5)
	canvas.DrawLine(geometry.Pt(x, y+2), geometry.Pt(x+4, y-2), on.WithAlpha(.6), 1.5)
}

func (p menuPainter) PaintTrigger(canvas widget.Canvas, st *dropdown.TriggerPaintState) {
	p.frame(canvas, st)
	b, on := st.Bounds, p.style.color("onSurface")
	fg := on
	if st.SelectedText == unset || st.IsPlaceholder {
		fg = on.WithAlpha(.35)
	}
	text := geometry.Rect{Min: geometry.Pt(b.Min.X+8, b.Min.Y), Max: geometry.Pt(b.Max.X-22, b.Max.Y)}
	canvas.PushClip(text)
	canvas.DrawText(st.SelectedText, text, rowFont, fg, false, widget.TextAlignLeft)
	canvas.PopClip()
}

func (p menuPainter) PaintMenu(canvas widget.Canvas, st *dropdown.MenuPaintState) {
	var theme dropdown.Painter = dropdown.DefaultPainter{}
	if d := p.style.Look.Dropdown; d != nil {
		theme = d
	}
	theme.PaintMenu(canvas, st)
}
