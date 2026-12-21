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

func TestNestedActivityPrompts(t *testing.T) {
	var prompts []string
	sess, err := door.Open(door.Local("Reader"), strings.NewReader("RG\rAGreat!\rYHello!\rHYR"), io.Discard, door.Options{
		SetConsolePrompt: func(p string) {
			if len(prompts) == 0 || p != prompts[len(prompts)-1] {
				prompts = append(prompts, p)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	defer g.Close()
	g.PlainConsole = true
	g.buildTxtIndex()
	g.player = &Player{Name: "Wren", Level: 2, Sex: "F", Cha: 10}
	g.morechk = false
	g.singleSeth()
	g.forestTradeHorses()
	g.converse(false)
	g.customSaying()
	g.morechk = true
	g.curlinenum = g.con.Rows - 3
	g.turgons()
	want := []string{"flirt", "horse_dealer", "more", "conversation", "conversation_add", "yes_no", "press_quote", "press_mood", "yes_no", "training"}
	if !slices.Equal(prompts, want) {
		t.Fatalf("prompts %v", prompts)
	}
}

func TestQuestPrompts(t *testing.T) {
	var prompts []string
	sess, err := door.Open(door.Local("Reader"), strings.NewReader("\r\r\rsC"+strings.Repeat("\r", 20)), io.Discard, door.Options{
		SetConsolePrompt: func(p string) { prompts = append(prompts, p) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	defer g.Close()
	g.buildTxtIndex()
	g.createLog(false)
	g.player = newPlayer(t, g, "Robin", "M", 1)
	g.whichCastle = 2
	g.morechk = false
	g.forestRescueThePrincess()
	want := []string{"more", "more", "more", "quest_choice", "castle_choice", "more", "more"}
	if len(prompts) < len(want) || !slices.Equal(prompts[:len(want)], want) {
		t.Fatal(prompts)
	}
}

func TestCaveReaderAndAnnouncementPrompts(t *testing.T) {
	var prompts []string
	var out strings.Builder
	keys := "\rI\r\rA\r\rN" + "YHello\r\r"
	sess, err := door.Open(door.Local("Reader"), strings.NewReader(keys), &out, door.Options{
		SetConsolePrompt: func(p string) { prompts = append(prompts, p) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	g := New(t.TempDir(), sess)
	defer g.Close()
	g.PlainConsole = true
	g.buildTxtIndex()
	g.createLog(false)
	g.player = newPlayer(t, g, "Robin", "M", 1)
	g.morechk = false
	g.forestCreepyEvent()
	g.showLordLines(make([]string, g.con.Rows), false, true)
	if !g.announce() {
		t.Fatal("announcement cancelled")
	}
	g.con.Flush()
	want := []string{"cave_more", "cave_choice", "cave_more", "cave_more", "cave_choice", "cave_more", "cave_more", "mail_more", "yes_no"}
	for range "Hello\r\r" {
		want = append(want, "announcement_line")
	}
	if !slices.Equal(prompts, want) {
		t.Fatal(prompts)
	}
	for _, word := range []string{"eerie howl", "inside the damp cave", "Max 75 characters"} {
		if !strings.Contains(out.String(), word) {
			t.Errorf("missing %q", word)
		}
	}
	if !strings.Contains(strings.Join(g.textSection("RDI"), "\n"), "The Red Dragon Inn") {
		t.Error("unexpected inn name")
	}
}
