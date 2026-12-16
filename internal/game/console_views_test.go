package game

import (
	"encoding/json"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/pridkett/doorgames-common/door"
)

func TestFightViewFollowsDisplayedChoices(t *testing.T) {
	run := func(blocked bool) string {
		t.Helper()
		var prompts []string
		var views []FightView
		sess, err := door.Open(door.Local("Reader"), strings.NewReader("HYA"), io.Discard, door.Options{
			SetConsolePrompt: func(p string) { prompts = append(prompts, p) },
			SetConsoleDetails: func(d door.ConsoleDetails) {
				views = append(views, d.State.(FightView))
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer sess.Close()
		g := New(t.TempDir(), sess)
		g.PlainConsole = true
		g.rng = rand.New(rand.NewPCG(42, 123))
		g.player = &Player{Name: "Wren", HP: 20, HPMax: 35, Str: 20, LevelW: 2, SkillM: 3, FairyLore: true}
		op := &Player{Name: "`0Wolf", HP: 1, HPMax: 100, Str: 1, RealName: "other-board:1", Gold: 34567, IsArena: blocked}
		if blocked {
			op.Gold, op.HPMax, op.RealName = 11, 44, "secret"
		}
		g.battle(op, false, blocked)
		if !slices.Equal(prompts, []string{"fight", "yes_no", "fight"}) || len(views) != 2 {
			t.Fatalf("prompts %q, views %+v", prompts, views)
		}
		v := views[0]
		if v.Opponent != "Wolf" || v.OpponentHP != 1 || v.HP != 20 ||
			v.Key("run") != "R" || v.Key("attack") != "A" || v.Key("stats") != "S" ||
			v.Key("heal") != "H" || v.Key("death_knight") != "D" || v.Key("mystical") != "" ||
			len(v.Choices) != 5 || v.Choices[4].Uses != 2 {
			t.Fatalf("first fight: %+v", v)
		}
		if views[1].Key("heal") != "" || views[1].HP != 35 {
			t.Fatalf("after healing: %+v", views[1])
		}
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if free, restricted := run(false), run(true); free != restricted {
		t.Fatalf("hidden rules or rewards changed the visible decision: %s vs %s", free, restricted)
	}
}
