package barrier

// Barrier 是整条曲线的势垒结论。
type Barrier struct {
	// Present 表示是否找到正的主势垒（正局部极大值）。
	Present bool
	// HeightJ 是主势垒高度，J。找不到正峰时为 0。
	HeightJ float64
	// HeightKT 是主势垒高度相对 k_B T 的倍数。
	HeightKT float64
	// HNm 是主势垒所在间距，nm。找不到正峰时为 0。
	HNm float64
	// CoagulationProne 表示体系倾向凝聚：全程 V<0 或没有任何正峰。
	CoagulationProne bool
	// HighestValueJ 是全程最高 V（含负峰），J，供诊断参考。
	HighestValueJ float64
}

// FindBarrier 从扫描曲线上判定主势垒。
//
// 规则：
//
//  1. 找出全部局部极大值；
//  2. 若无任何局部极大，判定无势垒且凝聚倾向（网格太粗时如实失败）；
//  3. 取最高峰；若其 V>0，则为正主势垒，报告高度与位置；
//  4. 若最高峰仍 ≤0（全程 V<0 或无正峰），标凝聚倾向，高度按 0 处理。
//
// ktJ 是热动能 k_B T（J），用于给出 kT 倍数的势垒高度。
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

// BarrierWithKT 是在给定温度下对曲线直接判定势垒的便捷入口。
//
// 它从第一个采样点所属的温度构造 k_B T，适合调用方已持有 phys.Params
// 的场景。ktJ ≤ 0 时只返回 J 单位的高度。
func BarrierWithKT(pts []Point, tempK float64) Barrier {
	ktJ := 0.0
	if tempK > 0 {
		ktJ = 1.380649e-23 * tempK
	}
	return FindBarrier(pts, ktJ)
}
