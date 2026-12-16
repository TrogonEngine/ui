package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// stateEnv names a file for what a program wants to have again after a
// restart. It is empty at first.
const stateEnv = "UISCREEN_STATE"

// runner builds a program and starts it again when its Go files change.
type runner struct {
	pkg   string
	args  []string
	dir   string // with the files to watch
	every time.Duration
	out   io.Writer

	temp    string
	program string // the one that runs
	cmd     *exec.Cmd
	done    chan error // of cmd
	builds  int
}

// runProgram is "uiscreen run".
func runProgram(pkg string, args []string, out io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	dir, err := moduleOf(ctx, pkg)
	if err != nil {
		return err
	}
	r := &runner{pkg: pkg, args: args, dir: dir, every: 300 * time.Millisecond, out: out}
	return r.run(ctx)
}

// moduleOf returns the folder of the module that a package is in.
func moduleOf(ctx context.Context, pkg string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "-buildvcs=false", "-f", "{{if eq .Name \"main\"}}{{.Module.Dir}}{{end}}", pkg) //nolint:gosec // the user names the package
	cmd.Stderr = os.Stderr
	text, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", pkg, err)
	}
	dir := strings.TrimSpace(string(text))
	if dir == "" || strings.Contains(dir, "\n") {
		return "", fmt.Errorf("%s is not one program", pkg)
	}
	return dir, nil
}

func (r *runner) run(ctx context.Context) (err error) {
	if r.temp, err = os.MkdirTemp("", "uiscreen-"); err != nil {
		return err
	}
	defer func() {
		r.stop()
		err = errors.Join(err, os.RemoveAll(r.temp))
	}()
	if err := os.WriteFile(r.state(), nil, 0o600); err != nil {
		return err
	}
	seen := goFiles(r.dir)
	if err := r.next(ctx); err != nil {
		return err
	}
	tick := time.NewTicker(r.every)
	defer tick.Stop()
	waiting := ""
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-r.done:
			r.cmd, r.done = nil, nil
			if err == nil {
				return nil // the user has closed it
			}
			_, _ = fmt.Fprintf(r.out, "uiscreen: the program ended: %v. Save a Go file to start it again.\n", err)
		case <-tick.C:
			now := goFiles(r.dir)
			if now == seen {
				waiting = ""
				continue
			}
			if now != waiting { // until an editor has written all of them
				waiting = now
				continue
			}
			seen, waiting = now, ""
			if err := r.next(ctx); err != nil {
				return err
			}
		}
	}
}

func (r *runner) state() string { return filepath.Join(r.temp, "state") }

// next builds the program and starts it in place of the one that runs. If it
// does not build, that one goes on.
func (r *runner) next(ctx context.Context) error {
	r.builds++
	program := filepath.Join(r.temp, fmt.Sprintf("program%d", r.builds))
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	start := time.Now()
	build := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", program, r.pkg) //nolint:gosec // the user names the package
	build.Stdout, build.Stderr = r.out, r.out
	if err := build.Run(); err != nil {
		if ctx.Err() == nil {
			_, _ = fmt.Fprintln(r.out, "uiscreen: it does not build. Save a Go file to try again.")
		}
		return nil
	}
	r.stop()
	if r.program != "" {
		_ = os.Remove(r.program)
	}
	r.program = program
	cmd := exec.Command(program, r.args...) //nolint:gosec,noctx // the user names it, and stop ends it
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, r.out, r.out
	cmd.Env = append(os.Environ(), stateEnv+"="+r.state())
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	r.cmd, r.done = cmd, done
	_, _ = fmt.Fprintf(r.out, "uiscreen: started after %v\n", time.Since(start).Round(time.Millisecond))
	return nil
}

// stop ends the program. It can save something first, where the system lets
// a program ask for that.
func (r *runner) stop() {
	if r.cmd == nil {
		return
	}
	if r.cmd.Process.Signal(os.Interrupt) == nil {
		select {
		case <-r.done:
			r.cmd, r.done = nil, nil
			return
		case <-time.After(2 * time.Second):
		}
	}
	_ = r.cmd.Process.Kill()
	<-r.done
	r.cmd, r.done = nil, nil
}

// goFiles describes the Go files in a folder. It is different after one has
// changed. Screens and styles are not among them, as a program reads those
// again itself.
func goFiles(dir string) string {
	var b strings.Builder
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		name := d.Name()
		switch {
		case err != nil: // such as a file that an editor has just replaced
			return nil //nolint:nilerr // the next look has it
		case d.IsDir():
			if path != dir && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "node_modules" || name == "testdata") {
				return fs.SkipDir
			}
			return nil
		case filepath.Ext(name) != ".go" && name != "go.mod" || strings.HasSuffix(name, "_test.go"):
			return nil
		}
		if info, err := d.Info(); err == nil {
			_, _ = fmt.Fprintln(&b, path, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return b.String()
}
