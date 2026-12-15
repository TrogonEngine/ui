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
