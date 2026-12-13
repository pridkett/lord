package game

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/pridkett/doorgames-common/door"
)

func TestTwoBoardsOnSharedRealm(t *testing.T) {
	t.Setenv("RENEGADE_LORD_GRAPHICS", "ansi")
	remote := startRealmFixture(t)
	dirA, dirB := t.TempDir(), t.TempDir()
	openGame := func(dir, board, alias string, sess *door.Session) *Game {
		g := New(dir, sess)
		g.Ctx.BoardID, g.Ctx.PlayerID, g.Ctx.Alias = board, 7, alias
		if err := writeLines(g.gamedir("lord.ini"),
			"GameServer="+remote.Addr().String(),
			"GameUser="+board,
			"GamePassword=fixture",
			"GameServerCA="+remote.cert,
		); err != nil {
			t.Fatal(err)
		}
		g.LoadSettings("", "")
		return g
	}

	a := openGame(dirA, "east", "First BBS alias", nil)
	a.openRemoteRealm()
	t.Cleanup(a.onExit)
	if got := a.registerWarrior("Ravén", "F", 2); got != registrationCreated {
		t.Fatalf("East registration = %v", got)
	}
	a.player.Gold = 1250
	a.player.Put()
	a.forestSaveForestGold(300)
	a.logLine("A warrior arrived from East.")

	b := openGame(dirB, "west", "West alias", nil)
	b.openRemoteRealm()
	if got := b.registerWarrior("Falcon", "M", 1); got != registrationCreated {
		t.Fatalf("West registration = %v", got)
	}
	t.Cleanup(b.onExit)
	players := b.allPlayers()
	if len(players) != 2 || players[0].Name != "Ravén" || players[0].Gold != 1250 ||
		!players[0].OnNow || players[0].remoteOwned || !players[1].remoteOwned {
		t.Fatalf("unexpected shared players: %+v", players)
	}
	if gold := b.remote.getState().ForestGold; gold != 120 {
		t.Fatalf("West sees %d shared forest gold, want 120", gold)
	}
	b.mailTo(int64(a.player.Record), "Greetings from West")

	// A lost socket skips the client's exit handler. The server must release
	// the warrior while keeping the updates already acknowledged.
	if err := a.remote.conn.Close(); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Second); b.playerGet(0).OnNow; {
		if time.Now().After(deadline) {
			t.Fatal("server kept the interrupted warrior online")
		}
		time.Sleep(10 * time.Millisecond)
	}

	var output bytes.Buffer
	var entered, continued, enteredTown, quit bool
	ctx := door.Local("Renamed caller")
	sess, err := door.Open(ctx, nil, &output, door.Options{
		ReadKey: func(wait time.Duration) (door.Key, bool, error) {
			// KeyWithin passes the remaining duration, just under a second for input.
			if wait < 900*time.Millisecond {
				return 0, false, nil
			}
			s := output.String()
			switch {
			case !entered && strings.Contains(s, "Your choice, warrior?"):
				entered = true
				return 'E', true, nil
			case !continued && strings.Contains(s, "odays happenings again"):
				continued = true
				return 'C', true, nil
			case continued && !enteredTown && strings.Contains(s, "Town Square"):
				enteredTown = true
				return 'Q', true, nil
			case enteredTown && !quit:
				quit = true
				return 'Y', true, nil
			case quit:
				return 0, false, door.ErrHangup
			default:
				return door.KeyEnter, true, nil
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	returning := openGame(dirA, "east", "Renamed caller", sess)
	if code, err := returning.Run(); code != 0 || err != nil {
		t.Fatalf("returning door exit %d: %v", code, err)
	}
	if !enteredTown || returning.player == nil || returning.player.Record != 0 ||
		returning.player.Gold != 1250 || !strings.Contains(output.String(), "Greetings from West") ||
		!strings.Contains(output.String(), "A warrior arrived from East.") {
		t.Fatalf("normal startup did not restore East's warrior, mail, and news (town=%t)", enteredTown)
	}
	if b.playerGet(0).OnNow {
		t.Fatal("normal exit left the returning warrior online")
	}
	remote.mu.Lock()
	remote.dropStateFor = "east"
	remote.mu.Unlock()
	var failureOutput bytes.Buffer
	failedSession, err := door.Open(ctx, strings.NewReader("\r"), &failureOutput, door.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer failedSession.Close()
	failed := openGame(dirA, "east", "Renamed caller", failedSession)
	if code, err := failed.Run(); code != 1 || err == nil ||
		!strings.Contains(failureOutput.String(), "The shared LORD realm is unavailable") {
		t.Fatalf("truncated server response returned exit %d, error %v", code, err)
	}

	for _, dir := range []string{dirA, dirB} {
		if fileExists(filepath.Join(dir, "player.bin")) || fileExists(filepath.Join(dir, "state.bin")) {
			t.Fatal("remote play opened local-world data files")
		}
	}
}

const partialStateFrame = "StateData 50\r\n{"

type realmFixturePlayer struct {
	owner  string
	fields map[string]any
}

type realmFixture struct {
	net.Listener
	cert         string
	mu           sync.Mutex
	players      []realmFixturePlayer
	mail         map[int]string
	log          string
	gold         int
	dropStateFor string
}

func startRealmFixture(t *testing.T) *realmFixture {
	t.Helper()
	https := httptest.NewTLSServer(http.NotFoundHandler())
	config := https.TLS.Clone()
	https.Close()
	listener, err := tls.Listen("tcp", "127.0.0.1:0", config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	cert := filepath.Join(t.TempDir(), "realm.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{
		Type: "CERTIFICATE", Bytes: config.Certificates[0].Certificate[0],
	}), 0o600); err != nil {
		t.Fatal(err)
	}
	r := &realmFixture{Listener: listener, cert: cert, mail: make(map[int]string), gold: 100}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go r.serve(t, conn)
		}
	}()
	return r
}

func (r *realmFixture) serve(t *testing.T, conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	board := ""
	active := -1
	defer func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if active >= 0 {
			r.players[active].fields["on_now"] = false
		}
	}()
	for {
		raw, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		req := strings.Fields(raw)
		if len(req) == 0 {
			return
		}
		var data []byte
		if req[0] == "PutPlayer" || req[0] == "WriteMail" || req[0] == "LogEntry" {
			n, _ := strconv.Atoi(req[len(req)-1])
			data = make([]byte, n+2)
			if _, err := io.ReadFull(reader, data); err != nil || string(data[n:]) != "\r\n" {
				return
			}
			data = data[:n]
		}
		r.mu.Lock()
		reply := r.handle(t, req, data, &board, &active)
		r.mu.Unlock()
		if reply == "" {
			return
		}
		if _, err := io.WriteString(conn, reply); err != nil || reply == partialStateFrame {
			return
		}
	}
}

func (r *realmFixture) handle(t *testing.T, req []string, data []byte, board *string, active *int) string {
	frame := func(label, body string) string {
		return fmt.Sprintf("%s %d\r\n%s\r\n", label, len(body), body)
	}
	rec := -1
	if len(req) > 1 {
		rec, _ = strconv.Atoi(req[1])
	}
	result := "OK\r\n"
	switch req[0] {
	case "Auth":
		if len(req) != 3 || req[2] != "fixture" {
			return ""
		}
		*board = req[1]
	case "RecordCount":
		result = fmt.Sprintf("%d\r\n", len(r.players))
	case "NewPlayer":
		rec = len(r.players)
		r.players = append(r.players, realmFixturePlayer{owner: *board, fields: map[string]any{
			"Record": rec, "name": "", "real_name": "", "hp": 20, "hp_max": 20,
			"exp": 1, "gold": 500, "time": 2147483648, "married_to": -1,
			"arm": "Coat", "arm_num": 1, "weapon": "Stick", "weapon_num": 1,
			"high_spirits": true,
		}})
		fallthrough
	case "GetPlayer":
		p := r.players[rec]
		p.fields["Yours"] = p.owner == *board
		body, _ := json.Marshal(p.fields)
		result = frame("PlayerRecord", string(body))
	case "SetPlayer":
		if *board != r.players[rec].owner || r.players[rec].fields["on_now"] == true {
			return ""
		}
		*active = rec
	case "PutPlayer":
		if *board != r.players[rec].owner {
			return ""
		}
		var patch map[string]any
		if !utf8.Valid(data) {
			t.Errorf("remote record is not UTF-8: %q", data)
		}
		if err := json.Unmarshal(data, &patch); err != nil || len(patch) != 59 {
			t.Errorf("invalid full remote record (%d fields): %v", len(patch), err)
			return ""
		}
		for key, value := range patch {
			r.players[rec].fields[key] = value
		}
	case "GetState":
		if *board == r.dropStateFor {
			return partialStateFrame
		}
		result = frame("StateData", fmt.Sprintf(`{"latesthero":"Master Turgon","married_to_seth":-1,"married_to_violet":-1,"last_bar":-1,"forest_gold":%d}`, r.gold))
	case "AddForestGold":
		r.gold += rec
	case "LogEntry":
		r.log += string(data) + "\r\n"
	case "GetLogFrom", "GetLogRange":
		result = frame("LogData", r.log)
	case "CheckMail":
		result = "No\r\n"
		if r.mail[rec] != "" {
			result = "Yes\r\n"
		}
	case "WriteMail":
		r.mail[rec] += string(data) + "\r\n"
	case "GetMail":
		result = frame("Mail", r.mail[rec])
		delete(r.mail, rec)
	case "KillMail":
		delete(r.mail, rec)
	default:
		t.Errorf("unexpected command %q", req[0])
		return ""
	}
	return result
}

// The original server and boards from before UTF-8 send strings as raw
// CP437 bytes; UTF-8 peers send UTF-8. Each field is decoded on its own.
func TestRemoteRecordDecodesLegacyCP437Strings(t *testing.T) {
	var r remoteRealm
	p := &Player{Record: -1}
	r.decodePlayer([]byte("{\"Record\":3,\"Yours\":false,\"name\":\"Rav\x82n\",\"weapon\":\"Épée\"}"), p)
	if p.Record != 3 || p.Name != "Ravén" || p.Weapon != "Épée" {
		t.Fatalf("decoded %d %q %q, want 3 \"Ravén\" \"Épée\"", p.Record, p.Name, p.Weapon)
	}
}
