// Package looks has ready-made effects for text, such as gold or neon. They
// are lists of the effects of package textfx, to use as they are, or to take
// as a start.
package looks

import "github.com/gogpu/ui/textfx"

// Look is a named list of effects.
type Look struct {
	Name string // as in a .screen file, such as "Gold"
	Doc  string // one sentence
	// Effects returns the effects for text of a font size in points. They
	// grow with it, so that a look is the same at every size.
	Effects func(size float32) []textfx.Effect
}

// All returns every look, in the order of their names.
func All() []Look { return nil }
