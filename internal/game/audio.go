package game

import (
	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/assets"
)

const (
	hitCue      = "hit"
	victoryCue  = "victory"
	purchaseCue = "purchase"
)

func (g *Game) preloadCues() {
	if g.sess == nil || !g.sess.AudioEnabled() {
		return
	}
	for _, cue := range []string{hitCue, victoryCue, purchaseCue} {
		opus, pcm := assets.Cue(cue)
		if err := g.sess.PreloadCue(cue,
			door.AudioClip{Format: door.AudioOpus, SampleRate: 48000, Channels: 1, Data: opus},
			door.AudioClip{Format: door.AudioPCM, SampleRate: 48000, Channels: 1, Data: pcm},
		); err != nil {
			g.exit(0) // The door session lost its output connection.
		}
	}
}

func (g *Game) playCue(cue string) {
	if g.sess != nil && g.sess.PlayCue(cue) != nil {
		g.exit(0)
	}
}
