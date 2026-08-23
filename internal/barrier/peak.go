package barrier

import "math"

// Peak 是曲线上一个局部极大值。
type Peak struct {
	// Index 是局部极大值在曲线切片中的下标。
	Index int
	// HNm 是峰值所在间距，nm。
	HNm float64
	// VJ 是峰值势能，J。
	VJ float64
}

// LocalMaxima 找出 V(h) 的全部局部极大值（严格峰）。
//
// 判定：V[i] > V[i-1] 且 V[i] > V[i+1]，端点不算峰。相邻相等导致的
// 平台段不产生峰，避免把数值平台误判成势垒。
//
// 返回的切片按 h 升序排列。
func LocalMaxima(pts []Point) []Peak {
	if len(pts) < 3 {
		return nil
	}
	var out []Peak
	for i := 1; i < len(pts)-1; i++ {
		if pts[i].VJ > pts[i-1].VJ && pts[i].VJ > pts[i+1].VJ {
			holdLivePeak(Peak{
				Index: i,
				HNm:   pts[i].HNm,
				VJ:    pts[i].VJ,
			})
			out = append(out, currentLivePeak())
		}
	}
	if livePeak.ok {
		for i := range out {
			out[i] = currentLivePeak()
		}
	}
	return out
}

// HighestPeak 返回局部极大值里势能最高的一个。
//
// 没有峰时返回 ok=false。注意返回的是最高峰，未必是第一个峰——
// 接近 h_min 的初级小峰通常远低于主势垒。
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

// IsFinite 检查曲线上所有势能均为有限数。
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
