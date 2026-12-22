package game

import (
	"errors"
	"os"
	"strings"

	"github.com/pridkett/lord/internal/rip"
)

// forestFindLostGold is forest()'s find_lost_gold().
func (g *Game) forestFindLostGold() {
	defer g.location(forestScene("lost-gold"))()
	var found int64
	left := g.player.Gold / 15

	if left < 100 {
		left = 100
	}
	if g.remote != nil {
		value, ok := strings.CutPrefix(g.remote.line("GetForestGold "+itoa(left)), "ForestGold ")
		n, valid := jsParseInt(value)
		if !ok || !valid {
			g.remote.fail("GetForestGold", errors.New("invalid gold response"))
		}
		found = n
	} else {
		g.getState(true)
		found = g.state.ForestGold
		g.state.ForestGold = left
		g.putState()
	}
	if found < 100 {
		found = 100
	}
	if g.player.Gold+found > 2000000000 {
		found = 2000000000 - g.player.Gold
	}
	g.lln("`c  `%Event In The Forest`0")
	g.lln("`l")
	g.sln("")
	g.lln("  `2Fortune smiles, and you find `%" + prettyInt(found) + " `2gold!")
	g.player.Gold += found
	g.sln("")
	g.more()
	g.sclrscr()
}

const (
	towerApproach = "THE WILDS / TOWER RESCUE"
	towerChamber  = "THE RESCUE / TOWER CHAMBER"
)

var towerExteriorArt = [...]string{
	"castle-coldrake", "fortress-liddux", "gannon-keep", "penyon-manor", "demas-lair",
}

// forestRescueThePrincess is forest()'s rescue_the_princess().
func (g *Game) forestRescueThePrincess() {
	defer g.location(forestScene("messenger"))()
	var him string
	var lad string
	var ich string
	illustrated := g.illustratedLayout()

	g.sclrscr()
	g.sln("")
	g.sln("")
	g.foreground(15)
	if illustrated {
		g.sln("  A strange note")
		g.sln("")
	} else {
		g.sln("                         FOREST EVENT")
		g.foreground(2)
		g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
	}
	g.foreground(10)
	if g.player.Horse {
		g.sln("  Your horse stumbles.")
	} else {
		g.sln("  You stumble.")
	}
	g.sln("")
	g.foreground(2)
	brief := g.player.Expert && !illustrated && !g.rip
	if brief {
		g.sln("  You find a dead bird carrying a scroll.")
	} else if g.player.DoneTower {
		g.sln("  Sure enough.  Another dead bird with a scroll.")
		g.sln("")
	} else {
		g.sln("  This would normally not be noted, since this happens all the")
		g.sln("  time - but what is interesting here is WHAT you stumbled over.")
		g.sln("")
		g.more()
		g.foreground(10)
		g.sln("  The object in question is a large dead bird.  Its stink is great.")
		g.sln("")
		g.foreground(2)
		g.sln("  This would normally not be noted either, since the forest is full of")
		g.sln("  dead things, and sometimes they rot before being eaten.")
		g.sln("")
		g.foreground(10)
		g.sln("  But the bird has a small scroll carefully tied to one leg.")
		g.sln("")
	}
	g.more()
	if illustrated {
		g.sclrscr()
		g.lln("  `%The scroll reads")
	} else {
		g.lln("  `r1  `%THE SCROLL READS:  `r0")
	}
	g.sln("")
	g.foreground(7)
	switch g.random(3) {
	case 0:
		g.sln("  Dear whomever:")
		g.sln("")
		g.sln("  My ruthless uncle has trapped me in his castle.  He is angered")
		g.sln("  because I will not submit to him - in the way that he wants me")
		g.sln("  to.  ")
		g.sln("")
		g.sln("  Please come save me,")
		g.sln("        -Sleepless in a tower")
	case 1:
		g.sln("  Dear Brave Heart:")
		g.sln("")
		g.sln("  I am to wed one against my will.  My father tells me I am")
		g.sln("  selfish, because this political marriage will bring peace.")
		g.sln("")
		g.sln("  Get me out of here,")
		g.sln("        -a prisoner of war")
	case 2:
		g.sln("  To whom it may concern:")
		g.sln("")
		g.sln("  Geez am I bored.  I've been locked in the highest peak")
		g.sln("  of this castle for an ever so long time.  Crikey,  I would")
		g.sln("  explain why, but I'm running out of ink.  You see, I've been")
		g.sln("  up here for such a long time, it's drying up.  Well what do you")
		g.sln("  know!  Guess I have enough to explain after all!  Isn't that a")
		g.sln("  lucky break?  Ok, I'm up here because I wa..")
		g.sln("")
		g.sln("  The note isn't signed.")
	}
	g.sln("")
	g.foreground(15)
	g.sln("  You quickly swipe a tear from your eye as you put down the note.")
	g.sln("")
	g.more()
	if g.player.Sex == "M" {
		him = "her"
		lad = "girl"
	} else {
		him = "him"
		lad = "lad"
	}
	g.lln("  `2(`0S`2)ave " + him)
	g.lln("  `2(`0I`2)gnore the " + lad)
	g.sln("")
	g.lw("  `2Well? [`%S`2] `8: `%")
	g.sess.ConsolePrompt("quest_choice")
	ich = strings.ToUpper(g.getkey(
		rip.Action{Label: "Save " + him, Keys: "s"},
		rip.Action{Label: "Ignore the " + lad, Keys: "i"},
	))
	if g.con.scene != nil && (ich == "\x1b" || ich == "Q") {
		ich = "I"
	}
	if ich != "I" {
		ich = "S"
	}
	g.sln(ich)
	g.sln("")
	if ich == "I" {
		g.sln("  You look at the note a moment - then blithely toss it in a")
		g.sln("  nearby creek.  You skip away merrily! (evil can be fun!)")
		g.sln("")
		g.more()
		return
	}
	g.lln("  `0You're quite a hero.  Unfortunately, the " + lad + " seems to have")
	g.sln("  forgotten the return address.  You'll have to guess.")
	g.sln("")
	g.lln("  `2(`0C`2)astle Coldrake")
	g.lln("  `2(`0F`2)ortress Liddux")
	g.lln("  `2(`0G`2)annon Keep")
	g.lln("  `2(`0P`2)enyon Manor")
	g.lln("  `2(`0D`2)ema's Lair")
	const castleKeys = "CFGPD"
	var destinations []rip.Action
	if g.con.scene != nil {
		for i, key := range castleKeys {
			destinations = append(destinations, rip.Action{Label: castles[i+1], Keys: strings.ToLower(string(key))})
		}
		destinations = append(destinations, rip.Action{Label: "Return to the forest", Keys: "q"})
		g.lln("  `2(`0Q`2)uit back to the forest")
	}
	g.sln("")
	g.lw("  Where do we go now? `8: `%")
	for {
		g.sess.ConsolePrompt("castle_choice")
		ich = strings.ToUpper(g.getkey(destinations...))
		if ich == "\r" && len(destinations) > 0 {
			g.chooseSceneAction(destinations)
			continue
		}
		if g.con.scene != nil && (ich == "Q" || ich == "\x1b") {
			return
		}
		if len(ich) == 1 && strings.Contains(castleKeys, ich) {
			break
		}
	}
	castle := strings.Index(castleKeys, ich) + 1
	place := illustratedLocation{towerExteriorArt[castle-1], towerApproach, strings.ToUpper(castles[castle])}
	chamber := func(art string) {
		if illustrated {
			g.showLocation(illustratedLocation{art, towerChamber, place.title})
		}
	}
	page := func() {
		g.more()
		if illustrated {
			g.sclrscr()
			g.sln("")
		}
	}
	if brief {
		g.sln(ich)
		g.sln("  You reach " + castles[castle] + " and throw open the tower door.")
	} else if illustrated {
		defer g.location(place)()
		defer g.sclrscr()
		g.sclrscr()
		g.sln("")
		g.lln("  `2You reach `%" + castles[castle] + " `2and fight your way up the tower.")
		g.sln("")
		g.lln("  `2At the top, you hear a sound behind the door. You throw it open.")
		g.sln("")
	} else {
		g.sln(ich)
		g.sln("")
		g.lln("  `2You set your jaw resolutely and journey to `%" + castles[castle] + "`2.")
		g.sln("")
		g.more()
		g.sclrscr()
		g.lrdfile("TOWER")
		g.sess.ConsolePrompt("more")
		_ = g.getkey()
		g.sclrscr()
		g.sln("")
		g.sln("")
		g.lln("                         `%THE RESCUE")
		g.lln("`2-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
	}
	g.player.DoneTower = true
	if !illustrated && !brief {
		g.lln("  `%THE DOOR SWINGS WIDE OPEN!")
		g.sln("")
	}
	if !brief {
		page()
	}
	if int64(castle) == g.whichCastle {
		chamber(pick(g.player.Sex == "M", "tower-princess", "tower-prince"))
		g.whichCastle = g.random(5) + 1
		g.lln("  `0\"You've come for me!\" `2shouts an overjoyed (and darn good looking)")
		g.lln("  " + lad + ".")
		g.sln("")
		g.lln("  `2You breathe a sigh of relief.  This was the right place.")
		g.sln("")
		if g.player.Sex == "M" {
			if !g.Settings.CleanMode {
				g.lln("  `2The girl eyes you dreamily.  `0\"I can never repay you, and I..\"")
				g.sln("")
				g.lln("  `%\"Oh but you can.  Is that your bed?\" `2you interrupt.")
			}
			g.lln("")
			page()
			g.lln("  `2" + prettyInt(g.player.Cha) + " minute" + pick(g.player.Cha > 1, "s", "") + " later, you feel quite repaid.")
		}
		g.sln("")
		g.lln("  `0YOU GET `%" + prettyInt((g.player.Level*g.player.Level)*20) + " `0EXPERIENCE.")
		g.player.Exp += g.player.Level * g.player.Level * 20
		if g.player.Exp > 2000000000 {
			g.player.Exp = 2000000000
		}
		g.sln("")
		page()
		if g.player.Sex == "M" {
			if !g.Settings.CleanMode {
				g.lln("  `%\"Well, that was fun, gotta go,\" `2you mutter as you throw your tunic")
				g.sln("  back on.")
				g.sln("")
				g.player.Laid += 1
				g.lln("  A sweet voice from the bed stops you as you hit the stairs. `0\"Wait!")
				g.sln("  I have something else for you too.\"")
				g.lln("")
				page()
			}
			g.lln("  `2Your blank face turns to joy as she hands you a pouch.")
		} else {
			g.lln("`2  Your blank face turns to joy as he hands you a pouch.")
		}

		g.sln("")
		g.lln("  `0YOU GET `%" + prettyInt(3*g.player.Level) + " `0GEMS FOR YOUR TROUBLE.")
		g.player.Gem += 3 * g.player.Level
		if g.player.Gem > 2000000000 {
			g.player.Gem = 2000000000
		}
		g.sln("")
		if g.player.Sex == "M" {
			g.logLine("  `0" + g.player.Name + " `2saved a princess today!")
		} else {
			g.logLine("  `0" + g.player.Name + " `2saved a prince today!")
		}
		g.tournamentCheck()
	} else {
		switch g.random(2) {
		case 0:
			chamber("tower-chest")
			g.lln("  `2The room is empty, save a giant chest in the middle.")
			// DIFF: This didn't decrease your HP if it was less than 4...
			g.player.HP = g.player.HP / 4
			if g.player.HP < 1 {
				g.player.HP = 1
			}
			g.sln("")
			g.lln("  `%\"Hello?  Anybody home?\" `2you call softly.")
			g.sln("")
			g.sln("  You jump in surprise when you hear a voice answer - from the chest.")
			g.sln("")
			g.lln("  `0\"Help me!  I'm in here!  I wrote the note!\"`2 the voice pleads.")
			g.sln("")
			page()
			g.lln("  `%\"Um, how did you write the note from in there?\" `2you wonder out loud.")
			g.sln("")
			g.lln("  `0\"Nevermind that!  Just help me!\"")
			g.sln("")
			page()
			g.lln("  `%\"Fine.\" `2you open the chest.  Surprisingly, there is not a fair")
			if g.player.Sex == "M" {
				g.sln("  maiden inside.  Instead, you find a..")
			} else {
				g.sln("  prince inside.  Instead, you find a..")
			}
			g.sln("")
			page()
			chamber(pick(g.player.Sex == "M", "tower-holl-woman", "tower-holl"))
			if g.player.Sex == "M" {
				g.lln("  `%\"`bMY GOD A HOLL!  `%A HALF HUMAN HALF TROLL WOMAN!  NOOO!\" `2you ")
			} else {
				g.lln("  `%\"`bMY GOD A HOLL!  `%A HALF HUMAN HALF TROLL MAN!  NOOO!\" `2you ")
			}
			g.sln("  scream. ")
			g.sln("")
			page()
			if illustrated {
				g.lln("  `%The Holl attacks")
				g.sln("")
				g.foreground(2)
			} else {
				g.lln("`c                         `%THE UGLY PART")
				g.foreground(2)
				g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
			}
			if !g.Settings.CleanMode {
				if g.player.Sex == "M" {
					g.sln("  You are violated by this hairy beast.  Apparently she needs love")
				} else {
					g.sln("  You are violated by this hairy beast.  Apparently he needs love")
				}
				g.sln("  like anyone else.")
			} else {
				g.sln("  The thing beats you up.  Yeah.  Real bad.")
			}
			g.sln("")
			g.foreground(4)
			if g.player.Sex == "M" {
				g.sln("  YOU WEAKLY CRAWL AWAY FROM HER SOMETIME LATER.")
			} else {
				g.sln("  YOU WEAKLY CRAWL AWAY FROM HIM SOMETIME LATER.")
			}
			g.sln("")
			g.logLine("  `0" + g.player.Name + " `2had a nasty run in with a Holl!")
			g.more()
			return
		case 1:
			chamber(pick(g.player.Sex == "M", "tower-chess-women", "tower-chess-men"))
			if brief {
				g.sln("  Just a game of chess. Wrong castle! You leave empty-handed.")
				break
			}
			g.foreground(10)
			if g.player.Sex == "M" {
				g.sln("  You see two beautiful women playing chess.")
				g.sln("")
				g.lln("  `%\"Hello, ladies.  Which one of you needs rescuing?\" `2you ask politely.")
			} else {
				g.sln("  You see two handsome men playing chess.")
				g.sln("")
				g.lln("  `%\"Hello, boys.  Which one of you needs rescuing?\" `2you ask politely.")
			}
			g.sln("")
			page()
			g.lln("  `0\"Neither!\" `2they chime.")
			g.sln("")
			if g.player.Sex == "M" {
				g.lln("  `2You scratch your chin in confusion.  `%\"So where is the damn damsel")
			} else {
				g.lln("  `2You scratch your chin in confusion.  `%\"So where is the stinkin' prince")
			}
			g.sln("  in distress?!\"")
			g.sln("")
			page()
			g.lln("  `0At this moment, a messenger bursts through the broken doorway.")
			g.sln("")
			g.lln("  `5\"My friends, I bear terrible news - `%" + castles[castle] + "`5 has been")
			g.lln("  attacked.  Your father the King is dead.\" `2the messenger is now audibly")
			g.sln("  sobbing.")
			g.sln("")
			page()
			g.lln("  `%\"Ah.  Yes.  Well, this is all very tragic, but I uh, need to be going.\" `2you")
			g.sln("  stutter uncomfortably.")
			g.sln("")
			g.foreground(10)
			if g.player.Sex == "M" {
				g.sln("  The now ashen white faced women look at you dumbfounded as you make")
			} else {
				g.sln("  The now ashen white faced men look at you dumbfounded as you make")
			}
			g.sln("  your exit.")
		}
		g.sln("")
		if g.player.Sex == "M" {
			g.logLine("  `0" + g.player.Name + " `2showed courage today by trying to save a princess.")
		} else {
			g.logLine("  `0" + g.player.Name + " `2showed courage today by trying to save a prince.")
		}
	}
	g.more()
}

// forestFlowerGarden is forest()'s flower_garden().
func (g *Game) forestFlowerGarden() {
	defer g.location(forestScene("flower-garden"))()
	var ich string
	var message string
	var pname string
	fname := g.gamedir("garden.lrd")

	g.sln("")
	g.sln("")
	g.foreground(15)
	g.sln("  Event In The Forest")
	g.lln("`0-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
	g.foreground(2)
	g.sln("  You find a beautiful Garden, and decide to take a little rest...")
	g.sln("  You drink from the brook, and smell the flowers.")
	g.sln("")
	g.foreground(15)
	g.sln("  YOU ARE REFRESHED, AND GET ONE MORE FOREST FIGHT FOR TODAY!")
	g.sln("")
	g.player.ForestFights += 1
	if g.player.ForestFights > 32000 {
		g.player.ForestFights = 32000
	}
	if g.player.HP < g.player.HPMax {
		g.player.HP = g.player.HPMax
	}
	g.more()
	g.lln("  `0You notice the flowers seem to be arranged.")
	ich = g.yesNoPrompt("  Study them?", " [`%Y`2] : `%", "Y")
	if ich == "Y" {
		g.sclrscr()
		g.sln("")
		g.sln("")
		g.lln("  `%Understanding Petals & Dew`2")
		g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
		g.fmutex(fname)
		if !fileExists(fname) {
			// game_or_exec('gstart.lrd'): the sysop's copy, else
			// the one built into the binary.
			if b, err := g.assetBytes("gstart.lrd"); err == nil {
				_ = os.WriteFile(fname, b, 0o644)
			}
		}
		if !fileExists(fname) {
			_ = os.WriteFile(fname, []byte("  `0Fairy Tisha         `%-\"`0Oooh!  I love flowers!  And I love to kiss.`%\"\n"), 0o644)
		}
		// DIFF: No more prompt since we're holding a lock.
		g.displayFile(fname, !g.PlainConsole, false)
		g.rfmutex(fname)
		g.sln("")
		ich = g.yesNoPrompt("  `0Arrange them yourself?", " [`%N`2] : `%", "N")
		if ich == "Y" {
			g.lln("  `2What would you like them to symbolize?")
			g.sw("  ")
			message = g.getstr(0, 0, 53, 1, 15, "", GetStrOpts{Prompt: "flower_message"})
			if g.Settings.FunkyFlowers {
				message = strings.ReplaceAll(message, "``", "")
			} else {
				message = g.cleanPlayerText(message)
			}
			g.sln("")
			g.sln("")
			// DIFF: This was after the length check...
			message = strings.TrimRight(message, " ")
			if dispLen(message) < 3 {
				g.sln("  You decide to arrange later.")
				g.sln("")
				g.more()
			} else {
				pname = spacePad(g.player.Name, 20)
				g.fmutex(fname)
				lines, ok := readLines(fname)
				if !ok {
					g.fatalf("Unable to open %s", fname)
				}
				lines = append(lines, "  `0"+pname+"`%-\"`0"+message+"`r0`%\"")
				for len(lines) > 20 {
					lines = lines[1:]
				}
				if err := writeLines(fname, lines...); err != nil {
					g.fatalf("Unable to open %s", fname)
				}
				g.rfmutex(fname)
				g.sln("")
				g.sln("")
			}
		}
	}
}

func (g *Game) forestTradeHorses() {
	defer g.location(forestTrader)()
	for {
		tmp := g.player.Level * 10000
		if g.illustratedLayout() {
			g.sclrscr()
			g.sln("")
		} else {
			g.lln("`c  `%Event In The Forest`0")
			g.lln("`l")
			g.sln("")
		}
		g.lln("  `2Walking through the forest, you stumble across a clearing in the woods.")
		g.sln("  Looking around, you see a small man and a lot of horses. The man walks up")
		g.lln("  to you and asks you, \"`0What can I do for you, mmhmm?`2\"")
		g.sln("")
		if !g.illustratedLayout() {
			g.lln("  `2(`0B`2)uy a horse")
			g.lln("  `2(`0S`2)ell your horse")
			g.lln("  `2(`0G`2)o back to the forest")
			g.sln("")
			g.lw("  `0Your command `2[`0GBS`2] : ")
		}
		g.sess.ConsolePrompt("horse_dealer")
		ich := strings.ToUpper(g.illustratedKey(command("B", "Buy a horse"), command("S", "Sell your horse"), command("G", "Back to the forest")))
		if !strings.Contains("GBS", ich) {
			ich = "G"
		}
		if !g.illustratedLayout() {
			g.sln(ich)
		}
		switch ich {
		case "B":
			if g.player.Horse {
				g.sln("")
				g.lln("  `2\"`0Now, now. You already have a horse and I cannot sell you another.`2\"")
				g.sln("")
				g.moreNomail()
				break
			}
			g.sln("")
			g.lw("  `2\"`0Buy one of my horses for`% " + prettyInt(tmp) + "`0?`2\" ")
			ich = g.yesNoKey("Y", "Yes", "No")
			if !g.illustratedLayout() {
				g.sln(ich)
			}
			if ich == "N" {
				g.lln("  `2\"`0Okay, mmhmm, maybe some other time.`2\"")
				g.moreNomail()
				break
			}
			if g.player.Gold < tmp {
				g.lln("  `2Chuckling, the hairyfoot says to you `2\"`0I am sorry, mmhmm, but I cannot")
				g.lln("  make a deal with someone that does not have enough money.`2\"")
				g.sln("")
				g.moreNomail()
				break
			}
			g.player.Gold -= tmp
			g.player.Horse = true
			g.sln("")
			g.lln("  `2\"`0Good deal! Mmhmm, there you are.`2\"")
			g.sln("")
			g.moreNomail()
		case "S":
			if !g.player.Horse {
				g.sln("")
				g.lln("  `2The happy look on the gnome's face goes sour. \"`0I am sorry, mmhmm,")
				g.lln("  but I cannot make a deal with someone that does not have a horse.`2\"")
				g.sln("")
				g.moreNomail()
				break
			}
			tmp = g.player.Level * 5000
			g.sln("")
			g.lw("  `2\"`0Sell your horse for`% " + itoa(tmp) + "`0?`2\" ")
			ich = g.yesNoKey("Y", "Yes", "No")
			if !g.illustratedLayout() {
				g.sln(ich)
			}
			if ich == "N" {
				g.sln("")
				g.lln("  `2\"`0Okay.. Maybe some other time..`2\"")
				g.sln("")
				g.moreNomail()
				break
			}
			g.player.Gold += tmp
			g.player.Horse = false
			g.sln("")
			g.lln("  `2\"`0Thank you, kind person. Here is the `%" + itoa(tmp) + "`0 gold I promised.`2\"")
			g.sln("")
			if g.illustratedLayout() {
				g.moreNomail()
			}
		case "G":
			g.sln("")
			g.lln("  `0\"Good day, kind person. May the Beast not play a deadly part in")
			g.lln("  your future, mmhmm.\"")
			g.sln("")
			g.moreNomail()
			g.sclrscr()
			return
		}
	}
}
