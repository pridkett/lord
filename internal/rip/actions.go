package rip

import (
	"image"
	"slices"
	"strings"
)

// Action is a choice and the keystrokes LORD receives when it is activated.
type Action struct{ Label, Keys string }

// A button can send keys immediately or offer a RIP pick list.
type mouseField struct {
	bounds  image.Rectangle
	choices []Action
}

// ButtonsAt returns the choices of the last field drawn under the pointer.
func (r *Renderer) ButtonsAt(p image.Point) []Action {
	for i := len(r.fields) - 1; i >= 0; i-- {
		if p.In(r.fields[i].bounds) {
			return r.fields[i].choices
		}
	}
	return nil
}

func (r *Renderer) ClearActions() {
	r.fields = nil
	r.Actions = nil
}

func (r *Renderer) addField(bounds image.Rectangle, label, command string) {
	bounds = bounds.Intersect(r.Bounds())
	if bounds.Empty() || command == "" || command == "(null)" {
		return
	}
	var choices []Action
	if list, ok := strings.CutPrefix(command, "(("); ok {
		_, list, ok = strings.Cut(list, "::")
		if !ok {
			return
		}
		for _, choice := range strings.Split(strings.TrimSuffix(list, "))"), ",") {
			key, name, ok := strings.Cut(choice, "@")
			if ok && len(key) == 1 && key[0] >= 32 && key[0] <= 126 && name != "" {
				choices = append(choices, Action{name, key})
			}
		}
	} else {
		keys := strings.NewReplacer("^M", "\r", "^m", "\r", "^H", "\b", "^h", "\b").Replace(command)
		for _, c := range keys {
			if (c < 32 && c != '\r' && c != '\b') || c > 126 {
				return
			}
		}
		choices = []Action{{label, keys}}
	}
	if len(choices) == 0 {
		return
	}
	r.fields = append(r.fields, mouseField{bounds, choices})
	for _, choice := range choices {
		if choice.Label == "" || slices.ContainsFunc(r.Actions, func(existing Action) bool {
			return strings.EqualFold(existing.Keys, choice.Keys)
		}) {
			continue
		}
		r.Actions = append(r.Actions, choice)
	}
}
