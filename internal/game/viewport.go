package game

import "github.com/charmbracelet/x/ansi"

// openViewport gives a fixed-screen reader or picker exclusive use of input.
func (g *Game) openViewport(textOnly bool) func() {
	c := g.con
	attr, mouse := c.Attr, c.sceneMouse
	scene, refresh := c.scene, c.refreshScene
	c.sceneMouse = nil
	if textOnly && scene != nil {
		c.Raw(deleteScene)
		c.scene, c.refreshScene = nil, nil
	}
	terminal := c.scene == nil
	stopResize := g.sess.WatchResize()
	if terminal {
		c.Raw("\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1003h\x1b[?1006h")
	}
	return func() {
		stopResize()
		if terminal {
			c.Raw("\x1b[?1006l\x1b[?1003l\x1b[?1000l\x1b[?1049l\x1b[0m\x1b[?25h")
			c.sent = -1
			c.Flush()
		}
		c.Attr, c.sceneMouse = attr, mouse
		c.scene, c.refreshScene = scene, refresh
		if scene != nil {
			if terminal {
				c.Raw("\x1b[?25l\x1b[?1000h\x1b[?1006h")
				if g.illustration != nil {
					c.Raw("\x1b[?1003h")
				}
			}
			if s := g.illustration; s != nil {
				s.Choices, s.Hover = nil, -1
			}
			c.Clear()
		}
		g.curlinenum, g.curcolnum = 1, 1
	}
}

func (g *Game) viewportSize() (cols, rows int) {
	if scene := g.con.scene; scene != nil {
		size := scene.Window.Size()
		return max(1, size.X), max(1, size.Y)
	}
	profile := g.sess.TerminalProfile()
	return max(1, profile.Cols), max(1, profile.Rows)
}

// viewportCell translates mouse reports into zero-based text-window cells.
func (g *Game) viewportCell(x, y int) (col, row int) {
	if scene := g.con.scene; scene != nil {
		p, w := g.scenePoint(x, y), scene.Window
		if !p.In(w.Bounds) {
			return -1, -1
		}
		p = p.Sub(w.Bounds.Min)
		return p.X / w.Cell.X, p.Y / w.Cell.Y
	}
	return x - 1, y - 1
}

func (c *Console) viewportText(col, row, width, attr int, text string) {
	if width <= 0 {
		return
	}
	c.GotoXY(col, row)
	c.Attr = attr
	// Fixed-screen labels use CP437. One byte occupies one cell.
	c.Print(text[:min(len(text), width)])
}

func (c *Console) documentHyperlink(text, target string) {
	c.Raw(ansi.SetHyperlink(target))
	c.Print(text)
	c.Raw(ansi.ResetHyperlink())
}
