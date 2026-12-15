package screen

import (
	"slices"
	"strings"
	"testing"

	"github.com/trogonengine/ui/core/button"
	"github.com/trogonengine/ui/primitives"
	"github.com/trogonengine/ui/state"
	"github.com/trogonengine/ui/textfx"
	"github.com/trogonengine/ui/textfx/looks"
	"github.com/trogonengine/ui/widget"
)

// withLook returns a library with a look that is an outline of a tenth of the
// font size, and a fill.
func withLook(name string) *Library {
	l := NewLibrary()
	l.RegisterLook(looks.Look{Name: name, Doc: "A test look.", Effects: func(size float32) []textfx.Effect {
		return []textfx.Effect{textfx.Outline{Width: size / 10}, textfx.Fill{}}
	}})
	return l
}

// widths returns the widths of the outlines, and -1 for other effects.
func widths(all []textfx.Effect) []float32 {
	var w []float32
	for _, e := range all {
		if o, ok := e.(textfx.Outline); ok {
			w = append(w, o.Width)
		} else {
			w = append(w, -1)
		}
	}
	return w
}

func TestLooks(t *testing.T) {
	scale := state.NewSignal(1.0)
	o := Options{Library: withLook("Brass"), Data: Data{Values: map[string]any{"scale": scale}}}
	v := load(t, o, "a.screen", `Column {
		Text { id: plain; text: "a"; size: 50; Brass { } }
		Text { id: mixed; text: "a"; size: 50; Glow { }; Brass { scale: scale }; Outline { width: 1 } }
		Text { id: none; text: "a"; size: 50; Brass { scale: 0 } }
		Text { id: styled; text: "a"; style: display; Brass { } }
		Button { id: button; text: "a"; size: large; Brass { scale: 10 } }
		Text { id: form; text: "a"; size: 50; Both { by: scale } }
	}`, "Both.screen", `Effects { property by; Brass { scale: by }; Glow { } }`)
	expect := func(id string, want ...float32) {
		t.Helper()
		if got := widths(effectsOf(v, id)); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", id, got, want)
		}
	}
	expect("plain", 5, -1)
	expect("mixed", -1, 5, -1, 1)
	expect("none")
	expect("styled", DefaultLook().Text["display"].Size/10, -1)
	expect("form", 5, -1, -1)
	scale.Set(2)
	expect("mixed", -1, 10, -1, 1)
	expect("form", 10, -1, -1)
	scale.Set(-1)
	expect("mixed", -1, 1)

	// The look grows with the text of a button, and with a size that the
	// program changes.
	size := DefaultLook().Button.(button.LayoutMetrics).ButtonFontSize(button.Large)
	want := widget.PaintOverflow(button.New(button.Effects(textfx.Outline{Width: size})))
	if got := widget.PaintOverflow(v.Widget("button")); got != want {
		t.Errorf("the outline of the button reaches %v outside, want %v", got, want)
	}
	text := v.Widget("plain").(*primitives.TextWidget)
	before := text.CurrentEffects()
	if again := text.CurrentEffects(); &again[0] != &before[0] {
		t.Error("nothing changed, and the effects are others")
	}
	text.FontSize(80)
	expect("plain", 8, -1)
}

// A form or a type of the program wins over a look with its name.
func TestLooks_Names(t *testing.T) {
	lib := withLook("Brass")
	form := `Effects { Brass { scale: 2 }; Outline { width: 1 } }`
	for name, tt := range map[string]struct {
		files []string
		want  []float32
	}{
		"look":             {nil, []float32{5, -1}},
		"form":             {[]string{"Brass.screen", `Effects { Outline { width: 3 } }`}, []float32{3}},
		"form with a look": {[]string{"Brass.screen", form}, []float32{10, -1, 1}},
	} {
		v := load(t, Options{Library: lib}, append([]string{"a.screen", `Text { id: t; text: "a"; size: 50; Brass { } }`}, tt.files...)...)
		if got := widths(effectsOf(v, "t")); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", name, got, tt.want)
		}
	}
	// The file of that form on its own.
	v := load(t, Options{Library: lib}, "Brass.screen", form)
	if got := widths(all[*primitives.TextWidget](v.Root)[0].CurrentEffects()); !slices.Equal(got, []float32{19.2, -1, 1}) {
		t.Errorf("the form on its own has %v", got)
	}

	lib.Register(Type{Name: "Brass", Effect: func(*Args) textfx.Effect { return textfx.Outline{Width: 9} }})
	lib.RegisterLook(looks.Look{Name: "Brass", Effects: func(float32) []textfx.Effect { return nil }})
	lib.RegisterLook(looks.Look{Name: "Glow", Effects: func(float32) []textfx.Effect { return nil }})
	if lib.Type("Brass").IsLook() || lib.Type("Glow").IsLook() {
		t.Error("a look took the place of a type")
	}
}

func TestLooks_Mistakes(t *testing.T) {
	for src, want := range map[string]string{
		`Text { Bras { } }`:                                             "there is no widget Bras, did you mean Brass?",
		`Text { Brass { scale: -1 } }`:                                  "scale cannot be less than 0",
		`Text { Brass { width: 1 } }`:                                   "Brass has no property width",
		`Text { Brass { Glow { } } }`:                                   "Brass cannot have anything inside",
		`Column { Brass { } }`:                                          "Brass is an effect, and stands only inside a Text or a Button",
		`Text { antialias: best }`:                                      "antialias takes one of normal, high, off",
		`Text { Bevel { mirror: "#fff" } }`:                             "mirror takes a list of colors",
		`Text { Bevel { mirror: ["#fff", "#000"]; mirrorStops: [0] } }`: "mirrorStops needs a number for each of the colors",
	} {
		_, err := Load("a.screen", Options{Library: withLook("Brass"), Files: folder("a.screen", src)})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %s", src, err, want)
		}
	}
	doc := withLook("Brass").Reference()
	if !strings.Contains(doc, "## Looks") || !strings.Contains(doc, "| `Brass` | A test look. |") || strings.Contains(doc, "### Brass") {
		t.Error("the reference does not list the look")
	}
}
