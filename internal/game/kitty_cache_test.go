package game

import (
	"bytes"
	"image"
	"image/draw"
	"strings"
	"testing"

	"github.com/pridkett/agentterm/kitty"
	"github.com/pridkett/agentterm/vt"
	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/rip"
)

// Feed the actual output to AgentTerm, including cursor positioning,
// uploads, placement-only updates and deletion of previously visible tiles.
func newSceneTerminal(cols, rows int) (*vt.Terminal, *kitty.Store) {
	store := kitty.NewStore(kitty.Limits{})
	var term *vt.Terminal
	term = vt.New(cols, rows, vt.Options{CellSize: image.Pt(8, 18), Hooks: vt.Hooks{
		APC:    func(data []byte) { store.APC(term, data) },
		Scroll: store.Scroll, Clear: store.Clear,
	}})
	return term, store
}

func TestKittySceneReturn(t *testing.T) {
	term, store := newSceneTerminal(80, 25)
	scene := rip.NewIllustration()
	var cache sceneCache
	show := func(place illustratedLocation, clock string, focus int) string {
		t.Helper()
		if err := scene.SetLocation(place.art, place.section, place.title); err != nil {
			t.Fatal(err)
		}
		scene.Choices = []rip.Action{{Label: "Inn", Keys: "i"}, {Label: "Forest", Keys: "f"}}
		scene.ChoiceFocus = focus
		hud := rip.IllustrationHUD{Health: 75}
		hud.Rows[3][1] = clock
		frame := scene.Display(nil, false, hud)
		s, err := cache.present(frame, 80, 25)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := term.WriteString(s); err != nil {
			t.Fatal(err)
		}
		layers := store.Layers(false, term.CellSize())
		if len(layers) != 3 || store.Errors() != 0 {
			t.Fatalf("%d layers with %d errors", len(layers), store.Errors())
		}
		want, got := image.NewRGBA(frame.Bounds()), image.NewRGBA(frame.Bounds())
		draw.Draw(want, frame.Bounds(), frame, image.Point{}, draw.Src)
		for _, l := range layers {
			p := image.Pt(l.Cell.X*8, l.Cell.Y*18)
			if l.Img.Bounds().Size() != l.Size {
				t.Fatalf("scaled layer %v to %v", l.Img.Bounds(), l.Size)
			}
			draw.Draw(got, l.Img.Bounds().Add(p), l.Img, image.Point{}, draw.Src)
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatal("cached scene differs from original display")
		}
		return s
	}
	cold := show(townSquare, "Time 58:00", 0)
	if s := show(townSquare, "Time 58:00", 0); s != "" {
		t.Fatalf("unchanged scene sent %d bytes", len(s))
	}
	show(redDragonInn, "", 0)
	warm := show(townSquare, "Time 57:59", 0)
	if len(warm) >= len(cold)/4 || strings.Count(warm, "a=t,") != 1 {
		t.Fatalf("revisit sent %d of %d bytes, want only a new clock panel", len(warm), len(cold))
	}
	if s := show(townSquare, "Time 57:59", 1); strings.Count(s, "a=t,") != 1 || len(s) >= len(cold)/4 {
		t.Fatalf("focus change sent %d bytes", len(s))
	}
	if s := show(townSquare, "Time 57:59", 0); strings.Contains(s, "a=t,") || !strings.Contains(s, "a=p,") {
		t.Fatalf("restoring focus should reuse the earlier image")
	}
	term.WriteString(cache.reset())
	if len(store.Images()) != 0 {
		t.Fatal("left images after close")
	}
}

func TestKittySceneEviction(t *testing.T) {
	term, store := newSceneTerminal(80, 25)
	var cache sceneCache
	scene := rip.New(nil)
	for i := range 13 {
		scene.Pix[0] = byte(i % 12)
		out, err := cache.present(scene.Display(nil, false), 80, 25)
		if err != nil {
			t.Fatal(err)
		}
		term.WriteString(out)
		if store.Errors() != 0 || len(store.Placements(false)) != 1 || store.Bytes() > 8<<20 {
			t.Fatalf("bad RIP cache state at %d", i)
		}
		if i == 12 && !strings.Contains(out, "a=t,") {
			t.Fatal("oldest RIP image wasn't reloaded after eviction")
		}
	}
}

func TestKittySceneInvalidation(t *testing.T) {
	var buf bytes.Buffer
	ctx := door.Local("Rowan")
	ctx.Terminal.Cols, ctx.Terminal.Rows = 80, 25
	sess, err := door.Open(ctx, strings.NewReader(""), &buf, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	g.illustrated = true
	g.showLocation(townSquare)
	check := func(count int) {
		t.Helper()
		g.con.Flush()
		if n := strings.Count(buf.String(), "a=t,"); n != count {
			t.Fatalf("got %d uploads, want %d", n, count)
		}
		buf.Reset()
	}
	check(3)
	check(0)
	g.con.Raw("\x1b[2J")
	check(3)
	g.con.pending = []door.Key{'\f', 'i'}
	if _, ok := g.con.nextEvent(); ok {
		t.Fatal("Ctrl-L became a game input")
	}
	check(3)
	if k, ok := g.con.nextEvent(); !ok || k != 'i' {
		t.Fatal("lost next key")
	}
	sess.Ctx.Terminal.Cols, sess.Ctx.Terminal.Rows = 83, 29
	check(1) // Odd geometry cannot align all edges. Use one scaled image.
	done := g.openViewport(true)
	if g.images.bank.Stored() != 0 {
		t.Fatal("viewport still holds images")
	}
	done()
	check(1)
	g.closeKitty()
	if g.images.bank.Stored() != 0 {
		t.Fatal("close still holds images")
	}
}
