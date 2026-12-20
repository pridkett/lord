package main

import (
	"context"

	"github.com/pridkett/doorgames-common/doormcp"
	"github.com/pridkett/lord/internal/game"
)

const savedTiming = " Last save only. May lag a live console. day_not_started means daily updates are pending on entry."

func addCompanionSkill(server *doormcp.Server, dir string, o options) {
	doormcp.AddTool(server, "companion_skill", "Read the Legend of the Red Dragon guide for private advice and its supported player reads.", false,
		func(context.Context, doormcp.Caller, struct{}) (map[string]any, error) {
			return map[string]any{
				"version": 1,
				"title":   "Legend of the Red Dragon",
				"instructions": "Advise a warrior. Numeric object actions are current counters and take priority over saved values. When day_not_started is true, enter the realm before judging death or remaining fights. " +
					"From town F enters the forest and L there " +
					"looks for a fight. V shows stats. Check HP, death and remaining forest fights before " +
					"suggesting combat. Bank carried gold before taking risks. Compare weapon and armor upgrades " +
					"against strength and defense. Forest fights and player fights have separate limits.",
				"tools": []string{"get_warrior_status", "get_warrior_gear"},
			}, nil
		})
	doormcp.AddTool(server, "get_warrior_status", "Read your saved gold, bank, gems, level, experience, HP, death, inn and remaining fights."+savedTiming, false,
		func(_ context.Context, c doormcp.Caller, _ struct{}) (map[string]any, error) {
			p, due, err := savedWarrior(dir, o, c)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"as_of": "last_save", "day_not_started": due,
				"level": p.Level, "experience": p.Exp, "hp": p.HP,
				"max_hp": p.HPMax, "dead": p.Dead, "at_inn": p.Inn,
				"gold": p.Gold, "bank": p.Bank, "gems": p.Gem,
				"forest_fights": p.ForestFights, "player_fights": p.PvPFights,
			}, nil
		})
	doormcp.AddTool(server, "get_warrior_gear", "Read saved weapon, armor, horse, strength, defense, charm and class skills."+savedTiming, false,
		func(_ context.Context, c doormcp.Caller, _ struct{}) (map[string]any, error) {
			p, due, err := savedWarrior(dir, o, c)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"as_of": "last_save", "day_not_started": due,
				"weapon": p.Weapon, "armor": p.Arm, "horse": p.Horse,
				"strength": p.Str, "defense": p.Def, "charm": p.Cha,
				"warrior_skill": p.SkillW, "mystical_skill": p.SkillM, "thief_skill": p.SkillT,
			}, nil
		})
}

func savedWarrior(dir string, o options, c doormcp.Caller) (*game.Player, bool, error) {
	g := game.New(dir, nil)
	g.LoadSettings(o.prefix, o.menu)
	p, err := g.SavedWarrior(c.PlayerKey())
	if err != nil || p == nil {
		return nil, false, doormcp.Refuse("No available local warrior save.")
	}
	due, err := g.DayNotStarted(p)
	if err != nil {
		return nil, false, doormcp.Refuse("Unable to check the realm day.")
	}
	return p, due, nil
}
