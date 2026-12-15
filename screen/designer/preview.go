package designer

import (
	"strings"
	"time"

	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/screen"
	"github.com/gogpu/ui/textfx"
	"github.com/gogpu/ui/widget"
)

// previews draws a word in many looks. It makes each when it comes into view
// and keeps it, and only the one that the user is on moves.
type previews struct {
	ed   *Editor
	kept map[string]*preview
	of   string // what the kept ones are made for

	frame time.Time
	spent time.Duration // on new pictures in this frame
}

type preview struct {
	text  *primitives.TextWidget // nil if the look has a mistake
	width float32                // of its place
	drawn bool
	clock time.Time // of the animation, which rests between its turns
	last  time.Time // when it moved last
}

const (
	previewFont   = 22
	previewMargin = 8
	// previewTime is how long new pictures may take in a frame. The others come
	// with the next ones.
	previewTime = 8 * time.Millisecond
)

// word returns a short text to show looks on: the first word of the text that
// gets them.
func (p *previews) word(text *screen.Node) string {
	if text != nil {
		if v := text.Get("text"); v.Kind == screen.String {
			if all := strings.Fields(v.Text); len(all) > 0 {
				r := []rune(all[0])
				return string(r[:min(len(r), 10)])
			}
		}
	}
	return "Text"
}

// begin takes note of what the looks are for.
func (p *previews) begin(text *screen.Node) {
	like := &screen.Node{Type: "Text", OneLine: true}
	if text != nil && text.Type == "Text" {
		for _, name := range []string{"style", "font", "bold", "italic", "color"} {
			set(like, name, text.Get(name))
		}
	}
	if like.Get("bold").Kind == screen.NoValue && like.Get("style").Kind == screen.NoValue {
		like.Set("bold", screen.NameValue("true"))
	}
	like.Set("text", screen.StringValue(p.word(text)))
	like.Set("size", screen.NumberValue(previewFont))
	// What the file declares can have a name in the look.
	if f := p.ed.file; f != nil {
		for _, it := range f.Root.Items {
			if it.Property {
				like.Items = append([]*screen.Item{{Name: it.Name, Property: true, Value: it.Value}}, like.Items...)
			}
		}
	}
	if of := like.String(); p.kept == nil || of != p.of {
		p.of, p.kept = of, map[string]*preview{}
	}
}

// make builds the text with a look, or without if it is nil.
func (p *previews) make(look *screen.Node) *preview {
	pre := &preview{}
	f, err := screen.Parse("", p.of)
	if err != nil {
		return pre
	}
	if look != nil {
		f.Root.Insert(0, look.Clone())
	}
	v, err := screen.Build(p.ed.name, f, p.ed.options)
	if err != nil {
		return pre
	}
	for w := v.Root; w != nil; { // the text may stand in a box of its own
		if text, ok := w.(*primitives.TextWidget); ok {
			pre.text = text
			break
		}
		all := w.Children()
		if len(all) == 0 {
			break
		}
		w = all[0]
	}
	return pre
}

// draw draws a look in a place. It returns whether the place needs another
// frame. A look of the same key must be the same.
func (p *previews) draw(ctx widget.Context, canvas widget.Canvas, b geometry.Rect, key string, look func() *screen.Node, moves bool) (again bool) {
	back, ok := p.ed.options.Look.Colors["background"]
	if !ok {
		back = widget.Hex(0x24282F)
	}
	canvas.DrawRoundRect(b, back, 4)
	now := ctx.Now()
	if now != p.frame {
		p.frame, p.spent = now, 0
	}
	e := p.kept[key]
	if e == nil || !e.drawn {
		if p.spent > previewTime {
			return true
		}
		start := time.Now()
		defer func() { p.spent += time.Since(start) }()
	}
	if e == nil {
		e = p.make(look())
		e.clock = now
		p.kept[key] = e
	}
	if e.text == nil {
		canvas.DrawText("?", b, rowFont, warn, false, widget.TextAlignCenter)
		return false
	}
	still := stillContext{Context: ctx, now: e.clock}
	if e.width != b.Width() {
		e.width = b.Width()
		e.text.FontSize(previewFont)
		size := e.text.Layout(still, geometry.Expand())
		if room := b.Width() - 2*previewMargin; size.Width > room && room > 0 {
			e.text.FontSize(max(8, previewFont*room/size.Width))
			size = e.text.Layout(still, geometry.Expand())
		}
	}
	animated := textfx.Animated(e.text.CurrentEffects())
	if moves && animated {
		// It goes on from where it was, also after a rest.
		e.clock = e.clock.Add(max(0, min(now.Sub(e.last), time.Second/10)))
		e.last, still.now = now, e.clock
	}
	size := e.text.Bounds().Size()
	e.text.SetBounds(geometry.NewRect(round(b.Center().X-size.Width/2), round(b.Center().Y-size.Height/2), size.Width, size.Height))
	canvas.PushClip(b)
	e.text.Draw(still, canvas)
	canvas.PopClip()
	e.drawn = true
	return moves && animated
}

func round(v float32) float32 { return float32(int(v + .5)) }

// stillContext is a context at a time of its own, in which nothing asks for
// another frame.
type stillContext struct {
	widget.Context
	now time.Time
}

func (c stillContext) Now() time.Time { return c.now }

func (stillContext) InvalidateRect(geometry.Rect) {}

// Value passes on settings such as those of texts.
func (c stillContext) Value(key any) any {
	if v, ok := c.Context.(widget.ValueProvider); ok {
		return v.Value(key)
	}
	return nil
}

// TextFonts passes on the fonts of the window.
func (c stillContext) TextFonts() widget.TextFonts { return widget.TextFontsOf(c.Context) }

var (
	_ widget.ValueProvider    = stillContext{}
	_ widget.TextFontProvider = stillContext{}
)
