package game

import "github.com/pridkett/doorgames-common/screen"

const violetWinkCharm = 1
const violetLapCharm = 8

type violetPortrait struct {
	location illustratedLocation
	cue      string
}

var (
	violetGuarded = violetPortrait{
		illustratedLocation{"violet-guarded", "RED DRAGON INN / BAR", "VIOLET"},
		"Violet keeps one hand on her tankard and studies you. Start gently.",
	}
	violetAmused = violetPortrait{
		illustratedLocation{"violet-amused", "RED DRAGON INN / BAR", "VIOLET"},
		"Violet tilts her head with a crooked smile. A little flirtation might land.",
	}
	violetWarm = violetPortrait{
		illustratedLocation{"violet-warm", "RED DRAGON INN / BAR", "VIOLET"},
		"Violet sets her tankard down and leans in. She's enjoying your company.",
	}
)

func violetGreeting(charm int64) violetPortrait {
	switch {
	case charm >= violetLapCharm:
		return violetWarm
	case charm >= violetWinkCharm:
		return violetAmused
	default:
		return violetGuarded
	}
}

func (g *Game) violetReaction(receptive bool) {
	if g.illustratedLayout() {
		g.showLocation(pick(receptive, violetWarm, violetGuarded).location)
	}
}

func (g *Game) violetMenu(cue string) screen.Menu {
	return screen.Menu{
		Title: "Violet", Default: -1, CancelKeys: "NQ",
		Info: []string{cue},
		Items: []screen.Item{
			{Key: 'W', Label: "Wink"},
			{Key: 'K', Label: "Kiss her hand"},
			{Key: 'P', Label: "Try a kiss"},
			{Key: 'S', Label: "Pull her onto your lap"},
			{Key: 'G', Label: "Grab her backside"},
			{Key: 'C', Label: "Carry her upstairs", Disabled: g.Settings.CleanMode},
			{Key: 'M', Label: "Propose marriage"},
			{Key: 'R', Label: "Return to the inn"},
		},
	}
}
