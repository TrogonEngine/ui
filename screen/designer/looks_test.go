package designer

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/screen"
	"github.com/trogonengine/ui/textfx"
	"github.com/trogonengine/ui/textfx/looks"
	"github.com/trogonengine/ui/uitest"
	"github.com/trogonengine/ui/widget"
)

// openLooks opens a file with the looks Brass and Tin, of which Tin is also a
// form.
func openLooks(t *testing.T, name, text string) *Editor {
	t.Helper()
	lib := screen.NewLibrary()
	for _, name := range []string{"Brass", "Tin"} {
		lib.RegisterLook(looks.Look{Name: name, Doc: "A test look.", Effects: func(size float32) []textfx.Effect {
			return []textfx.Effect{textfx.Outline{Width: size / 10}, textfx.Fill{Paint: textfx.Solid(widget.ColorRed)}}
		}})
	}
	e := NewEditor(name, text, screen.Options{Library: lib, Files: fstest.MapFS{
		"Tin.screen": {Data: []byte(`Effects { property shade: 1; Tin { scale: shade } }`)},
	}})
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	return e
}

func TestUnfoldLook(t *testing.T) {
	const effects = "Outline { width: 4 }\n    Fill { color: \"#ff0000\" }\n"
	for _, c := range []struct {
		name, file, text string
		pick             screen.Path
		want             string
	}{
		{"in a text", "a.screen", "Text {\n    size: 80\n    Glow {}\n    // Metal\n    Brass { scale: 0.5 } // half\n    Glow {}\n}\n", screen.Path{1},
			"Text {\n    size: 80\n    Glow {}\n    // Metal\n    Outline { width: 4 } // half\n    Fill { color: \"#ff0000\" }\n    Glow {}\n}\n"},
		{"a whole file", "Gold.screen", "Brass { scale: 0.41666667 }\n", screen.Path{}, "Effects {\n    " + effects + "}\n"},
	} {
		e := openLooks(t, c.file, c.text)
		e.Select(e.File().At(c.pick))
		if err := e.Unfold(); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if e.Text() != c.want {
			t.Errorf("%s: got\n%s\nwant\n%s", c.name, e.Text(), c.want)
		}
		if n := e.Selected(); n == nil || n.Type != "Outline" {
			t.Errorf("%s: selected %v", c.name, n)
		}
		e.Undo()
		if e.Text() != c.text {
			t.Errorf("%s: undo gives\n%s", c.name, e.Text())
		}
	}
	e := openLooks(t, "a.screen", `Text { Glow { }; Brass { scale: 0 } }`)
	for i, want := range []string{"Glow is not a look", "Brass has no effects now"} {
		e.Select(at(e, i))
		if err := e.Unfold(); err == nil || e.Message() != want {
			t.Errorf("got %v, message %q, want %q", err, e.Message(), want)
		}
	}
}

func TestLookPanels(t *testing.T) {
	w := show(t, openLooks(t, "a.screen", `Column { Text { text: "a"; Brass { } }; Divider { } }`))
	texts := func() []string {
		palette, canvas, ctx := NewPalette(w.ed, Style{}), &uitest.MockCanvas{}, widget.NewContext()
		size := palette.Layout(ctx, geometry.Tight(geometry.Sz(230, 2000)))
		palette.(interface{ SetBounds(geometry.Rect) }).SetBounds(geometry.FromPointSize(geometry.Point{}, size))
		palette.Draw(ctx, canvas)
		all := make([]string, 0, len(canvas.Texts))
		for _, c := range canvas.Texts {
			all = append(all, c.Text)
		}
		return all
	}
	w.ed.Select(at(w.ed, 0, 0))
	all := texts()
	names := []string{"Looks", "Brass", "Effects", "Glow", "Tin", "Widgets", "Slider"}
	order := make([]int, 0, len(names))
	for _, name := range names {
		order = append(order, slices.Index(all, name))
	}
	// A form with the name of a look is one among the effects, once.
	if order[0] != 0 || !slices.IsSorted(order) || strings.Count(strings.Join(all, " "), "Tin") != 1 {
		t.Errorf("the palette has %v", all)
	}
	own, common := w.ed.Props(at(w.ed, 0, 0))
	if len(own) != 1 || own[0].Name != "scale" || len(common) != 0 {
		t.Errorf("a look has %v and %v", own, common)
	}
	if own, _ = w.ed.Props(&screen.Node{Type: "Tin"}); len(own) != 1 || own[0].Name != "shade" {
		t.Errorf("a form has %v", own)
	}
	w.Frame()
	w.draw(t, "looks")
	w.ed.Select(at(w.ed, 1))
	if slices.Contains(texts(), "Looks") {
		t.Error("looks are offered without a text")
	}
	if err := w.ed.Add("Brass {}"); err == nil {
		t.Error("a look goes into a column")
	}
}
