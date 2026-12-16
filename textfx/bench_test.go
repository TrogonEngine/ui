package textfx

import (
	"testing"
	"time"
)

// benchText is a title of about 600 x 100 points at scale 2.
func benchText(b *testing.B, smooth Antialias) *Text {
	return textAs(b, "Golden Age", 104, 2, smooth)
}

func benchEffects(more ...Effect) []Effect {
	return append([]Effect{
		Shadow{Y: 5, Blur: 10, Paint: solid(0x000000)},
		Glow{Size: 20, Flicker: 0.5, Paint: solid(0xff8a1a)},
		Outline{Width: 3, Paint: solid(0x3d1f04)},
		Fill{Paint: colors(Linear, 90, 0xfff6c8, 0xf7cf52, 0xc8860e)},
		Bevel{Depth: 4, Round: 0.5, Light: -120, Shine: 0.5},
	}, more...)
}

func benchmark(b *testing.B, smooth Antialias, effects []Effect, fresh bool) {
	text := benchText(b, smooth)
	var r Renderer
	now := time.Duration(0)
	if !fresh {
		r.Draw(text, effects, 0)
	}
	b.ReportAllocs()
	for b.Loop() {
		if fresh {
			r = Renderer{}
		}
		now += 16 * time.Millisecond
		if img, _ := r.Draw(text, effects, now); img == nil {
			b.Fatal("no picture")
		}
	}
}

func benchmarkAll(b *testing.B, effects []Effect, fresh bool) {
	b.Run("Normal", func(b *testing.B) { benchmark(b, Normal, effects, fresh) })
	b.Run("High", func(b *testing.B) { benchmark(b, High, effects, fresh) })
	b.Run("Off", func(b *testing.B) { benchmark(b, Off, effects, fresh) })
}

func BenchmarkFirst(b *testing.B) { benchmarkAll(b, benchEffects(), true) }
func BenchmarkFrame(b *testing.B) { benchmarkAll(b, benchEffects(), false) }
func BenchmarkMove(b *testing.B) {
	benchmarkAll(b, benchEffects(Move{Motion: Wave, Size: 8}), false)
}
