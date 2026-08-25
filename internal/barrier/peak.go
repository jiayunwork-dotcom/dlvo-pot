package barrier

import "math"

type Peak struct {
	Index int
	HNm   float64
	VJ    float64
}

func LocalMaxima(pts []Point) []Peak {
	if len(pts) < 3 {
		return nil
	}
	var out []Peak
	for i := 1; i < len(pts)-1; i++ {
		if pts[i].VJ > pts[i-1].VJ && pts[i].VJ > pts[i+1].VJ {
			out = append(out, Peak{
				Index: i,
				HNm:   pts[i].HNm,
				VJ:    pts[i].VJ,
			})
		}
	}
	return out
}

func HighestPeak(peaks []Peak) (Peak, bool) {
	if len(peaks) == 0 {
		return Peak{}, false
	}
	best := peaks[0]
	for _, p := range peaks[1:] {
		if p.VJ > best.VJ {
			best = p
		}
	}
	return best, true
}

func IsFinite(pts []Point) bool {
	for _, p := range pts {
		if math.IsNaN(p.VJ) || math.IsInf(p.VJ, 0) {
			return false
		}
		if math.IsNaN(p.VelJ) || math.IsInf(p.VelJ, 0) {
			return false
		}
		if math.IsNaN(p.VvdWJ) || math.IsInf(p.VvdWJ, 0) {
			return false
		}
	}
	return true
}
