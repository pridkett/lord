package game

import (
	"fmt"
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/screen"
	"github.com/pridkett/lord/internal/rip"
)

func parseInstructions(lines []string) screen.Document {
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
		style := screen.DocumentStyle{Body: 2, Heading: 15, Code: 10}
		if doc, err := screen.MarkdownDocument(strings.Join(lines, "\n"), style); err == nil {
			return doc
		}
	}
	doc := screen.Document{Title: "Instructions"}

	// Installed lordtxt.lrd files can still supply HINTS in LORD's older
	// format. Read its display colors without running inline game commands.
	const foregrounds = "^1234567890!@#$%"
	attr := byte(2)
	for _, text := range lines {
		var line screen.DocumentLine
		for {
			before, after, found := strings.Cut(text, "`")
			if before != "" {
				line = append(line, screen.DocumentSpan{Text: before, Attr: attr})
			}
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
				doc.Lines = append(doc.Lines, line)
				line = nil
			case 'l':
				line = append(line, screen.DocumentSpan{Text: "  -=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-", Attr: attr})
			default:
				if color := strings.IndexByte(foregrounds, code); color >= 0 {
					attr = attr&0x70 | byte(color)
				}
			}
		}
		doc.Lines = append(doc.Lines, line)
	}
	return doc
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
	doc := parseInstructions(g.txt[start:end])
	if g.rip && g.kitty == nil {
		// A native RIP client owns its text window and Continue field.
		g.sln(doc.Title)
		for _, line := range doc.Wrap(72) {
			g.con.writeDocumentLine(line)
			g.endLine()
		}
		g.moreNomail()
		return
	}
	g.viewDocument(doc)
}

func (c *Console) writeDocumentLine(line screen.DocumentLine) {
	for _, span := range line {
		c.Attr = int(span.Attr)
		c.Print(span.Text)
	}
}

// viewDocument takes over input while a static document is open. The viewport
// uses the current scene's text window or the live ANSI terminal dimensions.
func (g *Game) viewDocument(doc screen.Document) {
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

	pager := screen.NewDocumentPager(doc)
	drawnTop, width, height := -1, 0, 0
	for {
		profile := g.sess.TerminalProfile()
		cols, rows := profile.Cols, profile.Rows
		if c.scene != nil {
			size := c.scene.Window.Size()
			cols, rows = size.X, size.Y
		}
		cols, rows = max(1, cols), max(1, rows)
		page := pager.Page(cols-4, rows-3)
		if cols != width || rows != height || page.FirstLine != drawnTop {
			g.drawDocument(page, cols, rows)
			width, height, drawnTop = cols, rows, page.FirstLine
		}

		if pager.Navigate(g.documentKey(!page.HasNext())) {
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
	if !click || wheel != 0 {
		return key
	}
	switch {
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

func (g *Game) drawDocument(page screen.DocumentPage, cols, rows int) {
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
	start := 0
	if rows >= 4 {
		printAt(0, page.Title, 14)
		start = 1
	}
	for i, line := range page.Lines {
		c.GotoXY(inset, start+i)
		c.writeDocumentLine(line)
	}
	if rows >= 4 {
		if page.FirstLine > 0 || page.HasNext() {
			printAt(rows-2, fmt.Sprintf("Lines %d-%d of %d", page.FirstLine+1, page.FirstLine+len(page.Lines), page.TotalLines), 7)
		}
		hint := "Up/Down  PgUp/PgDn  Home/End  Enter/Esc: Back"
		if cols < len(hint)+inset {
			hint = "PgUp/PgDn  Esc: Back"
		}
		printAt(rows-1, hint, 14)
	}
	if s := g.illustration; s != nil {
		s.Choices = []rip.Action{command("\x1b", "Esc  Back")}
		if page.FirstLine > 0 {
			s.Choices = append(s.Choices, command("P", "Previous page"))
		}
		if page.HasNext() {
			s.Choices = append(s.Choices, command("N", "Next page"))
		}
		s.Hover = -1
	}
	c.Flush()
}
