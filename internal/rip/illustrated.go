package rip

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"unicode/utf8"
)

//go:embed illustrations/*.png illustrations/bestiary/*.png illustrations/forest/*.png
var illustrations embed.FS

// IllustratedHeight includes a location plate, a full-width writing surface
// and a command rail. Text is drawn with LORD's original CP437 font.
const IllustratedHeight = 450

const (
	vellum byte = 32 + iota
	rule
	scarlet
	verdigris
	deepGreen
	shadow
	dimGold
	sky
	rose
	firstArtColor
)

var manuscript = color.Palette{
	color.RGBA{248, 230, 186, 255}, // lettering
	color.RGBA{225, 172, 78, 255},  // gilded rules
	color.RGBA{145, 31, 49, 255},   // primary action
	color.RGBA{138, 224, 162, 255}, // active controls
	color.RGBA{25, 75, 59, 255},    // control surface
	color.RGBA{14, 32, 29, 255},    // page
	color.RGBA{180, 145, 91, 255},  // quiet labels
	color.RGBA{168, 206, 250, 255}, // blue shortcut
	color.RGBA{243, 164, 188, 255}, // rose shortcut
}

var writingBounds = image.Rect(0, 174, Width, 414)

type Illustration struct {
	Text *Renderer

	name, section, title string
	plate                *image.Paletted
	Choices              []Action
	ChoiceFocus          int // -1 when the rail has no keyboard selection
	Hover                int
	MenuHint             string
}

func NewIllustration() *Illustration {
	r := New(nil)
	r.Palette[16] = color.RGBA{11, 24, 22, 255}
	r.Palette[18] = manuscript[verdigris-vellum]
	r.Palette[20] = color.RGBA{255, 135, 137, 255}
	r.Palette[28] = color.RGBA{255, 121, 106, 255} // warnings: the deepest red that stays legible on the page
	r.Window = TextWindow{Bounds: writingBounds, Cell: image.Pt(8, 10), Wrap: true}
	r.Paletted = image.NewPaletted(image.Rect(0, 0, Width, IllustratedHeight), r.Palette)
	return &Illustration{Text: r, ChoiceFocus: -1, Hover: -1}
}

// SetLocation keeps the writing surface intact while the location plate changes.
func (s *Illustration) SetLocation(name, section, title string) error {
	if s.name != name {
		f, err := illustrations.Open("illustrations/" + name + ".png")
		if err != nil {
			return err
		}
		defer f.Close()
		img, err := png.Decode(f)
		if err != nil {
			return err
		}
		plate, ok := img.(*image.Paletted)
		if !ok || plate.Bounds().Size() != image.Pt(316, 158) || len(plate.Palette)+int(firstArtColor) > 256 {
			return fmt.Errorf("invalid illustration dimensions or palette: %s", name)
		}
		s.plate = plate
		s.name = name
	}
	s.section, s.title = section, title
	return nil
}

// The same rectangles render commands and resolve pointer hits.
func (s *Illustration) button(i int) image.Rectangle {
	x := 10 + i*156
	return image.Rect(x, 419, x+151, 442)
}

func (s *Illustration) visibleButtons() int { return min(len(s.Choices), 4) }

// ButtonAt returns a command index. The fourth button opens the full menu
// when a scene offers more commands than fit on the rail.
func (s *Illustration) ButtonAt(p image.Point, editing bool) int {
	n := s.visibleButtons()
	if editing {
		n = 1
	}
	for i := range n {
		if p.In(s.button(i)) {
			return i
		}
	}
	return -1
}

func (s *Illustration) MoreButton(i int) bool { return i == 3 && len(s.Choices) > 4 }

// IllustrationHUD contains the two columns beneath the location title.
type IllustrationHUD struct {
	Rows   [4][2]string
	Health int // 0–100, or -1 to hide the bar
}

func shortcutLabel(keys string) string {
	switch keys {
	case "\r":
		return "Enter"
	case "\t":
		return "Tab"
	case " ":
		return "Space"
	}
	if len(keys) == 1 && keys[0] > ' ' {
		return strings.ToUpper(keys)
	}
	return ""
}

func (s *Illustration) Display(menu *ActionMenu, editing bool, hud IllustrationHUD) *image.Paletted {
	palette := append(color.Palette(nil), s.Text.Palette...)
	palette = append(palette, manuscript...)
	if s.plate != nil {
		palette = append(palette, s.plate.Palette...)
	}
	view := Renderer{Paletted: image.NewPaletted(s.Text.Bounds(), palette)}
	view.bar(view.Bounds(), shadow)
	for y := writingBounds.Min.Y; y < writingBounds.Max.Y; y++ {
		start := view.PixOffset(0, y)
		copy(view.Pix[start:start+Width], s.Text.Pix[start:start+Width])
	}
	view.bar(image.Rect(0, 0, Width, 4), scarlet)
	view.bar(image.Rect(8, 11, 630, 167), rule)
	view.bar(image.Rect(9, 12, 629, 166), shadow)
	if s.plate != nil {
		for y := range 154 {
			for x := range 316 {
				view.SetColorIndex(313+x, 12+y, firstArtColor+s.plate.ColorIndexAt(x, y+2))
			}
		}
	}
	view.text(image.Pt(23, 24), s.section, verdigris, 1)
	view.bar(image.Rect(23, 39, 282, 40), rule)
	title := strings.Split(s.title, "|")
	for i, line := range title {
		for j, ch := range glyphText(line) {
			view.glyph(image.Pt(23+16*j, 49+21*i), image.Pt(16, 17), ch, vellum)
		}
	}
	for i, pair := range hud.Rows {
		y := 92 + 13*i
		view.text(image.Pt(23, y), clip(pair[0], 19), vellum, 1)
		view.text(image.Pt(183, y), clip(pair[1], 15), vellum, 1)
	}
	if hud.Health >= 0 {
		view.bar(image.Rect(23, 149, 281, 155), scarlet)
		view.bar(image.Rect(23, 149, 23+258*hud.Health/100, 155), verdigris)
	}
	view.bar(image.Rect(0, 170, Width, 172), rule)
	view.bar(image.Rect(0, 414, Width, 415), rule)
	if editing {
		w := s.Text.Window
		x := min(w.Cursor.X, w.Size().X-1) * w.Cell.X
		y := w.Bounds.Min.Y + (w.Cursor.Y+1)*w.Cell.Y - 1
		view.bar(image.Rect(x, y, x+w.Cell.X, y+1), rule)
		s.drawButton(&view, 0, Action{Label: "Submit", Keys: "\r"})
	} else if s.MenuHint != "" {
		view.text(image.Pt(15, 427), s.MenuHint, vellum, 1)
	} else if len(s.Choices) == 0 {
		view.text(image.Pt(15, 427), "Keyboard input", dimGold, 1)
	} else {
		for i := range s.visibleButtons() {
			action := s.Choices[i]
			if s.MoreButton(i) {
				action = Action{Label: "All actions", Keys: "\t"}
			}
			s.drawButton(&view, i, action)
		}
		if s.ChoiceFocus >= 0 {
			view.text(image.Pt(328, 421), "Arrows / Tab  Move", vellum, 1)
			view.text(image.Pt(328, 433), "Enter  Select    Esc  No", vellum, 1)
		}
	}
	if menu != nil {
		drawIllustratedMenu(&view, menu)
	}
	return view.Paletted
}

var shortcutColors = [...]byte{rule, sky, verdigris, rose}

func drawShortcut(view *Renderer, pos image.Point, keys string, index int) int {
	key := shortcutLabel(keys)
	if key == "" {
		return pos.X
	}
	width := len(key)*8 + 6
	view.bar(image.Rectangle{Min: pos, Max: pos.Add(image.Pt(width, 12))}, shortcutColors[index%len(shortcutColors)])
	view.text(pos.Add(image.Pt(3, 2)), key, shadow, 1)
	return pos.X + width + 6
}

func (s *Illustration) drawButton(view *Renderer, i int, action Action) {
	b := s.button(i)
	surface, ink := deepGreen, vellum
	if i == s.ChoiceFocus || (s.ChoiceFocus < 0 && i == 0) {
		surface = scarlet
	}
	if i == s.Hover {
		surface, ink = rule, shadow
	}
	view.bar(b, rule)
	view.bar(b.Inset(1), surface)
	x := drawShortcut(view, b.Min.Add(image.Pt(6, 5)), action.Keys, i)
	label := action.Label
	columns := (b.Max.X - 6 - x) / 8
	if utf8.RuneCountInString(label) <= columns {
		view.text(image.Pt(x, b.Min.Y+7), label, ink, 1)
		return
	}
	head := clip(label, columns+1)
	split := strings.LastIndexByte(head, ' ')
	if split <= 0 {
		split = len(clip(label, columns))
	}
	view.text(image.Pt(x, b.Min.Y+3), label[:split], ink, 1)
	rest := strings.TrimSpace(label[split:])
	view.text(image.Pt(x, b.Min.Y+12), clip(rest, columns), ink, 1)
}

func drawIllustratedMenu(view *Renderer, m *ActionMenu) {
	b := m.panel()
	view.bar(b, rule)
	view.bar(b.Inset(2), shadow)
	view.text(b.Min.Add(image.Pt(10, 7)), "CHOOSE AN ACTION", verdigris, 1)
	for i, a := range m.Choices[m.First:min(m.First+ActionPage, len(m.Choices))] {
		y := b.Min.Y + 22 + i*actionRowHeight
		if m.First+i == m.Selected {
			view.bar(image.Rect(b.Min.X+5, y, b.Max.X-5, y+actionRowHeight), scarlet)
		}
		x := drawShortcut(view, image.Pt(b.Min.X+10, y+2), a.Keys, m.First+i)
		view.text(image.Pt(x, y+4), clip(a.Label, (b.Max.X-x-10)/8), vellum, 1)
	}
	view.text(image.Pt(b.Min.X+10, b.Max.Y-12), "Arrows  Move    Enter  Select    Esc  Back", dimGold, 1)
}

// LedgerArtwork selects the same location plates used during play.
func LedgerArtwork(group string) []byte {
	scene := "ledger"
	switch group {
	case "Warrior", "Skills":
		scene = "training"
	case "Equipment":
		scene = "forge"
	case "Relationships":
		scene = "violet-amused"
	case "Story":
		scene = "olivia"
	case "Daily":
		scene = "forest"
	}
	p, _ := illustrations.ReadFile("illustrations/" + scene + ".png")
	return p
}

// DragonPlate returns the bestiary frontispiece for the Royal Ledger.
func DragonPlate() []byte {
	data, _ := illustrations.ReadFile("illustrations/dragon.png")
	return data
}
