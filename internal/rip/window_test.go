package rip

import (
	"bytes"
	"image"
	"strings"
	"testing"

	"github.com/pridkett/lord/internal/assets"
)

func TestFramedGameText(t *testing.T) {
	file, err := assets.Read("lordrip.lrd")
	if err != nil {
		t.Fatal(err)
	}
	scenes := strings.Split(strings.ReplaceAll(string(file), "\r\n", "\n"), "@#")
	for _, tc := range []struct {
		name, text string
		bounds     image.Rectangle
	}{
		{"W1", "Warriors in the Realm Now\r\n  Rowan                 Arrived At             04:27", image.Rect(24, 24, 616, 232)},
		{"W2", "The Daily Happenings....\r\n  The town crier rings the bell.", image.Rect(24, 24, 616, 240)},
		{"W4", "Joining The Game\r\n  Your choice? [Y] :", image.Rect(24, 16, 616, 232)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := New(assets.Read)
			for _, s := range scenes {
				name, body, _ := strings.Cut(s, "\n")
				if name == tc.name {
					r.Draw(strings.Split(body, "\n"))
					break
				}
			}
			if r.Window.Bounds != tc.bounds {
				t.Fatalf("window %v, want %v", r.Window.Bounds, tc.bounds)
			}
			before := bytes.Clone(r.Pix)
			r.WriteText(tc.text, 10)
			ink := 0
			for i, c := range r.Pix {
				if !image.Pt(i%Width, i/Width).In(tc.bounds) && c != before[i] {
					t.Fatal("text leaked outside scene window")
				}
				if c == 26 {
					ink++
				}
			}
			if ink < 50 {
				t.Fatalf("missing text in frame: %d ink pixels", ink)
			}
			original := r.Display(nil, false)
			if len(r.Actions) == 0 || bytes.Equal(original.Pix, r.Display(&ActionMenu{Choices: r.Actions}, false).Pix) {
				t.Fatal("missing action overlay")
			}
			if !bytes.Equal(original.Pix, r.Display(nil, false).Pix) {
				t.Fatal("overlay changed scene")
			}
		})
	}
}

func TestWindowScrollAndEditing(t *testing.T) {
	r := New(assets.Read)
	r.Draw([]string{"!|w0101020210"}) // two columns and two rows, with wrap
	r.WriteText("AB\r\nCD", 15)
	first := bytes.Clone(r.Pix)
	r.WriteText("E", 15)
	if r.Window.Cursor != image.Pt(1, 1) {
		t.Fatal(r.Window.Cursor)
	}
	for y := 8; y < 16; y++ {
		if !bytes.Equal(r.Pix[y*Width+8:y*Width+24], first[(y+8)*Width+8:(y+8)*Width+24]) {
			t.Fatal("scroll damaged the retained row")
		}
	}
	r.Draw([]string{"!|w0101020200"}) // wrap flag alone preserves cursor
	if r.Window.Cursor != image.Pt(1, 1) {
		t.Fatal("cursor reset")
	}
	r.MoveCursor(0, 0)
	r.ClearText(0, true)
	if r.ColorIndexAt(8, 8) != 16 {
		t.Fatal("erase line")
	}
	r.WriteText("XYZ", 15)
	if r.ColorIndexAt(24, 8) != 0 {
		t.Fatal("unwrapped line crossed its border")
	}
	r.Draw([]string{"!|w0000000000"})
	saved := bytes.Clone(r.Pix)
	r.WriteText("ignored", 10)
	if !bytes.Equal(saved, r.Pix) {
		t.Fatal("disabled RIP window accepted text")
	}
}

func TestBitmapLabelContrast(t *testing.T) {
	r := New(assets.Read)
	r.Draw([]string{"!|1B3W0E020QPE020F000F080700000F0700003W|1U727U00000000<>Continue<> "})
	// The original requests white on light grey with a dark shadow.
	// Check actual lettering inside the button, excluding the bevel.
	b := image.Rect(254, 282, 348, 296)
	dark := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if r.ColorIndexAt(x, y) == 16 {
				dark++
			}
		}
	}
	if dark < 40 {
		t.Fatalf("only %d contrasting label pixels", dark)
	}
}
