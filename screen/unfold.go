package screen

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/trogonengine/ui/textfx"
	"github.com/trogonengine/ui/widget"
)

// Unfold returns the effects that a look in the file consists of, as they are
// now, for a tool that puts them in its place. Lengths are rounded to a
// thousandth of a pixel.
func (v *View) Unfold(look *Node) ([]*Node, error) {
	effects := v.looks[look]
	if effects == nil {
		return nil, fmt.Errorf("%s is not a look", look.Type)
	}
	types := map[string]*Type{}
	for _, t := range effectTypes() {
		types[t.Name] = &t
	}
	var nodes []*Node
	for _, fx := range effects() {
		n, err := effectNode(types, fx)
		if err != nil {
			return nil, fmt.Errorf("%s cannot be taken apart: %w", look.Type, err)
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// effectNode writes an effect as a file has it, without what is the default.
func effectNode(types map[string]*Type, fx textfx.Effect) (*Node, error) {
	v := reflect.Indirect(reflect.ValueOf(fx))
	if !v.IsValid() {
		return nil, errors.New("an effect is empty")
	}
	t := types[v.Type().Name()]
	if t == nil {
		return nil, fmt.Errorf("a %s is made by the program", v.Type().Name())
	}
	b := &builder{Options: Options{Library: &Library{types: types}}}
	// with makes the effect with at most one property.
	with := func(prop string, value Value) reflect.Value {
		a := &Args{b: b, node: &Node{Type: t.Name}, values: map[string]bound{}, quiet: true}
		if prop != "" {
			a.values[prop] = bound{Value: value}
		}
		return reflect.ValueOf(t.Effect(a))
	}
	n, plain := &Node{Type: t.Name, OneLine: true}, with("", Value{})
	for i := range t.Props {
		p := &t.Props[i]
		is, was := propField(v, p.Name), propField(plain, p.Name)
		if reflect.DeepEqual(is.Interface(), was.Interface()) {
			continue
		}
		zero := func() float64 { return propField(with(p.Name, NumberValue(0)), p.Name).Float() }
		if value, ok := fieldValue(p, is, was, zero); ok {
			n.Set(p.Name, value)
		}
	}
	return n, nil
}

// fieldValue returns what a file has for a field of an effect that is not the
// default, which was. It reports false if a file says nothing about it. zero
// returns what the field is if the file has 0.
func fieldValue(p *Prop, is, was reflect.Value, zero func() float64) (Value, bool) {
	switch x := is.Interface().(type) {
	case float32:
		if (p.Name == "speed" || p.Name == "delay") && x == 0 && was.Float() != 0 {
			return Value{}, false // both mean the default
		}
		if x < 0 && was.Float() == 0 && zero() < 0 {
			x = 0 // how textfx says none
		}
		return shortNumber(x), true
	case time.Duration:
		return shortNumber(float32(x.Seconds())), true
	case uint32:
		return NumberValue(float64(x)), true
	case bool:
		return NameValue(fmt.Sprint(x)), true
	case widget.Color:
		return colorValue(x), true
	case []widget.Color:
		return colorsValue(p, x)
	case []float32:
		return listValue(x, shortNumber), len(x) > 0
	}
	// a choice
	if k := is.Uint(); p.Kind == KindChoice && k < uint64(len(p.Choices)) {
		return NameValue(p.Choices[k]), true
	}
	return Value{}, false
}

// colorsValue is fieldValue for the colors of a paint.
func colorsValue(p *Prop, colors []widget.Color) (Value, bool) {
	all := listValue(colors, colorValue)
	switch {
	case len(colors) == 1 && p.Kind == KindColor:
		return all.List[0], true
	case len(colors) > 1 && p.Kind == KindColors, len(colors) == 1 && p.Name == "mirror":
		return all, true
	}
	return Value{}, false
}

func listValue[T any](items []T, value func(T) Value) Value {
	all := Value{Kind: List}
	for _, x := range items {
		all.List = append(all.List, value(x))
	}
	return all
}

// propField returns the field of an effect that a property of a file sets.
func propField(v reflect.Value, prop string) reflect.Value {
	if rest, ok := strings.CutPrefix(prop, "mirror"); ok {
		if rest == "" {
			rest = "Colors"
		}
		return v.FieldByName("Mirror").FieldByName(rest)
	}
	name := strings.ToUpper(prop[:1]) + prop[1:]
	if f := v.FieldByName(name); f.IsValid() {
		return f
	}
	paint := v.FieldByName("Paint")
	if name == "Color" {
		return paint.FieldByName("Colors")
	}
	if f := paint.FieldByName(name); f.IsValid() {
		return f
	}
	return paint.FieldByName(strings.TrimPrefix(name, "Color")) // colorAngle, colorSpeed
}

func shortNumber(f float32) Value {
	return NumberValue(math.Round(float64(f)*1000)/1000 + 0) // no -0
}

func colorValue(c widget.Color) Value {
	part := func(v float32) int { return int(min(max(v, 0), 1)*255 + .5) }
	s := fmt.Sprintf("#%02x%02x%02x", part(c.R), part(c.G), part(c.B))
	if a := part(c.A); a < 255 {
		s += fmt.Sprintf("%02x", a)
	}
	return StringValue(s)
}
