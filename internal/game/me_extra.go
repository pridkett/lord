package game

// mailCheck is mail_check(): is there mail waiting for the player?
func (g *Game) mailCheck() bool {
	return fileExists(g.gamedir("mail" + itoa(g.player.Record) + ".lrd"))
}

// checkMail is check_mail(): deliver waiting mail ("STOPPED BY A
// MESSENGER").
func (g *Game) checkMail() bool {
	mf := g.gamedir("mail" + itoa(g.player.Record) + ".lrd")
	lr := g.lastrip
	g.fmutex(mf + ".tmp")
	fileRemove(mf + ".tmp")
	g.fmutex(mf)
	if fileExists(mf + ".tmp") {
		fileRemove(mf + ".tmp")
	}
	delivered := fileExists(mf)
	if delivered {
		defer g.location(correspond)()
		fileRename(mf, mf+".tmp")
		g.rfmutex(mf)
		if g.rip {
			if lr != "W1" && lr != "W5" && lr != "W3" && lr != "W4" {
				g.lrdrip("W4")
			}
		}
		g.foreground(15)
		g.sln("  ** YOU ARE STOPPED BY A MESSENGER WITH THE FOLLOWING NEWS: **")
		g.sln("")
		if g.rip {
			g.getkey()
		}
		g.showLordFile(mf+".tmp", true, true)
		fileRemove(mf + ".tmp")
		g.sln("")
		if g.rip {
			if lr != "W1" && lr != "W5" && lr != "W3" && lr != "W4" {
				g.lrdrip(lr)
			}
		}
	} else {
		g.rfmutex(mf)
	}
	g.rfmutex(mf + ".tmp")
	return delivered
}
