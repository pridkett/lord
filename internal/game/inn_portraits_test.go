package game

import (
	"math/rand/v2"
	"testing"

	"github.com/pridkett/doorgames-common/screen"
)

func TestIllustratedRoomShortcutColors(t *testing.T) {
	g, _ := illustratedFlow(t, "")
	for row, focused := range []bool{false, true} {
		g.drawRoomChoice(screen.Item{Key: 'K', Label: "King Arthur's Weapons"}, 2, row, 36, focused)
		frame := g.illustration.Text
		for _, cell := range []struct {
			col int
			ink uint8
		}{{3, 27}, {4, 30}, {5, 27}} {
			found := false
			for y := 174 + row*10; y < 174+(row+1)*10; y++ {
				for x := cell.col * 8; x < (cell.col+1)*8; x++ {
					found = found || frame.ColorIndexAt(x, y) == cell.ink
				}
			}
			if !found {
				t.Errorf("focused=%t col=%d did not use shortcut color %d", focused, cell.col, cell.ink)
			}
		}
	}
}

func TestIllustratedVioletFromInn(t *testing.T) {
	for _, tc := range []struct {
		name     string
		charm    int64
		greeting innPortrait
		reaction illustratedLocation
		exp      int64
	}{
		{"guarded", 0, violetGuarded, violetDismissive, 0},
		{"amused", 1, violetAmused, violetDelighted, 5},
		{"warm", 8, violetWarm, violetDelighted, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Click the first choice (Wink) and acknowledge Violet's reply.
			g, frames := illustratedFlow(t, "f\x1b[<0;10;12M\rr")
			g.player.Sex = "M"
			g.player.Cha = tc.charm
			g.redDragonInn()

			menu := findIllustratedFrame(t, *frames, tc.greeting.location, "")
			expectIllustratedRow(t, menu.image, 16, 184, tc.greeting.cue)
			findIllustratedFrame(t, *frames, tc.reaction, "\r")
			findIllustratedFrame(t, *frames, redDragonInn, "T,H,R,C,F,G,D,V,M,W")
			if !g.player.SeenViolet || g.player.Exp != tc.exp || g.illustratedAt != townSquare {
				t.Fatalf("visit left seen=%t exp=%d location=%q", g.player.SeenViolet, g.player.Exp, g.illustratedAt.title)
			}
		})
	}
}

func TestIllustratedVioletUpstairsFollowsActualOutcome(t *testing.T) {
	for _, tc := range []struct {
		name     string
		roll     int64
		charm    int64
		reaction illustratedLocation
		laid     int64
	}{
		{"declines at high Charm", 0, 100, violetDismissive, 0},
		{"plum at 49", 1, 49, violetUpstairs, 1},
		{"emerald at 50", 1, 50, violetEmerald, 1},
		{"emerald at 79", 1, 79, violetEmerald, 1},
		{"sapphire at 80", 1, 80, violetSapphire, 1},
		{"sapphire at 99", 1, 99, violetSapphire, 1},
		{"merry widow at 100", 1, 100, violetMerryWidow, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, frames := illustratedFlow(t, "fc\rr")
			g.player.Sex, g.player.Cha, g.player.MarriedTo = "M", tc.charm, -1
			// Gameplay starts with today's log already created.
			if err := writeLines(g.gamedir("lognow.lrd"), "The Daily Happenings"); err != nil {
				t.Fatal(err)
			}
			for seed := uint64(0); ; seed++ {
				if rand.New(rand.NewPCG(seed, 0)).Int64N(3) == tc.roll {
					g.rng = rand.New(rand.NewPCG(seed, 0))
					break
				}
			}
			g.redDragonInn()
			findIllustratedFrame(t, *frames, tc.reaction, "\r")
			if tc.roll == 0 {
				for _, frame := range *frames {
					switch frame.place {
					case violetUpstairs, violetEmerald, violetSapphire, violetMerryWidow:
						t.Fatal("rejected invitation displayed an upstairs portrait")
					}
				}
			}
			if g.player.Laid != tc.laid {
				t.Fatalf("recorded %d accepted invitations, want %d", g.player.Laid, tc.laid)
			}
		})
	}
}

func TestIllustratedBardFromInn(t *testing.T) {
	// Ask to hear the bard, flirt from the stage menu, then wink and return.
	g, frames := illustratedFlow(t, "hfw\rrr")
	g.player.Cha = 1
	g.redDragonInn()

	stage := findIllustratedFrame(t, *frames, sethAmused.location, "")
	expectIllustratedRow(t, stage.image, 16, 184, sethAmused.cue)
	findIllustratedFrame(t, *frames, sethWarm.location, "\r")
	findIllustratedFrame(t, *frames, sethGuarded.location, "")
	if !g.player.SeenViolet || g.player.Exp != 5 || g.illustratedAt != townSquare {
		t.Fatalf("visit left seen=%t exp=%d place=%s", g.player.SeenViolet, g.player.Exp, g.illustratedAt.title)
	}
}
