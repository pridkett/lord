package game

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"
	"github.com/pridkett/doorgames-common/door"
)

func TestTownTimeLeftUsesActiveSession(t *testing.T) {
	for _, tc := range []struct {
		name, keys, want string
		shared           bool
		seconds          int
	}{
		{"classic", "34QY", "Time left: 0:45", false, 120},
		{"shared", "34\rQY", "Time left: 0:45", true, 120},
		{"unlimited", "4QY", "Time left: unlimited", false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			ctx := door.Local("Reader")
			ctx.SecondsLeft = tc.seconds
			var input io.Reader = strings.NewReader(tc.keys)
			var output io.Writer = &out
			finishOutput := func(*door.Session) {}
			sendInput := func() {}
			if tc.shared {
				t.Setenv("TERM", "xterm")
				t.Setenv("DOOR_UI", "")
				master, slave, err := pty.Open()
				if err != nil {
					t.Fatal(err)
				}
				defer master.Close()
				defer slave.Close()
				if err := pty.Setsize(master, &pty.Winsize{Cols: 80, Rows: 24}); err != nil {
					t.Fatal(err)
				}
				input, output = slave, slave
				drained := make(chan struct{})
				go func() {
					defer close(drained)
					reader := bufio.NewReader(master)
					for {
						line, err := reader.ReadString('\n')
						out.WriteString(line)
						if strings.Contains(line, "END_TOWN_OUTPUT") || err != nil {
							return
						}
					}
				}()
				sendInput = func() {
					if _, err := master.WriteString(tc.keys); err != nil {
						t.Fatal(err)
					}
				}
				finishOutput = func(sess *door.Session) {
					sess.Print("END_TOWN_OUTPUT\n")
					_ = sess.Flush()
					<-drained
				}
			}
			sess, err := door.Open(ctx, input, output, door.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer sess.Close()
			sendInput()
			sess.AdjustTime(-75 * time.Second)
			g := New(t.TempDir(), sess)
			g.buildTxtIndex()
			g.player = &Player{Name: "Reader", HP: 20, HPMax: 20, Expert: !tc.shared}
			if tc.shared != g.fixedRoomMenu() {
				t.Fatal("wrong menu path")
			}
			func() {
				defer func() {
					if recovered := recover(); recovered != (exitSignal{0}) {
						t.Fatalf("unexpected town exit: %v", recovered)
					}
				}()
				g.main()
			}()
			g.con.Flush()
			finishOutput(sess)
			if !strings.Contains(out.String(), tc.want) || !strings.Contains(out.String(), "Quitting To The Fields") {
				t.Fatalf("missing session time %q or normal exit", tc.want)
			}
		})
	}
}

func TestClassicTownMenuCommands(t *testing.T) {
	var out bytes.Buffer
	g := documentTestGame(t, "", &out)
	g.lrdfile("MAIN")
	g.con.Flush()
	text := ansi.Strip(out.String())
	for _, label := range []string{"(D)aily Happenings", "(M)ake an Announcement", "(4) Time Left", "(R)ead Mail"} {
		if !strings.Contains(text, label) {
			t.Errorf("missing %s in town menu", label)
		}
	}
}
