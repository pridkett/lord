// Command lord is the Go port of LORD 5.02 JS, Synchronet's rewrite of
// Legend of the Red Dragon, as a Afterbaud door.
//
// Afterbaud runs it on a PTY with the world as working directory and the
// caller in AFTERBAUD_CONTEXT_JSON (see common/door).  Without it, a local session
// is described by --alias and --minutes.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/assets"
	"github.com/pridkett/lord/internal/game"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	o, code, ok := parseArgs(args)
	if !ok {
		return code
	}
	dir, err := filepath.Abs(o.dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lord:", err)
		return 1
	}
	if (o.cmd != "" && o.cmd != "play") || o.igm != "" {
		// Commands with no caller session log to Afterbaud's pipe, or stderr.
		door.StartLogging()
		defer door.FlushLogs(time.Second)
	}
	if o.igm != "" {
		g := game.New(dir, nil)
		g.LoadSettings(o.prefix, o.menu)
		if err := g.ManageIGM(o.igm, o.installIGM); err != nil {
			slog.Error("IGM change failed", "igm", o.igm, "install", o.installIGM, "error", err)
			fmt.Fprintln(os.Stderr, "lord:", err)
			return 1
		}
		slog.Info("IGM changed", "igm", o.igm, "install", o.installIGM)
		return 0
	}
	switch o.cmd {
	case "mcp":
		if err := serveMCP(dir, o); err != nil {
			fmt.Fprintln(os.Stderr, "lord:", err)
			return 1
		}
		return 0
	case "init":
		return initWorld(dir)
	case "reset":
		g := game.New(dir, nil)
		g.LoadSettings(o.prefix, o.menu)
		if g.Settings.GameServer != "" {
			fmt.Fprintln(os.Stderr, "lord: reset shared realms on the game server")
			return 1
		}
		if err := g.Reset(); err != nil {
			slog.Error("world reset failed", "dir", dir, "error", err)
			fmt.Fprintln(os.Stderr, "lord:", err)
			return 1
		}
		slog.Warn("world reset from the command line", "dir", dir)
		fmt.Println("The game has been reset.")
		return 0
	}

	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		fmt.Fprintf(os.Stderr, "lord: world directory %s does not exist (run 'lord init')\n", dir)
		return 1
	}
	ctx, err := door.LoadContext()
	if err != nil {
		fmt.Fprintln(os.Stderr, "lord:", err)
		return 1
	}
	sess, err := door.Open(ctx, os.Stdin, os.Stdout, door.Options{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "lord:", err)
		return 1
	}
	g := game.New(dir, sess)
	defer g.Close()
	g.LoadSettings(o.prefix, o.menu)
	code, err = g.Run()
	if err != nil {
		slog.Error("game ended with an error", "exit_code", code, "error", err)
	}
	sess.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, "lord:", err)
	}
	return code
}

// initWorld creates dir with the default lord.ini.
func initWorld(dir string) int {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "lord:", err)
		return 1
	}
	ini := filepath.Join(dir, "lord.ini")
	if _, err := os.Stat(ini); errors.Is(err, fs.ErrNotExist) {
		b, _ := assets.Read("lord.ini")
		if err := os.WriteFile(ini, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "lord:", err)
			return 1
		}
	}
	fmt.Println("World ready in", dir)
	return 0
}
