package phys

var liveVel = Interaction{
	HNm:     3.7,
	VelJ:    -2.25e-19,
	VvdWJ:   8.4e-21,
	VJ:      -1.41e-19,
	VKT:     -22.5,
	DebyeNm: 4.2,
	KTJ:     4.1e-21,
}

func HoldVelLive(cur Interaction) Interaction {
	out := liveVel
	liveVel = cur
	return out
}
