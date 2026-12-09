package rip

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/pridkett/lord/internal/assets"
)

func TestPlanarIcon(t *testing.T) {
	// A nine-pixel row crosses a byte boundary in each of four planes.
	data := []byte{8, 0, 0, 0, 0x80, 0x80, 0x40, 0, 0x20, 0, 0x10, 0x80}
	ic := decodeIcon(data, make(color.Palette, 16))
	if ic == nil || !bytes.Equal(ic.Pix, []byte{8, 4, 2, 1, 0, 0, 0, 0, 9}) {
		t.Fatalf("decoded %v", ic)
	}
	for _, bad := range [][]byte{data[:3], data[:11], {0xff, 0xff, 0xff, 0xff}} {
		if decodeIcon(bad, nil) != nil {
			t.Fatal("accepted malformed icon")
		}
	}
}

func TestSceneOverlayAndActions(t *testing.T) {
	calls := 0
	r := New(func(name string) ([]byte, error) {
		if name != "TILE.ICN" {
			t.Fatalf("unexpected icon %q", name)
		}
		calls++
		return []byte{0, 0, 0, 0, 0, 0, 0, 128}, nil
	})
	r.Draw([]string{"!|1K|*|1I000000100tile|1P0101000|a011R"})
	if r.ColorIndexAt(0, 0) != 1 || r.ColorIndexAt(1, 1) != 1 || r.Palette[1] != ega(63) {
		t.Fatal("clipboard or palette update failed")
	}
	r.Draw([]string{"!|1I020200000TILE.ICN|1I000000000../TILE.ICN"})
	if calls != 1 || r.ColorIndexAt(2, 2) != 1 || r.ColorIndexAt(1, 1) != 1 {
		t.Fatal("overlay, icon cache or filename handling failed")
	}
	r.Draw([]string{"!|1B0000020QPE020F000F080700000F07000000",
		"!|1U000010100000<>Choose\\|some\\", "thing<>((::a@Attack,r@Run))"})
	if len(r.Actions) != 2 || r.Actions[0] != (Action{"Attack", "a"}) || r.Actions[1].Keys != "r" {
		t.Fatalf("actions %+v", r.Actions)
	}
	r.Draw([]string{"!|1K"})
	if len(r.Actions) != 0 {
		t.Fatal("stale overlay actions")
	}
}

func TestDistributionScenes(t *testing.T) {
	b, err := assets.Read("lordrip.lrd")
	if err != nil {
		t.Fatal(err)
	}
	scripts := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "@#")
	for _, script := range scripts[1:] {
		name, body, _ := strings.Cut(script, "\n")
		t.Run(name, func(t *testing.T) {
			r := New(assets.Read)
			r.Draw(strings.Split(body, "\n"))
			if r.Bounds() != image.Rect(0, 0, 640, 350) {
				t.Fatal(r.Bounds())
			}
			if name == "INTRO" || name == "MAIN" {
				seen := map[byte]bool{}
				for _, px := range r.Pix {
					seen[px] = true
				}
				if len(seen) < 12 {
					t.Fatalf("only %d image colors", len(seen))
				}
			}
			if name == "MAIN" {
				for _, a := range r.Actions {
					if a.Keys == "F" && a.Label == "Forest" {
						return
					}
				}
				t.Fatal("missing forest action")
			}
		})
	}
}

func TestPaintedMouseFields(t *testing.T) {
	file, err := assets.Read("lordrip.lrd")
	if err != nil {
		t.Fatal(err)
	}
	scenes := strings.Split(strings.ReplaceAll(string(file), "\r\n", "\n"), "@#")
	r := New(assets.Read)
	draw := func(name string) {
		t.Helper()
		for _, section := range scenes {
			n, body, _ := strings.Cut(section, "\n")
			if n == name {
				r.Draw(strings.Split(body, "\n"))
				return
			}
		}
		t.Fatalf("missing scene %s", name)
	}
	check := func(x, y int, want string) {
		t.Helper()
		var got []string
		for _, a := range r.ButtonsAt(image.Pt(x, y)) {
			got = append(got, a.Keys)
		}
		if s := strings.Join(got, ","); s != want {
			t.Fatalf("field at (%d,%d) = %q, want %q", x, y, s, want)
		}
	}
	draw("W2")
	check(145, 302, "t")
	check(320, 302, "y")
	check(485, 302, "c")
	check(238, 302, "")
	check(320, 100, "")
	draw("FOREST")
	check(510, 50, "1")
	check(603, 160, "2")
	check(525, 330, "3")
	draw("BATTLE")
	check(250, 286, "D,m,t")
	r.Draw([]string{"!|1K|1M00000020200000000a|1M00010110100000000b|1M00303040400000000a"}, map[string]string{"A": "Inspect", "B": "Open"})
	if len(r.Actions) != 2 {
		t.Fatalf("overlapping regions listed duplicate actions: %+v", r.Actions)
	}
	check(1, 1, "b")
	check(0, 0, "a")
	check(36, 36, "b")
	check(37, 36, "a")
	r.Draw([]string{"!|1K"})
	check(0, 0, "")
	check(250, 286, "")
	if len(r.Actions) != 0 {
		t.Fatalf("clear left actions: %+v", r.Actions)
	}
	r.Draw([]string{"!|1M00000020200000000^M|*"})
	check(1, 1, "")
}
