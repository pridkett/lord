package main

import (
	"testing"

	"github.com/pridkett/doorgames-common/door"
)

func TestPlayContext(t *testing.T) {
	t.Setenv("RENEGADE_CONTEXT", "/missing/file")
	t.Setenv("RENEGADE_CONTEXT_JSON", "")
	t.Setenv("DOOR_MINUTES", "")
	t.Setenv("RENEGADE_KITTY_GRAPHICS", "1")
	o, _, ok := parseArgs([]string{"play", "--context-json", `{"version":1,"board_id":"realm","player_id":7,"alias":"Raven","node":2,"security":25,"seconds_left":300,"terminal":{"cols":96,"rows":32}}`, "-m", "20", "-M", "menus"})
	if !ok || o.menu != "menus" {
		t.Fatal(o)
	}
	ctx, err := door.LoadContext()
	if err != nil || ctx.PlayerKey() != "realm:7" || ctx.Alias != "Raven" || ctx.SecondsLeft != 300 || ctx.Terminal.Cols != 96 || ctx.Terminal.Rows != 32 || ctx.Node != 2 || ctx.Security != 25 || !ctx.KittyGraphics {
		t.Fatalf("%+v, %v", ctx, err)
	}
}
