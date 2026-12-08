package rip

import (
	"image"
	"strings"
)

// The footer belongs to the displayed copy. Scene overlays and captured RIP
// icons continue to use the original 640x350 graphics surface.
const DisplayHeight = Height + 14
const ActionPage = 12
const actionRowHeight = 16

type ActionMenu struct {
	Choices         []Action
	Selected, First int
}

func (m *ActionMenu) panel() image.Rectangle {
	h := min(ActionPage, len(m.Choices))*actionRowHeight + 40
	return image.Rect(90, (Height-h)/2, Width-90, (Height+h)/2)
}

func (m *ActionMenu) ActionAt(p image.Point) (int, bool) {
	b := m.panel().Inset(6)
	b.Min.Y += 16
	if !p.In(b) {
		return 0, false
	}
	i := (p.Y - b.Min.Y) / actionRowHeight
	return m.First + i, i < min(ActionPage, len(m.Choices)-m.First)
}

func (r *Renderer) Display(m *ActionMenu, editing bool) *image.Paletted {
	view := Renderer{Paletted: image.NewPaletted(image.Rect(0, 0, Width, DisplayHeight), r.Palette)}
	copy(view.Pix, r.Pix)
	if editing && !r.Window.Bounds.Empty() {
		w := r.Window
		x := w.Bounds.Min.X + min(w.Cursor.X, w.Size().X-1)*w.Cell.X
		y := w.Bounds.Min.Y + (w.Cursor.Y+1)*w.Cell.Y - 1
		view.bar(image.Rect(x, y, x+w.Cell.X, y+1), r.legible(31, r.ColorIndexAt(x, y)))
	}
	hint := "Press a key to continue"
	if len(r.Actions) > 0 {
		hint = "Click a button   Tab: actions   Or type a shortcut"
	}
	if m != nil {
		b := m.panel()
		view.bar(b, 30)
		view.bar(b.Inset(2), 16)
		view.text(b.Min.Add(image.Pt(8, 7)), "Scene actions", 30, 1)
		for i, a := range m.Choices[m.First:min(m.First+ActionPage, len(m.Choices))] {
			y := b.Min.Y + 22 + i*actionRowHeight
			ink := byte(31)
			if m.First+i == m.Selected {
				view.bar(image.Rect(b.Min.X+5, y, b.Max.X-5, y+actionRowHeight), 30)
				ink = 16
			}
			label := a.Label
			if len(a.Keys) > 0 && a.Keys[0] > ' ' {
				label = "[" + strings.ToUpper(a.Keys[:1]) + "] " + label
			}
			maxChars := (b.Dx() - 20) / 8
			view.text(image.Pt(b.Min.X+10, y+4), label[:min(len(label), maxChars)], ink, 1)
		}
		hint = "Arrows: move   Enter/Click: select   Esc: back"
	}
	view.bar(image.Rect(0, Height, Width, DisplayHeight), 16)
	view.text(image.Pt(5, Height+3), hint, 31, 1)
	return view.Paletted
}
