package game

import (
	"bytes"
	"github.com/pridkett/doorgames-common/door"
	"image"
	"io"
	"strings"
	"testing"

	"github.com/pridkett/lord/internal/assets"
	"github.com/pridkett/lord/internal/rip"
)

// Capture the actual game image at each prompt, including any open lightbar.
func forestFrames(t *testing.T, scene, keys string, event func(*Game)) []*image.Paletted {
	t.Helper()
	ctx := door.Local("ForestTester")
	ctx.Terminal.Cols, ctx.Terminal.Rows = 100, 32
	sess, err := door.Open(ctx, strings.NewReader(keys), io.Discard, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	g.player = &Player{Sex: "M"}
	g.kitty = rip.New(assets.Read)
	g.rip = true
	g.buildRipIndex()
	g.lrdrip(scene)
	var frames []*image.Paletted
	paint := g.con.refreshScene
	g.con.refreshScene = func() {
		if g.con.sceneDirty {
			frames = append(frames, g.kitty.Display(g.actionMenu, false))
		}
		paint()
	}
	event(g)
	return frames
}

// Compare glyph shapes regardless of the selected foreground color.
func expectRow(t *testing.T, frame *image.Paletted, x, y int, text string) {
	t.Helper()
	ref := rip.New(assets.Read)
	ref.WriteText(text, 15)
	for dy := range 8 {
		for dx := range len(text) * 8 {
			if (frame.ColorIndexAt(x+dx, y+dy) != 16) != (ref.ColorIndexAt(dx, dy) != 16) {
				t.Fatalf("missing %q at (%d,%d), glyph %d", text, x, y, dx/8)
			}
		}
	}
}

func TestFlowerGardenLines(t *testing.T) {
	frames := forestFrames(t, "FOREST", "\rn", func(g *Game) { g.forestFlowerGarden() })
	f := frames[len(frames)-1]
	rows := []string{"  Event In The Forest", "-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=",
		"  You find a beautiful Garden, and", "  decide to take a little rest...", "  You drink from the brook, and smell", "  the flowers.", "",
		"  YOU ARE REFRESHED, AND GET ONE MORE", "  FOREST FIGHT FOR TODAY!"}
	for i, line := range rows {
		expectRow(t, f, 24, 32+i*8, line)
	}
}
func TestForestScrollDecisions(t *testing.T) {
	// Click the painted Continue on W1 and select Ignore from its lightbar.
	click := "\x1b[<0;51;26M"
	ignored := forestFrames(t, "W1", "\r\r\r"+click+"i\r", func(g *Game) { g.forestRescueThePrincess() })
	// Take the default Save branch, then leave from the castle chooser.
	saved := forestFrames(t, "W1", "\r\r\rs"+click+"q", func(g *Game) { g.forestRescueThePrincess() })
	if len(ignored) < 6 || len(saved) < 6 {
		t.Fatal("missing rescue decision frames")
	}
	f := ignored[3]
	expectRow(t, f, 24, 24, "  (S)ave her")
	expectRow(t, f, 24, 32, "  (I)gnore the girl")
	expectRow(t, f, 24, 48, "  Well? [S]")
	if bytes.Equal(f.Pix, ignored[4].Pix) {
		t.Fatal("Continue did not open the decision menu")
	}
}
