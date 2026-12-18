package game

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/pridkett/bbs-common/doorctx"
	"github.com/pridkett/doorgames-common/companion"
	"github.com/pridkett/doorgames-common/screen"
)

// conjugalityList is conjugality_list(): who is married to whom.
func (g *Game) conjugalityList() {
	defer g.location(warriorFolio)()
	some := false
	l := 0
	phrase := []string{"hitched with", "attached to", "in love with", "a love slave to",
		"smitten with love for", "in matrimony with", "in marital bliss with", "wedded to"}

	if g.rip {
		g.lrdrip("W1")
	}
	g.lln("`c                     `%** CONJUGALITY LIST **")
	g.lln("                    `2-=-=-=-=-=-=-=-=-=-=-=-=-")
	g.player.Put()
	g.sln("")
	g.getState(false)
	for i, op := range g.allPlayers() {
		// DIFF: This check if name length was over 2 chars...
		if op.Name != "X" {
			if op.MarriedTo > -1 && int64(i) < op.MarriedTo {
				// DIFF: lord.js throws if the spouse's record is missing;
				// such a marriage is skipped here.
				if mt := g.playerGet(op.MarriedTo); mt != nil {
					some = true
					g.lln("  `0" + op.Name + " `2is " + phrase[l] + " `0" + mt.Name + "`2.")
					l++
					if l >= len(phrase) {
						l = 0
					}
				}
			}
			if int64(i) == g.state.MarriedToSeth {
				some = true
				g.lln("  `0" + op.Name + " `2is the property of `0Seth Able`2.")
			}
			if int64(i) == g.state.MarriedToViolet {
				some = true
				g.lln("  `0" + op.Name + " `2belongs to `0Violet`2.")
			}
		}
	}
	if !some {
		g.lln("  `%No one is married in this realm.")
	}
	g.sln("")
	g.moreNomail()
}

// showGameStats is show_game_stats().
func (g *Game) showGameStats() {
	defer g.location(warriorFolio)()
	s := &g.Settings

	g.getState(false)
	if g.rip {
		g.lrdrip("W1")
	}
	g.lln("`c                     `%** GAME STATISTICS " + Version + " **")
	g.sln("")
	g.lln(" `2 This game has been running for `%" + prettyInt(g.state.Days) + "`2 days.")
	g.lln("  `2This is the Go edition of Legend of the Red Dragon.")
	if s.WinDeeds > 0 {
		g.lln("  `2Game can be `0FINISHED `2by getting " + prettyInt(s.WinDeeds) + " heroic deeds")
	} else {
		g.lln("  `2Game is set to run indefinitely.")
	}
	g.sln("")
	var tmp int64
	for _, op := range g.allPlayers() {
		if op.Name != "X" {
			tmp++
		}
	}
	g.lln("  `2There are currently `%" + prettyInt(tmp) + " `2people playing.")
	g.sln("")
	g.lln("  `2Players are deleted after `%" + prettyInt(s.DeleteDays) + " `2days of inactivity.")
	g.sln("")
	if s.CleanMode {
		g.lln("  `2Clean mode is `0ENABLED`2.")
	} else {
		g.lln("  `2Clean mode is OFF!  (Thank the stars!)")
	}
	g.sln("")
	if s.TransfersOn {
		g.lln("  `2Transferring Funds is enabled, max of `%" + prettyInt(s.TransferAmount) + "`2 per transfer.")
		if s.TransfersPerDay > 0 {
			g.lln("  `2You can do this up to `%" + prettyInt(s.TransfersPerDay) + "`2 times a day.")
		} else {
			g.lln("  `2You can do this `%unlimited`2 times per day.")
		}
	} else {
		g.lln("  `2Bank option Transferring Funds is disabled by Sysop")
	}
	g.sln("")
	g.lln("  `2Need an ego boost?  This is what you overhear being said about yourself.")
	if g.player.Sex == "M" {
		g.lln("  `0\"He " + g.looks(g.player.Sex, g.player.Cha) + "\"")
	} else {
		g.lln("  `0\"She " + g.looks(g.player.Sex, g.player.Cha) + "\"")
	}
	g.sln("")
	// DIFF: system.os_version is Synchronet's host OS string; the Go
	// runtime's OS and architecture stand in for it.
	g.lln("  `0Current user tasker: " + runtime.GOOS + "/" + runtime.GOARCH + " and you're on node " + prettyInt(int64(g.Ctx.Node)))
	g.lw("`2  ")
	if !s.Del1XP {
		g.lw("NK1 ") // No Kill 1XP
	}
	if s.ResDays != 3 {
		g.lw("R" + itoa(s.ResDays) + " ") // Resurection Days
	}
	if !s.Olivia {
		g.lw("NO ") // No Olivia
	}
	if !s.FunkyFlowers {
		g.lw("BF ") // Boring Flowers
	}
	if !s.ShopLimit {
		g.lw("NL ") // No Shop Limit
	}
	if s.OldSkillPoints {
		g.lw("5S ") // 5 skill points per use
	}
	if s.DefForPK {
		g.lw("DP ") // Def for pk
	}
	if s.StrForPK {
		g.lw("SP ") // Str for pk
	}
	if s.BeefUp {
		g.lw("BEEF ") // Beef up monsters
	}
	if !s.OldSteal {
		g.lw("CT ") // Crappy Thieves
	}
	if s.DKBoost {
		g.lw("DK ") // Great Death Knights
	}
	if s.SleepDragon {
		g.lw("SD ") // Anti-camping Dragon attacks
	}
	g.sln("")
	g.moreNomail()
}

// listPlayers is list_players(): the rankings with who is online.
func (g *Game) listPlayers() {
	defer g.location(warriorFolio)()
	f := g.gamedir("temp" + itoa(g.player.Record))

	if g.rip {
		g.lrdrip("W1")
	}
	g.sln("")
	g.generateRankings(f, true, true, false)
	g.displayFile(f, true, true)
	if g.rip {
		g.getkey()
	}
	fileRemove(f)
}

// mainGoodbye is main()'s goodbye(): sleep in the fields and leave.
func (g *Game) mainGoodbye() {
	g.sclrscr()
	if g.rip {
		g.lrdrip("W1")
	}
	g.sln("")
	g.sln("")
	g.lln("  `%Quitting To The Fields...")
	g.lln("`0-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
	g.lln("`2  You find a comfortable place to sleep under a small tree...")
	g.sln("")
	g.player.OnNow = false
	g.player.Put()
	g.generateRankings(g.gamedir("scores.lrd"), true, false, false)
	if g.rip {
		g.getkey()
		g.lrdrip("EXIT")
		g.getkey()
	}
	g.exit(0)
}

// mainDoQuit is main()'s do_quit().
func (g *Game) mainDoQuit() bool {
	if g.lightbars() {
		return g.menuKey(screen.Menu{Title: "Quit to the fields?", Dialog: true, Theme: screen.Amber, Items: []screen.Item{{Key: 'Y', Label: "Yes"}, {Key: 'N', Label: "No"}}}, "N") == "Y"
	}
	g.sln("")
	g.sln("")
	if g.rip {
		g.lw("  Quitting Game...")
	} else if g.illustratedLayout() {
		g.lln("`2  Quit game?")
	} else {
		g.lw("`2  Quit game?  [`0Y`2] : ")
	}
	ch := g.yesNoKey("Y", "Quit game", "Keep playing")
	if g.rip {
		g.sln("")
	} else if !g.illustratedLayout() {
		g.sln(ch)
	}
	return ch == "Y"
}

// mainPrompt is main()'s prompt().
func (g *Game) mainPrompt() {
	if g.illustrated {
		g.sln("")
		g.commandPrompt()
	} else if !g.rip {
		g.sln("")
		g.foreground(5)
		g.sln("  The Town Square")
		g.foreground(8)
		g.sln("  (? for menu)")
		g.sln("  (F,S,K,A,H,V,I,T,Y,L,W,R,D,C,O,X,M,P,4,Q)")
		g.commandPrompt()
	}
}

// mainMenu is main()'s menu().
func (g *Game) mainMenu() {
	g.showLocation(townSquare)
	p := g.player
	if p.Bank < 0 {
		p.Bank = 0
	}
	if p.Gold < 0 {
		p.Gold = 0
	}
	if p.Exp < 0 {
		p.Exp = 0
	}
	if !p.Expert {
		if g.rip {
			g.lrdrip("MAIN")
		} else if g.customText {
			g.lrdfile("MAIN")
		}
	}
}

// otherPlaces lists the realm's installed modules and launches a selection.
func (g *Game) otherPlaces() {
	places := g.igmPlaces()
	g.foreground(10)
	g.background(0)
	if g.rip {
		g.lrdrip("W1")
	}
	draw := func() {
		if alt := g.gamedir("3rdalt.lrd"); len(places) > 0 && fileExists(alt) {
			g.displayFile(alt, false, false)
			return
		}
		g.lln(" `%`r0`c  Other Options")
		g.lln("`2-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
		if len(places) == 0 {
			g.lln("  `0(`2Currently Undeveloped Land`0)")
		}
		for i, place := range places {
			g.lln(fmt.Sprintf("  `2(`0%d`2) %s", i+1, place.description))
		}
	}
	for {
		draw()
		g.checkMail()
		g.sln("")
		g.lw("  `2What's your pleasure? [`0Q`2] (`0? for menu`2) : `%")
		var choice string
		if len(places) < 10 {
			choice = strings.ToUpper(g.getkey())
		} else {
			choice = strings.ToUpper(strings.TrimSpace(g.consoleGetstr(GetStrOpts{Len: len(strconv.Itoa(len(places)))})))
		}
		if choice == "Q" || choice == "\r" || choice == "" {
			break
		}
		if i, err := strconv.Atoi(choice); err == nil && i > 0 && i <= len(places) && g.igmAccess() {
			g.visitIGM(places[i-1], "PLAY")
			if g.player.Dead || g.player.HP <= 0 {
				break
			}
		}
	}
	g.sln("")
	g.sln("")
	if g.rip {
		g.mainMenu()
	}
}

// Keep the shared menu immutable across concurrent sessions.
func (g *Game) withHelper(menu screen.Menu, hint string) screen.Menu {
	if hint != "" {
		menu.Subtitle += "  " + hint
		menu.Items = append(menu.Items[:len(menu.Items):len(menu.Items)], screen.Item{Key: '!', Label: "Ask companion", Hidden: !g.illustratedLayout()})
	}
	return menu
}

// Relay only the visible location. Restore LORD's cached ANSI attributes
// after the widget clears the screen, even on cancellation.
func (g *Game) askHelper(panel string) {
	// Temporarily remove the Kitty overlay while the text widget owns input.
	if g.illustration != nil {
		g.con.Raw(g.images.reset() + "\x1b[?1003l\x1b[?1006l\x1b[?25h")
		defer func() {
			g.con.Raw("\x1b[?25l\x1b[?1006h\x1b[?1003h")
			g.con.sceneDirty = true
		}()
	}
	stats := g.player.adviceStats()
	scene := &doorctx.CompanionScene{Panel: panel}
	for _, stat := range []struct {
		name  string
		value int64
	}{{"gold", stats.Gold}, {"bank", stats.Bank}, {"xp", stats.XP}, {"level", stats.Level}, {"hp", stats.HP}, {"max_hp", stats.MaxHP}, {"forest_fights", stats.Fights}} {
		scene.Objects = append(scene.Objects, doorctx.CompanionObject{Name: stat.name, Action: strconv.FormatInt(stat.value, 10)})
	}
	err := g.helper.Run(scene)
	g.con.sent = -1
	g.curlinenum, g.curcolnum = 1, 1
	if err != nil {
		g.exit(0)
	}
}

// main is main(): the Town Square.
func (g *Game) main() {
	g.showLocation(townSquare)
	if g.illustrated {
		g.sclrscr()
	}
	quit := false
	var ch string

	g.foreground(5)
	g.sln("")

	if !g.rip && !g.PlainConsole {
		g.helper = companion.NewWidget(g.sess, dispStr(g.player.Name))
	}
	if g.player.Inn {
		g.redDragonInn()
		if g.player.Dead {
			return
		}
	}

	g.mainMenu()
	for {
		g.checkRip("MAIN")
		g.foreground(5)
		fixedMenu := !g.player.Expert && g.fixedRoomMenu()
		if g.checkMail() && fixedMenu {
			g.moreNomail()
		}
		hint := g.helper.HintKey('!')
		if fixedMenu {
			menu := townChoices
			menu.Subtitle = dispStr(g.player.Name)
			menu.Footer = "HP " + prettyInt(g.player.HP) + "/" + prettyInt(g.player.HPMax) + "   Gold " + prettyInt(g.player.Gold) + "   Forest fights " + prettyInt(g.player.ForestFights)
			g.sess.ConsolePrompt("town_square")
			ch = g.roomMenuKey(g.withHelper(menu, hint), "")
		} else {
			if !g.rip && !g.customText && !g.player.Expert {
				g.lrdfile("MAIN")
			}
			if hint != "" {
				g.sln("  " + hint)
			}
			g.mainPrompt()
			g.sess.ConsolePrompt("town_square")
			ch = strings.ToUpper(g.getkey())
		}
		if ch == "!" && hint != "" {
			g.askHelper("Town Square")
			g.mainMenu()
			continue
		}
		if !g.rip && !fixedMenu {
			g.sln(ch)
		}
		switch ch {
		case "V":
			g.showStats()
			g.mainMenu()
		case "D":
			g.showLog()
			g.mainMenu()
		case "R":
			if !g.checkMail() {
				g.sln("")
				g.sln("  You have no mail.")
			}
			g.sln("")
			if fixedMenu {
				g.moreNomail()
			}
		case "?":
			// DIFF: Couldn't see menu in expert mode before...
			if !g.rip && g.player.Expert {
				g.lrdfile("MAIN")
			}
			g.mainMenu()
		case "K":
			g.kingArthurs()
			g.mainMenu()
		case "S":
			g.slaughterOthers()
			if g.player.Dead {
				quit = true
			}
			if g.rip {
				g.mainMenu()
			}
			g.sln("")
		case "A":
			g.abdulsArmour()
			g.mainMenu()
			g.sln("")
		case "T":
			g.turgons()
			if g.rip {
				g.mainMenu()
			}
			g.sln("")
		case "W":
			if g.rip {
				g.lrdrip("W3")
			}
			g.composeMail()
			if g.rip {
				g.mainMenu()
			}
		case "L":
			g.listPlayers()
			if fixedMenu {
				g.moreNomail()
			}
			if g.rip {
				g.mainMenu()
			}
		case "O":
			g.otherPlaces()
			quit = g.player.Dead || g.player.HP <= 0
		case "F":
			g.forest()
			if g.player.Dead {
				quit = true
			}
			g.sln("")
			if g.rip {
				g.mainMenu()
			}
		case "H":
			g.healers()
			g.sln("")
			if g.rip {
				g.mainMenu()
			}
		case "I":
			g.redDragonInn()
			if g.player.Dead || g.player.Inn {
				quit = true
				g.sln("")
				break
			}
			g.mainMenu()
			g.sln("")
		case "2":
			// DIFF: only a terminal that answered the RIP query can
			// switch it on; anywhere else RIP is unreadable noise.
			if g.ripCapable {
				g.rip = !g.rip
			}
			g.mainMenu()
		case "M":
			g.announce()
		case "P":
			if g.rip {
				g.lrdrip("W1")
			}
			g.warriorsOnNow(false)
			if fixedMenu {
				g.moreNomail()
			}
			if g.rip {
				g.mainMenu()
			}
			g.sln("")
		case "1":
			g.showGameStats()
			g.sln("")
			if g.rip {
				g.mainMenu()
			}
		case "C":
			g.conjugalityList()
			g.sln("")
			if g.rip {
				g.mainMenu()
			}
		case "4":
			g.showSessionTime()
		case "X":
			if g.rip {
				g.player.Expert = false
			} else {
				g.player.Expert = !g.player.Expert
			}
			g.sln("")
			g.sln("")
			if g.player.Expert {
				g.sln("  EXPERT MODE ON")
			} else {
				g.sln("  EXPERT MODE OFF")
			}
		case "Q":
			if !g.rip {
				if !g.mainDoQuit() {
					break
				}
			}
			g.mainGoodbye() // goodbye() exits...
			g.sln("")
		case " ":
			g.sln("")
		case "Y":
			g.yeOldBank()
			g.sln("")
			if g.rip {
				g.mainMenu()
			}
		default:
			g.sln("")
		}
		if g.remote != nil {
			g.player.Put()
		}
		if quit {
			break
		}
	}
}

// showSessionTime reads the current deadline, including host time adjustments.
func (g *Game) showSessionTime() {
	g.sln("")
	if g.sess.Ctx.SecondsLeft <= 0 {
		g.sln("  Time left: unlimited")
	} else {
		seconds := int(max(0, g.sess.TimeLeft()).Round(time.Second) / time.Second)
		g.sln(fmt.Sprintf("  Time left: %d:%02d", seconds/60, seconds%60))
	}
	if g.fixedRoomMenu() {
		g.moreNomail()
	}
}
