package game

import (
	"io"
	"strings"
	"testing"

	"github.com/pridkett/doorgames-common/door"
)

func TestSysopBeforePlay(t *testing.T) {
	ctx := door.Local("Test")
	ctx.Operator = true
	sess, err := door.Open(ctx, strings.NewReader("ryc1117\ryqqqayq"), io.Discard, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	defer g.onExit()
	p := g.playerNew(false)
	p.Name = "Warrior"
	p.ForestFights = 0
	p.Exp = 100
	p.PvPFights = 0
	p.Put()
	g.getState(false)
	before := g.state.Days
	if play, err := g.administration(); play || err != nil {
		t.Fatal(play, err)
	}
	g.createLog(false)
	p.ReLoad()
	if p.ForestFights != 7 || p.PvPFights != g.Settings.PvPFightsPerDay || g.state.Days != before+1 || p.Exp != 100 {
		t.Fatalf("fights %d/%d day %d xp %d", p.ForestFights, p.PvPFights, g.state.Days, p.Exp)
	}
}

func TestWarriorEditor(t *testing.T) {
	g := New(t.TempDir(), nil)
	defer g.onExit()
	a := g.playerNew(false)
	a.Name = "Sierra"
	a.RealName = "Board login"
	a.Put()
	b := g.playerNew(false)
	b.Name = "Thorin"
	b.Put()
	change := func(name, value string) {
		t.Helper()
		r, err := g.warriorEditor(a)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range r.Fields {
			if f.Name == name {
				if err := f.Set(value); err != nil {
					t.Fatal(err)
				}
				if err := r.Save(); err != nil {
					t.Fatal(err)
				}
				return
			}
		}
		t.Fatal("missing", name)
	}
	change("Weapon", "3")
	change("Level", "8")
	change("Charm", "80")
	change("Spouse", "1")
	g.getState(false)
	a.ReLoad()
	if a.RealName != "Board login" || a.Level != 8 || a.Weapon != g.getWeapon(3).Name || a.WeaponNum != 3 || a.Cha != 80 || g.state.MarriedToViolet != int64(a.Record) {
		t.Fatal("warrior edit did not persist")
	}
	change("Spouse", "0")
	change("Spouse", "3")
	a.ReLoad()
	b.ReLoad()
	if a.MarriedTo != int64(b.Record) || b.MarriedTo != int64(a.Record) {
		t.Fatal("marriage was not reciprocal")
	}
	change("Spouse", "0")
	a.ReLoad()
	b.ReLoad()
	if a.MarriedTo != -1 || b.MarriedTo != -1 {
		t.Fatal("marriage not cleared")
	}
	r, err := g.warriorEditor(a)
	if err != nil {
		t.Fatal(err)
	}
	a.OnNow = true
	a.Put()
	if r.Save() == nil {
		t.Fatal("stale edit accepted")
	}
}
