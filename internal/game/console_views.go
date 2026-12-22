package game

import (
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/rip"
)

// A console view belongs to one displayed prompt. The console clears it on
// input. Never put a player record, a monster record or the shop's internal
// stock table in a view, even for the player's own character.
func (g *Game) consoleView(view any) {
	if g.PlainConsole {
		g.sess.ConsoleDetails(door.ConsoleDetails{State: view})
	}
}

// The bundled art embeds both the scene and its hotkeys. Keep the
// playable choices in text even when the console omits the drawing.
func (g *Game) consoleArtSummary(section string) string {
	switch section {
	case "CLOAK":
		return "Dark Cloak Tavern: C Converse, E Etchings, T Bartender, Y Stats, D News, G Gamble, W Old man, R Return"
	case "CHANCE":
		return "Chance: S Switch class, T Colors, P Practice, R Return"
	case "FAIRY":
		return "You discover a group of fairies bathing in a forest pool."
	case "BANK":
		return "Bank: D Deposit, W Withdraw, T Transfer, R Return"
	case "RDI", "RDIF":
		return "Inn: C Converse, D News, F Flirt, T Bartender, G Room, V Stats, H Bard, M Announce, R Return"
	case "BT", "BTF", "BT1", "BT1F":
		var options []string
		for _, action := range g.bartenderChoices() {
			options = append(options, action.Keys+" "+action.Label)
		}
		return "Bartender: " + strings.Join(options, ", ")
	case "VIOLET":
		var options []string
		for _, item := range g.violetMenu("").Items {
			if !item.Disabled {
				options = append(options, string(item.Key)+" "+item.Label)
			}
		}
		return "Violet: " + strings.Join(options, ", ")
	}
	return ""
}

type warriorView struct {
	Name         string `json:"name"`
	Level        int64  `json:"level"`
	Experience   int64  `json:"experience"`
	HP           int64  `json:"hp"`
	MaxHP        int64  `json:"max_hp"`
	ForestFights int64  `json:"forest_fights"`
	PlayerFights int64  `json:"player_fights"`
	Gold         int64  `json:"gold"`
	Bank         int64  `json:"bank"`
	Weapon       string `json:"weapon"`
	Armour       string `json:"armour"`
	Strength     int64  `json:"strength"`
	Defense      int64  `json:"defense"`
	BaseStrength int64  `json:"base_strength"`
	BaseDefense  int64  `json:"base_defense"`
	Charm        int64  `json:"charm"`
	Gems         int64  `json:"gems"`
}

type forestView struct {
	HP           int64 `json:"hp"`
	MaxHP        int64 `json:"max_hp"`
	ForestFights int64 `json:"forest_fights"`
	Gold         int64 `json:"gold"`
	Gems         int64 `json:"gems"`
}

type fightChoice struct {
	Choice string `json:"choice"`
	Label  string `json:"label"`
	Uses   int64  `json:"uses,omitempty"`
	key    string
}

// FightView uses the same actions as the illustrated command rail. In
// particular, Run is offered even when a hidden rule will thwart the attempt.
type FightView struct {
	Damage     *MonsterDamage `json:"monster_damage,omitempty"`
	Forest     bool           `json:"forest,omitempty"`
	HP         int64          `json:"hp"`
	Opponent   string         `json:"opponent"`
	OpponentHP int64          `json:"opponent_hp"`
	Choices    []fightChoice  `json:"choices"`
}

func (v FightView) Key(choice string) string {
	for _, action := range v.Choices {
		if action.Choice == choice {
			return action.key
		}
	}
	return ""
}

func fightView(p, op *Player, actions []rip.Action) FightView {
	v := FightView{HP: p.HP, Opponent: dispStr(op.Name), OpponentHP: op.HP}
	names := map[string]string{"A": "attack", "S": "stats", "R": "run", "H": "heal", "D": "death_knight", "M": "mystical", "T": "thieving"}
	uses := map[string]int64{"D": p.LevelW, "M": p.LevelM, "T": p.LevelT}
	for _, a := range actions {
		if name, ok := names[a.Keys]; ok {
			v.Choices = append(v.Choices, fightChoice{Choice: name, Label: a.Label, Uses: uses[a.Keys], key: a.Keys})
		}
	}
	return v
}

type stockRow struct {
	Item     int64  `json:"item"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Required int64  `json:"required"`
	Red      bool   `json:"red"`
}

type stockView struct {
	Requirement string     `json:"requirement"`
	Available   int64      `json:"available"`
	Shop        string     `json:"shop"`
	Items       []stockRow `json:"items"`
}

type offerView struct {
	MustSellFirst bool   `json:"must_sell_first"`
	Affordable    bool   `json:"affordable"`
	Shop          string `json:"shop"`
	Name          string `json:"name"`
	Price         int64  `json:"price"`
	Requirement   string `json:"requirement"`
	Required      int64  `json:"required"`
	Available     int64  `json:"available"`
}
