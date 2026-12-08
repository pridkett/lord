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
		g.con.Raw("\x1b[0m\x1b[?25l\x1b[?1000h\x1b[?1006h" + ansi.EraseEntireScreen + ansi.CursorHomePosition)
	}
	g.con.scene = g.kitty
	g.con.refreshScene = g.paintKitty
	g.con.sceneMouse = g.handleSceneMouse
	g.con.sceneDirty = true
	g.actionMenu = nil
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
	var frame image.Image
	if g.illustration != nil {
		status, inventory, hp := g.illustratedStatus()
		frame = g.illustration.Display(g.actionMenu, g.con.editing, status, inventory, hp)
	} else {
		frame = g.kitty.Display(g.actionMenu, g.con.editing)
	}
	if err := kitty.EncodeGraphics(g.sess, frame, &kitty.Options{
		ID: sceneImageID, Action: kitty.TransmitAndPut, Format: kitty.PNG, Transmission: kitty.Direct,
		Columns: g.sceneCols, Rows: g.sceneRows, Quiet: 2, Chunk: true, DoNotMoveCursor: true,
	}); err != nil {
		g.exit(0)
	}
	g.con.sceneDirty = false
}

func (g *Game) closeKitty() {
	g.con.scene.ClearActions()
	g.illustration = nil
	g.con.scene, g.con.refreshScene, g.con.sceneMouse = nil, nil, nil
	g.con.Raw(deleteScene + "\x1b[?1003l\x1b[?1000l\x1b[?1006l\x1b[?25h\x1b[0m" + ansi.EraseEntireScreen + ansi.CursorHomePosition)
	p := g.sess.ScreenProfile()
	g.con.Rows, g.con.Cols = p.Rows, p.Cols
	g.con.sent = -1
	g.lastrip = ""
	g.con.Flush()
}

// scenePoint maps the center of the reported one-based cell into the same
// cell rectangle used for the Kitty placement, including its footer.
func (g *Game) scenePoint(x, y int) image.Point {
	if x < 1 || y < 1 || x > g.sceneCols || y > g.sceneRows {
		return image.Pt(-1, -1)
	}
	height := rip.DisplayHeight
	if g.illustration != nil {
		height = rip.IllustratedHeight
	}
	return image.Pt((2*x-1)*rip.Width/(2*g.sceneCols), (2*y-1)*height/(2*g.sceneRows))
}

// The open lightbar handles its own pointer events. Outside it, the
// original RIP fields feed the same input queue as the keyboard.
func (g *Game) handleSceneMouse(k door.Key) bool {
	x, y, wheel, ok := k.Mouse()
	if !ok || g.actionMenu != nil {
		return false
	}
	if wheel == 0 {
		choices := g.kitty.ButtonsAt(g.scenePoint(x, y))
		if len(choices) == 1 {
			g.queueAction(choices[0])
		} else if len(choices) > 1 {
			g.chooseSceneAction(choices)
		}
	}
	return true
}

func (g *Game) queueAction(action rip.Action) {
	keys := make([]door.Key, len(action.Keys))
	for i := range keys {
		keys[i] = door.Key(action.Keys[i])
	}
	g.sess.Unget(keys...)
}

func (g *Game) chooseSceneAction(actions []rip.Action) {
	menu := &rip.ActionMenu{Choices: actions}
	g.actionMenu = menu
	if g.illustration == nil {
		g.con.Raw("\x1b[?1003h")
	}
	defer func() {
		if g.illustration == nil {
			g.con.Raw("\x1b[?1003l\x1b[?1000h")
		}
		g.actionMenu = nil
		g.con.sceneDirty = true
	}()
	g.con.sceneDirty = true
	for {
		k := g.inputEvent()
		prev := menu.Selected
		x, y, wheel, click := k.Mouse()
		hx, hy, hover := k.MouseHover()
		if hover {
			x, y = hx, hy
		}
		if hover || click {
			idx, hit := menu.ActionAt(g.scenePoint(x, y))
			switch {
			case wheel < 0:
				k = door.KeyUp
			case wheel > 0:
				k = door.KeyDown
			case hit:
				menu.Selected = idx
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
			menu.Selected = 0
		case door.KeyEnd:
			menu.Selected = len(actions) - 1
		case door.KeyUp, door.KeyLeft, door.KeyBackTab:
			menu.Selected = (menu.Selected + len(actions) - 1) % len(actions)
		case door.KeyDown, door.KeyRight, door.KeyTab:
			menu.Selected = (menu.Selected + 1) % len(actions)
		case door.KeyPgUp:
			menu.Selected = max(0, menu.Selected-rip.ActionPage)
		case door.KeyPgDn:
			menu.Selected = min(len(actions)-1, menu.Selected+rip.ActionPage)
		case door.KeyEnter:
			choose = true
		default:
			if k.IsByte() && k > ' ' {
				for i, a := range actions {
					if len(a.Keys) > 0 && door.Key(a.Keys[0]).Upper() == k.Upper() {
						menu.Selected = i
						choose = true
						break
					}
				}
			}
		}
		if choose {
			g.queueAction(actions[menu.Selected])
			return
		}
		if prev != menu.Selected {
			menu.First = min(menu.Selected, max(menu.First, menu.Selected-rip.ActionPage+1))
			g.con.sceneDirty = true
		}
	}
}
