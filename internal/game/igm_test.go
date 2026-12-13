package game

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pridkett/doorgames-common/door"
)

func TestOtherPlacesLifecycle(t *testing.T) {
	dir := t.TempDir()
	fixture := filepath.Join(dir, "test module")
	script := `#!/bin/sh
set -eu
case "$1" in
INSTALL) printf 'The Test Grove\n';;
MAINT) printf 'daily\n' >> "$LORD_WORLD/module.log";;
PLAY)
  printf 'play %s\n' "$LORD_PLAYER_RECORD" >> "$LORD_WORLD/module.log"
  printf 'The grove opens.\n'
  exit 1;;
RESUME)
  printf 'resume %s\n' "$LORD_PLAYER_RECORD" >> "$LORD_WORLD/module.log"
  printf 'The grove welcomes you back.\n';;
esac
`
	if err := os.WriteFile(fixture, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	var keys []byte
	ctx := door.Local("Tester")
	session, err := door.Open(ctx, nil, &output, door.Options{
		ReadKey: func(wait time.Duration) (door.Key, bool, error) {
			// KeyWithin passes the remaining duration, just under a second for input.
			if wait < 900*time.Millisecond {
				time.Sleep(wait)
				return 0, false, nil
			}
			if len(keys) == 0 {
				t.Fatalf("game requested unexpected input after %q", output.String()[max(0, output.Len()-500):])
			}
			key := keys[0]
			keys = keys[1:]
			return door.Key(key), true, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	admin := New(dir, nil)
	if len(admin.igmPlaces()) != 0 {
		t.Fatal("fresh world has a module")
	}
	if err := admin.ManageIGM("test module", true); err != nil {
		t.Fatal(err)
	}
	if places := admin.igmPlaces(); len(places) != 1 || places[0].description != "The Test Grove" {
		t.Fatalf("bad module discovery: %+v", places)
	}

	// A second session reopens the same warrior and consumes its resume marker.
	play := func(resuming bool) {
		g := New(dir, session)
		g.buildTxtIndex()
		if !resuming {
			if got := g.registerWarrior("Raven", "F", 1); got != registrationCreated {
				t.Fatalf("registration: %v", got)
			}
			keys = bytes.Repeat([]byte{'\r'}, 16)
			g.createLog(false)
			g.createLog(false)
			keys = []byte("1\rQ")
			g.otherPlaces()
			if !strings.Contains(output.String(), "The Test Grove") {
				t.Fatal("Other Places did not show the module description")
			}
			if !fileExists(g.igmOutFile()) {
				t.Fatal("interrupted visit did not leave a resume marker")
			}
		} else {
			g.player = g.findAccount()
			if g.player == nil || g.player.Name != "Raven" {
				t.Fatal("returning session could not load the same warrior")
			}
			keys = []byte("\r")
			g.resumeIGM()
			if fileExists(g.igmOutFile()) {
				t.Fatal("completed visit left a resume marker")
			}
		}
		g.onExit()
	}
	play(false)
	output.Reset()
	play(true)

	log, _ := os.ReadFile(filepath.Join(dir, "module.log"))
	if string(log) != "daily\nplay 0\nresume 0\n" {
		t.Fatalf("unexpected hook calls: %q", log)
	}

	if err := writeLines(admin.gamedir("lord.ini"), "NoIGMs=true"); err != nil {
		t.Fatal(err)
	}
	admin.LoadSettings("", "")
	admin.maintainIGMs()
	if len(admin.igmPlaces()) != 0 {
		t.Fatal("disabled modules remained discoverable")
	}
	after, _ := os.ReadFile(filepath.Join(dir, "module.log"))
	if !bytes.Equal(after, log) {
		t.Fatal("disabled maintenance called a module")
	}
	if err := admin.ManageIGM("test module", false); err != nil {
		t.Fatal(err)
	}
	admin.Settings.NoIGMsAllowed = false
	if len(admin.igmPlaces()) != 0 {
		t.Fatal("uninstalled module is still listed")
	}
}
