package textfx

import (
	"image"
	"testing"

)

// near reports whether two colors are the same but for a few steps.
func near(a, b [4]uint8, steps int) bool {
	for i := range a {
		if d := int(a[i]) - int(b[i]); d > steps || d < -steps {
			return false
		}
	}
	return true
}

// A letter that fades in is the whole letter with less alpha.
func TestInnerEffectsFade(t *testing.T) {
	text := boxText(20, 10, 80, 70)
	for _, e := range []Effect{
		Shadow{Inner: true, Y: 2, Blur: 4}, Shadow{Inner: true, X: 3, Spread: 2},
		Glow{Inner: true, Size: 6, Paint: solid(0xff0000)},
	} {
		full, at := paint(t, text, 0, Fill{Paint: solid(0x204060)}, e)
		half, _ := paint(t, text, 0, Fill{Paint: solid(0x204060)}, e, Reveal{Amount: 0.5})
		for _, p := range []image.Point{{50, 40}, {22, 40}, {50, 12}, {79, 69}} {
			want := pixelAt(full, at, p.X, p.Y)
			for i, v := range want {
				want[i] = uint8(float32(v)*0.5 + 0.5)
			}
			if got := pixelAt(half, at, p.X, p.Y); !near(got, want, 2) {
				t.Errorf("%+v at %v: %v, want %v", e, p, got, want)
			}
		}
	}
}

// Where a bevel ends, the surface turns to the light on its way. That is no
// place for a bright spot.
func TestBevelHasNoLine(t *testing.T) {
	const back = 0x40
	for _, round := range []float32{0, 0.5, 1} {
		for step := range 10 {
			text := boxText(20, 10+float64(step)/10, 80, 70)
			img, at := paint(t, text, 0, Fill{Paint: solid(back * 0x010101)}, Bevel{Depth: 8, Round: round, Light: -90, Shine: 0.9})
			last := pixelAt(img, at, 50, 14)[0]
			for y := 15; y < 24; y++ {
				v := pixelAt(img, at, 50, y)[0]
				if round == 0 && v > last+2 {
					t.Errorf("round %g, edge at %d.%d: the light grows from %d to %d at %d", round, 10, step, last, v, y)
				}
				last = v
			}
			if last < back || last > back+1 {
				t.Errorf("the flat surface is %d, want %d", last, back)
			}
		}
	}
}
