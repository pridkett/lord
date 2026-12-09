package game

import (
	"fmt"
	"strings"
	"testing"
)

func TestLaunchAccountPersists(t *testing.T) {
	dir := t.TempDir()
	boards := []string{
		strings.Repeat("a", 47),
		strings.Repeat("b", 48),
		strings.Repeat("c", 50) + "east",
		strings.Repeat("c", 50) + "west",
		strings.Repeat("é", 25),
	}
	for i, board := range boards {
		name := fmt.Sprintf("Warrior %d", i)
		g := New(dir, nil)
		g.Ctx.BoardID, g.Ctx.PlayerID, g.Ctx.Alias = board, 7, "Old alias"
		if result := g.registerWarrior(name, "F", 2); result != registrationCreated {
			t.Fatalf("registration %d: %v", i, result)
		}
		g.onExit()
		g.pfile.Close()
		g.statefile.Close()

		reopened := New(dir, nil)
		reopened.Ctx = g.Ctx
		reopened.Ctx.Alias = "New alias"
		p := reopened.findAccount()
		if p == nil || p.Record != i || p.Name != name {
			t.Fatalf("login %d: %+v", i, p)
		}
		key := reopened.Ctx.PlayerKey()
		if (len(key) <= 50 && p.RealName != key) || len(p.RealName) > 50 {
			t.Fatalf("invalid stored account for %q: %q", key, p.RealName)
		}
		if result := reopened.registerWarrior("Other name", "M", 1); result != registrationAccountTaken {
			t.Fatalf("repeat registration %d: %v", i, result)
		}
		reopened.pfile.Close()
		reopened.statefile.Close()
	}
}
