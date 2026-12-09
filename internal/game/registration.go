package game

import (
	"os"
	"syscall"
)

type registrationResult int

const (
	registrationCreated registrationResult = iota
	registrationNameTaken
	registrationAccountTaken
	registrationFull
)

// registerWarrior serializes validation and record creation across door
// processes. Keep the lock file in place so each caller locks the same inode.
func (g *Game) registerWarrior(name, sex string, class int64) registrationResult {
	f, err := os.OpenFile(g.gamedir("registration.lck"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	fd := int(f.Fd())
	for {
		err := syscall.Flock(fd, syscall.LOCK_EX)
		if err == nil {
			break
		}
		if err != syscall.EINTR {
			panic(err)
		}
	}

	key := playerAccount(g.Ctx.PlayerKey())
	if g.remote != nil {
		return g.registerRemoteWarrior(name, key, sex, class)
	}
	g.pfileInit()

	// Daily maintenance takes the state mutex before touching player records.
	g.getState(true)
	defer g.rfmutex(g.statefile.Name())

	length := g.playerLength()
	slot := length
	nameTaken := false
	displayName := dispStr(name)
	for i := 0; i < length; i++ {
		p := g.playerGet(int64(i))
		if p.Name == "X" {
			slot = min(slot, i)
			continue
		}
		if p.RealName == key {
			return registrationAccountTaken
		}
		nameTaken = nameTaken || dispStr(p.Name) == displayName
	}
	if nameTaken {
		return registrationNameTaken
	}
	if slot == length && length > 147 {
		return registrationFull
	}

	g.pfile.Lock(slot, -1)
	defer g.pfile.UnLock(slot)
	p := &Player{Record: slot, pf: g.pfile}
	p.ReInit()
	p.Name, p.RealName, p.Sex, p.Clss = name, key, sex, class
	if g.Settings.ResDays <= 0 {
		p.Gone = -1
	}

	// Clear anything left by a deleted warrior before publishing the record.
	g.killmail(slot)
	fileRemove(g.gamedir("out" + itoa(slot) + ".lrd"))
	if g.state.MarriedToSeth == int64(slot) {
		g.state.MarriedToSeth = -1
	}
	if g.state.MarriedToViolet == int64(slot) {
		g.state.MarriedToViolet = -1
	}
	g.state.Put()

	if !g.holdOnline(slot) {
		g.fatalf("Warrior slot %d is still in use", slot)
	}
	p.OnNow = true
	p.Put()
	g.player = p
	g.onExitArmed = true
	return registrationCreated
}
