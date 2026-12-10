package rip

import (
	_ "embed"
	"image"
	"image/color"
	"math"

	"github.com/pridkett/bbs-common/cp437"
)

// CP437 console glyphs from Linux v6.12, lib/fonts/font_8x8.c, GPL-2.0.
//
//go:embed cp437-8x8.bin
var glyphs []byte

// Independent from the programmable graphics palette. These are also used
// for the action selector, so a scene cannot recolor its selected row.
var textPalette = color.Palette{
	color.Black, color.RGBA{104, 146, 255, 255}, color.RGBA{78, 202, 111, 255}, color.RGBA{66, 196, 211, 255},
	color.RGBA{246, 114, 105, 255}, color.RGBA{206, 134, 222, 255}, color.RGBA{222, 171, 101, 255}, color.RGBA{209, 213, 219, 255},
	color.RGBA{148, 155, 166, 255}, color.RGBA{155, 186, 255, 255}, color.RGBA{155, 244, 162, 255}, color.RGBA{150, 242, 246, 255},
	color.RGBA{255, 171, 158, 255}, color.RGBA{250, 180, 248, 255}, color.RGBA{255, 225, 135, 255}, color.White,
}

func luminance(c color.Color) float64 {
	channel := func(n uint32) float64 {
		x := float64(n) / 65535
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	r, g, b, _ := c.RGBA()
	return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b)
}

func (r *Renderer) legible(ink, surface byte) byte {
	fg, bg := luminance(r.Palette[ink]), luminance(r.Palette[surface])
	if (max(fg, bg)+0.05)/(min(fg, bg)+0.05) >= 7 {
		return ink
	}
	if (bg+0.05)/0.05 >= 1.05/(bg+0.05) {
		return 16
	}
	return 31
}

// glyphText maps UTF-8 text onto the CP437 font: one byte per character,
// '?' for a character the font lacks.
func glyphText(s string) []byte {
	b := make([]byte, 0, len(s))
	for _, r := range s {
		ch, ok := cp437.Byte(r)
		if !ok {
			ch = '?'
		}
		b = append(b, ch)
	}
	return b
}

// clip cuts s to at most n characters.
func clip(s string, n int) string {
	for i := range s {
		if n <= 0 {
			return s[:i]
		}
		n--
	}
	return s
}

func (r *Renderer) glyph(p, size image.Point, ch, ink byte) {
	for y := 0; y < size.Y; y++ {
		bits := glyphs[int(ch)*8+y*8/size.Y]
		for x := 0; x < size.X; x++ {
			if bits&(0x80>>(x*8/size.X)) != 0 {
				r.SetColorIndex(p.X+x, p.Y+y, ink)
			}
		}
	}
}

// TextWindow stores RIP_TEXT_WINDOW in character cells. Cursor coordinates
// are local to the window. The drawing rectangle uses exclusive pixel bounds.
type TextWindow struct {
	Bounds image.Rectangle
	Cell   image.Point
	Cursor image.Point
	Wrap   bool
}

func (w TextWindow) Size() image.Point {
	if w.Bounds.Empty() {
		return image.Point{}
	}
	return image.Pt(w.Bounds.Dx()/w.Cell.X, w.Bounds.Dy()/w.Cell.Y)
}

func (r *Renderer) setWindow(a args) {
	if len(a) != 10 {
		return
	}
	cells := [...]image.Point{{8, 8}, {7, 8}, {8, 14}, {7, 14}, {16, 14}}
	font := int(a[9] - '0')
	if font >= len(cells) || (a[8] != '0' && a[8] != '1') {
		return
	}
	if a == "0000000000" {
		r.Window = TextWindow{}
		return
	}
	cell := cells[font]
	rect := a.rect().Intersect(image.Rect(0, 0, Width/cell.X, Height/cell.Y))
	if rect.Empty() {
		r.Window = TextWindow{}
		return
	}
	bounds := image.Rect(rect.Min.X*cell.X, rect.Min.Y*cell.Y, rect.Max.X*cell.X, rect.Max.Y*cell.Y)
	if r.Window.Bounds != bounds || r.Window.Cell != cell {
		r.Window = TextWindow{Bounds: bounds, Cell: cell}
	}
	r.Window.Wrap = a[8] == '1'
}

func (r *Renderer) MoveCursor(x, y int) {
	size := r.Window.Size()
	r.Window.Cursor = image.Pt(max(0, min(x, size.X-1)), max(0, min(y, size.Y-1)))
}

func (r *Renderer) ClearText(attr int, lineOnly bool) {
	w := &r.Window
	b := w.Bounds
	if lineOnly {
		b.Min = b.Min.Add(image.Pt(w.Cursor.X*w.Cell.X, w.Cursor.Y*w.Cell.Y))
		b.Max.Y = b.Min.Y + w.Cell.Y
	} else {
		w.Cursor = image.Point{}
	}
	r.bar(b, 16+byte(attr>>4&7))
}

func (r *Renderer) WriteText(s string, attr int) {
	w := &r.Window
	size := w.Size()
	if size.X == 0 {
		return
	}
	bg := 16 + byte((attr>>4)&7)
	fg := r.legible(16+byte(attr&15), bg)
	advance := func() {
		if w.Cursor.Y+1 < size.Y {
			w.Cursor.Y++
			return
		}
		if !w.Wrap {
			return
		}
		b := w.Bounds
		for y := b.Min.Y; y < b.Max.Y-w.Cell.Y; y++ {
			from, to := r.PixOffset(b.Min.X, y+w.Cell.Y), r.PixOffset(b.Min.X, y)
			copy(r.Pix[to:to+b.Dx()], r.Pix[from:from+b.Dx()])
		}
		b.Min.Y = b.Max.Y - w.Cell.Y
		r.bar(b, bg)
	}
	for _, ch := range glyphText(s) {
		switch ch {
		case '\r':
			w.Cursor.X = 0
		case '\n':
			advance()
		case '\b':
			w.Cursor.X = max(0, w.Cursor.X-1)
		case '\t':
			w.Cursor.X = min(size.X, (w.Cursor.X/8+1)*8)
		default:
			if ch < 32 {
				continue
			}
			if w.Cursor.X >= size.X {
				if !w.Wrap {
					continue
				}
				w.Cursor.X = 0
				advance()
			}
			p := w.Bounds.Min.Add(image.Pt(w.Cursor.X*w.Cell.X, w.Cursor.Y*w.Cell.Y))
			r.bar(image.Rectangle{Min: p, Max: p.Add(w.Cell)}, bg)
			r.glyph(p, w.Cell, ch, fg)
			w.Cursor.X++
		}
	}
}
