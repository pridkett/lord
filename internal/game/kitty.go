package game

import (
	"fmt"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/screen"
)

// Scope deletions to LORD. Other doors and the BBS own their own images.
const sceneImageID = 4242003

var deleteScene = ansi.KittyGraphics(nil, "a=d", "d=I", fmt.Sprintf("i=%d", sceneImageID), "q=2")

func (g *Game) showKitty(name string) {
	p := g.sess.ScreenProfile()
	rows, cols := max(3, p.Rows), max(1, p.Cols)
	artRows := max(1, rows*2/3-1)
	if name == "INTRO" {
		artRows = rows - 2
	}
	// A 640x350 EGA screen was displayed on a 4:3 monitor. A typical
	// terminal cell is twice as high as it is wide.
	artCols := max(1, min(cols, artRows*8/3))
	artRows = min(artRows, max(1, (artCols*3+7)/8))
	g.con.Raw("\x1b[r" + deleteScene + ansi.EraseEntireScreen + ansi.CursorPosition((cols-artCols)/2+1, 1))
	if err := kitty.EncodeGraphics(g.sess, g.kitty.Paletted, &kitty.Options{
		ID: sceneImageID, Action: kitty.TransmitAndPut, Format: kitty.PNG, Transmission: kitty.Direct,
		Columns: artCols, Rows: artRows, Quiet: 2, Chunk: true, DoNotMoveCursor: true,
	}); err != nil {
		g.exit(0)
	}
	hint := "Press a key to continue"
	if len(g.kitty.Actions) > 0 {
		hint = "Tab: actions   Type a shortcut to play"
	}
	g.con.Raw(ansi.CursorPosition(1, artRows+1) + "\x1b[0m" + hint[:min(len(hint), cols)])
	g.con.textTop = artRows + 1
	g.con.Rows = rows - g.con.textTop
	g.con.Cols = cols
	g.con.sent = -1
	g.con.Raw(ansi.SetTopBottomMargins(g.con.textTop+1, rows))
	g.con.GotoXY(0, 0)
}

func (g *Game) closeKitty() {
	g.con.Raw(deleteScene + "\x1b[r\x1b[0m" + ansi.EraseEntireScreen + ansi.CursorHomePosition)
	g.con.sent = -1
	g.con.Rows += g.con.textTop
	g.con.textTop = 0
	g.kitty.Actions = nil
	g.con.Flush()
}

func (g *Game) chooseSceneAction() {
	actions := g.kitty.Actions
	menu := screen.Menu{Title: "Scene actions", Theme: screen.Amber, RequireSelection: true, Default: 0}
	for _, a := range actions {
		item := screen.Item{Label: a.Label}
		if len(a.Keys) == 1 && a.Keys[0] > ' ' {
			item.Key = a.Keys[0]
		}
		menu.Items = append(menu.Items, item)
	}
	i := g.choose(menu)
	if i < 0 {
		return
	}
	// Queue the button's host command ahead of ordinary caller typeahead.
	var keys []door.Key
	for _, k := range []byte(actions[i].Keys) {
		keys = append(keys, door.Key(k))
	}
	g.sess.Unget(keys...)
}
