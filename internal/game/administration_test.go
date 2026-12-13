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
	sess, err := door.Open(ctx, strings.NewReader("rye1\r7\ryayq"), io.Discard, door.Options{})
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
