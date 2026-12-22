package main

import (
	"context"
	"errors"
	"strconv"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/doormcp"
	"github.com/pridkett/lord/internal/game"
)

func serveMCP(dir string, o options) error {
	return o.worker.Serve(gameServer(dir, o))
}

func gameServer(dir string, o options) *doormcp.Server {
	server := doormcp.NewGameServer("lord", game.Version,
		"Open your console and follow the current prompt. Use state for stats, forest, fight and shop decisions. Check text for events, mail and confirmations between moves.")
	addCompanionSkill(server, dir, o)
	doormcp.AddTool(server, "companion_stats", "Read your saved warrior counters without starting a session."+savedTiming, false,
		func(_ context.Context, c doormcp.Caller, _ struct{}) (game.AdviceStats, error) {
			g := game.New(dir, nil)
			g.LoadSettings(o.prefix, o.menu)
			stats, ok := g.SavedStats(c.PlayerKey())
			if !ok {
				return stats, doormcp.Refuse("No saved warrior for this account.")
			}
			return stats, nil
		})
	console := doormcp.AddGuardedGameConsoleTools(server, 8,
		func(c doormcp.Caller) (door.Context, error) {
			return doormcp.ConsoleContext(c, c.Alias), nil
		},
		func(s *door.Session, existingOnly bool) error {
			g := game.New(dir, s)
			defer g.Close()
			g.PlainConsole = true
			g.ExistingOnly = existingOnly
			g.LoadSettings(o.prefix, o.menu)
			code, err := g.Run()
			if err == nil && code != 0 {
				err = errors.New("LORD ended with an unsuccessful exit status")
			}
			return err
		})
	console.AddChoiceTool(server, "get_character_status", "Display your warrior's stats from the Town Square. Read state for the displayed attributes and text for additional effects and mail.", "town_square", 'V')
	console.AddChoiceTool(server, "visit_dueling_field", "Open the Slaughter menu from the Town Square. Choose S to find a warrior. A live opponent can answer an online challenge through read_mail. Poll a pending decision with the identical step and arguments.", "town_square", 'S')
	console.AddChoiceTool(server, "read_mail", "Read your warrior's mail from the Town Square. Normal delivery may consume mail or prompt for a response.", "town_square", 'R')
	console.AddChoiceTool(server, "visit_red_dragon_inn", "Enter the Red Dragon Inn from the Town Square. X in town toggles Xpert Mode for this session to skip inn and equipment shop banners. Use L for shop lists. Use compact to skip built-in scene art.", "town_square", 'I')
	console.AddChoiceTool(server, "visit_seth_able", "Approach Seth Able at the Red Dragon Inn.", "red_dragon_inn", 'H')
	console.AddChoiceTool(server, "ask_seth_for_song", "Ask Seth Able for a song while talking to him. The usual daily limit applies.", "seth_able", 'A')
	console.AddChoiceTool(server, "woo_violet", "Approach Violet from the Red Dragon Inn, subject to the usual game rules.", "red_dragon_inn", 'F')
	console.AddChoiceTool(server, "wink_at_violet", "Wink while talking to Violet.", "violet", 'W')
	console.AddChoiceTool(server, "visit_forest", "Enter the forest from the Town Square. A random event may open first, including a more prompt.", "town_square", 'F')
	console.AddChoiceTool(server, "look_for_trouble", "Search once from the forest. Check the resulting prompt for an event or a fight. A fight includes state.choices.", "forest", 'L')
	doormcp.AddTool(server, "fight_round", "Choose one action offered at fight. Stop at the next decision, including skill and heal prompts. Read text for the outcome.", true,
		func(ctx context.Context, c doormcp.Caller, in struct {
			doormcp.ConsoleStep
			Choice string `json:"choice" jsonschema:"A choice from the current state.choices, such as attack, run or stats"`
		}) (doormcp.ConsoleFrame, error) {
			return console.RunAction(ctx, c, in.ConsoleStep, "fight", "fight_round", in.Choice, fightRound(in.Choice))
		})
	doormcp.AddTool(server, "list_shop_items", "Display the current weapon or armour shop's price list. Compare each item's required points to available base strength or defense. Red means unusable regardless of price.", true,
		func(ctx context.Context, c doormcp.Caller, in struct {
			doormcp.ConsoleStep
			Page *int `json:"page,omitempty" jsonschema:"Omit or use 1 for the single list"`
		}) (doormcp.ConsoleFrame, error) {
			if in.Page != nil && *in.Page != 1 {
				return doormcp.ConsoleFrame{}, doormcp.Refuse("The shop has one page.")
			}
			return console.RunAction(ctx, c, in.ConsoleStep, "", "list_shop_items", in.Page, shopAction(0))
		})
	doormcp.AddTool(server, "buy_item", "Request a numbered item at the weapon or armour shop. Sell your current item first and carry enough gold. Check state.must_sell_first and state.affordable. Confirm an eligible offer with Y or N at yes_no.", true,
		func(ctx context.Context, c doormcp.Caller, in struct {
			doormcp.ConsoleStep
			Item int `json:"item" jsonschema:"Number from list_shop_items"`
		}) (doormcp.ConsoleFrame, error) {
			if in.Item < 1 || in.Item > game.EquipmentCount {
				return doormcp.ConsoleFrame{}, doormcp.Refuse("Choose a number on the price list.")
			}
			return console.RunAction(ctx, c, in.ConsoleStep, "", "buy_item", in.Item, shopAction(in.Item))
		})
	return server
}

// A surviving opponent may immediately offer the same prompt again.
func fightRound(choice string) doormcp.ConsoleAction {
	sent := false
	return func(f doormcp.ConsoleFrame) (string, any) {
		if sent {
			return "", nil
		}
		view, _ := f.State.(game.FightView)
		key := view.Key(choice)
		if key == "" {
			return "", "Choose an action offered at this fight."
		}
		sent = true
		return key, nil
	}
}

// A shop lists all its stock on one screen. Only the corresponding number
// editor may consume an item selection. Never answer the confirmation.
func shopAction(item int) doormcp.ConsoleAction {
	var numberPrompt string
	return func(f doormcp.ConsoleFrame) (string, any) {
		if numberPrompt == "" {
			switch f.Prompt {
			case "weapon_shop":
				numberPrompt = "weapon_number"
			case "armour_shop":
				numberPrompt = "armour_number"
			default:
				return "", "Enter the weapon or armour shop first."
			}
			if item == 0 {
				return "L", nil
			}
			return "B", nil
		}
		if item != 0 && f.Prompt == numberPrompt {
			keys := strconv.Itoa(item) + "\n"
			item = 0
			return keys, nil
		}
		return "", nil
	}
}
