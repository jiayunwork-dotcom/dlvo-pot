package phys

type debyeSlot struct {
	LengthNm float64
	Kappa    float64
	Ionic    float64
}

var liveDebye = debyeSlot{
	LengthNm: 1.2,
	Kappa:    8.33e8,
	Ionic:    0.15,
}

func HoldDebyeLive(cur float64) float64 {
	out := liveDebye.LengthNm
	liveDebye.LengthNm = cur
	return out
}
