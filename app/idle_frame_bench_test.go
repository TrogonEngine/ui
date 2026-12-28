package app

import (
	"fmt"
	"testing"

	"github.com/trogonengine/ui/core/button"
	"github.com/trogonengine/ui/core/collapsible"
	"github.com/trogonengine/ui/core/listview"
	"github.com/trogonengine/ui/core/radio"
	"github.com/trogonengine/ui/core/scrollview"
	"github.com/trogonengine/ui/core/splitview"
	"github.com/trogonengine/ui/core/tabview"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/gesture"
	"github.com/trogonengine/ui/primitives"
	"github.com/trogonengine/ui/widget"
)

// idleWindow is an editor-like window of about 1,000 widgets: a list beside
// tabs of scrolled, folding groups. It is laid out, drawn once and clean.
func idleWindow(tb testing.TB) *Window {
	tb.Helper()
	list := listview.New(
		listview.ItemCount(1000),
		listview.FixedItemHeight(20),
		listview.BuildItem(func(c listview.ItemContext) widget.Widget {
			return primitives.HBox(primitives.Text("*"), primitives.Text(fmt.Sprint("Item ", c.Index)))
		}),
	)
	tabs := make([]tabview.Tab, 3)
	for i := range tabs {
		groups := primitives.VBox()
		for g := range 12 {
			rows := primitives.VBox()
			for range 6 {
				rows.AddChild(primitives.HBox(primitives.Text("Label"), button.New(button.Text("Value"))))
			}
			rows.AddChild(radio.NewGroup(radio.Items(radio.ItemDef{Value: "a", Label: "A"}, radio.ItemDef{Value: "b", Label: "B"})))
			groups.AddChild(collapsible.New(collapsible.Title(fmt.Sprint("Group ", g)), collapsible.Expanded(true), collapsible.Content(rows)))
		}
		tabs[i] = tabview.Tab{Label: fmt.Sprint("Tab ", i), Content: scrollview.New(groups)}
	}
	root := splitview.New(splitview.InitialRatio(0.3), splitview.First(list), splitview.Second(tabview.New(tabs)))

	w := New().Window()
	w.SetRoot(root)
	w.HandleResize(1280, 720)
	for range 3 {
		w.Frame()
		w.DrawTo(&mockCanvas{})
	}
	if n := countWidgets(root); n < 900 || n > 1100 {
		tb.Fatalf("tree has %d widgets, want about 1,000", n)
	}
	if w.NeedsLayout() || w.NeedsRedraw() {
		tb.Fatal("window is not idle")
	}
	return w
}

func countWidgets(w widget.Widget) int {
	n := 1
	for _, c := range w.Children() {
		n += countWidgets(c)
	}
	return n
}

func moveTo(x, y float32) *gesture.PointerEvent {
	return &gesture.PointerEvent{EventType: gesture.PointerMove, PointerID: 1, Position: geometry.Pt(x, y), GlobalPosition: geometry.Pt(x, y)}
}

func BenchmarkIdleFrame(b *testing.B) {
	w := idleWindow(b)
	b.ReportAllocs()
	for b.Loop() {
		w.Frame()
	}
}

func BenchmarkIdleCollectDirty(b *testing.B) {
	w := idleWindow(b)
	b.ReportAllocs()
	for b.Loop() {
		w.CollectDirtyRegions()
	}
}

func BenchmarkPointerMove(b *testing.B) {
	for _, p := range []struct {
		name string
		x, y float32
	}{{"list", 100, 300}, {"form", 700, 300}} {
		b.Run(p.name, func(b *testing.B) {
			w := idleWindow(b)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				w.HandlePointerEvent(moveTo(p.x+float32(i%2), p.y))
			}
		})
	}
}
