package game

import (
	"fmt"
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/screen"
	"github.com/pridkett/lord/internal/rip"
)

// A document uses CP437 cells with CGA attributes, the same representation
// that Console emits to the terminal and paints into a Kitty scene.
type documentCell struct {
	char, attr byte
}

type documentLine []documentCell

func (line documentLine) appendText(text string, attr byte) documentLine {
	for i := range len(text) {
		if text[i] >= ' ' {
			line = append(line, documentCell{text[i], attr})
		} else if text[i] == '\t' {
			line = append(line, documentCell{' ', attr})
		}
	}
	return line
}

func parseDocument(lines []string) (title string, body []documentLine) {
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
		if topics, err := screen.ParseManual(strings.Join(lines, "\n")); err == nil {
			for i, topic := range topics {
				if i > 0 {
					body = append(body, nil, documentLine(nil).appendText(topic.Title, 15))
				}
				for _, block := range topic.Blocks {
					var line documentLine
					for _, span := range block.Spans {
						attr := byte(2)
						switch {
						case block.Heading:
							attr = 15
						case span.Code:
							attr = 10
						}
						line = line.appendText(span.Text, attr)
					}
					body = append(body, line)
				}
			}
			return topics[0].Title, body
		}
	}
	// Installed lordtxt.lrd files can still supply HINTS in LORD's older
	// format. Read its display colors without running inline game commands.
	const foregrounds = "^1234567890!@#$%"
	attr := byte(2)
	for _, text := range lines {
		var line documentLine
		for {
			before, after, found := strings.Cut(text, "`")
			line = line.appendText(before, attr)
			if !found || after == "" {
				break
			}
			text = after[1:]
			switch code := after[0]; code {
			case 'r', 'B':
				if text == "" {
					continue
				}
				value := text[0]
				text = text[1:]
				if code == 'r' && value >= '0' && value <= '7' {
					attr = attr&0x8f | (value-'0')<<4
				} else if code == 'B' {
					if color := strings.IndexByte(foregrounds, value); color >= 0 {
						attr = attr&0x70 | 0x80 | byte(color)
					}
				}
			case 'n', 'c', 'C':
				body = append(body, line)
				line = nil
			case 'l':
				line = line.appendText("  -=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-", attr)
			default:
				if color := strings.IndexByte(foregrounds, code); color >= 0 {
					attr = attr&0x70 | byte(color)
				}
			}
		}
		body = append(body, line)
	}
	return "Instructions", body
}

func wrapDocument(lines []documentLine, width int) []documentLine {
	var wrapped []documentLine
	for _, line := range lines {
		for len(line) > 0 && line[len(line)-1].char == ' ' {
			line = line[:len(line)-1]
		}
		for len(line) > width {
			split := width
			for split > 0 && line[split].char != ' ' {
				split--
			}
			// Break overlong words, including lines whose first space is
			// part of their indentation.
			if documentBlank(line[:split]) {
				split = width
			}
			wrapped = append(wrapped, line[:split])
			line = line[split:]
			for len(line) > 0 && line[0].char == ' ' {
				line = line[1:]
			}
		}
		wrapped = append(wrapped, line)
	}
	return wrapped
}

func documentBlank(line documentLine) bool {
	for _, cell := range line {
		if cell.char != ' ' {
			return false
		}
	}
	return true
}

func (g *Game) instructions() {
	if g.rip {
		g.lrdrip("W1")
	}
	start, ok := g.txtindex["HINTS"]
	if !ok {
		return
	}
	end := start
	for end < len(g.txt) && !strings.HasPrefix(g.txt[end], "@#") {
		end++
	}
	title, body := parseDocument(g.txt[start:end])
	if g.rip && g.kitty == nil {
		// A native RIP client owns its text window and Continue field.
		g.sln(title)
		for _, line := range wrapDocument(body, 72) {
			g.con.writeDocumentLine(line)
			g.endLine()
		}
		g.moreNomail()
		return
	}
	g.viewDocument(title, body)
}

func (c *Console) writeDocumentLine(line documentLine) {
	text := make([]byte, 0, len(line))
	for len(line) > 0 {
		attr := line[0].attr
		text = text[:0]
		for len(line) > 0 && line[0].attr == attr {
			text = append(text, line[0].char)
			line = line[1:]
		}
		c.Attr = int(attr)
		c.Print(string(text))
	}
}

// viewDocument takes over input while a static document is open. The viewport
// uses the current scene's text window or the live ANSI terminal dimensions.
func (g *Game) viewDocument(title string, body []documentLine) {
	c := g.con
	attr, mouse := c.Attr, c.sceneMouse
	c.sceneMouse = nil
	defer g.sess.WatchResize()()
	if c.scene == nil {
		c.Raw("\x1b[?1049h\x1b[?25l\x1b[?1000h\x1b[?1006h")
		defer func() {
			c.Raw("\x1b[?1006l\x1b[?1000l\x1b[?1049l\x1b[0m\x1b[?25h")
			c.sent = -1
			c.Flush()
		}()
	}
	defer func() {
		c.Attr, c.sceneMouse = attr, mouse
		if s := g.illustration; s != nil {
			s.Choices, s.Hover = nil, -1
		}
		if c.scene != nil {
			c.Clear()
		}
		g.curlinenum, g.curcolnum = 1, 1
	}()

	top, drawnTop, width, height := 0, -1, 0, 0
	var lines []documentLine
	for {
		profile := g.sess.TerminalProfile()
		cols, rows := profile.Cols, profile.Rows
		if c.scene != nil {
			size := c.scene.Window.Size()
			cols, rows = size.X, size.Y
		}
		cols, rows = max(1, cols), max(1, rows)
		if cols != width {
			lines = wrapDocument(body, max(1, cols-4))
		}
		capacity := max(1, rows-3)
		last := max(0, len(lines)-capacity)
		top = max(0, min(top, last))
		if cols != width || rows != height || top != drawnTop {
			g.drawDocument(title, lines, top, last, cols, rows, capacity)
			width, height, drawnTop = cols, rows, top
		}

		switch g.documentKey(top == last).Upper() {
		case door.KeyUp:
			top--
		case door.KeyDown:
			top++
		case door.KeyPgUp, door.KeyLeft, 'P':
			top -= capacity
		case door.KeyPgDn, door.KeyRight, 'N', ' ':
			top += capacity
		case door.KeyHome:
			top = 0
		case door.KeyEnd:
			top = last
		case door.KeyEsc, door.KeyEnter, 'Q':
			return
		}
	}
}

func (g *Game) documentKey(atEnd bool) door.Key {
	key := g.inputEvent()
	if x, y, hover := key.MouseHover(); hover && g.illustration != nil {
		s := g.illustration
		if i := s.ButtonAt(g.scenePoint(x, y), false); i != s.Hover {
			s.Hover = i
			g.con.sceneDirty = true
		}
	}
	x, y, wheel, click := key.Mouse()
	switch {
	case !click:
	case wheel < 0:
		return door.KeyUp
	case wheel > 0:
		return door.KeyDown
	case g.illustration != nil:
		s := g.illustration
		if i := s.ButtonAt(g.scenePoint(x, y), false); i >= 0 {
			return door.Key(s.Choices[i].Keys[0])
		}
	case g.kitty != nil:
		if len(g.kitty.ButtonsAt(g.scenePoint(x, y))) > 0 {
			if atEnd {
				return door.KeyEnter
			}
			return door.KeyPgDn
		}
	}
	return key
}

func (g *Game) drawDocument(title string, lines []documentLine, top, last, cols, rows, capacity int) {
	c := g.con
	c.Attr = 7
	c.Clear()
	inset := 0
	if cols >= 8 {
		inset = 2
	}
	printAt := func(row int, text string, attr int) {
		c.GotoXY(inset, row)
		c.Attr = attr
		c.Print(text[:min(len(text), cols-inset)])
	}
	end := min(len(lines), top+capacity)
	start := 0
	if rows >= 4 {
		printAt(0, title, 14)
		start = 1
	}
	for i, line := range lines[top:end] {
		c.GotoXY(inset, start+i)
		c.writeDocumentLine(line)
	}
	if rows >= 4 {
		if last > 0 {
			printAt(rows-2, fmt.Sprintf("Lines %d-%d of %d", top+1, end, len(lines)), 7)
		}
		hint := "Up/Down  PgUp/PgDn  Home/End  Enter/Esc: Back"
		if cols < len(hint)+inset {
			hint = "PgUp/PgDn  Esc: Back"
		}
		printAt(rows-1, hint, 14)
	}
	if s := g.illustration; s != nil {
		s.Choices = []rip.Action{command("\x1b", "Esc  Back")}
		if top > 0 {
			s.Choices = append(s.Choices, command("P", "Previous page"))
		}
		if top < last {
			s.Choices = append(s.Choices, command("N", "Next page"))
		}
		s.Hover = -1
	}
	c.Flush()
}
