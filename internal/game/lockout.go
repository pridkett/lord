package game

import (
	"errors"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// checkLockout uses the BBS caller's name, available before warrior lookup.
// LORD 4.07 ships a CRLF list with an asterisk-prefixed heading.
func (g *Game) checkLockout() {
	path := g.gamedir("LOCKOUT.DAT")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		g.fatalf("Unable to read %s: %v", path, err)
	}
	if !utf8.Valid(data) {
		data, _ = charmap.CodePage437.NewDecoder().Bytes(data)
	}
	data = []byte(strings.TrimPrefix(string(data), "\uFEFF"))
	caller := strings.TrimSpace(g.Ctx.Alias)
	for _, line := range splitLines(data) {
		name := strings.TrimSpace(line)
		if name == "" || name[0] == '*' || name[0] == ';' || !strings.EqualFold(name, caller) {
			continue
		}
		message := g.gamedir("LOCKOUT.TXT")
		if fileExists(message) {
			g.displayFile(message, false, false)
		} else {
			g.sln("  Your BBS account has been locked out of this LORD realm.")
		}
		g.exit(0)
	}
}
