package game

import (
	"testing"
	"testing/fstest"

	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/screen"
)

func TestUI_SetScale(t *testing.T) {
	files := fstest.MapFS{"menu.screen": {Data: []byte(`Column { Button { id: ok; text: "OK"; width: 50%; when width < 900 { width: fill } } }`)}}
	u := New(Options{Options: screen.Options{Files: files}})
	if err := u.Open("menu"); err != nil {
		t.Fatal(err)
	}
	width := func() float32 {
		img, _ := u.Image()
		if img.Rect.Max != u.size {
			t.Errorf("the picture is %v, want %v", img.Rect.Max, u.size)
		}
		return u.Screen("menu").Widget("ok").(interface{ Bounds() geometry.Rect }).Bounds().Width()
	}
	for _, x := range []struct {
		width, height int
		scale, want   float32
	}{
		{1280, 720, 1, 640},
		{3840, 2160, 1, 640}, // the same on every display
		{3840, 2160, 1.5, 853},
		{1920, 1080, 1.25, 512},
		{1080, 1920, 1, 405},
		{1920, 1080, -3, 640}, // means 1
	} {
		u.Resize(x.width, x.height)
		u.SetScale(x.scale)
		if got := width(); got != x.want {
			t.Errorf("%d x %d at %v: the button is %v wide, want %v", x.width, x.height, x.scale, got, x.want)
		}
	}
}
