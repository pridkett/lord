package game

import (
	"fmt"
	"os"
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/rip"
)

type illustratedLocation struct{ art, section, title string }

var (
	realmGate      = illustratedLocation{"gate", "THE REALM", "LEGEND OF THE|RED DRAGON"}
	recruit        = illustratedLocation{"training", "THE REALM / ARRIVAL", "NEW WARRIOR"}
	memorial       = illustratedLocation{"dragon", "THE REALM / FATE", "FALLEN WARRIOR"}
	townSquare     = illustratedLocation{"town", "THE REALM / TOWN", "TOWN SQUARE"}
	duelingField   = illustratedLocation{"dueling-field", "THE REALM / OUTSKIRTS", "THE DUELING|FIELD"}
	forestPath     = illustratedLocation{"forest", "THE WILDS / FOREST", "THE FOREST"}
	forestTrader   = illustratedLocation{"forest/horse-trader", "THE WILDS / CLEARING", "HORSE TRADER"}
	forestCave     = illustratedLocation{"cave", "THE WILDS / CAVE", "CREEPY EVENT"}
	oliviaPortrait = illustratedLocation{"olivia", "THE WILDS / CAVE", "OLIVIA"}
	forestFight    = illustratedLocation{"battle", "THE WILDS / ENCOUNTER", "IN COMBAT"}
	dragonLair     = illustratedLocation{"dragon", "THE WILDS / LAIR", "THE RED DRAGON"}
	dragonAwake    = illustratedLocation{"forest/dragon-awake", dragonLair.section, dragonLair.title}
	redDragonInn   = illustratedLocation{"inn", "TOWN / HOSPITALITY", "RED DRAGON INN"}
	weaponsmith    = illustratedLocation{"forge", "TOWN / EQUIPMENT", "KING ARTHUR'S|WEAPONS"}
	armourer       = illustratedLocation{"forge", "TOWN / EQUIPMENT", "ABDUL'S ARMOUR"}
	bankVault      = illustratedLocation{"bank", "TOWN / TREASURY", "YE OLDE BANK"}
	healersHut     = illustratedLocation{"healer", "THE REALM / REMEDIES", "HEALER'S HUT"}
	trainingYard   = illustratedLocation{"training", "TOWN / TRAINING", "TURGON'S|TRAINING"}
	chronicle      = illustratedLocation{"ledger", "THE REALM / CHRONICLE", "DAILY NEWS"}
	correspond     = illustratedLocation{"ledger", "THE REALM / POST", "CORRESPONDENCE"}
	warriorFolio   = illustratedLocation{"ledger", "THE REALM / RECORDS", "WARRIOR RECORD"}
	cardTable      = illustratedLocation{"tavern", "THE WILDS / WAGER", "BLACKJACK"}
	darkTavern     = illustratedLocation{"tavern", "THE WILDS / HOSPITALITY", "DARKCLOAK TAVERN"}
)

func forestScene(art string) illustratedLocation {
	place := forestPath
	place.art = "forest/" + art
	return place
}

// Only use built-in names for file paths. Operator tables can reorder,
// recolor or replace monsters, and several levels share a monster.
func forestEncounter(op *Player) illustratedLocation {
	name := strings.TrimSpace(dispStr(op.Name))
	// Legacy lenemy.bin files may still use the original spelling.
	if strings.EqualFold(name, "Clancy, Son Of Emporor Len") {
		name = "Clancy, Son Of Emperor Len"
	}
	for i := range monsterStats {
		builtIn := monsterStats[i].Name
		if strings.EqualFold(name, builtIn) {
			place := forestFight
			slug := strings.ReplaceAll(strings.ToLower(builtIn), ",", "")
			place.art = "bestiary/" + strings.ReplaceAll(slug, " ", "-")
			return place
		}
	}
	return forestFight
}

func graphicsPreference() string {
	if mode := boardSetting("LORD_GRAPHICS"); mode != "" {
		return mode
	}
	if mode := os.Getenv("LORD_GRAPHICS"); mode != "" {
		return mode
	}
	if boardSetting("LEGACY_GRAPHICS") == "1" {
		return "rip"
	}
	return ""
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

// illustratedLayout leaves operator-supplied text in its original layout.
func (g *Game) illustratedLayout() bool {
	return g.illustrated && !g.customText
}

func (g *Game) illustratedStatus() rip.IllustrationHUD {
	hud := rip.IllustrationHUD{Health: -1}
	p := g.player
	if p == nil {
		if g.state != nil {
			hud.Rows[1][0] = "Day " + itoa(g.dayOnEntry())
		}
		return hud
	}
	hud.Health = int(max(0, min(p.HP, p.HPMax)) * 100 / max(1, p.HPMax))
	hud.Rows[1] = [2]string{"HP " + prettyInt(p.HP) + "/" + prettyInt(p.HPMax), "Level " + prettyInt(p.Level)}
	hud.Rows[2] = [2]string{"Gold " + prettyInt(p.Gold), "Gems " + prettyInt(p.Gem)}
	hud.Rows[3][0] = "Fights " + prettyInt(p.ForestFights)
	atBank := g.illustratedAt == bankVault && g.illustratedLayout()
	if atBank {
		hud.Rows[0][0] = "Bank " + prettyInt(p.Bank)
	}
	// The shops ask for strength and defense, not forest fights.
	switch g.illustratedAt {
	case weaponsmith:
		hud.Rows[3][0] = "Strength " + prettyInt(p.Str)
	case armourer:
		hud.Rows[3][0] = "Defense " + prettyInt(p.Def)
	}
	op := g.illustratedOpponent
	if op != nil && g.illustratedAt != warriorFolio {
		hud.Rows[0][0] = "Enemy HP " + prettyInt(max(0, op.HP))
	}
	if op != nil || g.illustratedAt.section == forestPath.section || g.illustratedAt == forestTrader ||
		g.illustratedAt == forestCave || g.illustratedAt == oliviaPortrait || g.illustratedAt == weaponsmith ||
		g.illustratedAt == townSquare || g.illustratedAt == trainingYard || g.illustratedAt == duelingField || atBank ||
		g.illustratedAt.section == towerApproach || g.illustratedAt.section == towerChamber {
		seconds := max(0, g.secondsRemaining()-30)
		hud.Rows[3][1] = fmt.Sprintf("Time %d:%02d", seconds/60, seconds%60)
	}
	return hud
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
		if s.ChoiceFocus >= 0 && i >= 0 {
			s.ChoiceFocus = i
		}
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

func (g *Game) showIllustratedChoices(choices []rip.Action) func() {
	scene := g.illustration
	scene.Choices = choices
	g.con.sceneDirty = true
	return func() {
		scene.Choices, scene.ChoiceFocus, scene.Hover = nil, -1, -1
		g.con.sceneDirty = true
	}
}

// illustratedKey binds mouse and keyboard actions only for the active prompt.
// RIP sections supply their own fields and keep their original input behavior.
func (g *Game) illustratedKey(choices ...rip.Action) string {
	if g.illustration == nil {
		return g.getkey()
	}
	return g.getkey(choices...)
}
