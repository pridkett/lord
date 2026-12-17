package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/pridkett/doorgames-common/cli"
	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/doormcp"
	"github.com/pridkett/lord/internal/game"
)

// options are the command-line settings.
type options struct {
	worker     doormcp.WorkerFlags
	cmd        string // the command word: play, reset, init
	dir        string // world directory (--dir, LORD_DIR, ".")
	prefix     string // -P: lord.js's game data prefix
	menu       string // -M: lord.js's menu directory
	igm        string // module executable for +IGM or -IGM
	installIGM bool
}

func newApp(o *options) *cli.App {
	fs := flag.NewFlagSet("lord", flag.ContinueOnError)
	fs.StringVar(&o.dir, "dir", "", "world `dir`: player.bin, state.bin, lord.ini, logs, mail\n(default $LORD_DIR, else the current directory)")
	fs.StringVar(&o.prefix, "P", "", "legacy game data prefix")
	fs.StringVar(&o.menu, "M", "", "legacy menu directory")
	door.AddFlags(fs)
	o.worker.AddAdminFlags(fs)
	moduleArg := false
	return &cli.App{
		Name:    "lord",
		Title:   "Legend of the Red Dragon " + game.Version + " — Go port of Synchronet's LORD",
		Version: game.Version,
		Description: `Run with no command to play one session using Afterbaud's version 1 door
launch context or a local shell account. Several callers can play in
the same world. Sysops can manage the world from a shell.`,
		Flags:   fs,
		Short:   map[string]string{"d": "dir", "a": "alias", "m": "minutes", "p": "P"},
		Default: "play",
		Commands: []*cli.Command{
			{Name: "play", Summary: "Play a door session",
				Help: `Afterbaud supplies the caller in its version 1 door launch context.
From a shell, play a local session for --alias (default Sysop) with
--minutes of time (default 60).  A player is tied to the BBS account
(board and user number), not the alias; the warrior's name is chosen in
the game.`},
			{Name: "mcp", Summary: "Serve player MCP on a private Afterbaud worker socket"},
			{Name: "init", Summary: "Create a world directory with the default lord.ini",
				Help: `Creates the world directory if needed and writes the default lord.ini
(only when there is none).  A world needs nothing else: the game creates
its data files on first play.  Never touches an existing game.`},
			{Name: "reset", Summary: "Start a new game (deletes all players)",
				Help: `Deletes state.bin and player.bin, like lord.js's RESET: every warrior is
gone and the next caller starts day one of a new game.  lord.ini, the
logs and the flower garden are kept.`},
		},
		Env: append([]cli.Env{
			{Name: "LORD_DIR", Help: "world directory; see --dir"},
		}, door.Env...),
		Examples: []string{
			"lord -d /var/lib/doorgames/lord init   set up a new world",
			"lord --alias Tester --minutes 30       play locally",
			"lord reset                             start over in the world in .",
		},
		Notes: `lord.js's own arguments still work: RESET (any case), -P PREFIX (game
data prefix) and -M DIR (menu directory). Use +IGM PATH to register a
native in-game module and -IGM PATH to remove it.`,
		Passthrough: func(arg string) bool {
			if moduleArg {
				moduleArg = false
				return true
			}
			switch strings.ToUpper(arg) {
			case "+IGM", "-IGM":
				moduleArg = true
				return true
			}
			return false
		},
	}
}

// parseArgs parses the command line.  ok is false when the program should
// exit with code (after help, --version or a usage error).
func parseArgs(args []string) (o options, code int, ok bool) {
	app := newApp(&o)
	res, err := app.Parse(args)
	if err != nil {
		return o, cli.ExitCode(err), false
	}
	if len(res.Passthrough) > 0 {
		if len(res.Passthrough) != 2 || res.Command.Name != "play" {
			fmt.Fprintln(os.Stderr, "lord: use +IGM PATH or -IGM PATH with the world flags")
			return o, 2, false
		}
		o.igm = res.Passthrough[1]
		o.installIGM = strings.EqualFold(res.Passthrough[0], "+IGM")
	}
	o.cmd = res.Command.Name
	if o.dir == "" {
		o.dir = os.Getenv("LORD_DIR")
	}
	if o.dir == "" {
		o.dir = "."
	}
	return o, 0, true
}
