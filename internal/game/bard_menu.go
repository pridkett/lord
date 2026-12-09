package game

import "github.com/pridkett/doorgames-common/screen"

var (
	sethGuarded = innPortrait{
		illustratedLocation{"seth-guarded", "RED DRAGON INN / STAGE", "SETH ABLE"},
		"Seth plucks a string, listening for the note. Keep the opening light.",
	}
	sethAmused = innPortrait{
		illustratedLocation{"seth-amused", "RED DRAGON INN / STAGE", "SETH ABLE"},
		"Seth loosens his collar and suppresses a grin. You have his attention.",
	}
	sethWarm = innPortrait{
		illustratedLocation{"seth-warm", "RED DRAGON INN / STAGE", "SETH ABLE"},
		"Seth puts the lute aside and grins. For once, the room can wait.",
	}
)

func (g *Game) sethGreeting() innPortrait {
	if g.state.MarriedToSeth == int64(g.player.Record) && !g.player.SeenViolet {
		return sethWarm
	}
	if g.player.Sex == "M" || g.player.SeenViolet || g.state.MarriedToSeth != -1 {
		return innPortrait{sethGuarded.location, "Seth checks the tuning while the crowd waits for his next song."}
	}
	return charmGreeting(g.player.Cha, sethGuarded, sethAmused, sethWarm)
}

func (g *Game) sethReaction(receptive bool) {
	if g.illustratedLayout() {
		g.showLocation(pick(receptive, sethWarm, sethGuarded).location)
	}
}

func (g *Game) bardMenu(cue string) screen.Menu {
	return screen.Menu{
		Title: "Seth Able", Default: -1, CancelKeys: "Q", Info: []string{cue},
		Items: []screen.Item{
			{Key: 'A', Label: "Ask for a song"},
			{Key: 'F', Label: "Flirt with Seth", Hidden: g.player.Sex == "M"},
			{Key: 'R', Label: "Return to the inn"},
		},
	}
}

func (g *Game) sethFlirtMenu(cue string) screen.Menu {
	return screen.Menu{
		Title: "Seth Able", Default: -1, CancelKeys: "NQ", Info: []string{cue},
		Items: []screen.Item{
			{Key: 'W', Label: "Wink"},
			{Key: 'F', Label: "Flutter your eyelashes"},
			{Key: 'D', Label: "Drop your handkerchief"},
			{Key: 'A', Label: "Ask him to buy you a drink"},
			{Key: 'K', Label: "Kiss him"},
			{Key: 'C', Label: "Invite him upstairs", Disabled: g.Settings.CleanMode},
			{Key: 'M', Label: "Propose marriage"},
			{Key: 'R', Label: "Return to the stage"},
		},
	}
}
