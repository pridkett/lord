# RIPscrip in LORD

LORD draws RIPscrip 1.54 scenes (vector graphics, icons and mouse buttons)
when the caller's terminal speaks RIP.  This is what a terminal (SyncTERM,
or Renegade's browser terminal) has to do to get them.  Everything below is
7-bit ASCII, so Renegade's CP437/UTF-8 conversion leaves it untouched.

The game side is `internal/game/rip.go` (a translation of lord.js's
`start()`, `upload_if_newer()`, `supports_syncterm_cache()` and
`lrdrip()`); `rip_test.go` has a fake terminal that implements the terminal
side and is a good reference.

## 1. Detection (every login)

The door sends:

```
ESC [ !  ESC [ 6 n
```

* `ESC[!` is RIP's version query.  A RIP terminal answers
  `RIPSCRIP015400` (any six digits; no CR).
* `ESC[6n` is the ANSI cursor position request.  Every ANSI terminal
  answers `ESC[row;colR`; the door stops waiting at the escape, so a plain
  terminal costs no delay.  (A terminal that answers neither makes the door
  wait 10 seconds.)

A RIP terminal must send its `RIPSCRIP` answer **before** the cursor report.
Parsers that cancel a CSI sequence on ESC (xterm.js does) ignore `ESC[!`.

## 2. Icon cache (SyncTERM APC protocol)

Scenes use 28 icons (`LORD*.ICN`, ~1 MB in total; `ripIcons` in rip.go).
The door makes sure the terminal has the current copies through SyncTERM's
cache commands, sent as APC strings (`ESC _ ... ESC \`):

| Door sends | Terminal answers |
|---|---|
| `ESC_SyncTERM:C;L;test ESC\` | any APC reply within 10 s, e.g. `ESC_SyncTERM:C;L\n ESC\` — this only proves the cache exists |
| `ESC_SyncTERM:C;L;RIP/*.* ESC\` | `ESC_SyncTERM:C;L\n` then one `NAME<TAB>md5hex\n` line per cached file in the `RIP` directory (bare names such as `LORDFRM1.ICN`), then `ESC\` |
| `ESC_SyncTERM:C;S;RIP/NAME;BASE64 ESC\` | nothing: store the decoded bytes as `RIP/NAME` |

The door compares each icon's MD5 with the list and stores only the
missing or changed ones, so after the first login nothing is sent.  The
terminal should keep the cache across sessions (per BBS, e.g. in
`localStorage`/IndexedDB for the browser).

If the cache probe gets no answer within 10 s, lord.js falls back to RIP's
file query (`!|1F030000NAME`) and a YMODEM upload.  The upload only exists
under Synchronet, so the door then prints "Cache invalid, disabling RIP."
and continues in ANSI.  A RIP terminal for Renegade therefore has to
implement the cache commands.

## 3. Scenes

Scenes are the sections of `lordrip.lrd` (`@#NAME` markers).  They're sent
as plain lines: a form feed, then RIP command lines starting `!|`, each
ending in CRLF; `|#|#|#` ends a scene.  Icons are drawn with `|1I`
(load icon) with or without the extension (`|1I000000010LORDFRM1`,
`|1I000000010LORDINT1.ICN`), matched case-insensitively.  Mouse buttons
(`|1U`) carry the hotkey text the terminal sends back as keystrokes when
clicked (`e`, `q`, `^M`, ...).

Under RIP the game prints less ANSI text: menus, stats and some prompts
come from the scene, and RIP text windows (`|w`) decide where the remaining
text goes.  A terminal that ignores `|w` will lay text out wrongly.

## Testing without a RIP terminal

* `go test -run Rip ./internal/game`: detection, icon cache (first login
  stores 28 icons, the second none), plain-terminal fallback.
* The monkey test (`TestMonkey`) plays one of its three callers on a fake
  SyncTERM, so the RIP branches get random-key coverage.
* SyncTERM's "Shell" connection type (Unix builds) can run the door
  directly (`lord --dir WORLD`), with no BBS in between.
