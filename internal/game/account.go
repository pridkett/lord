package game

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"os"
	"reflect"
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

// SavedWarrior reads the caller's last local save without running login or
// daily maintenance. Share the record descriptor so we preserve seat locks.
func (g *Game) SavedWarrior(key string) (*Player, error) {
	if g.Settings.GameServer != "" || key == "" {
		return nil, nil
	}
	records, err := savedRecords[Player](g.gamedir("player.bin"))
	if err != nil {
		return nil, err
	}
	defer records.Close()
	account := playerAccount(key)
	for i := range records.Length() {
		if !records.Lock(i, 0) {
			continue
		}
		var p Player
		err := records.Read(i, &p)
		records.UnLock(i)
		if err != nil {
			return nil, err
		}
		if p.Name != "" && p.Name != "X" && p.RealName == account {
			return &p, nil
		}
	}
	return nil, nil
}

// AdviceStats contains only the caller's own gameplay counters.
type AdviceStats struct {
	AsOf          string `json:"as_of"`
	DayNotStarted bool   `json:"day_not_started"`
	Gold          int64  `json:"gold"`
	Bank          int64  `json:"bank"`
	XP            int64  `json:"xp"`
	Level         int64  `json:"level"`
	HP            int64  `json:"hp"`
	MaxHP         int64  `json:"max_hp"`
	Fights        int64  `json:"forest_fights"`
}

func (p *Player) adviceStats() AdviceStats {
	return AdviceStats{Gold: p.Gold, Bank: p.Bank, XP: p.Exp, Level: p.Level, HP: p.HP, MaxHP: p.HPMax, Fights: p.ForestFights}
}

// SavedStats reads without opening a game session or triggering maintenance.
func (g *Game) SavedStats(key string) (AdviceStats, bool) {
	p, err := g.SavedWarrior(key)
	if err != nil || p == nil {
		return AdviceStats{}, false
	}
	stats := p.adviceStats()
	stats.AsOf = "last_save"
	stats.DayNotStarted, err = g.DayNotStarted(p)
	return stats, err == nil
}

// savedRecords opens an existing file without creating or initializing it.
func savedRecords[T any](path string) (*RecordFile[T], error) {
	f, err := openRangeFile(path, os.O_RDWR)
	if err != nil {
		return nil, err
	}
	fields, n := parseRecFields(reflect.TypeFor[T]())
	return &RecordFile[T]{f: f, fields: fields, reclen: n, locks: map[int]bool{}}, nil
}

// DayNotStarted follows the login test for wakeUp, including the case
// where a different warrior already ran today's realm maintenance.
func (g *Game) DayNotStarted(p *Player) (bool, error) {
	records, err := savedRecords[State](g.gamedir("state.bin"))
	if os.IsNotExist(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	defer records.Close()
	var st State
	if !records.Lock(0, 0) {
		return false, errors.New("realm state is busy")
	}
	if err := records.Read(0, &st); err != nil {
		return false, err
	}
	return p.Time != g.entryDay(&st), nil
}
