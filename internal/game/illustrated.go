package game

import (
	"os"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/rip"
)

type illustratedLocation struct{ art, section, title string }

var (
	realmGate    = illustratedLocation{"gate", "THE REALM", "LEGEND OF THE|RED DRAGON"}
	recruit      = illustratedLocation{"training", "THE REALM / ARRIVAL", "NEW WARRIOR"}
	memorial     = illustratedLocation{"dragon", "THE REALM / FATE", "FALLEN WARRIOR"}
	townSquare   = illustratedLocation{"town", "THE REALM / TOWN", "TOWN SQUARE"}
	forestPath   = illustratedLocation{"forest", "THE WILDS / FOREST", "THE FOREST"}
	forestFight  = illustratedLocation{"battle", "THE WILDS / ENCOUNTER", "IN COMBAT"}
	dragonLair   = illustratedLocation{"dragon", "THE WILDS / LAIR", "THE RED DRAGON"}
	redDragonInn = illustratedLocation{"inn", "TOWN / HOSPITALITY", "RED DRAGON INN"}
	weaponsmith  = illustratedLocation{"forge", "TOWN / EQUIPMENT", "KING ARTHUR'S|WEAPONS"}
	armourer     = illustratedLocation{"forge", "TOWN / EQUIPMENT", "ABDUL'S ARMOUR"}
	bankVault    = illustratedLocation{"bank", "TOWN / TREASURY", "YE OLDE BANK"}
	healersHut   = illustratedLocation{"healer", "THE REALM / REMEDIES", "HEALER'S HUT"}
	trainingYard = illustratedLocation{"training", "TOWN / TRAINING", "TURGON'S|TRAINING"}
	chronicle    = illustratedLocation{"ledger", "THE REALM / CHRONICLE", "DAILY NEWS"}
	correspond   = illustratedLocation{"ledger", "THE REALM / POST", "CORRESPONDENCE"}
	warriorFolio = illustratedLocation{"ledger", "THE REALM / RECORDS", "WARRIOR RECORD"}
	cardTable    = illustratedLocation{"tavern", "THE WILDS / WAGER", "BLACKJACK"}
	darkTavern   = illustratedLocation{"tavern", "THE WILDS / HOSPITALITY", "DARKCLOAK TAVERN"}
)

func graphicsPreference() string {
	if mode := os.Getenv("RENEGADE_LORD_GRAPHICS"); mode != "" {
		return mode
	}
	return os.Getenv("LORD_GRAPHICS")
}

// location changes the plate for this screen and restores the caller's plate
// when the gameplay routine returns. The original text stays on the page.
func (g *Game) location(place illustratedLocation) func() {
	old := g.illustratedAt
	g.showLocation(place)
	return func() { g.showLocation(old) }
}

func (g *Game) showLocation(place illustratedLocation) {
	if !g.illustrated || place.art == "" {
		return
	}
	opened := g.illustration == nil
	if opened {
		g.illustration = rip.NewIllustration()
		g.con.scene = g.illustration.Text
		g.con.refreshScene = g.paintKitty
		g.con.sceneMouse = g.handleIllustratedMouse
		size := g.illustration.Text.Window.Size()
		g.con.Cols, g.con.Rows = size.X, size.Y
		g.con.scene.ClearText(7, false)
		g.curlinenum, g.curcolnum = 1, 1
		g.con.Raw("\x1b[0m\x1b[?25l\x1b[?1006h\x1b[?1003h\x1b[2J\x1b[H")
	}
	if g.illustratedAt == place && !opened {
		return
	}
	if err := g.illustration.SetLocation(place.art, place.section, place.title); err != nil {
		g.fatalf("load LORD illustration %q: %v", place.art, err)
	}
	g.illustratedAt = place
	g.con.sceneDirty = true
}

func (g *Game) illustratedStatus() (string, string, int) {
	p := g.player
	if p == nil && g.state == nil {
		return "", "", -1
	}
	if p == nil {
		return "Day " + itoa(g.state.Days), "", -1
	}
	hp := int(max(0, min(p.HP, p.HPMax)) * 100 / max(1, p.HPMax))
	return "HP " + prettyInt(p.HP) + "/" + prettyInt(p.HPMax) + "   Level " + prettyInt(p.Level),
		"Gold " + prettyInt(p.Gold) + "   Fights " + prettyInt(p.ForestFights), hp
}

func (g *Game) handleIllustratedMouse(k door.Key) bool {
	if g.actionMenu != nil {
		return false
	}
	x, y, wheel, click := k.Mouse()
	hx, hy, hover := k.MouseHover()
	if !click && !hover {
		return false
	}
	if hover {
		x, y = hx, hy
	}
	s := g.illustration
	i := s.ButtonAt(g.scenePoint(x, y), g.con.editing)
	if i != s.Hover {
		s.Hover = i
		g.con.sceneDirty = true
	}
	if click && wheel == 0 && i >= 0 {
		if g.con.editing {
			g.sess.Unget(door.KeyEnter)
		} else if s.MoreButton(i) {
			g.chooseSceneAction(s.Choices)
		} else {
			g.queueAction(s.Choices[i])
		}
	}
	return true
}

func command(key, label string) rip.Action { return rip.Action{Keys: key, Label: label} }

// illustratedKey binds mouse and keyboard actions only for the active prompt.
// RIP sections supply their own fields and keep their original input behavior.
func (g *Game) illustratedKey(choices ...rip.Action) string {
	if g.illustration == nil {
		return g.getkey()
	}
	return g.getkey(choices...)
}
