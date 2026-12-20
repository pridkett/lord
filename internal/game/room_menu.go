package game

import (
	"fmt"
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/screen"
	"github.com/pridkett/lord/internal/rip"
)

// roomMenuKey uses the same choices for full-screen Kitty and ANSI menus.
// Streaming clients get visible shortcuts, with the same descriptions.
func (g *Game) roomMenuKey(menu screen.Menu, cancel string) string {
	if g.illustratedLayout() {
		return g.illustratedRoomMenu(menu, cancel)
	}
	if g.lightbars() {
		return g.menuKey(menu, cancel)
	}
	// A streaming console can show the whole menu in one frame. A paging
	// prompt halfway through it would consume the menu's input label.
	if g.PlainConsole {
		g.curlinenum = 1
	}
	g.sln("")
	g.lln("  `%" + menu.Title)
	for _, line := range menu.Info {
		g.sln("  " + line)
	}
	g.sln("")
	for _, item := range menu.Items {
		if !item.Hidden {
			g.lln(fmt.Sprintf("  `%%[%c] %s `2 %s", item.Key, item.Label, item.Detail))
		}
	}
	g.commandPrompt()
	return strings.ToUpper(g.getkey())
}

func (g *Game) fixedRoomMenu() bool { return g.illustratedLayout() || g.lightbars() }

func (g *Game) illustratedRoomMenu(menu screen.Menu, cancel string) string {
	defer g.openViewport(false)()
	s := g.illustration
	defer func() { s.MenuHint = "" }()

	var choices []screen.Item
	selected := -1
	details := false
	for i, item := range menu.Items {
		if item.Hidden || item.Disabled {
			continue
		}
		if menu.Default == i {
			selected = len(choices)
		}
		choices = append(choices, item)
		details = details || item.Detail != ""
	}
	width, height := g.viewportSize()
	top := 1
	if len(menu.Info) > 0 {
		top += len(menu.Info) + 1
	}
	last := -1
	var lastProfile door.ScreenProfile
	for {
		profile := g.sess.ScreenProfile()
		// The image fills the terminal. A target must cover at least one
		// reported mouse row even when the terminal has larger cells.
		heightInTextCells := max(1, profile.Rows) * s.Text.Window.Cell.Y
		pitch := max(2, (rip.IllustratedHeight+heightInTextCells-1)/heightInTextCells)
		rows := max(1, (height-top)/pitch)
		columns := 1
		if len(choices) > rows && !details {
			columns = 2
		}
		capacity := rows * columns
		base := max(0, selected) / capacity * capacity
		end := min(base+capacity, len(choices))
		colWidth := (width - 4) / columns
		if profile != lastProfile || selected != last || g.con.sceneDirty {
			s.MenuHint = "Arrows / Tab  Move    Enter / Click  Select"
			if len(choices) > capacity {
				s.MenuHint = fmt.Sprintf("Arrows / PgUp / PgDn  Move    Enter / Click  Select    %d-%d/%d", base+1, end, len(choices))
			}
			c := g.con
			c.Attr = 7
			c.Clear()
			for i, info := range menu.Info {
				c.viewportText(2, i+1, width-4, 14, info)
			}
			for i, item := range choices[base:end] {
				col, row := 2+(i/rows)*colWidth, top+(i%rows)*pitch
				g.drawRoomChoice(item, col, row, colWidth-1, selected == base+i)
			}
			c.Flush()
			last, lastProfile = selected, profile
		}

		key := g.inputEvent()
		x, y, wheel, click := key.Mouse()
		hx, hy, hover := key.MouseHover()
		if hover {
			x, y = hx, hy
		}
		if click || hover {
			if profile != g.sess.ScreenProfile() {
				continue
			}
			if wheel != 0 {
				selected = min(len(choices)-1, max(0, selected+wheel))
				continue
			}
			col, row := g.viewportCell(x, y)
			if col >= 2 && col < 2+colWidth*columns && row >= top && row < top+rows*pitch {
				i := base + (col-2)/colWidth*rows + (row-top)/pitch
				if i < end {
					if click {
						return string(choices[i].Key)
					}
					selected = i
				}
			}
			continue
		}
		switch key.Upper() {
		case door.KeyUp, door.KeyBackTab:
			selected = pick(selected < 1, len(choices)-1, selected-1)
		case door.KeyDown, door.KeyTab:
			selected = (selected + 1) % len(choices)
		case door.KeyLeft:
			selected = max(0, selected-rows)
		case door.KeyRight:
			selected = min(len(choices)-1, max(0, selected)+rows)
		case door.KeyPgUp:
			selected = max(0, selected-capacity)
		case door.KeyPgDn:
			selected = min(len(choices)-1, max(0, selected)+capacity)
		case door.KeyHome:
			selected = 0
		case door.KeyEnd:
			selected = len(choices) - 1
		case door.KeyEnter:
			if selected >= 0 {
				return string(choices[selected].Key)
			}
			if !menu.RequireSelection {
				return cancel
			}
		case door.KeyEsc:
			return cancel
		default:
			for _, item := range menu.Items {
				if door.Key(item.Key).Upper() == key.Upper() && !item.Disabled {
					return string(item.Key)
				}
			}
			if key.IsRune() && strings.ContainsRune(menu.CancelKeys, key.Upper().Rune()) {
				return cancel
			}
		}
	}
}

func (g *Game) drawRoomChoice(item screen.Item, col, row, width int, focus bool) {
	c := g.con
	attr := 15
	if focus {
		attr = 0x6f
	}
	label := fmt.Sprintf(" [%c] %s", item.Key, item.Label)
	labelWidth := width
	if item.Detail != "" {
		labelWidth = min(width, 23)
		c.viewportText(col+labelWidth, row, width-labelWidth, pick(focus, attr, 7), fmt.Sprintf("%-*s", width-labelWidth, item.Detail))
	}
	c.viewportText(col, row, labelWidth, attr, fmt.Sprintf("%-*s", labelWidth, label))
	// Keep the shortcut on a dark surface so its cyan brackets and gold
	// letter retain their contrast when the rest of the row turns amber.
	c.viewportText(col+1, row, 1, 11, "[")
	c.viewportText(col+2, row, 1, 14, string(item.Key))
	c.viewportText(col+3, row, 1, 11, "]")
}
