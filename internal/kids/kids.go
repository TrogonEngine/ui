// Package kids lets widgets that build their child list in Children() do so
// without allocating while the children stay the same. The tree is walked on
// every frame and pointer move, so a new slice per call adds up.
package kids

import (
	"reflect"
	"sync/atomic"

	"github.com/trogonengine/ui/widget"
)

// List remembers the slice a widget last returned from Children(). The zero
// value is ready to use.
//
// The remembered slice is compared with the current children on every call, so
// there is nothing to invalidate. It is never written to again: children that
// changed go into a new slice, and a walk over the old one is not disturbed.
// Calls may run at the same time, as far as reading the children allows it.
type List struct {
	last atomic.Pointer[[]widget.Widget]
}

// Of returns the given children without the nil ones, or nil if none are left.
func (l *List) Of(children ...widget.Widget) []widget.Widget {
	var last []widget.Widget
	if p := l.last.Load(); p != nil {
		last = *p
	}
	n, same := 0, true
	for _, c := range children {
		if c == nil {
			continue
		}
		same = same && n < len(last) && last[n] == c
		n++
	}
	if same && n == len(last) {
		return last
	}
	l.last.Store(nil) // do not keep removed children alive
	if n == 0 {
		return nil
	}
	// Exactly full, so that appending to it copies.
	next := make([]widget.Widget, 0, n)
	pointers := true
	for _, c := range children {
		if c != nil {
			next = append(next, c)
			pointers = pointers && reflect.TypeOf(c).Kind() == reflect.Pointer
		}
	}
	// Comparing a widget that is a plain value may panic, as when it holds a
	// func. Such a list is built anew on every call.
	if pointers {
		l.last.Store(&next)
	}
	return next
}
