package game

import (
	"bytes"
	"math/rand/v2"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/pridkett/doorgames-common/door"
	"github.com/pridkett/lord/internal/assets"
)

func TestGameplayAudioMatchesSilentSession(t *testing.T) {
	apc := regexp.MustCompile("\\x1b_A([^\\x1b]*)\\x1b\\\\")
	for _, tc := range []struct {
		name string
		keys string
		act  func(*Game)
		want []string
	}{
		{"two surviving hits", "", func(g *Game) {
			op := &Player{Name: "Target", HP: 1000}
			g.doAttack(op, false)
			g.handleHit(5, op, false)
		}, []string{hitCue, hitCue}},
		{"kill in the forest", "A\r", func(g *Game) {
			g.forestLookToKill()
		}, []string{victoryCue}},
		{"miss and flee", "", func(g *Game) {
			op := &Player{Name: "Target", HP: 1000, Def: 1000}
			g.doAttack(op, true)
			g.tryRunning(op, false, false)
		}, nil},
		{"weapon purchase", "1\rY\r", (*Game).kingArthursBuyWeapon, []string{purchaseCue}},
		{"armour purchase", "1\rY\r", (*Game).abdulsArmourBuyArmour, []string{purchaseCue}},
		{"declined purchase", "1\rN\r", (*Game).kingArthursBuyWeapon, nil},
		{"insufficient funds", "1\rY\r", func(g *Game) {
			g.player.Gold = 0
			g.abdulsArmourBuyArmour()
		}, nil},
		{"sell old weapon then buy replacement", "Y\r1\rY\r", func(g *Game) {
			g.player.WeaponNum = 1
			g.player.Weapon = "Stick"
			g.kingArthursSellWeapon()
			g.kingArthursBuyWeapon()
		}, []string{purchaseCue}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := func(withSound bool) (string, Player, string, int64) {
				ctx := door.Local("Listener")
				if withSound {
					ctx.Audio = &door.AudioCapability{Profile: door.AudioClipProfile, Formats: []string{door.AudioOpus, door.AudioPCM}}
				}
				var output bytes.Buffer
				keys := tc.keys
				session, err := door.Open(ctx, nil, &output, door.Options{ReadKey: func(time.Duration) (door.Key, bool, error) {
					if keys == "" {
						t.Fatal("game read beyond the scripted keys")
					}
					key := keys[0]
					keys = keys[1:]
					return door.Key(key), true, nil
				}})
				if err != nil {
					t.Fatal(err)
				}
				g := New(t.TempDir(), session)
				g.rng = rand.New(rand.NewPCG(1, 2))
				g.Settings.UseFancyMore = false
				g.morechk = false
				g.player = &Player{Name: "Listener", Level: 1, Exp: 1, Gold: 1000, HP: 100, HPMax: 100, Str: 150, Def: 20, Expert: true, ForestFights: 1}
				g.preloadCues()
				tc.act(g)
				session.Close()
				return output.String(), *g.player, keys, g.rng.Int64()
			}
			silent, silentPlayer, silentKeys, silentRNG := run(false)
			audio, audioPlayer, audioKeys, audioRNG := run(true)
			if apc.MatchString(silent) || silent != apc.ReplaceAllString(audio, "") ||
				!reflect.DeepEqual(silentPlayer, audioPlayer) || silentKeys != audioKeys || silentRNG != audioRNG {
				t.Fatal("audio changed game output, player state, input or RNG")
			}
			if audioKeys != "" {
				t.Fatalf("unused keys: %q", audioKeys)
			}
			matches := apc.FindAllStringSubmatch(audio, -1)
			if len(matches) != 6+len(tc.want) {
				t.Fatalf("got %d APCs for %d plays", len(matches), len(tc.want))
			}
			ids := map[string]string{}
			for i, cue := range []string{hitCue, victoryCue, purchaseCue} {
				parts := strings.Split(matches[i][1], ";")
				opus, _ := assets.Cue(cue)
				id := strings.Split(parts[0], ",")[2]
				if !strings.HasPrefix(parts[0], "a=t,t=d,"+id+",s=ogg/opus,") ||
					len(parts) != 2 || len(opus) == 0 || len(parts[1]) != (len(opus)+2)/3*4 {
					t.Fatalf("bad preload for %s", cue)
				}
				ids[cue] = id
			}
			for i, cue := range tc.want {
				if got, want := matches[i+3][1], "a=p,"+ids[cue]+",p=1,k=0,q=2"; got != want {
					t.Fatalf("play %d was %s, want %s", i, got, want)
				}
			}
			for _, id := range ids {
				if strings.Count(audio, "a=d,"+id+",q=2") != 1 {
					t.Fatalf("expected one release for %s", id)
				}
			}
		})
	}
}
