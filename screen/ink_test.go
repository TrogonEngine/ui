package screen

import (
	"image"
	"image/color"
	"testing"

	"github.com/trogonengine/ui/widget"
)

// An icon of one gray gets the color, and a picture does not.
func TestInked(t *testing.T) {
	icon := func(c ...color.NRGBA) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
		for i, c := range c {
			img.SetNRGBA(i, 1, c)
		}
		return img
	}
	ink := widget.RGBA8(10, 20, 30, 255)
	cream, red := color.NRGBA{255, 243, 217, 255}, color.NRGBA{220, 30, 30, 255}
	half := cream
	half.A = 128
	out := inked(icon(cream, half), ink)
	if c := color.NRGBAModel.Convert(out.At(0, 1)); c != (color.NRGBA{10, 20, 30, 255}) {
		t.Errorf("the icon is %v", c)
	}
	if c := color.NRGBAModel.Convert(out.At(1, 1)).(color.NRGBA); c.A != 128 {
		t.Errorf("its edge is %v", c)
	}
	full := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for i := range full.Pix {
		full.Pix[i] = 255
	}
	for name, img := range map[string]image.Image{
		"red": icon(red), "two": icon(cream, color.NRGBA{20, 20, 20, 255}), "nothing": icon(), "a full picture": full,
	} {
		if inked(img, ink) != img {
			t.Errorf("%s has another color", name)
		}
	}
}
