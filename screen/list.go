package screen

import (
	"maps"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/trogonengine/ui/primitives"
	"github.com/trogonengine/ui/state"
	"github.com/trogonengine/ui/widget"
)

// Items are the rows of a List: for each, its values and actions by name.
// The widget in the List uses them as item.name. Give the program's value
// either these or a signal of them, and set the signal to show others.
type Items = []map[string]any

// itemPrefix starts the names that belong to a row of a List.
const itemPrefix = "item."

func itemsSignal(v any) (state.ReadonlySignal[Items], bool) {
	switch v := v.(type) {
	case state.ReadonlySignal[Items]:
		return v, true
	case Items:
		return state.NewSignal(v).AsReadonly(), true
	}
	return nil, false
}

// value returns what the program has for a name, in the row of a List that
// the name is used in. loose is whether one that is missing is no mistake.
func (b *builder) value(v bound) (data any, ok, loose bool) {
	name, item := strings.CutPrefix(v.Text, itemPrefix)
	if item && v.in != nil && v.in.item != nil {
		data, ok = v.in.item[name]
		return data, ok, b.Data.Preview || v.in.loose
	}
	data, ok = b.Data.Values[v.Text]
	return data, ok, b.Data.Preview
}

// action is like value.
func (b *builder) action(v bound) (do func(), ok, loose bool) {
	if item, found := strings.CutPrefix(v.Text, itemPrefix); found && v.in != nil && v.in.item != nil {
		do, ok = v.in.item[item].(func())
		return do, ok, b.Data.Preview || v.in.loose
	}
	do, ok = b.Data.Actions[v.Text]
	return do, ok, b.Data.Preview
}

// names returns the names of values or of actions, to suggest one.
func (b *builder) names(v bound, actions bool) []string {
	var all []string
	if v.in != nil {
		for name, x := range v.in.item {
			if _, ok := x.(func()); ok == actions {
				all = append(all, itemPrefix+name)
			}
		}
	}
	if actions {
		return append(all, slices.Collect(maps.Keys(b.Data.Actions))...)
	}
	return append(all, slices.Collect(maps.Keys(b.Data.Values))...)
}

// rows makes the widgets of a List.
func (a *Args) rows(items Items) []widget.Widget {
	all := make([]widget.Widget, 0, len(items))
	for _, item := range items {
		all = append(all, a.row(item, false))
	}
	return slices.DeleteFunc(all, func(w widget.Widget) bool { return w == nil })
}

func (a *Args) row(item map[string]any, loose bool) widget.Widget {
	if item == nil {
		item = map[string]any{}
	}
	s := *a.in
	s.item, s.loose, s.row = item, loose, true
	return a.b.node(a.kids[0], &s, false)
}

func newList(a *Args) widget.Widget {
	items, known := state.ReadonlySignal[Items](state.NewSignal(Items{nil, nil, nil})), false
	if v, ok := a.data("items"); ok {
		items, known = itemsSignal(v)
	}
	if known && len(items.Get()) == 0 {
		a.row(nil, true) // so that mistakes show although there is no row
	}
	columns := a.Number("columns", 1)
	if columns < 1 || columns != float32(int(columns)) {
		a.Failf("columns", "columns must be a whole number from 1")
	}
	var content *primitives.BoxWidget
	vertical := a.Choice("direction", 0) == 0
	switch {
	case vertical && a.Has("minCellWidth"):
		content = primitives.AutoGrid(cellWidth(a))
		if a.Has("columns") {
			content.Columns(int(columns))
		}
	case vertical && columns > 1:
		content = primitives.Grid(int(columns))
	default:
		content = circle(a, primitives.Box().DirectionSignal(shape[primitives.Direction](a, "direction")))
	}
	return follow(align(a, box(a, content)), items, func(v Items) []widget.Widget { return a.rows(v) })
}

// follower is a container that makes its children anew when a value changes.
type follower[T any] struct {
	*primitives.BoxWidget
	value   state.ReadonlySignal[T]
	fill    func(T) []widget.Widget
	changed atomic.Bool
}

func follow[T any](box *primitives.BoxWidget, value state.ReadonlySignal[T], fill func(T) []widget.Widget) *follower[T] {
	f := &follower[T]{BoxWidget: box, value: value, fill: fill}
	f.SetSelf(f)
	for _, w := range fill(value.Get()) {
		f.AddChild(w)
	}
	return f
}

// Mount starts to follow the value, which may have changed already.
func (f *follower[T]) Mount(ctx widget.Context) {
	f.BoxWidget.Mount(ctx)
	if sched := ctx.Scheduler(); sched != nil {
		f.AddBinding(state.BindToSchedulerLayoutFunc(f.value, func(T) bool { f.changed.Store(true); return true }, f, sched))
		f.changed.Store(true)
		sched.MarkDirty(f)
	}
}

// TickAnimation makes the children before the frame is laid out. The focus
// stays at its place, such as on the third slot.
func (f *follower[T]) TickAnimation(ctx widget.Context) {
	if f.changed.Swap(false) {
		f.refill(ctx)
	}
}

func (f *follower[T]) refill(ctx widget.Context) {
	place := slices.IndexFunc(focusable(f), func(w widget.Focusable) bool {
		x, ok := w.(widget.Widget)
		return ok && ctx.IsFocused(x)
	})
	f.ClearChildren()
	for _, w := range f.fill(f.value.Get()) {
		f.AddChild(w)
	}
	if all := focusable(f); place >= 0 && len(all) > 0 {
		if w, ok := all[min(place, len(all)-1)].(widget.Widget); ok {
			ctx.RequestFocus(w)
		}
	}
}

// refill makes the children of lists and pictures again, as those that were not
// shown have missed the changes.
func refill(ctx widget.Context, w widget.Widget) {
	if f, ok := w.(interface{ refill(widget.Context) }); ok {
		f.refill(ctx)
	}
	for _, c := range w.Children() {
		refill(ctx, c)
	}
}

func focusable(w widget.Widget) (all []widget.Focusable) {
	for _, c := range w.Children() {
		if f, ok := c.(widget.Focusable); ok && f.IsFocusable() {
			all = append(all, f)
		}
		all = append(all, focusable(c)...)
	}
	return all
}
