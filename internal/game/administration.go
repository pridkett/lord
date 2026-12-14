package game

import (
	"fmt"

	"github.com/pridkett/doorgames-common/admin"
	"github.com/pridkett/doorgames-common/screen"
	"github.com/pridkett/lord/internal/rip"
)

func (g *Game) administration() (bool, error) {
	return admin.Run(g.sess, admin.Menu{
		Style: admin.Style{
			ANSI:  &sysopArt,
			Kitty: royalLedger,
			Theme: screen.Copper, Accent: 12,
			Rule:         "-=",
			Banner:       `<=={ LORD }==>   The Royal Ledger   <=={ Red Dragon Inn }==>`,
			Illustration: rip.LedgerArtwork,
			Saved:        func() { g.playCue(purchaseCue) },
		},
		RecordsLabel: "Edit offline warriors", Records: g.warriors,
		Title: "Legend of the Red Dragon",
		Status: func() (string, error) {
			g.getState(false)
			return fmt.Sprintf("Realm day %d   |   %d warrior records", g.state.Days, g.playerLength()), nil
		},
		ResetLabel: "Revive offline warriors, refill fights and renew inn flirting",
		Reset: func() error {
			g.sweepOffline()
			for i, n := 0, g.playerLength(); i < n; i++ {
				p := g.playerGetLocked(int64(i))
				if !p.OnNow && p.Name != "X" {
					p.revive()
					// Violet and Seth share the daily flirt at the inn.
					p.SeenViolet = false
					p.ForestFights = min(g.Settings.ForestFights, 32000)
					if p.ForestFights <= 0 {
						p.ForestFights = 15
					}
					p.PvPFights = g.Settings.PvPFightsPerDay
					p.Put()
				}
				p.UnLock()
			}
			return nil
		},
		Advance: func() error {
			g.sweepOffline()
			g.rollLog(false, true)
			return nil
		},
	})
}
