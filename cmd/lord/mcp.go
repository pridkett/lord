package main

import (
	"errors"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/doormcp"
	"github.com/pridkett/lord/internal/game"
)

func serveMCP(dir string, o options) error {
	server := doormcp.NewGameServer("lord", game.Version,
		"Open your character's console and follow the current prompt. Read character mail from the Town Square; the game can also deliver it between moves.")
	// LORD's byte-range liveness locks belong to the OS process. Terminal
	// sessions run in separate processes, so the worker hosts one at a time.
	console := doormcp.AddGameConsoleTools(server, 1,
		func(c doormcp.Caller) (door.Context, error) {
			return doormcp.ConsoleContext(c, c.Alias), nil
		},
		func(s *door.Session) error {
			g := game.New(dir, s)
			g.PlainConsole = true
			g.LoadSettings(o.prefix, o.menu)
			code, err := g.Run()
			if err == nil && code != 0 {
				err = errors.New("LORD ended with an unsuccessful exit status")
			}
			return err
		})
	console.AddChoiceTool(server, "get_character_status", "Display your warrior's stats from the Town Square.", "town_square", 'V')
	console.AddChoiceTool(server, "read_mail", "Read your warrior's mail from the Town Square. Normal delivery may consume mail or prompt for a response.", "town_square", 'R')
	console.AddChoiceTool(server, "visit_red_dragon_inn", "Enter the Red Dragon Inn from the Town Square. X in town toggles Xpert Mode for this session to skip inn and equipment shop banners. Use L for shop lists. The bank still shows its banner.", "town_square", 'I')
	console.AddChoiceTool(server, "visit_seth_able", "Approach Seth Able at the Red Dragon Inn.", "red_dragon_inn", 'H')
	console.AddChoiceTool(server, "ask_seth_for_song", "Ask Seth Able for a song while talking to him. The usual daily limit applies.", "seth_able", 'A')
	console.AddChoiceTool(server, "woo_violet", "Approach Violet from the Red Dragon Inn, subject to the usual game rules.", "red_dragon_inn", 'F')
	console.AddChoiceTool(server, "wink_at_violet", "Wink while talking to Violet.", "violet", 'W')
	console.AddChoiceTool(server, "visit_forest", "Enter the forest from the Town Square.", "town_square", 'F')
	return o.worker.Serve(server)
}
