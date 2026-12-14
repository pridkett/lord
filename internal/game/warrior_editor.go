package game

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/pridkett/doorgames-common/admin"
)

var errWarriorChanged = errors.New("warrior is online or has changed")

func (g *Game) warriors() ([]admin.Entry, error) {
	g.sweepOffline()
	var entries []admin.Entry
	for _, p := range g.allPlayers() {
		if p.OnNow || p.Name == "X" {
			continue
		}
		entries = append(entries, admin.Entry{Name: fmt.Sprintf("%d  %s", p.Record+1, dispStr(p.Name)), Open: func() (admin.Record, error) { return g.warriorEditor(p) }})
	}
	return entries, nil
}

func (g *Game) warriorEditor(selected *Player) (admin.Record, error) {
	id := int64(selected.Record)
	old := g.playerGet(id)
	if old == nil || old.OnNow || old.Name == "X" || old.RealName != selected.RealName {
		return admin.Record{}, errWarriorChanged
	}
	p := *old
	g.getState(false)
	violet, seth := g.state.MarriedToViolet, g.state.MarriedToSeth
	spouse := "Single"
	options := []string{"Single"}
	if violet == id {
		spouse = "Violet"
	} else if seth == id {
		spouse = "Seth"
	}
	if violet == -1 || violet == id {
		options = append(options, "Violet")
	}
	if seth == -1 || seth == id {
		options = append(options, "Seth")
	}
	next := spouse
	dead := p.isDead()
	fields := []admin.Field{
		admin.Int("Daily", "Forest fights", &p.ForestFights, 0, 32000),
		admin.Int("Daily", "Player fights", &p.PvPFights, 0, 32000),
		admin.Bool("Daily", "Seen master", &p.SeenMaster),
		admin.Bool("Daily", "Seen dragon", &p.SeenDragon),
		admin.Bool("Daily", "At inn", &p.Inn),
		admin.Bool("Daily", "Left bank", &p.LeftBank),
		admin.Bool("Daily", "High spirits", &p.HighSpirits),
		admin.Int("Warrior", "Level", &p.Level, 1, 12),
		admin.Int("Warrior", "Experience", &p.Exp, 0, 2000000000),
		admin.Int("Warrior", "HP", &p.HP, 0, p.HPMax),
		admin.Int("Warrior", "Max HP", &p.HPMax, max(1, p.HP), 32000),
		admin.Int("Warrior", "Strength", &p.Str, 0, 32000),
		admin.Int("Warrior", "Defense", &p.Def, 0, 32000),
		admin.Bool("Warrior", "Dead", &dead),
		admin.Choice("Warrior", "Sex", p.Sex, []string{"M", "F"}, func(i int) { p.Sex = []string{"M", "F"}[i] }),
		admin.Field{Group: "Warrior", Name: "Name", Value: p.Name, Hint: "3 to 18 letters", Set: func(v string) error {
			v = strings.TrimSpace(v)
			if len(v) > 18 || dispLen(v) < 3 || g.cleanPlayerText(v) != v {
				return errors.New("Invalid warrior name")
			}
			p.Name = v
			return nil
		}},
		gearField("Weapon", &p.Weapon, &p.WeaponNum, &p.Str, g.getWeapon),
		gearField("Armour", &p.Arm, &p.ArmNum, &p.Def, g.getArmour),
		admin.Bool("Equipment", "Horse", &p.Horse),
		admin.Bool("Equipment", "Amulet", &p.Amulet),
		admin.Int("Equipment", "Gold", &p.Gold, 0, 2000000000),
		admin.Int("Equipment", "Bank", &p.Bank, 0, 2000000000),
		admin.Int("Equipment", "Gems", &p.Gem, 0, 32000),
		admin.Int("Equipment", "Transferred gold", &p.TransferredGold, 0, 2000000000),
		admin.Int("Relationships", "Charm", &p.Cha, 0, 32000),
		admin.Bool("Relationships", "Seen Violet", &p.SeenViolet),
		admin.Bool("Relationships", "Flirted", &p.Flirted),
		admin.Bool("Relationships", "Seen bard", &p.SeenBard),
		admin.Bool("Relationships", "Divorced", &p.Divorced),
		admin.Int("Relationships", "Children", &p.Kids, 0, 32000),
		admin.Int("Relationships", "Laid", &p.Laid, 0, 32000),
		admin.Int("Skills", "Class (1 knight, 2 mystic, 3 thief)", &p.Clss, 1, 3),
		admin.Int("Skills", "Death knight skill", &p.SkillW, 0, 40),
		admin.Int("Skills", "Mystical skill", &p.SkillM, 0, 40),
		admin.Int("Skills", "Thieving skill", &p.SkillT, 0, 40),
		admin.Int("Skills", "Death knight uses", &p.LevelW, 0, 127),
		admin.Int("Skills", "Mystical uses", &p.LevelM, 0, 127),
		admin.Int("Skills", "Thieving uses", &p.LevelT, 0, 127),
		admin.Int("History", "Dragon kills", &p.DragKills, 0, 32000),
		admin.Int("History", "Player kills", &p.PvP, 0, 32000),
		admin.Int("History", "Days gone", &p.Gone, 0, 32000),
		admin.Int("History", "Last played", &p.Time, 0, 4294967295),
		admin.Int("History", "Last reincarnated", &p.LastReincarnated, 0, 4294967295),
		admin.Bool("Story", "Weird", &p.Weird),
		admin.Bool("Story", "Got delicious", &p.GotDelicious),
		admin.Bool("Story", "Olivia", &p.Olivia),
		admin.Bool("Story", "Asshole", &p.Asshole),
		admin.Int("Story", "Olivia count", &p.OliviaCount, 0, 127),
		admin.Bool("Story", "Done tower", &p.DoneTower),
		admin.Bool("Story", "Has description", &p.HasDes),
	}
	// Player marriages are reciprocal. A married warrior must first
	// separate before a different spouse can be chosen.
	var partner *Player
	var eligible []*Player
	if p.MarriedTo >= 0 {
		partner = g.playerGet(p.MarriedTo)
		if partner != nil && !partner.OnNow && partner.MarriedTo == id {
			fields = append(fields, admin.Choice("Relationships", "Spouse", dispStr(partner.Name), []string{"Single"}, func(int) { p.MarriedTo = -1 }))
		}
	} else {
		if spouse == "Single" {
			for _, q := range g.allPlayers() {
				j := int64(q.Record)
				if j == id || j == violet || j == seth || q.Name == "X" || q.OnNow || q.MarriedTo >= 0 {
					continue
				}
				eligible = append(eligible, q)
			}
		}
		firstPlayer := len(options)
		for _, q := range eligible {
			options = append(options, fmt.Sprintf("%d  %s", q.Record+1, dispStr(q.Name)))
		}
		fields = append(fields, admin.Choice("Relationships", "Spouse", spouse, options, func(i int) {
			if i < firstPlayer {
				next = options[i]
				return
			}
			partner = eligible[i-firstPlayer]
			p.MarriedTo = int64(partner.Record)
		}))
	}
	for i, line := range []*string{&p.Des1, &p.Des2} {
		fields = append(fields, admin.Field{Group: "Story", Name: fmt.Sprintf("Description %d", i+1), Value: *line, Hint: "up to 70 characters", Set: func(v string) error {
			if len(v) > 70 || g.cleanPlayerText(v) != v {
				return errors.New("Invalid description")
			}
			*line = v
			return nil
		}})
	}
	return admin.Record{Fields: fields, Save: func() error {
		// Match maintenance lock order. No file lock is held during input.
		g.getState(true)
		defer g.rfmutex(g.statefile.Name())
		if p.Name != old.Name {
			for _, other := range g.allPlayers() {
				if other.Record != p.Record && strings.EqualFold(dispStr(other.Name), dispStr(p.Name)) {
					return errors.New("name already in use")
				}
			}
		}
		live := g.playerGetLocked(id)
		if live == nil {
			return errWarriorChanged
		}
		defer live.UnLock()
		if !reflect.DeepEqual(live, old) {
			return errWarriorChanged
		}
		// The ledger saves one field at a time. Keep both ways of
		// editing health consistent with the same-day login check.
		if dead != old.isDead() {
			if dead {
				p.HP = 0
			} else {
				p.revive()
			}
		}
		if p.HP != old.HP {
			p.Dead = p.HP < 1
			if p.Dead {
				// Otherwise wakeUp would undo the edit on today's login.
				p.Time = g.state.Days
			}
		}
		if old.MarriedTo != p.MarriedTo {
			if violet != g.state.MarriedToViolet || seth != g.state.MarriedToSeth {
				return errWarriorChanged
			}
			other := g.playerGetLocked(int64(partner.Record))
			if other == nil {
				return errWarriorChanged
			}
			defer other.UnLock()
			if !reflect.DeepEqual(other, partner) {
				return errWarriorChanged
			}
			if p.MarriedTo == -1 {
				other.MarriedTo = -1
			} else {
				other.MarriedTo = id
			}
			other.Put()
			p.Put()
		} else if spouse != next {
			if violet != g.state.MarriedToViolet || seth != g.state.MarriedToSeth {
				return errWarriorChanged
			}
			if violet == id {
				g.state.MarriedToViolet = -1
			}
			if seth == id {
				g.state.MarriedToSeth = -1
			}
			switch next {
			case "Violet":
				g.state.MarriedToViolet = id
			case "Seth":
				g.state.MarriedToSeth = id
			}
			g.state.Put()
		} else {
			p.Put()
		}
		selected.Name = p.Name
		return nil
	}}, nil
}

func gearField(label string, name *string, number, ability *int64, lookup func(int64) WeaponArmour) admin.Field {
	var choices []string
	for i := range 16 {
		choices = append(choices, lookup(int64(i)).Name)
	}
	return admin.Choice("Equipment", label, *name, choices, func(i int) {
		gear := lookup(int64(i))
		*ability = clamp(*ability-lookup(*number).Num+gear.Num, 0, 32000)
		*number, *name = int64(i), gear.Name
	})
}
