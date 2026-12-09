package game

import (
	"fmt"
	"strings"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/doorgames-common/screen"
	"github.com/pridkett/lord/internal/rip"
)

func parseInstructions(lines []string) screen.Document {
	return parseReading("Instructions", lines).Document
}

func parseReading(title string, lines []string) readingDocument {
	source := strings.TrimSpace(strings.Join(lines, "\n"))
	if strings.HasPrefix(source, "# ") {
		return markdownReading(title, source)
	}
	doc := readingDocument{Document: screen.Document{Title: title}}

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

var storyRoom = illustratedLocation{"inn", "THE REALM / STORY", "TALES BY THE|HEARTH"}

func (g *Game) instructions() { g.readDocuments("instructions") }
func (g *Game) story()        { g.readDocuments("story") }

func (g *Game) loadReading(id string) (readingDocument, bool) {
	var section, title string
	switch id {
	case "about":
		data, err := g.assetBytes("about.md")
		if err != nil {
			return readingDocument{}, false
		}
		return markdownReading("About LORD", string(data)), true
	case "story":
		section, title = "STORY", "Story"
	case "instructions":
		section, title = "HINTS", "Instructions"
	default:
		return readingDocument{}, false
	}
	start, ok := g.txtindex[section]
	if !ok {
		return readingDocument{}, false
	}
	end := start
	for end < len(g.txt) && !strings.HasPrefix(g.txt[end], "@#") {
		end++
	}
	return parseReading(title, g.txt[start:end]), true
}

type readingVisit struct {
	id    string
	doc   readingDocument
	pager *screen.DocumentPager
}

func (g *Game) readDocuments(start string) {
	if g.rip {
		g.lrdrip("W1")
	}
	defer g.showLocation(g.illustratedAt)
	var history []readingVisit
	open := func(id string) bool {
		doc, ok := g.loadReading(id)
		if ok {
			history = append(history, readingVisit{id, doc, screen.NewDocumentPager(doc.Document)})
		}
		return ok
	}
	open(start)
	for len(history) > 0 {
		visit := history[len(history)-1]
		if visit.id == "story" {
			g.showLocation(storyRoom)
		} else {
			g.showLocation(realmGate)
		}
		if g.rip && g.kitty == nil {
			// Native RIP clients own their text window and Continue field.
			g.sln(visit.doc.Title)
			for _, line := range visit.doc.Wrap(72) {
				g.con.writeDocumentLine(line)
				g.endLine()
			}
			g.moreNomail()
			return
		}
		target := g.readDocumentPage(visit.doc, visit.pager)
		if strings.HasPrefix(target, "lord:") {
			id := strings.TrimPrefix(target, "lord:")
			if id == visit.id {
				continue
			}
			if len(history) > 1 && history[len(history)-2].id == id {
				history = history[:len(history)-1]
				continue
			}
			if open(id) {
				continue
			}
			continue
		}
		if externalDocumentURL(target) != "" {
			link := readingDocument{Document: screen.Document{Title: "Open in your browser", Lines: []screen.DocumentLine{
				{{Text: target + " ", Attr: documentLinkLabelAttr}, {Text: "[1]", Attr: documentReferenceAttr}},
			}}, links: []string{target}}
			g.viewReading(link)
			continue
		}
		history = history[:len(history)-1]
	}
}

func (c *Console) writeDocumentLine(line screen.DocumentLine) {
	for _, span := range line {
		c.Attr = int(span.Attr)
		c.Print(span.Text)
	}
}

func (g *Game) viewDocument(doc screen.Document) {
	g.viewReading(readingDocument{Document: doc})
}

func (g *Game) viewReading(doc readingDocument) {
	g.readDocumentPage(doc, screen.NewDocumentPager(doc.Document))
}

// readDocumentPage hands off navigation to the shared pager. Link references
// use clickable text cells in both renderers and numbered keyboard shortcuts.
func (g *Game) readDocumentPage(doc readingDocument, pager *screen.DocumentPager) string {
	nativeLinks := false
	for _, target := range doc.links {
		nativeLinks = nativeLinks || externalDocumentURL(target) != ""
	}
	defer g.openViewport(nativeLinks)()

	drawnTop, width, height := -1, 0, 0
	for {
		cols, rows := g.viewportSize()
		bodyWidth := min(76, cols-4)
		page := pager.Page(bodyWidth, rows-3)
		if cols != width || rows != height || page.FirstLine != drawnTop {
			g.drawDocument(doc, page, cols, rows)
			width, height, drawnTop = cols, rows, page.FirstLine
		}

		key := g.documentKey(!page.HasNext())
		var target string
		if key >= '1' && key <= '9' && int(key-'1') < len(doc.links) {
			target = doc.links[key-'1']
		}
		if x, y, wheel, click := key.Mouse(); click && wheel == 0 {
			col, row := g.viewportCell(x, y)
			inset, start := documentInset(cols, rows)
			col, row = col-inset, row-start
			if col >= 0 && row >= 0 && row < len(page.Lines) {
				target = doc.linkAt(page.Lines[row], col)
			}
			// Clicking a web link is handled by the terminal's OSC 8 support.
			if externalDocumentURL(target) != "" {
				continue
			}
		}
		if anchor, ok := strings.CutPrefix(target, "#"); ok {
			if line, exists := doc.headings[anchor]; exists {
				prefix := screen.Document{Lines: doc.Lines[:line]}
				pager.Navigate(door.KeyHome)
				for range prefix.Wrap(bodyWidth) {
					pager.Navigate(door.KeyDown)
				}
			}
		} else if target != "" {
			return target
		}
		if pager.Navigate(key) {
			return ""
		}
	}
}

func documentInset(cols, rows int) (x, y int) {
	if cols >= 8 {
		x = 2
	}
	if rows >= 4 {
		y = 1
	}
	return x, y
}

func (g *Game) documentKey(atEnd bool) door.Key {
	key := g.inputEvent()
	if x, y, hover := key.MouseHover(); hover && g.con.scene != nil && g.illustration != nil {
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
	case g.con.scene != nil && g.illustration != nil:
		s := g.illustration
		if i := s.ButtonAt(g.scenePoint(x, y), false); i >= 0 {
			return door.Key(s.Choices[i].Keys[0])
		}
	case g.con.scene != nil && g.kitty != nil:
		if len(g.kitty.ButtonsAt(g.scenePoint(x, y))) > 0 {
			if atEnd {
				return door.KeyEnter
			}
			return door.KeyPgDn
		}
	}
	return key
}

func (g *Game) drawDocument(doc readingDocument, page screen.DocumentPage, cols, rows int) {
	c := g.con
	c.Attr = 7
	c.Clear()
	inset, start := documentInset(cols, rows)
	printAt := func(row int, text string, attr int) {
		c.viewportText(inset, row, cols-inset, attr, text)
	}
	if start == 1 {
		printAt(0, page.Title, 14)
	}
	for i, line := range page.Lines {
		c.GotoXY(inset, start+i)
		for j, span := range line {
			c.Attr = int(span.Attr)
			if target := doc.spanLink(line, j); target != "" {
				c.Attr = documentReferenceAttr
				if u := externalDocumentURL(target); u != "" && c.scene == nil {
					c.documentHyperlink(span.Text, u)
					continue
				}
			}
			c.Print(span.Text)
		}
	}
	if rows >= 4 {
		if page.FirstLine > 0 || page.HasNext() {
			printAt(rows-2, fmt.Sprintf("Lines %d-%d of %d", page.FirstLine+1, page.FirstLine+len(page.Lines), page.TotalLines), 7)
		}
		hint := "Up/Down  PgUp/PgDn  Home/End  Enter/Esc: Back"
		if len(doc.links) > 0 {
			hint = "Arrows/PgUp/PgDn: Scroll   1-9: Links   Esc: Back"
		}
		if cols < len(hint)+inset {
			hint = "PgUp/PgDn  Esc: Back"
		}
		printAt(rows-1, hint, 14)
	}
	if s := g.illustration; c.scene != nil && s != nil {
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
