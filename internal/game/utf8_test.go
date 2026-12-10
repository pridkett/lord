package game

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/pridkett/bbs-common/cells"
)

// registerTyped types name at the alias prompt's line editor and registers
// the warrior, then closes the world.
func registerTyped(t *testing.T, name string) string {
	t.Helper()
	g := documentTestGame(t, name+"\r", io.Discard)
	g.Ctx.BoardID, g.Ctx.PlayerID = "board", 7
	typed := g.consoleGetstr(GetStrOpts{Len: 20})
	if result := g.registerWarrior(typed, "F", 2); result != registrationCreated {
		t.Fatalf("registration: %v", result)
	}
	g.onExit()
	g.statefile.Close()
	return g.gamedir("")
}

func TestTypedNonASCIINameIsSavedAndReloaded(t *testing.T) {
	dir := registerTyped(t, "Zoë Ørsted")
	raw, err := os.ReadFile(dir + "/player.bin")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("Zoë Ørsted\x00")) {
		t.Fatal("player.bin does not hold the name as UTF-8")
	}
	reopened := New(dir, nil)
	if players := reopened.allPlayers(); len(players) != 1 || players[0].Name != "Zoë Ørsted" {
		t.Fatalf("reloaded players: %+v", players)
	}
}

func TestLegacyCP437RecordFieldLoads(t *testing.T) {
	dir := registerTyped(t, "Rene Bard")
	path := dir + "/player.bin"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A world written before the move to UTF-8 stores é as CP437 0x82.
	raw = bytes.Replace(raw, []byte("Rene Bard"), []byte("Ren\x82 Bard"), 1)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	g := New(dir, nil)
	players := g.allPlayers()
	if len(players) != 1 || players[0].Name != "René Bard" {
		t.Fatalf("legacy name loaded as %+v", players)
	}
	// Saving it again writes UTF-8.
	g.player = players[0]
	g.player.Put()
	raw, _ = os.ReadFile(path)
	if !bytes.Contains(raw, []byte("René Bard\x00")) {
		t.Fatal("re-saved name is not UTF-8")
	}
}

func TestRankingsAlignNonASCIINames(t *testing.T) {
	g := documentTestGame(t, "", io.Discard)
	g.Ctx.BoardID = "board"
	for i, name := range []string{"Zoë Ørsted", "Ravenhurst"} {
		g.Ctx.PlayerID = int64(i + 1)
		if result := g.registerWarrior(name, "F", 2); result != registrationCreated {
			t.Fatalf("registration %q: %v", name, result)
		}
	}
	fname := g.gamedir("rankings.lrd")
	g.generateRankings(fname, true, false, false)
	lines, _ := readLines(fname)
	var rows []string
	for _, l := range lines {
		for _, name := range []string{"Zoë Ørsted", "Ravenhurst"} {
			if strings.Contains(l, name) {
				rows = append(rows, strings.Replace(dispStr(l), name, "NAME", 1))
			}
		}
	}
	if len(rows) != 2 || rows[0] != rows[1] {
		t.Fatalf("ranking rows differ after the name:\n%q\n%q", rows[0], rows[len(rows)-1])
	}
	if got := spacePad("`0Zoë", 6); dispLen(got) != 6 || cells.Width(dispStr(got)) != 6 {
		t.Fatalf("spacePad = %q", got)
	}
}
