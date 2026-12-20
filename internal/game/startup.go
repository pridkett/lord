package game

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pridkett/doorgames-common/door"
)

// warriorsOnNow is warriors_on_now(): who is playing right now.  inhello
// tells the others that the player has arrived.
func (g *Game) warriorsOnNow(inhello bool) {
	var on []*Player

	g.sln("")
	g.foreground(15)
	g.background(0)
	g.sln("                         Warriors in the Realm Now")
	g.lln("`2-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
	for _, op := range g.allPlayers() {
		if op.Name != "X" && op.OnNow {
			on = append(on, op)
		}
	}
	for _, op := range on {
		g.lln("  `0" + spacePad(op.Name, 25) + "   `2Arrived At`%                   " + op.TimeOn)
		if inhello && op.Record != g.player.Record {
			g.mailTo(int64(op.Record), "`0  "+g.player.Name+" `2has entered the realm.")
		}
	}
	if g.rip {
		g.moreNomail()
	}
}

// showLog is show_log(): today's (and yesterday's) happenings.
func (g *Game) showLog() {
	defer g.location(chronicle)()
	var ch string

	g.createLog(false)

	doLog := func(today bool) {
		if g.remote != nil {
			now := g.now()
			start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			command := "GetLogFrom " + itoa(start.UnixMilli())
			if !today {
				command = "GetLogRange " + itoa(start.AddDate(0, 0, -1).UnixMilli()) + " " + itoa(start.UnixMilli()-1)
			}
			g.showLordBuffer(string(g.remote.data(command, "LogData")), false, false)
			return
		}
		if !today {
			g.showLordFile(g.gamedir("logold.lrd"), false, false)
		} else {
			g.showLordFile(g.gamedir("lognow.lrd"), false, false)
		}
	}

	for {
		if g.rip {
			g.lrdrip("W2")
		}
		g.sclrscr()
		g.sln("")
		g.sln("")
		doLog(true)
		for {
			g.sln("")
			g.foreground(2)
			if g.rip {
				g.lw("  Make a choice : ")
			} else {
				g.lw("`2  (`5C`2)ontinue   (`5T`2)odays happenings again  (`5Y`2)esterdays `0[`5C`0] : ")
			}
			g.sess.ConsolePrompt("daily_news")
			ch = strings.ToUpper(g.illustratedKey(command("C", "Continue"), command("T", "Today"), command("Y", "Yesterday")))
			if !strings.Contains("TY", ch) {
				ch = "C"
			}
			if !g.rip {
				g.sw(ch)
			}
			if ch == "T" {
				break
			}
			if ch == "Y" {
				if g.remote == nil && !fileExists(g.gamedir("logold.lrd")) {
					g.sln("")
					g.sln("")
					g.sln("  Apparently nothing of importance happened yesterday.")
				} else {
					g.sclrscr()
					g.sln("")
					g.sln("")
					doLog(false)
				}
			}
			if ch == "C" {
				break
			}
		}
		if ch == "C" {
			break
		}
	}
	g.sln("")
}

// showStats is show_stats(): the player's stats screen.
func (g *Game) showStats() {
	defer g.location(warriorFolio)()
	p := g.player

	g.sclrscr()
	g.sln("")
	if g.rip {
		g.lrdrip("W1")
	}
	g.lln("`%  " + p.Name + "`2's Stats...")
	g.lln("`0-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
	g.lln("  `2Experience   : `0" + prettyInt(p.Exp))
	g.lln("`2  Level        : `0" + spacePad(prettyInt(p.Level), 17) + " `2HitPoints          : `0" + prettyInt(p.HP) + "`2 of `0" + prettyInt(p.HPMax))
	g.lln("`2  Forest Fights: `0" + spacePad(prettyInt(p.ForestFights), 17) + " `2Player Fights Left : `0" + prettyInt(p.PvPFights))
	g.lln("`2  Gold In Hand : `0" + spacePad(prettyInt(p.Gold), 17) + " `2Gold In Bank       : `0" + prettyInt(p.Bank))
	baseStr, baseDef := weaponShop.abilityAfterSale(g), armourShop.abilityAfterSale(g)
	g.lln("`2  Weapon       : `0" + spacePad(p.Weapon, 17) + " `2Attack Strength    : `0" + prettyInt(p.Str) + " (base " + prettyInt(baseStr) + ")")
	g.lln("`2  Armour       : `0" + spacePad(p.Arm, 17) + " `2Defensive Strength : `0" + prettyInt(p.Def) + " (base " + prettyInt(baseDef) + ")")
	g.lln("`2  Charm        : `0" + spacePad(prettyInt(p.Cha), 17) + " `2Gems               : `0" + prettyInt(p.Gem))
	// Snapshot only after the numbered rows have been displayed. A page
	// break or incoming mail must still use its own ordinary prompt.
	g.consoleView(warriorView{
		Name: dispStr(p.Name), Level: p.Level, Experience: p.Exp, HP: p.HP, MaxHP: p.HPMax,
		ForestFights: p.ForestFights, PlayerFights: p.PvPFights, Gold: p.Gold, Bank: p.Bank,
		Weapon: dispStr(p.Weapon), Armour: dispStr(p.Arm), Strength: p.Str, Defense: p.Def,
		BaseStrength: baseStr, BaseDefense: baseDef,
		Charm: p.Cha, Gems: p.Gem,
	})
	g.sln("")
	g.getState(false)
	if g.state.MarriedToViolet == int64(p.Record) {
		g.lln("  `2You are married to `#Violet`2.")
		g.sln("")
	}
	if g.state.MarriedToSeth == int64(p.Record) {
		g.lln("  `2You are married to `%Seth Able`2.")
		g.sln("")
	}
	if p.MarriedTo != -1 {
		// DIFF: lord.js tests for undefined, but player_get returns null for
		// a missing record and the next line throws; skip it instead.
		if tp := g.playerGet(p.MarriedTo); tp != nil {
			g.lln("  `2You are married to `%" + tp.Name + "`2.")
			g.sln("")
		}
	}
	if p.Kids == 1 {
		g.lln("  `2You have `01`2 child.")
		g.sln("")
	}
	if p.Kids > 1 {
		g.lln("  `2You have `0" + prettyInt(p.Kids) + "`2 children.")
		g.sln("")
	}
	if p.Horse {
		g.lln("  `2You are on `%horseback`2.")
	}
	if p.HasFairy {
		g.lln("  `2You have a `#fairy`2 in your pocket.")
	}
	skill := func(label string, level, sk int64) {
		if level > 0 || sk > 0 {
			g.lw(label)
			if sk == 0 {
				g.sw("NONE       ")
			} else if sk >= 40 {
				g.sw("MASTERED   ")
			} else if sk > 0 {
				g.sw(spacePad(prettyInt(sk), 11))
			}
			g.lln("`2 Uses Today: (`0" + prettyInt(level) + "`2)")
		}
	}
	skill("`2  Death Knight Skills: `0", p.LevelW, p.SkillW)
	skill("`2  The Mystical Skills: `0", p.LevelM, p.SkillM)
	skill("`2  The Thieving Skills: `0", p.LevelT, p.SkillT)
	switch p.Clss {
	case 1:
		g.lln("  `0You are currently interested in `%Death Knight`0 skills.")
	case 2:
		g.lln("  `0You are currently interested in `%The Mystical`0 skills.")
	case 3:
		g.lln("  `0You are currently interested in `%The Thieving`0 skills.")
	}
	if p.Amulet {
		g.lln("  `2You are wearing an `%Amulet of Accuracy`2.")
		g.sln("")
	}
	g.more()
}

var digitsRE = regexp.MustCompile(`^[0-9]+$`)

// hello is hello(): the player enters the realm.
func (g *Game) hello() {
	p := g.player
	no := g.gamedir("nodeon." + itoa(g.Ctx.Node))

	fileRemove(g.gamedir("quote" + itoa(p.Record) + ".lrd"))
	fileRemove(g.gamedir("msg" + itoa(p.Record) + ".lrd"))
	fileRemove(g.gamedir("temp" + itoa(p.Record)))

	if g.Settings.SafeNode {
		if fileExists(no) {
			if lines, ok := readLines(no); ok {
				tmp := ""
				if len(lines) > 0 {
					tmp = lines[0]
				}
				if digitsRE.MatchString(tmp) {
					n, _ := jsParseInt(tmp)
					if n != int64(p.Record) {
						if op := g.playerGet(n); op != nil {
							op.OnNow = false
							op.Put()
						}
					}
				}
			}
		}
		if writeLines(no, itoa(p.Record)) == nil {
			g.cleanupFiles = append(g.cleanupFiles, no)
		}
	}

	if g.rip {
		g.lrdrip("W1")
	}
	g.sln("")
	// NOTE: Likely wrap checks... not needed.
	if p.Bank < 0 {
		p.Bank = 0
	}
	if p.Gold < 0 {
		p.Gold = 0
	}
	if p.Exp < 0 {
		p.Exp = 0
	}
	p.OnNow = true
	p.Put()

	p.TimeOn = g.now().Format("03:04") // strftime('%I:%M', time())
	p.Put()
	g.warriorsOnNow(true)
	g.sln("")
	g.createLog(false)
	if p.Time == g.state.Days {
		g.foreground(2)
		g.sln("")
		g.sln("  You have already been on today.")
		if p.Inn {
			g.sln("  You wake up early, sheathe your weapon, and head down to the bar.")
		}
		if p.isDead() {
			p.Dead = true
			g.lln("  `2You have been `4killed`2 today.  You will not be allowed")
			g.sln("  to play until TOMORROW.")
			p.OnNow = false
			p.Put()
		}
		g.sln("")
	} else {
		g.wakeUp()
	}
	if p.MarriedTo > -1 {
		op := g.playerGet(p.MarriedTo)
		// DIFF: lord.js throws when the spouse's record doesn't exist; treat
		// that like a deleted spouse.
		if op == nil || op.Name == "X" {
			g.sln("")
			g.lln("  `2Your lover has been declared MISSING!")
			g.sln("")
			g.lln("  `%YOU FEEL HEARTBROKEN!  (CHARM DROPS 50%)")
			g.sln("")
			p.MarriedTo = -1
			p.Cha = p.Cha / 2
			g.moreNomail()
		}
	}
	g.moreNomail()
	g.showStats()
	if g.mailCheck() {
		g.sln("")
		g.lln("  `%You have mail today!")
		g.sln("")
		g.moreNomail()
		g.checkMail()
	}
	g.showLog()
	if p.Clss == 0 {
		g.sln("")
		g.sln("")
		g.sln("  ** You feel listless, you need a goal in life **")
		p.Clss = g.chooseProfession(false)
	}
	p.Put()
}

// newPlayer is new_player(): create a character for a new caller.
func (g *Game) newPlayer() {
	defer g.location(recruit)()
	g.sclrscr()
	g.sln("")
	g.sln("")
	g.sln("                      ** Welcome to the realm new warrior! **")
	name := g.chooseWarriorName()
	sex, class := g.chooseWarriorProfession(name)
	for {
		switch g.registerWarrior(name, sex, class) {
		case registrationNameTaken:
			g.sln("  Another warrior just took that name. Please choose another.")
			name = g.chooseWarriorName()
		case registrationAccountTaken:
			g.sln("  This account already has a warrior. Re-enter LORD to play.")
			g.moreNomail()
			g.exit(0)
		case registrationFull:
			g.sln("  The realm is full. Please try again after daily maintenance.")
			g.moreNomail()
			g.exit(0)
		case registrationCreated:
			g.hello()
			return
		}
	}
}

func (g *Game) chooseWarriorName() string {
	for {
		g.sln("")
		g.sln("")
		g.lln("  `0What would you like as an alias? ")
		g.lln("")
		g.lw("  `2Name: `%")
		name := g.consoleGetstr(GetStrOpts{Len: 20})
		if name == "" {
			g.sln("")
			g.lln("  `)YOU'RE NOTHING BUT A WEENIE!")
			g.sln("")
			g.exit(0)
		}
		g.foreground(10)
		name = strings.TrimSpace(name)
		name = g.cleanPlayerText(name)
		if len(name) > 18 {
			g.sln("  Try a shorter name!")
			g.sln("")
		} else if utf8.RuneCountInString(name) < 3 {
			g.sln("  Try a longer name!")
			g.sln("")
		} else if dispLen(name) < 3 {
			g.sln("  You are such a sneaky boy.  Yet so simplistic.")
			g.sln("")
		} else {
			inUse := false
			for _, tp := range g.allPlayers() {
				if dispStr(tp.Name) == dispStr(name) {
					g.sln("")
					g.lln("  `2You recall hearing that another warrior currently goes by that name.  Not")
					g.lln("  wanting to dishonor `0" + tp.Name + " `2you decide to pick another.")
					g.sln("")
					inUse = true
					break
				}
			}
			if !inUse {
				if g.checkName(name) {
					question := "  `0" + name + "`2?"
					if g.illustratedLayout() {
						g.lln(question)
					} else {
						g.lw(question + " `2[`0Y`2] : `%")
					}
					ch := g.yesNoKey("Y", "Use this name", "Change name")
					if !g.illustratedLayout() {
						g.foreground(15)
						g.sln(ch)
					}
					g.foreground(10)
					if ch == "Y" {
						return name
					}
				}
			}
		}
	}
}

func (g *Game) chooseWarriorProfession(name string) (string, int64) {
	g.lw("  `2And your gender?  (`0M`2/`0F`2) [`0M`2]: `%")
	ch := strings.ToUpper(g.illustratedKey(command("M", "Male"), command("F", "Female")))
	if ch != "F" {
		ch = "M"
	}
	g.sln(ch)
	if ch == "M" {
		switch g.random(5) {
		case 0:
			g.lln("  With a name like \"" + name + "`0\", no one is going to believe it.")
		case 1:
			g.sln("  ALL RIGHT!!  A member of the more ADVANCED sex.  You had better win.")
		case 2:
			g.sln("  Good.  Men rule this earth.  We own and run EVERYTHING.")
		case 3:
			g.sln("  Then don't be wearing any dresses, eh.")
		case 4:
			g.sln("  Very good.  If a woman ever beats you in battle, go into exile.")
		}
	} else {
		switch g.random(5) {
		case 0:
			g.sln("  Good.  Teach those men that they do NOT rule the world.")
		case 1:
			g.sln("  ALL RIGHT!!  A member of the more ADVANCED sex.  You had better win.")
		case 2:
			g.sln("  Excellent.  Taunt the men, tease them, and break their hearts!")
		case 3:
			g.sln("  Be warned, you are going to have to fight, kill and maim here.")
		case 4:
			g.sln("  Good.  There are way too many men in this land..")
		}
	}
	g.sln("")
	return ch, g.chooseProfession(false)
}

// loadPlayer is load_player(): find the caller's character; with create,
// offer to make one.
func (g *Game) loadPlayer(create bool) {
	found := g.findAccount()
	// DIFF: lord.js leaves `player` set to the last record it looked at
	// when there is no match, so later code (the WEENIE exit in
	// new_player, check_gameover, the exit handler) marks some other
	// warrior offline.  The player stays unset here instead.
	g.player = found
	if found == nil {
		if create && g.ExistingOnly {
			g.sess.ConsoleEndReason("no_warrior")
			return
		}
		if create {
			g.sclrscr()
			if g.rip {
				g.lrdrip("W5")
			}
			g.sln("")
			g.sln("")
			g.foreground(15)
			g.sln("  Joining The Game")
			g.foreground(10)
			g.sln("-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-")
			g.foreground(2)
			g.sln("  You have never visited the realm before.  Do you want to join this place")
			g.sln("  of Dragons, Knights, Magic, Friends & Foes and Good & Evil?")
			g.sln("")
			if !g.illustratedLayout() {
				g.lln("  `2(`0Y`2)es.")
				g.lln("  `2(`0N`2)o.")
				g.sln("")
				g.foreground(10)
				g.lw("  `2Your choice?  `2[`0Y`2] : `%")
			}
			ch := g.yesNoKey("Y", "Join the realm", "Go back")
			if !g.illustratedLayout() {
				g.sln(ch)
			}
			if ch != "Y" {
				g.quitMsg()
				g.exit(0)
			}
			g.newPlayer()
		}
		return
	}

	p := g.player
	if !g.holdOnline(p.Record) {
		g.sln("  This warrior is already playing on another node.")
		g.moreNomail()
		g.exit(0)
	}
	g.onExitArmed = true
	p.Lock()
	p.ReLoad()
	p.OnNow = true
	p.Put()
	p.UnLock()
	f := g.gamedir("battle" + itoa(p.Record) + ".rec.lock")
	if g.remote == nil && mutexHeld(g.gamedir("battle"+itoa(p.Record)+".rec")) {
		if lines, ok := readLines(f); ok && len(lines) > 0 {
			n, _ := jsParseInt(lines[0])
			op := g.playerGet(n)
			// DIFF: lord.js throws if the lock names no player.
			if op != nil {
				g.lln("  `%" + op.Name + "`2 is currently battling you")
				for {
					g.mswait(500)
					p.ReLoad()
					op.ReLoad()
					g.sw("\r")
					g.con.Print("\r")
					g.con.ClearEOL()
					g.lw("Your HP: " + prettyInt(p.HP) + "\tHis HP: " + prettyInt(op.HP))
					if !mutexHeld(g.gamedir("battle" + itoa(p.Record) + ".rec")) {
						break
					}
				}
			}
		}
	}
	g.hello()
}

// showAlone is show_alone().
func (g *Game) showAlone() {
	alone := true

	for _, tp := range g.allPlayers() {
		if tp.OnNow {
			alone = false
		}
	}
	if !alone {
		g.lln(center("`0You are `%NOT ALONE`0 here.  `2(Someone else is playing also)"))
	}
}

// DIFF: The gate precedes createLog. Preview the single rollover due
// on entry without running maintenance for visitors who leave here.
func (g *Game) dayOnEntry() int64 { return g.entryDay(g.state) }

func (g *Game) entryDay(st *State) int64 {
	if st.LogDate != g.tday() || (g.remote == nil && !fileExists(g.gamedir("lognow.lrd"))) {
		return st.Days + 1
	}
	return st.Days
}

// introMenu is intro_menu(): the title-screen menu.
func (g *Game) introMenu() string {
	var ch string

	for {
		if !g.rip && !g.lightbars() && !g.illustrated {
			g.sln("")
			g.lln("                         `2(`0E`2)nter the realm of the Dragon")
			g.lln("                         `2(`0I`2)nstructions")
			g.lln("                         `2(`0L`2)ist Warriors")
			g.lln("                         `2(`0S`2)tory")
			g.lln("                         `2(`0A`2)bout the Go edition")
			g.lln("                         `2(`0Q`2)uit back to BBS")
		}
		if g.illustrated {
			g.sclrscr()
			g.sln("")
			g.lln("  `%LORD " + Version)
			g.sln("")
			g.lln("  `2Inactive warriors leave after `%" + itoa(g.Settings.DeleteDays) + " `2days.")
			g.sln("")
			g.showAlone()
			ch = g.illustratedMenuKey(introChoices)
		} else if g.lightbars() {
			menu := introChoices
			menu.Subtitle = "LORD " + Version
			menu.Info = []string{"Day " + itoa(g.dayOnEntry()) + " in the realm", "Inactive warriors leave after " + itoa(g.Settings.DeleteDays) + " days."}
			ch = g.menuKey(menu, "Q")
		} else {
			for {
				g.sln("")
				g.lw("                         `2Your choice, warrior? [`0E`2]: `%")
				g.sess.ConsolePrompt("realm_gate")
				ch = strings.ToUpper(g.getkey())
				if !strings.Contains("ASE\rILQ1234567890", ch) {
					g.sln("")
					g.sln("")
					g.lln(center("`2Try entering a valid option, it might actually do something."))
					continue
				}
				break
			}
		}
		g.sln(ch)
		switch ch {
		case "1":
			g.lrdfile("INTRO1")
		case "2":
			g.lrdfile("DRAG")
		case "3":
			g.lrdfile("INTRO2")
		case "4":
			g.lrdfile("DRAGON3")
		case "5":
			g.lrdfile("SM-LORD")
		case "6":
			g.lrdfile("LORD")
		case "7":
			g.lrdfile("FOOT")
		case "8":
			g.lrdfile("DEMON")
		case "9":
			g.lrdfile("LONGINTRO")
		case "0":
			g.lrdfile("ACCESSD")
		case "Q":
			g.quitMsg()
		case "S", "A", "I":
			switch ch {
			case "S":
				g.story()
			case "I":
				g.instructions()
			case "A":
				g.readDocuments("about")
			}
			if g.rip {
				g.lrdrip("LOGON")
			}
		case "L":
			if !fileExists(g.gamedir("player.bin")) {
				g.sln("")
				g.sln("")
				g.lln(center("The game has never been played before."))
			} else {
				tf := g.gamedir("tempn" + itoa(g.Ctx.Node))
				g.generateRankings(tf, true, true, false)
				g.sclrscr()
				if g.rip {
					g.lrdrip("W1")
				}
				g.displayFile(tf, true, true)
				fileRemove(tf)
				if g.lightbars() || g.illustrated {
					g.moreNomail()
				}
				if g.rip {
					g.sln("")
					g.getkey()
					g.lrdrip("LOGON")
				}
				g.sln("")
				g.sln("")
			}
		}
		if (g.lightbars() || g.illustrated) && len(ch) == 1 && ch[0] >= '0' && ch[0] <= '9' {
			g.moreNomail()
		}
		if strings.Contains("E\rQ", ch) {
			break
		}
	}
	return ch
}

// checkGameover is check_gameover(): the game has been won; show the
// winner and leave.
func (g *Game) checkGameover() {
	g.getState(false)
	if g.state.WonBy >= 0 {
		wb := g.playerGet(g.state.WonBy)
		g.loadPlayer(false)
		if g.player == nil {
			// DIFF: lord.js uses {Record:-1}, whose missing put() throws
			// below; this player's Put does nothing.
			g.player = &Player{Record: -1}
		}
		g.lrdfile("WIN")
		g.moreNomail()
		g.lln("`c                      `%PAY HOMAGE TO YOUR BETTER!     ")
		g.sln("")
		g.lln("  `0The incredible warrior whose deeds will grace every tongue of")
		g.sln("  every minstrel in every town every song of every day is the master")
		wbName := ""
		if wb != nil {
			wbName = wb.Name
		}
		g.lln("  warrior known as `%" + wbName + "`2.  ")
		g.sln("")
		g.moreNomail()
		if g.state.WonBy == int64(g.player.Record) {
			g.lln("  `0You smile modestly.  If only people knew, that incredible")
			g.sln("  warrior was you.")
		} else {
			g.lln("  `2You bow your head in reverence - vowing to follow the teachings")
			g.sln("  of this great person - to learn whatever this Godlike wonder can")
			g.sln("  show you.")
			g.sln("")
			g.lln("  `#(ASK YOUR SYSOP TO USE THE (R)ESET OPTION IN LORDCFG.EXE)`%")
		}
		g.sln("")
		g.moreNomail()
		g.player.OnNow = false
		g.player.Put()
		g.exit(0)
	}
}

// start is start(): the door's entry point after cmdline().
func (g *Game) start() {
	g.checkLockout()
	g.loadWordReplacements()
	g.openRemoteRealm()
	if g.remote != nil && g.sess != nil && g.sess.AdminOnly() {
		return
	}
	g.buildTxtIndex()
	g.buildRipIndex()
	if g.remote == nil && g.sess != nil {
		play, err := g.administration()
		if errors.Is(err, door.ErrHangup) || errors.Is(err, door.ErrTimeUp) {
			return
		}
		if err != nil {
			panic(err)
		}
		if !play {
			return
		}
	}
	g.detectRip()
	g.showLocation(realmGate)

	// Should this allow a global file?
	if hf := g.gamedir("hello.lrd"); fileExists(hf) {
		g.displayFile(hf, false, false)
	}

	g.sclrscr()

	if g.rip {
		g.lrdrip("INTRO")
	} else if g.illustrated {
		g.sln("")
		g.lln("  `0The realm awaits.")
	} else {
		switch g.random(10) {
		case 0:
			g.lrdfile("INTRO1")
		case 1:
			g.lrdfile("DRAG")
		case 2:
			g.lrdfile("INTRO2")
		case 3:
			g.lrdfile("DRAGON3")
		case 4:
			g.lrdfile("SM-LORD")
		case 5:
			g.lrdfile("LORD")
		case 6:
			g.lrdfile("FOOT")
		case 7:
			g.lrdfile("DEMON")
		case 8:
			g.lrdfile("LONGINTRO")
		case 9:
			g.lrdfile("ACCESSD")
		}
	}
	g.sess.ConsolePrompt("more")
	g.illustratedKey(command("\r", "Continue"))
	g.sclrscr()
	if g.rip {
		g.lrdrip("LOGON")
	} else if !g.illustrated {
		g.sln("")
		g.sln("")
		g.lln(center("`0L`2egend `0O`2f The `0R`2ed `0D`2ragon"))
		g.sln("")
	}
	g.getState(false)
	g.sweepOffline()
	if !g.rip && !g.illustrated {
		days := g.dayOnEntry()
		g.lln(center("`2The current game has been running `0" + itoa(days) + "`2" + pick(days == 1, " day.", " days.")))
		g.lln(center("`2Players are deleted after `0" + itoa(g.Settings.DeleteDays) + "`2 days of inactivity."))
		g.showAlone()
	}

	if g.introMenu() == "Q" {
		if g.player != nil {
			g.player.OnNow = false
			g.player.Put()
		}
		if g.rip {
			g.lrdrip("EXIT")
			g.getkey()
		}
		g.exit(0)
	}

	g.checkGameover()
	g.loadPlayer(true)
	if g.player != nil && g.rip {
		g.player.Expert = false
	}

	// DIFF: lord.js would throw here if load_player(true) left no player;
	// it can't (declining exits), but guard anyway.
	if g.player != nil && g.player.OnNow {
		if !g.player.isDead() {
			g.resumeIGM()
			if !g.player.isDead() {
				g.main()
			}
		}

		g.player.OnNow = false
		g.player.Put()
		g.sclrscr()
		g.sln("")
		g.sln("")
		g.generateRankings(g.gamedir("scores.lrd"), true, false, false)
		g.sln("  Leaving the realm.")
	}
}
