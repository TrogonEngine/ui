package kids

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/trogonengine/ui/event"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/widget"
)

type leaf struct{ widget.WidgetBase }

func (*leaf) Layout(widget.Context, geometry.Constraints) geometry.Size { return geometry.Size{} }
func (*leaf) Draw(widget.Context, widget.Canvas)                        {}
func (*leaf) Event(widget.Context, event.Event) bool                    { return false }

// value is a widget that can not be compared.
type value struct{ draw func() }

func (value) Layout(widget.Context, geometry.Constraints) geometry.Size { return geometry.Size{} }
func (value) Draw(widget.Context, widget.Canvas)                        {}
func (value) Event(widget.Context, event.Event) bool                    { return false }
func (value) Children() []widget.Widget                                 { return nil }

func leaves(n int) []widget.Widget {
	all := make([]widget.Widget, n)
	for i := range all {
		all[i] = &leaf{}
	}
	return all
}

// fresh is what the widgets did before: a new slice on every call.
func fresh(children []widget.Widget) []widget.Widget {
	var all []widget.Widget
	for _, c := range children {
		if c != nil {
			all = append(all, c)
		}
	}
	return all
}

func TestOf_MatchesFreshSlice(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	pool := append(leaves(4), nil)
	var l List
	type kept struct{ got, want []widget.Widget }
	var all []kept
	for range 5000 {
		in := make([]widget.Widget, rng.IntN(4))
		for i := range in {
			in[i] = pool[rng.IntN(len(pool))]
		}
		got, want := l.Of(in...), fresh(in)
		if !slices.Equal(got, want) || (got == nil) != (want == nil) {
			t.Fatalf("Of(%v) = %v, want %v", in, got, want)
		}
		all = append(all, kept{got, want})
	}
	// Slices given out earlier did not change.
	for i, k := range all {
		if !slices.Equal(k.got, k.want) {
			t.Fatalf("slice of call %d changed later", i)
		}
	}
}

func TestOf_NoAllocationWhileUnchanged(t *testing.T) {
	in := leaves(3)
	var l List
	l.Of(in...)
	if n := testing.AllocsPerRun(100, func() { l.Of(in[0], nil, in[1], in[2]) }); n != 0 {
		t.Errorf("%v allocations, want 0", n)
	}
}

func TestOf_CallerMayChangeSlice(t *testing.T) {
	in := leaves(2)
	var l List
	_ = append(l.Of(in...), &leaf{})
	if got := l.Of(in...); !slices.Equal(got, in) {
		t.Errorf("after append: %v, want %v", got, in)
	}
	slices.Reverse(l.Of(in...))
	if got := l.Of(in...); !slices.Equal(got, in) {
		t.Errorf("after reverse: %v, want %v", got, in)
	}
}

func TestOf_WidgetsThatCanNotBeCompared(t *testing.T) {
	var l List
	in := []widget.Widget{value{draw: func() {}}, &leaf{}}
	for range 3 {
		if got := l.Of(in...); len(got) != 2 || got[1] != in[1] {
			t.Fatalf("got %v", got)
		}
		l.Of(in[1]) // and from a list that is remembered
	}
}

func TestOf_ReleasesRemovedChildren(t *testing.T) {
	var l List
	freed := make(chan struct{})
	func() {
		c := &leaf{}
		runtime.AddCleanup(c, func(ch chan struct{}) { close(ch) }, freed)
		l.Of(c)
	}()
	l.Of(nil)
	for range 50 {
		runtime.GC()
		select {
		case <-freed:
			runtime.KeepAlive(&l)
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
	t.Error("a removed child stayed in memory")
}

func TestOf_Concurrent(t *testing.T) {
	a, b := leaves(2), leaves(3)
	var l List
	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			for i := range 2000 {
				in := a
				if (i+g)%2 == 0 {
					in = b
				}
				if got := l.Of(in...); !slices.Equal(got, in) {
					t.Errorf("got %v, want %v", got, in)
					return
				}
			}
		})
	}
	wg.Wait()
}
