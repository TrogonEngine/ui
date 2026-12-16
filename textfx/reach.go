package textfx

import (
	"math"

	"github.com/trogonengine/ui/geometry"
)

// blurReach is how far a blur spreads, in standard deviations. See [blur].
const blurReach = 3

// Reach returns how far effects paint outside a text of the given size, in
// points. It does not depend on the time, and has room for letters that stick
// out of the text a little, as slanted ones do. Without effects it is zero.
func Reach(effects []Effect, size geometry.Size) geometry.Insets {
	if len(effects) == 0 {
		return geometry.Insets{}
	}
	size = cleanSize(size)
	r := reachOf(clean(effects), size)
	over := min(size.Height/8, 32)
	return geometry.Insets{
		Left:   min(r.Left+over, maxReach),
		Top:    min(r.Top+over, maxReach),
		Right:  min(r.Right+over, maxReach),
		Bottom: min(r.Bottom+over, maxReach),
	}
}

func cleanSize(s geometry.Size) geometry.Size {
	return geometry.Size{Width: num(s.Width, 0, maxText, 0), Height: num(s.Height, 0, maxText, 0)}
}

// reachOf returns how far clean effects paint outside the letters.
func reachOf(effects []Effect, size geometry.Size) geometry.Insets {
	move := moveReach(effects, size)
	var all geometry.Insets
	grow := func(x, y, by float32) {
		all.Left = max(all.Left, by-x)
		all.Right = max(all.Right, by+x)
		all.Top = max(all.Top, by-y)
		all.Bottom = max(all.Bottom, by+y)
	}
	for _, e := range effects {
		switch e := e.(type) {
		case Outline:
			grow(0, 0, e.Offset+e.Width+e.Soft+1)
		case Shadow:
			if !e.Inner {
				grow(e.X, e.Y, e.Spread+e.Blur/2*blurReach+1)
			}
		case Glow:
			if !e.Inner {
				grow(0, 0, e.Size+1)
			}
		case Extrude:
			x, y := direction(e.Angle)
			grow(x*e.Depth, y*e.Depth, e.Spread+1)
			grow(0, 0, e.Spread+1)
		case Func:
			grow(0, 0, e.Reach)
		case Glitch:
			all.Left += e.Size
			all.Right += e.Size
		case Reflection:
			// Letters that move are mirrored from where they stood.
			all.Bottom = max(all.Bottom, e.Gap+e.Height*size.Height-move.Bottom)
		}
	}
	all.Left += move.Left
	all.Right += move.Right
	all.Top += move.Top
	all.Bottom += move.Bottom
	return all
}

// sourceReach returns how far around the letters, in points, the effects must
// know the distance and the blur, wherever they then paint it.
func sourceReach(effects []Effect) float32 {
	var far float32
	for _, e := range effects {
		switch e := e.(type) {
		case Outline:
			far = max(far, e.Offset+e.Width+e.Soft)
		case Shadow:
			spread := e.Spread
			if e.Inner {
				spread = -spread
			}
			far = max(far, max(spread, 0)+e.Blur/2*blurReach)
		case Glow:
			far = max(far, e.Size)
		case Extrude:
			far = max(far, e.Spread)
		case Bevel:
			far = max(far, e.Soft/2*blurReach)
		}
	}
	return far
}

// moveReach returns how far letters leave their place.
func moveReach(effects []Effect, size geometry.Size) geometry.Insets {
	var left, up, down float32
	for _, e := range effects {
		switch e := e.(type) {
		case Move:
			by := abs(e.Size)
			switch e.Motion {
			case Wave:
				up, down = up+by, down+by
			case Shake:
				left, up, down = left+by, up+by, down+by
			case Swing:
				// No letter is wider than the text, which may be one word.
				turn := min(float64(by), 180) * math.Pi / 180
				sin := float32(math.Sin(min(turn, math.Pi/2)))
				back := float32(1 - math.Cos(turn))
				left += sin*size.Height + back*size.Width/2
				up += sin*size.Width/2 + back*size.Height
				down += sin*size.Width/2 + back*size.Height
			case Bounce:
				up += max(e.Size, 0)
				down += max(-e.Size, 0)
			case Breathe:
				left += by / 100 * size.Width / 2
				up += by / 100 * size.Height
				down += by / 100 * size.Height
			}
		case Reveal:
			switch e.Entrance {
			case Rise:
				down += riseHeight * size.Height
			case Drop:
				up += riseHeight * size.Height
			case Zoom:
				left += zoomOver * size.Width / 2
				up += zoomOver * size.Height
				down += zoomOver * size.Height
			case Focus:
				by := focusBlur * blurReach * size.Height
				left, up, down = left+by, up+by, down+by
			}
		}
	}
	if left+up+down > 0 {
		// Letters between two pixels have softer edges.
		left, up, down = left+1, up+1, down+1
	}
	return geometry.Insets{Left: left, Right: left, Top: up, Bottom: down}
}

// direction returns the unit vector of an angle in degrees.
func direction(degrees float32) (x, y float32) {
	sin, cos := math.Sincos(float64(degrees) * math.Pi / 180)
	return float32(cos), float32(sin)
}

func abs(v float32) float32 { return max(v, -v) }
