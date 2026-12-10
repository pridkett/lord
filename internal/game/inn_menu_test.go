package game

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestInnHotspotsMatchBundledCommands(t *testing.T) {
	g := documentTestGame(t, "", io.Discard)
	for _, sex := range []string{"M", "F"} {
		t.Run(sex, func(t *testing.T) {
			g.player = &Player{Name: "Caller", Sex: sex}
			menu := g.innMenu()
			for _, spot := range menu.Artwork.Hotspots {
				// The artwork's glyphs are one cell wide: columns are characters.
				row := []rune(menu.Artwork.Rows[spot.Bounds.Min.Y-1].String())
				start, end := spot.Bounds.Min.X-1, spot.Bounds.Max.X-1
				shortcut := fmt.Sprintf("(%c)", spot.Key)
				if end > len(row) || !strings.HasPrefix(string(row[start:end]), shortcut) {
					t.Errorf("%q does not cover its full label in row %q", shortcut, string(row))
				}
			}
		})
	}
}
