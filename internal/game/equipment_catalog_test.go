package game

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/pridkett/lord/internal/assets"
	"github.com/pridkett/lord/internal/rip"
)

// shopper can afford a Long Sword (22 strength) and a Huge Axe (32), and is
// strong enough for them only while holding the Short Sword (+20).
func shopper(g *Game) {
	g.Settings.ShopLimit = true
	g.player = &Player{Level: 3, Name: "Test Warrior", HP: 20, HPMax: 20, Gold: 30000, Cha: 1,
		Str: 35, WeaponNum: 3, Weapon: "Short Sword", Def: 8, ArmNum: 2, Arm: "Heavy Coat"}
}

func TestShopUsesAbilityAfterSale(t *testing.T) {
	g, done := detectSession(t, newFakeTerm(false))
	defer done()
	for _, tc := range []struct {
		name                string
		shop                equipmentShop
		set                 func(*Player)
		item                int64
		after               int64
		usable              bool
		standing, shortfall string
	}{
		{"weapon lost with the sale", weaponShop, func(*Player) {}, 5, 15, false,
			"Strength: 35 (15 without Short Sword)", "Needs 32 strength; you'd have 15 after selling your Short Sword"},
		{"enough after the sale", weaponShop, func(p *Player) { p.Str = 52 }, 5, 32, true,
			"Strength: 52 (32 without Short Sword)", ""},
		{"unusable even if unaffordable", weaponShop, func(p *Player) { p.Gold = 29999 }, 5, 15, false,
			"Strength: 35 (15 without Short Sword)", "Needs 32 strength; you'd have 15 after selling your Short Sword"},
		{"equipped weapon", weaponShop, func(p *Player) { p.Str, p.WeaponNum, p.Weapon = 60, 5, "Huge Axe" }, 5, 20, true,
			"Strength: 60 (20 without Huge Axe)", ""},
		{"sale leaves at least 5 strength", weaponShop, func(p *Player) { p.Str = 21 }, 1, 5, true,
			"Strength: 21 (5 without Short Sword)", ""},
		{"empty hands", weaponShop, func(p *Player) { p.Str, p.WeaponNum, p.Weapon = 10, 0, "Fists" }, 5, 10, false,
			"Strength: 10", "Needs 32 strength; you have 10"},
		{"armour lost with the sale", armourShop, func(*Player) {}, 5, 5, false,
			"Defense: 8 (5 without Heavy Coat)", "Needs 10 defense; you'd have 5 after selling your Heavy Coat"},
		{"sale leaves no negative defense", armourShop, func(p *Player) { p.Def = 1 }, 1, 0, true,
			"Defense: 1 (0 without Heavy Coat)", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shopper(g)
			tc.set(g.player)
			if got := tc.shop.required(g, tc.item); tc.shortfall != "" && !strings.Contains(tc.shortfall, prettyInt(got)) {
				t.Errorf("required = %d", got)
			}
			if got := tc.shop.abilityAfterSale(g); got != tc.after {
				t.Errorf("after sale = %d, want %d", got, tc.after)
			}
			if got := tc.shop.usable(g, tc.item); got != tc.usable {
				t.Errorf("usable = %t", got)
			}
			if got := tc.shop.standing(g); got != tc.standing {
				t.Errorf("standing = %q", got)
			}
			if tc.shortfall != "" {
				if got := tc.shop.shortfall(g, tc.item); got != tc.shortfall {
					t.Errorf("shortfall = %q", got)
				}
			}
		})
	}

	t.Run("no shop limit", func(t *testing.T) {
		shopper(g)
		g.Settings.ShopLimit = false
		if weaponShop.anyUnusable(g) || armourShop.anyUnusable(g) {
			t.Error("items marked unusable in a realm without requirements")
		}
	})
}

// The forecast must match what selling and then buying really does.
func TestShopForecastMatchesSaleAndPurchase(t *testing.T) {
	for _, tc := range []struct {
		name      string
		shop      equipmentShop
		sell, buy func(*Game)
	}{
		{"weapon", weaponShop, (*Game).kingArthursSellWeapon, (*Game).kingArthursBuyWeapon},
		{"armour", armourShop, (*Game).abdulsArmourSellArmour, (*Game).abdulsArmourBuyArmour},
	} {
		for _, item := range []string{"4", "5"} {
			t.Run(tc.name+" "+item, func(t *testing.T) {
				g, _ := illustratedFlow(t, "Y\r"+item+"\rY\r")
				shopper(g)
				g.player.Str = 42 // 22 after the sale: just enough for item 4
				n := int64(item[0] - '0')
				forecast, usable := tc.shop.abilityAfterSale(g), tc.shop.usable(g, n)
				tc.sell(g)
				if got := tc.shop.ability(g.player); got != forecast {
					t.Fatalf("ability after sale = %d, forecast %d", got, forecast)
				}
				g.player.Gold = 1000000
				tc.buy(g)
				if got, _ := tc.shop.equipped(g.player); (got == n) != usable {
					t.Fatalf("bought item %d, forecast usable=%t", got, usable)
				}
			})
		}
	}
}

func TestIllustratedCatalogMarksUnusableItems(t *testing.T) {
	g, frames := illustratedFlow(t, "b5\r\rr")
	shopper(g)
	g.kingArthurs()

	var listed, warned bool
	for _, f := range *frames {
		listed = listed || hasIllustratedRow(f.image, 16, 184, "Purse: 30,000 gold   Strength: 35 (15 without Short Sword)")
		warned = warned || hasIllustratedRow(f.image, 0, 244, "  You couldn't use this weapon.") &&
			hasIllustratedRow(f.image, 0, 254, "  Needs 32 strength; you'd have 15 after selling your Short Sword")
	}
	if !listed || !warned {
		t.Fatalf("header shown=%t, counter warned=%t", listed, warned)
	}
}

func TestClassicListMarksUnusableItems(t *testing.T) {
	out := &bytes.Buffer{}
	g := documentTestGame(t, "", out)
	shopper(g)
	g.kingArthursDisplayWeapons()
	g.streamStanding(weaponShop, true)
	g.con.Flush()
	if !strings.Contains(out.String(), "\x1b[0;1;31;40m 4. Long Sword") ||
		strings.Contains(out.String(), "\x1b[0;32;40m 6. Bone Cruncher") {
		t.Errorf("unusable items should be red regardless of price:\n%q", out)
	}
	if !strings.Contains(out.String(), "Red: you couldn't use it") {
		t.Error("red items are not explained")
	}
}

func TestRIPButtonsMarkUnusableItems(t *testing.T) {
	g, done := detectSession(t, newFakeTerm(false))
	defer done()
	g.buildRipIndex()
	for _, tc := range []struct {
		scene string
		shop  equipmentShop
		gold  int64
		want  []string
	}{
		{"BUYWEP", weaponShop, 30000, []string{"4^M", "5^M", "6^M", "7^M", "8^M", "9^M", "10^M", "11^M", "12^M", "13^M", "14^M", "15^M"}},
		{"BUYARM", armourShop, 30000, []string{"5^M", "6^M", "7^M", "8^M", "9^M", "10^M", "11^M", "12^M", "13^M", "14^M", "15^M"}},
	} {
		shopper(g)
		g.player.Gold = tc.gold
		lines := g.riplines[g.ripindex[tc.scene]:]
		for i, line := range lines {
			if strings.HasPrefix(line, "@#") {
				lines = lines[:i]
				break
			}
		}
		marked := g.ripStock(tc.shop, lines)
		var red []string
		for i, line := range marked {
			if strings.HasPrefix(line, "!|1U") && i > 0 && strings.HasPrefix(marked[i-1], "!|1B5") &&
				strings.HasSuffix(marked[i-1][:26], "05") {
				red = append(red, line[strings.LastIndex(line, "<>")+2:])
			}
		}
		if !slices.Equal(red, tc.want) {
			t.Errorf("%s with %d gold: red buttons %q, want %q", tc.scene, tc.gold, red, tc.want)
		}
		// Marking changes colors only: every button keeps its place and command.
		plain, painted := rip.New(assets.Read), rip.New(assets.Read)
		plain.Draw(lines)
		painted.Draw(marked)
		if !slices.Equal(plain.Actions, painted.Actions) {
			t.Errorf("%s: marking changed the buttons", tc.scene)
		}
	}
}

func TestSaleWarningPrecedesConfirmation(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "N\r", &out)
	shopper(g)
	g.kingArthursSellWeapon()
	g.con.Flush()
	before, _, ok := strings.Cut(out.String(), "Sell it?")
	if !ok || !strings.Contains(before, "15 without Short Sword") || !strings.Contains(before, "Unusable at your base strength: #4, #5") || g.player.WeaponNum != 3 {
		t.Fatalf("sale warning or cancellation failed: %q", out.String())
	}
}
