package game

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestPlayerWordReplacement(t *testing.T) {
	for _, configured := range []bool{false, true} {
		raw := "`9MIST misty, m`3uD`c."
		g := documentTestGame(t, "A"+raw+"\r"+raw+"\r\r", io.Discard)
		if configured {
			data, err := os.ReadFile("testdata/BADWORDS.DAT")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(g.gamedir("BADWORDS.DAT"), data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		g.loadWordReplacements()
		g.player = &Player{Name: "Sender", Record: 0}
		g.converse(false)
		g.writeMail(1, false)
		want := "`9MIST misty, m`3uD."
		if configured {
			want = "`9fog misty, `2sand`3."
		}
		for _, file := range []string{"bar.lrd", "mail1.lrd"} {
			lines, ok := readLines(g.gamedir(file))
			if !ok || !strings.Contains(strings.Join(lines, "\n"), want) {
				t.Errorf("configured=%t: %s missing %q in %q", configured, file, want, lines)
			}
		}
	}
}
