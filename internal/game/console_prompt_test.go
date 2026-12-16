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
