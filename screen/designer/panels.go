package designer

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/core/treeview"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/internal/search"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/screen"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

// follower is a box that does something when the editor changes, while it
// is in a window.
type follower struct {
	*primitives.BoxWidget
	ed     *Editor
	update func()
	remove func()

	focused func(r geometry.Rect) // a widget in it has got the focus; nil is fine
	focus   widget.Widget
}

func follow(ed *Editor, box *primitives.BoxWidget, update func()) *follower {
	f := &follower{BoxWidget: box, ed: ed, update: update}
	f.SetSelf(f)
	update()
	return f
}

func (f *follower) Mount(ctx widget.Context) {
	f.BoxWidget.Mount(ctx)
	f.update()
	f.remove = f.ed.OnChange(f.update)
}

// TickAnimation looks for a new focus before a frame.
func (f *follower) TickAnimation(widget.Context) {
	if f.focused == nil {
		return
	}
	w, r := focusIn(f.BoxWidget, geometry.Point{})
	if w != f.focus {
		if f.focus = w; w != nil {
			f.focused(r)
		}
	}
}

// focusIn returns the widget that has the focus, and where it is.
func focusIn(w widget.Widget, at geometry.Point) (widget.Widget, geometry.Rect) {
	b, ok := w.(interface{ Bounds() geometry.Rect })
	if !ok {
		return nil, geometry.Rect{}
	}
	r := b.Bounds().Translate(at)
	if x, ok := w.(interface{ IsFocused() bool }); ok && x.IsFocused() {
		return w, r
	}
	for _, c := range w.Children() {
		if found, r := focusIn(c, r.Min); found != nil {
			return found, r
		}
	}
	return nil, geometry.Rect{}
}

func (f *follower) Unmount() {
	if f.remove != nil {
		f.remove()
		f.remove = nil
	}
	f.BoxWidget.Unmount()
}

// NewPalette makes the list of what can be added. A click adds it to the
// selected container, or after the selected widget. Effects show while a text, a
// button or one of their effects is selected, and go there. Looks are in the
// inspector. A field above a long list finds in it, and Enter there adds the
// best.
func NewPalette(ed *Editor, s Style) widget.Widget {
	s = s.withDefaults()
	var all, shown []Item
	query := state.NewSignal("")
	list := primitives.VBox().Gap(4).PaddingXY(12, 8)
	find := func() []Item {
		entries := make([]search.Entry, len(all))
		for i, it := range all {
			entries[i] = search.Entry{Label: it.Name, Words: []string{it.Doc}}
		}
		var found []Item
		for _, i := range search.Find(query.Get(), entries) {
			found = append(found, all[i])
		}
		return found
	}
	add := func(it Item) { _ = ed.Add(it.Text) } // Message has the error
	fill := func() {
		items := find()
		if slices.Equal(items, shown) && list.ChildCount() > 0 {
			return
		}
		shown = items
		list.ClearChildren()
		effects, widgets := primitives.Grid(2).Gap(4), primitives.Grid(2).Gap(4)
		for _, it := range items {
			grid := widgets
			if it.Effect {
				grid = effects
			}
			grid.AddChild(s.button(it.Name, button.Outlined, func() { add(it) }))
		}
		if effects.ChildCount() > 0 {
			list.AddChild(s.section("Effects"))
			list.AddChild(effects)
			if widgets.ChildCount() > 0 {
				list.AddChild(s.section("Widgets"))
			}
		}
		if widgets.ChildCount() > 0 {
			list.AddChild(widgets)
		}
		if len(items) == 0 {
			list.AddChild(s.text("Nothing found", rowFont))
		}
	}
	field := primitives.Sized(textfield.New(
		textfield.PainterOpt(fieldPainter{style: s}), textfield.InputTypeOpt(textfield.TypeSearch), textfield.ValueSignal(query),
		textfield.Placeholder("Search"), textfield.A11yLabel("Search in what can be added"),
		textfield.OnChange(func(string) { fill() }),
		textfield.OnSubmit(func(string) {
			if found := find(); len(found) > 0 && query.Get() != "" {
				add(found[0])
			}
		}),
	), primitives.Fill(), primitives.Fixed(rowHeight))
	top := primitives.Box().CrossAlign(primitives.CrossAxisStretch)
	return follow(ed, primitives.VBox(top, primitives.Expanded(s.scroll(list))).CrossAlign(primitives.CrossAxisStretch), func() {
		all = slices.DeleteFunc(ed.Items(), func(it Item) bool { return it.Look })
		if f := ed.File(); f != nil {
			if to, _ := ed.place(f, true); to == nil {
				all = slices.DeleteFunc(all, func(it Item) bool { return it.Effect })
			}
		}
		if long := len(all) > 12; long && top.ChildCount() == 0 {
			top.AddChild(primitives.Box(field).Padding(12).PaddingBottom(0).CrossAlign(primitives.CrossAxisStretch))
		} else if !long && top.ChildCount() > 0 {
			top.ClearChildren()
			query.Set("")
		}
		fill()
	})
}

// NewOutline makes the tree of widgets in the file.
func NewOutline(ed *Editor, s Style) widget.Widget {
	s = s.withDefaults()
	root, selected := state.NewSignal[*treeview.TreeNode](nil), state.NewSignal("")
	o := []treeview.Option{
		treeview.RootSignal(root), treeview.SelectedNodeReadonlySignal(selected), treeview.SelectionModeOpt(treeview.SelectionSingle),
		treeview.PainterOpt(s.Tree), treeview.ItemHeight(24), treeview.IndentWidth(14), treeview.A11yLabel("Structure"),
		treeview.OnSelect(func(n *treeview.TreeNode) {
			if p, ok := n.Data.(screen.Path); ok && ed.File() != nil {
				ed.Select(ed.File().At(p))
			}
		}),
	}
	tree := treeview.New(o...)
	closed := map[string]bool{}
	var text string
	return follow(ed, primitives.Box(primitives.Expanded(tree)), func() {
		if root.Get() != nil && text == ed.Text() {
			selected.Set(pathID(ed.selected))
			return
		}
		text = ed.Text()
		// What was closed stays so.
		var note func(n *treeview.TreeNode)
		note = func(n *treeview.TreeNode) {
			closed[n.ID] = !n.Expanded
			for _, c := range n.Children {
				note(c)
			}
		}
		if r := root.Get(); r != nil {
			note(r)
		}
		var build func(n *screen.Node, p screen.Path) *treeview.TreeNode
		build = func(n *screen.Node, p screen.Path) *treeview.TreeNode {
			id := pathID(p)
			t := &treeview.TreeNode{ID: id, Label: caption(n), Expanded: !closed[id], Data: slices.Clone(p)}
			for i, kid := range n.Kids() {
				t.Children = append(t.Children, build(kid, append(p, i)))
			}
			return t
		}
		if f := ed.File(); f != nil {
			root.Set(build(f.Root, screen.Path{}))
		} else {
			root.Set(&treeview.TreeNode{Label: "(mistakes in the file)"})
		}
		selected.Set(pathID(ed.selected))
	})
}

func pathID(p screen.Path) string {
	if p == nil {
		return ""
	}
	id := "/"
	for _, i := range p {
		id += strconv.Itoa(i) + "/"
	}
	return id
}

// caption tells widgets of the same type apart.
func caption(n *screen.Node) string {
	if id := n.Get("id").Text; id != "" {
		return n.Type + "  " + id
	}
	for _, p := range []string{"text", "textKey", "source", "name", "value"} {
		if v := n.Get(p); v.Kind != screen.NoValue {
			s := []rune(showValue(screen.KindText, v))
			if len(s) > 20 {
				s = append(s[:19], '…')
			}
			return n.Type + "  " + string(s)
		}
	}
	for _, p := range []string{"motion", "entrance", "figure", "color", "colors"} {
		if v := n.Get(p); v.Kind != screen.NoValue {
			return n.Type + "  " + showValue(screen.KindColors, v)
		}
	}
	return n.Type
}

// NewInspector makes the list of the selected widget's properties. A text, a
// button and a look in them also get the section "Look", in which the user
// picks a look and changes its options.
func NewInspector(ed *Editor, s Style) widget.Widget {
	s = s.withDefaults()
	var rows []row
	of := "-" // what the rows are for
	title, body := primitives.VBox(), primitives.VBox().Gap(2).CrossAlign(primitives.CrossAxisStretch)
	look := newLookPanel(ed, s)
	box := primitives.VBox(title, look, body).Gap(2).PaddingXY(12, 8).CrossAlign(primitives.CrossAxisStretch)
	return s.scrollToFocus(follow(ed, box, func() {
		look.update()
		n := ed.Selected()
		var now string
		var own, common []screen.Prop
		if n != nil {
			if own, common = ed.Props(n); n == ed.Look() {
				own = nil // they are in the section
			}
			common = slices.DeleteFunc(common, func(p screen.Prop) bool { return !ed.applies(n, p.Name) })
			now = pathID(ed.selected) + n.Type
			for _, p := range common {
				now += " " + p.Name
			}
		}
		if now != of {
			of, rows = now, nil
			title.ClearChildren()
			body.ClearChildren()
			if n == nil {
				title.AddChild(s.text("Select a widget to see its properties.", 12))
				return
			}
			title.AddChild(s.text(n.Type, 15).Bold())
			for i, group := range [][]screen.Prop{own, common} {
				if len(group) == 0 {
					continue
				}
				body.AddChild(s.section([]string{"Properties", "Size and place"}[i]))
				for _, p := range group {
					r := s.row(ed, p, func(v screen.Value) error { return ed.Set(p.Name, v) })
					rows = append(rows, r)
					body.AddChild(r.widget)
				}
			}
		}
		for _, r := range rows {
			r.show(n.Get(r.prop.Name))
		}
	}))
}

// applies reports whether a property means something for a node, so that the
// inspector offers only those and what is set anyway.
func (e *Editor) applies(n *screen.Node, prop string) bool {
	if n.Get(prop).Kind != screen.NoValue {
		return true
	}
	parent, _ := e.file.Parent(n)
	placed := parent == nil || parent.Type == "Stack"
	switch prop {
	case "anchor":
		return placed
	case "x", "y":
		return placed && (parent != nil || n.Get("anchor").Kind != screen.NoValue)
	case "weight":
		return n.Get("width").Text == "fill" || n.Get("height").Text == "fill"
	}
	return true
}

// row is a property in the inspector.
type row struct {
	prop   screen.Prop
	widget widget.Widget
	show   func(v screen.Value)
}

const unset = "default"

// row makes the controls of a property, which set it with change.
func (s Style) row(ed *Editor, p screen.Prop, change func(v screen.Value) error) row {
	r := row{prop: p}
	label := s.label(p.Name)
	var choices []string
	names := func(styles []string) []string { slices.Sort(styles); return styles }
	switch {
	case p.Kind == screen.KindChoice:
		choices = p.Choices
	case p.Kind == screen.KindBool && !p.Live:
		choices = []string{"true", "false"}
	case p.Kind == screen.KindTextStyle:
		choices = names(keys(ed.options.Look.Text))
	case p.Kind == screen.KindBoxStyle:
		choices = names(keys(ed.options.Look.Box))
	}
	var control widget.Widget
	if choices != nil {
		control, r.show = s.choice(append([]string{unset}, choices...), change)
	} else {
		control, r.show = s.field(ed, p, placeholder(p), change)
	}
	parts := []widget.Widget{label, primitives.Expanded(control)}
	if p.Kind == screen.KindColor || p.Kind == screen.KindColors {
		swatch, colors := swatch(ed)
		show := r.show
		r.show = func(v screen.Value) { show(v); colors(v) }
		parts = append(parts, swatch)
	}
	r.widget = primitives.HBox(parts...).Gap(6).CrossAlign(primitives.CrossAxisCenter)
	return r
}

func keys[V any](m map[string]V) []string {
	all := make([]string, 0, len(m))
	for k := range m {
		all = append(all, k)
	}
	return all
}

func (s Style) label(text string) widget.Widget {
	return primitives.Sized(s.text(text, rowFont).MaxLines(1).Ellipsis(), primitives.Fixed(84), primitives.Hug())
}

// swatch shows the colors of a value.
func swatch(ed *Editor) (widget.Widget, func(v screen.Value)) {
	box := primitives.HBox().Width(16).Height(16).Rounded(3)
	return box, func(v screen.Value) {
		box.ClearChildren()
		all := v.List
		if v.Kind != screen.List {
			all = []screen.Value{v}
		}
		for _, e := range all {
			c, _ := ed.options.Look.Color(e)
			box.AddChild(primitives.Box().Width(16 / float32(len(all))).Height(16).Background(c))
		}
	}
}

// choice makes a menu of words. One that is [unset] takes the property away.
func (s Style) choice(items []string, change func(v screen.Value) error) (widget.Widget, func(screen.Value)) {
	index := state.NewSignal(0)
	control := s.menu(primitives.Fill(), index, items, func(_ int, word string) {
		v := screen.NameValue(word)
		if word == unset {
			v = screen.Value{}
		}
		_ = change(v) // Message has the error
	})
	return control, func(v screen.Value) {
		index.Set(max(0, slices.Index(items, v.Text)))
	}
}

// field makes a text field for a value. It applies as the user types, as
// far as what stands there is valid.
func (s Style) field(ed *Editor, p screen.Prop, hint string, change func(v screen.Value) error) (widget.Widget, func(screen.Value)) {
	value := state.NewSignal("")
	field := textfield.New(
		textfield.PainterOpt(fieldPainter{style: s}), textfield.ValueSignal(value), textfield.Placeholder(hint), textfield.A11yLabel(p.Name+". "+p.Doc),
		textfield.OnChange(func(text string) {
			v, err := readValue(p.Kind, text)
			if err != nil {
				ed.Say(err.Error())
				return
			}
			_ = change(v) // Message has the error
		}),
	)
	var shown string
	return primitives.Sized(field, primitives.Fill(), primitives.Fixed(rowHeight)), func(v screen.Value) {
		// While the user types "0.", the value is 0, and the point stays. So
		// does "#ff", which is no color yet, and leaves the file as it is.
		was := shown
		shown = v.String()
		if now, err := readValue(p.Kind, value.Get()); field.IsFocused() && (err != nil || now.String() == shown || was == shown) {
			return
		}
		if text := showValue(p.Kind, v); text != value.Get() {
			value.Set(text)
		}
	}
}

func placeholder(p screen.Prop) string {
	switch p.Kind {
	case screen.KindSize:
		return "fill, hug or 120"
	case screen.KindColor:
		return "primary or #f80"
	case screen.KindSides:
		return "8 or 8, 16"
	case screen.KindNumbers:
		return "0, 0.5, 1"
	case screen.KindColors:
		return "#fff, #f80"
	case screen.KindTexts:
		return "One, Two"
	case screen.KindAction:
		return "app.save"
	case screen.KindText:
		if p.Live {
			return "text or {value}"
		}
		return ""
	case screen.KindNumber, screen.KindBool, screen.KindAny:
		if p.Live {
			return "value"
		}
	}
	return ""
}

// NewStatus makes the line that says what is wrong: why the last change was
// refused, the mistakes in the file, or what does not fit.
func NewStatus(ed *Editor, s Style) widget.Widget {
	s = s.withDefaults()
	line := state.NewSignal("")
	text := s.text("", 12).MaxLines(2).Ellipsis().ContentSignal(line)
	return follow(ed, primitives.Box(text).PaddingXY(12, 6), func() {
		said, fine := "", false
		switch problems := ed.Problems(); {
		case ed.Message() != "":
			said = ed.Message()
		case ed.Err() != nil:
			said = ed.Err().Error()
		case len(problems) > 0:
			said = caption(problems[0].Node) + " " + problems[0].Text
			if len(problems) > 1 {
				said += fmt.Sprintf(", and %d more", len(problems)-1)
			}
		default:
			said, fine = "Everything fits", true
		}
		line.Set(strings.ReplaceAll(said, "\n", "   "))
		if fine {
			text.Color(s.color("onSurface"))
		} else {
			text.Color(warn)
		}
	})
}

// Sizes are the windows that the toolbar offers.
var Sizes = []struct {
	Name string
	Size geometry.Size
}{
	{"1280 × 720", geometry.Sz(1280, 720)}, {"1920 × 1080", geometry.Sz(1920, 1080)}, {"2560 × 1080 wide", geometry.Sz(2560, 1080)},
	{"1280 × 800 handheld", geometry.Sz(1280, 800)}, {"1024 × 768", geometry.Sz(1024, 768)}, {"800 × 600", geometry.Sz(800, 600)},
	{"480 × 640 panel", geometry.Sz(480, 640)}, {"390 × 844 phone", geometry.Sz(390, 844)},
}

// NewToolbar makes the row of commands. save is nil if the program has its
// own buttons for Save, Undo and Redo.
func NewToolbar(ed *Editor, canvas *Canvas, s Style, save func()) widget.Widget {
	s = s.withDefaults()
	var all []*primitives.BoxWidget
	group := func(w ...widget.Widget) {
		all = append(all, primitives.HBox(w...).Gap(2).CrossAlign(primitives.CrossAxisCenter))
	}
	tool := func(text string, do func()) widget.Widget { return s.button(text, button.TextOnly, do) }
	run := func(do func() error) func() { return func() { _ = do() } } // Message has the error
	if save != nil {
		group(s.button("Save", button.Tonal, save))
		group(tool("Undo", ed.Undo), tool("Redo", ed.Redo))
	}
	group(tool("Up", run(func() error { return ed.Shift(-1) })), tool("Down", run(func() error { return ed.Shift(1) })))
	group(tool("In a row", run(func() error { return ed.Wrap("Row") })), tool("In a column", run(func() error { return ed.Wrap("Column") })),
		tool("Unwrap", run(ed.Unwrap)))
	group(tool("Duplicate", run(ed.Duplicate)), tool("Delete", run(ed.Delete)))

	size, zoom := state.NewSignal(0), state.NewSignal(0)
	names := make([]string, len(Sizes))
	for i, x := range Sizes {
		names[i] = x.Name
	}
	scales := []float32{0, .5, 1, 2}
	group(s.menu(primitives.Fixed(160), size, names, func(i int, _ string) { ed.SetSize(Sizes[i].Size) }),
		s.menu(primitives.Fixed(80), zoom, []string{"Fit", "50%", "100%", "200%"}, func(i int, _ string) { canvas.SetZoom(scales[i]) }))

	parts := make([]widget.Widget, len(all))
	for i := range all {
		parts[i] = all[i]
	}
	bar := primitives.HBox(parts...).Gap(12).PaddingXY(8, 4).CrossAlign(primitives.CrossAxisCenter).Wrap(true)
	return follow(ed, bar, func() {
		size.Set(slices.IndexFunc(Sizes, func(x struct {
			Name string
			Size geometry.Size
		}) bool {
			return x.Size == ed.Size()
		}))
	})
}

// New puts the whole editor together. save may be nil, see [NewToolbar].
// Programs with panels of their own can place the parts themselves.
func New(ed *Editor, s Style, save func()) *Designer {
	s = s.withDefaults()
	canvas := NewCanvas(ed)
	canvas.OnSave = save
	surface := s.color("surface")
	side := func(width float32, parts ...widget.Widget) widget.Widget {
		return primitives.Sized(primitives.VBox(parts...).Background(surface).CrossAlign(primitives.CrossAxisStretch), primitives.Fixed(width), primitives.Fill())
	}
	bar := func(w widget.Widget) widget.Widget {
		return primitives.Sized(primitives.Box(w).Background(surface).CrossAlign(primitives.CrossAxisStretch), primitives.Fill(), primitives.Hug())
	}
	d := &Designer{ed: ed, canvas: canvas, BoxWidget: primitives.VBox(
		bar(NewToolbar(ed, canvas, s, save)),
		primitives.Expanded(primitives.HBox(
			side(230,
				s.heading("Add"), primitives.Sized(NewPalette(ed, s), primitives.Fill(), primitives.Fill().Weight(2)),
				s.heading("Structure"), primitives.Sized(NewOutline(ed, s), primitives.Fill(), primitives.Fill().Weight(3))),
			primitives.Expanded(canvas),
			side(300, s.heading("Inspector"), primitives.Sized(NewInspector(ed, s), primitives.Fill(), primitives.Fill())),
		).Gap(1)),
		bar(NewStatus(ed, s)),
	).Gap(1).Background(s.color("surfaceVariant"))}
	d.SetSelf(d)
	return d
}
