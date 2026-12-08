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

func (r *Renderer) actionPanel() image.Rectangle {
	h := min(ActionPage, len(r.Actions))*actionRowHeight + 40
	return image.Rect(90, (Height-h)/2, Width-90, (Height+h)/2)
}

func (r *Renderer) ActionAt(p image.Point, first int) (int, bool) {
	b := r.actionPanel().Inset(6)
	b.Min.Y += 16
	if !p.In(b) {
		return 0, false
	}
	i := (p.Y - b.Min.Y) / actionRowHeight
	return first + i, i < min(ActionPage, len(r.Actions)-first)
}

func (r *Renderer) Display(selected, first int, editing bool) *image.Paletted {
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
		hint = "Tab: actions   Type a shortcut to play"
	}
	if selected >= 0 && selected < len(r.Actions) {
		b := r.actionPanel()
		view.bar(b, 30)
		view.bar(b.Inset(2), 16)
		view.text(b.Min.Add(image.Pt(8, 7)), "Scene actions", 30, 1)
		for i, a := range r.Actions[first:min(first+ActionPage, len(r.Actions))] {
			y := b.Min.Y + 22 + i*actionRowHeight
			ink := byte(31)
			if first+i == selected {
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
