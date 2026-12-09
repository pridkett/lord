package game

import (
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/screen"
	"github.com/pridkett/lord/internal/rip"
)

func (g *Game) choose(menu screen.Menu) int {
	i, err := screen.Choose(g.sess, func() (door.Key, error) { return g.inputEvent(), nil }, menu)
	g.con.sent = -1
	if err == screen.ErrUnavailable {
		return -1
	}
	if err != nil {
		g.exit(0)
	}
	return i
}

func (g *Game) lightbars() bool {
	return !g.rip && !g.illustrated && !g.customText && screen.Available(g.sess)
}

func (g *Game) menuKey(menu screen.Menu, cancel string) string {
	i := g.choose(menu)
	if i < 0 {
		return cancel
	}
	return strings.ToUpper(string(menu.Items[i].Key))
}

var introChoices = screen.Menu{Title: "Legend of the Red Dragon", Theme: screen.Amber, Items: []screen.Item{
	{Key: 'E', Label: "Enter realm"},
	{Key: 'S', Label: "Story"},
	{Key: 'I', Label: "Instructions"},
	{Key: 'L', Label: "List warriors"},
	{Key: 'A', Label: "About the Go edition"},
	{Key: 'Q', Label: "Quit back to the BBS"},
}}

func init() {
	for k := byte('0'); k <= '9'; k++ {
		introChoices.Items = append(introChoices.Items, screen.Item{Key: k, Hidden: true})
	}
}

var townChoices = screen.Menu{Title: "The Town Square", Theme: screen.Amber, Default: -1, RequireSelection: true, Items: []screen.Item{
	{Key: 'F', Label: "Forest"},
	{Key: 'I', Label: "Red Dragon Inn"},
	{Key: 'K', Label: "King Arthur's Weapons"},
	{Key: 'A', Label: "Abdul's Armour"},
	{Key: 'Y', Label: "Ye Olde Bank"},
	{Key: 'H', Label: "Healer's Hut"},
	{Key: 'T', Label: "Turgon's Warrior Training"},
	{Key: 'S', Label: "Slaughter other players"},
	{Key: 'V', Label: "View your stats"},
	{Key: 'L', Label: "List warriors"},
	{Key: 'P', Label: "People on-line"},
	{Key: 'D', Label: "Daily news"},
	{Key: 'W', Label: "Write mail"},
	{Key: 'R', Label: "Read mail"},
	{Key: 'M', Label: "Make an announcement"},
	{Key: 'C', Label: "Conjugality list"},
	{Key: 'O', Label: "Other places"},
	{Key: '1', Label: "Game statistics"},
	{Key: 'X', Label: "Toggle expert mode"},
	{Key: 'Q', Label: "Quit to the fields"},
	{Key: '?', Hidden: true},
	{Key: '2', Hidden: true},
	{Key: '3', Hidden: true},
	{Key: '4', Hidden: true},
	{Key: ' ', Hidden: true},
}}

func (g *Game) illustratedMenuKey(menu screen.Menu) string {
	actions := make([]rip.Action, 0, len(menu.Items))
	for _, item := range menu.Items {
		if !item.Hidden {
			actions = append(actions, command(string(item.Key), item.Label))
		}
	}
	return strings.ToUpper(g.illustratedKey(actions...))
}
