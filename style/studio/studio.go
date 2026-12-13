// Package studio defines Trogon Studio's dark industrial design tokens.
// Each host may copy and customize its theme without changing other screens.
package studio

import (
	"image"
	"image/color"

	"github.com/trogonengine/ui/style"
)

// Packed sRGB values are also usable by icon and text rasterizers.
const (
	Coal     = 0x0b0f15
	Rail     = 0x121820
	Steel    = 0x19212b
	Raised   = 0x222c38
	Bevel    = 0x2d3949
	Edge     = 0x070a0f
	Bright   = 0xe7ecf2
	Quiet    = 0x8e9bac
	Cyan     = 0x58d8c9
	Selected = 0x16393f
	Orange   = 0xff8a3d
)

// Theme stores reusable styles. Button resolves state on a copy.
type Theme struct {
	Action, Secondary, Label             style.Style
	Hover, ActionHover, Down, ActionDown style.Brush
	Ring, MutedBorder                    style.Stroke
	Muted                                style.Text
	Disabled                             style.Brush
}

// Default returns independent Studio tokens in logical pixels.
func Default() Theme {
	solid := func(c uint32) style.Brush { return style.Solid(style.RGB(c)) }
	border := func(c uint32, w int) style.Stroke { return style.Stroke{Color: style.RGB(c), Width: w} }
	base := style.Style{
		Fill: solid(Steel), Border: border(Bevel, 1), Radius: 6,
		Shadow:  style.Shadow{Color: color.NRGBA{A: 90}, Offset: image.Pt(0, 2), Blur: 3},
		Text:    style.Text{Color: style.RGB(Bright), Size: 13, Bold: true},
		Padding: image.Pt(10, 6),
	}
	primary := base
	primary.Fill = solid(Orange)
	primary.Border = border(0xffab71, 1)
	primary.Text.Color = style.RGB(Coal)
	muted := base.Text
	muted.Color = style.RGB(Quiet)
	return Theme{
		Action: primary, Secondary: base,
		Label: style.Style{Text: style.Text{Color: style.RGB(Bright), Size: 14}},
		Hover: solid(Raised), ActionHover: solid(0xffa05c),
		Down: solid(Selected), ActionDown: solid(0xe57228),
		Ring: border(Cyan, 2), MutedBorder: border(Bevel, 1),
		Muted: muted, Disabled: solid(Rail),
	}
}

// Button combines a focus ring with either hover or pressed feedback.
// Press removes elevation. Disabled always suppresses interaction.
func (t Theme) Button(primary bool, state style.State) style.Style {
	base, hover, down := t.Secondary, t.Hover, t.Down
	if primary {
		base, hover, down = t.Action, t.ActionHover, t.ActionDown
	}
	flat := style.Shadow{}
	return base.Resolve(state,
		style.Rule{When: style.Hovered, Fill: &hover},
		style.Rule{When: style.Focused, Border: &t.Ring},
		style.Rule{When: style.Pressed, Fill: &down, Shadow: &flat},
		style.Rule{When: style.Disabled, Fill: &t.Disabled, Border: &t.MutedBorder, Text: &t.Muted, Shadow: &flat},
	)
}

// Caption returns the default label style.
func (t Theme) Caption() style.Style { return t.Label }
