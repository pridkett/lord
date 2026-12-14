package game

import (
	"time"
)

// Player is a Player_Def record (player.bin) and, as in lord.js where every
// combatant is a duck-typed object, also any opponent: monsters, trainers
// and the dragon use the same struct with the fields they need.  Fields
// with a `rec` tag are stored; the rest live only for the session.
type Player struct {
	Name             string `rec:"String:20" wire:"name"`
	RealName         string `rec:"String:50" wire:"real_name"`
	HP               int64  `rec:"SignedInteger16,def=20" wire:"hp"`
	Divorced         bool   `rec:"Boolean" wire:"divorced"`
	Amulet           bool   `rec:"Boolean" wire:"amulet"`
	Gone             int64  `rec:"SignedInteger16" wire:"gone"`
	HPMax            int64  `rec:"SignedInteger16,def=20" wire:"hp_max"`
	WeaponNum        int64  `rec:"SignedInteger8,def=1" wire:"weapon_num"`
	Weapon           string `rec:"String:20,def=Stick" wire:"weapon"`
	SeenMaster       bool   `rec:"Boolean" wire:"seen_master"`
	ForestFights     int64  `rec:"SignedInteger16,def=15" wire:"forest_fights"`
	PvPFights        int64  `rec:"SignedInteger16" wire:"pvp_fights"`
	Gold             int64  `rec:"SignedInteger,def=500" wire:"gold"`
	Bank             int64  `rec:"SignedInteger" wire:"bank"`
	Def              int64  `rec:"SignedInteger16,def=1" wire:"def"`
	Str              int64  `rec:"SignedInteger16,def=10" wire:"str"`
	Cha              int64  `rec:"SignedInteger16,def=1" wire:"cha"`
	SeenDragon       bool   `rec:"Boolean" wire:"seen_dragon"`
	SeenViolet       bool   `rec:"Boolean" wire:"seen_violet"`
	Level            int64  `rec:"SignedInteger8,def=1" wire:"level"`
	Time             int64  `rec:"Integer,def=2147483648" wire:"time"`
	Arm              string `rec:"String:20,def=Coat" wire:"arm"`
	ArmNum           int64  `rec:"SignedInteger8,def=1" wire:"arm_num"`
	Dead             bool   `rec:"Boolean" wire:"dead"`
	Inn              bool   `rec:"Boolean" wire:"inn"`
	Gem              int64  `rec:"SignedInteger16" wire:"gem"`
	Exp              int64  `rec:"SignedInteger,def=1" wire:"exp"`
	Sex              string `rec:"String:1,def=M" wire:"sex"`
	SeenBard         bool   `rec:"Boolean" wire:"seen_bard"`
	LastReincarnated int64  `rec:"Integer" wire:"last_reincarnated"`
	Laid             int64  `rec:"SignedInteger16" wire:"laid"`
	GotDelicious     bool   `rec:"Boolean" wire:"got_delicious"`
	OnNow            bool   `rec:"Boolean" wire:"on_now"`
	TimeOn           string `rec:"String:5,def=00:00" wire:"time_on"`
	Clss             int64  `rec:"SignedInteger8" wire:"clss"`
	Horse            bool   `rec:"Boolean" wire:"horse"`
	Kids             int64  `rec:"SignedInteger16" wire:"kids"`
	DragKills        int64  `rec:"SignedInteger16" wire:"drag_kills"`
	SkillW           int64  `rec:"SignedInteger8" wire:"skillw"`
	SkillM           int64  `rec:"SignedInteger8" wire:"skillm"`
	SkillT           int64  `rec:"SignedInteger8" wire:"skillt"`
	LevelW           int64  `rec:"SignedInteger8" wire:"levelw"`
	LevelM           int64  `rec:"SignedInteger8" wire:"levelm"`
	LevelT           int64  `rec:"SignedInteger8" wire:"levelt"`
	MarriedTo        int64  `rec:"SignedInteger16,def=-1" wire:"married_to"`
	TransferredGold  int64  `rec:"SignedInteger" wire:"transferred_gold"`
	PvP              int64  `rec:"SignedInteger16" wire:"pvp"`
	Weird            bool   `rec:"Boolean" wire:"weird"`
	HighSpirits      bool   `rec:"Boolean,def=true" wire:"high_spirits"`
	Flirted          bool   `rec:"Boolean" wire:"flirted"`
	Olivia           bool   `rec:"Boolean" wire:"olivia"`
	Asshole          bool   `rec:"Boolean" wire:"asshole"`
	OliviaCount      int64  `rec:"SignedInteger8" wire:"olivia_count"`
	DoneTower        bool   `rec:"Boolean" wire:"done_tower"`
	HasDes           bool   `rec:"Boolean" wire:"has_des"`
	Des1             string `rec:"String:255" wire:"des1"`
	Des2             string `rec:"String:255" wire:"des2"`
	LeftBank         bool   `rec:"Boolean" wire:"leftbank"`
	Padding          string `rec:"String:99" wire:"padding"`

	// Record is the record number in player.bin (-1 for a non-player).
	Record int

	// Session-only properties lord.js sets on the player object.
	Expert             bool
	HasFairy           bool
	FairyLore          bool
	LightShield        bool
	KilledAPlayer      bool
	MagicallyDelicious bool
	OliviaAsshole      bool
	RanAway            bool

	// Opponent properties (monsters, trainers, the dragon).
	Death     string
	IsArena   bool
	IsDragon  bool
	Swear     string
	NeedStr1  string
	NeedStr2  string
	HPGained  int64
	StrGained int64
	Need      int64

	pf          *RecordFile[Player]
	remote      *remoteRealm
	remoteOwned bool
	remoteBase  map[string]any
}

// A warrior can have zero HP even when the stored flag is clear.
func (p *Player) isDead() bool { return p.Dead || p.HP < 1 }

func (p *Player) revive() {
	if p.isDead() {
		p.Dead = false
		p.HP = p.HPMax
	}
}

// State is State_Def (state.bin): the game-wide record.
type State struct {
	LatestHero      string `rec:"String:20,def=Master Turgon"`
	MarriedToSeth   int64  `rec:"SignedInteger16,def=-1"`
	MarriedToViolet int64  `rec:"SignedInteger16,def=-1"`
	Days            int64  `rec:"Integer"`
	WonBy           int64  `rec:"SignedInteger16,def=-1"`
	LogDate         int64  `rec:"Integer"`
	LastBar         int64  `rec:"SignedInteger16"`
	ForestGold      int64  `rec:"SignedInteger,def=100"`

	sf *RecordFile[State]
}

// WeaponArmour is a Weapon_Armor_Def record (weapon.bin, armour.bin) or an
// entry of the built-in tables.
type WeaponArmour struct {
	Name    string `rec:"String:20"`
	Price   int64  `rec:"Integer"`
	Num     int64  `rec:"Integer"`
	IsArena bool
}

// trainerRec is Trainer_Def (trainers.bin).
type trainerRec struct {
	Name      string `rec:"String:30"`
	Weapon    string `rec:"String:20,def=Fists"`
	Swear     string `rec:"String:50,def=Oh sugar!"`
	NeedStr1  string `rec:"String:50,def=You're really improving!"`
	NeedStr2  string `rec:"String:50,def=Come at me!"`
	Str       int64  `rec:"SignedInteger16,def=5"`
	HP        int64  `rec:"SignedInteger16,def=1"`
	HPGained  int64  `rec:"SignedInteger16,def=1"`
	StrGained int64  `rec:"SignedInteger16,def=1"`
	Def       int64  `rec:"SignedInteger16,def=1"`
	Need      int64  `rec:"SignedInteger,def=1"`
}

// monsterRec is Monster_Def (lenemy.bin, dragon.bin).
type monsterRec struct {
	Name   string `rec:"String:60"`
	Str    int64  `rec:"SignedInteger,def=5"`
	Gold   int64  `rec:"SignedInteger,def=500"`
	Weapon string `rec:"String:60,def=Fists"`
	Exp    int64  `rec:"SignedInteger,def=1"`
	HP     int64  `rec:"SignedInteger,def=1"`
	Death  string `rec:"String:100,def=Aw Nuts"`
}

// Put writes the player's record (player.put()).
func (p *Player) Put() {
	if p.remote != nil {
		p.remote.savePlayer(p)
		return
	}
	if p.pf == nil {
		return
	}
	if err := p.pf.Write(p.Record, p); err != nil {
		panic(err)
	}
}

// ReLoad re-reads the stored fields from player.bin (player.reLoad()),
// keeping the session-only ones.
func (p *Player) ReLoad() {
	if p.remote != nil {
		p.remote.loadPlayer(p)
		return
	}
	if p.pf == nil {
		return
	}
	if err := p.pf.Read(p.Record, p); err != nil {
		panic(err)
	}
}

// Lock holds the player's record lock until UnLock (player.lock()).
func (p *Player) Lock() {
	if p.pf != nil {
		p.pf.Lock(p.Record, -1)
	}
}

// UnLock releases the record lock (player.unLock()).
func (p *Player) UnLock() {
	if p.pf != nil {
		p.pf.UnLock(p.Record)
	}
}

// ReInit resets every stored field to its default (player.reInit()).
func (p *Player) ReInit() {
	if p.pf != nil {
		p.pf.Defaults(p)
	}
}

// Put writes state.bin (state.put()).
func (s *State) Put() {
	if err := s.sf.Write(0, s); err != nil {
		panic(err)
	}
}

func (g *Game) pfileInit() {
	if g.pfile != nil {
		return
	}
	pf, err := OpenRecordFile[Player](g.gamedir("player.bin"))
	if err != nil {
		panic(err)
	}
	g.pfile = pf
}

// playerNew appends a fresh player record (player_new); with leaveLocked
// the record stays locked.
func (g *Game) playerNew(leaveLocked bool) *Player {
	g.pfileInit()
	rec := g.pfile.Length()
	if !g.pfile.Lock(rec, time.Second) {
		return nil
	}
	p := &Player{Record: rec, pf: g.pfile}
	g.pfile.Defaults(p)
	p.Put()
	if !leaveLocked {
		g.pfile.UnLock(rec)
	}
	return p
}

// playerGet reads player record rec (player_get), or nil when there is none.
func (g *Game) playerGet(rec int64) *Player {
	if g.remote != nil {
		if rec < 0 || rec >= int64(g.remote.count()) {
			return nil
		}
		return g.remote.getPlayer(int(rec))
	}
	g.pfileInit()
	if rec < 0 || int(rec) >= g.pfile.Length() {
		return nil
	}
	p := &Player{Record: int(rec), pf: g.pfile}
	if err := g.pfile.Read(int(rec), p); err != nil {
		panic(err)
	}
	return p
}

// playerGetLocked reads rec and keeps its lock (player_get(rec, true)).
func (g *Game) playerGetLocked(rec int64) *Player {
	if g.remote != nil {
		return g.playerGet(rec)
	}
	g.pfileInit()
	if rec < 0 || int(rec) >= g.pfile.Length() {
		return nil
	}
	g.pfile.Lock(int(rec), -1)
	return g.playerGet(rec)
}

// playerLength is the number of player records (player_length).
func (g *Game) playerLength() int {
	if g.remote != nil {
		return g.remote.count()
	}
	g.pfileInit()
	return g.pfile.Length()
}

// allPlayers reads every player record (all_players).
func (g *Game) allPlayers() []*Player {
	if g.remote != nil {
		return g.remote.allPlayers()
	}
	n := g.playerLength()
	out := make([]*Player, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, g.playerGet(int64(i)))
	}
	return out
}
