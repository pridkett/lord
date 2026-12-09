package game

import (
	"fmt"
	"image"

	"github.com/pridkett/doorgames-common/screen"
)

// The regions follow the labels in the bundled RDI and RDIF sections.
// Daily News / View your Stats and Get a room / Return to Town share rows.
var innArtHotspots = []screen.Hotspot{
	{Key: 'C', Bounds: image.Rect(46, 7, 74, 8)},
	{Key: 'F', Bounds: image.Rect(46, 8, 76, 9)},
	{Key: 'T', Bounds: image.Rect(46, 9, 71, 10)},
	{Key: 'H', Bounds: image.Rect(46, 10, 73, 11)},
	{Key: 'M', Bounds: image.Rect(46, 11, 66, 12)},
	{Key: 'D', Bounds: image.Rect(46, 12, 58, 13)},
	{Key: 'V', Bounds: image.Rect(59, 12, 76, 13)},
	{Key: 'G', Bounds: image.Rect(46, 13, 58, 14)},
	{Key: 'R', Bounds: image.Rect(59, 13, 75, 14)},
}

var innTextHotspots = []screen.Hotspot{
	{Key: 'C', Bounds: image.Rect(3, 9, 34, 10)},
	{Key: 'D', Bounds: image.Rect(3, 10, 15, 11)},
	{Key: 'T', Bounds: image.Rect(3, 11, 26, 12)},
	{Key: 'G', Bounds: image.Rect(3, 12, 15, 13)},
	{Key: 'V', Bounds: image.Rect(3, 13, 20, 14)},
	{Key: 'H', Bounds: image.Rect(3, 14, 28, 15)},
	{Key: 'M', Bounds: image.Rect(3, 15, 21, 16)},
	{Key: 'R', Bounds: image.Rect(3, 16, 19, 17)},
}

func (g *Game) innMenu() screen.Menu {
	section, spots := "RDI", innArtHotspots
	if g.player.Sex != "M" {
		section, spots = "RDIF", innTextHotspots
	}
	labels := map[byte]string{
		'C': "Converse with the patrons", 'F': "Flirt with Violet the Virgin",
		'T': "Talk to the bartender", 'H': "Hear Seth Able the Bard", 'M': "Make announcement",
		'D': "Daily news", 'V': "View your stats", 'G': "Get a room", 'R': "Return to town",
	}
	title := "The Red Dragon Inn"
	doc := parseReading(title, g.textSection(section)).Document
	remaining := max(0, g.secondsRemaining()-30)
	menu := screen.Menu{
		Title:    title,
		Subtitle: fmt.Sprintf("Your command, %s? [%d:%02d]", dispStr(g.player.Name), remaining/60, remaining%60),
		Theme:    screen.Amber,
		Default:  -1,
		Artwork:  &screen.Artwork{Rows: doc.Lines, Hotspots: spots},
	}
	for _, spot := range spots {
		menu.Items = append(menu.Items, screen.Item{Key: spot.Key, Label: labels[spot.Key]})
	}
	for _, key := range []byte("YWQ") {
		menu.Items = append(menu.Items, screen.Item{Key: key, Hidden: true})
	}
	if section == "RDIF" {
		menu.Items = append(menu.Items, screen.Item{Key: 'F', Hidden: true})
	}
	return menu
}
