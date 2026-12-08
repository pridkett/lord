package game

import (
	"testing"

	"github.com/pridkett/lord/internal/rip"
)

func TestIllustratedLocationArt(t *testing.T) {
	scene := rip.NewIllustration()
	for _, place := range []illustratedLocation{
		realmGate, recruit, townSquare, forestPath, forestFight, dragonLair,
		redDragonInn, weaponsmith, armourer, bankVault, healersHut, trainingYard,
		chronicle, correspond, warriorFolio, darkTavern, cardTable, memorial,
	} {
		if err := scene.SetLocation(place.art, place.section, place.title); err != nil {
			t.Fatalf("%s: %v", place.title, err)
		}
		frame := scene.Display(nil, false, "HP 12/20", "Gold 300", 60)
		if got := frame.Bounds().Dy(); got != rip.IllustratedHeight {
			t.Fatalf("%s: frame height = %d", place.title, got)
		}
	}
}

func TestIllustratedPromptConsumesOnlyItsOwnClicks(t *testing.T) {
	term := newFakeTerm(false)
	g, done := detectSession(t, term)
	defer done()
	g.illustrated = true
	g.showLocation(realmGate)
	defer g.closeKitty()

	term.mu.Lock()
	// First button at the default 80x24 profile, followed by an unrelated key.
	term.reply("\x1b[<0;10;24MX")
	term.mu.Unlock()

	if got := g.getkey(command("E", "Enter the realm")); got != "E" {
		t.Fatalf("click yielded %q", got)
	}
	if got := g.getkey(); got != "X" {
		t.Fatalf("next prompt yielded %q", got)
	}
	if len(g.illustration.Choices) != 0 {
		t.Fatal("previous prompt left its choices active")
	}
}
