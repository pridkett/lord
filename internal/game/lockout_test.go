package game

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestLoginLockout(t *testing.T) {
	t.Setenv("RENEGADE_LORD_GRAPHICS", "ansi")
	for _, tc := range []struct {
		name, data, alias string
		present, denied   bool
	}{
		{"absent", "", "Raven Smith", false, false},
		{"empty", "", "Raven Smith", true, false},
		{"matching", "******* Lockout list *******\r\nRaven Smith\r\n", "rAVEN Smith", true, true},
		{"distinct", "Raven Smith\r\n", "Raven Smith II", true, false},
		{"CP437", "Ren\x82 Bard\r\n", "René Bard", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			g := documentTestGame(t, "\rQ", &out)
			g.Ctx.Alias = tc.alias
			if tc.present {
				if err := os.WriteFile(g.gamedir("LOCKOUT.DAT"), []byte(tc.data), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.denied {
				if err := writeLines(g.gamedir("LOCKOUT.TXT"), "Access denied by this realm."); err != nil {
					t.Fatal(err)
				}
			}
			if code, err := g.Run(); code != 0 || err != nil {
				t.Fatalf("exit %d: %v", code, err)
			}
			if strings.Contains(out.String(), "Access denied by this realm.") != tc.denied ||
				strings.Contains(out.String(), "Your choice, warrior?") == tc.denied {
				t.Fatal("login did not show the expected title or denial")
			}
			if tc.denied && (g.player != nil || fileExists(g.gamedir("online.lck")) || fileExists(g.gamedir("player.bin"))) {
				t.Fatal("login denial created player or online state")
			}
		})
	}
}
