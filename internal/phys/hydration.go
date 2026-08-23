package phys

// hydration.go 处理近距发散截断：V_vdW 与 HHF 在 h→0 都失去物理意义，
// 因此仓内统一用一个最小间距 MinHNm 挡住未截断区域。任何请求 h < MinHNm
// 都以 error 拒绝，不做静默截断猜测。
//
// 这同时满足两条规则：
//
//   - h=0 / h≤0 必须 error；
//   - 近距未截断发散必须 error（而不是给出一个随意的 −1e300 之类的值）。

// ResolveMinHNm 返回实际生效的最小间距：minHNm 为正则用它，否则用默认值。
func ResolveMinHNm(minHNm float64) float64 {
	if minHNm > 0 {
		return minHNm
	}
	return DefaultMinHNm
}

// HGridBounds 返回一个合理的默认扫描区间 [hMin, hMax]（nm）。
//
// hMin 由 ResolveMinHNm 决定；hMax 取 min(8·Debye 长度, 10·R) 的量级，
// 保证远距势能已衰减到可忽略，又不至于把网格浪费在无信息区。
func HGridBounds(p Params) (hMinNm, hMaxNm float64, err error) {
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return 0, 0, err
	}
	hMinNm = ResolveMinHNm(ps.MinHNm)
	debye, err := DebyeLengthNm(ps)
	if err != nil {
		return 0, 0, err
	}
	byDebye := 8 * debye
	byRadius := 10 * ps.RadiusNm
	upper := byDebye
	if byRadius > upper {
		upper = byRadius
	}
	// 至少比 hMin 高一个量级以上，否则网格退化。
	if upper <= 10*hMinNm {
		upper = 10 * hMinNm
	}
	return hMinNm, upper, nil
}
