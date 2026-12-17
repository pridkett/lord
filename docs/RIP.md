# RIPscrip in LORD

LORD draws RIPscrip 1.54 scenes (vector graphics, icons and mouse buttons)
when the caller's terminal speaks RIP.  This is what a terminal (SyncTERM,
or Afterbaud's browser terminal) has to do to get them.  Everything below is
7-bit ASCII, so it is the same bytes in UTF-8.

The game side is `internal/game/rip.go` (a translation of lord.js's
`start()`, `upload_if_newer()`, `supports_syncterm_cache()` and
`lrdrip()`); `rip_test.go` has a fake terminal that implements the terminal
side and is a good reference.

## Kitty graphics

The version 1 launch context carries `kitty_graphics`. The effective
`AFTERBAUD_KITTY_GRAPHICS` environment setting takes precedence. A Kitty
launch on an interactive screen of at least 20 columns and 12 rows uses
the built-in renderer. A pipe, a smaller screen or `DOOR_UI=classic` uses
the text path for that launch.

The renderer in `internal/rip` replays the graphics commands used by
`lordrip.lrd` on a 640×350 indexed framebuffer. It reads the original
four-plane ICNs on first use, caches decoded icons for the caller and
composites layers in scene order. This preserves palette changes, image
clipboard operations and scenes that update an earlier image. World and
menu directory overrides use the existing game asset lookup.

Classic RIP places the complete scene, live text and keyboard hint in one
Kitty image. Illustrated Kitty can place the status panel, artwork and menu
separately, so a clock tick or focus change can leave the artwork alone.
The parts cover the same terminal grid as the original raster. If their
edges cannot line up with whole cells, LORD uses one image.

LORD stores PNGs by content for the current graphics session. It uploads
new images with `a=t` and places them with `a=p`. Revisiting a scene can
reuse its images while redrawing changed text. The cache keeps up to 8 MiB
of decoded image data and releases the least recently used hidden images
first. Clearing the screen, switching buffers or resizing invalidates it.
**Ctrl-L** forces a fresh upload if the terminal lost images on its own.
Opening a text-only viewport or leaving graphics releases LORD's images.

RIP text-window commands set the font cell size, cursor origin, wrapping
and scrolling for the game text. The fixed-coordinate shop lists and
blackjack table use the terminal text interface.

The renderer uses an embedded CP437 bitmap font for labels and game text,
including a substitute for the original BGI stroke fonts. Characters the
font lacks are drawn as `?`. Small lettering
uses contrasting ink against the scene. Click a painted button or an authored
mouse region to send its command. A button with several choices opens its
pick list. Tab opens the action lightbar over
the artwork. Use shortcuts, arrows and Enter, or click a row. Escape restores
the scene. Raw RIP, terminal file operations and SyncTERM cache
requests are confined to the native RIP path. See the [RIPscrip 1.54
reference](https://files.mpoli.fi/pub/unpacked/software/programm/pascal/ddplus71.zip/_riplink.zip/ripscrip.doc)
and the [Kitty graphics protocol](https://sw.kovidgoyal.net/kitty/graphics-protocol/).

## 1. Native RIP detection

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

If the cache probe gets no answer within 10 seconds, LORD requests the icon's
size and modification time using RIP's file query (`!|1F030000NAME`).
Missing or stale icons are sent with single-file
[YMODEM-g batches][ymodem], as in Synchronet LORD. The link needs to pass
binary bytes unchanged in both directions. Use a direct or otherwise
binary-transparent connection for a legacy native RIP client. The browser
and other UTF-8 terminal bridges should use Kitty or the SyncTERM cache
path. If the receiver cancels the transfer or stops responding, LORD exits
transfer mode and continues in ANSI.

[ymodem]: https://techheap.packetizer.com/communications/modems/xmodem-ymodem_reference.html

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

### Standalone mouse regions in shipped scenes

Kitty displays the gameplay commands in `1M` regions in the Tab menu.
Duplicate shortcuts share one menu row. A click inside overlapping regions
goes to the most recently drawn field. Scene clears and `1K` remove old fields.

| Scene | Standalone host commands |
|---|---|
| Forest and healers | `1`, `2`, `3` inspect details in the artwork |
| Bank | `1`, `2`, `3` inspect bank details, `W` withdraws |
| Town Square | `1` statistics, `Q` quit, `L` list warriors |
| Inn | `1` Violet artwork, `2` guitar artwork, `F` flirt |
| Intro and death | `S` story, `C` continue |
| Shop overlays and new-player art | `^M` continue |
| Bartender overlay | `(null)` sends no command |
