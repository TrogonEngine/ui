// Package style resolves control states and paints boxes without a window,
// widget tree or global theme. Style values are data. The host owns fonts,
// texture lifetimes and executable shaders.
package style

import (
	"image"
	"image/color"
	"math"
)

// State flags may overlap. Disabled controls ignore other interaction flags.
type State uint8

const (
	Hovered State = 1 << iota
	Focused
	Pressed
	Disabled
)

// RGB expands a packed 0xRRGGBB color to opaque sRGB.
func RGB(hex uint32) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

// Brush interpolates vertically from Top to Bottom. Material names a host
// resource. White endpoints leave a texture's colors unchanged.
type Brush struct {
	Top, Bottom color.NRGBA
	Material    string
}

// Solid returns a uniform fill.
func Solid(c color.NRGBA) Brush { return Brush{Top: c, Bottom: c} }

// Stroke sits inside the control's bounds.
type Stroke struct {
	Color color.NRGBA
	Width int
}

// Shadow softens the silhouette over Blur pixels outside the translated box.
type Shadow struct {
	Color  color.NRGBA
	Offset image.Point
	Blur   int
}

// Text describes a face for the host's text shaper.
type Text struct {
	Color color.NRGBA
	Size  int
	Bold  bool
}

// Style is a resolved control appearance in logical units until scaled.
type Style struct {
	Fill    Brush
	Border  Stroke
	Radius  int
	Shadow  Shadow
	Text    Text
	Padding image.Point
}

// Scale returns a copy in physical pixels. Scale lengths exactly once, at the
// viewport boundary. Invalid scales return the zero style.
func (s Style) Scale(factor float64) Style {
	if factor <= 0 || math.IsInf(factor, 0) || math.IsNaN(factor) {
		return Style{}
	}
	if factor == 1 {
		return s
	}
	px := func(v int) int { return int(math.Round(max(-1e7, min(1e7, float64(v)*factor)))) }
	pair := func(v image.Point) image.Point { return image.Pt(px(v.X), px(v.Y)) }
	s.Radius = px(s.Radius)
	s.Border.Width = px(s.Border.Width)
	s.Shadow.Blur = px(s.Shadow.Blur)
	s.Shadow.Offset = pair(s.Shadow.Offset)
	s.Padding = pair(s.Padding)
	s.Text.Size = px(s.Text.Size)
	return s
}

// Rule overrides only the supplied properties. An explicit zero value clears
// a property, e.g. a pointer to an empty Shadow removes elevation on press.
type Rule struct {
	When    State
	Fill    *Brush
	Border  *Stroke
	Radius  *int
	Shadow  *Shadow
	Text    *Text
	Padding *image.Point
}

// Resolve applies matching rules in declaration order. A compound rule
// requires every flag in When. No input or shared palette is mutated.
func (s Style) Resolve(state State, rules ...Rule) Style {
	if state&Disabled != 0 {
		state = Disabled
	}
	for _, r := range rules {
		if state&r.When != r.When {
			continue
		}
		if r.Fill != nil {
			s.Fill = *r.Fill
		}
		if r.Border != nil {
			s.Border = *r.Border
		}
		if r.Radius != nil {
			s.Radius = *r.Radius
		}
		if r.Shadow != nil {
			s.Shadow = *r.Shadow
		}
		if r.Text != nil {
			s.Text = *r.Text
		}
		if r.Padding != nil {
			s.Padding = *r.Padding
		}
	}
	return s
}
