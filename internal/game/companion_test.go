package game

import (
	"encoding/json"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
	"github.com/pridkett/agentterm/vt"
	"github.com/pridkett/bbs-common/doorctx"
	"github.com/pridkett/doorgames-common/door"
)

func TestExistingOnlySkipsRegistration(t *testing.T) {
	var prompts []string
	var reason string
	s, err := door.Open(door.Local("Player"), strings.NewReader("\rEY"), io.Discard, door.Options{
		SetConsolePrompt:    func(p string) { prompts = append(prompts, p) },
		SetConsoleEndReason: func(r string) { reason = r },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	g := New(t.TempDir(), s)
	defer g.Close()
	g.PlainConsole, g.ExistingOnly = true, true
	if code, err := g.Run(); code != 0 || err != nil || reason != "no_warrior" || g.findAccount() != nil || strings.Join(prompts, " ") != "more realm_gate" {
		t.Fatalf("code %d, err %v, reason %q, prompts %v", code, err, reason, prompts)
	}
}

// Use the real ANSI menu, terminal input decoder and private socket protocol.
// A submitted question contains command letters that must never reach LORD.
func TestAgentTermPrivateQuestion(t *testing.T) {
	t.Run("ANSI", func(t *testing.T) { privateQuestion(t, false) })
	t.Run("illustrated", func(t *testing.T) { privateQuestion(t, true) })
}

func privateQuestion(t *testing.T, illustrated bool) {
	t.Setenv("TERM", "xterm")
	t.Setenv("DOOR_UI", "")
	dir, err := os.MkdirTemp("/tmp", "lord-question-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	l, err := net.Listen("unix", dir+"/q")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var ops []string
	go func() {
		defer close(done)
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			var q doorctx.CompanionRequest
			if json.NewDecoder(conn).Decode(&q) != nil || q.Character != "Wren" || q.Token != "launch" {
				t.Error("incorrect question owner")
				conn.Close()
				return
			}
			ops = append(ops, q.Op)
			r := doorctx.CompanionResponse{Version: 1}
			switch q.Op {
			case "list":
				r.Helpers = []doorctx.CompanionInfo{{Name: "Guide", InstanceID: "one", Status: "available"}}
			case "invite":
				r.Invite = "private"
			case "ask":
				if q.Text != "Fight?" || q.Context == nil || q.Context.Panel != "Town Square" || len(q.Context.Objects) != 7 || q.Context.Objects[2].Name != "xp" || q.Context.Objects[2].Action != "321" {
					t.Error("incorrect question or shared scene")
				}
				r.QuestionID, r.TTLSeconds = "id", 5
			case "poll":
				r.Invite, r.QuestionID, r.Answer = "private", "id", "Check your health first"
			}
			_ = json.NewEncoder(conn).Encode(r)
			conn.Close()
		}
	}()
	defer func() {
		l.Close()
		<-done
		if strings.Join(ops, " ") != "list invite ask poll leave list" {
			t.Errorf("bridge operations %v", ops)
		}
	}()
	m, slave, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer slave.Close()
	defer m.Close()
	if err = pty.Setsize(m, &pty.Winsize{Cols: 80, Rows: 24}); err != nil {
		t.Fatal(err)
	}
	ctx := door.Local("Reader")
	ctx.InstallationID = "lord-native"
	ctx.Companion = &doorctx.CompanionLink{Socket: dir + "/q", Token: "launch"}
	s, err := door.Open(ctx, slave, slave, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	g := New(t.TempDir(), s)
	g.illustrated = illustrated
	g.buildTxtIndex()
	g.player = &Player{Name: "Wren", Exp: 321, HP: 20, HPMax: 20, ForestFights: 5}
	exited := make(chan any, 1)
	go func() {
		defer func() { exited <- recover() }()
		g.main()
	}()
	screens := make(chan string, 1)
	go func() {
		term := vt.New(80, 24, vt.Options{})
		buf := make([]byte, 8192)
		for {
			n, err := m.Read(buf)
			if err != nil {
				return
			}
			_, _ = term.Write(buf[:n])
			// Keep draining the PTY during game shutdown.
			select {
			case <-screens:
			default:
			}
			screen := term.Text()
			if illustrated && strings.Contains(string(buf[:n]), "\x1b_G") {
				screen += "Kitty frame"
			}
			screens <- screen
			if strings.Contains(screen, "Quitting To The Fields") {
				return
			}
		}
	}()
	hint, ask := "[!] Ask companion", "?!"
	if illustrated {
		hint, ask = "Kitty frame", "!"
	}
	for _, step := range []struct{ want, keys string }{
		{hint, ask},
		{"Choose a helper", "1"},
		{"Question >", "Fight?\r"},
		{"Check your health first", "\r"},
		{hint, "QY"},
	} {
		deadline := time.After(5 * time.Second)
		var screen string
		for !strings.Contains(screen, step.want) {
			select {
			case screen = <-screens:
			case <-deadline:
				m.Close()
				<-exited
				t.Fatalf("waiting for %q, got %s", step.want, screen)
			}
		}
		if _, err = m.WriteString(step.keys); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case result := <-exited:
		if result != (exitSignal{0}) || g.player.ForestFights != 5 || g.player.HP != 20 {
			t.Fatal(result)
		}
	case <-time.After(5 * time.Second):
		m.Close()
		<-exited
		t.Fatal("could not quit from town")
	}
}

func TestSavedStatsAccount(t *testing.T) {
	g := New(t.TempDir(), nil)
	f, err := OpenRecordFile[Player](g.gamedir("player.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = f.Write(0, &Player{Name: "Wren", RealName: "board:1", Exp: 321}); err != nil {
		t.Fatal(err)
	}
	if stats, ok := g.SavedStats("board:1"); !ok || stats.XP != 321 {
		t.Fatal(stats)
	}
	if _, ok := g.SavedStats("other:1"); ok {
		t.Fatal("cross-board disclosure")
	}
}
