package primitives

import (
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

// MainAxisAlignment controls how a box shares out space left over in its
// layout direction: vertically for VBox, horizontally for HBox. There is
// space left only when the box is larger than its children, because of its
// parent, [BoxWidget.Width] or [BoxWidget.Height], and no child is
// [Expanded].
//
// Flutter equivalent: MainAxisAlignment in Column/Row.
type MainAxisAlignment int

const (
	// MainAxisStart packs children at the start (default).
	MainAxisStart MainAxisAlignment = iota
	// MainAxisCenter packs children in the middle.
	MainAxisCenter
	// MainAxisEnd packs children at the end.
	MainAxisEnd
	// MainAxisSpaceBetween puts the space between children.
	MainAxisSpaceBetween
	// MainAxisSpaceAround puts equal space around every child, so that the
	// ends get half as much as the gaps.
	MainAxisSpaceAround
	// MainAxisSpaceEvenly makes the ends and the gaps equal.
	MainAxisSpaceEvenly
)

// place returns where the first of n children starts and what is added to
// each gap when free space is left. Overflowing children start at the start.
func (a MainAxisAlignment) place(free float32, n int) (start, extra float32) {
	if free <= 0 || n == 0 {
		return 0, 0
	}
	count := float32(n)
	switch a {
	case MainAxisCenter:
		return free / 2, 0
	case MainAxisEnd:
		return free, 0
	case MainAxisSpaceBetween:
		if n > 1 {
			return 0, free / (count - 1)
		}
	case MainAxisSpaceAround:
		return free / count / 2, free / count
	case MainAxisSpaceEvenly:
		return free / (count + 1), free / (count + 1)
	}
	return 0, 0
}

// axis turns sizes and constraints so that one layout serves both
// directions. Main is the layout direction and cross is the other.
type axis bool

const (
	vertical   axis = false
	horizontal axis = true
)

func (a axis) split(s geometry.Size) (main, cross float32) {
	if a == horizontal {
		return s.Width, s.Height
	}
	return s.Height, s.Width
}

func (a axis) size(main, cross float32) geometry.Size {
	if a == horizontal {
		return geometry.Sz(main, cross)
	}
	return geometry.Sz(cross, main)
}

func (a axis) point(main, cross float32) geometry.Point {
	if a == horizontal {
		return geometry.Pt(main, cross)
	}
	return geometry.Pt(cross, main)
}

// limits are constraints along the main and cross axes.
type limits struct{ minMain, maxMain, minCross, maxCross float32 }

func (a axis) limits(c geometry.Constraints) limits {
	if a == horizontal {
		return limits{c.MinWidth, c.MaxWidth, c.MinHeight, c.MaxHeight}
	}
	return limits{c.MinHeight, c.MaxHeight, c.MinWidth, c.MaxWidth}
}

func (a axis) constraints(l limits) geometry.Constraints {
	if a == horizontal {
		return geometry.BoxConstraints(l.minMain, l.maxMain, l.minCross, l.maxCross)
	}
	return geometry.BoxConstraints(l.minCross, l.maxCross, l.minMain, l.maxMain)
}

// flex is one layout pass over the children of a box.
type flex struct {
	axis
	ctx      widget.Context
	children []widget.Widget
	sizes    []geometry.Size
	gap      float32
}

// layoutFlex arranges the children along one axis: children measure
// themselves, [Expanded] ones share what is left by weight, and the
// alignments place them in the size the box ends up with.
func (b *BoxWidget) layoutFlex(ctx widget.Context, constraints geometry.Constraints, a axis) geometry.Size {
	constraints = b.applyExplicitConstraints(constraints)
	pad := b.style.Padding
	inner := constraints.Deflate(pad)
	inner.MaxWidth, inner.MaxHeight = max(0, inner.MaxWidth), max(0, inner.MaxHeight)
	in := a.limits(inner)
	bounded := inner.HasBoundedWidth()
	if a == vertical {
		bounded = inner.HasBoundedHeight()
	}

	// Snapshot the child list once per pass. A child removed from inside its
	// own Layout must not shift the slice under us (GTK save-next / Flutter
	// toList equivalent).
	children := b.Children()
	f := flex{axis: a, ctx: ctx, children: children, sizes: make([]geometry.Size, len(children)), gap: b.style.Gap}
	if b.wrap {
		return b.layoutLines(&f, constraints, in, bounded)
	}

	loose := in
	if b.crossAlign != CrossAxisStart {
		loose.minCross = 0
	}
	main, cross := f.measure(loose, bounded)
	if b.crossAlign == CrossAxisStretch {
		// As wide as the box turns out, which the widest child may decide.
		_, full := a.split(constraints.Constrain(a.size(main, cross).Add(padding(pad))).Sub(padding(pad)))
		loose.minCross, loose.maxCross = full, full
		main, cross = f.measure(loose, bounded)
	}
	size := constraints.Constrain(a.size(main, cross).Add(padding(pad)))
	space, across := a.split(size.Sub(padding(pad)))
	b.placeLine(&f, 0, len(children), space-main, 0, across)
	b.SetBounds(geometry.FromPointSize(b.Position(), size))
	return size
}

func padding(p geometry.Insets) geometry.Size { return geometry.Sz(p.Horizontal(), p.Vertical()) }

// measure lays the children out on one line and returns the space they and
// their gaps take.
func (f *flex) measure(in limits, bounded bool) (main, cross float32) {
	main = f.gap * float32(max(0, len(f.children)-1))
	var weights float32
	for i, child := range f.children {
		if w := flexWeight(child); w > 0 && bounded {
			weights += w
			continue
		}
		own := in
		own.minMain = 0
		if bounded {
			own.maxMain = max(0, in.maxMain-main)
		}
		m, c := f.layout(i, own)
		main, cross = main+m, max(cross, c)
	}
	if weights == 0 {
		return main, cross
	}
	free := max(0, in.maxMain-main)
	for i, child := range f.children {
		if w := flexWeight(child); w > 0 {
			own := in
			own.minMain = free * w / weights
			own.maxMain = own.minMain
			m, c := f.layout(i, own)
			main, cross = main+m, max(cross, c)
		}
	}
	return main, cross
}

func (f *flex) layout(i int, l limits) (main, cross float32) {
	f.sizes[i] = widget.LayoutChild(f.children[i], f.ctx, f.constraints(l))
	return f.split(f.sizes[i])
}

// placeLine positions children from to to in a line that starts at top on
// the cross axis and is across thick, with free space along it.
func (b *BoxWidget) placeLine(f *flex, from, to int, free, top, across float32) {
	at, extra := b.mainAlign.place(free, to-from)
	origin := geometry.Pt(b.style.Padding.Left, b.style.Padding.Top)
	for i := from; i < to; i++ {
		main, cross := f.split(f.sizes[i])
		var off float32
		switch b.crossAlign {
		case CrossAxisCenter:
			off = (across - cross) / 2
		case CrossAxisEnd:
			off = across - cross
		}
		f.children[i].(interface{ SetBounds(geometry.Rect) }).SetBounds(
			geometry.FromPointSize(origin.Add(f.point(at, top+off)), f.sizes[i]),
		)
		at += main + f.gap + extra
	}
}

// layoutLines breaks the children into lines that fit, each as thick as
// its thickest child.
func (b *BoxWidget) layoutLines(f *flex, constraints geometry.Constraints, in limits, bounded bool) geometry.Size {
	type line struct {
		from, to    int
		main, cross float32
	}
	own := in
	own.minMain, own.minCross = 0, 0
	var lines []line
	for i := range f.children {
		m, c := f.layout(i, own)
		if n := len(lines); n > 0 && (!bounded || lines[n-1].main+f.gap+m <= in.maxMain) {
			l := &lines[n-1]
			l.to, l.main, l.cross = i+1, l.main+f.gap+m, max(l.cross, c)
			continue
		}
		lines = append(lines, line{i, i + 1, m, c})
	}
	var main float32
	cross := f.gap * float32(max(0, len(lines)-1))
	for _, l := range lines {
		main, cross = max(main, l.main), cross+l.cross
	}
	pad := padding(b.style.Padding)
	size := constraints.Constrain(f.size(main, cross).Add(pad))
	space, _ := f.split(size.Sub(pad))
	var top float32
	for _, l := range lines {
		if b.crossAlign == CrossAxisStretch {
			for i := l.from; i < l.to; i++ {
				m, _ := f.split(f.sizes[i])
				f.layout(i, limits{m, m, l.cross, l.cross})
			}
		}
		b.placeLine(f, l.from, l.to, space-l.main, top, l.cross)
		top += l.cross + f.gap
	}
	b.SetBounds(geometry.FromPointSize(b.Position(), size))
	return size
}
