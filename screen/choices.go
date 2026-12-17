package screen

import (
	"math"

	"github.com/trogonengine/ui/core/gridview"
	"github.com/trogonengine/ui/core/listview"
	"github.com/trogonengine/ui/primitives"
	"github.com/trogonengine/ui/state"
	"github.com/trogonengine/ui/widget"
)

const (
	itemsProp    = "items"
	selectedProp = "selected"
	labelProp    = "label"
	onChangeProp = "onChange"
)

// The screen types share a zero-based selection with Dropdown. Game code
// can use the same writable signal in a menu, a list and a grid.
func selectedIndex(a *Args) state.Signal[int] {
	s := set(a, selectedProp, a.LiveNumber(selectedProp, -1))
	if a.named(selectedProp) {
		s = state.NewSignal(0.0)
	}
	return settable[float64, int]{
		mapped[float64, int]{s.AsReadonly(), func(v float64) int { return int(math.Round(v)) }}, s,
		func(v int) float64 { return float64(v) },
	}
}

func choiceProps(extra ...Prop) []Prop {
	return props([]Prop{
		{Name: itemsProp, Kind: KindTexts, Live: true, Doc: "Labels, from a list of strings or the program."},
		{Name: selectedProp, Kind: KindNumber, Live: true, Doc: "Selected index from zero. Use -1 for no selection."},
		{Name: labelProp, Kind: KindText, Doc: "Accessible name of the list."},
	}, extra, []Prop{{Name: onChangeProp, Kind: KindAction, Doc: "Runs after a different item is selected."}, enabled})
}

type choices struct {
	items    state.ReadonlySignal[[]string]
	count    state.ReadonlySignal[int]
	selected state.Signal[int]
	style    TextStyle
}

func newChoices(a *Args) choices {
	items := a.LiveTexts(itemsProp)
	index := selectedIndex(a)
	if v := a.values[selectedProp]; v.Kind == Number && (v.Num() < -1 || v.Num() != float64(int(v.Num()))) {
		a.Failf(selectedProp, "selected must be a whole number from -1")
	}
	return choices{items, mapSignal(items, func(s []string) int { return len(s) }), index, a.Look().Text[bodyStyle]}
}

// Cached visible cells must follow the labels, even when only the text
// changes or the source shrinks before the next layout.
func (c choices) label(index int) *primitives.BoxWidget {
	label := mapSignal(c.items, func(items []string) string {
		if index < 0 || index >= len(items) {
			return ""
		}
		return items[index]
	})
	text := primitives.Text("").ContentSignal(label).MaxLines(1).Ellipsis()
	if !c.style.Color.IsTransparent() {
		text.Color(c.style.Color)
	}
	if c.style.Size > 0 {
		text.FontSize(c.style.Size)
	}
	if c.style.Font != "" {
		text.FontFamily(c.style.Font)
	}
	return primitives.HBox(text).PaddingXY(10, 0).CrossAlign(primitives.CrossAxisCenter)
}

func choiceSize(a *Args, name string, def float32) float32 {
	n := a.Number(name, def)
	if n < 1 {
		a.Failf(name, "%s must be at least 1", name)
		return def
	}
	return n
}

func newListView(a *Args) widget.Widget {
	c := newChoices(a)
	height := choiceSize(a, "rowHeight", 40)
	options := []listview.Option{
		listview.ScrollYSignal(state.NewSignal(float32(0))),
		listview.ItemCountReadonlySignal(c.count),
		listview.BuildItem(func(row listview.ItemContext) widget.Widget { return c.label(row.Index).Height(height) }),
		listview.FixedItemHeight(height),
		listview.Divider(a.Bool("divider", true)),
		listview.SelectionModeOpt(listview.SelectionSingle),
		listview.SelectedIndexSignal(c.selected),
		listview.A11yLabel(a.String(labelProp)),
	}
	if do := a.Action(onChangeProp); do != nil {
		options = append(options, listview.OnSelectionChange(func(int) { do() }))
	}
	if off := disabled(a); off != nil {
		options = append(options, listview.DisabledFn(off))
	}
	if p := a.Look().ListView; p != nil {
		options = append(options, listview.PainterOpt(p))
	}
	return listview.New(options...)
}

func newGridView(a *Args) widget.Widget {
	c := newChoices(a)
	gap := a.Number("gap", 6)
	if gap < 0 {
		a.Failf("gap", "gap cannot be negative")
		gap = 0
	}
	options := []gridview.Option{
		gridview.ScrollYSignal(state.NewSignal(float32(0))),
		gridview.ItemCountReadonlySignal(c.count),
		gridview.BuildCell(func(i int, _ gridview.CellContext) widget.Widget {
			return c.label(i).MainAlign(primitives.MainAxisCenter)
		}),
		gridview.ItemSize(choiceSize(a, "cellWidth", 96), choiceSize(a, "cellHeight", 56)),
		gridview.ColumnsAuto(true), gridview.Gap(gap),
		gridview.SelectionModeOpt(gridview.SelectionSingle),
		gridview.SelectedIndexSignal(c.selected),
		gridview.A11yLabel(a.String(labelProp)),
	}
	if do := a.Action(onChangeProp); do != nil {
		options = append(options, gridview.OnSelectionChange(func(int) { do() }))
	}
	if off := disabled(a); off != nil {
		options = append(options, gridview.DisabledFn(off))
	}
	if p := a.Look().GridView; p != nil {
		options = append(options, gridview.PainterOpt(p))
	}
	return gridview.New(options...)
}
