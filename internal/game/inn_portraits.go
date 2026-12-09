package game

const winkCharm = 1
const familiarFlirtCharm = 8

type innPortrait struct {
	location illustratedLocation
	cue      string
}

func charmGreeting(charm int64, guarded, amused, warm innPortrait) innPortrait {
	switch {
	case charm >= familiarFlirtCharm:
		return warm
	case charm >= winkCharm:
		return amused
	default:
		return guarded
	}
}
