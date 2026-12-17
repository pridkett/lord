package game

import (
	"encoding/json"
	"os"
)

// writeSessionSummary sends the final snapshot to a BBS that provided a
// result file for this launch. Standalone and older hosts need no report.
func (g *Game) writeSessionSummary() {
	path := boardSetting("LORD_RESULT")
	p := g.player
	if path == "" || !g.onExitArmed || p == nil || p.Level < 1 {
		return
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return
	}
	defer f.Close()
	_ = json.NewEncoder(f).Encode(struct {
		Version    int   `json:"version"`
		Battles    int   `json:"battles"`
		ForestLeft int64 `json:"forest_left"`
		PlayerLeft int64 `json:"player_left"`
		Level      int64 `json:"level"`
		XP         int64 `json:"xp"`
		Gold       int64 `json:"gold"`
		Bank       int64 `json:"bank"`
	}{
		Version: 1, Battles: g.battles,
		ForestLeft: max(0, p.ForestFights), PlayerLeft: max(0, p.PvPFights),
		Level: p.Level, XP: max(0, p.Exp), Gold: max(0, p.Gold), Bank: max(0, p.Bank),
	})
}

func boardSetting(key string) string {
	if value, ok := os.LookupEnv("AFTERBAUD_" + key); ok {
		return value
	}
	return os.Getenv("RENEGADE_" + key)
}
