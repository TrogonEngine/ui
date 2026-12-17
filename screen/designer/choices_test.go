package designer

import (
	"slices"
	"strings"
	"testing"

	"github.com/trogonengine/ui/screen"
)

func TestListPalette(t *testing.T) {
	e := open(t, "Column {}")
	names := texts(NewPalette(e, Style{}))
	for _, name := range []string{"Lists", "List", "ListView", "GridView"} {
		if !slices.Contains(names, name) {
			t.Errorf("missing %s", name)
		}
	}
	for _, name := range []string{"ListView", "GridView"} {
		e.Select(e.File().Root)
		initial := e.Text()
		idx := slices.IndexFunc(e.Items(), func(it Item) bool { return it.Name == name })
		if idx < 0 {
			t.Fatal("absent", name)
		}
		if err := e.Add(e.Items()[idx].Text); err != nil {
			t.Fatal(err)
		}
		if err := e.Set("items", screen.Value{Kind: screen.List, List: []screen.Value{screen.StringValue("Sample")}}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(e.Text(), "Sample") {
			t.Fatal(e.Text())
		}
		e.Undo()
		if strings.Count(e.Text(), "Sample") != strings.Count(initial, "Sample") {
			t.Fatal("undo failed")
		}
		e.Redo()
		if strings.Count(e.Text(), "Sample") != strings.Count(initial, "Sample")+1 {
			t.Fatal("redo failed")
		}
	}
}
