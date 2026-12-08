# Legend of the Red Dragon — Go port

A Go port of **LORD 5.02 JS**, Synchronet's GPL JavaScript rewrite of the
classic BBS door *Legend of the Red Dragon* (`xtrn/lord/lord.js`, by Deuce),
as a native door for the Go port of Renegade BBS.

The original Turbo Pascal source of LORD has never been released (the rights
belong to Metropolis Gameport).  Synchronet's rewrite is the one public
source; it follows LORD 4.0x's text, screens and rules closely.  The port is a
function-by-function translation of it (see `docs/PORTING.md`), with the
JavaScript kept in `ref/synchronet` for reference.  See `NOTICE.md` for origin
and licence.

## Build

```sh
GOPRIVATE=github.com/pridkett/* go build -o lord ./cmd/lord
go test ./...                      # LORD_MONKEY=5m go test -run Monkey ./internal/game for a long soak
```

## Setting up a world

Unlike BRE and SRE, no original archive is needed: the text resources
(`lordtxt.lrd`, the looks and sayings tables, `lord.ini`) are built into the
binary.  A copy placed in the world directory overrides the built-in one, so a
sysop can still customise screens.

```sh
lord --dir /var/lib/doorgames/lord init    # creates the directory and lord.ini
```

The game creates `player.bin`, `state.bin`, the logs and mail files on first
play.  The data files are byte-compatible with Synchronet's LORD, so an
existing Synchronet LORD game directory can be used as a world as is.

## Command line

```
lord [flags] [command]

  play (default)  init  reset

  -d, --dir DIR        world directory ($LORD_DIR, else .)
      --context FILE   read a Renegade door launch context v1 file
      --context-json JSON   supply the same caller snapshot inline
  -a, --alias NAME     local caller name ($DOOR_ALIAS, default Sysop)
  -m, --minutes N      local time limit ($DOOR_MINUTES, default 60)
      --version
```

lord.js's own arguments still work: `RESET`, `-P PREFIX`, `-M DIR`.
Settings live in `lord.ini` (see `ref/synchronet/Sysop.doc`): inactivity
days, fights per day, deeds to win, bank transfers, clean mode, tournaments.

## Renegade door definition

```json
{
  "id": "lord-native",
  "name": "Legend of the Red Dragon — native port",
  "command": ["/opt/doorgames/bin/lord"],
  "directory": "/var/lib/doorgames/lord",
  "world": "lord-native",
  "encoding": "cp437",
  "capacity": 8,
  "timeout_seconds": 1800,
  "access": "S10"
}
```

* Renegade supplies the **door launch context v1** in `RENEGADE_CONTEXT_JSON`.
  LORD also accepts the legacy `RENEGADE_CONTEXT` file and local sessions.
  The shared door library reads the caller, account, node, security, time
  remaining and terminal dimensions. Inline JSON takes precedence over the
  file. An explicit `--context FILE` selects that file.
* A warrior belongs to the BBS account (`board_id:player_id`), not the alias;
  the warrior's name is chosen in the game.
* LORD is multi-player: several callers share the world at once (record
  locks on `player.bin`, lock files for mail, state and duels), including
  online duels between two callers.

See `docs/RENEGADE_INTEGRATION.md` for wiring it into the Renegade demo.

## Terminal menus and graphics

On an interactive ANSI terminal the entrance and Town Square use the same
lightbar menus as BRE and SRE. Use arrows, Enter, a mouse or a letter
shortcut. Set `DOOR_UI=classic` to use the scrolling menus.

When Renegade enables Kitty graphics, LORD renders the original RIP scenes
across the terminal. Prompts, typed input, warrior lists and daily news appear
inside the original frames. Click a button, type a shortcut, or press Tab to open
the action lightbar over the artwork. To try a shell session on a terminal
with Kitty graphics support:

```sh
lord --dir /path/to/world play --context-json '{"version":1,"board_id":"demo","player_id":7,"alias":"Raven","node":1,"seconds_left":1800,"kitty_graphics":true}'
```

Renegade's `RENEGADE_KITTY_GRAPHICS=1` or `0` overrides the JSON setting.
The door uses the host's decision and skips the SyncTERM probe on a Kitty
launch. Native RIP clients can still use their original scenes and cache.

## Differences from lord.js

* **RIPscrip:** scenes and icons work with terminals that implement
  SyncTERM's icon cache (see `docs/RIP.md`); lord.js's YMODEM fallback is
  Synchronet-only and not ported.
* **Not ported:** the remote game server (`lordsrv.js`) and in-game modules
  (IGMs are JavaScript add-ons).  "Other Places" shows no add-ons.
* **Disconnects:** Renegade kills a door when the caller drops, so lord.js's
  exit handler can't run.  Sessions hold OS locks that the kernel releases
  when the process dies; the next session clears the stale "online" flag and
  any lock files the dead session left behind.
* lord.js bugs are fixed where it's clear what was meant, mostly typos in
  property names that silently switched features off:
  * crashes and data errors: blackjack dealing the dealer's cards to the
    player, online duels ending after the first strike, a 15-second hang
    and crash when the day's first log entry runs maintenance, marriage
    records left pointing at someone else's spouse, romantic-mail
    experience cut off at its first thousands comma;
  * features that never worked: `[Tournament]` settings, tournaments won
    on player kills, the resurrection-days limit, a thief's skill point
    from mail, Violet's kiss experience, the Old Man remembering you, the
    horse blessing skipping horse owners, the dragon slayer's greeting,
    the beheading judgement, two Olivia events, Chance taking only one
    command on a second visit;
  * rules: busted blackjack split hands no longer win.

  Harmless quirks are kept and marked `// BUG (lord.js)`.  `grep -rn
  'DIFF:' internal/` lists every deliberate change.
