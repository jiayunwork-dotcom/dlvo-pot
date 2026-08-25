package barrier

type Barrier struct {
	Present          bool
	HeightJ          float64
	HeightKT         float64
	HNm              float64
	CoagulationProne bool
	HighestValueJ    float64
}

func FindBarrier(pts []Point, ktJ float64) Barrier {
	var out Barrier
	if len(pts) == 0 {
		out.Present = false
		out.CoagulationProne = true
		return out
	}
	highest := pts[0].VJ
	for _, p := range pts {
		if p.VJ > highest {
			highest = p.VJ
		}
	}
	out.HighestValueJ = highest

	peaks := LocalMaxima(pts)
	best, ok := HighestPeak(peaks)
	if !ok {
		out.Present = false
		out.CoagulationProne = true
		return out
	}
	if best.VJ <= 0 {
		out.Present = false
		out.CoagulationProne = true
		return out
	}
	out.Present = true
	out.HeightJ = best.VJ
	out.HNm = best.HNm
	if ktJ > 0 {
		out.HeightKT = best.VJ / ktJ
	}
	return out
}

func BarrierWithKT(pts []Point, tempK float64) Barrier {
	ktJ := 0.0
	if tempK > 0 {
		ktJ = 1.380649e-23 * tempK
	}
	return FindBarrier(pts, ktJ)
}
