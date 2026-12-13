package game

import (
	"bytes"
	"image"
	"image/png"
	"strings"

	"github.com/pridkett/bbs-common/widget"
	"github.com/pridkett/doorgames-common/admin"
	"github.com/pridkett/lord/internal/rip"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gosmallcaps"
)

// The left leaf carries the realm's day and illustration. The right
// leaf is the register of orders, with the current order in scarlet.
func royalLedger() admin.KittyTheme {
	dragon, _ := png.Decode(bytes.NewReader(rip.DragonPlate()))
	caps, _ := widget.ParseFont(gosmallcaps.TTF)
	bold, _ := widget.ParseFont(gobold.TTF)
	return admin.KittyTheme{
		Confirm: "Authorize this decree?", Crest: func(p *admin.KittyPage) {
			p.Border(image.Rect(51, 39, 749, 433), 0xb48f5b)
			p.Image(image.Rect(66, 49, 181, 105), dragon)
			p.Border(image.Rect(65, 48, 182, 106), p.Accent)
			for _, x := range []int{645, 664, 683, 702, 721} {
				p.Rule(image.Rect(x, 57, x+12, 94), 0x902435)
				p.Rule(image.Rect(x, 62, x+12, 65), p.Accent)
				p.Rule(image.Rect(x, 86, x+12, 89), p.Accent)
			}
		},
		Station: "The Royal Ledger", Base: 0x0d201d, Panel: 0x193c31, Accent: 0xe4b462, Ink: 0xffedc8, Focus: 0x911f31,
		Face: func(px int, display bool) font.Face {
			if display {
				return caps.Face(px)
			}
			return bold.Face(px)
		},
		Home: func(p *admin.KittyPage) {
			r := image.Rect
			p.Fill(r(0, 0, 800, 500), 0x180e07, 70)
			p.Fill(r(32, 44, 768, 428), 0x140906, 228)
			p.Fill(r(35, 37, 765, 416), 0x531e13, 255)
			p.Border(r(37, 39, 763, 414), 0xbd8040)
			p.Border(r(41, 43, 759, 410), 0x966131)
			for _, x := range []int{52, 404} {
				for i := 0; i < 4; i++ {
					y := 406 - i*3
					p.Fill(r(x, 54, x+344, y), 0xb58146, 255)
					p.Rule(r(x, y-2, x+344, y), 0xf4d38b)
				}
				p.Fill(r(x, 49, x+344, 396), 0xf5d89c, 255)
				p.Border(r(x+7, 56, x+337, 388), 0xa27035)
				p.Border(r(x+10, 59, x+334, 385), 0xc69756)
				for i := 0; i < 30; i++ {
					p.Fill(r(x+i, 49, x+i+1, 396), 0x6c350e, byte(72-i*2))
					p.Fill(r(x+343-i, 49, x+344-i, 396), 0x6c350e, byte(72-i*2))
				}
			}
			p.Rule(r(392, 46, 407, 420), 0x721725)
			p.Rule(r(394, 46, 396, 420), 0xd74739)
			p.Rule(r(403, 46, 405, 420), 0xb23229)
			p.Text(r(74, 66, 374, 93), "Legend of the Red Dragon", 20, 0x482712, true, true)
			p.Text(r(70, 91, 378, 143), "Royal Ledger", 44, 0x852225, true, true)
			p.Fill(r(80, 151, 368, 299), 0x563718, 255)
			p.Image(r(83, 154, 365, 296), dragon)
			p.Border(r(78, 149, 370, 301), 0x966131)
			status, records, _ := strings.Cut(p.Info, "   |   ")
			p.Text(r(74, 306, 374, 346), status, 25, 0x76301c, true, true)
			p.Text(r(74, 345, 374, 376), records, 16, 0x482712, false, true)
			p.Text(r(422, 71, 730, 103), "Orders of the SysOp", 24, 0x79241a, true, true)
			p.Rule(r(451, 109, 701, 110), 0x9e602e)
			for i, it := range p.Items {
				y := 124 + i*51
				p.Action(it.Key, "", r(426, y, 726, y+44))
			}
		},
		Button: ledgerOrder,
	}
}

func ledgerOrder(p *admin.KittyPage, c admin.Control) {
	r := c.Box
	bg, fg := p.Panel, p.Ink
	if c.Focused {
		bg = p.Focus
	}
	p.Fill(r, bg, 255)
	p.Border(r.Inset(2), p.Accent)
	for _, x := range []int{r.Min.X + 5, r.Max.X - 9} {
		p.Rule(image.Rect(x, r.Min.Y+5, x+4, r.Min.Y+9), p.Accent)
		p.Rule(image.Rect(x, r.Max.Y-9, x+4, r.Max.Y-5), p.Accent)
	}
	p.Label(c, 0xffce69, fg)
}
