package game

import (
	"fmt"
	"github.com/pridkett/bbs-common/cells"
	"strconv"
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/screen"
	"github.com/pridkett/lord/internal/rip"
)

const (
	equipmentCount = 15
	catalogLeft    = 2
	catalogTop     = 4
)

type equipmentShop struct {
	title, item, bonus, requirement string
	equipped                        func(*Player) (int64, string)
	ability                         func(*Player) int64
	stock                           func(*Game, int64) WeaponArmour
	required                        func(*Game, int64) int64
}

var weaponShop = equipmentShop{
	title: "King Arthur's Weapons", item: "weapon", bonus: "attack", requirement: "strength",
	equipped: func(p *Player) (int64, string) { return p.WeaponNum, p.Weapon },
	ability:  func(p *Player) int64 { return p.Str },
	stock:    (*Game).getWeapon, required: (*Game).kingArthursStrNeeded,
}

var armourShop = equipmentShop{
	title: "Abdul's Armour", item: "armour", bonus: "defense", requirement: "defense",
	equipped: func(p *Player) (int64, string) { return p.ArmNum, p.Arm },
	ability:  func(p *Player) int64 { return p.Def },
	stock:    (*Game).getArmour, required: (*Game).abdulsArmourDefNeeded,
}

func (g *Game) equipmentMenu(shop equipmentShop, buy, sell func()) {
	defer g.sclrscr()
	choices := []rip.Action{
		command("B", "Buy "+shop.item), command("S", "Sell "+shop.item), command("R", "Return to town"),
		command("L", "Price list"), command("Y", "Your stats"),
	}
	items := []screen.Item{
		{Key: 'B', Label: choices[0].Label}, {Key: 'S', Label: choices[1].Label}, {Key: 'R', Label: choices[2].Label},
		{Key: 'L', Label: choices[3].Label}, {Key: 'Y', Label: choices[4].Label}, {Key: 'V', Hidden: true},
	}
	for {
		_, equipped := shop.equipped(g.player)
		var choice string
		if g.illustrated {
			g.sclrscr()
			g.sln("")
			g.lln("  `2Current " + shop.item + ": `%" + equipped)
			choice = strings.ToUpper(g.illustratedKey(choices...))
		} else {
			choice = g.menuKey(screen.Menu{
				Title: shop.title, Theme: screen.Amber, Default: 2, CancelKeys: "Qq",
				Info:  []string{"Equipped: " + dispStr(equipped) + "   Purse: " + prettyInt(g.player.Gold) + " gold"},
				Items: items,
			}, "R")
		}
		switch choice {
		case "B":
			buy()
		case "S":
			sell()
		case "L":
			g.equipmentCatalog(shop, false)
		case "Y", "V":
			g.showStats()
			g.moreNomail()
		case "?":
			if g.illustrated {
				g.chooseSceneAction(choices)
			}
		case "R", "Q", "\r", "\x1b":
			return
		}
	}
}

// equipmentCatalog returns the item to inspect, or zero to leave the counter.
// The numbered entry is retained alongside keyboard and pointer selection.
func (g *Game) equipmentCatalog(shop equipmentShop, buying bool) int64 {
	defer g.openViewport(false)()
	selected, first := 1, 1
	number := ""
	type catalogFrame struct {
		cols, rows, stride, selected, first int
		number                              string
	}
	var drawn catalogFrame
	for {
		cols, rows := g.viewportSize()
		if cols < 22 || rows < 8 {
			drawn = catalogFrame{}
			g.con.Clear()
			g.con.viewportText(0, 0, cols, 14, "Resize or press Esc")
			if key := g.inputEvent().Upper(); key == door.KeyEsc || key == 'Q' || key == 'R' {
				return 0
			}
			continue
		}

		stride := 1
		if s := g.illustration; s != nil {
			// A Kitty mouse report is quantized to terminal cells, while the
			// writing surface uses smaller cells inside the full-screen image.
			height := max(1, g.sess.ScreenProfile().Rows) * s.Text.Window.Cell.Y
			stride = (rip.IllustratedHeight + height - 1) / height
		}
		capacity := min(equipmentCount, max(1, (rows-catalogTop-3)/stride))
		first = min(selected, equipmentCount-capacity+1, max(first, selected-capacity+1))
		end := first + capacity
		width := min(cols-2*catalogLeft, 70)
		frame := catalogFrame{cols, rows, stride, selected, first, number}
		if frame != drawn {
			g.drawEquipmentCatalog(shop, buying, rows, width, stride, selected, first, end, number)
			drawn = frame
		}
		key := g.inputEvent()
		x, y, wheel, click := key.Mouse()
		hx, hy, hover := key.MouseHover()
		if hover {
			x, y = hx, hy
		}
		if click || hover {
			if colsNow, rowsNow := g.viewportSize(); colsNow != cols || rowsNow != rows {
				continue
			}
			col, row := g.viewportCell(x, y)
			switch {
			case wheel != 0:
				selected = min(equipmentCount, max(1, selected+wheel))
				number = ""
			case row >= catalogTop && row < catalogTop+(end-first)*stride && col >= catalogLeft && col < catalogLeft+width:
				selected = first + (row-catalogTop)/stride
				number = ""
				if click && buying {
					return int64(selected)
				}
			case click:
				switch g.catalogButton(x, y, col, row, rows, buying) {
				case 'R':
					return 0
				case door.KeyEnter:
					key = door.KeyEnter
				}
			}
			if key != door.KeyEnter {
				continue
			}
		}
		switch key.Upper() {
		case door.KeyEsc, 'Q', 'R':
			return 0
		case door.KeyEnter:
			if !buying || number == "0" || number == "00" {
				return 0
			}
			if number == "" || number == strconv.Itoa(selected) {
				return int64(selected)
			}
			number = ""
		case door.KeyUp, door.KeyDown, door.KeyPgUp, door.KeyPgDn, door.KeyHome, door.KeyEnd:
			switch key {
			case door.KeyUp:
				selected--
			case door.KeyDown:
				selected++
			case door.KeyPgUp:
				selected -= capacity
			case door.KeyPgDn:
				selected += capacity
			case door.KeyHome:
				selected = 1
			case door.KeyEnd:
				selected = equipmentCount
			}
			selected = min(equipmentCount, max(1, selected))
			number = ""
		case door.KeyBackspace:
			if len(number) > 0 {
				number = number[:len(number)-1]
			}
		default:
			if buying && key >= '0' && key <= '9' && len(number) < 2 {
				number += string(rune(key))
			}
		}
		if n, err := strconv.Atoi(number); err == nil && n > 0 && n <= equipmentCount {
			selected = n
			number = strconv.Itoa(n)
		}
	}
}

func (g *Game) catalogButton(x, y, col, row, rows int, buying bool) door.Key {
	if s := g.illustration; s != nil {
		if i := s.ButtonAt(g.scenePoint(x, y), false); i >= 0 {
			return door.Key(s.Choices[i].Keys[0])
		}
	} else if row == rows-1 {
		if col >= catalogLeft && col < catalogLeft+8 {
			return 'R'
		}
		if buying && col >= catalogLeft+9 && col < catalogLeft+24 {
			return door.KeyEnter
		}
	}
	return 0
}

func (g *Game) drawEquipmentCatalog(shop equipmentShop, buying bool, rows, width, stride, selected, first, end int, number string) {
	c := g.con
	c.Attr = 7
	c.Clear()
	line := func(row, attr int, value string) {
		c.viewportText(catalogLeft, row, width, attr, value)
	}
	equippedNum, equipped := shop.equipped(g.player)
	line(0, 14, strings.ToUpper(shop.title)+pick(buying, "  /  BUY", "  /  PRICE LIST"))
	line(1, 7, "Purse: "+prettyInt(g.player.Gold)+" gold   "+capitalize(shop.requirement)+": "+
		prettyInt(shop.ability(g.player))+"   Equipped: "+dispStr(equipped))
	nameWidth := max(1, width-17)
	line(3, 11, fmt.Sprintf("   %-*s %12s", nameWidth, strings.ToUpper(shop.item[:1])+shop.item[1:], "Gold"))
	for n := first; n < end; n++ {
		w := shop.stock(g, int64(n))
		name := dispStr(w.Name)
		price := prettyInt(w.Price)
		attr, priceAttr := 7, 7
		cursor := " "
		if w.Price <= g.player.Gold {
			priceAttr = 14
		}
		if n == selected {
			attr, priceAttr, cursor = 0x6f, 0x6f, ">"
		}
		row := catalogTop + (n-first)*stride
		// Keep prices aligned and legible even when names must be clipped.
		line(row, attr, fmt.Sprintf("%s%2d %s ", cursor, n, cells.Fit(name, nameWidth)))
		c.viewportText(catalogLeft+width-12, row, 12, priceAttr, fmt.Sprintf("%12s", price))
	}
	w := shop.stock(g, int64(selected))
	detail := fmt.Sprintf("%+d %s", w.Num, shop.bonus)
	if need := shop.required(g, int64(selected)); need > 0 {
		detail += "  |  " + prettyInt(need) + " " + shop.requirement + " required"
	}
	status := ""
	switch {
	case equippedNum == int64(selected):
		status = "Equipped"
	case equippedNum > 0:
		status = "Sell your " + shop.item + " first"
	case shop.ability(g.player) < shop.required(g, int64(selected)):
		status = prettyInt(shop.required(g, int64(selected))-shop.ability(g.player)) + " " + shop.requirement + " short"
	case w.Price > g.player.Gold:
		status = prettyInt(w.Price-g.player.Gold) + " gold short"
	}
	if status != "" {
		detail += "  |  " + status
	}
	line(rows-3, 14, detail)
	hint := "Arrows / PgUp / PgDn"
	if buying {
		hint += "   Type item number"
		if number != "" {
			hint += ": " + number
		}
	}
	line(rows-2, 7, hint)
	if s := g.illustration; s != nil {
		s.Hover = -1
		s.Choices = []rip.Action{command("R", "Back")}
		if buying {
			s.Choices = append(s.Choices, command("\r", "Inspect"))
		}
	} else {
		line(rows-1, 14, pick(buying, "[R Back] [Enter Inspect]", "[R Back]"))
	}
	c.Flush()
}

// readiness tells the player, before they pay, whether they can use item n.
func (shop equipmentShop) readiness(g *Game, n int64) string {
	have, need := shop.ability(g.player), shop.required(g, n)
	verdict := "strong enough"
	if shop.requirement != "strength" {
		verdict = "enough"
	}
	if have < need {
		verdict = prettyInt(need-have) + " short"
	}
	return fmt.Sprintf("Your %s: %s  (%s)", shop.requirement, prettyInt(have), verdict)
}

func capitalize(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

func (g *Game) confirmEquipmentPurchase(shop equipmentShop, n int64) bool {
	p, item := g.player, shop.stock(g, n)
	quote := fmt.Sprintf("%s  /  %s gold", dispStr(item.Name), prettyInt(item.Price))
	details := []string{
		quote,
		fmt.Sprintf("Bonus: %+d %s   Required: %s %s", item.Num, shop.bonus, prettyInt(shop.required(g, n)), shop.requirement),
		shop.readiness(g, n),
		"Purse: " + prettyInt(p.Gold) + " gold",
	}
	if g.lightbars() {
		return g.menuKey(screen.Menu{
			Title: shop.title, Subtitle: "Confirm purchase", Info: details, Theme: screen.Amber,
			Dialog: true, Default: 1, CancelKeys: "RrQq",
			Items: []screen.Item{{Key: 'Y', Label: "Buy " + shop.item}, {Key: 'N', Label: "Keep my gold"}},
		}, "N") == "Y"
	}
	g.sln("")
	g.lln("  `%At the counter")
	g.sln("")
	for _, line := range details {
		g.sln("  " + line)
	}
	return g.yesNoKey("N", "Buy "+shop.item, "Keep my gold") == "Y"
}
