package game

import (
	"fmt"
	"strings"

	"github.com/pridkett/lord/internal/rip"
)

// The town's weapon and armour shops and raise_class() (lord.js lines
// 10016-10791).

// kingArthurs is king_arthurs(): the weapons shop.
func (g *Game) kingArthurs() {
	defer g.location(weaponsmith)()
	if g.fixedRoomMenu() {
		g.equipmentMenu(weaponShop, g.kingArthursBuyWeapon, g.kingArthursSellWeapon)
		return
	}
	over := false
	var ch string
	p := g.player

	choices := []rip.Action{command("B", "Buy weapon"), command("S", "Sell weapon"), command("R", "Return"), command("L", "Price list"), command("Y", "Your stats")}

	menu := func() {
		if !p.Expert {
			if g.rip {
				g.lrdrip("BUYWEP")
			} else {
				g.lrdfile("ARTHUR")
			}
		}
	}

	listed := false // the price list already ends with a spaced line
	prompt := func() {
		if !g.rip {
			if !listed {
				g.sln("")
			}
			listed = false
			g.lln("  `2Current weapon: `0" + p.Weapon)
			g.lln("  `5King Arthur's Weapons `8(B,S,Y,R)  (? for menu)")
		}
	}

	if g.rip {
		g.lrdrip("ARTHUR")
	}
	g.sclrscr()
	menu()

	for {
		prompt()
		g.commandPrompt()
		g.sess.ConsolePrompt("weapon_shop")
		ch = strings.ToUpper(g.illustratedKey(choices...))
		if !g.rip {
			g.sln(ch)
		}
		switch ch {
		case "L":
			if g.rip {
				g.lrdrip("ARTHUR3")
			} else {
				g.sclrscr()
				g.lrdfile("BUYWEP")
			}
			g.kingArthursDisplayWeapons()
			g.sln("")
			g.streamStanding(weaponShop, true)
			listed = true
		case "Y":
			g.showStats()
			menu()
		case "S":
			if g.rip {
				g.lrdrip("ARTHUR3")
			}
			g.kingArthursSellWeapon()
			if g.rip {
				g.lrdrip("BUYWEP")
			}
		case "B":
			if g.rip {
				g.lrdrip("ARTHUR3")
			}
			g.kingArthursBuyWeapon()
			if g.rip {
				g.lrdrip("BUYWEP")
			}
		case "R", "Q", "\r":
			over = true
		// DIFF (lord.js): ' ' would cycle, but not call prompt()...
		case "?":
			if p.Expert {
				// lord.js shows ARTHUR whether or not rip is set.
				g.lrdfile("ARTHUR")
			}
			menu()
		}
		if over {
			break
		}
	}
}

// kingArthursDisplayWeapons is king_arthurs' display_weapons().
func (g *Game) kingArthursDisplayWeapons() { g.displayStock(weaponShop) }

// displayStock streams the price list with unusable items in red.
func (g *Game) displayStock(shop equipmentShop) {
	// This screen places text at fixed rows across the full terminal.
	if g.kitty != nil && g.con.scene != nil {
		g.closeKitty()
	}
	mc := g.morechk
	g.morechk = false
	stock := stockView{Shop: shop.item, Requirement: shop.requirement, Available: shop.abilityAfterSale(g)}
	for i := int64(1); i <= EquipmentCount; i++ {
		item := shop.stock(g, i)
		need := shop.required(g, i)
		l := fmt.Sprintf("%s  %s %d", item.Name, shop.requirement, need)
		pr := prettyInt(item.Price)
		n := fmt.Sprintf("%2d", i)
		for dispLen(l)+len(pr) < 42 {
			l += "."
		}
		g.con.GotoXY(17, int(i)+3)
		red := !shop.usable(g, i)
		if g.PlainConsole {
			stock.Items = append(stock.Items, stockRow{Item: i, Name: dispStr(item.Name), Price: item.Price, Required: need, Red: red})
		}
		if red {
			g.lln("`@" + n + ". " + dispStr(l) + pr)
		} else {
			g.lln("`2" + n + ". " + l + "`0" + pr)
		}
	}
	g.morechk = mc
	g.consoleView(stock)
}

// streamStanding shows the ability the player would shop with, and what the
// red items mean while any are on screen.
func (g *Game) streamStanding(shop equipmentShop, listed bool) {
	text := "  `2" + shop.standing(g)
	if listed && shop.anyUnusable(g) {
		text += "  `@Red: you couldn't use it"
	}
	g.lln(text)
}

// streamUnusable warns at the classic purchase prompt.
func (g *Game) streamUnusable(shop equipmentShop, n int64) {
	if !shop.usable(g, n) {
		text := "  `@You couldn't use this " + shop.item
		if num, name := shop.equipped(g.player); num > 0 {
			text += " after selling your " + dispStr(name)
		}
		g.lln(text + ".")
	}
}

// A sale is final. Show the exact ability the shop will check before
// asking for confirmation, even when the player skipped the price list.
func (g *Game) saleWarning(shop equipmentShop) {
	g.sln("  " + shop.standing(g))
	var blocked []string
	available := shop.abilityAfterSale(g)
	for i := int64(1); i <= EquipmentCount; i++ {
		if shop.required(g, i) > available {
			blocked = append(blocked, itoa(i))
		}
	}
	if len(blocked) > 0 {
		g.sln("  Unusable at your base " + shop.requirement + ": #" + strings.Join(blocked, ", #"))
		g.sln("  Decline and use L at the shop to check requirements.")
	}
}

// Refuse an impossible purchase before asking the player to confirm.
func (g *Game) canOffer(shop equipmentShop, n int64) bool {
	item := shop.stock(g, n)
	equipped, name := shop.equipped(g.player)
	offer := offerView{Shop: shop.item, Name: dispStr(item.Name), Price: item.Price, Requirement: shop.requirement,
		Required: shop.required(g, n), Available: shop.abilityAfterSale(g), MustSellFirst: equipped > 0, Affordable: g.player.Gold >= item.Price}
	g.consoleView(offer)
	if !offer.MustSellFirst && offer.Affordable {
		return true
	}
	if g.illustratedLayout() {
		g.showEquipmentQuote(g.equipmentQuote(shop, n))
	}
	if offer.MustSellFirst {
		g.sln("  Sell your " + dispStr(name) + " before buying this " + shop.item + ".")
	}
	if !offer.Affordable {
		g.sln("  You need " + prettyInt(item.Price) + " gold for " + offer.Name + ". You carry " + prettyInt(g.player.Gold) + ".")
	}
	g.moreNomail()
	return false
}

// kingArthursSellWeapon is king_arthurs' sell_weapon().
func (g *Game) kingArthursSellWeapon() {
	p := g.player
	var price int64

	if g.illustratedLayout() {
		g.sclrscr()
	} else {
		g.lln("`c  `%King Arthurs Weapons")
		g.foreground(2)
		if g.rip {
			g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-")
		} else {
			g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
		}
	}
	g.sln("")
	if p.WeaponNum == 0 {
		g.lln("  `2\"`0What the...?!!`2\" the stout man shouts. `2\"`0You don't have")
		g.lln("  a weapon to sell!`2\"")
		g.sln("")
		g.sln("")
		g.more()
		return
	}
	oldw := g.getWeapon(p.WeaponNum)
	mult := p.Level * p.Cha * p.Level
	if mult > 0 && mult < 65530 {
		price = int64(float64(oldw.Price)/2 + float64(g.random(mult)))
	} else {
		price = int64(float64(oldw.Price)/2 + float64(g.random(65535)))
	}
	if float64(price) > float64(oldw.Price)-(float64(price)/3) {
		price = oldw.Price - oldw.Price/3
	}
	g.lln("  `2\"`0Hmmm I will buy your `%" + p.Weapon + "`0 for `%" + prettyInt(price) + "`0, Agreed?`2\"")
	g.sln("")
	g.saleWarning(weaponShop)
	if !g.illustratedLayout() {
		g.lw("   Sell it?  [`0N`2] : `%")
	}
	ich := g.yesNoKey("N", "Sell weapon", "Keep weapon")
	if !g.rip && !g.illustratedLayout() {
		g.sln(ich)
	}
	if ich != "Y" {
		g.sln("")
		g.lln("  `2\"`0You don't want to sell?!  Fine!  I don't want your stinken' weapon!`2\"")
		g.sln("")
		g.moreNomail()
		return
	}
	g.sln("")
	g.lln("  `2\"`0Great!`2\" The fat man takes your weapon, and gives you the")
	g.sln("  money.")
	strength := weaponShop.abilityAfterSale(g)
	p.WeaponNum = 0
	neww := g.getWeapon(p.WeaponNum)
	p.Weapon = neww.Name
	p.Gold += price
	if p.Gold > 2000000000 {
		p.Gold = 2000000000
		g.lln("Wow, you have a lot of money!")
	}
	p.Str = strength
	g.moreNomail()
}

// kingArthursStrNeeded is king_arthurs' str_needed().
func (g *Game) kingArthursStrNeeded(weap int64) int64 {
	ret := int64(10)

	if !g.Settings.ShopLimit {
		return 0
	}
	if weap < 3 {
		return 0
	}
	for i := int64(1); i < weap-1 && i < int64(len(trainerStats)); i++ {
		t := g.getTrainer(i)
		ret += t.StrGained
	}
	return ret
}

// kingArthursBuyWeapon is king_arthurs' buy_weapon().
func (g *Game) kingArthursBuyWeapon() {
	p := g.player

	var n int64
	modern := g.fixedRoomMenu()
	g.sclrscr()
	if modern {
		n = g.equipmentCatalog(weaponShop, true)
	} else {
		if !p.Expert {
			if !g.rip {
				g.lrdfile("BUYWEP")
			}
			g.kingArthursDisplayWeapons()
		}
		g.sln("")
		g.streamStanding(weaponShop, g.rip || !p.Expert)
		g.lln("  `2(`0Gold: `%" + prettyInt(p.Gold) + "`2)  (`00 to exit`2)")
		g.lw("  `0Number Of Weapon `2: `%")
		n, _ = jsParseInt(g.consoleGetstr(GetStrOpts{Prompt: "weapon_number", Len: 2, Integer: true}))
	}
	if n > 0 && n <= EquipmentCount {
		neww := g.getWeapon(n)
		need := g.kingArthursStrNeeded(n)
		g.sclrscr()
		if !g.canOffer(weaponShop, n) {
			return
		}
		ich := "N"
		if modern {
			if g.confirmEquipmentPurchase(weaponShop, n) {
				ich = "Y"
			}
		} else {
			if !g.illustratedLayout() {
				g.sln("")
				g.sln("")
				g.foreground(15)
				g.sln("  King Arthurs Weapons")
				g.foreground(2)
				if g.rip {
					g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-")
				} else {
					g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
				}
			}
			g.sln("")
			g.lln("  `2\"`0Hmmm I will sell you my FAVORITE `%" + neww.Name + "`0 for `%" + prettyInt(neww.Price) + " `0gold!`2\"")
			g.sln("")
			g.sln("")
			g.lln("  `2Note: It takes `%" + prettyInt(need) + " `2strength points to wield this weapon.")
			available := weaponShop.abilityAfterSale(g)
			g.lln("  `2You currently have `%" + prettyInt(available) + " `2strength points.")
			g.streamUnusable(weaponShop, n)
			g.sln("")
			if !g.illustratedLayout() {
				g.lw("  `2Buy it?  [`0N`2] : `%")
			}
			ich = g.yesNoKey("N", "Buy weapon", "Cancel")
			if !g.rip && !g.illustratedLayout() {
				g.sln(ich)
			}
		}
		if ich == "N" {
			g.sln("")
			g.lln("  `2\"`0Fine..You will come back...`2\" the man grunts.")
			g.sln("")
			g.moreNomail()
			return
		}
		if p.Str < need {
			g.sln("")
			g.lln("  `2\"`0You silly fool! You aren't strong enough to carry")
			g.lln("  that weapon!`2\"")
			g.sln("")
			g.moreNomail()
			return
		}
		g.sln("")
		g.lln("  `2\"`0Great!`2\" The fat man takes your money, and gives you the")
		g.sln("  weapon.")
		p.WeaponNum = n
		p.Weapon = neww.Name
		p.Gold -= neww.Price
		p.Str += neww.Num
		if p.Str > 32000 {
			p.Str = 32000
		}
		g.playCue(purchaseCue)
		g.sln("")
		g.moreNomail()
	}
}

// abdulsArmour is abduls_armour(): the armour shop.
func (g *Game) abdulsArmour() {
	defer g.location(armourer)()
	if g.fixedRoomMenu() {
		g.equipmentMenu(armourShop, g.abdulsArmourBuyArmour, g.abdulsArmourSellArmour)
		return
	}
	over := false
	var ch string
	p := g.player

	menu := func() {
		g.sclrscr()
		if g.rip {
			g.lrdrip("BUYARM")
		} else {
			if !p.Expert {
				g.lrdfile("ABDUL")
			}
		}
	}

	if g.rip {
		g.lrdrip("ABDUL")
	}
	menu()

	listed := false // the price list already ends with a spaced line
	for {
		if !g.rip {
			if !listed {
				g.sln("")
			}
			listed = false
			g.lln("  `2Current armour: `0" + p.Arm)
			g.lln("  `5Abduls Armour `8(B,S,Y,R)  (? for menu)")
		}
		g.commandPrompt()
		g.sess.ConsolePrompt("armour_shop")
		ch = strings.ToUpper(g.illustratedKey(command("B", "Buy armour"), command("S", "Sell armour"), command("R", "Return"), command("L", "Price list"), command("Y", "Your stats")))
		if !g.rip {
			g.sln(ch)
		}
		switch ch {
		case "L":
			g.sclrscr()
			if g.rip {
				g.lrdrip("BUYARM")
			} else {
				g.lrdfile("BUYARM")
			}
			g.abdulsArmourDisplayArmour()
			g.sln("")
			g.streamStanding(armourShop, true)
			listed = true
		case "V", "Y":
			g.showStats()
			if g.rip {
				menu()
			}
		case "S":
			if g.rip {
				g.lrdrip("ABDUL3")
			}
			g.abdulsArmourSellArmour()
			if g.rip {
				menu()
			}
		case "B":
			if g.rip {
				g.lrdrip("ABDUL3")
			}
			g.abdulsArmourBuyArmour()
			if g.rip {
				menu()
			}
		case "R", "Q", "\r":
			over = true
		case "?":
			if p.Expert {
				if g.rip {
					g.lrdrip("ABDUL")
				} else {
					g.lrdfile("ABDUL")
				}
			}
			menu()
		}
		if over {
			break
		}
	}
}

// abdulsArmourDisplayArmour is abduls_armour's display_armour().
func (g *Game) abdulsArmourDisplayArmour() { g.displayStock(armourShop) }

// abdulsArmourDefNeeded is abduls_armour's def_needed().
func (g *Game) abdulsArmourDefNeeded(arm int64) int64 {
	ret := int64(0)

	if !g.Settings.ShopLimit {
		return 0
	}
	if arm < 3 {
		return 0
	}
	for i := int64(1); i < arm-1 && i < int64(len(trainerStats)); i++ {
		t := g.getTrainer(i)
		ret += t.Def
	}
	return ret
}

// abdulsArmourBuyArmour is abduls_armour's buy_armour().
func (g *Game) abdulsArmourBuyArmour() {
	p := g.player

	var n int64
	modern := g.fixedRoomMenu()
	if modern {
		n = g.equipmentCatalog(armourShop, true)
	} else {
		if !p.Expert {
			if !g.rip {
				g.sclrscr()
				g.lrdfile("BUYARM")
			}
			g.background(0)
			g.abdulsArmourDisplayArmour()
		}
		g.sln("")
		g.streamStanding(armourShop, g.rip || !p.Expert)
		g.lln("`2  (`0Gold: `%" + prettyInt(p.Gold) + "`2)  (`00 to Exit`2) ")
		g.lw("  `0Number Of Armour `2: `%")
		n, _ = jsParseInt(g.consoleGetstr(GetStrOpts{Prompt: "armour_number", Len: 2, Integer: true}))
	}
	if n > 0 && n <= EquipmentCount {
		newa := g.getArmour(n)
		need := g.abdulsArmourDefNeeded(n)
		g.sclrscr()
		if !g.canOffer(armourShop, n) {
			return
		}
		ich := "N"
		if modern {
			if g.confirmEquipmentPurchase(armourShop, n) {
				ich = "Y"
			}
		} else {
			g.sln("")
			g.sln("")
			g.foreground(15)
			g.sln("  Abduls Armour Shop")
			g.foreground(2)
			if g.rip {
				g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-")
			} else {
				g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
			}
			g.sln("")
			g.lln("  \"`0Hmmm I will sell you a nice `%" + newa.Name + "`0 for `%" + prettyInt(newa.Price) + "`0.")
			g.lln("   Agreed, friend?`2\"")
			g.sln("")
			g.sln("")
			g.foreground(2)
			g.lln("  Note: It takes `%" + prettyInt(need) + "`2 defense points to wear this armor.")
			available := armourShop.abilityAfterSale(g)
			g.lln("  `2You currently have `%" + prettyInt(available) + " `2defense points.")
			g.streamUnusable(armourShop, n)
			g.sln("")
			if !g.illustratedLayout() {
				g.lw("   `2Buy it?  [`0N`2] : `%")
			}
			ich = g.yesNoKey("N", "Buy armour", "Cancel")
			if !g.rip && !g.illustratedLayout() {
				g.sln(ich)
			}
		}
		g.sln("")
		switch {
		case ich == "N":
			g.lln("`2  \"`0Ok!  No rush!`2\" the girl smiles.")
		case p.Def < need:
			g.lln("  `2\"`0I'm sorry, but you are not strong enough to wear")
			g.lln("  that armor.`2\"")
		default:
			g.lln("  `2\"`0Wonderful!`2\" The girl takes your money, and helps you")
			g.sln("  into your new armour.")
			p.Arm = newa.Name
			p.ArmNum = n
			p.Gold -= newa.Price
			p.Def += newa.Num
			// DIFF (lord.js): Used to compare to 3200 and set to 32000!
			if p.Def > 32000 {
				p.Def = 32000
			}
			g.playCue(purchaseCue)
		}
		g.sln("")
		g.moreNomail()
	}
}

// abdulsArmourSellArmour is abduls_armour's sell_armour().
func (g *Game) abdulsArmourSellArmour() {
	p := g.player
	var price int64

	g.sclrscr()
	if !g.illustratedLayout() {
		g.foreground(15)
		g.sln("  Abduls Armour Shop")
		g.foreground(2)
		if g.rip {
			g.sln("-=-=-=-=-=-=-=-=-=-=-=-")
		} else {
			g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
		}
	}
	g.sln("")
	if p.ArmNum == 0 {
		g.lln("  `2\"`0You silly kidder!!`2\" Paula laughs, \"`0You don't have")
		g.lln("  any armour to sell!`2\"  ")
		g.sln("")
		g.sln("")
		g.more()
		return
	}
	olda := g.getArmour(p.ArmNum)
	mult := p.Level * p.Cha * p.Level
	if mult >= 0 && mult <= 65530 {
		price = int64(float64(olda.Price)/2 + float64(g.random(mult)))
	} else {
		price = int64(float64(olda.Price)/2 + float64(g.random(65530)))
	}
	if float64(price) > float64(olda.Price)-(float64(price)/3) {
		price = olda.Price - olda.Price/3
	}
	g.lln("  `2\"`0Hmmm I will buy your `%" + p.Arm + " `0for `%" + prettyInt(price) + "`0 gold.")
	g.lln("  Agreed, friend?`2\"")
	g.sln("")
	g.saleWarning(armourShop)
	if !g.illustratedLayout() {
		g.lw("  `2Sell it?  [`0N`2] : `%")
	}
	ich := g.yesNoKey("N", "Sell armour", "Keep armour")
	if !g.rip && !g.illustratedLayout() {
		g.sln(ich)
	}
	if ich == "N" {
		g.sln("")
		g.lln("  `2\"`0Thats ok.  Your armour probably has sentimental value to you.`2\"")
		if g.rip {
			g.getkey()
		}
		if g.rip {
			g.lrdrip("BUYARM")
		}
		return
	}
	g.sln("")
	g.lln("  `2\"`0Good doing business with you!`2\" The girl takes your armour")
	g.sln("  and gives you the money.")
	defense := armourShop.abilityAfterSale(g)
	p.Arm = "Nothing!"
	p.ArmNum = 0
	p.Gold += price
	if p.Gold > 2000000000 {
		p.Gold = 2000000000
		g.sln("Wow, you have a lot of money!")
	}
	p.Def = defense
	g.moreNomail()
}

// raiseClass is raise_class(): a lesson in the player's class skill.
func (g *Game) raiseClass() {
	p := g.player

	g.sln("")

	if p.SkillW > 39 && p.SkillM > 39 && p.SkillT > 39 {
		g.lln("  `%** `0YOU HAVE ALREADY MASTERED ALL SKILLS `%**")
		return
	}
	switch p.Clss {
	case 1:
		if p.SkillW > 39 {
			g.lln("  `%** `0YOU HAVE ALREADY MASTERED THIS CLASS `%**")
			g.sln("")
			return
		}
	case 2:
		if p.SkillM > 39 {
			g.lln("  `%** `0YOU HAVE ALREADY MASTERED THIS CLASS `%**")
			g.sln("")
			return
		}
	case 3:
		if p.SkillT > 39 {
			g.lln("  `%** `0YOU HAVE ALREADY MASTERED THIS CLASS `%**")
			g.sln("")
			return
		}
	}

	g.lln("  `%** `0YOUR CLASS SKILL IS RAISED BY ONE! `%**")
	g.sln("")
	switch p.Clss {
	case 1:
		p.SkillW++
		if g.Settings.OldSkillPoints {
			switch p.SkillW % 5 {
			case 0:
				g.lln("  `2You now have `0" + prettyInt(p.SkillW/4) + "`2 " + pick(p.SkillW/4 == 1, "use", "uses") + " of Death Knight Skills a day.")
				p.LevelW++
				g.sln("")
				if p.SkillW == 40 {
					g.sln("  You have mastered The Death Knight Skills Completely.  You may choose to")
					g.sln("  learn a NEW skill now.")
					g.sln("")
					p.Clss = g.chooseProfession(false)
				} else {
					g.sln("  (five more lessons needed for next raise in uses per day)")
				}
			case 4:
				g.sln("  You need one more lesson to also raise your Death Knight Uses Per Day.")
			case 3:
				g.sln("  You need two more lesson to also raise your Death Knight Uses Per Day.")
			case 2:
				g.sln("  You need three more lessons to also raise your Death Knight Uses Per Day.")
			case 1:
				g.sln("  You need four more lessons to also raise your Death Knight Uses Per Day.")
			}
		} else {
			switch p.SkillW % 4 {
			case 0:
				g.lln("  `2You now have `0" + prettyInt(p.SkillW/4) + "`2 " + pick(p.SkillW/4 == 1, "use", "uses") + " of Death Knight Skills a day.")
				p.LevelW++
				g.sln("")
				if p.SkillW == 40 {
					g.sln("  You have mastered The Death Knight Skills Completely.  You may choose to")
					g.sln("  learn a NEW skill now.")
					g.sln("")
					p.Clss = g.chooseProfession(false)
				} else {
					g.sln("  (four more lessons needed for next raise in uses per day)")
				}
			case 3:
				g.sln("  You need one more lesson to also raise your Death Knight Uses Per Day.")
			case 2:
				g.sln("  You need two more lessons to also raise your Death Knight Uses Per Day.")
			case 1:
				g.sln("  You need three more lessons to also raise your Death Knight Uses Per Day.")
			}
		}
	case 2:
		p.SkillM++
		g.sln("")
		g.lln("  `2You now have `0" + prettyInt(p.SkillM) + "`2 Mystical Skill points a day.")
		p.LevelM++
		switch p.SkillM % 4 {
		case 0:
			g.sln("")
			g.more()
			g.lln("`c  `%                    **  MYSTICAL INSTRUCTION **")
			g.sln("")
			g.foreground(2)
			g.sln("  An old man with a long white beard suddenly appears next to you.")
			g.sln("")
			g.lln("  `0\"You're ready for your next lesson " + pick(p.Sex == "F", "my girl!", "boy!"))
			g.sln("")
			g.more()
			if p.SkillM == 4 {
				g.lln("  `0\"You ever been chased by a monster that just wouldn't quit?  I have,")
				g.sln("   Muh wife!  Heehee! In a case like that there is only one thing to do!")
				g.sln("   Disappear!\"")
			}
			if p.SkillM == 8 {
				g.lln("  `0\"Ok, you're still new at this, but I think you're ready for a little")
				g.sln("   trick I call The Heat Wave.  This little 'beaut will blow a wind that")
				g.sln("   not only warms your enemy, it cooks him.\"")
			}
			if p.SkillM == 12 {
				g.lln("  `0\"Ok, pardner, lemmie give it to ya straight.  Sometimes yer enemy is")
				g.sln("   stronger then ya.  Ya need an advantage.  For instance, having a")
				g.sln("   protective Light Shield wrapped around ya.  Half damage!\"")
			}
			if p.SkillM == 16 {
				g.lln("  `0\"Ok, sometimes ya lose your temper, and you want to vent your anger")
				g.lln("   in a contructive way?  Am I right?  Causing someone's bones to shatter")
				g.lln("   is a great way to relieve stress.\"")
			}
			if p.SkillM == 20 {
				g.lln("  `0\"This is also your LAST lesson!\" `2the old man's face turns sober.  `0\"You")
				g.sln("   have finally shown enough control to master the most complicated thing.")
				g.sln("   Your body.  Healing yourself with your mind is an awesome power.\"")
			}
			g.sln("")
			g.lln("  `2The old man vanishes as quickly as he appeared.")
			if p.SkillM == 40 {
				g.sln("")
				g.sln("  You have mastered the Mystical skills Completely.  You may choose to")
				g.sln("  learn a NEW skill now.")
				g.sln("")
				p.Clss = g.chooseProfession(false)
			}
			g.sln("  (four more lessons needed to learn a new Mystical Skill)")
		case 3:
			g.sln("  You need only one more lesson to learn a new Mystical Skill.")
		case 2:
			g.sln("  You need two more lessons to learn a new Mystical Skill.")
		case 1:
			g.sln("  You need three more lessons to learn a new Mystical Skill.")
		}
	case 3:
		p.SkillT++
		if g.Settings.OldSkillPoints {
			switch p.SkillT % 5 {
			case 0:
				g.lln("  `2You now have `0" + prettyInt(p.SkillT/4) + "`2 " + pick(p.SkillT/4 == 1, "use", "uses") + " of The Thieving Skills a day.")
				p.LevelT++
				g.sln("")
				if p.SkillT == 40 {
					g.sln("")
					g.sln("  You have mastered The Thieving Knight Skills Completely.  You may choose to")
					g.sln("  learn a NEW skill now.")
					g.sln("")
					p.Clss = g.chooseProfession(false)
				}
				g.sln("  (five more lessons needed for next raise in uses per day)")
			case 4:
				g.sln("  You need only one more lesson to also raise your Thieving Uses Per Day.")
			case 3:
				g.sln("  You need two more lesson to also raise your Thieving Uses Per Day.")
			case 2:
				g.sln("  You need three more lessons to also raise your Thieving Uses Per Day.")
			case 1:
				g.sln("  You need four more lessons to also raise your Thieving Uses Per Day.")
			}
		} else {
			switch p.SkillT % 4 {
			case 0:
				g.lln("  `2You now have `0" + prettyInt(p.SkillT/4) + "`2 " + pick(p.SkillT/4 == 1, "use", "uses") + " of The Thieving Skills a day.")
				p.LevelT++
				g.sln("")
				if p.SkillT == 40 {
					g.sln("")
					g.sln("  You have mastered The Thieving Knight Skills Completely.  You may choose to")
					g.sln("  learn a NEW skill now.")
					g.sln("")
					p.Clss = g.chooseProfession(false)
				}
				g.sln("  (four more lessons needed for next raise in uses per day)")
			case 3:
				g.sln("  You need only one more lesson to also raise your Thieving Uses Per Day.")
			case 2:
				g.sln("  You need two more lessons to also raise your Thieving Uses Per Day.")
			case 1:
				g.sln("  You need three more lessons to also raise your Thieving Uses Per Day.")
			}
		}
	}
	g.sln("")
}
