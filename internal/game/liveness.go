package game

import (
	"syscall"
)

// DIFF: Afterbaud ends a door with SIGKILL when the caller disconnects, so
// lord.js's exit handler (player.on_now = false) never runs and the warrior
// would stay "online" until someone else happened to play on the same node
// (SafeNode).  Each session therefore holds an OS lock on its player's byte
// of online.lck; the kernel drops it when the process dies, and every new
// session clears on_now for warriors whose byte nobody holds.

// holdOnline takes the liveness lock for the current player until exit.
func (g *Game) holdOnline(record int) bool {
	if g.remote != nil {
		g.remote.ok("SetPlayer " + itoa(record))
		return true
	}
	f, err := openRanges(g.gamedir("online.lck"))
	if err != nil {
		panic(err)
	}
	if err := f.try(int64(record), 1); err != nil {
		f.release()
		if err == syscall.EACCES || err == syscall.EAGAIN {
			return false
		}
		panic(err)
	}
	g.online, g.onlineSlot = f, int64(record)
	return true
}

// sweepOffline clears on_now for warriors with no live session.
func (g *Game) sweepOffline() {
	if g.remote != nil {
		return
	}
	f, err := openRanges(g.gamedir("online.lck"))
	if err != nil {
		return
	}
	defer f.release()
	for i, p := range g.allPlayers() {
		if !p.OnNow || (g.player != nil && i == g.player.Record) {
			continue
		}
		// Reserve the byte while clearing stale presence. Login also checks it
		// before updating the player, so a successful login cannot be erased.
		if f.try(int64(i), 1) != nil {
			continue
		}
		func() {
			defer f.unlock(int64(i))
			p.Lock()
			defer p.UnLock()
			p.ReLoad()
			p.OnNow = false
			p.Put()
		}()
	}
}
