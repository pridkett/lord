package rip

import "strings"

// Action is the label and keyboard input attached to a RIP button. Kitty
// carries pixels only. The door exposes these choices in a keyboard menu.
type Action struct{ Label, Keys string }

func (r *Renderer) addAction(label, command string) {
	if label == "" || command == "" {
		return
	}
	if list, ok := strings.CutPrefix(command, "(("); ok {
		_, list, ok = strings.Cut(list, "::")
		if !ok {
			return
		}
		for _, choice := range strings.Split(strings.TrimSuffix(list, "))"), ",") {
			key, name, ok := strings.Cut(choice, "@")
			if ok && len(key) == 1 {
				r.addAction(name, key)
			}
		}
		return
	}
	keys := strings.NewReplacer("^M", "\r", "^m", "\r", "^H", "\b", "^h", "\b").Replace(command)
	for _, c := range keys {
		if (c < 32 && c != '\r' && c != '\b') || c > 126 {
			return
		}
	}
	r.Actions = append(r.Actions, Action{label, keys})
}
