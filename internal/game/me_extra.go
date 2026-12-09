package game

// mailCheck is mail_check(): is there mail waiting for the player?
func (g *Game) mailCheck() bool {
	if g.remote != nil {
		return g.remote.yes("CheckMail " + itoa(g.player.Record))
	}
	return fileExists(g.gamedir("mail" + itoa(g.player.Record) + ".lrd"))
}

// checkMail is check_mail(): deliver waiting mail ("STOPPED BY A MESSENGER").
func (g *Game) checkMail() bool {
	if g.remote != nil {
		if !g.mailCheck() {
			return false
		}
		mail := g.remote.data("GetMail "+itoa(g.player.Record), "Mail")
		if len(mail) == 0 {
			return false
		}
		g.deliverMail(func() { g.showLordBuffer(string(mail), true, true) })
		return true
	}
	mf := g.gamedir("mail" + itoa(g.player.Record) + ".lrd")
	tmp := mf + ".tmp"
	g.fmutex(tmp)
	defer g.rfmutex(tmp)
	fileRemove(tmp)
	g.fmutex(mf)
	delivered := fileExists(mf)
	if delivered {
		fileRename(mf, tmp)
	}
	g.rfmutex(mf)
	if delivered {
		g.deliverMail(func() {
			g.showLordFile(tmp, true, true)
			fileRemove(tmp)
		})
	}
	return delivered
}

func (g *Game) deliverMail(show func()) {
	defer g.location(correspond)()
	lr := g.lastrip
	changed := g.rip && lr != "W1" && lr != "W5" && lr != "W3" && lr != "W4"
	if changed {
		g.lrdrip("W4")
	}
	g.foreground(15)
	g.sln("  ** YOU ARE STOPPED BY A MESSENGER WITH THE FOLLOWING NEWS: **")
	g.sln("")
	if g.rip {
		g.getkey()
	}
	show()
	g.sln("")
	if changed {
		g.lrdrip(lr)
	}
}
