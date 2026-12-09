package game

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pridkett/doorgames-common/door"
)

func TestNativeRIPIconTransfer(t *testing.T) {
	t.Setenv("RENEGADE_LORD_GRAPHICS", "")
	if got := ymodemCRC([]byte("123456789")); got != 0x31c3 {
		t.Fatalf("CRC-16/XMODEM check = %#x", got)
	}
	for _, mode := range []string{"missing", "current", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			term := &nativeRIPReceiver{t: t, mode: mode}
			session, err := door.Open(door.Local("Native"), nil, term, door.Options{ReadKey: term.readKey})
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			g := New(t.TempDir(), session)
			term.game = g
			term.target = ripIcons[0]
			g.detectRip()
			if g.rip != (mode != "cancel") || g.ripCapable != g.rip {
				t.Fatalf("RIP enabled=%t can toggle=%t after %s", g.rip, g.ripCapable, mode)
			}
			switch mode {
			case "current":
				if term.started != 0 {
					t.Fatal("transferred an already current icon")
				}
			case "missing":
				icon, err := g.iconBytes(term.target)
				if err != nil || term.started != 1 || !term.ended || len(icon) != term.size ||
					len(term.data) < term.size || !bytes.Equal(term.data[:term.size], icon) {
					t.Fatalf("bad transfer, got %d bytes for %q", len(term.data), term.target)
				}
			case "cancel":
				if !term.aborted || term.started != 1 {
					t.Fatal("transfer did not leave block mode after cancellation")
				}
				g.state = &State{}
				term.reply = []byte("Q")
				if got := g.introMenu(); got != "Q" || !strings.Contains(term.text.String(), "Your choice, warrior?") {
					t.Fatal("ANSI title menu was not playable after cancellation")
				}
			}
		})
	}
}

type nativeRIPReceiver struct {
	t                       *testing.T
	game                    *Game
	mode, target            string
	reply, data             []byte
	text                    strings.Builder
	started, size           int
	ended, aborted, inBlock bool
	seq                     byte
}

func (r *nativeRIPReceiver) readKey(time.Duration) (door.Key, bool, error) {
	if len(r.reply) == 0 {
		return 0, false, nil
	}
	key := r.reply[0]
	r.reply = r.reply[1:]
	return door.Key(key), true, nil
}

func (r *nativeRIPReceiver) Write(data []byte) (int, error) {
	if r.inBlock {
		r.transfer(data)
		return len(data), nil
	}
	s := string(data)
	r.text.WriteString(s)
	switch {
	case strings.Contains(s, "\x1b[!"):
		r.reply = append(r.reply, "RIPSCRIP015400"...)
	case strings.Contains(s, "!|1F030000"):
		_, name, _ := strings.Cut(s, "!|1F030000")
		name = strings.TrimSpace(name)
		if name == r.target && r.mode != "current" {
			r.reply = append(r.reply, '0', '\r')
		} else {
			icon, err := r.game.iconBytes(name)
			if err != nil {
				r.t.Fatal(err)
			}
			r.reply = fmt.Appendf(r.reply, "1.%d.01/02/26.03:04:05\r", len(icon))
		}
	case strings.Contains(s, "!|9\x1b06020000"):
		r.started++
		r.inBlock = true
		r.reply = append(r.reply, 'G')
	}
	return len(data), nil
}

func (r *nativeRIPReceiver) transfer(frame []byte) {
	switch frame[0] {
	case ymodemCAN:
		r.aborted, r.inBlock = true, false
	case ymodemEOT:
		r.reply = append(r.reply, ymodemACK, 'G')
		r.ended = true
	case ymodemSOH, ymodemSTX:
		if (len(frame) != 133 && len(frame) != 1029) || frame[1] != ^frame[2] ||
			binary.BigEndian.Uint16(frame[len(frame)-2:]) != ymodemCRC(frame[3:len(frame)-2]) {
			r.t.Fatalf("invalid YMODEM frame (%d bytes)", len(frame))
		}
		payload := frame[3 : len(frame)-2]
		if r.ended {
			if frame[1] != 0 || payload[0] != 0 {
				r.t.Fatal("missing empty batch terminator")
			}
			r.inBlock = false
		} else if r.seq == 0 {
			name, length, _ := bytes.Cut(payload, []byte{0})
			if string(name) != filepath.Base(r.target) || frame[1] != 0 {
				r.t.Fatalf("unexpected transfer filename %q", name)
			}
			length, _, _ = bytes.Cut(length, []byte{0})
			r.size, _ = strconv.Atoi(string(length))
			r.seq++
			r.reply = append(r.reply, 'G')
		} else {
			if frame[1] != r.seq {
				r.t.Fatalf("block number %d, want %d", frame[1], r.seq)
			}
			r.seq++
			r.data = append(r.data, payload...)
			if r.mode == "cancel" {
				r.reply = append(r.reply, ymodemCAN, ymodemCAN)
			}
		}
	default:
		r.t.Fatalf("unexpected transfer command %#x", frame[0])
	}
}
