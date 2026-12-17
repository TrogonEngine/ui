package designer

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"testing/fstest"

	"github.com/trogonengine/ui/event"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/screen"
)

func TestMoveItem(t *testing.T) {
	for _, tc := range []struct{ kind, selected, want string }{
		{"Dropdown", "0", "2"}, {"ListView", "1", "0"}, {"GridView", "-1", "-1"}, {"Radio", `"One"`, "One"}, {"ListView", "model.index", "model.index"},
	} {
		e := open(t, tc.kind+` { items: ["One", "Two", "One"]; selected: `+tc.selected+` }`)
		e.Select(at(e))
		before := e.Text()
		if err := e.MoveItem(0, 2); err != nil {
			t.Fatal(err)
		}
		n := e.Selected()
		if n.Get("selected").Text != tc.want || n.Get("items").List[0].Text != "Two" {
			t.Errorf("unexpected result %s", e.Text())
		}
		e.Undo()
		if e.Text() != before || e.CanUndo() {
			t.Fatalf("undo: %s", e.Text())
		}
		e.Redo()
		if err := e.MoveItem(2, 0); err != nil || e.Selected().Get("items").List[0].Text != "One" {
			t.Fatalf("reverse: %v, %s", err, e.Text())
		}
	}
}

func TestMoveItemScopeAndBindings(t *testing.T) {
	e := open(t, `Dropdown { items: ["A","B"]; selected: 0; when width > 600 { items: ["C","D"] } }`)
	e.SetSize(geometry.Sz(800, 600))
	e.Select(at(e))
	if err := e.MoveItem(1, 0); err != nil {
		t.Fatal(err)
	}
	if n := e.Selected(); e.choices(n)[0].Text != "D" || e.value(n, "selected").Text != "1" || n.Get("selected").Text != "0" || n.Get("items").List[0].Text != "A" {
		t.Error(e.Text())
	}
	for _, src := range []string{`ListView { items: model.items }`, `Dropdown { items:["One"] }`} {
		e = open(t, src)
		e.Select(at(e))
		if err := e.MoveItem(0, 1); err == nil || e.Text() != src || e.CanUndo() {
			t.Error(e.Text())
		}
	}
}

func TestMoveItemIcons(t *testing.T) {
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	e := NewEditor("a.screen", `GridView { items: ["Red","Blue","Green"]; icons:["red.png"]; selected: 0 }`, screen.Options{Files: fstest.MapFS{"red.png": {Data: data.Bytes()}}})
	if err := e.Err(); err != nil {
		t.Fatal(err)
	}
	e.Select(at(e))
	if err := e.MoveItem(0, 2); err != nil {
		t.Fatal(err)
	}
	n := e.Selected()
	if icons := n.Get("icons").List; len(icons) != 3 || icons[0].Text != "" || icons[1].Text != "" || icons[2].Text != "red.png" || n.Get("items").List[2].Text != "Red" || n.Get("selected").Text != "2" {
		t.Error(e.Text())
	}
}

func TestCanvasReorder(t *testing.T) {
	w := show(t, open(t, `Stack { Dropdown { anchor: center; items: ["A","B","C","D","E","F","G","H","I","J"]; selected: 2 } }`))
	c := w.canvas
	click := func(at geometry.Point) { w.send(event.MousePress, at); w.send(event.MouseRelease, at) }
	point := func(r geometry.Rect) geometry.Point { return w.place(c.toScreen(r.Center())) }
	click(w.place(w.ed.Rect(at(w.ed, 0)).Center()))
	w.draw(t, "")
	click(point(c.orderButton(w.ed.Selected())))
	if c.order == nil {
		t.Fatal("no item menu")
	}
	w.draw(t, "")
	rows := c.orderRows()
	row := func(i int) geometry.Point {
		return point(geometry.NewRect(rows.Min.X, rows.Min.Y+float32(i*rowHeight), rows.Width(), rowHeight))
	}
	drag := func(i, j int) { w.send(event.MousePress, row(i)); w.send(event.MouseMove, row(j)) }
	drag(2, 0)
	w.send(event.MouseRelease, geometry.Pt(1, 1))
	if w.ed.CanUndo() {
		t.Fatal("outside release committed")
	}
	drag(2, 0)
	w.key(event.KeyEscape, 0)
	w.send(event.MouseRelease, row(0))
	if w.ed.CanUndo() || c.order != nil {
		t.Fatal("Escape did not cancel")
	}
	w.key(event.KeyEnter, 0)
	drag(2, 0)
	w.draw(t, "order")
	w.send(event.MouseRelease, row(0))
	if !w.ed.CanUndo() || w.ed.Selected().Get("items").List[0].Text != "C" || c.order == nil {
		t.Fatalf("drop: %s", w.ed.Text())
	}
	for range 9 {
		w.key(event.KeyDown, event.ModAlt)
	}
	if c.order.first < 2 || w.ed.Selected().Get("items").List[9].Text != "C" {
		t.Errorf("last row: %s", w.ed.Text())
	}
	w.key(event.KeyZ, event.ModCtrl)
	if c.order != nil || w.ed.Selected().Get("items").List[8].Text != "C" {
		t.Errorf("undo: %s", w.ed.Text())
	}
}

func TestOrderFitsCompactCanvas(t *testing.T) {
	w := show(t, open(t, `GridView { items: ["A","B","C","D","E","F","G","H","I","J"] }`))
	w.Window().HandleResize(960, 436)
	w.ed.Select(at(w.ed))
	w.draw(t, "")
	c := w.canvas
	click := func(r geometry.Rect) {
		point := w.place(c.toScreen(r.Center()))
		w.send(event.MousePress, point)
		w.send(event.MouseRelease, point)
	}
	click(c.orderButton(w.ed.Selected()))
	if c.order == nil {
		t.Fatal("no item menu")
	}
	w.draw(t, "")
	rows := c.orderRows()
	if !c.Bounds().ContainsRect(orderBox(rows)) || !orderBox(rows).ContainsRect(orderDone(rows)) {
		t.Fatal("clipped menu", rows, c.Bounds())
	}
	click(orderDone(rows))
	if c.order != nil || w.ed.CanUndo() {
		t.Fatal("Done did not close cleanly")
	}
}
