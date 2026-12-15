package designer

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/checkbox"
	"github.com/gogpu/ui/core/dropdown"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/screen"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/textfx/looks"
	"github.com/gogpu/ui/widget"
)

// lookPanel is the section "Look" of the inspector: the looks to choose from,
// and the presets and options of the chosen one.
type lookPanel struct {
	*primitives.BoxWidget

	ed       *Editor
	s        Style
	previews previews
	ctx      widget.Context // of the last frame

	items   []Item // that the picker offers
	picked  state.Signal[int]
	presets state.Signal[int]
	picker  widget.Widget

	// What the parts are made for. They stay while it is the same, so that they
	// keep the focus.
	pickerOf, presetOf, optionsOf, buttonsOf string

	pick, preset, options, buttons, save *primitives.BoxWidget
	rows                                 []row

	saving bool // whether a name is asked for
	why    state.Signal[string]
}

func newLookPanel(ed *Editor, s Style) *lookPanel {
	part := func() *primitives.BoxWidget {
		return primitives.VBox().Gap(4).CrossAlign(primitives.CrossAxisStretch)
	}
	p := &lookPanel{ed: ed, s: s, previews: previews{ed: ed}, picked: state.NewSignal(-1), presets: state.NewSignal(0), why: state.NewSignal(""),
		pick: part(), preset: part(), options: part(), buttons: part(), save: part()}
	p.BoxWidget = primitives.VBox(p.pick, p.preset, p.options, p.buttons, p.save).Gap(4).CrossAlign(primitives.CrossAxisStretch)
	p.SetSelf(p)
	return p
}

// Draw keeps the context, for the pictures of the previews.
func (p *lookPanel) Draw(ctx widget.Context, canvas widget.Canvas) {
	p.ctx = ctx
	p.BoxWidget.Draw(ctx, canvas)
}

// Event lets Escape leave the name for a new look.
func (p *lookPanel) Event(ctx widget.Context, e event.Event) bool {
	if p.BoxWidget.Event(ctx, e) {
		return true
	}
	if k, ok := e.(*event.KeyEvent); ok && p.saving && k.KeyType != event.KeyRelease && k.Key == event.KeyEscape {
		p.ask(false)
		return true
	}
	return false
}

// update shows the look of what is selected.
func (p *lookPanel) update() {
	text, look := p.ed.lookPlace()
	if text == nil && look == nil {
		for _, part := range []*primitives.BoxWidget{p.pick, p.preset, p.options, p.buttons, p.save} {
			part.ClearChildren()
		}
		p.pickerOf, p.presetOf, p.optionsOf, p.buttonsOf, p.saving, p.rows, p.picker = "", "", "", "", false, nil, nil
		return
	}
	p.previews.begin(text)
	// The forms may have changed if something was loaded.
	if of := fmt.Sprint(p.ed.loads, text == nil); of != p.pickerOf {
		p.previews.kept = map[string]*preview{}
		items := p.ed.looks()
		if text != nil {
			items = slices.Insert(items, 0, Item{})
		}
		if p.pickerOf = of; p.picker == nil || !slices.Equal(items, p.items) {
			p.items = items
			p.makePicker()
		}
	}
	name := ""
	if look != nil {
		name = look.Type
	}
	p.picked.Set(slices.IndexFunc(p.items, func(it Item) bool { return it.Name == name }))

	var k *looks.Look
	if look != nil {
		if t := p.ed.typeOf(look.Type); t != nil {
			k = t.TextLook()
		}
	}
	p.showPresets(k, look)
	p.showOptions(k, look)
	p.showButtons(k, look)
}

const lookHeight = 44 // of a look in a menu

// makePicker makes the menu of all looks.
func (p *lookPanel) makePicker() {
	defs := make([]dropdown.ItemDef, len(p.items))
	for i, it := range p.items {
		defs[i] = dropdown.ItemDef{Value: it.Name, Label: it.Name, Group: it.Group, Keywords: []string{it.Tags}}
		if it.Name == "" {
			defs[i].Value, defs[i].Label = "None", "None"
		}
	}
	current := func() (string, *screen.Node) {
		look := p.ed.Look()
		if look == nil {
			return "None", nil
		}
		return look.Type, look
	}
	p.picker = dropdown.New(
		dropdown.ItemDefs(defs), dropdown.SelectedSignal(p.picked), dropdown.Searchable(true), dropdown.SearchPlaceholder("Search looks"),
		dropdown.NoMatches("No look is called so"), dropdown.MaxVisibleItems(9), dropdown.A11yHint("Look of the text"),
		dropdown.Placeholder("None"), dropdown.PainterOpt(lookPainter{menuPainter{p.s}, p, current}),
		dropdown.PaintItem(lookHeight, func(ctx widget.Context, canvas widget.Canvas, st *dropdown.ItemPaintState) {
			it := p.items[st.Index]
			p.paint(ctx, canvas, st, it.Name, it.Group, "look "+it.Name, func() *screen.Node {
				if f, err := screen.Parse("", it.Text); err == nil {
					return f.Root
				}
				return nil
			})
		}),
		dropdown.OnHighlight(func(i int, _ string) {
			if i < 0 || i == p.picked.Get() {
				p.ed.endPreview()
			} else if change, err := p.ed.withLook(p.items[i].Name); err == nil {
				p.ed.preview(change)
			}
		}),
		dropdown.OnChange(func(i int, _ string) { _ = p.ed.SetLook(p.items[i].Name) }), // Message has the error
	)
	p.pick.ClearChildren()
	p.pick.AddChild(p.s.section("Look"))
	p.pick.AddChild(primitives.Sized(p.picker, primitives.Fill(), primitives.Fixed(lookHeight)))
}

// paint draws an item of a menu: a preview, a name and a smaller text.
func (p *lookPanel) paint(ctx widget.Context, canvas widget.Canvas, st *dropdown.ItemPaintState, name, more, key string, look func() *screen.Node) {
	if name == "" {
		canvas.DrawText("None", st.Bounds.Inset(geometry.Insets{Left: 8}), rowFont, st.Style.Colors.TextColor, false, widget.TextAlignLeft)
		return
	}
	if p.paintLook(ctx, canvas, st.Bounds.Inset(geometry.Insets{Left: 6, Right: 6, Top: 3, Bottom: 3}), name, more, key, look, st.Highlighted) {
		st.Animate()
	}
}

func (p *lookPanel) paintLook(ctx widget.Context, canvas widget.Canvas, b geometry.Rect, name, more, key string, look func() *screen.Node, moves bool) (again bool) {
	on := p.s.color("onSurface")
	picture := geometry.NewRect(b.Min.X, b.Min.Y, float32(int(b.Width()*.58)), b.Height())
	again = p.previews.draw(ctx, canvas, picture, key, look, moves)
	words := geometry.Rect{Min: geometry.Pt(picture.Max.X+8, b.Min.Y), Max: b.Max}
	canvas.PushClip(words)
	if more != "" {
		mid := b.Center().Y
		canvas.DrawText(more, geometry.Rect{Min: geometry.Pt(words.Min.X, mid), Max: geometry.Pt(words.Max.X, mid+14)}, 10, on.WithAlpha(.55), false, widget.TextAlignLeft)
		words.Max.Y = mid + 1
		words.Min.Y = mid - 16
	}
	canvas.DrawText(name, words, rowFont, on, false, widget.TextAlignLeft)
	canvas.PopClip()
	return again
}

// lookPainter draws a closed menu with a preview of what is chosen.
type lookPainter struct {
	menuPainter
	panel *lookPanel
	// current returns the name and the look that the text has now.
	current func() (string, *screen.Node)
}

func (l lookPainter) PaintTrigger(canvas widget.Canvas, st *dropdown.TriggerPaintState) {
	p := l.panel
	name, look := l.current()
	if look == nil || p.ctx == nil {
		l.menuPainter.PaintTrigger(canvas, st)
		return
	}
	l.frame(canvas, st)
	b := st.Bounds.Inset(geometry.Insets{Left: 5, Right: 22, Top: 5, Bottom: 5})
	key := "now " + look.String()
	for k := range p.previews.kept { // the settings before
		if k != key && strings.HasPrefix(k, "now ") {
			delete(p.previews.kept, k)
		}
	}
	if p.paintLook(p.ctx, canvas, b, name, "", key, func() *screen.Node { return look }, false) {
		p.SetNeedsRedraw(true)
	}
}

// showPresets makes the menu of the presets, if the look has several.
func (p *lookPanel) showPresets(k *looks.Look, look *screen.Node) {
	of := ""
	if k != nil && len(k.Presets) > 1 {
		of = k.Name
		p.presets.Set(max(0, slices.IndexFunc(k.Presets, func(x looks.Preset) bool { return x.Name == look.Get("preset").Text })))
	}
	if of == p.presetOf {
		return
	}
	p.presetOf = of
	p.preset.ClearChildren()
	if of == "" {
		return
	}
	defs := make([]dropdown.ItemDef, len(k.Presets))
	for i, x := range k.Presets {
		defs[i] = dropdown.ItemDef{Value: x.Name, Label: x.Name, Keywords: []string{x.Doc}}
	}
	with := func(i int) func(n *screen.Node) {
		return func(n *screen.Node) { usePreset(k, n, k.Presets[i].Name) }
	}
	menu := dropdown.New(
		dropdown.ItemDefs(defs), dropdown.SelectedSignal(p.presets), dropdown.Searchable(len(defs) > 8), dropdown.SearchPlaceholder("Search presets"),
		dropdown.A11yHint("Preset of "+k.Name), dropdown.PainterOpt(presetPainter{menuPainter{p.s}}),
		dropdown.PaintItem(lookHeight, func(ctx widget.Context, canvas widget.Canvas, st *dropdown.ItemPaintState) {
			p.paint(ctx, canvas, st, st.Item.Value, "", "preset "+k.Name+" "+st.Item.Value, func() *screen.Node {
				n := &screen.Node{Type: k.Name, OneLine: true}
				with(st.Index)(n)
				return n
			})
		}),
		dropdown.OnHighlight(func(i int, _ string) {
			look := p.ed.Look()
			if i < 0 || look == nil {
				p.ed.endPreview()
				return
			}
			at, _ := p.ed.file.PathOf(look)
			p.ed.preview(func(f *screen.File) *screen.Node { with(i)(f.At(at)); return nil })
		}),
		dropdown.OnChange(func(i int, _ string) { _ = p.ed.changeLook("", with(i)) }), // Message has the error
	)
	p.preset.AddChild(primitives.Sized(menu, primitives.Fill(), primitives.Fixed(rowHeight)))
}

// presetPainter has the label in the closed menu, so that the open one is as
// wide as the panel and the names fit beside the previews.
type presetPainter struct{ menuPainter }

func (p presetPainter) PaintTrigger(canvas widget.Canvas, st *dropdown.TriggerPaintState) {
	p.frame(canvas, st)
	on := p.style.color("onSurface")
	text := st.Bounds.Inset(geometry.Insets{Left: 8, Right: 22})
	canvas.PushClip(text)
	canvas.DrawText("preset", text, rowFont, on.WithAlpha(.55), false, widget.TextAlignLeft)
	text.Min.X += 48
	canvas.DrawText(st.SelectedText, text, rowFont, on, false, widget.TextAlignLeft)
	canvas.PopClip()
}

// showOptions makes a row for each option, and shows the values.
func (p *lookPanel) showOptions(k *looks.Look, look *screen.Node) {
	of := ""
	var own []screen.Prop
	if look != nil {
		own, _ = p.ed.Props(look)
		of = look.Type + " " + look.Get("preset").Text
		for _, prop := range own { // a form may have others after a change
			of += " " + prop.Name
		}
	}
	if of != p.optionsOf {
		p.optionsOf, p.rows = of, nil
		p.options.ClearChildren()
		if k != nil {
			for _, o := range append(slices.Clone(k.Options), scaleOption) {
				p.rows = append(p.rows, p.option(k, look, o))
			}
		} else {
			for _, prop := range own {
				p.rows = append(p.rows, p.s.row(p.ed, prop, func(v screen.Value) error { return p.ed.setOption("look "+prop.Name, prop.Name, v) }))
			}
		}
		for _, r := range p.rows {
			p.options.AddChild(r.widget)
		}
	}
	for _, r := range p.rows {
		r.show(look.Get(r.prop.Name))
	}
}

// option makes the controls of an option.
func (p *lookPanel) option(k *looks.Look, look *screen.Node, o looks.Option) row {
	ed, s := p.ed, p.s
	_, def, _ := ed.option(look, o.Name) // the rows are made again for another preset
	hint := showValue(screen.KindColor, optionValue(def))
	prop := screen.Prop{Name: o.Name, Doc: o.Doc}
	change := func(merge string) func(v screen.Value) error {
		return func(v screen.Value) error { return ed.setOption(merge+o.Name, o.Name, v) }
	}
	var control, beside, focus widget.Widget
	var show, typed func(v screen.Value) // what is in effect, and what is set
	switch o.Kind {
	case looks.Number:
		prop.Kind, prop.Live = screen.KindNumber, true
		control, typed = s.field(ed, prop, hint, change("look "))
		beside, show = s.slider(o, func(v float32) { _ = change("slide ")(optionValue(v)) }, ed.EndMerge) // Message has the error
	case looks.Color:
		prop.Kind, prop.Live = screen.KindColor, true
		control, typed = s.field(ed, prop, hint, change("look "))
		beside, show = swatch(ed)
	case looks.Switch:
		on := state.NewSignal(false)
		control = checkbox.New(checkbox.LabelOpt(o.Name), checkbox.A11yHint(o.Doc), checkbox.CheckedSignal(on), checkbox.PainterOpt(switchPainter{s}),
			checkbox.OnToggle(func(on bool) { _ = change("look ")(optionValue(on)) })) // Message has the error
		show = func(v screen.Value) { on.Set(v.Text == "true") }
	case looks.Choice:
		control, show = s.choice(o.Choices, change("look "))
	}
	focus = control
	if z, ok := control.(*primitives.SizedWidget); ok {
		focus = z.Children()[0]
	}

	// The button that takes a setting back keeps its place.
	back := primitives.HBox()
	place := primitives.Sized(back, primitives.Fixed(18), primitives.Fixed(rowHeight))
	reset := button.New(button.Text("Reset "+o.Name), button.PainterOpt(resetPainter{s}), button.OnClick(func() {
		ed.EndMerge()
		_ = change("")(screen.Value{}) // Message has the error
		if p.ctx != nil {
			p.ctx.RequestFocus(focus)
		}
	}))
	resetAt := primitives.Sized(reset, primitives.Fixed(18), primitives.Fixed(rowHeight))

	line := func(label widget.Widget, parts ...widget.Widget) *primitives.BoxWidget {
		return primitives.HBox(append(append([]widget.Widget{label}, parts...), place)...).Gap(6).CrossAlign(primitives.CrossAxisCenter)
	}
	name := primitives.Expanded(s.text(o.Name, rowFont).MaxLines(1).Ellipsis())
	var whole widget.Widget
	switch o.Kind {
	case looks.Number: // the slider gets the whole width
		whole = primitives.VBox(line(name, primitives.Sized(control, primitives.Fixed(58), primitives.Fixed(rowHeight))), beside).CrossAlign(primitives.CrossAxisStretch)
	case looks.Color:
		whole = line(s.label(o.Name), primitives.Expanded(control), beside)
	case looks.Switch:
		whole = line(name, primitives.Sized(control, primitives.Fixed(switchWidth), primitives.Fixed(rowHeight)))
	default:
		whole = line(s.label(o.Name), primitives.Expanded(control))
	}
	return row{prop: prop, widget: whole, show: func(v screen.Value) {
		if typed != nil {
			typed(v)
		}
		if isSet := v.Kind != screen.NoValue; isSet != (back.ChildCount() > 0) {
			if back.ClearChildren(); isSet {
				back.AddChild(resetAt)
			}
		}
		if v.Kind == screen.NoValue {
			v = optionValue(def)
		}
		show(v)
	}}
}

// slider makes a slider for a number. done runs when it is let go.
func (s Style) slider(o looks.Option, change func(v float32), done func()) (widget.Widget, func(v screen.Value)) {
	value, bound := state.NewSignal(o.Min), state.NewSignal(false)
	w := slider.New(slider.Min(o.Min), slider.Max(o.Max), slider.Step(sliderStep(o.Max-o.Min)), slider.ValueSignal(value), slider.DisabledSignal(bound),
		slider.A11yHint(o.Name+". "+o.Doc), slider.PainterOpt(sliderPainter{s}),
		slider.OnChange(change), slider.OnCommit(func(float32) { done() }))
	return primitives.Sized(w, primitives.Fill(), primitives.Fixed(18)), func(v screen.Value) {
		bound.Set(v.Kind != screen.Number) // it follows the program
		if v.Kind == screen.Number {
			value.Set(min(max(float32(v.Num()), o.Min), o.Max))
		}
	}
}

// sliderStep returns a round step, of which a range has at least a hundred.
func sliderStep(length float32) float32 {
	if length <= 0 {
		return 0
	}
	ten := math.Pow(10, math.Floor(math.Log10(float64(length)/100)))
	for _, k := range []float64{5, 2} {
		if float64(length)/(k*ten) >= 99.9 {
			return float32(k * ten)
		}
	}
	return float32(ten)
}

// showButtons shows what can be done with the whole look.
func (p *lookPanel) showButtons(k *looks.Look, look *screen.Node) {
	if look == nil && p.saving {
		p.saving = false
		p.save.ClearChildren()
	}
	changed := k != nil && slices.ContainsFunc(k.Options, func(o looks.Option) bool { return look.Get(o.Name).Kind != screen.NoValue })
	of := fmt.Sprint(look != nil, k != nil, changed, p.ed.WriteFile != nil && !p.saving)
	if of == p.buttonsOf {
		return
	}
	p.buttonsOf = of
	p.buttons.ClearChildren()
	if look == nil {
		return
	}
	row := primitives.HBox().Gap(4).Wrap(true)
	add := func(text string, do func()) { row.AddChild(p.s.button(text, button.Outlined, do)) }
	if changed {
		add("Reset all", func() {
			// This button goes away.
			if p.ctx != nil {
				p.ctx.RequestFocus(p.picker)
			}
			_ = p.ed.changeLook("", func(n *screen.Node) { usePreset(k, n, n.Get("preset").Text) }) // Message has the error
		})
	}
	if p.ed.WriteFile != nil && !p.saving {
		add("Save as a look", func() { p.ask(true) })
	}
	if k != nil {
		add("Replace by its effects", func() { _ = p.ed.Unfold() })
	}
	if row.ChildCount() > 0 {
		p.buttons.AddChild(primitives.Box(row).PaddingTop(4))
	}
}

// ask shows or hides the field for the name of a new look.
func (p *lookPanel) ask(on bool) {
	if on == p.saving {
		return
	}
	p.saving = on
	p.save.ClearChildren()
	p.why.Set("")
	defer p.update()
	if !on {
		return
	}
	look := p.ed.Look()
	name := state.NewSignal(p.ed.freeName("My" + look.Type))
	save := func() {
		if err := p.ed.SaveLook(name.Get()); err != nil {
			p.why.Set(err.Error())
			return
		}
		p.ask(false)
	}
	field := textfield.New(textfield.PainterOpt(fieldPainter{style: p.s}), textfield.ValueSignal(name), textfield.Placeholder("MyGold"),
		textfield.A11yLabel("Name of the new look"), textfield.OnSubmit(func(string) { save() }), textfield.OnChange(func(string) { p.why.Set("") }))
	p.save.AddChild(p.s.section("Save as a look"))
	p.save.AddChild(primitives.Sized(field, primitives.Fill(), primitives.Fixed(rowHeight)))
	p.save.AddChild(p.s.text("", 11).Color(warn).ContentSignal(p.why))
	p.save.AddChild(primitives.HBox(p.s.button("Save", button.Tonal, save), p.s.button("Cancel", button.TextOnly, func() { p.ask(false) })).Gap(4))
	if p.ctx != nil {
		p.ctx.RequestFocus(field)
	}
}

// resetPainter draws an arrow that goes back.
type resetPainter struct{ style Style }

func (resetPainter) ButtonHeight(button.Size) float32         { return rowHeight }
func (resetPainter) ButtonPadding(button.Size) (x, y float32) { return 0, 0 }
func (resetPainter) ButtonFontSize(button.Size) float32       { return rowFont }
func (resetPainter) ButtonRadius() float32                    { return 4 }
func (p resetPainter) PaintButton(canvas widget.Canvas, st button.PaintState) {
	on := p.style.color("onSurface")
	if st.Hovered || st.Pressed {
		canvas.DrawRoundRect(st.Bounds, on.WithAlpha(.1), 4)
	}
	if st.Focused {
		canvas.StrokeRoundRect(st.Bounds, accent, 4, 1.5)
	}
	c, r := st.Bounds.Center(), float32(4.5)
	canvas.StrokeArc(c, r, -math.Pi*.75, math.Pi*1.5, on.WithAlpha(.8), 1.5)
	tip := c.Add(geometry.Pt(-r*.71, -r*.71))
	canvas.DrawLine(tip, tip.Add(geometry.Pt(0, -3.5)), on.WithAlpha(.8), 1.5)
	canvas.DrawLine(tip, tip.Add(geometry.Pt(3.5, 0)), on.WithAlpha(.8), 1.5)
}

const switchWidth = 32

// switchPainter draws a checkbox as a switch that fits into a row. Its label
// stands before it.
type switchPainter struct{ style Style }

func (switchPainter) CheckboxBoxSize() float32  { return rowHeight }
func (switchPainter) CheckboxLabelGap() float32 { return 0 }
func (switchPainter) CheckboxFontSize() float32 { return rowFont }

func (p switchPainter) PaintCheckbox(canvas widget.Canvas, st checkbox.PaintState) {
	on := p.style.color("onSurface")
	b := geometry.NewRect(st.Bounds.Min.X+1, st.Bounds.Center().Y-8, switchWidth-2, 16)
	back, x := on.WithAlpha(.2), b.Min.X+8
	if st.Checked {
		back, x = accent, b.Max.X-8
	}
	if st.Hovered {
		back = back.WithAlpha(min(1, back.A+.1))
	}
	canvas.DrawRoundRect(b, back, 8)
	canvas.DrawCircle(geometry.Pt(x, b.Center().Y), 5.5, widget.ColorWhite)
	if st.Focused {
		canvas.StrokeRoundRect(b.Expand(1.5), accent, 9.5, 1)
	}
}

// sliderPainter draws a slider that fits into a row.
type sliderPainter struct{ style Style }

func (sliderPainter) SliderThumbRadius() float32 { return 6 }
func (sliderPainter) SliderTrackHeight() float32 { return 3 }

func (p sliderPainter) PaintSlider(canvas widget.Canvas, st slider.PaintState) {
	on := p.style.color("onSurface")
	fill, knob := accent, widget.ColorWhite
	if st.Disabled {
		fill, knob = on.WithAlpha(.2), on.WithAlpha(.3)
	}
	const r = 6
	y, from, to := st.Bounds.Center().Y, st.Bounds.Min.X+r, st.Bounds.Max.X-r
	x := from + (to-from)*st.Progress
	canvas.DrawRoundRect(geometry.NewRect(from, y-1.5, to-from, 3), on.WithAlpha(.2), 1.5)
	canvas.DrawRoundRect(geometry.NewRect(from, y-1.5, x-from, 3), fill, 1.5)
	if st.Focused || st.Dragging {
		canvas.DrawCircle(geometry.Pt(x, y), r+2, accent.WithAlpha(.4))
	}
	canvas.DrawCircle(geometry.Pt(x, y), r-.5, knob)
}
