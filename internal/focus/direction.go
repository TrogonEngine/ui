package focus

import (
	"github.com/trogonengine/ui/event"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/widget"
)

// Direction is a way to move focus on screen, as arrow keys and a gamepad
// D-pad do.
type Direction uint8

// Directions for [Manager.Move].
const (
	Up Direction = iota + 1
	Down
	Left
	Right
)

// String returns the direction's name.
func (d Direction) String() string {
	switch d {
	case Up:
		return "Up"
	case Down:
		return "Down"
	case Left:
		return "Left"
	case Right:
		return "Right"
	}
	return "Direction(invalid)"
}

// keyDirection maps an arrow key to its direction.
func keyDirection(k event.Key) (Direction, bool) {
	switch k {
	case event.KeyUp:
		return Up, true
	case event.KeyDown:
		return Down, true
	case event.KeyLeft:
		return Left, true
	case event.KeyRight:
		return Right, true
	}
	return 0, false
}

// majorWeight weighs the gap along the direction of travel against the
// sideways offset, as Android's FocusFinder does: a widget close ahead
// beats one further on, even when it sits a little to the side.
const majorWeight = 13

// Move moves focus to the focusable widget nearest to the focused one in
// direction dir, and reports whether focus changed.
//
// A candidate must lie ahead: both its leading and trailing edges are past
// the focused widget's in that direction. Candidates that overlap the
// focused widget across the direction of travel (the same row for Left and
// Right, the same column for Up and Down) win over the rest. Among those,
// the nearest wins, measuring the gap to the candidate's near edge and,
// with less weight, the sideways offset between centers. Equal scores go
// to the widget first in tab order.
//
// When nothing ahead qualifies, focus stays put. With nothing focused,
// Move focuses the first widget in tab order, or the last for Up and Left.
//
// Positions are window coordinates: a widget's screen bounds once it has
// been drawn, otherwise its layout bounds offset by its ancestors'.
func (m *Manager) Move(dir Direction) bool {
	if dir < Up || dir > Right {
		return false
	}
	nodes := collectNodes(m.root)
	if len(nodes) == 0 {
		return false
	}
	cur := m.current()
	from := nodeIndex(nodes, cur)
	target := -1
	switch {
	case from >= 0:
		target = nearest(nodes, from, dir)
	case dir == Up || dir == Left:
		target = len(nodes) - 1
	default:
		target = 0
	}
	if target < 0 {
		return false
	}
	m.Focus(nodes[target].f)
	return m.focused != cur
}

// SetDirectionalNavigation turns arrow-key navigation on or off. It is off
// by default, leaving arrow keys to widgets alone.
//
// When it is on, [Manager.HandleDirectionalKey] moves focus with the arrow
// keys. A window offers it the arrow keys no widget consumed, so a text
// field, slider or list keeps the arrows it uses.
func (m *Manager) SetDirectionalNavigation(enabled bool) {
	m.directional = enabled
}

// DirectionalNavigation reports whether arrow-key navigation is on.
func (m *Manager) DirectionalNavigation() bool {
	return m.directional
}

// HandleDirectionalKey moves focus for an arrow key and reports whether it
// consumed the event.
//
// It acts only while directional navigation is on (see
// [Manager.SetDirectionalNavigation]), a widget in the tree has focus, the
// key carries no Shift, Ctrl, Alt or Super modifier, and the focused
// widget does not grab the key (see [widget.KeyGrabber]). Press and repeat
// move focus with [Manager.Move]; release is consumed without moving. At
// an edge the key is still consumed, so it does not fall through to
// whatever the host would do with an unconsumed arrow key.
//
// Call it with arrow keys the widget tree did not consume.
func (m *Manager) HandleDirectionalKey(e *event.KeyEvent) bool {
	if !m.directional || e == nil {
		return false
	}
	dir, ok := keyDirection(e.Key)
	if !ok || e.Modifiers()&(event.ModShift|event.ModCtrl|event.ModAlt|event.ModSuper) != 0 {
		return false
	}
	cur := m.current()
	if cur == nil || m.grabbed(e.Key) || indexOf(collectFocusable(m.root), cur) < 0 {
		return false
	}
	switch e.KeyType {
	case event.KeyPress, event.KeyRepeat:
		m.Move(dir)
	}
	return true
}

// node is a focusable widget with its window-space bounds.
type node struct {
	f    widget.Focusable
	rect geometry.Rect
}

// collectNodes lists the focusable widgets of the tree in tab order, as
// [collectFocusable] does, with their bounds in window coordinates.
func collectNodes(root widget.Widget) []node {
	var nodes []node
	walk(root, geometry.Point{}, func(f widget.Focusable, r geometry.Rect) {
		nodes = append(nodes, node{f: f, rect: r})
	})
	return nodes
}

// walk visits the eligible focusable widgets below w depth-first. origin is
// the window-space position of w's parent, which w's layout bounds are
// relative to.
func walk(w widget.Widget, origin geometry.Point, visit func(widget.Focusable, geometry.Rect)) {
	if w == nil || !eligible(w) {
		return
	}
	r := windowBounds(w, origin)
	if f, ok := w.(widget.Focusable); ok && f.IsFocusable() {
		visit(f, r)
	}
	for _, child := range w.Children() {
		walk(child, r.Min, visit)
	}
}

// eligible reports whether w and its subtree can take focus: it is
// visible and enabled.
func eligible(w widget.Widget) bool {
	if vis, ok := w.(interface{ IsVisible() bool }); ok && !vis.IsVisible() {
		return false
	}
	if en, ok := w.(interface{ IsEnabled() bool }); ok && !en.IsEnabled() {
		return false
	}
	return true
}

// windowBounds returns w's bounds in window coordinates. A widget that has
// been drawn knows them, scroll offsets included. Otherwise its layout
// bounds, which are relative to its parent, are offset by origin.
func windowBounds(w widget.Widget, origin geometry.Point) geometry.Rect {
	type screenBounds interface {
		ScreenBounds() geometry.Rect
		IsScreenOriginValid() bool
	}
	if s, ok := w.(screenBounds); ok && s.IsScreenOriginValid() {
		return s.ScreenBounds()
	}
	if b, ok := w.(interface{ Bounds() geometry.Rect }); ok {
		return b.Bounds().Translate(origin)
	}
	return geometry.FromPointSize(origin, geometry.Size{})
}

// nodeIndex returns the index of f in nodes, or -1.
func nodeIndex(nodes []node, f widget.Focusable) int {
	if f == nil {
		return -1
	}
	for i, n := range nodes {
		if n.f == f {
			return i
		}
	}
	return -1
}

// span is an interval on one axis.
type span struct{ lo, hi float32 }

func (s span) center() float32 { return (s.lo + s.hi) / 2 }

// overlaps reports whether s and o share more than an edge.
func (s span) overlaps(o span) bool { return s.lo < o.hi && o.lo < s.hi }

// axes splits r into its extent along dir (major), oriented so that
// "ahead" is larger, and across it (minor).
func axes(r geometry.Rect, dir Direction) (major, minor span) {
	x, y := span{r.Min.X, r.Max.X}, span{r.Min.Y, r.Max.Y}
	switch dir {
	case Up:
		return span{-y.hi, -y.lo}, x
	case Down:
		return y, x
	case Left:
		return span{-x.hi, -x.lo}, y
	default:
		return x, y
	}
}

// ahead reports whether candidate c lies ahead of source s: both of its
// edges along the direction of travel are past the source's.
func ahead(s, c span) bool {
	return (s.lo < c.lo || s.hi <= c.lo) && s.hi < c.hi
}

// nearest returns the index of the best candidate ahead of nodes[from] in
// direction dir, or -1.
func nearest(nodes []node, from int, dir Direction) int {
	srcMajor, srcMinor := axes(nodes[from].rect, dir)
	best, bestInBeam, bestScore := -1, false, float32(0)
	for i, n := range nodes {
		if i == from {
			continue
		}
		major, minor := axes(n.rect, dir)
		if !ahead(srcMajor, major) {
			continue
		}
		inBeam := srcMinor.overlaps(minor)
		gap := max(0, major.lo-srcMajor.hi)
		side := minor.center() - srcMinor.center()
		score := majorWeight*gap*gap + side*side
		if best < 0 || inBeam && !bestInBeam || inBeam == bestInBeam && score < bestScore {
			best, bestInBeam, bestScore = i, inBeam, score
		}
	}
	return best
}
