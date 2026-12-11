package game

import "strings"

// sceneText returns a section of illustrated.lrd, the prose written for the
// illustrated interface. Like lordtxt.lrd, a copy in the world directory
// takes precedence. fields are {name}/value pairs filled into the text.
func (g *Game) sceneText(name string, fields ...string) []string {
	if g.sceneTxt == nil {
		g.sceneTxt = map[string][]string{}
		lines, err := g.assetLines("illustrated.lrd")
		if err != nil {
			g.fatalf("load illustrated.lrd: %v", err)
		}
		section := ""
		for _, l := range lines {
			switch {
			case strings.HasPrefix(l, "@#"):
				section = strings.TrimSpace(l[2:])
			case section != "" && !strings.HasPrefix(l, ";"):
				g.sceneTxt[section] = append(g.sceneTxt[section], l)
			}
		}
		// Blank lines separate sections in the file; they are not text.
		for name, text := range g.sceneTxt {
			for len(text) > 0 && strings.TrimSpace(text[len(text)-1]) == "" {
				text = text[:len(text)-1]
			}
			g.sceneTxt[name] = text
		}
	}
	text := g.sceneTxt[name]
	if len(fields) == 0 {
		return text
	}
	r := strings.NewReplacer(fields...)
	out := make([]string, len(text))
	for i, l := range text {
		out[i] = r.Replace(l)
	}
	return out
}

// sceneEntry is the text after key in a section of "key text" lines.
func (g *Game) sceneEntry(section, key string) string {
	for _, l := range g.sceneText(section) {
		if k, text, ok := strings.Cut(l, " "); ok && k == key {
			return strings.TrimSpace(text)
		}
	}
	return ""
}

// showScene writes a section of illustrated.lrd, indented like the game's
// own text.
func (g *Game) showScene(name string, fields ...string) {
	for _, l := range g.sceneText(name, fields...) {
		if l == "" {
			g.sln("")
		} else {
			g.lln("  " + l)
		}
	}
}
