package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// log is what a program has written, from several goroutines.
type log struct {
	mu sync.Mutex
	b  strings.Builder
}

func (l *log) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *log) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func (l *log) wait(t *testing.T, want string) {
	t.Helper()
	for end := time.Now().Add(time.Minute); !strings.Contains(l.String(), want); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("there is no %q in\n%s", want, l)
		}
	}
}

// A changed program takes the place of the old one and finds its state, one
// that does not build leaves the old one, and the tool ends with the program.
func TestRun(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module game\n\ngo 1.25\n")
	source := func(body string) {
		write(t, dir, "main.go", `package main

import (
	"fmt"
	"os"
	"time"
)

var name = os.Getenv("UISCREEN_STATE")

func main() {
	state, _ := os.ReadFile(name)
	fmt.Printf("%s after %q with %v\n", `+body+`, state, os.Args[1:])
	end()
}
`)
	}
	write(t, dir, "end.go", `package main

import ("os"; "time")

func end() {
	_ = os.WriteFile(os.Getenv("UISCREEN_STATE"), []byte("the menu"), 0o600)
	for { time.Sleep(time.Hour) }
}
`)
	source(`time.Now().Format("one")`)
	var out log
	ended := make(chan error, 1) // what run returned
	t.Chdir(dir)
	r := &runner{pkg: ".", args: []string{"-fast"}, dir: dir, every: 20 * time.Millisecond, out: &out}
	if module, err := moduleOf(t.Context(), "."); err != nil || filepath.Base(module) != filepath.Base(dir) {
		t.Fatalf("the module is in %q: %v", module, err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer func() { // also after a failure
		stop()
		ended <- <-ended
	}()
	go func() { ended <- r.run(ctx) }()
	out.wait(t, `one after "" with [-fast]`)
	for end := time.Now().Add(time.Minute); ; time.Sleep(time.Millisecond) {
		if state, _ := os.ReadFile(r.state()); string(state) == "the menu" {
			break
		} else if time.Now().After(end) {
			t.Fatal("the program has written no state")
		}
	}

	source(`broken`)
	out.wait(t, "undefined: broken")
	out.wait(t, "it does not build")
	if n := strings.Count(out.String(), "started"); n != 1 {
		t.Errorf("it was started %d times", n)
	}

	source(`time.Now().Format("two")`)
	out.wait(t, `two after "the menu" with [-fast]`)

	write(t, dir, "end.go", "package main\n\nimport \"os\"\n\nfunc end() { os.Exit(3) }\n")
	out.wait(t, "the program ended: exit status 3")
	write(t, dir, "end.go", "package main\n\nfunc end() {}\n")
	select {
	case err := <-ended:
		ended <- nil // for the end of the test
		if err != nil {
			t.Error(err)
		}
	case <-time.After(time.Minute):
		t.Fatalf("it goes on after the program\n%s", &out)
	}
	if _, err := os.Stat(r.temp); !os.IsNotExist(err) {
		t.Errorf("it has left %s", r.temp)
	}
}

func TestRunMistakes(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module lib\n\ngo 1.25\n")
	write(t, dir, "lib.go", "package lib\n")
	t.Chdir(dir)
	for _, args := range [][]string{{"run"}, {"run", "."}, {"run", "./nothing"}} {
		if run(args, &strings.Builder{}) == nil {
			t.Errorf("%v runs", args)
		}
	}
}

func TestGoFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.go", "package a")
	before := goFiles(dir)
	write(t, dir, "a.screen", "Row { }")
	write(t, dir, "a_test.go", "package a")
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, ".git"), "b.go", "package b")
	if goFiles(dir) != before {
		t.Error("other files count")
	}
	write(t, dir, "b.go", "package a")
	if goFiles(dir) == before {
		t.Error("a new file does not count")
	}
}
