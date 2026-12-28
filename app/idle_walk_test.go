package app

import (
	"slices"
	"sync"
	"testing"

	"github.com/trogonengine/ui/core/scrollview"
	"github.com/trogonengine/ui/primitives"
	"github.com/trogonengine/ui/widget"
)

func TestIdleFrame_NoAllocations(t *testing.T) {
	w := idleWindow(t)
	if n := testing.AllocsPerRun(50, w.Frame); n != 0 {
		t.Errorf("idle frame: %v allocations, want 0", n)
	}
	if n := testing.AllocsPerRun(50, w.CollectDirtyRegions); n != 0 {
		t.Errorf("collecting dirty regions: %v allocations, want 0", n)
	}
}

// Finding the widget under the pointer is free. The events a move makes are
// not: containers hand each child a copy in its own coordinates.
func TestPointerMove_HitTestNoAllocations(t *testing.T) {
	w := idleWindow(t)
	for _, p := range [][2]float32{{100, 300}, {700, 300}} {
		pos := moveTo(p[0], p[1]).Position
		if hit := w.overlayAwareHitTest(pos); hit == nil || hit == w.Root() {
			t.Fatalf("nothing under %v", pos)
		}
		if n := testing.AllocsPerRun(50, func() { w.overlayAwareHitTest(pos) }); n != 0 {
			t.Errorf("hit test at %v: %v allocations, want 0", pos, n)
		}
	}
}

// ticker is a leaf that does something when a frame ticks it.
type ticker struct {
	testLeaf
	name string
	tick func(name string)
}

func (w *ticker) TickAnimation(widget.Context) { w.tick(w.name) }

// A frame visits the children there were when it reached their parent, also
// if one of them changes the list.
func TestFrame_ChildrenChangeDuringWalk(t *testing.T) {
	var seen []string
	box := primitives.VBox()
	act := func() {}
	add := func(name string) *ticker {
		l := &ticker{name: name, tick: func(name string) {
			seen = append(seen, name)
			if name == "a" {
				act()
			}
		}}
		l.SetVisible(true)
		return l
	}
	a, b, c := add("a"), add("b"), add("c")
	for _, l := range []*ticker{a, b, c} {
		box.AddChild(l)
	}
	w := New().Window()
	w.SetRoot(scrollview.New(box))
	w.Frame()

	frame := func(want ...string) {
		t.Helper()
		seen = nil
		w.Frame()
		if !slices.Equal(seen, want) {
			t.Errorf("visited %v, want %v", seen, want)
		}
	}
	frame("a", "b", "c")
	act = func() { act = func() {}; box.RemoveChild(b); box.InsertChild(0, add("d")) }
	frame("a", "b", "c")
	frame("d", "a", "c")
	act = func() { act = func() {}; box.ClearChildren() }
	frame("d", "a", "c")
	frame()
}

// Walks see a whole list while another goroutine changes it. Run with -race.
func TestWalk_ChildrenChangeConcurrently(t *testing.T) {
	first, last := &testLeaf{}, &testLeaf{}
	box := primitives.VBox(first, last)
	root := scrollview.New(box)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				kids := root.Children()[0].Children()
				if len(kids) < 2 || len(kids) > 3 || kids[0] != widget.Widget(first) || kids[len(kids)-1] != widget.Widget(last) {
					t.Errorf("torn child list: %v", kids)
					return
				}
				widget.NeedsRedrawInTreeNonBoundary(root)
			}
		})
	}
	for range 2000 {
		extra := &testLeaf{}
		box.InsertChild(1, extra)
		box.RemoveChild(extra)
	}
	close(stop)
	wg.Wait()
}
