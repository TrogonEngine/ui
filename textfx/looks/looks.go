// Package looks has ready-made effects for text, such as gold or neon. They
// are lists of the effects of package textfx, to use as they are, or to take
// as a start.
package looks

import (
	"slices"

	"github.com/gogpu/ui/textfx"
	"github.com/gogpu/ui/widget"
)

// Look is a named list of effects with settings.
type Look struct {
	Name  string   // as in a .screen file, such as "Gold"
	Doc   string   // what it looks like, and whether it is animated
	Group string   // of similar looks, such as "Metal"
	Tags  []string // more words that a search finds it by, such as "rich"
	// Options are what can be set, the most useful first.
	Options []Option
	// Presets are named settings. The first one is that of the look without
	// any: it has no Settings.
	Presets []Preset

	// Make returns the effects for settings that are complete and in range.
	// Use [Look.Effects], which makes them so.
	Make func(size float32, s Settings) []textfx.Effect
}

// Kind is the type of an [Option].
type Kind uint8

// Kinds of options, and the types of their values.
const (
	Number Kind = iota // float32
	Color              // widget.Color
	Switch             // bool
	Choice             // string
)

// Option is something that can be set in a look.
type Option struct {
	Name     string // as in a .screen file, such as "shine"
	Doc      string
	Kind     Kind
	Min, Max float32  // of a Number
	Choices  []string // of a Choice
	Default  any
}

// Preset is a variant of a look, such as rose gold.
type Preset struct {
	Name     string // as in a .screen file, such as "rose"
	Doc      string
	Settings Settings
}

// Settings are values of options by their name. What is missing has its
// default.
type Settings map[string]any

// Effects returns the effects for text of a font size in points. They grow with
// it, so that a look is the same at every size. preset may be empty. settings
// win over those of the preset. What the look does not have, or has the wrong
// type, is ignored, and numbers are kept within their limits.
func (l Look) Effects(size float32, preset string, settings Settings) []textfx.Effect {
	all := Settings{}
	for _, o := range l.Options {
		all[o.Name] = o.Default
	}
	for _, p := range l.Presets {
		if p.Name == preset {
			l.set(all, p.Settings)
		}
	}
	l.set(all, settings)
	return l.Make(size, all)
}

func (l Look) set(all, from Settings) {
	for _, o := range l.Options {
		v, ok := from[o.Name]
		if !ok {
			continue
		}
		switch x := v.(type) {
		case float32:
			if o.Kind == Number && x == x {
				all[o.Name] = min(max(x, o.Min), o.Max)
			}
		case widget.Color:
			if o.Kind == Color {
				all[o.Name] = x
			}
		case bool:
			if o.Kind == Switch {
				all[o.Name] = x
			}
		case string:
			if o.Kind == Choice && slices.Contains(o.Choices, x) {
				all[o.Name] = x
			}
		}
	}
}

// plain makes a look without options of a function.
func plain(name, doc string, effects func(size float32) []textfx.Effect) Look {
	return Look{Name: name, Doc: doc, Make: func(size float32, _ Settings) []textfx.Effect { return effects(size) }}
}

// All returns every look, in the order of their names.
func All() []Look {
	return []Look{
		plain("Arcade", "The title of an old arcade game, with a thick blue side and letters that move in a wave. It is animated.", Arcade),
		plain("Broken", "White text on a bad screen that tears it apart, for dark places. It is animated.", Broken),
		plain("Burning", "Old paper that burns away at glowing edges. It is animated.", Burning),
		plain("Candy", "Glossy sugar with stripes and a white rim.", Candy),
		plain("Chrome", "Polished metal that mirrors a blue sky and a dark desert.", Chrome),
		plain("Comic", "A loud word from a comic, with printed dots and a red side.", Comic),
		plain("Engraved", "Pressed into the surface behind it.", Engraved),
		plain("Glass", "Clear glass that lets the picture behind it through.", Glass),
		plain("Gold", "Polished gold on a dark rim.", Gold),
		plain("Hologram", "Blue light with lines that run through it, for dark places. It is animated.", Hologram),
		plain("Ice", "A cut block of ice with a cold glow.", Ice),
		plain("Lava", "A dark crust with cracks of hot lava that flow. It is animated.", Lava),
		plain("Lifted", "Floats a little above what is behind it, with a soft shadow.", Lifted),
		plain("Neon", "Letters full of pink light, for dark places.", Neon),
		plain("Outlined", "White with a dark edge, readable on any picture.", Outlined),
		plain("Rainbow", "All colors from left to right, with light of the same colors around.", Rainbow),
		plain("Silver", "Soft polished silver.", Silver),
		plain("Stone", "Old stone with moss on it.", Stone),
		plain("Sunset", "The warm stripes of an evening sky that the sea mirrors.", Sunset),
		plain("Toxic", "Slime that glows green.", Toxic),
		plain("Tubes", "The blue glass tubes of an open sign, for dark places.", Tubes),
	}
}

func rgb(hex uint32) widget.Color { return widget.Hex(hex) }

func rgba(hex uint32, alpha float32) widget.Color { return widget.Hex(hex).WithAlpha(alpha) }

func solid(hex uint32, alpha float32) textfx.Paint { return textfx.Solid(rgba(hex, alpha)) }

// paint returns a paint of colors that are evenly spaced.
func paint(kind textfx.Kind, angle float32, hex ...uint32) textfx.Paint {
	p := textfx.Paint{Kind: kind, Angle: angle}
	for _, h := range hex {
		p.Colors = append(p.Colors, rgb(h))
	}
	return p
}

// down returns a paint from top to bottom.
func down(hex ...uint32) textfx.Paint { return paint(textfx.Linear, 90, hex...) }

// deep returns a paint that follows the shape of the letters.
func deep(hex ...uint32) textfx.Paint { return paint(textfx.Contour, 0, hex...) }

// stop is a color and where it is, in percent.
type stop struct {
	at  float32
	hex uint32
}

func stops(all ...stop) textfx.Paint {
	p := textfx.Paint{Angle: 90}
	for _, s := range all {
		p.Colors = append(p.Colors, rgb(s.hex))
		p.Stops = append(p.Stops, s.at/100)
	}
	return p
}

// Arcade is the title of an old arcade game, with a thick blue side.
func Arcade(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Extrude{Depth: 10 * s, Angle: 90, Spread: 5 * s, Paint: solid(0x05021c, 1)},
		textfx.Extrude{Depth: 8 * s, Angle: 90, Spread: 3 * s, Shade: 0.5, Paint: down(0x3f8cff, 0x1230b0)},
		textfx.Outline{Width: 3 * s, Paint: solid(0x0a0430, 1)},
		textfx.Fill{Paint: stops(stop{0, 0xfff79a}, stop{48, 0xffc21f}, stop{52, 0xff7a1a}, stop{100, 0xf01f78})},
		textfx.Bevel{Depth: 5 * s, Light: -90, Elevation: 45, Shine: 0.3, Highlight: rgb(0xffffe0), Shade: rgba(0x7a0038, 0.7)},
		textfx.Move{Motion: textfx.Wave, Size: 5 * s, Delay: 0.1},
	}
}

// Broken is white text on a bad screen.
func Broken(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Glow{Size: 18 * s, Strength: 0.35, Paint: solid(0x9fb8ff, 1)},
		textfx.Fill{Paint: solid(0xf2f5ff, 1)},
		textfx.Pattern{Figure: textfx.Stripes, Size: 4 * s, Angle: 90, Amount: 0.4, Soft: 1 * s, Paint: solid(0x0a1030, 0.35)},
		textfx.Glitch{Size: 14 * s, Speed: 5, Seed: 9},
	}
}

// Burning is old paper that burns away.
func Burning(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Fill{Paint: down(0xffefcc, 0xe3bd80, 0x8a4a1c)},
		textfx.Pattern{Figure: textfx.Noise, Size: 24 * s, Amount: 0.45, Soft: 9 * s, Angle: 90, Paint: solid(0x4a1e08, 0.55)},
		textfx.Bevel{Depth: 3 * s, Round: 0.6, Soft: 1 * s, Light: -120, Shine: 0.2, Shade: rgba(0x2a0d02, 0.8)},
		textfx.Dissolve{Amount: 0.17, Size: 42 * s, Edge: 5 * s, Seed: 11, Paint: deep(0xfff6c0, 0xffa01e, 0xd92a00, 0x2a0800)},
		textfx.Glow{Size: 34 * s, Strength: 0.7, Flicker: 0.35, Speed: 1.5, Paint: deep(0xff9a2a, 0xe03a00, 0x6a0c00)},
	}
}

// Candy is glossy sugar with stripes and a white rim.
func Candy(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{Y: 5 * s, Blur: 9 * s, Spread: 4 * s, Paint: solid(0xa01048, 0.45)},
		textfx.Outline{Width: 4.5 * s, Paint: down(0xffffff, 0xffe3ee)},
		textfx.Fill{Paint: down(0xff6fa8, 0xf0307a)},
		textfx.Pattern{Figure: textfx.Stripes, Size: 15 * s, Angle: 30, Amount: 0.42, Paint: solid(0xfff4f8, 1)},
		textfx.Bevel{Depth: 9 * s, Round: 1, Soft: 2 * s, Light: -105, Elevation: 55, Shine: 1, Shade: rgba(0xa8003f, 0.75)},
	}
}

// Chrome is polished metal that mirrors a blue sky and a dark desert.
func Chrome(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{Y: 6 * s, Blur: 12 * s, Paint: solid(0x000000, 0.6)},
		textfx.Outline{Width: 1.5 * s, Offset: 2.5 * s, Paint: down(0xffffff, 0x8fa6c8)},
		textfx.Outline{Width: 2.5 * s, Paint: solid(0x0b1024, 1)},
		textfx.Bevel{Depth: 5 * s, Round: 0.6, Soft: 0.8 * s, Light: -100, Elevation: 45, Shine: 0.9,
			Highlight: rgb(0xffffff), Shade: rgba(0x05081a, 0.4),
			Mirror: stops(stop{0, 0x1c56b8}, stop{25, 0x5fb0f0}, stop{42, 0xd4f0ff}, stop{50, 0xffffff}, stop{52, 0x1a0f1c},
				stop{62, 0x5a3440}, stop{80, 0xc89a80}, stop{100, 0xfff0dc})},
	}
}

// Comic is a loud word from a comic.
func Comic(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Extrude{Depth: 15 * s, Angle: 55, Spread: 7.5 * s, Paint: solid(0x16121f, 1)},
		textfx.Extrude{Depth: 13 * s, Angle: 55, Spread: 4 * s, Shade: 0.6, Paint: solid(0xe0182a, 1)},
		textfx.Outline{Width: 4 * s, Paint: solid(0x16121f, 1)},
		textfx.Fill{Paint: down(0xfff45c, 0xffc21a, 0xff8a14)},
		textfx.Pattern{Figure: textfx.Dots, Size: 6.5 * s, Amount: 0.4, Angle: 30, Paint: textfx.Paint{
			Angle: 90, Colors: []widget.Color{rgba(0xff5a0a, 0), rgba(0xff5a0a, 0.25), rgba(0xf2360a, 0.9)}}},
		textfx.Outline{Width: 1.8 * s, Offset: -1.8 * s, Paint: solid(0xfffbe0, 1)},
	}
}

// Engraved is pressed into the surface behind it.
func Engraved(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{Y: 1.6 * s, Blur: 0.8 * s, Paint: solid(0xffffff, 0.45)},
		textfx.Fill{Paint: textfx.Paint{Angle: 90, Colors: []widget.Color{rgba(0x000000, 0.5), rgba(0x000000, 0.34)}}},
		textfx.Shadow{Inner: true, Y: 2.4 * s, Blur: 4 * s, Paint: solid(0x000000, 0.7)},
	}
}

// Glass is clear glass that lets the picture behind it through.
func Glass(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{Y: 4 * s, Blur: 12 * s, Paint: solid(0x000000, 0.4)},
		textfx.Fill{Paint: textfx.Solid(widget.ColorTransparent)},
		textfx.Bevel{Depth: 6 * s, Round: 1, Soft: 1.5 * s, Light: -115, Elevation: 45, Shine: 1, Shade: rgba(0x000820, 0.25),
			Mirror: textfx.Paint{
				Colors: []widget.Color{rgba(0xffffff, 0.95), rgba(0xffffff, 0.5), rgba(0xe6f4ff, 0.3), rgba(0xd0e8ff, 0.12), rgba(0xffffff, 0.22), rgba(0xffffff, 0.75)},
				Stops:  []float32{0, 0.2, 0.48, 0.52, 0.8, 1},
			}},
		textfx.Outline{Width: 0.9 * s, Offset: -0.9 * s, Paint: textfx.Paint{Angle: 90, Colors: []widget.Color{rgba(0xffffff, 0.9), rgba(0xffffff, 0.35)}}},
	}
}

// Gold is polished gold on a dark rim.
func Gold(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{Y: 7 * s, Blur: 14 * s, Paint: solid(0x000000, 0.6)},
		textfx.Extrude{Depth: 6 * s, Angle: 90, Spread: 2 * s, Shade: 0.4, Paint: down(0x7a4508, 0x2e1503)},
		textfx.Outline{Width: 2 * s, Paint: solid(0x4a2605, 1)},
		textfx.Bevel{Depth: 6 * s, Round: 0.5, Soft: 1 * s, Light: -115, Elevation: 45, Shine: 0.7,
			Highlight: rgb(0xfffbe0), Shade: rgba(0x5a2a00, 0.5),
			Mirror: stops(stop{0, 0xfffdf0}, stop{22, 0xffe68c}, stop{44, 0xf3b52b}, stop{50, 0xfff3bd}, stop{53, 0xa05c0a},
				stop{70, 0xe8a526}, stop{85, 0xffe890}, stop{100, 0x6e3a04})},
	}
}

// Hologram is blue light with lines that run through it.
func Hologram(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Glow{Size: 30 * s, Strength: 0.6, Paint: solid(0x21d3f3, 1)},
		textfx.Fill{Paint: textfx.Paint{Angle: 20, Colors: []widget.Color{rgba(0x18c8ff, 0.6), rgba(0x3dffd8, 0.45), rgba(0x8a7bff, 0.6)}}},
		textfx.Glow{Inner: true, Size: 9 * s, Strength: 0.7, Paint: solid(0x8ff4ff, 1)},
		textfx.Pattern{Figure: textfx.Stripes, Size: 4.5 * s, Amount: 0.45, Soft: 1 * s, Angle: 90, Speed: 1.5, Paint: solid(0x00222e, 0.6)},
		textfx.Outline{Width: 1.3 * s, Offset: -1.3 * s, Paint: solid(0xd2fff8, 0.95)},
		textfx.Glitch{Size: 2.5 * s, Speed: 2, Seed: 4},
	}
}

// Ice is a cut block of ice with a cold glow.
func Ice(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Glow{Size: 26 * s, Strength: 0.55, Paint: solid(0x7fd8ff, 1)},
		textfx.Outline{Width: 2 * s, Paint: down(0x3f9fd8, 0x124a80)},
		textfx.Fill{Paint: down(0xe8fbff, 0x8fdcfa, 0x2f86c8)},
		textfx.Bevel{Depth: 11 * s, Light: -125, Elevation: 45, Shine: 0.8, Shade: rgba(0x063a70, 0.55),
			Mirror: textfx.Paint{
				Colors: []widget.Color{rgba(0xffffff, 1), rgba(0xd8f6ff, 0.9), rgba(0x8fdcfa, 0.35), rgba(0x2f86c8, 0.45), rgba(0x6cc4f0, 0.6), rgba(0x0f4f90, 0.9)},
				Stops:  []float32{0, 0.25, 0.48, 0.54, 0.75, 1},
			}},
		textfx.Pattern{Figure: textfx.Noise, Size: 34 * s, Amount: 0.4, Soft: 3 * s, Paint: solid(0xffffff, 0.3)},
		textfx.Outline{Width: 0.9 * s, Offset: -0.9 * s, Paint: textfx.Paint{Angle: 90, Colors: []widget.Color{rgba(0xffffff, 1), rgba(0xbfeeff, 0.5)}}},
	}
}

// Lava is a dark crust over hot lava that flows.
func Lava(size float32) []textfx.Effect {
	s := size / 100
	face := deep(0x8a2a0c, 0x3c120a, 0x2a0e0a)
	// All of them have the same clouds, so that each color is a line around
	// the next one: cracks with a hot middle.
	rock := func(amount float32, p textfx.Paint) textfx.Effect {
		return textfx.Pattern{Figure: textfx.Noise, Size: 26 * s, Amount: amount, Soft: 2 * s, Angle: -90, Speed: 0.12, Paint: p}
	}
	return []textfx.Effect{
		textfx.Glow{Size: 40 * s, Strength: 0.8, Pulse: 0.25, Speed: 0.4, Paint: deep(0xff7a1a, 0xff2a00, 0x8a0a00)},
		textfx.Outline{Width: 2 * s, Paint: solid(0x1a0502, 1)},
		textfx.Fill{Paint: face},
		rock(0.62, down(0xb82000, 0xe03a00)),
		rock(0.57, down(0xff6a00, 0xff9a1a)),
		rock(0.53, down(0xffc93a, 0xfff3a0)),
		rock(0.47, down(0xff6a00, 0xff9a1a)),
		rock(0.43, down(0xb82000, 0xe03a00)),
		rock(0.38, face),
		textfx.Bevel{Depth: 7 * s, Round: 1, Soft: 2 * s, Light: -90, Elevation: 50, Shine: 0.6, Highlight: rgb(0xffd08a), Shade: rgba(0x100200, 0.7)},
		textfx.Outline{Width: 1 * s, Offset: -1 * s, Paint: solid(0xff7a1a, 0.75)},
	}
}

// Lifted floats a little above what is behind it. It keeps the text's color.
func Lifted(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{Y: 8 * s, Blur: 18 * s, Paint: solid(0x000000, 0.3)},
		textfx.Shadow{Y: 2 * s, Blur: 4 * s, Paint: solid(0x000000, 0.35)},
	}
}

// Neon is a letter full of light.
func Neon(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Glow{Size: 60 * s, Strength: 0.55, Paint: solid(0xd400ff, 1)},
		textfx.Glow{Size: 26 * s, Strength: 0.9, Heat: 0.15, Paint: solid(0xff1f8f, 1)},
		textfx.Fill{Paint: deep(0xff3f9f, 0xff9fd0, 0xffffff)},
	}
}

// Outlined is white with a dark edge, readable on any picture.
func Outlined(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{Y: 2 * s, Blur: 8 * s, Spread: 3 * s, Paint: solid(0x000000, 0.45)},
		textfx.Outline{Width: 4 * s, Paint: solid(0x14161c, 1)},
		textfx.Fill{Paint: solid(0xffffff, 1)},
	}
}

// Rainbow has all colors from left to right, and light of the same.
func Rainbow(size float32) []textfx.Effect {
	s := size / 100
	all := paint(textfx.Linear, 0, 0xff4d6a, 0xffa52e, 0xffe14a, 0x4be08a, 0x3cb4ff, 0xa264ff)
	return []textfx.Effect{
		textfx.Glow{Size: 34 * s, Strength: 0.65, Paint: all},
		textfx.Fill{Paint: all},
		textfx.Bevel{Depth: 8 * s, Round: 1, Soft: 3 * s, Light: -100, Elevation: 50, Shine: 0.7, Shade: rgba(0x100030, 0.45)},
		textfx.Outline{Width: 1.2 * s, Offset: -1.2 * s, Paint: solid(0xffffff, 0.55)},
	}
}

// Silver is brushed silver with a soft edge.
func Silver(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{Y: 5 * s, Blur: 10 * s, Paint: solid(0x000000, 0.5)},
		textfx.Outline{Width: 1.6 * s, Paint: solid(0x2c3038, 1)},
		textfx.Bevel{Depth: 5 * s, Round: 0.8, Soft: 1.5 * s, Light: -115, Elevation: 50, Shine: 0.4, Shade: rgba(0x1a1e28, 0.5),
			Mirror: stops(stop{0, 0xffffff}, stop{30, 0xe8ebf0}, stop{47, 0xb9bfc9}, stop{54, 0x8d949f}, stop{70, 0xc3c8d0},
				stop{85, 0xf2f4f7}, stop{100, 0x596070})},
	}
}

// Stone is old stone with moss on it.
func Stone(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Shadow{X: 3 * s, Y: 6 * s, Blur: 10 * s, Paint: solid(0x000000, 0.55)},
		textfx.Extrude{Depth: 8 * s, Angle: 70, Shade: 0.5, Paint: solid(0x5d564c, 1)},
		textfx.Fill{Paint: down(0xe0d8c8, 0xa49b8a)},
		textfx.Pattern{Figure: textfx.Noise, Size: 5 * s, Amount: 0.45, Soft: 2 * s, Paint: solid(0x3a342a, 0.35)},
		textfx.Pattern{Figure: textfx.Noise, Size: 30 * s, Amount: 0.45, Soft: 10 * s, Paint: solid(0x4a4234, 0.4)},
		textfx.Pattern{Figure: textfx.Noise, Size: 44 * s, Amount: 0.3, Soft: 3 * s, Paint: solid(0x5f7a2c, 0.6)},
		textfx.Bevel{Depth: 6 * s, Round: 0.4, Soft: 1.5 * s, Light: -120, Elevation: 40, Highlight: rgb(0xfff6e0), Shade: rgba(0x14100a, 0.85)},
	}
}

// Sunset has the warm stripes of an evening sky.
func Sunset(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Fill{Paint: down(0xfff3a8, 0xffb13d, 0xff4d6d, 0xc81f8f)},
		textfx.Pattern{Figure: textfx.Stripes, Size: 8 * s, Angle: 90, Amount: 0.38, Paint: textfx.Paint{
			Angle: 90, Colors: []widget.Color{rgba(0x2b1055, 0), rgba(0x2b1055, 0), rgba(0x2b1055, 1)}, Stops: []float32{0, 0.42, 0.6}}},
		textfx.Reflection{Height: 0.5, Gap: 8 * s, Opacity: 0.45},
		textfx.Glow{Size: 46 * s, Strength: 0.6, Paint: down(0xffa04a, 0xff3d7a)},
	}
}

// Toxic is slime that glows green.
func Toxic(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Glow{Size: 34 * s, Strength: 0.8, Paint: solid(0x7dff1a, 1)},
		textfx.Outline{Width: 3 * s, Paint: solid(0x0d1f05, 1)},
		textfx.Fill{Paint: deep(0x1c7a0a, 0x7fe61f, 0xe4ff8a)},
		textfx.Pattern{Figure: textfx.Noise, Size: 14 * s, Amount: 0.35, Soft: 5 * s, Paint: solid(0x2f9a10, 0.4)},
		textfx.Bevel{Depth: 9 * s, Round: 1, Soft: 3 * s, Light: -115, Elevation: 55, Shine: 1, Shade: rgba(0x062a02, 0.85)},
	}
}

// Tubes are the glass tubes of an open sign.
func Tubes(size float32) []textfx.Effect {
	s := size / 100
	return []textfx.Effect{
		textfx.Fill{Paint: textfx.Solid(widget.ColorTransparent)},
		textfx.Glow{Size: 36 * s, Strength: 0.7, Paint: solid(0x19a8ff, 1)},
		textfx.Glow{Size: 20 * s, Strength: 0.35, Inner: true, Paint: solid(0x19a8ff, 1)},
		textfx.Outline{Width: 5 * s, Offset: -2.5 * s, Soft: 0.6 * s, Paint: solid(0x2cc4ff, 1)},
		textfx.Outline{Width: 2 * s, Offset: -1 * s, Soft: 0.8 * s, Paint: solid(0xf2fdff, 1)},
	}
}
