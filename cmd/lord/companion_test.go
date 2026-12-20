package main

import (
	"bytes"
	"encoding/json"
	"github.com/pridkett/lord/internal/game"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/pridkett/doorgames-common/doormcp"
)

func TestCompanionReadsWithoutPlay(t *testing.T) {
	c := doormcp.Caller{Alias: "Wren", BoardID: "board", PlayerID: 1, World: "game", Grant: "read"}
	dir := t.TempDir()
	pf, err := game.OpenRecordFile[game.Player](filepath.Join(dir, "player.bin"))
	if err != nil {
		t.Fatal(err)
	}
	var p game.Player
	pf.Defaults(&p)
	p.Name, p.RealName, p.Gold = "Wren", c.PlayerKey(), 98765
	if err := pf.Write(0, &p); err != nil {
		t.Fatal(err)
	}
	pf.Close()
	srv := gameServer(dir, options{})
	h := doormcp.BrokerHandler(srv, c.World)
	call := func(name string, wantError bool) json.RawMessage {
		t.Helper()
		body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `","arguments":{}}}`
		r := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		header, err := c.Encode()
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set(doormcp.CallerHeader, header)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var out struct {
			Result struct {
				IsError           bool
				StructuredContent json.RawMessage
			}
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Result.IsError != wantError || !wantError && len(out.Result.StructuredContent) == 0 {
			t.Fatalf("%s: %s", name, w.Body.String())
		}
		return out.Result.StructuredContent
	}
	var skill struct {
		Version      int
		Instructions string
		Tools        []string
	}
	if err := json.Unmarshal(call("companion_skill", false), &skill); err != nil || skill.Version != 1 || skill.Instructions == "" || len(skill.Tools) != 2 {
		t.Fatal(skill, err)
	}
	if result := call("get_warrior_status", false); !bytes.Contains(result, []byte(`"gold":98765`)) {
		t.Fatalf("wrong balance: %s", result)
	}
	for _, tool := range skill.Tools {
		c.PlayerID = 1
		if result := call(tool, false); !bytes.Contains(result, []byte(`"as_of":"last_save"`)) || !bytes.Contains(result, []byte(`"day_not_started":true`)) {
			t.Fatalf("missing timing in %s", result)
		}
		c.PlayerID = 2
		call(tool, true)
	}

}
