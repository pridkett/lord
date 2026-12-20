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
	// EquipmentCount is the last item number in both shop lists.
	EquipmentCount = 15
	catalogLeft    = 2
	catalogTop     = 4
)

type equipmentShop struct {
	title, item, bonus, requirement string
	equipped                        func(*Player) (int64, string)
	ability                         func(*Player) int64
	stock                           func(*Game, int64) WeaponArmour
	required                        func(*Game, int64) int64
	// floor is the lowest ability selling the equipped item can leave.
	floor int64
}

var weaponShop = equipmentShop{
	title: "King Arthur's Weapons", item: "weapon", bonus: "attack", requirement: "strength",
	equipped: func(p *Player) (int64, string) { return p.WeaponNum, p.Weapon },
	ability:  func(p *Player) int64 { return p.Str },
	stock:    (*Game).getWeapon, required: (*Game).kingArthursStrNeeded,
	floor: 5,
}

var armourShop = equipmentShop{
	title: "Abdul's Armour", item: "armour", bonus: "defense", requirement: "defense",
	equipped: func(p *Player) (int64, string) { return p.ArmNum, p.Arm },
	ability:  func(p *Player) int64 { return p.Def },
	stock:    (*Game).getArmour, required: (*Game).abdulsArmourDefNeeded,
}

// The counter sells to empty hands only, so what matters when choosing is the
// ability left once the equipped item is sold.
func (shop equipmentShop) abilityAfterSale(g *Game) int64 {
	have := shop.ability(g.player)
	if n, _ := shop.equipped(g.player); n > 0 {
		return max(shop.floor, have-shop.stock(g, n).Num)
	}
	return have
}

// usable reports whether the player could use item n after selling the
// equipped one. The equipped item itself is already in use.
func (shop equipmentShop) usable(g *Game, n int64) bool {
	equipped, _ := shop.equipped(g.player)
	return n == equipped || shop.abilityAfterSale(g) >= shop.required(g, n)
}

func (shop equipmentShop) anyUnusable(g *Game) bool {
	for n := int64(1); n <= EquipmentCount; n++ {
		if !shop.usable(g, n) {
			return true
		}
	}
	return false
}

// standing is the ability now and, with an item equipped, without it.
func (shop equipmentShop) standing(g *Game) string {
	s := capitalize(shop.requirement) + ": " + prettyInt(shop.ability(g.player))
	if n, name := shop.equipped(g.player); n > 0 {
		s += " (" + prettyInt(shop.abilityAfterSale(g)) + " without " + dispStr(name) + ")"
	}
	return s
}

// shortfall explains why the player couldn't use item n.
func (shop equipmentShop) shortfall(g *Game, n int64) string {
	s := "Needs " + prettyInt(shop.required(g, n)) + " " + shop.requirement
	have := prettyInt(shop.abilityAfterSale(g))
	if num, name := shop.equipped(g.player); num > 0 {
		return s + "; you'd have " + have + " after selling your " + dispStr(name)
	}
	return s + "; you have " + have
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
		g.sess.ConsolePrompt(shop.item + "_shop")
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
		if cols < 22 || rows < 9 {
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
		capacity := min(EquipmentCount, max(1, (rows-catalogTop-4)/stride))
		first = min(selected, EquipmentCount-capacity+1, max(first, selected-capacity+1))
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
				selected = min(EquipmentCount, max(1, selected+wheel))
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
				selected = EquipmentCount
			}
			selected = min(EquipmentCount, max(1, selected))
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
		if n, err := strconv.Atoi(number); err == nil && n > 0 && n <= EquipmentCount {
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
	header := "Purse: " + prettyInt(g.player.Gold) + " gold   " + shop.standing(g)
	if equippedNum == 0 {
		header += "   Equipped: " + dispStr(equipped)
	}
	line(1, 7, header)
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
		unusable := !shop.usable(g, int64(n))
		if unusable {
			attr, priceAttr = 12, 12
		}
		if n == selected {
			attr, cursor = pick(unusable, 0x4f, 0x6f), ">"
			priceAttr = attr
		}
		row := catalogTop + (n-first)*stride
		// Keep prices aligned and legible even when names must be clipped.
		line(row, attr, fmt.Sprintf("%s%2d %s ", cursor, n, cells.Fit(name, nameWidth)))
		c.viewportText(catalogLeft+width-12, row, 12, priceAttr, fmt.Sprintf("%12s", price))
	}
	n := int64(selected)
	w := shop.stock(g, n)
	detail, detailAttr := fmt.Sprintf("%+d %s", w.Num, shop.bonus), 14
	if need := shop.required(g, n); need > 0 && shop.usable(g, n) {
		detail += "  |  " + prettyInt(need) + " " + shop.requirement + " required"
	}
	status, reason := "", ""
	switch {
	case equippedNum == n:
		status = "Equipped"
	case !shop.usable(g, n):
		status, reason, detailAttr = "You couldn't use it", shop.shortfall(g, n), 12
	case equippedNum > 0:
		status = "Sell your " + shop.item + " first"
	case w.Price > g.player.Gold:
		status = prettyInt(w.Price-g.player.Gold) + " gold short"
	}
	if status != "" {
		detail += "  |  " + status
	}
	line(rows-4, detailAttr, detail)
	line(rows-3, detailAttr, reason)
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
	verdict := pick(shop.requirement == "strength", "strong enough", "enough")
	if short := shop.required(g, n) - shop.abilityAfterSale(g); short > 0 {
		verdict = prettyInt(short) + " short"
	}
	s := "Your " + shop.requirement + ": " + prettyInt(shop.ability(g.player))
	if num, name := shop.equipped(g.player); num > 0 {
		s += ", " + prettyInt(shop.abilityAfterSale(g)) + " without " + dispStr(name)
	}
	return s + "  (" + verdict + ")"
}

func capitalize(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

func (g *Game) equipmentQuote(shop equipmentShop, n int64) (details, warning []string) {
	p, item := g.player, shop.stock(g, n)
	quote := fmt.Sprintf("%s  /  %s gold", dispStr(item.Name), prettyInt(item.Price))
	details = []string{
		quote,
		fmt.Sprintf("Bonus: %+d %s   Required: %s %s", item.Num, shop.bonus, prettyInt(shop.required(g, n)), shop.requirement),
		shop.readiness(g, n),
		"Purse: " + prettyInt(p.Gold) + " gold",
	}
	if !shop.usable(g, n) {
		warning = []string{"You couldn't use this " + shop.item + ".", shop.shortfall(g, n)}
	}
	return details, warning
}

func (g *Game) showEquipmentQuote(details, warning []string) {
	g.sln("")
	g.lln("  `%At the counter")
	g.sln("")
	for _, line := range details {
		g.sln("  " + line)
	}
	for _, line := range warning {
		g.lln("  `@" + line)
	}
}

func (g *Game) confirmEquipmentPurchase(shop equipmentShop, n int64) bool {
	details, warning := g.equipmentQuote(shop, n)
	if g.lightbars() {
		return g.menuKey(screen.Menu{
			Title: shop.title, Subtitle: "Confirm purchase", Info: append(details, warning...), Theme: screen.Amber,
			Dialog: true, Default: 1, CancelKeys: "RrQq",
			Items: []screen.Item{{Key: 'Y', Label: "Buy " + shop.item}, {Key: 'N', Label: "Keep my gold"}},
		}, "N") == "Y"
	}
	g.showEquipmentQuote(details, warning)
	return g.yesNoKey("N", "Buy "+shop.item, "Keep my gold") == "Y"
}
