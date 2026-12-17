package game

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRegistrationProcess(t *testing.T) {
	dir := os.Getenv("LORD_REGISTRATION_WORLD")
	if dir == "" {
		return
	}
	g := New(dir, nil)
	g.Ctx.BoardID = os.Getenv("LORD_REGISTRATION_BOARD")
	g.Ctx.PlayerID = 1
	ready := filepath.Join(dir, os.Getenv("LORD_REGISTRATION_NODE"))
	if err := os.WriteFile(ready, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for !fileExists(filepath.Join(dir, "start")) {
		time.Sleep(time.Millisecond)
	}
	result := g.registerWarrior(os.Getenv("LORD_REGISTRATION_NAME"), "F", 2)
	g.onExit()
	fmt.Printf("registration=%d\n", result)
}

func TestConcurrentRegistration(t *testing.T) {
	for _, tc := range []struct {
		name, board, secondName string
		loss                    registrationResult
	}{
		{"name", "board2", "`2Raven", registrationNameTaken},
		{"account", "board1", "Falcon", registrationAccountTaken},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			var cmds [2]*exec.Cmd
			var output [2]bytes.Buffer
			for i, board := range []string{"board1", tc.board} {
				node := fmt.Sprintf("node%d", i)
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestRegistrationProcess$")
				cmd.Env = append(os.Environ(), "LORD_REGISTRATION_WORLD="+dir, "LORD_REGISTRATION_NODE="+node,
					"LORD_REGISTRATION_BOARD="+board, "LORD_REGISTRATION_NAME="+[]string{"Raven", tc.secondName}[i])
				cmd.Stdout, cmd.Stderr = &output[i], &output[i]
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = cmd.Process.Kill() })
				cmds[i] = cmd
			}
			deadline := time.Now().Add(5 * time.Second)
			for !fileExists(filepath.Join(dir, "node0")) || !fileExists(filepath.Join(dir, "node1")) {
				if time.Now().After(deadline) {
					t.Fatal("registration processes did not reach the commit barrier")
				}
				time.Sleep(time.Millisecond)
			}
			if err := os.WriteFile(filepath.Join(dir, "start"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			got := map[string]int{}
			for i, cmd := range cmds {
				if err := cmd.Wait(); err != nil {
					t.Fatalf("%v: %s", err, &output[i])
				}
				for _, result := range []registrationResult{registrationCreated, tc.loss} {
					value := fmt.Sprintf("registration=%d\n", result)
					if bytes.Contains(output[i].Bytes(), []byte(value)) {
						got[value]++
					}
				}
			}
			for _, result := range []registrationResult{registrationCreated, tc.loss} {
				if got[fmt.Sprintf("registration=%d\n", result)] != 1 {
					t.Fatalf("expected one of each result, got %s and %s", &output[0], &output[1])
				}
			}
			g := New(dir, nil)
			if players := g.allPlayers(); len(players) != 1 || players[0].Clss != 2 || players[0].OnNow {
				t.Fatalf("unexpected player records: %+v", players)
			}
		})
	}
}

func TestSiblingLocks(t *testing.T) {
	dir := t.TempDir()
	a, b, c := New(dir, nil), New(dir, nil), New(dir, nil)
	defer a.Close()
	defer c.Close()
	defer a.onExit()
	defer c.onExit()
	if !a.holdOnline(0) || !b.holdOnline(1) || c.holdOnline(0) {
		t.Fatal("invalid slot ownership")
	}
	a.pfileInit()
	b.pfileInit()
	c.pfileInit()
	if !a.pfile.Lock(1, 0) || b.pfile.Lock(1, 0) || !b.pfile.Lock(2, 0) {
		t.Fatal("record lock ownership")
	}
	b.onExit()
	b.Close()
	if c.holdOnline(0) || !c.holdOnline(1) || c.pfile.Lock(1, 0) || !c.pfile.Lock(2, 0) {
		t.Fatal("sibling close lost locks")
	}
	a.pfile.UnLock(1)
	if !c.pfile.Lock(1, 0) {
		t.Fatal("cannot reclaim record")
	}
}
