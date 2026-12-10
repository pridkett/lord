# Wiring native LORD into Renegade

What a Renegade agent needs to add `lord-native` next to `bre-native` and
`sre`.  Nothing here has been applied to the Renegade repository yet.

## How LORD differs from BRE/SRE

| | BRE / SRE | LORD |
|---|---|---|
| Original archive | required (commercial files) | **none**: text resources are built into the binary |
| World setup | unpack + reset | `lord --dir WORLD init` (idempotent; only writes `lord.ini` if missing) |
| World "ready" check | `DATA/GAME.DAT`, `DATA/GALAXY.II`, ... | the directory exists (data files are created on first play) |
| Capacity | 1 | multi-user: `capacity` 8, all ids on the same world share `world` |
| Normal exit codes | `[1]` / `[1,2]` | none needed: exits 0 after quit, death, time-up and hang-up; 1 only for real errors |
| Identity | alias | `board_id:player_id` (alias changes keep the warrior) |
| Encoding | cp437 | utf8 |

## Changes to make in Renegade

1. **Installer** (`games/native-realms/install.py`): add a `lord` game.
   Build with `go install github.com/pridkett/lord/cmd/lord@<tag>` (same
   `GOPRIVATE` handling as bre/sre) or take a prebuilt binary from
   `--bin-dir`; setup is `lord --dir "$ROOT/lord-native" init`.  No archive
   option or hash check.  Never run `reset` on an existing world.
2. **Demo discovery** (`cmd/renegade/native_realms.go`): add an entry for
   binary `lord`, id `lord-native`, ready when the world directory exists,
   with `Capacity: 8`, no `NormalExitCodes`.  The current loop hard-codes
   `Capacity: 1`; make it a per-game field.
3. **play.sh / play images**: register `lord-native` when the binary and
   world exist, like the other native doors.  The existing `lord` id
   (talisto/LORD.ts, Node) can stay as it is or be replaced by the native
   port; that is the owner's call.  If replaced, keep the old world: LORD.ts
   uses SQLite and its saves don't carry over.
4. **Menus**: a `door` item targeting `lord-native` in
   `examples/play/menu.json` and the default games menu.
5. **Private image**: the binary is built from a private repository, so it
   belongs only in the private `play-native` image, like bre/sre.
6. **Graphics**: Pass the version 1 door launch context and the effective
   `RENEGADE_KITTY_GRAPHICS` setting, as for SRE. LORD converts its RIP
   scenes to Kitty images inside the door. For native RIP clients, LORD draws RIP scenes when
   the terminal answers its RIP query and implements SyncTERM's icon cache.
   `docs/RIP.md` is the contract.  Nothing changes for terminals that
   don't: they answer the cursor report and get ANSI as before.

## Verification

1. `lord --dir WORLD init` twice: the second run changes nothing.
2. Browser caller: title screen with correct block art, create a warrior,
   fight in the forest, quit → back at the BBS menu with no error.
3. Same account from `renegade local` → the same warrior.
4. Two callers at once: both appear under (P)eople Online; one can attack
   or duel the other.
5. Disconnect mid-session, call again: the warrior is not stuck "online" and
   nothing waits on a stale lock.
6. Let the time limit run out: "GOD STRIKES YOU UNCONSCIOUS", back to the BBS.
7. Once the browser terminal speaks RIP: the first login uploads the 28
   icons, the second uploads none, and the town and forest scenes draw.

### Recover a warrior created before long account keys were supported

LORD identifies a caller by the launch context's case-sensitive
`board_id:player_id` key, independent of the player's BBS alias. Keys that fit
in the 50-byte `RealName` field are stored verbatim. Longer keys use
`sha256-` followed by the complete SHA-256 digest in unpadded base64url.
The `player.bin` layout and warrior record numbers stay the same.

Older builds wrote only the first 50 bytes of a long key. A prefix may belong
to several callers, so verify the original board and account from the BBS and
the exact warrior record from realm records or backups before reassigning it.
Stop all nodes for the world and make a backup of its `player.bin`.
Use a fixed-record editor with the bundled Synchronet `Player_Def` layout
to replace the identified record's `real_name` field with the value below.
Keep the warrior in the same record so its mail and relationships still point
to it. After restarting the nodes, sign in as the verified account.

```sh
python3 - 'full-board-id' 123 <<'PY'
import base64, hashlib, sys
key = f"{sys.argv[1]}:{int(sys.argv[2])}".encode()
digest = base64.urlsafe_b64encode(hashlib.sha256(key).digest()).rstrip(b"=")
print((b"sha256-" + digest).decode())
PY
```

### Realm login lockout

Put `LOCKOUT.DAT` next to the realm's data files, using the same game prefix
as `player.bin`. The [LORD 4.07 distribution][lord407] includes a sample
`LOCKOUT.DAT` and describes the accompanying `LOCKOUT.TXT` in `LORD.DOC`.

List one BBS caller name per line. LORD compares the complete entry to the
BBS alias supplied at launch, ignoring case and surrounding whitespace.
It accepts CRLF and LF line endings and UTF-8 or DOS CP437 text. Blank lines
and lines starting with an asterisk or semicolon are skipped. Update the
entry if the caller changes their BBS alias.

Denied callers see `LOCKOUT.TXT` from the same realm if it exists. A missing
or empty `LOCKOUT.DAT` permits normal login.

[lord407]: https://bbsfiles.retropc.se/filegate/cam/lordfile/lord407.zip

### Town Square terminal keys

Press `4` in the Town Square to see the active door session's remaining time
in minutes and seconds. The shared menu also lists **Time left**. Sessions
with no host time limit show **unlimited**.

The [LORD 4.07 manual][lord407] describes ASCII, ANSI and RIP as distinct
display modes. The bundled Synchronet port left key `3` as an unfinished
ANSI command. The Go edition retires that key. Choose the graphics mode at
launch with `RENEGADE_LORD_GRAPHICS` or the BBS door settings. The time display
works with the chosen graphics mode.

### Replace words in player-entered text

Place a `BADWORDS.DAT` (UTF-8, or CP437 as shipped) in the realm's data directory. The
[LORD 4.07 distribution][lord407] includes an example. The Go edition loads
the file on login. Use one `word|replacement` per line, with semicolon
comments. For example, `mist|fog` changes “MIST” to “fog” and leaves “misty”
as written.

Rules match entire words, ignoring case and LORD color codes. Replacement
text can include color codes. A color change embedded in a matched word
takes effect after its replacement. Duplicate rules use the last entry,
and replacements are applied once. Blank lines and invalid entries are
ignored. Missing configuration leaves the standard color-code filter in place.

The rules affect mail written by the player, inn and tavern conversation,
garden messages, announcements, combat sayings and messages, warrior and
child names, and player-entered romantic messages. They also apply to the
tavern's practice line. Existing messages, generated text, recipient
lookups, and gameplay commands keep their original behavior.
