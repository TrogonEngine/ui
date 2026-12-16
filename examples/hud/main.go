// Example: a HUD of your own.
//
// A diver's visor, made in three ways that fit together:
//
//   - ui/*.screen: files with the layout and with shapes of your own (Shape).
//     A saved change shows at once.
//   - ui/night.style: colors of a style. A saved change shows at once.
//   - look.go and sonar.go: a style and a widget in Go, for all that files
//     cannot say. "uiscreen run" builds and starts the game again after a
//     change, and it goes on where it was.
//
// Run it from the root of the repository, and change any of these files:
//
//	go run ./cmd/uiscreen run ./examples/hud
//
// Esc opens the menu. See README.md for how to make your own.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"image/png"
	"io/fs"
	"log"
	"os"
	"time"

	_ "github.com/trogonengine/canvas/gpu" // draws on the GPU

	gogpu "github.com/trogonengine/platform"

	"github.com/trogonengine/ui/app"
	"github.com/trogonengine/ui/desktop"
	"github.com/trogonengine/ui/glass"
	"github.com/trogonengine/ui/screen"
	"github.com/trogonengine/ui/screen/game"
)

//go:embed ui
var embedded embed.FS

func main() {
	folder := flag.String("ui", "examples/hud/ui", "folder with the screens; without it the program has its own")
	picture := flag.String("picture", "", "write a PNG instead of opening a window")
	flag.Parse()
	if err := run(*folder, *picture); err != nil {
		log.Fatal(err)
	}
}

// files returns the folder, so that changes show, or the files in the program.
func files(folder string) fs.FS {
	if _, err := os.Stat(folder); err == nil {
		return os.DirFS(folder)
	}
	own, err := fs.Sub(embedded, "ui")
	if err != nil {
		panic(err) // the name is right
	}
	return own
}

func newUI(files fs.FS, d *dive, quit func()) (*game.UI, error) {
	library := screen.NewLibrary()
	library.Register(sonar())
	var ui *game.UI
	ui = game.New(game.Options{
		Options: screen.Options{Files: files, Library: library, Data: d.data(map[string]func(){
			"game.resume": func() { ui.CloseAll() }, "game.quit": quit,
		})},
		Style: "visor", Styles: map[string]game.Style{"visor": visor()},
		Menu: "pause", Fade: 120 * time.Millisecond,
		Watch: 200 * time.Millisecond, // leave it out of the game that you give to players
	})
	return ui, ui.Show("hud")
}

func run(folder, picture string) error {
	d := newDive()
	win := gogpu.NewApp(gogpu.DefaultConfig().WithTitle("A HUD of your own").WithSize(1280, 720))
	ui, err := newUI(files(folder), d, win.Quit)
	if err != nil {
		return err
	}
	v := newView(ui, d)
	if picture != "" {
		f, err := os.Create(picture)
		if err != nil {
			return err
		}
		v.ui.Step(time.Second)
		d.step(3 * time.Second)
		if err := png.Encode(f, v.frame(1280, 720)); err != nil {
			return err
		}
		return f.Close()
	}

	load(ui, d)
	v.save = func() { save(ui, d) }
	window := app.New(app.WithWindowProvider(win), app.WithPlatformProvider(win), app.WithEventSource(win.EventSource()))
	window.SetRoot(v)
	return desktop.Run(win, window)
}

// saved is what the program wants to have again after "uiscreen run" has
// built it anew. A game also saves the first three with its settings.
type saved struct {
	Style string
	Glass glass.Adjust
	HUD   game.HUD
	Time  time.Duration
	Menu  string
}

func load(ui *game.UI, d *dive) {
	text, err := os.ReadFile(os.Getenv("UISCREEN_STATE"))
	var s saved
	if err != nil || json.Unmarshal(text, &s) != nil {
		return // it starts for the first time
	}
	d.step(s.Time)
	for _, err := range []error{ui.SetStyle(s.Style), ui.SetGlass(s.Glass), ui.SetHUD(s.HUD)} {
		if err != nil { // such as a style that is gone
			log.Print(err)
		}
	}
	if s.Menu != "" {
		_ = ui.Open(s.Menu)
	}
}

// save writes all at once, as the program can end at any time.
func save(ui *game.UI, d *dive) {
	name := os.Getenv("UISCREEN_STATE")
	if name == "" {
		return
	}
	text, err := json.Marshal(saved{ui.Style(), ui.Glass(), ui.HUD(), d.time, ui.Top()})
	if err == nil {
		err = os.WriteFile(name+".new", text, 0o600)
	}
	if err == nil {
		err = os.Rename(name+".new", name)
	}
	if err != nil {
		log.Print(err)
	}
}
