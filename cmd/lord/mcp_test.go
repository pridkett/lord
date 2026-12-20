package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pridkett/doorgames-common/doormcp"
	"github.com/pridkett/lord/internal/game"
)

type arguments = map[string]any

// Enter through the real worker and a character created in the normal world
// format. Drive the introduction and daily messages up to the Town Square.
func townConsole(t *testing.T) func(string, arguments) doormcp.ConsoleFrame {
	t.Helper()
	return enterTown(t, t.TempDir(), nil, 7, "Wren")
}
func enterTown(t *testing.T, dir string, worker http.Handler, idNum int64, name string) func(string, arguments) doormcp.ConsoleFrame {
	t.Helper()
	caller := doormcp.Caller{Alias: "Willow", BoardID: "board", PlayerID: idNum, World: "lord", Grant: name, Play: true}
	pf, err := game.OpenRecordFile[game.Player](filepath.Join(dir, "player.bin"))
	if err != nil {
		t.Fatal(err)
	}
	var p game.Player
	pf.Defaults(&p)
	p.PvPFights = 2
	p.Name, p.RealName, p.Clss, p.Gold, p.WeaponNum, p.Weapon = name, caller.PlayerKey(), 1, 50000, 0, "Fists"
	if err := pf.Write(pf.Length(), &p); err != nil {
		t.Fatal(err)
	}
	pf.Close()
	header, err := caller.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if worker == nil {
		worker = doormcp.BrokerHandler(gameServer(dir, options{}), caller.World)
	}
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(doormcp.CallerHeader, header)
		worker.ServeHTTP(w, r)
	}))
	t.Cleanup(web.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: web.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	var id string
	step := 0
	call := func(name string, args arguments) doormcp.ConsoleFrame {
		t.Helper()
		if args == nil {
			args = arguments{}
		}
		if id != "" {
			args["session"] = id
			if _, ok := args["step"]; !ok {
				args["step"] = step + 1
			}
		}
		res, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		if res.IsError {
			t.Fatalf("%s: %v", name, res.Content[0])
		}
		b, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		var f doormcp.ConsoleFrame
		if err = json.Unmarshal(b, &f); err != nil || f.Done {
			t.Fatalf("%s: %s %v", name, b, err)
		}
		id, step = f.Session, f.Step
		return f
	}
	f := call("open_console", arguments{"new_only": true, "existing_only": true})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "close_console", Arguments: arguments{"session": id}}); err != nil {
			t.Error(err)
		}
	})
	for f.Prompt != "town_square" && f.Step < 20 {
		f = call("console_input", arguments{"keys": "\n"})
	}
	if f.Prompt != "town_square" {
		t.Fatalf("did not reach town: %+v", f)
	}
	return call
}

func TestMCPWarriorAndShops(t *testing.T) {
	call := townConsole(t)
	f := call("get_character_status", nil)
	status, ok := f.State.(map[string]any)
	if f.Prompt != "more" || !ok || len(status) != 17 || status["base_strength"] != status["strength"] || status["base_defense"] == nil || status["name"] != "Wren" ||
		status["weapon"] != "Fists" || status["gold"] != float64(50000) || !strings.Contains(f.Text, "50,000") {
		t.Fatal(f)
	}
	if f := call("console_input", arguments{"keys": "\n"}); f.State != nil || f.Prompt != "town_square" {
		t.Fatal(f)
	}
	for _, tc := range []struct{ key, shop string }{{"K", "weapon"}, {"A", "armour"}} {
		f = call("console_input", arguments{"keys": tc.key})
		if f.Prompt != tc.shop+"_shop" {
			t.Fatal(f)
		}
		f = call("list_shop_items", arguments{"page": 1})
		list := f.State.(map[string]any)
		rows := list["items"].([]any)
		row := rows[0].(map[string]any)
		if list["shop"] != tc.shop || len(rows) != game.EquipmentCount || len(row) != 5 || row["required"] != float64(0) || !strings.Contains(f.Text, row["name"].(string)) {
			t.Fatal(f)
		}
		compact := call("list_shop_items", arguments{"compact": true})
		last := rows[len(rows)-1].(map[string]any)
		if !reflect.DeepEqual(compact.State, list) || last["red"] != true || last["required"].(float64) <= list["available"].(float64) {
			t.Fatalf("compact list: %+v", compact)
		}
		buy := call("console_input", arguments{"keys": "B", "compact": true})
		if buy.Prompt != tc.shop+"_number" {
			t.Fatal(buy)
		}
		for _, text := range []string{compact.Text, buy.Text} {
			for _, r := range rows {
				if !strings.Contains(text, r.(map[string]any)["name"].(string)) || !strings.Contains(text, list["requirement"].(string)) {
					t.Fatalf("missing row %v in %s", r, text)
				}
			}
		}
		call("console_input", arguments{"keys": "0\n"})
		if tc.shop == "armour" {
			row = rows[len(rows)-1].(map[string]any)
		}
		order := arguments{"item": row["item"]}
		f = call("buy_item", order)
		offer := f.State.(map[string]any)
		if offer["name"] != row["name"] || offer["price"] != row["price"] || offer["shop"] != tc.shop {
			t.Fatal(f)
		}
		if replay := call("buy_item", order); !reflect.DeepEqual(f, replay) {
			t.Fatal("retry changed the offer")
		}
		if tc.shop == "armour" {
			if f.Prompt != "more" || offer["must_sell_first"] != true || offer["affordable"] != false || strings.Contains(f.Text, "Agreed, friend?") {
				t.Fatalf("invalid offer: %+v", f)
			}
		} else {
			if f.Prompt != "yes_no" || offer["must_sell_first"] != false || offer["affordable"] != true {
				t.Fatal(f)
			}
			f = call("console_input", arguments{"keys": "Y", "expect_prompt": "yes_no"})
			if f.State != nil {
				t.Fatalf("stale offer: %+v", f)
			}
		}
		if f.Prompt == "more" {
			f = call("console_input", arguments{"keys": "\n"})
		}
		if f.Prompt != tc.shop+"_shop" {
			t.Fatal(f)
		}
		call("console_input", arguments{"keys": "R"})
	}
	f = call("get_character_status", nil)
	status = f.State.(map[string]any)
	if status["base_strength"].(float64) >= status["strength"].(float64) || status["weapon"] != "Stick" || status["armour"] != "Coat" || status["gold"].(float64) >= 50000 {
		t.Fatal(f)
	}
	call("console_input", arguments{"keys": "\n"})
	forest := call("visit_forest", nil)
	// The angel song event can interrupt entry with three pages of its own.
	for i := 0; i < 3 && forest.Prompt == "more"; i++ {
		if forest.State != nil {
			t.Fatalf("premature forest details: %+v", forest)
		}
		forest = call("console_input", arguments{"keys": "\n", "expect_prompt": "more"})
	}
	view, _ := forest.State.(map[string]any)
	if forest.Prompt != "forest" || len(view) != 5 || view["forest_fights"] != status["forest_fights"] {
		t.Fatal(forest)
	}
	if stopped := call("buy_item", arguments{"item": 2}); stopped.Prompt != "forest" || stopped.Summary == nil || !reflect.DeepEqual(stopped.State, view) {
		t.Fatal(stopped)
	}
	search := arguments{}
	f = call("look_for_trouble", search)
	if replay := call("look_for_trouble", search); !reflect.DeepEqual(f, replay) {
		t.Fatal("retry rerolled the search")
	}
	// A forest search may also stop at an event or other question.
	if f.Prompt == "fight" {
		if stopped := call("fight_round", arguments{"choice": "unlisted"}); stopped.Summary == nil || !reflect.DeepEqual(stopped.State, f.State) {
			t.Fatalf("unlisted move changed combat: %+v", stopped)
		}
		move := arguments{"choice": "stats"}
		f = call("fight_round", move)
		if f.Prompt != "more" || f.State.(map[string]any)["name"] != "Wren" {
			t.Fatal(f)
		}
		if replay := call("fight_round", move); !reflect.DeepEqual(f, replay) {
			t.Fatal("retry advanced combat")
		}
	}
}

func TestMCPShopWaitsForMatchingNumberPrompt(t *testing.T) {
	for _, stop := range []string{"more", "yes_no", "armour_number", "weapon_shop", ""} {
		next := shopAction(2)
		if keys, _ := next(doormcp.ConsoleFrame{Prompt: "weapon_shop"}); keys != "B" {
			t.Fatal(keys)
		}
		if keys, _ := next(doormcp.ConsoleFrame{Prompt: stop}); keys != "" {
			t.Fatalf("redirected %q at %q", keys, stop)
		}
	}
}

func TestTwoMCPWarriors(t *testing.T) {
	dir := t.TempDir()
	worker := doormcp.BrokerHandler(gameServer(dir, options{}), "lord")
	a := enterTown(t, dir, worker, 7, "Wren")
	b := enterTown(t, dir, worker, 8, "Falcon")
	for name, call := range map[string]func(string, arguments) doormcp.ConsoleFrame{"Wren": a, "Falcon": b} {
		f := call("get_character_status", nil)
		if !strings.Contains(f.Text, name) {
			t.Fatal(f)
		}
	}
	pf, err := game.OpenRecordFile[game.Player](filepath.Join(dir, "player.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer pf.Close()
	for i := range 2 {
		var p game.Player
		if err := pf.Read(i, &p); err != nil || !p.OnNow {
			t.Fatalf("warrior %d offline: %v", i, err)
		}
	}

	input := func(keys string) arguments { return arguments{"keys": keys} }
	a("console_input", input("\n"))
	b("console_input", input("\n"))
	if f := a("visit_dueling_field", nil); f.Prompt != "slaughter" {
		t.Fatal(f)
	}
	if f := a("console_input", input("SFalcon\nY")); f.Prompt != "yes_no" || !strings.Contains(f.Text, "Attack") {
		t.Fatal(f)
	}
	challenge := input("Y")
	if f := a("console_input", challenge); f.Ready {
		t.Fatal(f)
	}
	if f := b("read_mail", nil); f.Prompt != "yes_no" || !strings.Contains(f.Text, "Online Duel") {
		t.Fatal(f)
	}
	answer := input("Y")
	first, second, pending := b, a, challenge
	f := b("console_input", answer)
	if !f.Ready {
		first, second, pending = a, b, answer
		f = a("console_input", challenge)
	}
	if !strings.Contains(f.Text, "ATTACK FIRST") {
		t.Fatalf("no first strike: %+v", f)
	}
	if f = first("console_input", input("\n")); f.Prompt != "online_duel" {
		t.Fatal(f)
	}
	strike := input("A")
	if f = first("console_input", strike); f.Ready {
		t.Fatal(f)
	}
	if f = second("console_input", pending); f.Prompt != "online_duel" {
		t.Fatal(f)
	}
	if f = second("console_input", input("R")); !strings.Contains(f.Text, "elude") {
		t.Fatal(f)
	}
	if f = first("console_input", strike); !f.Ready {
		t.Fatal(f)
	}
}

func TestMCPMailConfirmation(t *testing.T) {
	dir := t.TempDir()
	worker := doormcp.BrokerHandler(gameServer(dir, options{}), "lord")
	enterTown(t, dir, worker, 7, "Wren")
	send := enterTown(t, dir, worker, 8, "Falcon")
	f := send("console_input", arguments{"expect_prompt": "town_square", "keys": "WWren\nYGre", "compact": true})
	if f.Prompt != "mail_line" {
		t.Fatal(f)
	}
	f = send("console_input", arguments{"expect_prompt": "mail_line", "keys": "etings\n\n", "compact": true})
	if f.Prompt != "town_square" || strings.Count(f.Text, "Mail sent.") != 1 {
		t.Fatal(f)
	}
}

func TestCompanionStatsReadOnly(t *testing.T) {
	dir := t.TempDir()
	caller := doormcp.Caller{BoardID: "board", PlayerID: 2, World: "lord", Grant: "read"}
	pf, err := game.OpenRecordFile[game.Player](filepath.Join(dir, "player.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if err = pf.Write(0, &game.Player{Name: "Wren", RealName: caller.PlayerKey(), Exp: 765}); err != nil {
		t.Fatal(err)
	}
	pf.Close()
	worker := doormcp.BrokerHandler(gameServer(dir, options{}), caller.World)
	header, err := caller.Encode()
	if err != nil {
		t.Fatal(err)
	}
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(doormcp.CallerHeader, header)
		worker.ServeHTTP(w, r)
	}))
	defer web.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: web.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	res, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "companion_stats", Arguments: struct{}{}})
	if err != nil || res.IsError {
		t.Fatal(err, res)
	}
	raw, err := json.Marshal(res.StructuredContent)
	var stats map[string]any
	if err != nil || json.Unmarshal(raw, &stats) != nil || stats["xp"] != float64(765) || stats["day_not_started"] != true || stats["as_of"] != "last_save" {
		t.Fatal(string(raw))
	}
}
