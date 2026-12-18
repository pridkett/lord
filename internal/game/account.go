package game

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

// playerAccount stores the launch identity in the existing 50-byte field.
// Every literal launch key contains a colon. Encoded keys use a distinct
// namespace, including when a literal key takes all 50 bytes.
func playerAccount(key string) string {
	if len(key) <= 50 && !strings.ContainsRune(key, 0) {
		return key
	}
	digest := sha256.Sum256([]byte(key))
	return "sha256-" + base64.RawURLEncoding.EncodeToString(digest[:])
}

func (g *Game) findAccount() *Player {
	key := playerAccount(g.Ctx.PlayerKey())
	for _, p := range g.allPlayers() {
		if p.Name != "X" && p.Name != "" && p.RealName == key && (p.remote == nil || p.remoteOwned) {
			return p
		}
	}
	return nil
}

// AdviceStats contains only the caller's own gameplay counters.
type AdviceStats struct {
	Gold   int64 `json:"gold"`
	Bank   int64 `json:"bank"`
	XP     int64 `json:"xp"`
	Level  int64 `json:"level"`
	HP     int64 `json:"hp"`
	MaxHP  int64 `json:"max_hp"`
	Fights int64 `json:"forest_fights"`
}

func (p *Player) adviceStats() AdviceStats {
	return AdviceStats{p.Gold, p.Bank, p.Exp, p.Level, p.HP, p.HPMax, p.ForestFights}
}

// SavedStats reads without opening a game session or triggering maintenance.
func (g *Game) SavedStats(key string) (AdviceStats, bool) {
	path := g.gamedir("player.bin")
	account := playerAccount(key)
	for i := 0; ; i++ {
		p, n, err := readRecordAt[Player](path, i)
		if err != nil {
			break
		}
		if p.Name != "" && p.Name != "X" && p.RealName == account {
			return p.adviceStats(), true
		}
		if i+1 >= n {
			break
		}
	}
	return AdviceStats{}, false
}
