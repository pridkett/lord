package game

import (
	"bytes"
	"io"
	"math/rand/v2"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/pridkett/doorgames-common/door"
)

func TestForestConsoleWaits(t *testing.T) {
	// Clear the prompt on every consumed key just like doormcp. A missing
	// label anywhere on these paths would otherwise become input_step_N.
	type input struct{ prompt, keys string }
	script := []input{
		{"more", "\r"}, {"yes_no", "YY"}, {"flower_message", "Bluebells\r"},
		{"master_thieves", "G"}, {"more", "\r"},
		{"fairy_choice", "A"},
		{"dark_cloak_tavern", "T"}, {"dark_cloak_bartender", "P"}, {"practice_colors", "red\r"},
		{"dark_cloak_bartender", "R"}, {"dark_cloak_tavern", "R"},
	}
	var prompt string
	var out bytes.Buffer
	sess, err := door.Open(door.Local("Reader"), nil, &out, door.Options{
		SetConsolePrompt: func(p string) { prompt = p },
		ReadKey: func(wait time.Duration) (door.Key, bool, error) {
			if wait <= time.Millisecond {
				return 0, false, nil
			}
			if len(script) == 0 || prompt != script[0].prompt {
				t.Fatalf("prompt %q, remaining script %+v", prompt, script)
			}
			prompt = ""
			key := script[0].keys[0]
			script[0].keys = script[0].keys[1:]
			if script[0].keys == "" {
				script = script[1:]
			}
			return door.Key(key), true, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	defer g.Close()
	g.buildTxtIndex()
	g.createLog(false)
	g.morechk = false
	g.PlainConsole = true
	g.player = newPlayer(t, g, "Wren", "M", 5)
	g.player.Expert = true
	g.player.Clss, g.player.SkillT, g.player.LevelT, g.player.Gem = 3, 3, 1, 1
	g.forestFlowerGarden()
	lines, _ := readLines(g.gamedir("garden.lrd"))
	last := dispStr(lines[len(lines)-1])
	if !strings.Contains(last, "Bluebells") || strings.Index(last, "\"") != strings.Index(dispStr(lines[0]), "\"") {
		t.Fatalf("garden alignment: %q", lines)
	}
	g.forestThiefLevel()
	g.forestFairyChoice()
	g.rng = rand.New(rand.NewPCG(1, 2))
	g.forestDarkhorseTavern()
	g.con.Flush()
	text := ansi.Strip(out.String())
	if len(script) > 0 || g.player.LevelT != 2 || !strings.Contains(text, "1 base + 1 class bonus = 2 uses per day") || !strings.Contains(text, "enemy (2 Gems)") || strings.ContainsAny(text, "█▀▄") {
		t.Fatal(text)
	}
}

func TestConsoleArtKeepsChoices(t *testing.T) {
	var out bytes.Buffer
	var hidden int
	sess, err := door.Open(door.Local("Reader"), strings.NewReader(""), &out, door.Options{
		SetConsoleDecoration: func(on bool) {
			if on {
				hidden = out.Len()
			} else {
				out.Truncate(hidden)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	defer g.Close()
	g.PlainConsole = true
	g.player = &Player{Sex: "M", Level: 5}
	g.buildTxtIndex()
	for section, want := range map[string]string{"CLOAK": "T Bartender", "CHANCE": "S Switch", "BANK": "W Withdraw", "RDI": "M Announce", "FAIRY": "fairies", "VIOLET": "K Kiss", "BT": "G Trade"} {
		out.Reset()
		g.lrdfile(section)
		g.con.Flush()
		if got := ansi.Strip(out.String()); !strings.Contains(got, want) || strings.ContainsAny(got, "█▀▄") {
			t.Errorf("%s compact output %q", section, got)
		}
	}
}

func TestLessonDailyUsesAndRemaining(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "", &out)
	g.Settings.OldSkillPoints = true
	g.player = &Player{Clss: 1, SkillW: 19, LevelW: 0}
	g.raiseClass()
	g.con.Flush()
	if !strings.Contains(out.String(), "4 base + 1 class bonus = 5 uses per day") || !strings.Contains(out.String(), "Remaining today: 1.") {
		t.Fatal(out.String())
	}
}

func TestAnnouncementWordCarry(t *testing.T) {
	prefix := strings.Repeat("x", 69)
	g := documentTestGame(t, "Y"+prefix+" Applause welcome.\r\rX", io.Discard)
	defer g.Close()
	g.createLog(false)
	g.player = &Player{Name: "Wren"}
	if !g.announce() || g.getkey() != "X" {
		t.Fatal("announcement consumed the wrong keys")
	}
	lines, _ := readLines(g.gamedir("lognow.lrd"))
	if !strings.Contains(strings.Join(lines, "\n"), prefix+"\n  `%Applause welcome.") {
		t.Fatalf("log: %q", lines)
	}
}

func TestExpertWrongTower(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "\r\rSC\rX", &out)
	defer g.Close()
	g.createLog(false)
	g.player = newPlayer(t, g, "Robin", "M", 1)
	g.player.Expert = true
	g.whichCastle = 2
	for seed := uint64(0); ; seed++ {
		r := rand.New(rand.NewPCG(seed, 0))
		r.Int64N(3)
		if r.Int64N(2) == 1 {
			g.rng = rand.New(rand.NewPCG(seed, 0))
			break
		}
	}
	g.forestRescueThePrincess()
	if g.getkey() != "X" || !g.player.DoneTower || !strings.Contains(out.String(), "Wrong castle!") {
		t.Fatal(out.String())
	}
	log, _ := readLines(g.gamedir("lognow.lrd"))
	if !strings.Contains(strings.Join(log, "\n"), "showed courage") {
		t.Fatal("missing attempt")
	}
}

func TestConsoleFairyPacing(t *testing.T) {
	for _, choice := range []string{"A", "T"} {
		synctest.Test(t, func(t *testing.T) {
			var out bytes.Buffer
			g := documentTestGame(t, "\r"+choice+strings.Repeat("\r", 8), &out)
			defer g.Close()
			g.createLog(false)
			g.PlainConsole = true
			g.player = newPlayer(t, g, "Wren", "M", 5)
			g.rng = forestRoll(9, true)
			start := time.Now()
			g.forestLookToKill()
			if time.Since(start) >= 2*time.Second || !strings.Contains(out.String(), "fairies bathing") {
				t.Fatalf("fairy %s took %s: %s", choice, time.Since(start), out.String())
			}
		})
	}
}
