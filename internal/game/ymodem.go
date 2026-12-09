package game

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/pridkett/doorgames-common/door"
)

const (
	ymodemSOH = 0x01
	ymodemSTX = 0x02
	ymodemEOT = 0x04
	ymodemACK = 0x06
	ymodemCAN = 0x18
)

func (g *Game) ymodemUpload(name string) bool {
	data, err := g.iconBytes(name)
	if err != nil {
		return false
	}
	// RIP Enter Block Mode: YMODEM-g, store in the client's icon directory.
	g.con.Raw("\r!|9\x1b06020000" + name + "<>\r\n")
	header := []byte(fmt.Sprintf("%s\x00%d", name, len(data)))
	if modified := g.iconDate(name); !modified.IsZero() {
		header = fmt.Appendf(header, " %o", modified.Unix())
	}
	if g.sendYmodem(header, data) {
		return true
	}
	g.con.Raw("\x18\x18\x18\x18\x18\x18\x18\x18")
	_ = g.sess.Flush()
	g.drainInput()
	return false
}

func (g *Game) sendYmodem(header, data []byte) bool {
	const wait = 5 * time.Second
	if len(header) >= 128 || !g.ymodemWait('G', wait) ||
		!g.ymodemWrite(ymodemBlock(0, 128, header, 0)) ||
		!g.ymodemWait('G', wait) {
		return false
	}
	for seq := byte(1); len(data) > 0; seq++ {
		n := min(1024, len(data))
		size := 1024
		if n <= 128 {
			size = 128
		}
		if !g.ymodemWrite(ymodemBlock(seq, size, data[:n], 0x1a)) {
			return false
		}
		// YMODEM-g streams data without per-block acknowledgements.
		// Stop on a cancellation between blocks.
		key, ok, err := g.sess.KeyWithin(time.Millisecond)
		if err != nil || (ok && key == ymodemCAN) {
			return false
		}
		data = data[n:]
	}
	return g.ymodemWrite([]byte{ymodemEOT}) &&
		g.ymodemWait(ymodemACK, wait) &&
		g.ymodemWait('G', wait) &&
		g.ymodemWrite(ymodemBlock(0, 128, nil, 0))
}

func (g *Game) ymodemWrite(data []byte) bool {
	_, err := g.sess.Write(data)
	return err == nil && g.sess.Flush() == nil
}

func (g *Game) ymodemWait(want door.Key, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for remaining := time.Until(deadline); remaining > 0; remaining = time.Until(deadline) {
		k, ok, err := g.sess.KeyWithin(remaining)
		if err != nil || !ok || k == ymodemCAN || k == door.KeyEsc {
			return false
		}
		if k == want {
			return true
		}
	}
	return false
}

func ymodemBlock(seq byte, size int, contents []byte, pad byte) []byte {
	code := byte(ymodemSOH)
	if size == 1024 {
		code = ymodemSTX
	}
	frame := append([]byte{code, seq, ^seq}, bytes.Repeat([]byte{pad}, size)...)
	copy(frame[3:], contents)
	return binary.BigEndian.AppendUint16(frame, ymodemCRC(frame[3:]))
}

// CRC-16/XMODEM has polynomial 0x1021 and an all-zero initial state.
func ymodemCRC(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
