package game

import (
	"fmt"
	"image"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/rip"
)

// Scope deletions to LORD. Other doors and the BBS own their own images.
const sceneImageID = 4242003

var deleteScene = ansi.KittyGraphics(nil, "a=d", "d=I", fmt.Sprintf("i=%d", sceneImageID), "q=2")

func (g *Game) showKitty() {
	if g.con.scene == nil {
		g.con.Raw("\x1b[0m\x1b[?25l" + ansi.EraseEntireScreen + ansi.CursorHomePosition)
	}
	g.con.scene = g.kitty
	g.con.refreshScene = g.paintKitty
	g.con.sceneDirty = true
	g.actionIndex = -1
	size := g.kitty.Window.Size()
	// Some scenes disable TTY output or use a single cell as a sink. The
	// game still needs a usable pagination interval for its logical lines.
	g.con.Cols, g.con.Rows = max(1, size.X), max(2, size.Y)
	if size.X == 0 {
		p := g.sess.ScreenProfile()
		g.con.Cols, g.con.Rows = p.Cols, max(2, p.Rows)
	}
}

func (g *Game) paintKitty() {
	p := g.sess.ScreenProfile()
	if !g.con.sceneDirty && p.Cols == g.sceneCols && p.Rows == g.sceneRows {
		return
	}
	g.sceneCols, g.sceneRows = max(1, p.Cols), max(1, p.Rows)
	g.con.Raw(ansi.CursorHomePosition)
	if err := kitty.EncodeGraphics(g.sess, g.kitty.Display(g.actionIndex, g.actionFirst, g.con.editing), &kitty.Options{
		ID: sceneImageID, Action: kitty.TransmitAndPut, Format: kitty.PNG, Transmission: kitty.Direct,
		Columns: g.sceneCols, Rows: g.sceneRows, Quiet: 2, Chunk: true, DoNotMoveCursor: true,
	}); err != nil {
		g.exit(0)
	}
	g.con.sceneDirty = false
}

func (g *Game) closeKitty() {
	g.con.scene, g.con.refreshScene = nil, nil
	g.con.Raw(deleteScene + "\x1b[?25h\x1b[0m" + ansi.EraseEntireScreen + ansi.CursorHomePosition)
	p := g.sess.ScreenProfile()
	g.con.Rows, g.con.Cols = p.Rows, p.Cols
	g.con.sent = -1
	g.kitty.Actions = nil
	g.lastrip = ""
	g.con.Flush()
}

func (g *Game) chooseSceneAction() {
	actions := g.kitty.Actions
	g.actionIndex, g.actionFirst = 0, 0
	g.con.Raw("\x1b[?1003h\x1b[?1006h")
	defer func() {
		g.con.Raw("\x1b[?1006l\x1b[?1003l")
		g.actionIndex = -1
		g.con.sceneDirty = true
	}()
	g.con.sceneDirty = true
	for {
		k := g.inputEvent()
		prev := g.actionIndex
		x, y, wheel, click := k.Mouse()
		hx, hy, hover := k.MouseHover()
		if hover {
			x, y = hx, hy
		}
		if hover || click {
			pt := image.Pt((2*x-1)*rip.Width/(2*g.sceneCols), (2*y-1)*rip.DisplayHeight/(2*g.sceneRows))
			idx, hit := g.kitty.ActionAt(pt, g.actionFirst)
			switch {
			case wheel < 0:
				k = door.KeyUp
			case wheel > 0:
				k = door.KeyDown
			case hit:
				g.actionIndex = idx
				if click {
					k = door.KeyEnter
				}
			default:
				continue
			}
		}
		choose := false
		switch k {
		case door.KeyEsc:
			return
		case door.KeyHome:
			g.actionIndex = 0
		case door.KeyEnd:
			g.actionIndex = len(actions) - 1
		case door.KeyUp, door.KeyLeft, door.KeyBackTab:
			g.actionIndex = (g.actionIndex + len(actions) - 1) % len(actions)
		case door.KeyDown, door.KeyRight, door.KeyTab:
			g.actionIndex = (g.actionIndex + 1) % len(actions)
		case door.KeyPgUp:
			g.actionIndex = max(0, g.actionIndex-rip.ActionPage)
		case door.KeyPgDn:
			g.actionIndex = min(len(actions)-1, g.actionIndex+rip.ActionPage)
		case door.KeyEnter:
			choose = true
		default:
			if k.IsByte() && k > ' ' {
				for i, a := range actions {
					if len(a.Keys) > 0 && door.Key(a.Keys[0]).Upper() == k.Upper() {
						g.actionIndex = i
						choose = true
						break
					}
				}
			}
		}
		if choose {
			var keys []door.Key
			for _, b := range []byte(actions[g.actionIndex].Keys) {
				keys = append(keys, door.Key(b))
			}
			g.sess.Unget(keys...)
			return
		}
		if prev != g.actionIndex {
			g.actionFirst = min(g.actionIndex, max(g.actionFirst, g.actionIndex-rip.ActionPage+1))
			g.con.sceneDirty = true
		}
	}
}
