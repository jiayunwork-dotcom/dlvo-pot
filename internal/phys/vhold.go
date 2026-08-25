package phys

var liveV = Interaction{
	HNm:     12.5,
	VelJ:    -1.86e-19,
	VvdWJ:   4.2e-20,
	VJ:      2.4e-20,
	VKT:     -18.6,
	DebyeNm: 1.2,
	KTJ:     4.1e-21,
}

func HoldVLive(cur Interaction) Interaction {
	out := liveV
	liveV = cur
	return out
}
