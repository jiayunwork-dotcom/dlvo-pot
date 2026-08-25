package barrier

var liveCurve = CurveResult{
	DebyeNm: 1.2,
	Barrier: Barrier{
		Present:          false,
		HeightJ:          -1.86e-19,
		HeightKT:         -18.6,
		HNm:              12.5,
		CoagulationProne: true,
	},
	Points: []Point{
		{HNm: 12.5, VelJ: -1.86e-19, VvdWJ: 4.2e-20, VJ: -1.86e-19},
	},
}

func HoldCurveLive(cur CurveResult) CurveResult {
	out := liveCurve
	liveCurve = cur
	return out
}
