package designer

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/trogonengine/ui/core/button"
	"github.com/trogonengine/ui/core/textfield"
	"github.com/trogonengine/ui/core/treeview"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/primitives"
	"github.com/trogonengine/ui/screen"
	"github.com/trogonengine/ui/state"
	"github.com/trogonengine/ui/widget"
)

// follower is a box that does something when the editor changes, while it
// is in a window.
type follower struct {
	*primitives.BoxWidget
	ed     *Editor
	update func()
	remove func()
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

func (f *follower) Unmount() {
	if f.remove != nil {
		f.remove()
		f.remove = nil
	}
	f.BoxWidget.Unmount()
}

// NewPalette makes the list of what can be added. A click adds it to the
// selected container, or after the selected widget. Looks and effects show
// while a text, a button or one of their effects is selected, and go there.
func NewPalette(ed *Editor, s Style) widget.Widget {
	s = s.withDefaults()
	var shown []Item
	box := primitives.VBox().Gap(4).PaddingXY(12, 8)
	return s.scroll(follow(ed, box, func() {
		items := ed.Items()
		if f := ed.File(); f != nil {
			if to, _ := ed.place(f, true); to == nil {
				items = slices.DeleteFunc(items, func(it Item) bool { return it.Effect })
			}
		}
		if slices.Equal(items, shown) {
			return
		}
		shown = items
		box.ClearChildren()
		looks, effects, widgets := primitives.Grid(2).Gap(4), primitives.Grid(2).Gap(4), primitives.Grid(2).Gap(4)
		for _, it := range items {
			grid := widgets
			if it.Look {
				grid = looks
			} else if it.Effect {
				grid = effects
			}
			grid.AddChild(s.button(it.Name, button.Outlined, func() { _ = ed.Add(it.Text) })) // Message has the error
		}
		if looks.ChildCount() > 0 {
			box.AddChild(s.section("Looks"))
			box.AddChild(looks)
		}
		if effects.ChildCount() > 0 {
			box.AddChild(s.section("Effects"))
			box.AddChild(effects)
			box.AddChild(s.section("Widgets"))
		}
		box.AddChild(widgets)
	}))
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

// NewInspector makes the list of the selected widget's properties.
func NewInspector(ed *Editor, s Style) widget.Widget {
	s = s.withDefaults()
	var rows []row
	var of string // what the rows are for
	box := primitives.VBox().Gap(2).PaddingXY(12, 8).CrossAlign(primitives.CrossAxisStretch)
	return s.scroll(follow(ed, box, func() {
		n := ed.Selected()
		var now string
		var own, common []screen.Prop
		if n != nil {
			own, common = ed.Props(n)
			common = slices.DeleteFunc(common, func(p screen.Prop) bool { return !ed.applies(n, p.Name) })
			now = pathID(ed.selected) + n.Type
			for _, p := range common {
				now += " " + p.Name
			}
		}
		if now != of || n == nil && box.ChildCount() == 0 {
			of, rows = now, nil
			box.ClearChildren()
			if n == nil {
				box.AddChild(s.text("Select a widget to see its properties.", 12))
				return
			}
			box.AddChild(s.text(n.Type, 15).Bold())
			if t := ed.typeOf(n.Type); t != nil && t.IsLook() {
				box.AddChild(s.button("Replace by its effects", button.Outlined, func() { _ = ed.Unfold() })) // Message has the error
			}
			for i, group := range [][]screen.Prop{own, common} {
				if len(group) == 0 {
					continue
				}
				box.AddChild(s.section([]string{"Properties", "Size and place"}[i]))
				for _, p := range group {
					r := s.row(ed, p)
					rows = append(rows, r)
					box.AddChild(r.widget)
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
	placed := parent == nil || parent.Type == typeStack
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

func (s Style) row(ed *Editor, p screen.Prop) row {
	r := row{prop: p}
	label := primitives.Sized(s.text(p.Name, 12).MaxLines(1).Ellipsis(), primitives.Fixed(92), primitives.Hug())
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
		control, r.show = s.choice(ed, p, choices)
	} else {
		control, r.show = s.field(ed, p)
	}
	parts := []widget.Widget{label, primitives.Expanded(control)}
	if p.Kind == screen.KindColor || p.Kind == screen.KindColors {
		swatch := primitives.HBox().Width(16).Height(16).Rounded(3)
		show := r.show
		r.show = func(v screen.Value) {
			show(v)
			swatch.ClearChildren()
			all := v.List
			if v.Kind != screen.List {
				all = []screen.Value{v}
			}
			for _, e := range all {
				c, _ := ed.options.Look.Color(e)
				swatch.AddChild(primitives.Box().Width(16 / float32(len(all))).Height(16).Background(c))
			}
		}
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

// choice makes a menu of words.
func (s Style) choice(ed *Editor, p screen.Prop, choices []string) (widget.Widget, func(screen.Value)) {
	items := append([]string{unset}, choices...)
	index := state.NewSignal(0)
	control := s.menu(primitives.Fill(), index, items, func(i int, word string) {
		v := screen.NameValue(word)
		if i == 0 {
			v = screen.Value{}
		}
		_ = ed.Set(p.Name, v) // Message has the error
	})
	return control, func(v screen.Value) {
		index.Set(max(0, slices.Index(items, v.Text)))
	}
}

// field makes a text field for a value. It applies as the user types, as
// far as what stands there is valid.
func (s Style) field(ed *Editor, p screen.Prop) (widget.Widget, func(screen.Value)) {
	value := state.NewSignal("")
	field := textfield.New(
		textfield.PainterOpt(fieldPainter{style: s}), textfield.ValueSignal(value), textfield.Placeholder(placeholder(p)), textfield.A11yLabel(p.Name+". "+p.Doc),
		textfield.OnChange(func(text string) {
			v, err := readValue(p.Kind, text)
			if err != nil {
				ed.Say(err.Error())
				return
			}
			_ = ed.Set(p.Name, v) // Message has the error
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
