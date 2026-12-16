package looks

import (
	"bytes"
	"image"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/trogonengine/ui/textfx"
)

func TestNames(t *testing.T) {
	all := All()
	if !slices.IsSortedFunc(all, func(a, b Look) int { return strings.Compare(a.Name, b.Name) }) {
		t.Error("the looks are not in the order of their names")
	}
	for i, l := range all {
		if i > 0 && l.Name == all[i-1].Name {
			t.Errorf("%s is there twice", l.Name)
		}
		if l.Name != strings.ToUpper(l.Name[:1])+strings.ToLower(l.Name[1:]) || strings.Contains(l.Name, " ") {
			t.Errorf("%q is not a capitalised word", l.Name)
		}
		if _, ok := samples[l.Name]; !ok {
			t.Errorf("%s has no sample", l.Name)
		}
		if !strings.HasSuffix(l.Doc, ".") {
			t.Errorf("%s: %q is not a sentence", l.Name, l.Doc)
		}
		if said := strings.Contains(l.Doc, "animated"); said != textfx.Animated(l.Effects(40)) {
			t.Errorf("%s: the doc says animated = %t", l.Name, said)
		}
	}
}

// Text that is twice as large on a display with half the pixels for a point is
// the same picture.
func TestLooksGrow(t *testing.T) {
	for _, l := range All() {
		word := samples[l.Name].word
		var r textfx.Renderer
		small, at := r.Draw(textOf(t, word, 30, 2, textfx.Normal), l.Effects(30), 0)
		large, largeAt := r.Draw(textOf(t, word, 60, 1, textfx.Normal), l.Effects(60), 0)
		// The room around the text may differ by a pixel.
		area := small.Rect.Add(at).Intersect(large.Rect.Add(largeAt))
		worst := 0
		for y := area.Min.Y; y < area.Max.Y; y++ {
			for x := area.Min.X; x < area.Max.X; x++ {
				a := small.RGBAAt(x-at.X, y-at.Y)
				b := large.RGBAAt(x-largeAt.X, y-largeAt.Y)
				for _, d := range []int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B), int(a.A) - int(b.A)} {
					worst = max(worst, d, -d)
				}
			}
		}
		if worst > 4 {
			t.Errorf("%s does not grow with the text: pixels differ by %d", l.Name, worst)
		}
	}
}

// Nothing is cut at the border of the picture, and all of it is in the reach.
func TestLooksFit(t *testing.T) {
	for _, l := range All() {
		for _, smooth := range []textfx.Antialias{textfx.Normal, textfx.High, textfx.Off} {
			effects := l.Effects(40)
			text := textOf(t, samples[l.Name].word, 40, 1, smooth)
			room := textfx.Reach(effects, text.Size)
			whole := image.Rect(-int(math.Ceil(float64(room.Left))), -int(math.Ceil(float64(room.Top))),
				int(math.Ceil(float64(text.Size.Width+room.Right))), int(math.Ceil(float64(text.Size.Height+room.Bottom))))
			var r textfx.Renderer
			for i := range 3 {
				img, at := r.Draw(text, effects, time.Duration(i)*370*time.Millisecond)
				if !img.Rect.Add(at).In(whole) {
					t.Fatalf("%s: the picture %v is not in %v", l.Name, img.Rect.Add(at), whole)
				}
				for y := range img.Rect.Dy() {
					for x := range img.Rect.Dx() {
						edge := x == 0 || y == 0 || x == img.Rect.Dx()-1 || y == img.Rect.Dy()-1
						if a := img.RGBAAt(x, y).A; edge && a > 6 {
							t.Fatalf("%s: alpha %d at the edge of the picture, %d, %d of %v", l.Name, a, x, y, img.Rect)
						}
					}
				}
			}
		}
	}
}

func TestLooksAreTheSameAgain(t *testing.T) {
	var all sync.WaitGroup
	for _, l := range All() {
		all.Go(func() {
			text := textOf(t, samples[l.Name].word, 36, 1, textfx.Normal)
			var used, fresh textfx.Renderer
			used.Draw(text, Gold(50), 0)
			used.Draw(text, l.Effects(36), time.Second)
			a, _ := used.Draw(text, l.Effects(36), 0)
			b, _ := fresh.Draw(text, l.Effects(36), 0)
			if !bytes.Equal(a.Pix, b.Pix) {
				t.Errorf("%s: the same input paints something else", l.Name)
			}
		})
	}
	all.Wait()
}

func TestOddSizes(t *testing.T) {
	text := textOf(t, "Odd", 30, 1, textfx.Normal)
	for _, l := range All() {
		for _, size := range []float32{0, -5, float32(math.NaN())} {
			new(textfx.Renderer).Draw(text, l.Effects(size), 0)
		}
	}
	new(textfx.Renderer).Draw(text, Comic(float32(math.Inf(1))), 0)
}

// Every look is painted on a title of about 400 x 100 points at scale 2. First
// is the first picture, and Frame the next one of an animation.
func BenchmarkLooks(b *testing.B) {
	for _, l := range All() {
		text := textOf(b, "ROYAL 7", 100, 2, textfx.Normal)
		effects := l.Effects(100)
		b.Run(l.Name+"/First", func(b *testing.B) {
			for b.Loop() {
				var r textfx.Renderer
				r.Draw(text, effects, 0)
			}
		})
		if !textfx.Animated(effects) {
			continue
		}
		b.Run(l.Name+"/Frame", func(b *testing.B) {
			var r textfx.Renderer
			now := time.Duration(0)
			for b.Loop() {
				now += 16 * time.Millisecond
				r.Draw(text, effects, now)
			}
		})
	}
}
