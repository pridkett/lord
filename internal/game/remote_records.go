package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

var remotePlayerFields, _ = parseRecFields(reflect.TypeFor[Player]())

func (r *remoteRealm) count() int {
	n, err := strconv.Atoi(r.line("RecordCount"))
	if err != nil || n < 0 || n > 150 {
		r.fail("RecordCount", errors.New("invalid player count"))
	}
	return n
}

func (r *remoteRealm) getPlayer(rec int) *Player {
	p := &Player{Record: rec, remote: r}
	r.loadPlayer(p)
	return p
}

func (r *remoteRealm) loadPlayer(p *Player) {
	raw := r.data(fmt.Sprintf("GetPlayer %d", p.Record), "PlayerRecord")
	r.decodePlayer(raw, p)
}

func (r *remoteRealm) allPlayers() []*Player {
	count := r.count()
	if count == 0 {
		return nil
	}
	var requests strings.Builder
	for i := range count {
		fmt.Fprintf(&requests, "GetPlayer %d\r\n", i)
	}
	r.send("GetPlayer", requests.String())
	players := make([]*Player, count)
	for i := range players {
		p := &Player{Record: i, remote: r}
		r.decodePlayer(r.readData("GetPlayer", r.reply("GetPlayer"), "PlayerRecord"), p)
		players[i] = p
	}
	return players
}

func (r *remoteRealm) newPlayer() *Player {
	status := r.line("NewPlayer")
	if status == "Game Is Full" {
		return nil
	}
	p := &Player{Record: -1, remote: r}
	r.decodePlayer(r.readData("NewPlayer", status, "PlayerRecord"), p)
	if !p.remoteOwned {
		r.fail("NewPlayer", errors.New("new record is owned by a different board"))
	}
	return p
}

func (r *remoteRealm) decodePlayer(raw []byte, p *Player) {
	var fields map[string]json.RawMessage
	r.decodeJSON("PlayerRecord", raw, &fields)
	rec := -1
	if json.Unmarshal(fields["Record"], &rec) != nil || rec < 0 || rec >= 150 ||
		(p.Record != -1 && p.Record != rec) ||
		json.Unmarshal(fields["Yours"], &p.remoteOwned) != nil {
		r.fail("PlayerRecord", errors.New("invalid record identity"))
	}
	p.Record = rec
	p.remoteBase = make(map[string]any, len(remotePlayerFields))
	value := reflect.ValueOf(p).Elem()
	for _, field := range remotePlayerFields {
		key := value.Type().Field(field.index).Tag.Get("wire")
		data, ok := fields[key]
		if !ok {
			continue
		}
		dest := value.Field(field.index)
		if err := json.Unmarshal(data, dest.Addr().Interface()); err != nil {
			r.fail("PlayerRecord", err)
		}
		if dest.Kind() == reflect.String {
			decoded, err := charmap.ISO8859_1.NewEncoder().String(dest.String())
			if err != nil {
				r.fail("PlayerRecord", err)
			}
			dest.SetString(decoded)
		}
		p.remoteBase[key] = dest.Interface()
	}
}

func (r *remoteRealm) savePlayer(p *Player) {
	if !p.remoteOwned {
		panic(remoteFailure{"PutPlayer", errors.New("warrior is owned by a different board")})
	}
	value := reflect.ValueOf(p).Elem()
	changed := make(map[int]bool)
	for _, field := range remotePlayerFields {
		key := value.Type().Field(field.index).Tag.Get("wire")
		if p.remoteBase[key] != value.Field(field.index).Interface() {
			changed[field.index] = true
		}
	}
	if len(changed) == 0 {
		return
	}

	// lordsrv replaces every field, even for omitted JSON keys. Refresh
	// first so unrelated changes (for example a cross-board marriage) survive.
	fresh := r.getPlayer(p.Record)
	if !fresh.remoteOwned {
		r.fail("PutPlayer", errors.New("warrior's ownership changed"))
	}
	stored := reflect.ValueOf(fresh).Elem()
	fields := make(map[string]any, len(remotePlayerFields))
	for _, field := range remotePlayerFields {
		key := value.Type().Field(field.index).Tag.Get("wire")
		src := stored.Field(field.index)
		if changed[field.index] {
			src.Set(value.Field(field.index))
		}
		if src.Kind() == reflect.String {
			raw := src.String()
			fields[key], _ = charmap.ISO8859_1.NewDecoder().String(raw[:min(field.size, len(raw))])
		} else {
			fields[key] = src.Interface()
		}
	}
	data, err := json.Marshal(fields)
	if err != nil {
		r.fail("PutPlayer", err)
	}
	wire, err := charmap.ISO8859_1.NewEncoder().Bytes(data)
	if err != nil {
		r.fail("PutPlayer", err)
	}
	r.putData(fmt.Sprintf("PutPlayer %d", p.Record), string(wire))
	for _, field := range remotePlayerFields {
		key := value.Type().Field(field.index).Tag.Get("wire")
		value.Field(field.index).Set(stored.Field(field.index))
		p.remoteBase[key] = value.Field(field.index).Interface()
	}
}

func (r *remoteRealm) decodeJSON(op string, raw []byte, dest any) {
	data, _ := charmap.ISO8859_1.NewDecoder().Bytes(raw)
	if err := json.Unmarshal(data, dest); err != nil {
		r.fail(op, err)
	}
}

type realmState struct {
	LatestHero      string `json:"latesthero"`
	MarriedToSeth   int64  `json:"married_to_seth"`
	MarriedToViolet int64  `json:"married_to_violet"`
	LastBar         int64  `json:"last_bar"`
	ForestGold      int64  `json:"forest_gold"`
}

func (r *remoteRealm) getState() realmState {
	state := realmState{MarriedToSeth: -1, MarriedToViolet: -1, LastBar: -1}
	r.decodeJSON("GetState", r.data("GetState", "StateData"), &state)
	var err error
	state.LatestHero, err = charmap.ISO8859_1.NewEncoder().String(state.LatestHero)
	if err != nil {
		r.fail("GetState", err)
	}
	return state
}

func (g *Game) updateRemoteState() {
	if g.state.LatestHero != g.remoteState.LatestHero && g.state.LatestHero != "" {
		g.remote.ok("NewHero " + strings.NewReplacer("\r", "", "\n", "").Replace(g.state.LatestHero))
	}
	for _, m := range []struct {
		command   string
		old, next int64
	}{
		{"SethMarried ", g.remoteState.MarriedToSeth, g.state.MarriedToSeth},
		{"VioletMarried ", g.remoteState.MarriedToViolet, g.state.MarriedToViolet},
	} {
		if m.old != m.next && !g.remote.yes(m.command+itoa(m.next)) {
			st := g.remote.getState()
			g.state.MarriedToSeth, g.state.MarriedToViolet = st.MarriedToSeth, st.MarriedToViolet
		}
	}
}

func (g *Game) registerRemoteWarrior(name, key, sex string, class int64) registrationResult {
	for _, p := range g.remote.allPlayers() {
		if p.Name == "" || p.Name == "X" {
			continue
		}
		if p.remoteOwned && p.RealName == key {
			return registrationAccountTaken
		}
		if dispStr(p.Name) == dispStr(name) {
			return registrationNameTaken
		}
	}
	p := g.remote.newPlayer()
	if p == nil {
		return registrationFull
	}
	g.remote.ok("SetPlayer " + itoa(p.Record))
	p.Name, p.RealName, p.Sex, p.Clss = name, key, sex, class
	if g.Settings.ResDays <= 0 {
		p.Gone = -1
	}
	p.OnNow = true
	p.Put()
	g.player = p
	g.onExitArmed = true
	return registrationCreated
}
