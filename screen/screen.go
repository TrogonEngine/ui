package screen

import (
	"errors"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/trogonengine/ui/primitives"
	"github.com/trogonengine/ui/widget"
)

// Screen is a widget that shows a screen file, and can read it again while
// the program runs:
//
//	s := screen.Open("pause.screen", screen.Options{Files: os.DirFS("ui"), Data: data})
//	s.Watch(250 * time.Millisecond) // while developing
//	window.SetRoot(s)
//
// If the file has mistakes, it keeps showing what worked last, and
// [Screen.Err] returns them.
type Screen struct {
	*primitives.BoxWidget

	// OnLoad is called after each [Screen.Reload], with its error, such as
	// to find widgets by id again.
	OnLoad func(error)

	name    string
	options Options
	view    *View
	err     error
	ctx     widget.Context // while it is in a window

	every   time.Duration
	stop    func()
	changed atomic.Bool
	seen    string // state of the files when they were last read
}

// Open makes a screen from a file. [Screen.Err] tells whether it worked.
func Open(name string, o Options) *Screen {
	if o.Library == nil {
		o.Library = NewLibrary()
	}
	if o.Look == nil {
		o.Look = DefaultLook()
	}
	s := &Screen{BoxWidget: primitives.Stack(), name: name, options: o}
	s.SetSelf(s)
	_ = s.load() // Err has it
	return s
}

// View returns the widgets that are shown, or nil if the file has never
// worked. A reload replaces it.
func (s *Screen) View() *View { return s.view }

// Widget returns the widget with an id, or nil.
func (s *Screen) Widget(id string) widget.Widget {
	if s.view == nil {
		return nil
	}
	return s.view.Widget(id)
}

// Err returns why the file could not be shown the last time it was read.
func (s *Screen) Err() error { return s.err }

// Name returns the name of the file.
func (s *Screen) Name() string { return s.name }

// Options returns what the screen was opened with.
func (s *Screen) Options() Options { return s.options }

// Reload reads the files again and replaces the widgets. Values of the
// program stay as they are, and so does the keyboard focus if the widget
// that has it still exists and has an id. Use it from the goroutine of the
// user interface.
func (s *Screen) Reload() error { return s.load() }

// SetData replaces the values, actions and texts, such as after a change of
// the language, and reloads.
func (s *Screen) SetData(d Data) error {
	s.options.Data = d
	return s.Reload()
}

// SetLook changes the look and reloads.
func (s *Screen) SetLook(l *Look) error {
	s.options.Look = l
	return s.Reload()
}

func (s *Screen) load() error {
	s.changed.Store(false)
	s.seen = s.stamp()
	v, err := Load(s.name, s.options)
	s.err = err
	switch {
	case err == nil:
		focus := ""
		if s.ctx != nil && s.view != nil {
			for id, w := range s.view.ids {
				if s.ctx.IsFocused(w) {
					focus = id
				}
			}
		}
		s.view = v
		s.ClearChildren()
		s.AddChild(v.Root)
		s.seen = s.stamp() // now with the forms and pictures it uses
		if w := v.ids[focus]; w != nil {
			s.ctx.RequestFocus(w)
		}
	case s.view == nil:
		// Nothing has worked yet, so say why instead of showing nothing.
		s.ClearChildren()
		s.AddChild(primitives.Sized(
			primitives.Text(err.Error()).FontSize(14).Color(widget.Hex(0xFF8A80)),
			primitives.Fill(), primitives.Hug()).Offset(16, 16))
	}
	if s.OnLoad != nil {
		s.OnLoad(err)
	}
	return err
}

// Watch reloads the screen soon after its file, or a form or picture it
// uses, is saved. It looks at the files as often as given while the screen
// is in a window, and 0 turns it off. Use it while developing. Files that
// are part of the program have no times, and never change.
func (s *Screen) Watch(every time.Duration) *Screen {
	s.unwatch()
	s.every = every
	s.watch()
	return s
}

func (s *Screen) watch() {
	if s.ctx == nil {
		return
	}
	sched := s.ctx.Scheduler()
	if s.every <= 0 || s.stop != nil || sched == nil || s.options.Files == nil {
		return
	}
	s.stop = watch(s.options.Files, s.name, s.files(), s.seen, s.every, func() {
		// The frame that this causes reloads, in TickAnimation.
		s.changed.Store(true)
		sched.MarkDirty(s)
	})
}

// WatchFiles calls changed once, from another goroutine, when the screen
// file, another one in its folder or one of the others is different from
// now. It looks at them as often as given until stop is called.
func WatchFiles(files fs.FS, name string, others []string, every time.Duration, changed func()) (stop func()) {
	return watch(files, name, others, stamp(files, name, others), every, changed)
}

func watch(files fs.FS, name string, others []string, seen string, every time.Duration, changed func()) (stop func()) {
	done := make(chan struct{})
	go func() {
		tick := time.NewTicker(every)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			if stamp(files, name, others) != seen {
				changed()
				return
			}
		}
	}()
	return sync.OnceFunc(func() { close(done) })
}

func (s *Screen) unwatch() {
	if s.stop != nil {
		s.stop()
		s.stop = nil
	}
}

// Mount starts watching the files.
func (s *Screen) Mount(ctx widget.Context) {
	s.BoxWidget.Mount(ctx)
	s.ctx = ctx
	s.watch()
}

// Unmount stops watching the files.
func (s *Screen) Unmount() {
	s.unwatch()
	s.ctx = nil
	s.BoxWidget.Unmount()
}

// TickAnimation reloads after a change, before the frame is laid out.
func (s *Screen) TickAnimation(widget.Context) {
	if s.changed.Load() {
		s.unwatch()
		_ = s.load() // Err has it
		s.watch()
	}
}

// files returns the forms and pictures of the last view that worked.
func (s *Screen) files() []string {
	if s.view == nil {
		return nil
	}
	return s.view.files
}

func (s *Screen) stamp() string { return stamp(s.options.Files, s.name, s.files()) }

// stamp sums up the screen files next to name, and the other files.
func stamp(files fs.FS, name string, others []string) string {
	if files == nil {
		return ""
	}
	names, _ := fs.Glob(files, path.Join(path.Dir(name), "*"+Ext))
	names = append(names, others...)
	slices.Sort(names)
	var b strings.Builder
	for _, n := range slices.Compact(names) {
		b.WriteString(n)
		if info, err := fs.Stat(files, n); err == nil {
			b.WriteString(" " + strconv.FormatInt(info.ModTime().UnixNano(), 36) + " " + strconv.FormatInt(info.Size(), 36))
		} else if !errors.Is(err, fs.ErrNotExist) {
			b.WriteString(" " + err.Error())
		}
		b.WriteByte('\n')
	}
	return b.String()
}

var (
	_ widget.Lifecycle       = (*Screen)(nil)
	_ widget.AnimationTicker = (*Screen)(nil)
)
