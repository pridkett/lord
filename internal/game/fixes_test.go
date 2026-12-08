package game

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Tests for lord.js bugs the port fixes (// DIFF:).

// keySession is a game on a fresh world whose caller presses keys, then
// Enter forever.
func keySession(t *testing.T, keys string) (*Game, func()) {
	t.Helper()
	term := newFakeTerm(false)
	term.reply(keys + strings.Repeat("\r", 200))
	return detectSession(t, term)
}

func newPlayer(t *testing.T, g *Game, name, sex string, level int64) *Player {
	t.Helper()
	p := g.playerNew(false)
	if p == nil {
		t.Fatal("playerNew failed")
	}
	p.Name, p.Sex, p.Level, p.Exp = name, sex, level, 100
	p.Put()
	return p
}

// A log entry made while the log mutex is already held (daily maintenance
// run from log_line) must not wait for itself.
func TestLogLineNested(t *testing.T) {
	g, done := keySession(t, "")
	defer done()
	g.player = newPlayer(t, g, "Ann", "F", 1)
	f := g.gamedir("lognow.lrd")
	g.fmutex(f)
	ok := make(chan struct{})
	go func() {
		g.logLine("`2  nested entry")
		close(ok)
	}()
	select {
	case <-ok:
	case <-time.After(5 * time.Second):
		t.Fatal("logLine waited on its own mutex")
	}
	if g.mutexes[f+".lock"] == nil {
		t.Fatal("nested logLine released the outer lock")
	}
	b, _ := os.ReadFile(f)
	if !strings.Contains(string(b), "nested entry") {
		t.Fatal("entry not logged")
	}
	g.rfmutex(f)
}

// lord.js hung for 15 seconds and failed when the first log entry of a day
// with no lognow.lrd ran maintenance that logs a marriage event.
func TestLogLineRunsMaintenance(t *testing.T) {
	g, done := keySession(t, "")
	defer done()
	g.player = newPlayer(t, g, "Ann", "F", 1)
	husband := newPlayer(t, g, "Ben", "M", 1)
	g.getState(true)
	g.state.MarriedToViolet = int64(husband.Record)
	g.putState()
	ok := make(chan struct{})
	go func() {
		g.logLine("`2  first entry")
		close(ok)
	}()
	select {
	case <-ok:
	case <-time.After(5 * time.Second):
		t.Fatal("logLine hung in daily maintenance")
	}
	b, _ := os.ReadFile(g.gamedir("lognow.lrd"))
	if !strings.Contains(string(b), "Daily Happenings") || !strings.Contains(string(b), "first entry") {
		t.Fatalf("log incomplete:\n%s", b)
	}
}

// The first day's log now keeps the state lock through maintenance (lord.js
// dropped it early); it must still release every lock and save log_date.
func TestCreateLogFirstDay(t *testing.T) {
	g, done := keySession(t, "")
	defer done()
	g.player = newPlayer(t, g, "Ann", "F", 1)
	g.createLog(false)
	if fileExists(g.gamedir("state.bin.lock")) || fileExists(g.gamedir("lognow.lrd.lock")) {
		t.Fatal("createLog left a lock behind")
	}
	g.getState(false)
	if g.state.LogDate != g.tday() {
		t.Fatalf("log_date = %d, want %d", g.state.LogDate, g.tday())
	}
}

// Sleeping with someone of level 30 sends 1500 experience, not "1,500"
// (which the receiver read as 1).
func TestSleepMailExperience(t *testing.T) {
	g, done := keySession(t, "S")
	defer done()
	me := newPlayer(t, g, "Ann", "F", 30)
	them := newPlayer(t, g, "Ben", "M", 30)
	g.player = me
	g.sleepMail(int64(them.Record))
	b, err := os.ReadFile(g.gamedir("mail" + itoa(them.Record) + ".lrd"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "`E1500\r\n") && !strings.Contains(string(b), "`E1500\n") {
		t.Fatalf("mail has no `E1500 line:\n%s", b)
	}
}

// Saying yes to someone who has married another leaves you unmarried.
func TestMarryMailSnubbed(t *testing.T) {
	g, done := keySession(t, "S")
	defer done()
	me := newPlayer(t, g, "Ann", "F", 5)
	proposer := newPlayer(t, g, "Ben", "M", 5)
	other := newPlayer(t, g, "Cat", "F", 5)
	proposer.MarriedTo = int64(other.Record)
	proposer.Put()
	g.player = me
	g.marryMail(int64(proposer.Record))
	if me.MarriedTo != -1 {
		t.Fatalf("married_to = %d, want -1", me.MarriedTo)
	}
}
