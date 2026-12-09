package game

import "github.com/pridkett/doorgames-common/screen"

var (
	violetGuarded = innPortrait{
		illustratedLocation{"violet-guarded", "RED DRAGON INN / BAR", "VIOLET"},
		"Violet keeps one hand on her tankard and studies you. Start gently.",
	}
	violetAmused = innPortrait{
		illustratedLocation{"violet-amused", "RED DRAGON INN / BAR", "VIOLET"},
		"Violet loosens her collar and lets a crooked smile slip through.",
	}
	violetWarm = innPortrait{
		illustratedLocation{"violet-warm", "RED DRAGON INN / BAR", "VIOLET"},
		"Violet sets her tankard down and leans in. She's enjoying your company.",
	}
	violetDismissive = illustratedLocation{"violet-dismissive", "RED DRAGON INN / BAR", "VIOLET"}
	violetDelighted  = illustratedLocation{"violet-delighted", "RED DRAGON INN / BAR", "VIOLET"}
	violetUpstairs   = illustratedLocation{"violet-upstairs", "RED DRAGON INN / UPSTAIRS", "VIOLET"}
	violetEmerald    = illustratedLocation{"violet-upstairs-emerald", "RED DRAGON INN / UPSTAIRS", "VIOLET"}
	violetSapphire   = illustratedLocation{"violet-upstairs-sapphire", "RED DRAGON INN / UPSTAIRS", "VIOLET"}
	violetMerryWidow = illustratedLocation{"violet-upstairs-merry-widow", "RED DRAGON INN / UPSTAIRS", "VIOLET"}
)

func violetUpstairsPortrait(charm int64) illustratedLocation {
	switch {
	case charm >= 100:
		return violetMerryWidow
	case charm >= 80:
		return violetSapphire
	case charm >= 50:
		return violetEmerald
	default:
		return violetUpstairs
	}
}

func (g *Game) violetReaction(receptive bool) {
	if g.illustratedLayout() {
		g.showLocation(pick(receptive, violetDelighted, violetDismissive))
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
			{Key: 'C', Label: "Invite her upstairs", Disabled: g.Settings.CleanMode},
			{Key: 'M', Label: "Propose marriage"},
			{Key: 'R', Label: "Return to the inn"},
		},
	}
}
