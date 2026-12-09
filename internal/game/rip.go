package game

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pridkett/doorgames-common/screen"
	"github.com/pridkett/lord/internal/rip"
)

// RIPscrip support: the scenes in lordrip.lrd, terminal detection, and the
// icon upload through SyncTERM's cache.  A RIP terminal answers the
// "\x1b[!" query with RIPSCRIPvvvvvv; the scenes reference the icons in
// ripIcons, which must be in the terminal's icon cache before they're drawn.

// ripIcons are the icons lord.js's start() makes sure the terminal has.
var ripIcons = []string{
	"LORDFRM1.ICN",
	"LORDFRM2.ICN",
	"LORDFRM3.ICN",
	"LORDFRST.ICN",
	"LORDTWN1.ICN",
	"LORDTWN2.ICN",
	"LORDTWN3.ICN",
	"LORDWIZ2.ICN",
	"LORDWNDO.ICN",
	"LORDTURG.ICN",
	"LORDDEAD.ICN",
	"LORDDARK.ICN",
	"LORDNEWW.ICN",
	"LORDINN1.ICN",
	"LORDTHEF.ICN",
	"LORDDRAG.ICN",
	"LORDARMR.ICN",
	"LORDBANK.ICN",
	"LORDHEAL.ICN",
	"LORDLRG.ICN",
	"LORDSCRL.ICN",
	"LORDBART.ICN",
	"LORDKING.ICN",
	"LORDTAV.ICN",
	"LORDINN2.ICN",
	"LORDINT1.ICN",
	"LORDINT2.ICN",
	"LORDHEAD.ICN",
}

// The shipped scenes use these host keys on standalone 1M regions. The
// renderer handles ^M (Continue) and (null) (no host command) directly.
var ripMouseLabels = map[string]map[string]string{
	"DEAD":     {"C": "Continue"},
	"INTRO":    {"S": "Show story"},
	"MAIN":     {"1": "Game statistics", "Q": "Quit to the fields", "L": "List warriors"},
	"FOREST":   {"1": "Look at the vulture", "2": "Inspect the trunk", "3": "Look at the roots"},
	"HEAL":     {"1": "Inspect the pot", "2": "Look at the eye", "3": "Inspect the bones"},
	"BANK":     {"1": "Inspect the rock", "2": "Examine the lock", "3": "Look for a genie", "W": "Withdraw gold"},
	"HER~MENU": {"2": "Look at the guitar"},
	"HIS~MENU": {"1": "Look at Violet", "2": "Look at the guitar", "F": "Flirt with Violet"},
}

// lrdrip is lrdrip(): play scene fname of lordrip.lrd.  update (default
// true) records it as the scene on screen for checkRip.
func (g *Game) lrdrip(fname string, update ...bool) {
	idx, ok := g.ripindex[fname]
	if !ok {
		return
	}
	if len(update) == 0 || update[0] {
		g.lastrip = fname
	}
	if g.kitty != nil {
		// Overlay sections may depend on the previous framebuffer.
		end := idx
		for end < len(g.riplines) && !strings.HasPrefix(g.riplines[end], "@#") {
			end++
		}
		g.kitty.Draw(g.riplines[idx:end], ripMouseLabels[fname])
		g.showKitty()
		g.curlinenum = 1
		return
	}
	mc := g.morechk
	g.morechk = false
	for i := idx; i < len(g.riplines); i++ {
		if strings.HasPrefix(g.riplines[i], "@#") {
			break
		}
		g.lln(g.riplines[i])
	}
	g.morechk = mc
	g.curlinenum = 1
}

// buildRipIndex is build_rip_index().
func (g *Game) buildRipIndex() {
	lines, err := g.assetLines("lordrip.lrd")
	if err != nil {
		g.sln("Unable to open lordrip.lrd!")
		g.exit(1)
	}
	g.riplines = lines
	for i, l := range lines {
		if strings.HasPrefix(l, "@#") {
			g.ripindex[l[2:]] = i + 1
		}
	}
}

// checkRip is check_rip(): redraw scene name unless it's already shown.
func (g *Game) checkRip(name string) {
	if g.rip && g.lastrip != name {
		g.lrdrip(name)
	}
}

// readStr is read_str(): collect a terminal reply until an escape or
// extended key, CR (with re), a match of re, or timeout ms without input.
func (g *Game) readStr(timeout int, re *regexp.Regexp) string {
	ret := ""
	for g.con.WaitKey(timeout) {
		ch := g.con.GetKey()
		if ch == "\x1b" || len(ch) > 1 {
			break
		}
		if re != nil && ch == "\r" {
			break
		}
		ret += ch
		if re != nil && re.MatchString(ret) {
			break
		}
	}
	return ret
}

// readAPC is read_apc(): the body of an "ESC _ ... ESC \" reply, ok=false
// on a timeout or a malformed reply.
func (g *Game) readAPC(timeout int) (string, bool) {
	var ret strings.Builder
	state := 0
	for g.con.WaitKey(timeout) {
		ch := g.con.GetKey()
		switch state {
		case 0:
			if ch == "\x1b" {
				state++
			}
		case 1:
			if ch == "_" {
				state++
			} else {
				state = 0
			}
		case 2:
			if ch == "\x1b" {
				state++
			} else {
				ret.WriteString(ch)
			}
		case 3:
			return ret.String(), ch == "\\"
		}
	}
	return "", false
}

// drainInput is lord.js's `while (dk.console.waitkey(0)) dk.console.getkey();`.
func (g *Game) drainInput() {
	for g.con.WaitKey(0) {
		g.con.GetKey()
	}
}

// iconBytes reads an icon: the world directory's copy (js.exec_dir) or the
// built-in one.
func (g *Game) iconBytes(fname string) ([]byte, error) {
	if p := g.execFile(fname); p != "" {
		return os.ReadFile(p)
	}
	return g.assetBytes(fname)
}

// iconDate is file_date() of an icon.  DIFF: the built-in icons have no
// date; they count as never newer than the terminal's copy, so only the
// size decides.
func (g *Game) iconDate(fname string) time.Time {
	if p := g.execFile(fname); p != "" {
		if st, err := os.Stat(p); err == nil {
			return st.ModTime()
		}
	}
	return time.Time{}
}

// synctermUpload is syncterm_upload(): store an icon in SyncTERM's cache.
func (g *Game) synctermUpload(fname string) bool {
	b, err := g.iconBytes(fname)
	if err != nil {
		return false
	}
	g.con.Print("\x1b_SyncTERM:C;S;RIP/" + fname + ";" + base64.StdEncoding.EncodeToString(b) + "\x1b\\")
	g.drainInput()
	return true
}

// ymodemUpload is ymodem_upload(): lord.js sends the icon with Synchronet's
// file transfer, which only exists under Synchronet; it fails here as it
// does in lord.js outside Synchronet.
func (g *Game) ymodemUpload(string) bool { return false }

// supportsSynctermCache is supports_syncterm_cache(): probe the cache and
// read the list of cached icons (name TAB md5).
func (g *Game) supportsSynctermCache() bool {
	g.con.Print("\x1b_SyncTERM:C;L;test\x1b\\")
	if _, ok := g.readAPC(10000); !ok {
		return false
	}
	g.con.Print("\x1b_SyncTERM:C;L;RIP/*.*\x1b\\")
	lst, _ := g.readAPC(10000)
	g.synctermFiles = map[string]string{}
	// The list is newline separated; the key decoder turns LF into CR.
	for _, entry := range strings.FieldsFunc(lst, func(r rune) bool { return r == '\n' || r == '\r' }) {
		if parts := strings.Split(entry, "\t"); len(parts) == 2 {
			g.synctermFiles[parts[0]] = parts[1]
		}
	}
	return true
}

func (g *Game) haveSynctermCache() bool {
	if g.synctermCache == nil {
		v := g.supportsSynctermCache()
		g.synctermCache = &v
	}
	return *g.synctermCache
}

// upload is upload().
func (g *Game) upload(fname string) bool {
	g.con.Print("\r\x1b[K  Updating " + fname)
	var ret bool
	if g.haveSynctermCache() {
		ret = g.synctermUpload(fname)
	} else {
		ret = g.ymodemUpload(fname)
	}
	if ret {
		g.con.Print("\r\x1b[K")
	} else {
		g.con.Print("\r\x1b[K  Update of " + fname + " FAILED!")
	}
	return ret
}

var ripFileStat = regexp.MustCompile(`[01]\.[0-9]+\.[0-9]{2}/[0-9]{2}/[0-9]{2}\.[0-9]{2}:[0-9]{2}:[0-9]{2}`)
var ripFileStatParts = regexp.MustCompile(`^1\.([0-9]+)\.([0-9]{2})/([0-9]{2})/([0-9]{2})\.([0-9]{2}):([0-9]{2}):([0-9]{2})$`)

// uploadIfNewer is upload_if_newer(): make sure the terminal has the
// current copy of an icon.
func (g *Game) uploadIfNewer(fname string) bool {
	b, err := g.iconBytes(fname)
	if err != nil {
		return false
	}
	cache := g.haveSynctermCache()
	g.drainInput()
	g.con.Print("\r\x1b[K  Checking " + fname)
	if cache {
		sum := md5.Sum(b)
		if h, ok := g.synctermFiles[fname]; ok && h == hex.EncodeToString(sum[:]) {
			return true
		}
		return g.upload(fname)
	}
	// RIP's file query: "0" when missing, else 1.size.mm/dd/yy.hh:mm:ss.
	g.con.Print("\r!|1F030000" + fname + "\r\n")
	stat := g.readStr(10000, ripFileStat)
	if stat == "" {
		return false
	}
	need := false
	if stat == "0" {
		need = true
	} else if m := ripFileStatParts.FindStringSubmatch(stat); m == nil {
		need = true
	} else if size, _ := strconv.Atoi(m[1]); size != len(b) {
		need = true
	} else {
		n := func(i int) int { v, _ := strconv.Atoi(m[i]); return v }
		yr := n(4) + 1900
		if yr < time.Now().UTC().Year()-50 {
			yr += 100
		}
		// BUG (lord.js): setUTCMonth gets the 1-based month as is.
		rdate := time.Date(yr, time.Month(n(2)+1), n(3), n(5), n(6), n(7), 0, time.UTC)
		if rdate.Before(g.iconDate(fname)) {
			need = true
		}
	}
	if !need {
		g.con.Print("\r\x1b[K")
		return true
	}
	return g.upload(fname)
}

var ripVersion = regexp.MustCompile(`RIPSCRIP[0-9]{6}`)

// detectRip is the RIP part of start(): query the terminal and, when it
// speaks RIP, bring its icon cache up to date.  The cursor position
// request makes any terminal answer, so a non-RIP one ends the wait at
// once.
func (g *Game) detectRip() {
	mode := graphicsPreference()
	if mode == "ansi" {
		return
	}
	if g.Ctx.KittyGraphics {
		if profile := g.sess.ScreenProfile(); screen.Available(g.sess) && profile.Rows >= 12 {
			if mode == "rip" {
				g.kitty = rip.New(g.iconBytes)
				g.rip = true
			} else {
				g.illustrated = true
			}
		}
		return
	}
	if mode == "illustrated" || os.Getenv("RENEGADE_LORD_GRAPHICS") != "" {
		return
	}
	g.con.Print("\x1b[!\x1b[6n")
	if !strings.Contains(g.readStr(10000, ripVersion), "RIPSCRIP") {
		return
	}
	g.rip = true
	g.ripCapable = true
	g.sln("")
	g.foreground(2)
	g.sln("  RIP support detected, checking RIP icon cache...")
	for i := 0; g.rip && i < len(ripIcons); i++ {
		if !g.uploadIfNewer(ripIcons[i]) {
			g.rip = false
		}
	}
	if !g.rip {
		g.sln("  Cache invalid, disabling RIP.")
	} else {
		g.sln("  RIP Enabled.")
	}
	g.drainInput()
}
