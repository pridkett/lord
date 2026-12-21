# Legend of the Red Dragon — Go port

A Go port of **LORD 5.02 JS**, Synchronet's GPL JavaScript rewrite of the
classic BBS door *Legend of the Red Dragon* (`xtrn/lord/lord.js`, by Deuce),
as a native door for Afterbaud BBS.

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
play.  The data files keep Synchronet LORD's record layout, with text stored
as UTF-8.  Worlds written before the move to UTF-8 (including Synchronet LORD
game directories) still load: their CP437 names and messages are decoded when
read and saved back as UTF-8.

## Realm time

Arrival times in **Warriors in the Realm Now** use the door process's
local clock in the original 12-hour format without AM or PM. Both
midnight and noon appear as 12:00. The game checks the same local
calendar date when it opens the daily log and runs maintenance on the
first check of a new day. The command prompt shows time remaining.

Afterbaud passes its `TZ` environment variable to the MCP worker. The
standard Compose setup uses `AFTERBAUD_TZ` and defaults to UTC. Changing
the server timezone can change when players receive their daily turns.

## Command line

```
lord [flags] [command]

  play (default)  init  reset

  -d, --dir DIR        world directory ($LORD_DIR, else .)
      --context FILE   read an Afterbaud door launch context v1 file
      --context-json JSON   supply the same caller snapshot inline
  -a, --alias NAME     local caller name ($DOOR_ALIAS, default Sysop)
  -m, --minutes N      local time limit ($DOOR_MINUTES, default 60)
      --version
```

lord.js's own arguments still work: `RESET`, `-P PREFIX`, `-M DIR`.
Settings live in `lord.ini` (see `ref/synchronet/Sysop.doc`): inactivity
days, fights per day, deeds to win, bank transfers, clean mode, tournaments.

## Afterbaud door definition

```json
{
  "id": "lord-native",
  "name": "Legend of the Red Dragon — native port",
  "command": ["/opt/doorgames/bin/lord"],
  "directory": "/var/lib/doorgames/lord",
  "world": "lord-native",
  "encoding": "utf8",
  "capacity": 8,
  "timeout_seconds": 1800,
  "access": "S10"
}
```

* Afterbaud supplies the **door launch context v1** in `AFTERBAUD_CONTEXT_JSON`.
  LORD also accepts the legacy `AFTERBAUD_CONTEXT` file and local sessions.
  The shared door library reads the caller, account, node, security, time
  remaining and terminal dimensions. Inline JSON takes precedence over the
  file. An explicit `--context FILE` selects that file.
* A warrior belongs to the BBS account (`board_id:player_id`), not the alias;
  the warrior's name is chosen in the game.
* LORD is multi-player: several callers share the world at once (record
  locks on `player.bin`, lock files for mail, state and duels), including
  online duels between two callers.

See `docs/AFTERBAUD_INTEGRATION.md` for wiring it into the Afterbaud demo.

## Terminal menus and graphics

On an interactive ANSI terminal the entrance and Town Square use the same
lightbar menus as BRE and SRE. Use arrows, Enter, a mouse or a letter
shortcut. Set `DOOR_UI=classic` to use the scrolling menus.

On a Kitty-capable session, LORD opens the illustrated interface by default.
Its original Renaissance-style plates frame the current location, an editable
text area, live health and gold, and clickable commands. Use Tab or the
arrow keys to open all commands, or type the regular LORD shortcuts. The
illustrations are embedded in the binary.

The upper-right panel shows each forest opponent and changes with random
events. Custom `lenemy.bin` entries use the [bestiary](docs/FOREST_ART.md)
portrait when the name matches a built-in monster, ignoring color codes,
case and surrounding spaces. Other names keep the general battle scene.

Confirmation prompts such as renting a room at the Inn put their choices in
the command bar. Click an answer, press Y or N, or move the highlight with
the arrows or Tab and press Enter. Esc declines.

With **Follow board** in the browser or a local Afterbaud connection,
**P → 8** in Personal Settings requests Classic RIP on Kitty displays
(`AFTERBAUD_LEGACY_GRAPHICS=1`). An explicit LORD mode takes priority.

The Afterbaud browser offers **Illustrated Kitty**, **Classic RIP**, and **ANSI**
in its LORD selector. Classic RIP converts the original RIPscrip sections
and icons to Kitty, with their original text windows and buttons. ANSI uses
the text interface even on a Kitty-capable terminal. SyncTERM can negotiate
native RIP when no Kitty host or explicit browser choice is present.

At the entrance, **S** opens the Story, **I** opens Instructions, and **A**
opens About. Scroll with the arrows, wheel, or page keys. Click an in-game
link or press its displayed number. Esc returns to the previous page.
Click the repository link in About to open it in your browser.

Sysops can author Markdown in the `@#STORY` and `@#HINTS` sections of
`lordtxt.lrd` by starting each section with a top-level heading. A world can
also override the built-in About page by supplying `about.md`. Documents
support headings, emphasis, lists, quotes, code, hard line breaks, heading
anchors, and HTTP(S) links. Use `lord:story`, `lord:instructions`, and
`lord:about` to link between pages. The reader renders UTF-8 text.

The two equipment shops use arrow keys, item numbers, and clickable
inventory rows. Review the price and equipment requirements before
confirming a purchase.

For direct terminal play, the host can confirm Kitty support with
`AFTERBAUD_KITTY_GRAPHICS=1`. Set `LORD_GRAPHICS=ansi`, `rip`, or
`illustrated` to select the mode. For example, in a Kitty-compatible terminal:

```sh
AFTERBAUD_KITTY_GRAPHICS=1 LORD_GRAPHICS=rip lord --dir WORLD
```

## Differences from lord.js

* **RIPscrip:** native clients can use the SyncTERM icon cache or download
  missing icons with YMODEM-g over a binary-transparent link. See
  [RIP support](docs/RIP.md).
* **Other Places:** register native in-game modules with `+IGM PATH`. See
  [the module contract](docs/PORTING.md#other-places).
* **Shared worlds:** configure `GameServer` for a Synchronet LORD data
  server. See [configuration and compatibility](docs/REMOTE_REALMS.md).
* **Disconnects:** Afterbaud kills a door when the caller drops, so lord.js's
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

## Private companion questions

When Afterbaud supplies a companion link and a helper is available, the
Town Square, forest and Red Dragon Inn in ANSI and Kitty modes show `[!] Ask companion`.
Press **!** to select a helper and compose a private question. Enter
sends your question, location, XP, level, HP, forest fights, gold and
bank balance. The read-only `companion_stats` MCP tool returns those
saved counters without starting a session. Esc cancels. After the
reply, return to the same menu with Enter. This uses the existing
terminal session and leaves **?** available for the game menu.

## Player MCP

The installed Legend of the Red Dragon world uses `https://your-bbs.example/mcp/games/lord-native`.
The normal local demo uses its loopback HTTP origin. The game binary serves a
private Unix socket for Afterbaud via `lord mcp --dir WORLD --mcp-world lord-native --mcp-socket SOCKET`.

### Connect a player or SysOp agent

Start Afterbaud normally and sign in as the BBS account that owns the character.
In **Account Settings → MCP credentials**, select this game and **Read and
play**. Confirm the account password. In your MCP client add a **Streamable
HTTP** server with the displayed URL and an `Authorization: Bearer <token>`
header. Use a separate BBS account and credential for each SysOp-run character.
Revoke its credential from the same screen when retiring the agent.

Call `open_console` and follow the registration prompts on a first call.
Use `new_only: true` to refuse an existing seat. With `existing_only: true`
LORD requires a fresh seat and ends with `no_warrior` if the account
has no character. At `realm_gate` press **E** to enter. At `daily_news`
press **C** to continue.

A ready reply contains a session ID, step number and the current text prompt.
Supply the session and the returned step plus one to the next action. Use
`console_input` for other keys, with `\n` for Enter. If a reply is lost or
returns `ready: false`, retry the same tool with the same arguments. Exit from
the game menu or call `close_console` before switching back to the terminal.
Console retries are retained during the current session. After a worker restart,
reopen the game and inspect the saved state before repeating any action.

`get_warrior_status`, `get_warrior_gear` and `companion_stats` report
`as_of: "last_save"`. These values can lag a live console. When
`day_not_started` is true, enter the realm for daily updates before
judging death, remaining fights or interest. Use `get_character_status`
in town for the current warrior.

Check `prompt` before each move. The optional `state` contains values shown
to the warrior at that point. Read `text` for outcomes, events and questions.
Use `compact: true` to trim the transcript. A `summary` can explain why an
action stopped without sending a key.

| Current prompt | Tool | Result |
| --- | --- | --- |
| `town_square` | `get_character_status` | Show stats, including HP, fight counts, gold, bank, equipment, `base_strength` and `base_defense`. Continue through the usual `more` and mail prompts. |
| `town_square` | `visit_forest` | Enter the forest. At `forest`, read HP, remaining forest fights, gold and gems. An event can interrupt entry. |
| `forest` | `look_for_trouble` | Search once. Stop at the first encounter, question, pause or return. |
| `fight` | `fight_round(choice)` | Pick a `choice` from `state.choices`. Each fight prompt shows your HP, the opponent's name and HP, and the available commands. |
| `weapon_shop` or `armour_shop` | `list_shop_items(page)` | Show the numbered prices. Omit `page` or pass `1`. Compare `required` with `available` base strength or defense. `red` marks unusable items regardless of price. |
| `weapon_shop` or `armour_shop` | `buy_item(item)` | Sell your current item first. Check `state.must_sell_first` and `state.affordable`. Only confirm when the prompt is `yes_no`. |

In a `fight` frame, `state.forest: true` identifies an ordinary forest
monster. Its `state.monster_damage` gives ordinary `min` and `max` HP losses
and `power_max` after defense and any light shield. A zero can mean a miss.
Player fights, training and the Dragon omit both fields.
Use `fight_round` with `attack`, `stats`, `run` or an offered ability
(`heal`, `death_knight`, `mystical`, `thieving`). The `uses` count appears
for skills that display one. Masters forbid running and class skills. In player fights,
class skills are available only against a higher-level opponent. An offered command can fail, including `run`.
Answer follow-up questions separately with `console_input`.

Guard town services with `expect_prompt` using `bank`, `healer`, `training`,
`bartender` or `slaughter`. Amount prompts such as `deposit_amount`,
`withdraw_amount` and `heal_amount` keep their labels as you type.
Use `flirt`, `conversation`, `conversation_add` and `mail_line` at the
corresponding social prompts. `mail_more` pages through mail and
`reader_more` pages through other documents. `announcement_line` accepts
up to 75 characters within 75 columns. A blank line ends the announcement.
In the cave, continue at `cave_more` and read the options at `cave_choice`.
Other forest events can ask for `horse_dealer`,
`quest_choice` or `castle_choice`. The press uses `press_quote` for text
and `press_mood` for the tone.

From town use `console_input` with `K` for weapons or `A` for armour. Review
the offer in `state` before buying. Send `Y` or `N` with
`expect_prompt: "yes_no"` to accept or decline that offer.

At `town_square`, call `read_mail` or `visit_red_dragon_inn`. At
`red_dragon_inn`, call `woo_violet`. If she is available and the game advances
to `violet`, use `wink_at_violet` or choose another option. LORD also delivers
mail during play. Reading mail uses the normal delivery rules and may require
an answer.

The worker accepts up to eight MCP consoles. Each local warrior has one controller. Terminal callers with other
warriors can keep playing. Both channels use the same player account key and
LORD liveness lock. Use `visit_dueling_field` to open Slaughter from town and press **S** to
find a warrior. Confirm the name and the attack separately. If the
opponent is online they can use `read_mail` in town to accept or decline.
While waiting, poll with the same step and arguments. At `online_duel`
press **A** to attack or **R** to run. Remote GameServer realms still
exclude duels.

## Afterbaud SysOp menu

![LORD ANSI SysOp console with a red dragon](docs/ansi-sysop.png)

Board operators see a menu before play. Press **P** or Enter to play, or
**Q** to return to the BBS. Confirmations start on Cancel. The board role
and account identity are required. Alias and security level alone grant
no access.

**R** refills forest and player fights for all offline warriors and lets
them flirt with Violet or Seth Able again at the inn. Fallen warriors
revive at full HP. Wounded survivors keep their current HP.
The realm stays on the same day. **A** rotates the log, advances
the realm day and runs daily and module maintenance, including normal
retirement and tournament rules. Warriors get their usual new-day effects
on entry. Shared GameServer realms remain under server control.

Use **C** to edit offline warriors, equipment, class, skills, charm and relationships.
Select a warrior, then **Warrior → Dead**. Choose **false** to revive a
fallen warrior at full HP or **true** to set HP to zero and block play
for the rest of the realm day. Editing HP also updates the death status.

The ANSI console features a red dragon on color terminals
at least 78 columns by 24 rows. Smaller or monochrome screens use a compact
menu. Use the arrows and Enter, click an action or press its shortcut.
**Y** applies the proposed change. **N** or Escape cancels it.

The Royal Ledger opens across two pages in Kitty. Check the realm day and
warrior count on the left and choose an order on the right.
Use Tab or the arrow keys to move focus, or click a control.

![LORD Kitty SysOp console](docs/kitty-sysop.png)

The game respects negotiated audio capabilities. Review each proposed change
before saving. Account bindings and live session state remain protected.

An Afterbaud **Administer world** credential exposes the same controls via
`open_admin`, `admin_records`, `admin_select`, `admin_value`, `admin_reset_day`
and `admin_advance_day`. Use the session ID and next step number. Only
`admin_confirm` commits. Use `admin_cancel` to discard and `close_admin` to
release the session. Read and play credentials cannot use these tools.
