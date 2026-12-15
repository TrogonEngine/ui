package designer

import (
	"strings"

	"github.com/trogonengine/ui/screen"
)

// showValue returns a value as the inspector shows it, which is simpler than
// in the file: a text has no quotes, and the name of a value of the program
// that stands in for a text has braces.
func showValue(k screen.Kind, v screen.Value) string {
	switch {
	case v.Kind == screen.NoValue:
		return ""
	case k == screen.KindAny:
		return v.String()
	case v.Kind == screen.Name && (k == screen.KindText || k == screen.KindTexts):
		return "{" + v.Text + "}"
	case v.Kind == screen.List:
		parts := make([]string, len(v.List))
		for i, e := range v.List {
			parts[i] = e.Text
		}
		return strings.Join(parts, ", ")
	}
	return v.Text
}

// readValue is the opposite of showValue. Nothing removes the property.
func readValue(k screen.Kind, s string) (screen.Value, error) {
	trimmed := strings.TrimSpace(s)
	if s == "" || trimmed == "" && k != screen.KindText {
		return screen.Value{}, nil
	}
	if in, ok := strings.CutPrefix(trimmed, "{"); ok {
		if name, ok := strings.CutSuffix(in, "}"); ok && name != "" {
			if v, err := screen.ParseValue(name); err == nil && v.Kind == screen.Name {
				return v, nil
			}
		}
	}
	switch k {
	case screen.KindText, screen.KindKey:
		return screen.StringValue(s), nil
	case screen.KindColor:
		if strings.HasPrefix(trimmed, "#") {
			return screen.StringValue(trimmed), nil
		}
	case screen.KindSides:
		if strings.Contains(trimmed, ",") && !strings.HasPrefix(trimmed, "[") {
			trimmed = "[" + trimmed + "]"
		}
	case screen.KindTexts:
		v := screen.Value{Kind: screen.List}
		for part := range strings.SplitSeq(s, ",") {
			v.List = append(v.List, screen.StringValue(strings.TrimSpace(part)))
		}
		return v, nil
	case screen.KindNumbers, screen.KindColors:
		return readList(k, trimmed)
	}
	return screen.ParseValue(trimmed)
}

// readList reads numbers or colors.
func readList(k screen.Kind, s string) (screen.Value, error) {
	v := screen.Value{Kind: screen.List}
	for part := range strings.SplitSeq(strings.Trim(s, "[]"), ",") {
		part = strings.Trim(strings.TrimSpace(part), `"`)
		if part == "" { // the next one is still to be written
			continue
		}
		if k == screen.KindColors && strings.HasPrefix(part, "#") {
			v.List = append(v.List, screen.StringValue(part))
			continue
		}
		e, err := screen.ParseValue(part)
		if err != nil {
			return screen.Value{}, err
		}
		v.List = append(v.List, e)
	}
	return v, nil
}
