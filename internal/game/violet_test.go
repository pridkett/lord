package game

import (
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
		greeting violetPortrait
		reaction violetPortrait
		exp      int64
	}{
		{"guarded", 0, violetGuarded, violetGuarded, 0},
		{"amused", 1, violetAmused, violetWarm, 5},
		{"warm", 8, violetWarm, violetWarm, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Click the first choice (Wink) and acknowledge Violet's reply.
			g, frames := illustratedFlow(t, "f\x1b[<0;10;12M\rr")
			g.player.Sex = "M"
			g.player.Cha = tc.charm
			g.redDragonInn()

			menu := findIllustratedFrame(t, *frames, tc.greeting.location, "")
			expectIllustratedRow(t, menu.image, 16, 184, tc.greeting.cue)
			findIllustratedFrame(t, *frames, tc.reaction.location, "\r")
			findIllustratedFrame(t, *frames, redDragonInn, "T,H,R,C,F,G,D,V,M,W")
			if !g.player.SeenViolet || g.player.Exp != tc.exp || g.illustratedAt != townSquare {
				t.Fatalf("visit left seen=%t exp=%d location=%q", g.player.SeenViolet, g.player.Exp, g.illustratedAt.title)
			}
		})
	}
}
