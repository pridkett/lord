package game

import (
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/rip"
)

// yesNoPrompt keeps the question in the scene and offers its answers in the
// command rail. Text and RIP clients use the original suffix and key echo.
func (g *Game) yesNoPrompt(question, suffix, defaultKey string) string {
	illustrated := g.illustratedLayout()
	if illustrated {
		g.lln(question)
	} else {
		g.lw(question + suffix)
	}
	answer := g.yesNoKey(defaultKey, "Yes", "No")
	if !illustrated {
		g.sln(answer)
	}
	return answer
}

func (g *Game) yesNoKey(defaultKey, yes, no string) string {
	g.sess.ConsolePrompt("yes_no")
	scene := g.illustration
	if scene == nil {
		key := strings.ToUpper(g.getkey())
		if key == "Y" || key == "N" {
			return key
		}
		return defaultKey
	}

	choices := []rip.Action{command("Y", yes), command("N", no)}
	defer g.showIllustratedChoices(choices)()
	g.curlinenum = 1
	scene.ChoiceFocus = pick(defaultKey == "Y", 0, 1)
	for {
		switch g.inputEvent().Upper() {
		case 'Y':
			return "Y"
		case 'N', door.KeyEsc:
			return "N"
		case door.KeyEnter:
			return choices[scene.ChoiceFocus].Keys
		case door.KeyUp, door.KeyDown, door.KeyLeft, door.KeyRight, door.KeyTab, door.KeyBackTab:
			scene.ChoiceFocus = 1 - scene.ChoiceFocus
			scene.Hover = -1
			g.con.sceneDirty = true
		}
	}
}
