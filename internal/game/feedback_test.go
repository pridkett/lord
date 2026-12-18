package game

import (
	"bytes"
	"io"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestTitleDayBeforeAndAfterRollover(t *testing.T) {
	t.Setenv("RENEGADE_LORD_GRAPHICS", "ansi")
	var out bytes.Buffer
	g := documentTestGame(t, "\rQ", &out)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	g.now = func() time.Time { return now }
	g.createLog(false)
	now = now.AddDate(0, 0, 1)
	if code, err := g.Run(); code != 0 || err != nil {
		t.Fatalf("exit %d: %v", code, err)
	}
	if !strings.Contains(ansi.Strip(out.String()), "running 2 days") || g.illustratedStatus().Rows[1][0] != "Day 2" {
		t.Error("stale title on first visit")
	}
	if g.state.Days != 1 {
		t.Fatal("viewing the title ran maintenance")
	}
	g.createLog(false)
	g.createLog(false)
	if g.state.Days != 2 || g.illustratedStatus().Rows[1][0] != "Day 2" {
		t.Fatal("entry changed the advertised day or advanced it twice")
	}
}

func TestMasterPromotionInSlaughterRankings(t *testing.T) {
	g := documentTestGame(t, strings.Repeat("A", 20), io.Discard)
	g.createLog(false)
	g.rng = rand.New(rand.NewPCG(42, 123))
	g.player = newPlayer(t, g, "Wren", "F", 2)
	trainer := g.getTrainer(2)
	g.player.Str, g.player.Exp, g.player.HP, g.player.HPMax = 500, trainer.Need, 300, 300
	g.player.Put()
	g.turgonsAttackMaster(trainer)
	if g.player.Level != 3 {
		t.Fatal("master was not defeated")
	}
	path := g.gamedir("ranks")
	g.generateRankings(path, false, true, false)
	rows, _ := readLines(path)
	for _, row := range rows {
		if strings.Contains(strings.Join(strings.Fields(dispStr(row)), " "), "Wren 400 3 Alive") {
			return
		}
	}
	t.Fatalf("rankings after promotion: %q", rows)
}

func TestMailDeliveryConfirmation(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "Greetings\r\r", &out)
	g.player = &Player{Name: "Wren"}
	g.writeMail(1, false)
	g.con.Flush()
	lines, ok := readLines(g.gamedir("mail1.lrd"))
	if !ok || !strings.Contains(strings.Join(lines, "\n"), "Greetings") || strings.Count(out.String(), "Mail sent.") != 1 {
		t.Fatalf("delivery: %q output: %q", lines, out.String())
	}
}

func TestWildManVictory(t *testing.T) {
	for _, monster := range monsterStats {
		if monster.Name == "Wild Man" && strings.Contains(monster.Death, "has won this battle") {
			return
		}
	}
	t.Fatal("missing Wild Man victory text")
}

func TestTowerRescueSpelling(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "\r\r\rsc"+strings.Repeat("\r", 20), &out)
	g.createLog(false)
	g.player = newPlayer(t, g, "Robin", "M", 1)
	g.whichCastle = 2
	g.morechk = false
	for seed := uint64(0); ; seed++ {
		r := rand.New(rand.NewPCG(seed, 0))
		r.Int64N(3) // Scroll wording precedes the wrong-tower roll.
		if r.Int64N(2) == 1 {
			g.rng = rand.New(rand.NewPCG(seed, 0))
			break
		}
	}
	g.forestRescueThePrincess()
	g.con.Flush()
	for _, word := range []string{"stumbled", "ladies", "messenger bursts", "stutter"} {
		if !strings.Contains(out.String(), word) {
			t.Errorf("missing %q", word)
		}
	}
}
