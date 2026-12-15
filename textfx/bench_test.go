package textfx

import (
	"testing"
	"time"
)

// benchText is a title of about 600 x 100 points at scale 2.
func benchText(b *testing.B) *Text { return textOf(b, "Golden Age", 104, 2) }

func benchEffects(more ...Effect) []Effect {
	return append([]Effect{
		Shadow{Y: 5, Blur: 10, Paint: solid(0x000000)},
		Glow{Size: 20, Flicker: 0.5, Paint: solid(0xff8a1a)},
		Outline{Width: 3, Paint: solid(0x3d1f04)},
		Fill{Paint: colors(Linear, 90, 0xfff6c8, 0xf7cf52, 0xc8860e)},
		Bevel{Depth: 4, Round: 0.5, Light: -120, Shine: 0.5},
	}, more...)
}

func benchmark(b *testing.B, effects []Effect, fresh bool) {
	text := benchText(b)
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

func BenchmarkFirst(b *testing.B) { benchmark(b, benchEffects(), true) }
func BenchmarkFrame(b *testing.B) { benchmark(b, benchEffects(), false) }
func BenchmarkMove(b *testing.B) {
	benchmark(b, benchEffects(Move{Motion: Wave, Size: 8}), false)
}

func BenchmarkLooks(b *testing.B) {
	for _, l := range looks() {
		b.Run(l.name, func(b *testing.B) {
			text := textOf(b, l.text, l.size, 2)
			var r Renderer
			r.Draw(text, l.effects, l.at)
			for b.Loop() {
				r.Draw(text, l.effects, l.at)
			}
		})
	}
}
