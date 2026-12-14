package game

import (
	"bytes"
	"image"
	"image/png"
	"strings"

	"github.com/pridkett/bbs-common/kitty"
	"github.com/pridkett/lord/internal/rip"
)

// Keep the bank private to LORD's display. A text viewport or door exit must
// free our images, never the BBS's images or those of another widget.
type sceneCache struct {
	bank  kitty.Bank
	shown []kitty.Placement
	epoch uint64
}

func (c *sceneCache) reset() string {
	c.shown = nil
	return c.bank.Reset()
}

// sceneTiles partitions the finished raster, including overlays. Split only
// where source pixels and terminal cells align exactly, so every tile has the
// same scale as the original picture. RIP is a single immutable image.
func sceneTiles(size image.Point, cols, rows int) []image.Rectangle {
	whole := image.Rect(0, 0, cols, rows)
	if size != image.Pt(rip.Width, rip.IllustratedHeight) {
		return []image.Rectangle{whole}
	}
	// At 80x25 the artwork begins at x=313. Cut at x=304 and y=180
	// so the clock and menu can change without retransmitting the art.
	x, y := cols*19/40, rows*2/5
	if cols%40 != 0 {
		x = cols / 2
	}
	if rows%5 != 0 {
		y = rows / 2
	}
	if x == 0 || y == 0 || x*size.X%cols != 0 || y*size.Y%rows != 0 {
		return []image.Rectangle{whole}
	}
	return []image.Rectangle{
		image.Rect(0, 0, x, y),
		image.Rect(x, 0, cols, y),
		image.Rect(0, y, cols, rows),
	}
}

func (c *sceneCache) present(frame *image.Paletted, cols, rows int) (string, error) {
	// Keep several recent scenes, including earlier versions of the HUD.
	c.bank.Limit = 8 << 20
	size := frame.Bounds().Size()
	tiles := sceneTiles(size, cols, rows)
	var out strings.Builder
	if len(c.shown) != len(tiles) {
		for _, old := range c.shown {
			out.WriteString(c.bank.Remove(old))
		}
		c.shown = make([]kitty.Placement, len(tiles))
	}
	for i, tile := range tiles {
		src := image.Rect(tile.Min.X*size.X/cols, tile.Min.Y*size.Y/rows,
			tile.Max.X*size.X/cols, tile.Max.Y*size.Y/rows)
		var data bytes.Buffer
		if err := png.Encode(&data, frame.SubImage(src)); err != nil {
			return "", err
		}
		id, upload := c.bank.Ensure(data.Bytes())
		out.WriteString(upload)
		next := kitty.Placement{ImageID: id, PlacementID: uint32(i + 1),
			Col: tile.Min.X + 1, Row: tile.Min.Y + 1, Cols: tile.Dx(), Rows: tile.Dy()}
		if c.shown[i] == next {
			continue
		}
		if c.shown[i].ImageID != 0 {
			out.WriteString(c.bank.Remove(c.shown[i]))
		}
		out.WriteString(c.bank.Place(next))
		c.shown[i] = next
	}
	return out.String(), nil
}
