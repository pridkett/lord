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

// violetReaction shows how Violet took the player's advance and remembers
// it, so the inn can recall tonight's encounter after the moment has passed.
func (g *Game) violetReaction(action string, receptive bool) {
	g.violetRecap = action + pick(receptive, "+", "-")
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

// showVioletRecap reminds the player how tonight's encounter with Violet went.
func (g *Game) showVioletRecap() {
	if g.violetRecap == "" || g.player.Sex != "M" {
		return
	}
	if recap := g.sceneEntry("VIOLET-RECAP", g.violetRecap); recap != "" {
		g.sln("")
		g.showScene("VIOLET-EARLIER", "{recap}", recap)
	}
}

// violetMore holds Violet's answer on screen. In the illustrated layout only
// Enter, Space, Esc or the Continue button move on: pressing the action's key
// again while she considers it must not skip her reaction unseen.
func (g *Game) violetMore() {
	if !g.illustratedLayout() {
		g.more()
		return
	}
	oa := g.con.Attr
	g.curlinenum = 1
	g.player.Put()
	g.checkMail()
	for {
		g.sess.ConsolePrompt("more")
		if k := g.illustratedKey(command("\r", "Continue")); k == "\r" || k == " " || k == "\x1b" {
			break
		}
	}
	g.dismissMore()
	g.con.Attr = oa
}
