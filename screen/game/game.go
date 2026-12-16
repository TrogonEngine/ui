// Package game shows screen files over a game: menus on top of each other,
// a HUD below them, and input from a keyboard, a gamepad and a pointer.
//
//	ui := game.New(game.Options{Options: screen.Options{Files: files, Data: data}, Menu: "pause"})
//	ui.Show("hud")
//	// For every frame:
//	ui.Resize(width, height)
//	if ui.Button(game.Accept, true) { /* the game does not get it */ }
//	ui.Step(dt)
//	img, changed := ui.Image()
//
// A file "pause.screen" in the folder is the screen "pause". Besides the
// actions of the game, buttons can use "back", which closes the screen, and
// "open.settings", which opens another one.
//
// Screens may use the forms of [Files], such as Meter, Hotbar, Wheel, Prompt,
// Subtitles, ItemGrid and PauseMenu. A file of the game with the same name
// replaces one.
//
// The player can arrange the parts of a Hud: see [UI.EditHUD] and [HUD].
//
// A [Style] is how everything looks, and the player can choose one. Some are
// of glass, which needs the frame of the game: use [UI.DrawOver] or
// [UI.Layers] instead of [UI.Image] for those.
package game

import (
	"embed"
	"errors"
	"image"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/trogonengine/ui/app"
	"github.com/trogonengine/ui/core/radio"
	"github.com/trogonengine/ui/event"
	"github.com/trogonengine/ui/geometry"
	"github.com/trogonengine/ui/glass"
	"github.com/trogonengine/ui/offscreen"
	"github.com/trogonengine/ui/primitives"
	"github.com/trogonengine/ui/screen"
	"github.com/trogonengine/ui/state"
	"github.com/trogonengine/ui/widget"
)

// Button is what a key or a button of a gamepad means in a menu.
type Button uint8

// Buttons. A game decides which keys they are, for example Enter and the
// gamepad's A for Accept.
const (
	Up Button = iota
	Down
	Left
	Right
	Accept
	Back     // closes the screen on top
	Next     // the next control, as the Tab key does
	Previous // the one before
	Menu     // opens Options.Menu over the game, and closes everything again

	// These mean something only during [UI.EditHUD]. Otherwise the game has
	// them, or nobody while a menu is open.
	Larger
	Smaller
	Recolor // gives the selected part the next of Options.Colors
	Hide    // the selected part, or show it again
	Undo
	Redo
)

var keys = map[Button]event.Key{
	Up: event.KeyUp, Down: event.KeyDown, Left: event.KeyLeft, Right: event.KeyRight, Accept: event.KeyEnter, Back: event.KeyEscape,
	Next: event.KeyTab, Previous: event.KeyTab,
}

// Options configure [New]. Files is the folder of the screens, and the
// forms of this package need not be in it.
type Options struct {
	screen.Options

	// Height is the height of the window in points. Screens are as large on
	// every display, and a point has as many pixels as it needs. The default
	// is 720. How many points the width has depends on the window, and files
	// can follow it with when blocks.
	Height float32
	// Style is the name of one of [UI.Styles]. "" is "trogon", or the Look if
	// there is one.
	Style string
	// Styles are styles of the game by name, besides the files "*.style".
	Styles map[string]Style
	// Menu is the screen that the Menu button opens over the game.
	Menu string
	// Scale makes everything larger or smaller at first. See [UI.SetScale].
	Scale float32
	// Colors are what the player can give the Gauges, the Crosshairs and what
	// the game draws with a color in the HUD, written as "#rrggbb". After the last one comes the color of the
	// file. nil is a choice of this package.
	Colors []string
	// Layouts are ready-made HUDs of the game by name, such as one for the
	// player's left hand. See [UI.LayoutHUD].
	Layouts map[string]HUD
	// Text is how texts look at first. See [UI.SetTextSettings].
	Text primitives.TextSettings
	// Fade is how long a screen takes to appear.
	Fade time.Duration
	// Watch is how often to look for changes of the files, while the game is
	// developed. 0 turns it off.
	Watch time.Duration
}

// UI is the user interface of a game. Its methods belong to one goroutine.
type UI struct {
	o      Options
	size   image.Point // in pixels
	huds   []*layer
	menus  []*layer
	down   map[Button]*layer // the screen that took the press, or nil for the game
	held   Button
	repeat time.Duration // until the held button repeats; 0 is no button
	at     geometry.Point
	click  bool // the pointer is pressed in a screen
	img    *image.RGBA
	stale  bool // a screen has come or gone, or fades
	hud    HUD
	parts  state.Signal[screen.Parts] // what the screens follow
	edit   *edit                      // while the player arranges the HUD

	past, future []HUD  // for UndoHUD and RedoHUD
	merge        string // the name of the last change

	// The values hud.scale and hud.opacity.
	hudScale, hudOpacity state.Signal[float64]

	style               string
	styleNow            Style // that the look is made of
	styles              map[string]Style
	added               map[string]Style // those without a file
	styleErr, optionErr error            // in the files, and in the Options
	restyle             bool             // the screens have another look than o.Look
	since               time.Duration    // the files of styles were read

	// The values style, styles and style.glass.
	styleTitle  state.Signal[string]
	styleTitles state.Signal[[]string]
	glassy      state.Signal[bool]

	adjust      glass.Adjust
	glassValues [4]state.Signal[float64] // of glassParts
	glassSolid  state.Signal[bool]

	// What is below and above the parts that the player arranges.
	dim, marks *image.RGBA
	changed    bool // something has, since the last Image
}

type layer struct {
	name   string
	screen *screen.Screen
	window *offscreen.Window
	shown  time.Duration
	hud    bool
}

// New makes a user interface without screens.
func New(o Options) *UI {
	if o.Height <= 0 {
		o.Height = 720
	}
	o.Scale = sane(o.Scale)
	if o.Library == nil {
		o.Library = screen.NewLibrary()
	}
	if o.Look == nil && o.Style == "" {
		o.Style = trogon
	}
	o.Look = complete(o.Look)
	o.Files = Files(o.Files)
	u := &UI{o: o, size: image.Pt(1280, 720), down: map[Button]*layer{}, stale: true, parts: state.NewSignal(screen.Parts{}),
		hudScale: state.NewSignal(1.0), hudOpacity: state.NewSignal(1.0)}
	// Such as from a slider.
	u.hudScale.SubscribeForever(func(v float64) {
		if math.IsNaN(v) {
			return
		}
		u.change("scale", func(h *HUD) { h.Scale = float32(min(max(v, .5), 2)) })
	})
	u.hudOpacity.SubscribeForever(func(v float64) {
		if math.IsNaN(v) {
			return
		}
		u.change("opacity", func(h *HUD) { h.Opacity = float32(min(max(v, .1), 1)) })
	})
	u.startStyles()
	u.o.Data = u.data(o.Data)
	return u
}

// data adds the actions and values that this package has. Those of the game
// win.
func (u *UI) data(d screen.Data) screen.Data {
	actions := map[string]func(){"back": u.Close, "hud.edit": func() { u.EditHUD() }, "hud.reset": u.ResetHUD, "hud.undo": func() { u.UndoHUD() }, "hud.redo": func() { u.RedoHUD() }}
	for _, name := range u.Layouts() {
		actions["hud.layout."+name] = func() { _ = u.LayoutHUD(name) }
	}
	for _, name := range u.Styles() {
		actions["style."+name] = func() { _ = u.SetStyle(name) }
	}
	actions["glass.reset"] = func() { _ = u.SetGlass(glass.AsDesigned()) }
	values := map[string]any{
		"hud.scale": u.hudScale, "hud.opacity": u.hudOpacity, "style": u.styleTitle, "styles": u.styleTitles, "style.glass": u.glassy,
		"glass.blur": u.glassValues[0], "glass.refraction": u.glassValues[1], "glass.dispersion": u.glassValues[2], "glass.tint": u.glassValues[3],
		"glass.solid": u.glassSolid,
	}
	maps.Copy(values, d.Values)
	d.Values = values
	files, _ := fs.Glob(u.o.Files, "*"+screen.Ext)
	for _, f := range files {
		name := strings.TrimSuffix(f, screen.Ext)
		actions["open."+name] = func() { _ = u.Open(name) } // Err has it
	}
	maps.Copy(actions, d.Actions)
	d.Actions = actions
	d.Parts = u.parts
	return d
}

// SetData replaces the values, actions and texts of all screens, such as
// after a change of the language.
func (u *UI) SetData(d screen.Data) error {
	u.o.Data = u.data(d)
	var errs []error
	for l := range u.layers() {
		errs = append(errs, l.screen.SetData(u.o.Data))
	}
	return errors.Join(errs...)
}

func (u *UI) layers() func(func(*layer) bool) {
	return func(yield func(*layer) bool) {
		for _, l := range slices.Concat(u.huds, u.menus) {
			if !yield(l) {
				return
			}
		}
	}
}

func (u *UI) load(name string, hud bool) (*layer, error) {
	s := screen.Open(name+screen.Ext, u.o.Options)
	if s.View() == nil {
		return nil, s.Err()
	}
	l := &layer{name: name, hud: hud, screen: s, window: offscreen.NewWindow(s.Watch(u.o.Watch), app.WithTextSettings(u.o.Text), app.WithComposedGlass())}
	l.window.Window().FocusManager().SetDirectionalNavigation(true)
	u.fit(l)
	u.stale = true
	return l, nil
}

// SetTextSettings changes how the texts of all screens look, such as from an
// options menu: how smooth they are, and whether they have effects. Screens
// that are open change with the next [UI.Image].
func (u *UI) SetTextSettings(s primitives.TextSettings) {
	u.o.Text = s
	for l := range u.layers() {
		l.window.SetTextSettings(s)
	}
}

// TextSettings returns how texts look.
func (u *UI) TextSettings() primitives.TextSettings { return u.o.Text }

// SetScale makes all texts and controls larger or smaller, such as from an
// options menu. 1 is the size that [Options.Height] gives, and the limits are .5
// and 3. Screens then have less or more room, and their when blocks follow that.
func (u *UI) SetScale(scale float32) {
	if scale = sane(scale); scale == u.o.Scale {
		return
	}
	u.o.Scale, u.stale = scale, true
	for l := range u.layers() {
		u.fit(l)
	}
}

// Scale returns what [UI.SetScale] has set.
func (u *UI) Scale() float32 { return u.o.Scale }

func sane(scale float32) float32 {
	if !(scale > 0) { // also if it is no number
		return 1
	}
	return min(max(scale, .5), 3)
}

// Show shows a screen that takes no input below the menus, such as a HUD.
func (u *UI) Show(name string) error {
	if u.shown(name) >= 0 {
		return nil
	}
	l, err := u.load(name, true)
	if err == nil {
		u.huds = append(u.huds, l)
		u.publish() // it may come while the player arranges the HUD
	}
	return err
}

func (u *UI) shown(name string) int {
	return slices.IndexFunc(u.huds, func(l *layer) bool { return l.name == name })
}

// Hide takes back a [UI.Show].
func (u *UI) Hide(name string) {
	if i := u.shown(name); i >= 0 {
		u.huds[i].window.Close()
		u.huds = slices.Delete(u.huds, i, i+1)
		u.stale = true
	}
}

// Open shows a screen on top of the others. It takes all input until it is
// closed, and its first control has the focus.
func (u *UI) Open(name string) error {
	l, err := u.load(name, false)
	if err != nil {
		return err
	}
	u.StopEditHUD()
	u.leave()
	u.menus = append(u.menus, l)
	l.window.Draw() // controls have their place only now
	focus := l.window.Window().FocusManager()
	focus.Next()
	if it, ok := focus.Focused().(*radio.Item); ok {
		if g, ok := it.Parent().(*radio.Group); ok { // start at the chosen one
			for i := range g.ItemCount() {
				if g.ItemAt(i).Value() == g.Selected() {
					focus.Focus(g.ItemAt(i))
				}
			}
		}
	}
	return nil
}

// leave ends what the pointer does in the screen on top.
func (u *UI) leave() {
	if l := u.top(); l != nil && u.click {
		u.mouse(l, event.MouseRelease, event.ButtonLeft, 0)
	}
	u.click, u.repeat = false, 0
}

// Close closes the screen on top. The one below has the focus where it was.
func (u *UI) Close() {
	u.StopEditHUD()
	if l := u.top(); l != nil {
		u.leave()
		l.window.Close()
		u.menus = u.menus[:len(u.menus)-1]
		u.stale = true
	}
}

// CloseAll goes back to the game.
func (u *UI) CloseAll() {
	for len(u.menus) > 0 {
		u.Close()
	}
}

func (u *UI) top() *layer {
	if len(u.menus) == 0 {
		return nil
	}
	return u.menus[len(u.menus)-1]
}

// Top returns the name of the open screen on top, or "" while the game has
// the input. Games are usually paused while there is one.
func (u *UI) Top() string {
	if l := u.top(); l != nil {
		return l.name
	}
	return ""
}

// Screen returns a screen that is open or shown, or nil.
func (u *UI) Screen(name string) *screen.Screen {
	var found *screen.Screen
	for l := range u.layers() {
		if l.name == name {
			found = l.screen
		}
	}
	return found
}

// Err returns the mistakes that files have since they were last read. The
// screens still show what worked before.
func (u *UI) Err() error {
	errs := []error{u.optionErr, u.styleErr}
	for l := range u.layers() {
		errs = append(errs, l.screen.Err())
	}
	return errors.Join(errs...)
}

// Focused returns the id of the control that has the focus, or "".
func (u *UI) Focused() string {
	if l := u.top(); l != nil {
		if w, ok := l.window.Window().FocusManager().Focused().(widget.Widget); ok {
			return l.screen.View().ID(w)
		}
	}
	return ""
}

// Focus gives the focus to the control with an id in the screen on top.
func (u *UI) Focus(id string) bool {
	l := u.top()
	if l == nil {
		return false
	}
	w, ok := l.screen.Widget(id).(widget.Focusable)
	if ok {
		l.window.Window().FocusManager().Focus(w)
		l.window.RequestRedraw()
	}
	return ok
}

// Button gives a button to the screens, when it goes down and when it goes
// up. It reports whether they took it; the game should act on the others.
// A button that a screen took when it went down is the screen's until it is
// up, also if that closed the screen. One that the game had stays the
// game's.
func (u *UI) Button(b Button, down bool) (taken bool) {
	if !down {
		l, known := u.down[b]
		delete(u.down, b)
		if u.held == b {
			u.repeat = 0
		}
		if l != nil && slices.Contains(u.menus, l) && b < Menu {
			u.key(l, event.KeyRelease, b)
		}
		return l != nil || !known && u.top() != nil
	}
	if l, held := u.down[b]; held {
		return l != nil
	}
	if u.edit != nil {
		u.down[b] = editor
		u.editButton(b)
		return true
	}
	l := u.top()
	if b > Menu {
		u.down[b] = l
		return l != nil
	}
	if l == nil {
		if b == Menu && u.o.Menu != "" && u.Open(u.o.Menu) == nil {
			l = u.top()
		}
		u.down[b] = l
		return l != nil
	}
	u.down[b] = l
	if b == Menu {
		u.CloseAll()
		return true
	}
	if b < Accept {
		u.held, u.repeat = b, repeatAfter
	}
	if !u.key(l, event.KeyPress, b) && b == Back && u.top() == l {
		u.Close()
	}
	return true
}

// A held direction moves on after a while, and then quickly.
const (
	repeatAfter = 400 * time.Millisecond
	repeatEvery = 90 * time.Millisecond
)

func (u *UI) key(l *layer, kind event.KeyEventType, b Button) bool {
	mods := event.ModNone
	if b == Previous {
		mods = event.ModShift
	}
	taken := l.window.HandleEvent(event.NewKeyEvent(kind, keys[b], 0, mods))
	if !taken && b == Accept { // a checkbox wants this one
		taken = l.window.HandleEvent(event.NewKeyEvent(kind, event.KeySpace, 0, mods))
	}
	return taken
}

// Type gives a character to a text field. It reports whether a screen took
// it.
func (u *UI) Type(r rune) bool {
	if u.edit != nil {
		return true
	}
	l := u.top()
	if l != nil {
		l.window.HandleEvent(event.NewKeyEvent(event.KeyPress, event.KeyUnknown, r, event.ModNone))
	}
	return l != nil
}

func (u *UI) mouse(l *layer, kind event.MouseEventType, b event.Button, buttons event.ButtonState) {
	l.window.HandleEvent(event.NewMouseEvent(kind, b, buttons, u.at, u.at, event.ModNone))
}

// Pointer moves the pointer, in pixels. It reports whether a screen takes
// it.
func (u *UI) Pointer(x, y float32) bool {
	k := float32(u.scale())
	u.at = geometry.Pt(x/k, y/k)
	if u.edit != nil {
		u.drag()
		return true
	}
	l := u.top()
	if l == nil {
		return false
	}
	buttons := event.ButtonState(0)
	if u.click {
		buttons = event.ButtonStateLeft
	}
	u.mouse(l, event.MouseMove, event.ButtonNone, buttons)
	return true
}

// Click presses or releases the pointer. It reports whether a screen took
// it.
func (u *UI) Click(down bool) bool {
	if u.edit != nil {
		u.grab(down)
		return true
	}
	l := u.top()
	switch {
	case !down && u.click && l != nil:
		u.click = false
		u.mouse(l, event.MouseRelease, event.ButtonLeft, 0)
		return true
	case down && l != nil:
		u.click = true
		u.mouse(l, event.MousePress, event.ButtonLeft, event.ButtonStateLeft)
	}
	return l != nil
}

// Scroll turns the wheel, in lines. It reports whether a screen took it.
func (u *UI) Scroll(x, y float32) bool {
	if u.edit != nil {
		if _, at := u.selected(); at >= 0 && y != 0 {
			u.grow(u.edit.id, -math.Copysign(1, float64(y))) // up is larger
		}
		return true
	}
	l := u.top()
	if l != nil {
		l.window.HandleEvent(event.NewWheelEvent(geometry.Pt(x, y), u.at, u.at, event.ModNone))
	}
	return l != nil
}

// Step lets time pass, for a held button and for screens that appear.
func (u *UI) Step(dt time.Duration) {
	if u.since += dt; u.o.Watch > 0 && u.since >= u.o.Watch {
		u.since = 0
		u.setStyles()
	}
	for l := range u.layers() {
		if l.shown < u.o.Fade {
			l.shown += dt
			u.stale = true
		}
	}
	if u.repeat <= 0 {
		return
	}
	for u.repeat -= dt; u.repeat <= 0; u.repeat += repeatEvery {
		l := u.top()
		if l == nil {
			u.repeat = 0
			return
		}
		u.key(l, event.KeyRepeat, u.held)
	}
}

// Resize sets the size of the game's window in pixels.
func (u *UI) Resize(width, height int) {
	if size := image.Pt(max(1, width), max(1, height)); size != u.size {
		u.size, u.stale = size, true
		for l := range u.layers() {
			u.fit(l)
		}
	}
}

// scale returns the pixels of a point.
func (u *UI) scale() float64 {
	return float64(u.size.Y) / float64(u.o.Height) * float64(u.o.Scale)
}

func (u *UI) fit(l *layer) {
	k := u.scale()
	if l.hud {
		k *= float64(u.hud.scale())
	}
	l.window.Resize(int(float64(u.size.X)/k+.5), int(float64(u.size.Y)/k+.5), k)
}

//go:embed forms/*.screen
var forms embed.FS

// Files adds the forms of this package to the folder of a game. Files with
// the same name replace them. files may be nil. Give it to an editor to
// offer the forms there.
func Files(files fs.FS) fs.FS {
	own, err := fs.Sub(forms, "forms")
	if err != nil {
		panic(err) // the name is right
	}
	if o, ok := files.(overlay); ok {
		return o
	}
	return overlay{files, own}
}

// overlay shows the files of two folders.
type overlay struct{ top, below fs.FS }

// Open prefers the upper folder. The forms are in every folder that a game
// keeps screens in.
func (o overlay) Open(name string) (fs.File, error) {
	if o.top == nil {
		return o.below.Open(name)
	}
	f, err := o.top.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		if f, below := o.below.Open(path.Base(name)); below == nil && path.Ext(name) == screen.Ext {
			return f, nil
		}
	}
	return f, err
}

// ReadDir lists both.
func (o overlay) ReadDir(name string) ([]fs.DirEntry, error) {
	all, err := fs.ReadDir(o.below, ".")
	if o.top == nil {
		return all, err
	}
	top, err := fs.ReadDir(o.top, name)
	for _, e := range all {
		if !slices.ContainsFunc(top, func(x fs.DirEntry) bool { return x.Name() == e.Name() }) {
			top = append(top, e)
		}
	}
	slices.SortFunc(top, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return top, err
}
