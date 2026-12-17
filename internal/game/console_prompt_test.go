package game

import (
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/pridkett/doorgames-common/door"
)

func TestConsoleShopPrompts(t *testing.T) {
	var prompts []string
	// The B after selling dismisses MORE. It must not buy anything.
	sess, err := door.Open(door.Local("Reader"), strings.NewReader("SYBRRR"), io.Discard, door.Options{
		SetConsolePrompt: func(prompt string) { prompts = append(prompts, prompt) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	g.buildTxtIndex()
	g.player = &Player{Level: 1, Cha: 1, Str: 10, WeaponNum: 1, Weapon: "Stick", Expert: true}
	g.kingArthurs()
	g.abdulsArmour()
	g.forest()
	want := []string{"weapon_shop", "yes_no", "more", "weapon_shop", "armour_shop", "forest"}
	if !slices.Equal(prompts, want) || g.player.WeaponNum != 0 {
		t.Fatalf("prompts %q, weapon %d", prompts, g.player.WeaponNum)
	}
}

func TestConsoleBardPrompt(t *testing.T) {
	var prompts []string
	sess, err := door.Open(door.Local("Reader"), strings.NewReader("AR"), io.Discard, door.Options{
		SetConsolePrompt: func(prompt string) { prompts = append(prompts, prompt) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	g.buildTxtIndex()
	g.player = &Player{Level: 1, Sex: "M", SeenBard: true}
	g.talkToBard()
	if !slices.Equal(prompts, []string{"seth_able", "seth_able"}) {
		t.Fatalf("bard prompts %q", prompts)
	}
}

func TestTownServicePrompts(t *testing.T) {
	var prompts []string
	sess, err := door.Open(door.Local("Reader"), strings.NewReader("RD12\rRRRR"), io.Discard, door.Options{
		SetConsolePrompt: func(prompt string) { prompts = append(prompts, prompt) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	g.PlainConsole = true
	g.buildTxtIndex()
	g.player = &Player{Name: "Wren", Level: 2, Gold: 100, HP: 10, HPMax: 20, Sex: "M", Expert: true}
	g.healers()
	g.yeOldBank()
	g.turgons()
	g.talkWithBartender()
	g.slaughterOthers()
	want := []string{"healer", "bank", "deposit_amount", "deposit_amount", "deposit_amount", "bank", "training", "bartender", "slaughter"}
	if !slices.Equal(prompts, want) || g.player.Bank != 12 {
		t.Fatalf("prompts %q, balance %d", prompts, g.player.Bank)
	}
}
