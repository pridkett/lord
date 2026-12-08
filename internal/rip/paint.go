package rip

import (
	"image"
	"math"
	"sort"
	"strings"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

func (r *Renderer) line(p, q image.Point, ink byte) {
	dx, dy := abs(q.X-p.X), -abs(q.Y-p.Y)
	sx, sy := 1, 1
	if p.X > q.X {
		sx = -1
	}
	if p.Y > q.Y {
		sy = -1
	}
	err := dx + dy
	for {
		if r.thickness == 1 {
			r.SetColorIndex(p.X, p.Y, ink)
		} else {
			r.bar(image.Rect(p.X-1, p.Y-1, p.X+2, p.Y+2), ink)
		}
		if p == q {
			break
		}
		twice := 2 * err
		if twice >= dy {
			err += dy
			p.X += sx
		}
		if twice <= dx {
			err += dx
			p.Y += sy
		}
	}
}

func (r *Renderer) outline(b image.Rectangle, ink byte) {
	if b.Empty() {
		return
	}
	end := b.Max.Sub(image.Pt(1, 1))
	tr := image.Pt(end.X, b.Min.Y)
	bl := image.Pt(b.Min.X, end.Y)
	r.line(b.Min, tr, ink)
	r.line(tr, end, ink)
	r.line(end, bl, ink)
	r.line(bl, b.Min, ink)
}

// Outline first/last points explicitly: polygons in the source have no
// repeated closing vertex.
func (r *Renderer) polygon(pts []image.Point) {
	if len(pts) < 3 {
		return
	}
	var xs []int
	for y := 0; y < Height; y++ {
		xs = xs[:0]
		prev := pts[len(pts)-1]
		for _, p := range pts {
			if (p.Y <= y && y < prev.Y) || (prev.Y <= y && y < p.Y) {
				xs = append(xs, p.X+(y-p.Y)*(prev.X-p.X)/(prev.Y-p.Y))
			}
			prev = p
		}
		sort.Ints(xs)
		for i := 1; i < len(xs); i += 2 {
			for x := max(0, xs[i-1]); x <= min(Width-1, xs[i]); x++ {
				r.SetColorIndex(x, y, r.fillAt(x, y))
			}
		}
	}
	prev := pts[len(pts)-1]
	for _, p := range pts {
		r.line(prev, p, r.pen)
		prev = p
	}
}

func (r *Renderer) fillAt(x, y int) byte {
	var mask byte = 255
	switch r.pattern {
	case 0:
		mask = 0
	case 6:
		mask = [8]byte{0xf0, 0x78, 0x3c, 0x1e, 0x0f, 0x87, 0xc3, 0xe1}[y%8]
	case 9:
		mask = [8]byte{0xcc, 0x33, 0xcc, 0x33, 0xcc, 0x33, 0xcc, 0x33}[y%8]
	case 12:
		mask = r.custom[y%8]
	}
	if mask&(0x80>>uint(x%8)) == 0 {
		return 0
	}
	return r.fill
}

func (r *Renderer) flood(start image.Point, border byte) {
	if !start.In(r.Bounds()) || r.ColorIndexAt(start.X, start.Y) == border {
		return
	}
	visited := make([]bool, len(r.Pix))
	queue := []image.Point{start}
	visited[r.PixOffset(start.X, start.Y)] = true
	for len(queue) > 0 {
		p := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		r.SetColorIndex(p.X, p.Y, r.fillAt(p.X, p.Y))
		for _, d := range [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := p.Add(d)
			if q.In(r.Bounds()) {
				i := r.PixOffset(q.X, q.Y)
				if !visited[i] && r.Pix[i] != border {
					visited[i] = true
					queue = append(queue, q)
				}
			}
		}
	}
}

func (r *Renderer) ellipse(kind byte, a args) {
	cx, cy := a.n(0), a.n(2)
	rx, ry := a.n(4), a.n(6)
	start, end := 0, 360
	switch kind {
	case 'C':
		ry = rx * 35 / 48
	case 'O', 'i':
		start, end = rx%360, ry%361
		rx, ry = a.n(8), a.n(10)
		if end < start {
			end += 360
		}
	}
	pts := make([]image.Point, 0, end-start+2)
	for angle := start; angle <= end; angle++ {
		theta := float64(angle) * math.Pi / 180
		p := image.Pt(cx+int(math.Round(float64(rx)*math.Cos(theta))), cy-int(math.Round(float64(ry)*math.Sin(theta))))
		if len(pts) == 0 || pts[len(pts)-1] != p {
			pts = append(pts, p)
		}
	}
	if kind == 'i' {
		pts = append(pts, image.Pt(cx, cy))
	}
	if kind == 'i' || kind == 'o' {
		r.polygon(pts)
		return
	}
	for i := 1; i < len(pts); i++ {
		r.line(pts[i-1], pts[i], r.pen)
	}
}

func (r *Renderer) bezier(a args) {
	p := [4]image.Point{a.pt(0), a.pt(4), a.pt(8), a.pt(12)}
	prev := p[0]
	steps := max(1, min(256, a.n(16)))
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		u := 1 - t
		coord := func(a, b, c, d int) int {
			return int(math.Round(u*u*u*float64(a) + 3*u*u*t*float64(b) + 3*u*t*t*float64(c) + t*t*t*float64(d)))
		}
		q := image.Pt(coord(p[0].X, p[1].X, p[2].X, p[3].X), coord(p[0].Y, p[1].Y, p[2].Y, p[3].Y))
		r.line(prev, q, r.pen)
		prev = q
	}
}

// LORD uses horizontal BGI fonts. Scale a built-in bitmap face to the
// available pixels so menu labels work without external DOS font files.
func (r *Renderer) text(p image.Point, s string, ink byte, scale int) {
	for _, ch := range s {
		if p.X >= Width {
			break
		}
		rect, mask, origin, _, ok := basicfont.Face7x13.Glyph(fixed.P(0, 11), ch)
		if ok {
			for y := 0; y < 8*scale; y++ {
				for x := 0; x < 7*scale; x++ {
					mx, my := x/scale, y*13/(8*scale)
					pt := image.Pt(mx, my)
					if pt.In(rect) {
						q := origin.Add(pt.Sub(rect.Min))
						_, _, _, alpha := mask.At(q.X, q.Y).RGBA()
						if alpha > 0 {
							r.SetColorIndex(p.X+x, p.Y+y, ink)
						}
					}
				}
			}
		}
		p.X += 8 * scale
	}
}

func (r *Renderer) button(a args) {
	if len(a) < 12 || len(r.style) < 22 {
		return
	}
	style := args(r.style)
	flags := num(r.style[6:10])
	b := a.rect()
	if w, h := style.n(0), style.n(2); w > 0 && h > 0 {
		b.Max = b.Min.Add(image.Pt(w, h))
	}
	fields := strings.SplitN(string(a[12:]), "<>", 3)
	if len(fields) == 3 {
		r.addAction(fields[1], fields[2])
	}
	if flags&256 != 0 {
		r.bar(b, byte(style.n(20)&15))
	}
	if flags&1 != 0 {
		r.paste(r.clip, b.Min)
	}
	if flags&128 != 0 && fields[0] != "" {
		r.paste(r.icon(fields[0]), b.Min)
	}
	if flags&512 != 0 {
		for i := 0; i < min(6, style.n(10)); i++ {
			box := b.Inset(-1 - i)
			end := box.Max.Sub(image.Pt(1, 1))
			tr := image.Pt(end.X, box.Min.Y)
			bl := image.Pt(box.Min.X, end.Y)
			bright, dark := byte(style.n(16)&15), byte(style.n(18)&15)
			r.line(bl, box.Min, bright)
			r.line(box.Min, tr, bright)
			r.line(tr, end, dark)
			r.line(end, bl, dark)
		}
	}
	if flags&64 != 0 {
		defer r.capture(b)
	}
	if len(fields) < 2 || fields[1] == "" {
		return
	}
	label := fields[1]
	scale := min(r.size, max(1, b.Dx()/max(1, len(label)*8)))
	p := image.Pt((b.Min.X+b.Max.X-len(label)*8*scale)/2, (b.Min.Y+b.Max.Y-8*scale)/2)
	if flags&32 != 0 {
		r.text(p.Add(image.Pt(1, 1)), label, byte(style.n(14)&15), scale)
	}
	r.text(p, label, byte(style.n(12)&15), scale)
}
