package game

import (
	"bytes"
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

func TestResetDayAllowsSameDayLogin(t *testing.T) {
	t.Setenv("RENEGADE_LORD_GRAPHICS", "ansi")
	ctx := door.Local("Test")
	ctx.Operator = true
	var out bytes.Buffer
	sess, err := door.Open(ctx, strings.NewReader("ryp\re"+strings.Repeat("\r", 8)+"qy"), &out, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	g.createLog(false)
	day := g.state.Days
	g.Settings.ForestFights, g.Settings.PvPFightsPerDay = 9, 3
	add := func(name string, dead bool, hp int64) *Player {
		p := g.playerNew(false)
		p.Name, p.Clss, p.Time = name, 1, day
		p.Dead, p.HP, p.HPMax = dead, hp, 46
		p.ForestFights, p.PvPFights, p.Bank = 0, 0, 100
		p.Put()
		return p
	}
	fallen := add("Zildorf", true, 0)
	fallen.RealName = playerAccount(g.Ctx.PlayerKey())
	fallen.Put()
	wounded := add("Wounded", false, 12)
	zero := add("Zero", false, 0)
	deleted := add("X", true, 0)
	if code, err := g.Run(); code != 0 || err != nil {
		t.Fatalf("exit %d: %v", code, err)
	}
	for _, p := range []*Player{fallen, wounded, zero} {
		p.ReLoad()
		if p.Dead || p.ForestFights != 9 || p.PvPFights != 3 || p.Time != day || p.Bank != 100 {
			t.Errorf("%s: dead=%t fights=%d/%d day=%d bank=%d", p.Name, p.Dead, p.ForestFights, p.PvPFights, p.Time, p.Bank)
		}
	}
	deleted.ReLoad()
	if fallen.HP != 46 || zero.HP != 46 || wounded.HP != 12 || !deleted.Dead || deleted.ForestFights != 0 {
		t.Errorf("HP after reset: fallen=%d zero=%d wounded=%d deleted=%d", fallen.HP, zero.HP, wounded.HP, deleted.HP)
	}
	if g.state.Days != day || !strings.Contains(out.String(), "Town Square") || strings.Contains(out.String(), "until TOMORROW") {
		t.Fatalf("did not reach Town Square on day %d", day)
	}
}

func TestResetDayRestoresVioletVisit(t *testing.T) {
	ctx := door.Local("Test")
	ctx.Operator = true
	// Confirm Reset current day, play, then wink at Violet.
	sess, err := door.Open(ctx, strings.NewReader("rypw\r"), io.Discard, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	defer g.onExit()
	g.createLog(false)
	day := g.state.Days
	p := g.playerNew(false)
	p.Name, p.Time, p.SeenViolet = "Warrior", day, true
	p.Put()
	before := p.Exp
	if play, err := g.administration(); !play || err != nil {
		t.Fatal(play, err)
	}
	p.ReLoad()
	g.player = p
	if !g.flirtWithViolet() || p.Exp != before+5 || g.state.Days != day {
		t.Fatal("reset did not allow a new wink on the same day")
	}
	if g.flirtWithViolet() {
		t.Fatal("a second visit should still be blocked until the next reset or day")
	}
}

func TestSysopEditDeath(t *testing.T) {
	for _, tc := range []struct {
		name, keys string
		dead       bool
		hp         int64
		wantDead   bool
		wantHP     int64
	}{
		{"mark dead", "72y", false, 12, true, 0},
		{"revive", "71y", true, 0, false, 46},
		{"revive with zero HP", "71y", false, 0, false, 46},
		{"cancel", "71n", true, 0, true, 0},
		{"heal", "312\ry", true, 0, false, 12},
		{"zero HP", "30\ry", false, 12, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := door.Local("Test")
			ctx.Operator = true
			// Edit offline warriors > first record > Warrior > Dead or HP.
			sess, err := door.Open(ctx, strings.NewReader("c12"+tc.keys+"qqqq"), io.Discard, door.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer sess.Close()
			g := New(t.TempDir(), sess)
			defer g.onExit()
			g.createLog(false)
			p := g.playerNew(false)
			p.Name, p.Dead, p.HP, p.HPMax = "Sierra", tc.dead, tc.hp, 46
			p.ForestFights = 2
			p.Put()
			if play, err := g.administration(); play || err != nil {
				t.Fatal(play, err)
			}
			p.ReLoad()
			if p.Dead != tc.wantDead || p.HP != tc.wantHP || p.ForestFights != 2 {
				t.Errorf("dead=%t HP=%d fights=%d", p.Dead, p.HP, p.ForestFights)
			}
			if tc.wantDead && !tc.dead && p.Time != g.state.Days {
				t.Error("new death would be cleared at next login")
			}
		})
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
