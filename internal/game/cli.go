package game

import (
	"errors"
	"io/fs"
	"os"
)

// LoadSettings is cmdline(): lord.ini, then the -P/-M overrides.
func (g *Game) LoadSettings(prefix, menu string) {
	if prefix != "" {
		g.Settings.GamePrefix = prefix
	}
	if menu != "" {
		g.Settings.MenuDir = menu
	}
	g.readINI()
	if prefix != "" {
		g.Settings.GamePrefix = prefix
	}
	if menu != "" {
		g.Settings.MenuDir = menu
	}
}

// Reset is cmdline()'s RESET: delete state.bin and player.bin.
func (g *Game) Reset() error {
	for _, name := range []string{"state.bin", "player.bin"} {
		if err := os.Remove(g.gamedir(name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}
