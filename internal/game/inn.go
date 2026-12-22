package game

import (
	"strings"

	"github.com/pridkett/lord/internal/rip"
)

// announce posts to the daily happenings and reports whether a message was made.
func (g *Game) announce() bool {
	p := g.player
	g.sln("")
	g.sln("")
	g.foreground(2)
	g.sln("  Are you sure you want to announce something?  It will appear to")
	g.sln("  EVERYONE in the daily happenings.")
	g.sln("")
	ch := g.yesNoPrompt("  Make Announcement?", " [`0Y`2] :`% ", "Y")
	if ch == "N" {
		return false
	}

	msg := " \n  `0" + p.Name + "`2 Announces:`%"
	g.sln("")
	const limit = 75
	g.sln("  Max " + itoa(limit) + " characters per line. Words wrap. Blank line finishes.")
	var carry string
	for {
		edit := carry
		carry = ""
		g.lw(" `2>`% ")
		l := "  `%" + g.cleanPlayerText(g.consoleGetstr(GetStrOpts{Len: limit, Prompt: "announcement_line", Edit: edit, Carry: &carry}))
		if l == "  `%" {
			break
		}
		msg = msg + "\n" + l
	}
	g.logLine(msg)
	g.sln("")
	g.sln("  Announcement Made!")
	return true
}

// singleViolet is single_violet(): a man flirting with an unmarried
// Violet.
func (g *Game) singleViolet() {
	p := g.player
	illustrated := g.illustratedLayout()
	portrait := charmGreeting(p.Cha, violetGuarded, violetAmused, violetWarm)
	drawClassic := func() {
		g.sln("")
		if g.rip {
			g.lrdrip("VIOLET")
		} else {
			g.lrdfile("VIOLET")
		}
	}
	if illustrated {
		defer g.location(portrait.location)()
		defer g.sclrscr()
	} else {
		drawClassic()
	}
	for {
		var ch string
		g.sess.ConsolePrompt("violet")
		if illustrated {
			ch = g.illustratedRoomMenu(g.violetMenu(portrait.cue), "R")
		} else {
			g.sln("")
			g.lw("  `0`2Your choice?  (`0? for menu`2) : ")
			ch = strings.ToUpper(g.getkey())
			if ch == "\r" {
				ch = "R"
			}
			if !g.rip {
				g.sln(ch)
			}
			g.sln("")
		}
		switch ch {
		case "?":
			drawClassic()
		case "N", "R", "Q":
			return
		case "K":
			g.singleVioletKiss()
		case "W":
			g.singleVioletWink()
		case "P":
			g.singleVioletPeck()
		case "S":
			g.singleVioletSit()
		case "G":
			g.singleVioletGrab()
		case "C":
			if g.Settings.CleanMode {
				g.sln("")
				g.sln("")
				g.sln("  Sorry, your sysop has disabled that function!")
				g.sln("")
			} else {
				g.singleVioletCarry()
			}
		case "M":
			g.getState(false)
			if p.MarriedTo > -1 {
				op := g.playerGet(p.MarriedTo)
				g.sln("")
				g.lln("  `0You kind of doubt you wife `)" + op.Name + " `0would")
				g.sln("  like that...")
				g.moreNomail()
				return
			} else if g.state.MarriedToSeth == int64(p.Record) {
				g.sln("")
				g.lln("  `0You kind of doubt you husband `%Seth Able `0would")
				g.sln("  like that...")
				g.moreNomail()
				return
			}
			g.singleVioletMarriage()
			return
		}
		if p.SeenViolet {
			break
		}
	}
}

// singleVioletNo is single_violet()'s no().
func (g *Game) singleVioletNo() {
	p := g.player
	g.sln("")
	g.sln("  Your hopeful smile slowly turns into a look of deep sadness.")
	g.sln("")
	g.lln("  `%THE ENTIRE BAR LAUGHS AT YOUR MISFORTUNE!")
	g.sln("")
	p.SeenViolet = true
	g.logLine("`2  `#Violet`2 has refused to marry `0" + p.Name + "`2!")
	g.violetMore()
}

// singleVioletMarry is single_violet()'s marry().
func (g *Game) singleVioletMarry() {
	p := g.player
	g.getState(true)
	if g.state.MarriedToViolet == -1 {
		g.state.MarriedToViolet = int64(p.Record)
	}
	g.putState()
	if g.state.MarriedToViolet != int64(p.Record) {
		g.violetReaction("taken", false)
		mop := g.playerGet(g.state.MarriedToViolet)
		g.lln("`c                        `%** THE BLESSED DAY ARRIVES **`0")
		g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
		g.lln("  `2As you walk up to the chapel, you see Violet walking out...")
		g.lln("  `2on the arm of " + mop.Name + "!")
		g.sln("")
		return
	}
	if g.rip {
		g.lrdrip("W1")
	}
	g.violetReaction("propose", true)
	g.lln("`c                        `%** THE BLESSED DAY ARRIVES **`0")
	g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
	g.lln("  `2Violet agrees to marry you!")
	g.sln("")
	g.sln("  After a short ceremony you are finally able to take her into your arms.")
	g.sln("  (Well, you've done that quite a few times, but not as your wife!)")
	g.sln("")
	g.sln("  She agrees to quit her job and take care of your house.")
	g.sln("")
	g.sln("  You look forward to inspiration from her every day.")
	g.sln("")
	g.lln("  `%YOU RECEIVE " + prettyInt(1000*p.Level) + " EXPERIENCE!")
	p.Exp += p.Level * 1000
	g.sln("")
	p.SeenViolet = false
	// DIFF (lord.js): The second line wasn't going into the log...
	g.logLine("`2  `#Violet`2 has `%MARRIED `0" + p.Name + "`2!!!!!\n`2  She `%QUITS`2 her job at the bar to the towns dismay!")
	g.tournamentCheck()
}

// singleVioletMarriage is single_violet()'s marriage().
func (g *Game) singleVioletMarriage() {
	p := g.player
	if p.Divorced {
		g.sln("  Since you've just gotten out of a serious relationship, you feel")
		g.sln("  it'd be moving to quickly to get married again.")
		if g.illustratedLayout() {
			g.moreNomail()
		}
		return
	}
	if g.rip {
		g.lrdrip("W1")
	}
	g.sln("")
	g.lln("  `2You take Violet's hand and squeeze it gently.  `0\"My sweet Violet.")
	g.sln("  will you make me the happiest man alive?  Will you marry me?\"")
	g.sln("")
	g.lw("  `2With your heart on your sleeve, you await her answer.")
	g.reactionPause(1500)
	g.sw(".")
	g.reactionPause(1500)
	g.sw(".")
	g.reactionPause(1500)
	g.sln("")
	g.sln("")

	switch {
	case p.Cha < 3:
		g.lln("`#  \"Marry YOU?!\" `2 She laughs as if she just heard the funniest joke on")
		g.sln("   earth.")
	case p.Cha < 6:
		g.lln("`#  \"Is this a joke?\"`2 she asks seriously.")
	case p.Cha < 10:
		g.lln("`#  \"You're sweet, but I just don't like you in that way.\" `2she tells you")
		g.sln("   seriously.")
	case p.Cha < 50:
		g.lln("`#  \"I like you, I really do!  I just don't feel ready for that kind of")
		g.lln("   commitment right now!\" `2she explains sadly.")
	case p.Cha < 80:
		g.lln("`#  \"I think I'm in love with you!  But I can't marry you.  My last")
		g.lln("   marriage was a disaster.\" `2she explains sadly.")
	case p.Cha < 100:
		g.lln("`#  \"I...I can't say yes.  Ask me another time. Please.\" `2she begs.")
	default:
		g.lln("`#  \"Yes!  I WILL marry you!\" `2she laughs!")
		g.sln("")
	}

	if p.Cha < 100 {
		g.violetReaction("propose", false)
		g.singleVioletNo()
		if g.illustratedLayout() {
			return
		}
	} else {
		g.singleVioletMarry()
	}
	g.moreNomail()
}

// singleVioletCarry is single_violet()'s carry().
func (g *Game) singleVioletCarry() {
	p := g.player
	illustrated := g.illustratedLayout()
	if illustrated {
		g.sln("  You ask Violet if she'd like to go upstairs with you.")
	} else {
		g.sln("  You pick Violet up and roughly carry her upstairs and throw her on")
		g.sln("  the bed...")
	}
	g.reactionPause(1500)
	g.sln("")
	p.SeenViolet = true
	if p.MarriedTo > -1 {
		g.violetReaction("married", false)
		g.sln("")
		g.lln("  `#Violet `0is appalled that you would even suggest such")
		g.sln("  a thing!")
		g.sln("")
		g.sln("  She calls you a dirty old man!")
		g.logLine("`#  Violet `2calls `0" + p.Name + " `2a `)" + pick(g.random(2) != 0, "dirty old man", "bastard") + "`2!")
	} else if p.Cha > 32 {
		if g.random(3) == 1 {
			g.violetRecap = "upstairs+"
			if illustrated {
				g.showLocation(violetUpstairsPortrait(p.Cha))
			}
			g.lln("  `0She smiles invitingly...  ")
			g.reactionPause(1500)
			g.sln("")
			g.lln("  `2Half an hour later....You saunter downstairs. When a bearded drunk")
			g.sln("  asks you all the racket was, you smile knowingly and look away...")
			g.sln("  The drunks are mystified!")
			g.sln("")
			g.lln("  `0YOU GET `%" + prettyInt(p.Level*40) + "`0 EXPERIENCE!")
			p.Exp += p.Level * 40
			g.logLine("`5  " + p.Name + " `%Got laid by `#Violet`%!")
			p.Laid++
			g.tournamentCheck()
		} else {
			g.violetReaction("upstairs", false)
			switch g.random(4) {
			case 0:
				g.sln("  She tells you she has a headache!")
				g.sln("  You saunter down to the bar disappointed.")
			case 1:
				g.sln("  She tells you she has to wash her hair!")
				g.sln("  You saunter down to the bar disappointed.")
			case 2:
				g.sln("  She tells you she is just too busy!")
				g.sln("  You saunter down to the bar disappointed.")
			case 3:
				g.sln("  She tells you she just doesn't have the urge today!")
				g.sln("  You saunter down to the bar - Wondering if she's been faithful!?")
			}
		}
	} else {
		g.violetReaction("kick", false)
		g.sln("")
		g.foreground(4)
		if illustrated {
			g.sln("  She answers with a swift kick. You limp back to your stool.")
		} else {
			g.sln("  She jumps off the bed screaming at you!  She savagely kicks you in the")
			g.sln("  groin!  You trudge down the stairs dejectedly..")
		}
		g.sln("  The entire bar laughs at your misfortune!!")
		g.sln("")
		g.sln("  YOUR HITPOINTS GO DOWN TO 1!")
		p.HP = 1
		g.logLine("`0  " + p.Name + " `2got kicked in the groin by `#Violet`2!")
	}
	g.violetMore()
}

// singleVioletWink is single_violet()'s wink().
func (g *Game) singleVioletWink() {
	p := g.player
	p.SeenViolet = true
	g.sln("")
	g.lln("  `%You wink at Violet seductively..")
	g.reactionPause(1500)
	g.violetReaction("wink", p.Cha >= winkCharm)
	if p.Cha >= winkCharm {
		p.Exp += p.Level * 5
		g.lln("  `2She blushes and smiles!!")
		g.sln("  You are making progress with her!")
		g.sln("")
		g.lln("  `%You receive " + prettyInt(p.Level*5) + " experience!")
		g.tournamentCheck()
	} else {
		g.lln("  `4She dumps a tankard of ale on your head!!")
		g.sln("  The entire bar laughs at your misfortune!!")
	}
	g.violetMore()
}

// singleVioletKiss is single_violet()'s kiss().
func (g *Game) singleVioletKiss() {
	p := g.player
	p.SeenViolet = true
	if p.Cha >= 2 {
		g.lln("  `%You take Violet's hand and kiss it!")
		g.reactionPause(1500)
		g.violetReaction("kiss", true)
		g.lln("  `2She pulls her hand away and laughs merrily!!")
		g.sln("  Your relationship with her is taking off!")
		g.sln("")
		g.lln("  `%You receive " + prettyInt(p.Level*10) + " experience!")
		// DIFF: lord.js adds to player.ext, a property that doesn't
		// exist, so the experience announced was never awarded.
		p.Exp += p.Level * 10
	} else {
		g.lln("  `%You take her hand and kiss it!")
		g.reactionPause(1500)
		g.violetReaction("kiss", false)
		g.lln("  `2She pulls her hand away and slaps your face!")
		g.sln("  The entire bar laughs at your misfortune!!")
		g.sln("")
		g.lln("  `4YOU LOSE " + prettyInt(p.Level) + " HIT POINTS!")
		p.HP -= p.Level
		if p.HP < 1 {
			p.HP = 1
		}
	}
	g.violetMore()
}

// singleVioletPeck is single_violet()'s peck().
func (g *Game) singleVioletPeck() {
	p := g.player
	g.lln("  `%You attempt to meekly kiss her on the lips, but...")
	g.reactionPause(1500)
	p.SeenViolet = true
	g.violetReaction("peck", p.Cha >= 4)
	if p.Cha >= 4 {
		p.Exp += p.Level * 20
		g.lln("  `2She pulls you into a rough embrace, and kisses you")
		g.sln("  soundly!!   You are elated!")
		g.sln("")
		g.lln("  `%YOU RECEIVE " + prettyInt(p.Level*20) + " EXPERIENCE!")
		g.tournamentCheck()
	} else {
		g.lln("  `2She pushes you away and kicks you in the shin!")
		g.sln("  The entire bar laughs at your misfortune!!")
		g.sln("")
		g.lln("  `4YOU LOSE " + prettyInt(p.Level*3) + " HIT POINTS!")
		p.HP -= p.Level * 3
		if p.HP < 1 {
			p.HP = 1
		}
	}
	g.violetMore()
}

// singleVioletSit is single_violet()'s sit().
func (g *Game) singleVioletSit() {
	p := g.player
	g.lln("  `%You grab her and throw her on your lap...")
	g.reactionPause(1500)
	p.SeenViolet = true
	g.violetReaction("sit", p.Cha >= familiarFlirtCharm)
	if p.Cha >= familiarFlirtCharm {
		g.lln("  `2She laughs and hugs you around the neck!!")
		g.sln("  You cherish her warmth!!")
		g.sln("")
		g.lln("  `%YOU RECEIVE " + prettyInt(p.Level*30) + " EXPERIENCE!")
		p.Exp += p.Level * 30
		g.tournamentCheck()
	} else {
		g.sln("  She jumps off your lap, and punches you hard!")
		g.sln("  Your chair tips over backwards!")
		g.sln("  The entire bar laughs at your misfortune!!")
		g.lln("")
		p.HP -= p.Level * 5
		if p.HP < 1 {
			p.HP = 1
		}
		g.lln("  `4YOU LOSE " + prettyInt(p.Level*5) + " HIT POINTS!")
	}
	g.violetMore()
}

// singleVioletGrab is single_violet()'s grab().
func (g *Game) singleVioletGrab() {
	p := g.player
	g.lln("  `%You palm her shapely cheeks...`2")
	g.reactionPause(1500)
	p.SeenViolet = true
	g.violetReaction("grab", p.Cha >= 16)
	if p.Cha >= 16 {
		p.Exp += p.Level * 40
		g.sln("  She doesn't object!  ")
		g.sln("  You become over excited and force your hand away!")
		g.sln("")
		g.lln("  `%YOU RECEIVE " + prettyInt(p.Level*40) + " EXPERIENCE!")
		g.tournamentCheck()
	} else {
		g.sln("  She breaks a tankard over your head!")
		g.sln("  You swoon and fall on your face!")
		g.sln("  The entire bar laughs at your misfortune!!")
		g.sln("")
		g.lln("  `4YOU LOSE " + prettyInt(p.Level*10) + " HITPOINTS!")
		p.HP -= p.Level * 10
		if p.HP < 1 {
			p.HP = 1
		}
	}
	g.violetMore()
}

// flirtWithViolet is flirt_with_violet().  The result tells
// red_dragon_inn() whether to redraw the RIP menu.
func (g *Game) flirtWithViolet() bool {
	p := g.player

	if p.Sex == "F" {
		if g.rip {
			g.lrdrip("W1")
		}
		g.sln("")
		g.sln("")
		g.sln("  You would rather flirt with Seth Able.")
		return true
	}
	g.getState(false)
	if g.state.MarriedToViolet > -1 {
		if g.rip {
			g.lrdrip("W1")
		}
		if p.SeenViolet {
			g.sln("")
			g.sln("")
			g.lln("  `2You are still shaking from your last encounter with `4Grizelda`2!")
			g.sln("")
			if g.rip {
				g.getkey()
			} else {
				g.more()
			}
			return true
		}
		g.sln("")
		g.sln("")
		g.sln("  You whistle loudly for the barmaid, hardly containing your glee at the")
		g.sln("  thought of patting Violet's soft supple hips, but when you pat...")
		g.sln("")
		g.more()
		g.lln("  `4YOU FEEL HUGE LUMPS OF CELLULITE!")
		g.sln("")
		g.lln("`2  The obese barmaid intruduces her portly self as `4Grizelda`2!")
		g.sln("")
		if g.state.MarriedToViolet == int64(p.Record) {
			g.sln("  You remember now that Violet quit work when she married you!")
			g.sln("")
			g.sln("  You feel sorry for all the other warriors who must suffer at the hands of")
			g.lln("  `4Grizelda`2.")
		} else {
			op := g.playerGet(g.state.MarriedToViolet)
			g.lln("  You suddenly remember seeing something in the news about `0" + op.Name + "`2")
			g.sln("  marrying Violet!  As Grizelda grabs you for a kiss, her buckteeth jab")
			g.lln("  you painfully.  You curse `0" + op.Name + "`2 as you scream in horror.")
		}
		g.sln("")
		p.SeenViolet = true
		if g.rip {
			g.getkey()
		} else {
			g.more()
		}
		return true
	}
	if p.SeenViolet {
		if g.rip {
			g.lrdrip("BUSY", false)
		} else {
			if g.illustratedLayout() {
				// She is still wearing tonight's answer.
				place := violetGuarded.location
				if g.violetRecap != "" {
					place = pick(strings.HasSuffix(g.violetRecap, "+"), violetDelighted, violetDismissive)
				}
				defer g.location(place)()
				defer g.sclrscr()
			}
			g.sln("")
			g.sln("")
			g.sln("  You feel you had better not go too fast, maybe tomorrow.")
			g.sln("")
			if g.illustratedLayout() {
				g.showVioletRecap()
				g.moreNomail()
			}
		}
		return false
	}
	g.singleViolet()
	return true
}

// redDragonInn is red_dragon_inn().
//
// DIFF: lord.js returns -1 when the player got a room and 0 otherwise,
// but no caller uses the value, so it's dropped.
func (g *Game) redDragonInn() {
	defer g.location(redDragonInn)()
	p := g.player
	illustrated := g.illustratedLayout()
	fixedANSI := !p.Expert && g.lightbars()
	choices := []rip.Action{
		command("T", "Bartender"), command("H", "Hear a song"), command("R", "Return to town"),
		command("C", "Talk with patrons"), command("F", "Flirt"), command("G", "Get a room"),
		command("D", "Daily news"), command("V", "View stats"), command("M", "Announce"), command("W", "Write mail"),
	}
	if illustrated {
		defer g.sclrscr()
	}
	done := false
	justArrived := true

	menu := func() {
		if !illustrated && !fixedANSI && !p.Expert {
			if g.rip {
				// TODO (lord.js): RDI is ANSI, RDIF is lordtext!
				g.lrdrip("RDI")
				if justArrived {
					g.lrdrip(pick(p.Sex == "M", "HIS~INN", "HER~INN"))
					justArrived = false
					g.getkey()
				}
				g.lrdrip(pick(p.Sex == "M", "HIS~MENU", "HER~MENU"))
			} else {
				// TODO (lord.js): RDI is ANSI, RDIF is lordtext!
				g.lrdfile(pick(p.Sex == "M", "RDI", "RDIF"))
			}
		}
	}

	g.foreground(5)
	g.sln("")
	p.Inn = false
	g.sclrscr()
	menu()

	if illustrated {
		g.sln("")
		g.lln("  `%At the hearth")
		g.sln("")
		g.lln("  `2The fire crackles, and the smell of spiced cider")
		g.sln("  hangs over the common room. The bartender keeps an")
		g.sln("  ear on the tables while Seth Able tunes his lute.")
	}

	for !done {
		if g.checkMail() && fixedANSI {
			g.moreNomail()
		}
		g.foreground(5)
		var ch string
		hint := g.helper.HintKey('!')
		g.sess.ConsolePrompt("red_dragon_inn")
		switch {
		case fixedANSI:
			ch = g.menuKey(g.withHelper(g.innMenu(), hint), "R")
		case g.rip || illustrated:
			actions := choices
			if illustrated && hint != "" {
				actions = append(choices[:len(choices):len(choices)], command("!", "Ask companion"))
			}
			ch = strings.ToUpper(g.illustratedKey(actions...))
		default:
			g.sln("")
			g.lln("  The Red Dragon Inn   `8(? for menu)")
			g.sln("  (C,D,F,T,G,V,H,M,R)")
			if hint != "" {
				g.sln("  " + hint)
			}
			g.commandPrompt()
			ch = strings.ToUpper(g.illustratedKey(choices...))
			g.sln(ch)
		}
		if ch == "!" && hint != "" {
			g.askHelper("Red Dragon Inn")
			menu()
			continue
		}
		if illustrated && len(ch) == 1 && strings.Contains("VYWGDTCHMF", ch) {
			g.sclrscr()
		}
		switch ch {
		case "R", "Q", "\r":
			done = true
		case "?":
			if illustrated {
				g.chooseSceneAction(choices)
			} else {
				menu()
			}
		case "V", "Y":
			g.showStats()
			if g.rip {
				menu()
			}
		case "W":
			if g.rip {
				g.lrdrip("W3")
			}
			if !g.composeMail() && fixedANSI {
				g.moreNomail()
			}
			if g.rip {
				menu()
			}
		case "G":
			if g.rip {
				g.lrdrip("W5")
			}
			if g.getARoom() {
				done = true
			} else if fixedANSI {
				g.moreNomail()
			}
			if g.rip {
				menu()
			}
		case "D":
			g.showLog()
			menu()
		case "T":
			g.talkWithBartender()
			if g.rip && p.Level == 1 {
				g.getkey()
				menu()
			} else if fixedANSI && p.Level == 1 {
				g.moreNomail()
			}
			if p.Dead {
				done = true
			}
		case "C":
			if g.converse(false) && fixedANSI {
				g.moreNomail()
			}
			if g.rip {
				menu()
			}
		case "H":
			g.talkToBard()
			if g.rip {
				menu()
			}
		case "M":
			if g.rip {
				g.lrdrip("W5")
			}
			if g.announce() && fixedANSI {
				g.moreNomail()
			}
			if g.rip {
				menu()
			}
		case "F":
			redraw := g.flirtWithViolet()
			if illustrated {
				g.showVioletRecap()
			}
			if redraw && g.rip {
				menu()
			} else if fixedANSI && (!redraw || p.Sex == "F") {
				g.moreNomail()
			}
		case "1":
			if g.rip {
				g.lrdrip("LEGS")
			}
		case "2":
			if g.rip {
				g.lrdrip("GUITAR")
			}
		}
	}
}
