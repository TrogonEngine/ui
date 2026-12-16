package game

import "github.com/trogonengine/ui/glass"

// Styles returns the styles of this package by name. Games have "trogon"
// unless they choose another one.
//
// Of glass are "glass", "clear", "frosted", "light" and "prism", which have
// no color of their own, and "aurora", "ember", "ice" and "obsidian". Plain
// are "trogon", "blueprint", "contrast", "neon", "paper" and "terminal".
func Styles() map[string]Style {
	own := Style{
		Title: "Trogon", Ground: glass.Hex(0x061B2A), Raised: glass.Hex(0x0B3450), Ink: glass.Hex(0xFFF3D9),
		Focus: glass.Hex(0xFFCA3A), Low: glass.Hex(0xFF5A36), Good: glass.Hex(0x3CE7BD), Plate: .78, Corner: 4,
	}
	all := map[string]Style{trogon: own}
	glassStyles(all, own)
	plainStyles(all)
	return all
}

func glassStyles(all map[string]Style, own Style) {
	of := func(title string, m glass.Material) Style {
		s := own
		s.Title, s.Glass, s.Corner, s.Plate = title, &m, 26, .82
		s.Ground, s.Raised, s.Ink = glass.Hex(0x10141C), glass.Hex(0x2A313D), glass.Hex(0xFFFFFF)
		s.Focus, s.Low = glass.Hex(0xFFD23F), glass.Hex(0xFF6B4A)
		return s
	}
	all["glass"], all["clear"], all["frosted"] = of("Glass", glass.Regular()), of("Clear glass", glass.Clear()), of("Frosted glass", glass.Frosted())
	all["prism"] = of("Prism", glass.Prism())

	light := of("Light glass", glass.Light())
	light.Ground, light.Raised, light.Ink = glass.Hex(0xF6F8FB), glass.Hex(0xD9E0EA), glass.Hex(0x10141C)
	light.Focus, light.Low, light.Good = glass.Hex(0x0A58D0), glass.Hex(0xB3261E), glass.Hex(0x00573F)
	all["light"] = light

	block := glass.Light() // a thick block, with colors in its edges
	block.Blur, block.Depth, block.Thickness, block.Refraction, block.Dispersion = 2.5, 28, 46, 1.2, .8
	block.Tint, block.Shine = glass.Hex(0xDDF1FF).Alpha(.42), 1
	ice := light
	ice.Title, ice.Glass, ice.Corner = "Ice", &block, 30
	ice.Ground, ice.Raised, ice.Ink, ice.Focus = glass.Hex(0xEAF6FF), glass.Hex(0xC4DFF2), glass.Hex(0x06263B), glass.Hex(0x0062B8)
	all["ice"] = ice

	m := glass.Regular()
	m.Blur, m.Saturation, m.Dispersion, m.Tint = 9, 2, .8, glass.Hex(0x3A1C8C).Alpha(.62)
	aurora := of("Aurora", m)
	aurora.Ground, aurora.Raised, aurora.Ink = glass.Hex(0x120A2E), glass.Hex(0x2B1D5C), glass.Hex(0xF3EFFF)
	aurora.Focus, aurora.Low, aurora.Good = glass.Hex(0x5CF2C8), glass.Hex(0xFF7A9A), glass.Hex(0x8FD3FF)
	all["aurora"] = aurora

	m = glass.Regular()
	m.Blur, m.Saturation, m.Tint, m.Light = 4, 1.3, glass.Hex(0x6B2A06).Alpha(.55), 30
	ember := of("Ember", m)
	ember.Ground, ember.Raised, ember.Ink = glass.Hex(0x1D0E06), glass.Hex(0x43210F), glass.Hex(0xFFF0E0)
	ember.Focus, ember.Low, ember.Good, ember.Corner = glass.Hex(0xFFB347), glass.Hex(0xFF6A5C), glass.Hex(0xB9E769), 14
	all["ember"] = ember

	m = glass.Regular()
	m.Blur, m.Saturation, m.Tint, m.Lightest, m.Shine = 12, .6, glass.Hex(0x050608).Alpha(.7), .08, 1
	obsidian := of("Obsidian", m)
	obsidian.Ground, obsidian.Raised, obsidian.Ink = glass.Hex(0x08090B), glass.Hex(0x24272D), glass.Hex(0xF2F2F0)
	obsidian.Focus, obsidian.Corner = glass.Hex(0xE3B341), 10
	all["obsidian"] = obsidian
}

func plainStyles(all map[string]Style) {
	all["blueprint"] = Style{
		Title: "Blueprint", Ground: glass.Hex(0x0A2F63), Raised: glass.Hex(0x15468A), Ink: glass.Hex(0xEAF3FF),
		Focus: glass.Hex(0xFFE08A), Low: glass.Hex(0xFF9C8A), Good: glass.Hex(0x9BF0C3),
		Plate: .88, Edge: glass.Hex(0xEAF3FF).Alpha(.7), EdgeWidth: 1,
	}
	// For those who see little: no color of it is close to another one.
	all["contrast"] = Style{
		Title: "High contrast", Ground: glass.Hex(0x000000), Raised: glass.Hex(0x262626), Ink: glass.Hex(0xFFFFFF),
		Focus: glass.Hex(0xFFE600), Low: glass.Hex(0xFF8A7A), Good: glass.Hex(0x6BFFB0),
		Plate: 1, Corner: 4, Edge: glass.Hex(0xFFFFFF), EdgeWidth: 2,
	}
	all["neon"] = Style{
		Title: "Neon", Ground: glass.Hex(0x0B0618), Raised: glass.Hex(0x2A1554), Ink: glass.Hex(0xF3EAFF),
		Focus: glass.Hex(0xFF4FD0), Low: glass.Hex(0xFF8A3D), Good: glass.Hex(0x3DFFD0),
		Plate: .84, Corner: 8, Edge: glass.Hex(0x3DE8FF), EdgeWidth: 1.5,
	}
	all["paper"] = Style{
		Title: "Paper", Ground: glass.Hex(0xF6EEDD), Raised: glass.Hex(0xE2D5BA), Ink: glass.Hex(0x2B2118),
		Focus: glass.Hex(0x1F5A96), Low: glass.Hex(0xB3261E), Good: glass.Hex(0x2C6431),
		Plate: .94, Corner: 3, Edge: glass.Hex(0x2B2118).Alpha(.35), EdgeWidth: 1,
	}
	all["terminal"] = Style{
		Title: "Terminal", Ground: glass.Hex(0x030B05), Raised: glass.Hex(0x0E2A16), Ink: glass.Hex(0x86FFA3),
		Focus: glass.Hex(0xFFB82E), Low: glass.Hex(0xFF6B5C), Good: glass.Hex(0x7DE8FF),
		Plate: .9, Edge: glass.Hex(0x86FFA3).Alpha(.55), EdgeWidth: 1,
	}
}
