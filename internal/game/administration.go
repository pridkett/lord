package game

import (
	"errors"
	"fmt"

	"github.com/pridkett/doorgames-common/door"
)

func (g *Game) administration() (bool, error) {
	return g.sess.Administer(door.Administration{
		Title: "Legend of the Red Dragon",
		Status: func() (string, error) {
			g.getState(false)
			return fmt.Sprintf("Realm day %d   |   %d warrior records", g.state.Days, g.playerLength()), nil
		},
		ResetLabel: "Refill offline forest and player fights",
		Reset: func() error {
			g.sweepOffline()
			for i, n := 0, g.playerLength(); i < n; i++ {
				p := g.playerGetLocked(int64(i))
				if !p.OnNow && p.Name != "X" {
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
		EditLabel: "Edit a warrior's remaining forest fights",
		Edit:      g.editFights,
	})
}

func (g *Game) editFights() (string, func() error, error) {
	g.sweepOffline()
	list := g.allPlayers()
	available := false
	for _, p := range list {
		if p.OnNow || p.Name == "X" {
			continue
		}
		available = true
		fmt.Fprintf(g.sess, "\r\n%4d  %q  (%d fights)", p.Record+1, p.Name, p.ForestFights)
	}
	if !available {
		return "", nil, nil
	}
	slot, ok, err := g.sess.OperatorNumber("Offline warrior", 1, len(list))
	if !ok {
		return "", nil, err
	}
	old := list[slot-1]
	if old.OnNow || old.Name == "X" {
		return "", nil, nil
	}
	n, ok, err := g.sess.OperatorNumber("Forest fights", 0, 32000)
	if !ok {
		return "", nil, err
	}
	return fmt.Sprintf("Set %q to %d forest fights", old.Name, n), func() error {
		p := g.playerGetLocked(int64(old.Record))
		if p == nil {
			return errors.New("warrior no longer exists")
		}
		defer p.UnLock()
		if p.OnNow || p.RealName != old.RealName || p.Name != old.Name || p.ForestFights != old.ForestFights {
			return errors.New("warrior is online or has changed")
		}
		p.ForestFights = int64(n)
		p.Put()
		return nil
	}, nil
}
