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
	p := &Player{Time: g.state.Days}
	if due, err := g.DayNotStarted(p); err != nil || due {
		t.Fatal(due, err)
	}
	now = now.AddDate(0, 0, 1)
	if due, err := g.DayNotStarted(p); err != nil || !due {
		t.Fatal(due, err)
	}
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
	if due, err := g.DayNotStarted(p); err != nil || !due {
		t.Fatal("another warrior ran maintenance", due, err)
	}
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

func TestElixirQuantityAndEffect(t *testing.T) {
	for _, tc := range []struct {
		keys, text string
		gems, str  int64
	}{
		{"\rS", "You drink 2 brews and gain 2 strength.", 0, 12},
		{"1\rS", "You drink 1 brew and gain 1 strength.", 2, 11},
		{"0\r", "reconsider", 4, 10},
	} {
		var out bytes.Buffer
		g := documentTestGame(t, tc.keys, &out)
		g.player = &Player{Gem: 4, Str: 10}
		g.talkWithBartenderGems(nil)
		g.con.Flush()
		text := ansi.Strip(out.String())
		if strings.Contains(text, "[2] : 2") || !strings.Contains(text, tc.text) || g.player.Gem != tc.gems || g.player.Str != tc.str {
			t.Fatal(text)
		}
	}
}

func TestPlayerFightHonorMenu(t *testing.T) {
	for _, level := range []int64{1, 2, 3} {
		var out bytes.Buffer
		g := documentTestGame(t, "", &out)
		g.player = &Player{Level: 2, LevelT: 1, LevelW: 1, LevelM: 1}
		op := &Player{Level: level}
		g.battlePrompt(op, true)
		g.con.Flush()
		allowed := level > g.player.Level
		v := fightView(g.player, op, g.battleActions(op, true))
		if strings.Contains(out.String(), "hieving Skills") != allowed || (v.Key("thieving") == "T") != allowed || g.skillHonor(op, true) != allowed {
			t.Fatalf("level %d, choices %v: %q", level, v.Choices, out.String())
		}
	}
}

func TestKillCreditBeforeReturningToDirt(t *testing.T) {
	for _, online := range []bool{false, true} {
		keys := "AN"
		if online {
			keys = "\rA\r"
		}
		var out bytes.Buffer
		g := documentTestGame(t, keys+"WVictory!\r\rER", &out)
		defer g.Close()
		g.createLog(false)
		g.PlainConsole = true
		g.morechk = false
		g.rng = rand.New(rand.NewPCG(42, 123))
		g.player = newPlayer(t, g, "Wren", "F", 2)
		g.player.Str = 1000
		g.player.PvPFights = 1
		op := newPlayer(t, g, "Robin", "M", 2)
		if online {
			g.onBattle(op, true, "")
		} else {
			g.attackPlayer(op, false)
		}
		if p := g.playerGet(int64(g.player.Record)); p.PvP != 1 {
			t.Fatalf("online=%t kills=%d", online, p.PvP)
		}
		g.slaughterOthers()
		g.con.Flush()
		text := ansi.Strip(out.String())
		if !strings.Contains(text, "Dirt message saved.") || !strings.Contains(text, "named Wren") || !strings.Contains(text, "1 kill.") || !strings.Contains(text, "Victory!") {
			t.Fatal(text)
		}
	}
}

func TestSethNamesWarrior(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "", &out)
	g.player = &Player{Name: "Wren"}
	for seed := uint64(1); ; seed++ {
		r := rand.New(rand.NewPCG(seed, 1))
		if r.Int64N(2) == 1 && r.Int64N(5) == 4 {
			g.rng = rand.New(rand.NewPCG(seed, 1))
			break
		}
	}
	g.bardSong()
	g.con.Flush()
	if !strings.Contains(ansi.Strip(out.String()), "Wren has a story") {
		t.Fatal(out.String())
	}
}

func TestMasterMenuFollowsPageBreak(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "\rA", &out)
	g.rng = rand.New(rand.NewPCG(42, 123))
	g.player = &Player{Name: "Wren", Str: 500, HP: 100, HPMax: 100}
	op := g.getTrainer(1)
	g.curlinenum = g.con.Rows - 1 - g.masterPromptLines()
	g.battle(op, false, false)
	g.con.Flush()
	before, after, ok := strings.Cut(ansi.Strip(out.String()), "<MORE>")
	if !ok || strings.Contains(before, "(A)ttack") || !strings.Contains(after, "(A)ttack") {
		t.Fatal(before, after)
	}
}

func TestPilfererDailyUses(t *testing.T) {
	for _, tc := range []struct {
		old          bool
		points, uses int64
	}{
		{false, 3, 1}, {false, 4, 2}, {true, 4, 1}, {true, 5, 2},
	} {
		var out bytes.Buffer
		g := documentTestGame(t, strings.Repeat("\r", 12), &out)
		defer g.Close()
		g.createLog(false)
		g.player = newPlayer(t, g, "Wren", "M", 1)
		g.player.Clss, g.player.SkillT = 3, tc.points
		g.Settings.OldSkillPoints, g.Settings.ResDays = tc.old, 5
		g.wakeUp()
		g.con.Flush()
		if g.player.LevelT != tc.uses || !strings.Contains(out.String(), itoa(tc.uses-1)+" base + 1 class bonus = "+itoa(tc.uses)+" today") {
			t.Fatalf("%+v: %s", tc, ansi.Strip(out.String()))
		}
	}
}

func TestMonsterDamageBounds(t *testing.T) {
	p, op := &Player{Def: 10}, &Player{Str: 21}
	if got := monsterDamage(p, op); got != (MonsterDamage{0, 9, 18}) {
		t.Fatal(got)
	}
	p.LightShield = true
	if got := monsterDamage(p, op); got != (MonsterDamage{0, 4, 9}) {
		t.Fatal(got)
	}
	op.Str = 1
	if got := monsterDamage(p, op); got != (MonsterDamage{}) {
		t.Fatal(got)
	}
}

func TestWinkOmitsTheatricalDelayForConsole(t *testing.T) {
	g := documentTestGame(t, "W\r", io.Discard)
	defer g.Close()
	g.createLog(false)
	g.player = newPlayer(t, g, "Wren", "F", 1)
	g.PlainConsole = true
	g.morechk = false
	start := time.Now()
	g.singleSeth()
	if !g.player.SeenViolet || time.Since(start) >= 2*time.Second {
		t.Fatal("wink should respond within the console wait")
	}
}
