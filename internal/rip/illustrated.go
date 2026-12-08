package rip

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
)

//go:embed illustrations/*.png
var illustrations embed.FS

// IllustratedHeight includes a location plate, a full-width writing surface
// and a command rail. Text and input still use LORD's original CP437 cells.
const IllustratedHeight = 450

const (
	vellum byte = 32 + iota
	rule
	scarlet
	verdigris
	deepGreen
	shadow
	dimGold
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
}

var writingBounds = image.Rect(0, 174, Width, 414)

type Illustration struct {
	Text *Renderer

	name, section, title string
	plate                *image.Paletted
	Choices              []Action
	Hover                int
}

func NewIllustration() *Illustration {
	r := New(nil)
	r.Palette[16] = color.RGBA{11, 24, 22, 255}
	r.Palette[18] = manuscript[verdigris-vellum]
	r.Palette[20] = color.RGBA{255, 135, 137, 255}
	r.Window = TextWindow{Bounds: writingBounds, Cell: image.Pt(8, 10), Wrap: true}
	r.Paletted = image.NewPaletted(image.Rect(0, 0, Width, IllustratedHeight), r.Palette)
	return &Illustration{Text: r, Hover: -1}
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

func actionLabel(a Action) string {
	if len(a.Keys) == 1 && a.Keys[0] > ' ' {
		return strings.ToUpper(a.Keys) + "  " + a.Label
	}
	return a.Label
}

func (s *Illustration) Display(menu *ActionMenu, editing bool, status, inventory string, hp int) *image.Paletted {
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
		for j := range len(line) {
			view.glyph(image.Pt(23+16*j, 49+21*i), image.Pt(16, 17), line[j], vellum)
		}
	}
	view.text(image.Pt(23, 104), status[:min(len(status), 33)], vellum, 1)
	view.text(image.Pt(23, 119), inventory[:min(len(inventory), 33)], dimGold, 1)
	if hp >= 0 {
		view.bar(image.Rect(23, 137, 281, 143), scarlet)
		view.bar(image.Rect(23, 137, 23+258*hp/100, 143), verdigris)
	}
	view.bar(image.Rect(0, 170, Width, 172), rule)
	view.bar(image.Rect(0, 414, Width, 415), rule)
	if editing {
		w := s.Text.Window
		x := min(w.Cursor.X, w.Size().X-1) * w.Cell.X
		y := w.Bounds.Min.Y + (w.Cursor.Y+1)*w.Cell.Y - 1
		view.bar(image.Rect(x, y, x+w.Cell.X, y+1), rule)
		s.drawButton(&view, 0, "Enter  Submit")
	} else if len(s.Choices) == 0 {
		view.text(image.Pt(15, 428), "Keyboard input", dimGold, 1)
	}
	for i := range s.visibleButtons() {
		label := actionLabel(s.Choices[i])
		if s.MoreButton(i) {
			label = "Tab  All actions"
		}
		s.drawButton(&view, i, label)
	}
	if menu != nil {
		drawIllustratedMenu(&view, menu)
	}
	return view.Paletted
}

func (s *Illustration) drawButton(view *Renderer, i int, label string) {
	b := s.button(i)
	surface, ink := deepGreen, vellum
	if i == 0 {
		surface = scarlet
	}
	if i == s.Hover {
		surface, ink = rule, shadow
	}
	view.bar(b, rule)
	view.bar(b.Inset(1), surface)
	const textWidth = 135
	cellWidth := max(5, min(8, textWidth/max(1, len(label))))
	for j := range min(len(label), textWidth/cellWidth) {
		view.glyph(b.Min.Add(image.Pt(8+cellWidth*j, 8)), image.Pt(cellWidth, 8), label[j], ink)
	}
}

func drawIllustratedMenu(view *Renderer, m *ActionMenu) {
	b := m.panel()
	view.bar(b, rule)
	view.bar(b.Inset(2), shadow)
	view.text(b.Min.Add(image.Pt(10, 7)), "CHOOSE AN ACTION", verdigris, 1)
	for i, a := range m.Choices[m.First:min(m.First+ActionPage, len(m.Choices))] {
		y := b.Min.Y + 22 + i*actionRowHeight
		ink := vellum
		if m.First+i == m.Selected {
			view.bar(image.Rect(b.Min.X+5, y, b.Max.X-5, y+actionRowHeight), scarlet)
		}
		label := actionLabel(a)
		view.text(image.Pt(b.Min.X+10, y+4), label[:min(len(label), (b.Dx()-20)/8)], ink, 1)
	}
	view.text(image.Pt(b.Min.X+10, b.Max.Y-12), "Arrows  Move    Enter  Select    Esc  Back", dimGold, 1)
}
