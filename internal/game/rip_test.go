package game

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/assets"
	"github.com/pridkett/lord/internal/rip"
)

// fakeTerm is the terminal side of a session: it answers the cursor
// position request like any ANSI terminal and, when rip is set, the RIP
// query and SyncTERM's cache commands like SyncTERM.  Answers are queued
// for the input side (see keyFeeder).
type fakeTerm struct {
	rip bool

	mu      sync.Mutex
	replies []byte
	cache   map[string]string // icon -> md5
	stores  []string          // icons stored, in order
	state   int
	seq     []byte
}

func newFakeTerm(rip bool) *fakeTerm {
	return &fakeTerm{rip: rip, cache: map[string]string{}}
}

func (t *fakeTerm) reply(s string) { t.replies = append(t.replies, s...) }

// take returns queued answers.
func (t *fakeTerm) take() []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.replies
	t.replies = nil
	return r
}

const (
	ftText = iota
	ftEsc
	ftCSI
	ftAPC
	ftAPCEsc
)

func (t *fakeTerm) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range p {
		switch t.state {
		case ftText:
			if c == 0x1b {
				t.state = ftEsc
			}
		case ftEsc:
			t.seq = t.seq[:0]
			switch c {
			case '[':
				t.state = ftCSI
			case '_':
				t.state = ftAPC
			default:
				t.state = ftText
			}
		case ftCSI:
			switch {
			case c == 0x1b:
				// An escape cancels the sequence: "\x1b[!" is RIP's query.
				if string(t.seq) == "!" && t.rip {
					t.reply("RIPSCRIP015400")
				}
				t.state = ftEsc
			case c >= 0x40 && c <= 0x7e:
				if string(t.seq) == "6" && c == 'n' {
					t.reply("\x1b[24;80R")
				}
				t.state = ftText
			default:
				t.seq = append(t.seq, c)
			}
		case ftAPC:
			if c == 0x1b {
				t.state = ftAPCEsc
			} else {
				t.seq = append(t.seq, c)
			}
		case ftAPCEsc:
			if c == '\\' {
				t.apc(string(t.seq))
			}
			t.state = ftText
		}
	}
	return len(p), nil
}

func (t *fakeTerm) apc(s string) {
	if !t.rip {
		return
	}
	switch {
	case s == "SyncTERM:C;L;test":
		t.reply("\x1b_SyncTERM:C;L\n\x1b\\")
	case s == "SyncTERM:C;L;RIP/*.*":
		var b strings.Builder
		b.WriteString("\x1b_SyncTERM:C;L\n")
		for name, sum := range t.cache {
			b.WriteString(name + "\t" + sum + "\n")
		}
		b.WriteString("\x1b\\")
		t.reply(b.String())
	case strings.HasPrefix(s, "SyncTERM:C;S;RIP/"):
		name, data, _ := strings.Cut(strings.TrimPrefix(s, "SyncTERM:C;S;RIP/"), ";")
		raw, err := base64.StdEncoding.DecodeString(data)
		if err != nil {
			return
		}
		sum := md5.Sum(raw)
		t.cache[name] = hex.EncodeToString(sum[:])
		t.stores = append(t.stores, name)
	}
}

// replyFeeder feeds only the terminal's answers.
type replyFeeder struct {
	term *fakeTerm
	stop <-chan struct{}
}

func (r *replyFeeder) Read(p []byte) (int, error) {
	for {
		if b := r.term.take(); len(b) > 0 {
			// Hand over in pieces small enough for p; requeue the rest.
			n := copy(p, b)
			if n < len(b) {
				r.term.mu.Lock()
				r.term.replies = append(b[n:], r.term.replies...)
				r.term.mu.Unlock()
			}
			return n, nil
		}
		select {
		case <-r.stop:
			return 0, io.EOF
		case <-time.After(time.Millisecond):
		}
	}
}

func detectSession(t *testing.T, term *fakeTerm) (*Game, func()) {
	t.Helper()
	stop := make(chan struct{})
	ctx := door.Local("Tester")
	ctx.SecondsLeft = 3600
	sess, err := door.Open(ctx, &replyFeeder{term: term, stop: stop}, term, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	g := New(t.TempDir(), sess)
	return g, func() { close(stop); sess.Close() }
}

func TestDetectRipSyncTERM(t *testing.T) {
	term := newFakeTerm(true)
	for pass := 1; pass <= 2; pass++ {
		g, done := detectSession(t, term)
		g.buildRipIndex()
		start := time.Now()
		g.detectRip()
		done()
		if !g.rip {
			t.Fatalf("pass %d: RIP not enabled", pass)
		}
		if time.Since(start) > 5*time.Second {
			t.Fatalf("pass %d: detection took %v", pass, time.Since(start))
		}
		want := 0
		if pass == 1 {
			want = len(ripIcons)
		}
		if len(term.stores) != want {
			t.Fatalf("pass %d: stored %d icons, want %d", pass, len(term.stores), want)
		}
		term.stores = nil
	}
	for _, name := range ripIcons {
		b, err := assets.Read(name)
		if err != nil {
			t.Fatal(err)
		}
		sum := md5.Sum(b)
		if term.cache[name] != hex.EncodeToString(sum[:]) {
			t.Errorf("%s: cached copy differs", name)
		}
	}
}

func TestDetectRipPlainTerminal(t *testing.T) {
	g, done := detectSession(t, newFakeTerm(false))
	defer done()
	start := time.Now()
	g.detectRip()
	if g.rip {
		t.Fatal("RIP enabled on a plain terminal")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("detection waited %v; the cursor report should end it", time.Since(start))
	}
}

func TestRipIndex(t *testing.T) {
	g := New(t.TempDir(), nil)
	g.buildRipIndex()
	for _, name := range []string{"INTRO", "LOGON", "MAIN", "FOREST", "EXIT", "W1", "DEAD", "INN~MENU"} {
		if _, ok := g.ripindex[name]; !ok {
			t.Errorf("scene %s missing", name)
		}
	}
}

// Use real SGR packets so releases and misses cannot accidentally advance
// the news prompt or become keyboard shortcuts.
func TestKittyDailyHappeningsClicks(t *testing.T) {
	keys := "\x1b[<0;50;8M\x1b[<65;50;27M" + // background and wheel
		"\x1b[<0;51;27M\x1b[<0;51;27m" + // Yesterday, press and release
		"\x1b[<0;23;27M" + // Today
		"\t\x1b[B\r" + // Yesterday from the Tab lightbar
		"\x1b[<0;76;27M" + // Continue after leaving the overlay
		"y"
	g, done := keySession(t, keys)
	defer done()
	g.sess.Ctx.Terminal.Cols, g.sess.Ctx.Terminal.Rows = 100, 32
	g.kitty = rip.New(assets.Read)
	g.buildRipIndex()
	g.lrdrip("W2")
	for _, want := range []string{"y", "t", "y", "c", "y"} {
		if got := g.getkey(); got != want {
			t.Fatalf("received %q, want %q", got, want)
		}
	}
	g.closeKitty()
}

func TestClassicRIPRoomButtons(t *testing.T) {
	for _, tc := range []struct {
		scene, keys string
		enter       func(*Game)
	}{
		{"TURGON", "QAVR", (*Game).turgons},
		{"WAR", "LSEWR", (*Game).slaughterOthers},
	} {
		t.Run(tc.scene, func(t *testing.T) {
			term := newFakeTerm(false)
			g, done := detectSession(t, term)
			defer done()
			g.player = &Player{Level: 1}
			g.rip = true
			g.kitty = rip.New(assets.Read)
			g.buildRipIndex()
			g.lrdrip(tc.scene)
			g.con.Flush()

			var keys strings.Builder
			for _, action := range g.kitty.Actions {
				keys.WriteString(strings.ToUpper(action.Keys))
			}
			for _, key := range tc.keys {
				if !strings.ContainsRune(keys.String(), key) {
					t.Errorf("RIP scene missing %c button", key)
				}
			}
			click := ""
			for y := 1; y <= g.sceneRows && click == ""; y++ {
				for x := 1; x <= g.sceneCols; x++ {
					actions := g.kitty.ButtonsAt(g.scenePoint(x, y))
					if len(actions) == 1 && strings.EqualFold(actions[0].Keys, "R") {
						click = fmt.Sprintf("\x1b[<0;%d;%dM", x, y)
						break
					}
				}
			}
			if click == "" {
				t.Fatal("Return is not clickable")
			}
			term.mu.Lock()
			term.reply(click + "Z")
			term.mu.Unlock()
			tc.enter(g)
			if k := g.getkey(); k != "Z" {
				t.Fatalf("Return click consumed the following key: %q", k)
			}
		})
	}
}

func TestKittyForestMouseRegionsInActionMenu(t *testing.T) {
	g, done := keySession(t, "\t1"+"2"+"\t3")
	defer done()
	g.rip = true
	g.kitty = rip.New(assets.Read)
	defer g.closeKitty()
	g.buildRipIndex()
	g.lrdrip("FOREST")

	for _, want := range []rip.Action{
		{Label: "Look at the vulture", Keys: "1"},
		{Label: "Inspect the trunk", Keys: "2"},
		{Label: "Look at the roots", Keys: "3"},
	} {
		count := 0
		for _, action := range g.kitty.Actions {
			if action == want {
				count++
			}
		}
		if count != 1 {
			t.Errorf("forest action %+v listed %d times", want, count)
		}
		if got := g.getkey(); got != want.Keys {
			t.Errorf("received %q, want %q", got, want.Keys)
		}
	}
	g.lrdrip("BATTLE")
	for _, action := range g.kitty.Actions {
		if strings.Contains("123", action.Keys) {
			t.Errorf("battle inherited forest action %+v", action)
		}
	}
}
