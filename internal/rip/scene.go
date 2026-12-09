// Package rip paints the RIPscrip graphics used by LORD onto an indexed EGA
// framebuffer. A renderer belongs to one caller. Overlay scenes retain the
// previous pixels, palette, drawing attributes and image clipboard.
package rip

import (
	"encoding/binary"
	"image"
	"image/color"
	"strconv"
	"strings"
)

const (
	Width  = 640
	Height = 350
)

type Renderer struct {
	*image.Paletted
	Window                   TextWindow
	Actions                  []Action
	fields                   []mouseField
	readIcon                 func(string) ([]byte, error)
	icons                    map[string]*image.Paletted
	clip                     *image.Paletted
	pen, fill                byte
	thickness, size, pattern int
	custom                   [8]byte
	style                    string
}

func New(readIcon func(string) ([]byte, error)) *Renderer {
	r := &Renderer{readIcon: readIcon, icons: make(map[string]*image.Paletted)}
	r.reset()
	return r
}

func ega(n int) color.RGBA {
	channel := func(shift int) uint8 { return uint8(170*((n>>shift)&1) + 85*((n>>(shift+3))&1)) }
	return color.RGBA{channel(2), channel(1), channel(0), 255}
}

func (r *Renderer) reset() {
	pal := make(color.Palette, 16, 32)
	for i, n := range []int{0, 1, 2, 3, 4, 5, 20, 7, 56, 57, 58, 59, 60, 61, 62, 63} {
		pal[i] = ega(n)
	}
	pal = append(pal, textPalette...)
	r.Window = TextWindow{}
	r.setWindow("0000271610")
	r.Paletted = image.NewPaletted(image.Rect(0, 0, Width, Height), pal)
	r.pen, r.fill, r.thickness, r.size, r.pattern = 15, 0, 1, 1, 1
	r.style = ""
	r.clip = nil
	r.ClearActions()
}

func num(s string) int {
	n, err := strconv.ParseUint(s, 36, 32)
	if err != nil {
		return 0
	}
	return int(n)
}

type args string

func (a args) n(offset int) int {
	if offset+2 > len(a) {
		return 0
	}
	return num(string(a[offset : offset+2]))
}
func (a args) pt(offset int) image.Point { return image.Pt(a.n(offset), a.n(offset+2)) }
func (a args) rect() image.Rectangle {
	return image.Rectangle{Min: a.pt(0), Max: a.pt(4).Add(image.Pt(1, 1))}
}

// Draw decodes escaped separators and physical line continuations before
// dispatching commands. Terminal queries and host commands stay local.
func (r *Renderer) Draw(lines []string, mouseLabels ...map[string]string) {
	var labels map[string]string
	if len(mouseLabels) > 0 {
		labels = mouseLabels[0]
	}
	var cmd strings.Builder
	continued := false
	for _, line := range lines {
		if !continued {
			var ok bool
			line, ok = strings.CutPrefix(line, "!|")
			if !ok {
				continue
			}
		}
		continued = false
		for i := 0; i < len(line); i++ {
			switch line[i] {
			case '|':
				r.command(cmd.String(), labels)
				cmd.Reset()
			case '\\':
				if i+1 == len(line) {
					continued = true
				} else {
					i++
					cmd.WriteByte(line[i])
				}
			default:
				cmd.WriteByte(line[i])
			}
		}
		if !continued {
			r.command(cmd.String(), labels)
			cmd.Reset()
		}
	}
}

func (r *Renderer) command(cmd string, mouseLabels map[string]string) {
	if cmd == "" {
		return
	}
	a := args(cmd[1:])
	switch cmd[0] {
	case '*':
		r.reset()
	case 'w':
		r.setWindow(a)
	case 'Q':
		if len(a) >= 32 {
			for i := range 16 {
				r.Palette[i] = ega(a.n(2 * i))
			}
		}
	case 'a':
		if i := a.n(0); i < 16 {
			r.Palette[i] = ega(a.n(2))
		}
	case 'c':
		r.pen = byte(a.n(0) & 15)
	case 'S':
		r.pattern = a.n(0)
		r.fill = byte(a.n(2) & 15)
	case '=':
		r.thickness = max(1, min(3, a.n(6)))
	case 's':
		if len(a) >= 18 {
			for i := range r.custom {
				r.custom[i] = byte(a.n(2 * i))
			}
			r.pattern = 12
			r.fill = byte(a.n(16) & 15)
		}
	case 'B':
		b := a.rect().Intersect(r.Bounds())
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r.SetColorIndex(x, y, r.fillAt(x, y))
			}
		}
	case 'R':
		r.outline(a.rect(), r.pen)
	case 'L':
		r.line(a.pt(0), a.pt(4), r.pen)
	case 'X':
		p := a.pt(0)
		r.SetColorIndex(p.X, p.Y, r.pen)
	case 'F':
		r.flood(a.pt(0), byte(a.n(4)&15))
	case 'p':
		if n := a.n(0); n >= 3 && 2+4*n <= len(a) {
			pts := make([]image.Point, n)
			for i := range pts {
				pts[i] = a.pt(2 + 4*i)
			}
			r.polygon(pts)
		}
	case 'C', 'o', 'O', 'i':
		r.ellipse(cmd[0], a)
	case 'Z':
		r.bezier(a)
	case 'Y':
		r.size = max(1, min(5, a.n(4)))
		// BGI's small stroke font at size five is used for every line of
		// the inn menu. Use one bitmap cell for its compact lettering.
		if a.n(0) == 2 {
			r.size = 1
		}
	case '@':
		if len(a) >= 4 {
			p := a.pt(0)
			r.text(p, string(a[4:]), r.legible(r.pen, r.ColorIndexAt(p.X, p.Y)), r.size)
		}
	case '1':
		if len(cmd) < 2 {
			return
		}
		a = args(cmd[2:])
		switch cmd[1] {
		case 'M':
			if len(a) > 17 {
				host := string(a[17:])
				label := mouseLabels[strings.ToUpper(host)]
				if strings.EqualFold(host, "^M") {
					label = "Continue"
				}
				r.addField(a[2:10].rect(), label, host)
			}
		case 'K':
			r.ClearActions()
		case 'I':
			if len(a) > 9 {
				if ic := r.icon(string(a[9:])); ic != nil {
					r.paste(ic, a.pt(0))
					if a[6] == '1' {
						r.clip = ic
					}
				}
			}
		case 'C':
			r.capture(a.rect())
		case 'W':
			// RIP can name the current clipboard for reuse as a later icon.
			// Keep these snapshots private to this renderer.
			if len(a) > 1 && r.clip != nil && len(r.icons) < 32 {
				if name := iconName(string(a[1:])); name != "" {
					r.icons[name] = r.clip
				}
			}
		case 'P':
			r.paste(r.clip, a.pt(0))
		case 'B':
			r.style = string(a)
		case 'U':
			r.button(a)
		}
	}
}

func iconName(name string) string {
	name = strings.ToUpper(name)
	if !strings.Contains(name, ".") {
		name += ".ICN"
	}
	if !strings.HasSuffix(name, ".ICN") || len(name) > 12 || strings.ContainsAny(name, "/\\:") {
		return ""
	}
	return name
}

func (r *Renderer) icon(name string) *image.Paletted {
	name = iconName(name)
	if name == "" {
		return nil
	}
	if ic, ok := r.icons[name]; ok {
		return ic
	}
	b, err := r.readIcon(name)
	if err != nil {
		return nil
	}
	ic := decodeIcon(b, r.Palette)
	// The distribution has 28 icons. Limit retained data for custom scenes.
	if len(r.icons) < 32 {
		r.icons[name] = ic
	}
	return ic
}

// BGI stores inclusive maximum coordinates, followed by four MSB-first
// bitplanes (intensity, red, green, blue) per scanline. Some icons carry
// two trailing padding bytes.
func decodeIcon(b []byte, p color.Palette) *image.Paletted {
	if len(b) < 4 {
		return nil
	}
	w, h := int(binary.LittleEndian.Uint16(b))+1, int(binary.LittleEndian.Uint16(b[2:]))+1
	stride := (w + 7) / 8
	if w > Width || h > Height || len(b)-4 < h*4*stride {
		return nil
	}
	ic := image.NewPaletted(image.Rect(0, 0, w, h), p)
	for y := 0; y < h; y++ {
		for plane := 0; plane < 4; plane++ {
			row := b[4+(y*4+plane)*stride:]
			for x := 0; x < w; x++ {
				if row[x/8]&(0x80>>uint(x%8)) != 0 {
					ic.Pix[y*w+x] |= 8 >> plane
				}
			}
		}
	}
	return ic
}

func (r *Renderer) paste(ic *image.Paletted, p image.Point) {
	if ic == nil {
		return
	}
	b := ic.Bounds().Add(p).Intersect(r.Bounds())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		dst := r.PixOffset(b.Min.X, y)
		src := ic.PixOffset(b.Min.X-p.X, y-p.Y)
		copy(r.Pix[dst:dst+b.Dx()], ic.Pix[src:])
	}
}

func (r *Renderer) bar(b image.Rectangle, ink byte) {
	b = b.Intersect(r.Bounds())
	if b.Empty() {
		return
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		start := r.PixOffset(b.Min.X, y)
		row := r.Pix[start : start+b.Dx()]
		for i := range row {
			row[i] = ink
		}
	}
}

func (r *Renderer) capture(b image.Rectangle) {
	b = b.Intersect(r.Bounds())
	if b.Empty() {
		return
	}
	r.clip = image.NewPaletted(image.Rect(0, 0, b.Dx(), b.Dy()), r.Palette)
	for y := 0; y < b.Dy(); y++ {
		from := r.PixOffset(b.Min.X, b.Min.Y+y)
		copy(r.clip.Pix[y*r.clip.Stride:], r.Pix[from:from+b.Dx()])
	}
}
