package main

import (
	"flag"
	"os"
	"strings"

	"github.com/pridkett/doorgames-common/cli"
	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/game"
)

// options are the command-line settings.
type options struct {
	cmd    string // the command word: play, reset, init
	dir    string // world directory (--dir, LORD_DIR, ".")
	prefix string // -P: lord.js's game data prefix
	menu   string // -M: lord.js's menu directory
	igm    bool   // +IGM / -IGM given (not supported)
}

func newApp(o *options) *cli.App {
	fs := flag.NewFlagSet("lord", flag.ContinueOnError)
	fs.StringVar(&o.dir, "dir", "", "world `dir`: player.bin, state.bin, lord.ini, logs, mail\n(default $LORD_DIR, else the current directory)")
	fs.StringVar(&o.prefix, "P", "", "legacy game data prefix")
	fs.StringVar(&o.menu, "M", "", "legacy menu directory")
	door.AddFlags(fs)
	return &cli.App{
		Name:    "lord",
		Title:   "Legend of the Red Dragon " + game.Version + " — Go port of Synchronet's LORD",
		Version: game.Version,
		Description: `Run with no command to play one session using Renegade's version 1 door
launch context or a local shell account. Several callers can play in
the same world. Sysops can manage the world from a shell.`,
		Flags:   fs,
		Short:   map[string]string{"d": "dir", "a": "alias", "m": "minutes", "p": "P"},
		Default: "play",
		Commands: []*cli.Command{
			{Name: "play", Summary: "Play a door session",
				Help: `Renegade supplies the caller in its version 1 door launch context.
From a shell, play a local session for --alias (default Sysop) with
--minutes of time (default 60).  A player is tied to the BBS account
(board and user number), not the alias; the warrior's name is chosen in
the game.`},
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
data prefix) and -M DIR (menu directory).  +IGM and -IGM are accepted
but in-game modules (JavaScript add-ons) are not supported.`,
		Passthrough: func(arg string) bool {
			switch strings.ToUpper(arg) {
			case "+IGM", "-IGM":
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
	o.igm = len(res.Passthrough) > 0
	o.cmd = res.Command.Name
	if o.dir == "" {
		o.dir = os.Getenv("LORD_DIR")
	}
	if o.dir == "" {
		o.dir = "."
	}
	return o, 0, true
}
