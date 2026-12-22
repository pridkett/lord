package game

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/pridkett/bbs-common/cells"
	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/rip"
)

// Console is the part of dorkit's dk.console that lord.js uses: an ANSI
// screen with a current CGA attribute, key input with named extended keys
// ("KEY_UP", ...), and getstr line editing.
type Console struct {
	sess         *door.Session
	Attr         int // dk.console.attr.value: CGA attribute (blink<<7 | bg<<4 | fg)
	sent         int // attribute last sent to the terminal (-1: unknown)
	Rows         int
	Cols         int
	scene        *rip.Renderer
	refreshScene func()
	sceneMouse   func(door.Key) bool
	sceneDirty   bool
	sceneReset   bool
	editing      bool
	pending      []door.Key
	hangup       bool
}

// NewConsole wraps a door session.
func NewConsole(sess *door.Session) *Console {
	c := &Console{sess: sess, Attr: 7, sent: -1, Rows: 24, Cols: 80}
	if sess.Ctx.Terminal.Rows > 0 {
		c.Rows = sess.Ctx.Terminal.Rows
	}
	if sess.Ctx.Terminal.Cols > 0 {
		c.Cols = sess.Ctx.Terminal.Cols
	}
	return c
}

// CGA colour order to ANSI colour numbers.
var cgaToANSI = [8]int{0, 4, 2, 6, 1, 5, 3, 7}

func (c *Console) syncAttr() {
	if c.Attr == c.sent {
		return
	}
	a := c.Attr
	seq := "\x1b[0"
	if a&0x08 != 0 {
		seq += ";1"
	}
	if a&0x80 != 0 {
		seq += ";5"
	}
	seq += ";" + strconv.Itoa(30+cgaToANSI[a&7]) + ";" + strconv.Itoa(40+cgaToANSI[(a>>4)&7]) + "m"
	c.sess.Print(seq)
	c.sent = a
}

// Print writes UTF-8 text in the current attribute.
func (c *Console) Print(s string) {
	if s == "" {
		return
	}
	if c.scene != nil {
		if !c.scene.Window.Bounds.Empty() {
			c.scene.WriteText(s, c.Attr)
			c.sceneDirty = true
		}
		return
	}
	c.syncAttr()
	c.sess.Print(s)
}

// Raw writes bytes without touching the attribute.
func (c *Console) Raw(s string) { c.sess.Print(s) }

// Clear clears the screen in the current attribute and homes the cursor.
func (c *Console) Clear() {
	if c.scene != nil {
		c.scene.ClearText(c.Attr, false)
		c.sceneDirty = true
		return
	}
	c.syncAttr()
	c.Raw(ansi.EraseEntireScreen + ansi.CursorHomePosition)
}

// ClearEOL clears to the end of the line.
func (c *Console) ClearEOL() {
	if c.scene != nil {
		c.scene.ClearText(c.Attr, true)
		c.sceneDirty = true
		return
	}
	c.syncAttr()
	c.Raw(ansi.EraseLineRight)
}

// GotoXY moves the cursor to 0-based column x, row y.
func (c *Console) GotoXY(x, y int) {
	if c.scene != nil {
		c.scene.MoveCursor(x, y)
		c.sceneDirty = c.sceneDirty || c.editing
		return
	}
	c.Raw(ansi.CursorPosition(x+1, y+1))
}

// MoveX moves the cursor n columns right (left when negative).
func (c *Console) MoveX(n int) {
	if c.scene != nil {
		p := c.scene.Window.Cursor
		c.scene.MoveCursor(p.X+n, p.Y)
		c.sceneDirty = c.sceneDirty || c.editing
		return
	}
	switch {
	case n > 0:
		c.Raw(ansi.CursorForward(n))
	case n < 0:
		c.Raw(ansi.CursorBackward(-n))
	}
}

// Flush sends buffered output.
func (c *Console) Flush() {
	if c.refreshScene != nil {
		c.refreshScene()
	}
	_ = c.sess.Flush()
}

// keyName turns a decoded key into dorkit's key string.
func keyName(k door.Key) string {
	switch k {
	case door.KeyUp:
		return "KEY_UP"
	case door.KeyDown:
		return "KEY_DOWN"
	case door.KeyLeft:
		return "KEY_LEFT"
	case door.KeyRight:
		return "KEY_RIGHT"
	case door.KeyHome:
		return "KEY_HOME"
	case door.KeyEnd:
		return "KEY_END"
	case door.KeyInsert:
		return "KEY_INS"
	case door.KeyDelete:
		return "KEY_DEL"
	case door.KeyPgUp:
		return "KEY_PGUP"
	case door.KeyPgDn:
		return "KEY_PGDN"
	case door.KeyF1, door.KeyF2, door.KeyF3, door.KeyF4, door.KeyF5,
		door.KeyF6, door.KeyF7, door.KeyF8, door.KeyF9, door.KeyF10:
		return "KEY_F" + strconv.Itoa(int(k-door.KeyF1)+1)
	case door.KeyUnknown:
		return "KEY_UNKNOWN"
	}
	if k.IsRune() {
		return string(k.Rune())
	}
	return "KEY_UNKNOWN"
}

// WaitKey reports whether a key arrives within ms milliseconds
// (dk.console.waitkey).
func (c *Console) WaitKey(ms int) bool {
	if c.refreshScene != nil {
		c.Flush()
	}
	if len(c.pending) > 0 || c.hangup {
		return true
	}
	d := time.Duration(ms) * time.Millisecond
	if d <= 0 {
		d = time.Millisecond
	}
	k, ok, err := c.sess.KeyWithin(d)
	if err != nil {
		if errors.Is(err, door.ErrTimeUp) {
			// getstr and terminal detection also wait here, outside inputEvent.
			panic(exitSignal{0})
		}
		c.hangup = true
		return true
	}
	if ok {
		c.pending = append(c.pending, k)
	}
	return ok
}

// GetKey returns a waiting key, or "" when none is waiting
// (dk.console.getkey returning undefined).
func (c *Console) GetKey() string {
	if k, ok := c.nextEvent(); ok {
		return keyName(k)
	}
	return ""
}

func (c *Console) nextEvent() (door.Key, bool) {
	if len(c.pending) == 0 && !c.WaitKey(0) {
		return 0, false
	}
	if len(c.pending) > 0 {
		k := c.pending[0]
		c.pending = c.pending[1:]
		if c.scene != nil && k == '\f' { // Ctrl-L after a client-side image reset.
			c.sceneReset = true
			return 0, false
		}
		if c.sceneMouse != nil && c.sceneMouse(k) {
			return 0, false
		}
		return k, true
	}
	if c.hangup {
		// dorkit's connection-closed handling ends the script.
		panic(exitSignal{0})
	}
	return 0, false
}

// GetStrOpts are dorkit's getstr options that lord.js uses.
type GetStrOpts struct {
	Carry    *string // optional word carried to the next editable line on overflow
	Prompt   string  // repeat the console guard as each character consumes it
	Len      int     // max length (default 80)
	Edit     string  // initial value
	Integer  bool    // digits only
	InputBox bool    // draw the input box
	NoCRLF   bool    // crlf:false
	Select   bool    // select the edit value (typing replaces it)
	Attr     int     // input attribute; -1 = current
	Hotkeys  string
	Timeout  time.Duration
}

// GetStr is dk.console.getstr: a line editor.
func (c *Console) GetStr(o GetStrOpts) string {
	if c.scene != nil {
		c.editing, c.sceneDirty = true, true
		defer func() { c.editing, c.sceneDirty = false, true }()
	}
	if o.Len == 0 {
		o.Len = 80
	}
	attr := c.Attr
	if o.Attr >= 0 && o.InputBox {
		attr = o.Attr
	}
	selAttr := attr&0x88 | (attr&0x07)<<4 | (attr>>4)&0x07
	str := []rune(o.Edit)
	sel := o.Select && len(str) > 0
	// width is the display width of runes; the cursor moves in cells.
	width := func(rs []rune) int { return cells.Width(string(rs)) }
	c.Attr = attr
	if o.InputBox {
		c.Print(strings.Repeat(" ", o.Len))
		c.MoveX(-o.Len)
	}
	if sel {
		c.Attr = selAttr
	}
	c.Print(string(str))
	c.Attr = attr
	pos := len(str)
	selectKeep := func() {
		if sel {
			sel = false
			c.MoveX(-width(str[:pos]))
			c.Print(string(str))
			pos = len(str)
		}
	}
	selectErase := func() {
		if sel {
			sel = false
			c.MoveX(-width(str[:pos]))
			w := width(str)
			c.Print(strings.Repeat(" ", w))
			c.MoveX(-w)
			str = nil
			pos = 0
		}
	}
	for {
		if o.Prompt != "" {
			c.sess.ConsolePrompt(o.Prompt)
		}
		wait := 1000
		if o.Timeout > 0 {
			wait = int(o.Timeout / time.Millisecond)
		}
		if !c.WaitKey(wait) {
			if o.Timeout > 0 {
				return string(str)
			}
			continue
		}
		key := c.GetKey()
		if o.Hotkeys != "" && len(str) == 0 && len(key) == 1 && strings.Contains(o.Hotkeys, key) {
			if key[0] >= 32 {
				c.Print(key)
			}
			if !o.NoCRLF {
				c.Print("\r\n")
			}
			return key
		}
		switch key {
		case "KEY_HOME":
			selectKeep()
			c.MoveX(-width(str[:pos]))
			pos = 0
		case "KEY_END":
			selectKeep()
			c.MoveX(width(str[pos:]))
			pos = len(str)
		case "KEY_LEFT":
			selectKeep()
			if pos > 0 {
				pos--
				c.MoveX(-width(str[pos : pos+1]))
			}
		case "KEY_RIGHT":
			selectKeep()
			if pos < len(str) {
				c.MoveX(width(str[pos : pos+1]))
				pos++
			}
		case "\x7f", "\b":
			selectErase()
			if pos == 0 {
				break
			}
			gone := width(str[pos-1 : pos])
			str = append(str[:pos-1:pos-1], str[pos:]...)
			pos--
			c.MoveX(-gone)
			c.Print(string(str[pos:]) + strings.Repeat(" ", gone))
			c.MoveX(-gone - width(str[pos:]))
		case "KEY_DEL":
			selectErase()
			if pos >= len(str) {
				break
			}
			gone := width(str[pos : pos+1])
			str = append(str[:pos:pos], str[pos+1:]...)
			c.Print(string(str[pos:]) + strings.Repeat(" ", gone))
			c.MoveX(-gone - width(str[pos:]))
		case "\r":
			if !o.NoCRLF {
				c.Print("\r\n")
			}
			return string(str)
		case "":
		default:
			r, size := utf8.DecodeRuneInString(key)
			if size != len(key) || !unicode.IsPrint(r) {
				break
			}
			if o.Integer && (r < '0' || r > '9') {
				break
			}
			selectErase()
			// Len bounds both the characters and the cells they take.
			if len(str) >= o.Len || width(str)+cells.RuneWidth(r) > o.Len {
				if o.Carry != nil && pos == len(str) {
					// Only wrap as the caller types past the edge. Enter on an
					// exactly full line must not also finish the announcement.
					*o.Carry = key
					line := string(str)
					if r == ' ' {
						*o.Carry = ""
					} else if cut := strings.LastIndex(line, " "); cut > 0 {
						if len([]rune(line[cut+1:]+key)) <= o.Len && cells.Width(line[cut+1:]+key) <= o.Len {
							*o.Carry = line[cut+1:] + key
							c.MoveX(-cells.Width(line[cut:]))
							c.ClearEOL()
							str = []rune(line[:cut])
						}
					}
					c.Print("\r\n")
					return string(str)
				}
				break
			}
			str = append(str[:pos:pos], append([]rune{r}, str[pos:]...)...)
			c.Print(string(str[pos:]))
			pos++
			c.MoveX(-width(str[pos:]))
		}
	}
}
