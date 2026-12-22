package game

import (
	"image"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/pridkett/lord/internal/rip"
)

func TestBoardArtworkPreference(t *testing.T) {
	t.Setenv("AFTERBAUD_LORD_GRAPHICS", "")
	t.Setenv("LORD_GRAPHICS", "")
	t.Setenv("AFTERBAUD_LEGACY_GRAPHICS", "0")
	if got := graphicsPreference(); got != "" {
		t.Fatalf("default mode = %q", got)
	}
	t.Setenv("AFTERBAUD_LEGACY_GRAPHICS", "1")
	if got := graphicsPreference(); got != "rip" {
		t.Fatalf("classic mode = %q", got)
	}
	t.Setenv("LORD_GRAPHICS", "ansi")
	if got := graphicsPreference(); got != "ansi" {
		t.Fatalf("configured mode = %q", got)
	}
	t.Setenv("AFTERBAUD_LORD_GRAPHICS", "illustrated")
	if got := graphicsPreference(); got != "illustrated" {
		t.Fatalf("browser override = %q", got)
	}
}

func TestIllustratedLocationArt(t *testing.T) {
	scene := rip.NewIllustration()
	for _, place := range []illustratedLocation{
		realmGate, recruit, townSquare, duelingField, forestPath, forestTrader, forestCave, oliviaPortrait, forestFight, dragonLair, dragonAwake,
		redDragonInn, weaponsmith, armourer, bankVault, healersHut, trainingYard,
		chronicle, correspond, warriorFolio, darkTavern, cardTable, memorial,
	} {
		if err := scene.SetLocation(place.art, place.section, place.title); err != nil {
			t.Fatalf("%s: %v", place.title, err)
		}
		frame := scene.Display(nil, false, rip.IllustrationHUD{Health: 60})
		if got := frame.Bounds().Dy(); got != rip.IllustratedHeight {
			t.Fatalf("%s: frame height = %d", place.title, got)
		}
	}
}

func TestIllustratedPromptConsumesOnlyItsOwnClicks(t *testing.T) {
	term := newFakeTerm(false)
	g, done := detectSession(t, term)
	defer done()
	g.illustrated = true
	g.showLocation(realmGate)
	defer g.closeKitty()

	term.mu.Lock()
	// First button at the default 80x24 profile, followed by an unrelated key.
	term.reply("\x1b[<0;10;24MX")
	term.mu.Unlock()

	if got := g.getkey(command("E", "Enter the realm")); got != "E" {
		t.Fatalf("click yielded %q", got)
	}
	if got := g.getkey(); got != "X" {
		t.Fatalf("next prompt yielded %q", got)
	}
	if len(g.illustration.Choices) != 0 {
		t.Fatal("previous prompt left its choices active")
	}
}

func TestIllustratedForestEvents(t *testing.T) {
	t.Run("fairies", func(t *testing.T) {
		g, frames := illustratedFlow(t, "\rt\r\r\r")
		g.buildTxtIndex()
		g.showLocation(forestPath)
		g.rng = forestRoll(9, true)
		g.forestLookToKill()
		place := forestScene("fairies")
		intro := findIllustratedFrame(t, *frames, place, "\r")
		expectIllustratedRow(t, intro.image, 0, 184, "  EXTRA SPECIAL EVENT!")
		expectIllustratedRow(t, intro.image, 0, 204, "  Your journey is interrupted")
		findIllustratedFrame(t, *frames, place, "A,T")
		if g.illustratedAt != forestPath || (!g.player.HasFairy && g.player.HP != 1) {
			t.Fatal("trying to catch a fairy did not resolve and return to the forest")
		}
	})

	t.Run("already carrying a fairy", func(t *testing.T) {
		g, frames := illustratedFlow(t, "t")
		g.player.HasFairy = true
		g.showLocation(forestScene("fairies"))
		if ch := g.forestFairyChoice(); ch != "A" {
			t.Fatalf("choice = %q", ch)
		}
		findIllustratedFrame(t, *frames, forestScene("fairies"), "A")
	})

	t.Run("dragon lair", func(t *testing.T) {
		g, frames := illustratedFlow(t, "s?\x1b[<0;30;24M\rr")
		g.buildTxtIndex()
		g.player.Level = 12
		g.forest()
		lair := findIllustratedFrame(t, *frames, dragonLair, "A,R")
		expectIllustratedRow(t, lair.image, 0, 184, "  The dragon's lair opens")
		if g.player.SeenDragon || g.illustratedAt != townSquare {
			t.Fatal("running from the lair should return without fighting")
		}
	})

	t.Run("horse trader", func(t *testing.T) {
		g, frames := illustratedFlow(t, "l\t\rY\rS\x1b[<0;10;24M\rG\rR")
		g.rng = forestRoll(8, true)
		g.forest()

		if g.player.Horse || g.player.Gold != 15000 {
			t.Fatalf("buy and sell left horse=%t and gold=%d", g.player.Horse, g.player.Gold)
		}
		trader := findIllustratedFrame(t, *frames, forestTrader, "B,S,G")
		expectIllustratedRow(t, trader.image, 0, 184, "  Walking through the forest")
		findIllustratedFrame(t, *frames, forestTrader, "Y,N")
		findIllustratedFrame(t, *frames, forestPath, "L,H,R,V")
	})

	t.Run("Olivia", func(t *testing.T) {
		g, frames := illustratedFlow(t, "l\x1b[<0;10;24MI\r\rA\r\rR")
		g.Settings.Olivia = true
		g.rng = forestRoll(10, true)
		g.forest()

		if !g.player.Olivia {
			t.Fatal("asking Olivia who she is did not record the meeting")
		}
		intro := findIllustratedFrame(t, *frames, forestCave, "\r")
		expectIllustratedRow(t, intro.image, 0, 184, "  Your quest is interrupted")
		findIllustratedFrame(t, *frames, forestCave, "I,G")
		findIllustratedFrame(t, *frames, oliviaPortrait, "A,B")
		for _, frame := range *frames {
			if frame.place == oliviaPortrait && frame.keys == "\r" && hasIllustratedRow(frame.image, 0, 184, "  You sit next to the head") {
				return
			}
		}
		t.Fatal("missing Olivia's illustrated dialogue page")
	})

	t.Run("Bran", func(t *testing.T) {
		g, frames := illustratedFlow(t, "lrrrrrrrr")
		g.rng = forestRoll(7, false)
		g.forest()
		place := forestFight
		place.art = "bestiary/bran-the-warrior"
		frame := findIllustratedFrame(t, *frames, place, "A,S,R")
		if frame.hud.Rows[0][0] != "Enemy HP 15" || frame.hud.Rows[3][0] != "Fights 6" || !strings.HasPrefix(frame.hud.Rows[3][1], "Time ") {
			t.Fatalf("wrong combat stats: %v", frame.hud.Rows)
		}
		findIllustratedFrame(t, (*frames)[1:], forestPath, "L,H,R,V")
		if g.illustratedAt != townSquare || g.player.ForestFights != 6 {
			t.Fatalf("Run and Return left place=%s and fights=%d", g.illustratedAt.title, g.player.ForestFights)
		}
	})
}

func TestForestPortraits(t *testing.T) {
	scene := rip.NewIllustration()
	seen := make(map[string]string)
	for i := range monsterStats {
		op := &monsterStats[i]
		place := forestEncounter(op)
		if place == forestFight {
			t.Errorf("no portrait for %q", op.Name)
		}
		if name, ok := seen[place.art]; ok && name != op.Name {
			t.Errorf("%s and %s share %s", name, op.Name, place.art)
		}
		seen[place.art] = op.Name
		if err := scene.SetLocation(place.art, place.section, place.title); err != nil {
			t.Errorf("%s: %v", op.Name, err)
		}
	}
	for name, want := range map[string]string{
		"  `4wILd Boar`2 ":           "bestiary/wild-boar",
		"Toraks Son, Korak":          "bestiary/toraks-son-korak",
		"Clancy, Son Of Emporor Len": "bestiary/clancy-son-of-emperor-len",
		"Unknown Beast":              forestFight.art,
		"../forest/gem":              forestFight.art,
	} {
		if got := forestEncounter(&Player{Name: name}).art; got != want {
			t.Errorf("%q artwork = %q, want %q", name, got, want)
		}
	}
}

func TestForestEventPortraits(t *testing.T) {
	for _, tc := range []struct {
		roll int64
		art  string
	}{
		{0, "lost-traveler"}, {1, "gem-healer"}, {2, "gold-sack"},
		{3, "merry-men"}, {4, "gem"}, {7, "charm-stick"}, {13, "cutpurse"},
	} {
		t.Run(tc.art, func(t *testing.T) {
			g, frames := illustratedFlow(t, "n\r")
			g.showLocation(forestPath)
			g.rng = forestRoll(tc.roll, true)
			g.forestLookToKill()
			page := findIllustratedFrame(t, *frames, forestScene(tc.art), "\r")
			if !strings.HasPrefix(page.hud.Rows[3][1], "Time ") || g.illustratedAt != forestPath {
				t.Fatalf("timer = %q, returned to %s", page.hud.Rows[3][1], g.illustratedAt.art)
			}
		})
	}
}

func TestIllustratedTowerRescue(t *testing.T) {
	for _, tc := range []struct {
		destination int
		sex         string
		outcomeArt  string
		wrong       bool
		wrongRoll   int64
	}{
		{destination: 0, sex: "M", outcomeArt: "tower-princess"},
		{destination: 1, sex: "F", outcomeArt: "tower-prince"},
		{destination: 2, sex: "M", outcomeArt: "tower-holl-woman", wrong: true, wrongRoll: 0},
		{destination: 3, sex: "F", outcomeArt: "tower-chess-men", wrong: true, wrongRoll: 1},
		{destination: 4, sex: "M", outcomeArt: "tower-chess-women", wrong: true, wrongRoll: 1},
		{destination: 0, sex: "F", outcomeArt: "tower-holl", wrong: true, wrongRoll: 0},
	} {
		i := tc.destination
		castle := castles[i+1]
		t.Run(castle+"/"+tc.outcomeArt, func(t *testing.T) {
			g, frames := illustratedFlow(t, "\r\r\rs"+string("cfgpd"[i])+strings.Repeat("\r", 12))
			g.showLocation(forestPath)
			g.player.Sex = tc.sex
			g.Settings.CleanMode = true
			g.whichCastle = int64(i + 1)
			if tc.wrong {
				g.whichCastle = int64((i+1)%len(towerExteriorArt) + 1)
				for seed := uint64(0); ; seed++ {
					rng := rand.New(rand.NewPCG(seed, 0))
					rng.Int64N(3) // The scroll's wording is chosen before the outcome.
					if rng.Int64N(2) == tc.wrongRoll {
						g.rng = rand.New(rand.NewPCG(seed, 0))
						break
					}
				}
			}
			g.forestRescueThePrincess()

			findIllustratedFrame(t, *frames, forestScene("messenger"), "\r")
			title := strings.ToUpper(castle)
			approach := findIllustratedFrame(t, *frames, illustratedLocation{towerExteriorArt[i], towerApproach, title}, "\r")
			expectIllustratedRow(t, approach.image, 0, 184, "  You reach "+castle+" and fight your way up the tower.")
			findIllustratedFrame(t, *frames, illustratedLocation{tc.outcomeArt, towerChamber, title}, "\r")
			if strings.HasPrefix(tc.outcomeArt, "tower-holl") {
				findIllustratedFrame(t, *frames, illustratedLocation{"tower-chest", towerChamber, title}, "\r")
				if g.player.HP != 5 {
					t.Fatalf("the Holl left HP at %d, want 5", g.player.HP)
				}
			}
			if !tc.wrong && (g.player.Gem != 6 || g.player.Exp != 20) {
				t.Fatalf("rescue left gems=%d and experience=%d", g.player.Gem, g.player.Exp)
			}
			if !g.player.DoneTower || g.illustratedAt != forestPath {
				t.Fatalf("rescue completed=%t, location=%s", g.player.DoneTower, g.illustratedAt.title)
			}
		})
	}
}

func TestIllustratedBankBalancesAndActions(t *testing.T) {
	// Click Deposit, withdraw by keyboard, cancel a transfer, and click Return.
	g, frames := illustratedFlow(t, "\x1b[<0;10;24M100\rw40\rt0\r\x1b[<0;70;24M")
	g.Settings.TransfersOn = true
	g.player.LeftBank = true
	g.yeOldBank()

	const keys = "D,W,T,R"
	menu := findIllustratedFrame(t, *frames, bankVault, keys)
	expectIllustratedRow(t, menu.image, 0, 184, "  At the counter")
	if got := menu.hud.Rows[0][0]; got != "Bank 0" {
		t.Fatalf("opening balance = %q", got)
	}
	var sawDeposit, sawWithdrawal bool
	for _, frame := range *frames {
		if frame.place != bankVault || frame.keys != keys {
			continue
		}
		switch frame.hud.Rows[0][0] {
		case "Bank 100":
			sawDeposit = sawDeposit || hasIllustratedRow(frame.image, 0, 224, "  Done! 100 deposited.")
		case "Bank 60":
			sawWithdrawal = sawWithdrawal || hasIllustratedRow(frame.image, 0, 224, "  Done! 40 withdrawn.")
		}
	}
	if !sawDeposit || !sawWithdrawal || g.player.Bank != 60 || g.player.Gold != 19940 || g.illustratedAt != townSquare {
		t.Fatalf("deposit receipt=%t, withdrawal receipt=%t, balances=%d/%d, location=%s",
			sawDeposit, sawWithdrawal, g.player.Gold, g.player.Bank, g.illustratedAt.title)
	}
}

func TestIllustratedWeaponsShop(t *testing.T) {
	// Click the second item, confirm with the Yes button, and return to town.
	g, frames := illustratedFlow(t, "l\rb\x1b[<0;10;13M\x1b[<0;10;24M\rr")
	g.kingArthurs()

	menu := findIllustratedFrame(t, *frames, weaponsmith, "B,S,R,L,Y")
	expectIllustratedRow(t, menu.image, 0, 184, "  Current weapon: Fists")
	list := findIllustratedFrame(t, *frames, weaponsmith, "R")
	expectIllustratedRow(t, list.image, 16, 174, "KING ARTHUR'S WEAPONS  /  PRICE LIST")
	findIllustratedFrame(t, *frames, weaponsmith, "Y,N")
	if g.player.Weapon != "Dagger" || g.player.Gold != 19000 || g.illustratedAt != townSquare {
		t.Fatalf("shopping left weapon=%q, gold=%d and place=%s", g.player.Weapon, g.player.Gold, g.illustratedAt.title)
	}
}

func TestIllustratedInnPreservesBartenderReply(t *testing.T) {
	g, frames := illustratedFlow(t, "tr")
	g.player.Name = "Test Warrior"
	g.redDragonInn()

	choices := "T,H,R,C,F,G,D,V,M,W"
	room := findIllustratedFrame(t, *frames, redDragonInn, choices)
	expectIllustratedRow(t, room.image, 0, 184, "  At the hearth")
	found := false
	for _, frame := range *frames {
		if frame.place == redDragonInn && frame.keys == choices &&
			hasIllustratedRow(frame.image, 0, 224, "  \"I don't recall ever hearing the name") {
			found = true
		}
	}
	if !found || g.illustratedAt != townSquare {
		t.Fatalf("bartender reply visible=%v, final location=%s", found, g.illustratedAt.title)
	}
}

func TestIllustratedInnRoomConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		rent        bool
	}{
		{"click No", "\x1b[<0;30;24M", false},
		{"move to No", "t\x1b[C\r", false},
		{"No shortcut", "n", false},
		{"click Yes", "\x1b[<0;10;24M", true},
		{"Enter accepts default", "\r", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := "g" + tc.input
			if !tc.rent {
				input += "r"
			}
			g, frames := illustratedFlow(t, input)
			g.player = g.playerNew(false)
			g.player.Name = "Test Warrior"
			g.player.Level = 1
			g.player.Gold = 470
			g.player.Put()

			var exit any
			func() {
				defer func() { exit = recover() }()
				g.redDragonInn()
			}()

			confirmation := findIllustratedFrame(t, *frames, redDragonInn, "Y,N")
			expectIllustratedRow(t, confirmation.image, 0, 204, "  \"You want a room, eh?  That'll be 400 gold!\"")
			expectIllustratedRow(t, confirmation.image, 0, 214, "  Do you agree?")
			if tc.rent {
				if exit != (exitSignal{0}) || !g.player.Inn || g.player.Gold != 70 {
					t.Fatalf("rent left exit=%v, inn=%t and gold=%d", exit, g.player.Inn, g.player.Gold)
				}
			} else {
				if exit != nil || g.player.Inn || g.player.Gold != 470 || g.illustratedAt != townSquare {
					t.Fatalf("decline left exit=%v, inn=%t, gold=%d and place=%s", exit, g.player.Inn, g.player.Gold, g.illustratedAt.title)
				}
				var sawReply bool
				for _, frame := range *frames {
					if frame.place == redDragonInn && strings.HasPrefix(frame.keys, "T,H,R,") &&
						hasIllustratedRow(frame.image, 0, 234, "  The bartender grunts, then walks away uninterested.") {
						sawReply = true
					}
				}
				if !sawReply {
					t.Fatal("declining did not restore the inn actions with the bartender's reply")
				}
			}
		})
	}
}

func TestIllustratedConfirmationEscapeDeclines(t *testing.T) {
	g, _ := illustratedFlow(t, "\x1b")
	if got := g.yesNoKey("Y", "Yes", "No"); got != "N" {
		t.Fatalf("Escape yielded %q", got)
	}
	if len(g.illustration.Choices) != 0 || g.illustration.ChoiceFocus != -1 {
		t.Fatal("confirmation left its choices or focus active")
	}
}

type illustratedFrame struct {
	place illustratedLocation
	keys  string
	hud   rip.IllustrationHUD
	image *image.Paletted
}

func illustratedFlow(t *testing.T, keys string) (*Game, *[]illustratedFrame) {
	t.Helper()
	term := newFakeTerm(false)
	g, done := detectSession(t, term)
	t.Cleanup(done)
	g.player = &Player{Level: 1, HP: 20, HPMax: 20, ForestFights: 7, Gold: 20000, Gem: 3, Sex: "F", Weapon: "Fists", Str: 10}
	g.illustrated = true
	g.showLocation(townSquare)
	t.Cleanup(g.closeKitty)
	var frames []illustratedFrame
	g.con.refreshScene = func() {
		profile := g.sess.ScreenProfile()
		g.sceneCols, g.sceneRows = profile.Cols, profile.Rows
		if !g.con.sceneDirty || (len(g.illustration.Choices) == 0 && g.illustration.MenuHint == "") {
			return
		}
		var keys []string
		for _, a := range g.illustration.Choices {
			keys = append(keys, a.Keys)
		}
		hud := g.illustratedStatus()
		frame := g.illustration.Display(g.actionMenu, g.con.editing, hud)
		frames = append(frames, illustratedFrame{g.illustratedAt, strings.Join(keys, ","), hud, frame})
		g.con.sceneDirty = false
	}
	term.mu.Lock()
	term.reply(keys)
	term.mu.Unlock()
	return g, &frames
}

func expectIllustratedRow(t *testing.T, frame *image.Paletted, x, y int, text string) {
	t.Helper()
	if !hasIllustratedRow(frame, x, y, text) {
		t.Fatalf("missing %q at (%d,%d)", text, x, y)
	}
}

func hasIllustratedRow(frame *image.Paletted, x, y int, text string) bool {
	reference := rip.NewIllustration()
	reference.Text.WriteText(text, 15)
	for dy := range 10 {
		for dx := range len(text) * 8 {
			if (frame.ColorIndexAt(x+dx, y+dy) != 16) != (reference.Text.ColorIndexAt(dx, 174+dy) != 16) {
				return false
			}
		}
	}
	return true
}

func findIllustratedFrame(t *testing.T, frames []illustratedFrame, place illustratedLocation, keys string) illustratedFrame {
	t.Helper()
	for _, frame := range frames {
		if frame.place == place && frame.keys == keys {
			return frame
		}
	}
	t.Fatalf("no illustrated frame for %s with keys %q", place.title, keys)
	return illustratedFrame{}
}

func forestRoll(encounter int64, special bool) *rand.Rand {
	for seed := uint64(0); ; seed++ {
		rng := rand.New(rand.NewPCG(seed, 0))
		if (rng.Int64N(5) == 1) == special && rng.Int64N(pick(special, int64(15), 10)) == encounter {
			return rand.New(rand.NewPCG(seed, 0))
		}
	}
}

func TestIllustratedArmourShop(t *testing.T) {
	g, frames := illustratedFlow(t, "b\x1b[<0;10;12M\x1b[<0;10;24M\rr")
	g.player.Arm = "Nothing!"
	g.abdulsArmour()

	menu := findIllustratedFrame(t, *frames, armourer, "B,S,R,L,Y")
	expectIllustratedRow(t, menu.image, 0, 184, "  Current armour: Nothing!")
	catalog := findIllustratedFrame(t, *frames, armourer, "R,\r")
	expectIllustratedRow(t, catalog.image, 16, 174, "ABDUL'S ARMOUR  /  BUY")
	findIllustratedFrame(t, *frames, armourer, "Y,N")
	first := g.getArmour(1)
	if g.player.Arm != first.Name || g.player.Def != first.Num ||
		g.player.Gold != 20000-first.Price || g.illustratedAt != townSquare {
		t.Fatalf("armour=%q defense=%d gold=%d location=%s", g.player.Arm, g.player.Def, g.player.Gold, g.illustratedAt.title)
	}
}

func TestIllustratedTrainingYard(t *testing.T) {
	// Select the Question lightbar from the visible list, read the answer,
	// then return by keyboard.
	g, frames := illustratedFlow(t, "\x1b[<0;8;12M\rr")
	g.turgons()

	menu := findIllustratedFrame(t, *frames, trainingYard, "")
	expectIllustratedRow(t, menu.image, 16, 184, "Training with Halder")
	expectIllustratedRow(t, menu.image, 16, 214, " [Q] Question master")
	expectIllustratedRow(t, menu.image, 200, 214, "Get advice on the next level")
	findIllustratedFrame(t, *frames, trainingYard, "\r")
	if g.illustratedAt != townSquare {
		t.Fatalf("training left location=%s", g.illustratedAt.title)
	}
}

func TestIllustratedTownRedisplaysAfterReturning(t *testing.T) {
	// Click the Inn, return, click the player-fight field, examine the dirt,
	// then return again. No question-mark shortcut is sent.
	keys := "\x1b[<0;8;12Mr\x1b[<0;8;18Me\rrqy"
	g, frames := illustratedFlow(t, keys)
	func() {
		defer func() {
			if got := recover(); got != (exitSignal{0}) {
				t.Fatalf("unexpected town exit: %v", got)
			}
		}()
		g.main()
	}()

	var townVisits int
	seenInn, seenField := false, false
	for _, frame := range *frames {
		switch {
		case frame.place == townSquare && frame.keys == "":
			expectIllustratedRow(t, frame.image, 16, 184, " [F] Forest")
			expectIllustratedRow(t, frame.image, 16, 204, " [I] Red Dragon Inn")
			expectIllustratedRow(t, frame.image, 320, 184, " [D] Daily news")
			townVisits++
		case frame.place == redDragonInn:
			seenInn = true
		case frame.place == duelingField && frame.keys == "":
			expectIllustratedRow(t, frame.image, 16, 184, "Player fights left today: 0")
			expectIllustratedRow(t, frame.image, 16, 224, " [S] Find a warrior")
			expectIllustratedRow(t, frame.image, 200, 224, "Search by full or partial name")
			seenField = true
		}
	}
	if townVisits != 3 || !seenInn || !seenField {
		t.Fatalf("town visits=%d, Inn=%v, player-fight field=%v", townVisits, seenInn, seenField)
	}
}

func TestIllustratedFieldTargetCanBeCanceled(t *testing.T) {
	g, frames := illustratedFlow(t, "sRival\rynr")
	g.player = g.playerNew(false)
	g.player.Name = "Caller"
	g.player.Put()
	rival := g.playerNew(false)
	rival.Name = "Rival"
	rival.Put()
	fights := g.player.PvPFights

	g.slaughterOthers()

	var sawAttackChoice bool
	for _, frame := range *frames {
		if frame.place == duelingField && frame.keys == "" &&
			hasIllustratedRow(frame.image, 16, 224, " [N] Back to the field") {
			sawAttackChoice = true
		}
	}
	rival.ReLoad()
	if !sawAttackChoice || g.player.PvPFights != fights || rival.Dead {
		t.Fatalf("attack choice visible=%v, player fights=%d, rival dead=%v", sawAttackChoice, g.player.PvPFights, rival.Dead)
	}
}

func TestIllustratedBartenderExplainsTrades(t *testing.T) {
	g, frames := illustratedFlow(t, "v?r")
	g.player.Sex, g.player.Level, g.player.Name = "M", 2, "Test Warrior"
	g.talkWithBartender()

	choices := "V,G,B,C,?,R"
	welcome := findIllustratedFrame(t, *frames, bartenderPlace, choices)
	expectIllustratedRow(t, welcome.image, 0, 184, "  Behind the bar")
	var sawGossip, sawHelpAgain bool
	for _, frame := range *frames {
		if frame.place != bartenderPlace || frame.keys != choices {
			continue
		}
		sawGossip = sawGossip || hasIllustratedRow(frame.image, 0, 184, "  \"Ya want to know about Violet do ya?")
		sawHelpAgain = sawGossip && hasIllustratedRow(frame.image, 0, 184, "  Behind the bar")
	}
	if !sawGossip || !sawHelpAgain {
		t.Fatalf("gossip shown=%t, ? re-explained=%t", sawGossip, sawHelpAgain)
	}
}

func TestIllustratedVioletAnswerWaitsAndIsRecalled(t *testing.T) {
	// The second W arrives while she considers the wink; it must not
	// dismiss her answer. Flirting again recalls it.
	g, frames := illustratedFlow(t, "fww\rf\rr")
	g.player.Sex, g.player.Cha, g.player.Name = "M", 10, "Test Warrior"
	g.redDragonInn()

	answer := findIllustratedFrame(t, *frames, violetDelighted, "\r")
	expectIllustratedRow(t, answer.image, 0, 194, "  She blushes and smiles!!")
	var recalled illustratedFrame
	for _, frame := range *frames {
		if frame.place == violetDelighted && hasIllustratedRow(frame.image, 0, 194, "  You feel you had better not go too fast, maybe tomorrow.") {
			recalled = frame
		}
	}
	if recalled.image == nil {
		t.Fatal("flirting again did not return to Violet's answer")
	}
	expectIllustratedRow(t, recalled.image, 0, 234, "  You winked, and Violet blushed and smiled back. You are making progress.")
	if g.player.Exp != 5 {
		t.Fatalf("wink awarded %d experience", g.player.Exp)
	}
}

func TestIllustratedWeaponQuoteShowsStrength(t *testing.T) {
	// Inspect the Huge Axe, then keep the gold.
	g, frames := illustratedFlow(t, "b\x1b[B\x1b[B\x1b[B\x1b[B\rn\rr")
	g.player.Level, g.player.Gold = 2, 50000
	g.Settings.ShopLimit = true
	g.kingArthurs()

	quote := findIllustratedFrame(t, *frames, weaponsmith, "Y,N")
	expectIllustratedRow(t, quote.image, 0, 224, "  Your strength: 10  (22 short)")
	if got := quote.hud.Rows[3][0]; got != "Strength 10" {
		t.Fatalf("weaponsmith status shows %q", got)
	}
}
