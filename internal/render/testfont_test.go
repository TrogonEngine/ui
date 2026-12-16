package render

import (
	"encoding/binary"
	"maps"
	"slices"
	"testing"

	"github.com/trogonengine/canvas/text"
)

// FontWith returns a copy of a TrueType font that has glyphs only for the keys
// of chars, each painted as the base font paints its value. It stands in for a
// font that covers another script, without adding one to the repository.
func FontWith(t testing.TB, base []byte, chars map[rune]rune) []byte {
	t.Helper()
	source, err := text.NewFontSource(base)
	if err != nil {
		t.Fatal(err)
	}

	// A cmap with one format 12 subtable: one group for each character.
	be := binary.BigEndian
	cmap := be.AppendUint16(nil, 0)
	cmap = be.AppendUint16(cmap, 1)  // subtables
	cmap = be.AppendUint16(cmap, 3)  // Windows
	cmap = be.AppendUint16(cmap, 10) // full Unicode
	cmap = be.AppendUint32(cmap, 12) // offset
	cmap = be.AppendUint32(cmap, 12<<16)
	cmap = be.AppendUint32(cmap, uint32(16+12*len(chars)))
	cmap = be.AppendUint32(cmap, 0) // language
	cmap = be.AppendUint32(cmap, uint32(len(chars)))
	for _, r := range slices.Sorted(maps.Keys(chars)) {
		gid := source.Parsed().GlyphIndex(chars[r])
		if gid == 0 {
			t.Fatalf("base font has no %q", chars[r])
		}
		cmap = be.AppendUint32(cmap, uint32(r))
		cmap = be.AppendUint32(cmap, uint32(r))
		cmap = be.AppendUint32(cmap, uint32(gid))
	}

	// Append it and point the table directory there.
	out := slices.Clone(base)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	for i := range int(be.Uint16(out[4:])) {
		if entry := out[12+16*i:]; string(entry[:4]) == "cmap" {
			be.PutUint32(entry[8:], uint32(len(out)))
			be.PutUint32(entry[12:], uint32(len(cmap)))
			return append(out, cmap...)
		}
	}
	t.Fatal("base font has no cmap table")
	return nil
}

// HebrewChars maps Hebrew, the space, two digits and a comma to the glyphs a
// [FontWith] paints them with.
var HebrewChars = map[rune]rune{
	'ש': 'W', 'ל': 'H', 'ו': 'i', 'ם': 'O', 'ע': 'Y', 'ָ': '.',
	' ': ' ', '1': '1', '2': '2', ',': ',',
}
