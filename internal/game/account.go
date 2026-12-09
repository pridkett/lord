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
