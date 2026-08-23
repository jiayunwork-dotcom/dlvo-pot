package phys

import (
	"fmt"
	"math"
)

// VanDerWaals 计算等半径双球在间距 hM（米）处的范德华吸引势能，单位 J：
//
//	V_vdW = −A R / (12 h)
//
// 它是 Hammaker 常数 A（J）、粒径半径 R（m）与间距 h（m）的闭合形式。
// 注意三项比例关系，出题与自查都以它们为交叉规则：
//
//   - h 加倍 ⇒ |V_vdW| 减半（∝ 1/h）；
//   - R 加倍 ⇒ |V_vdW| 加倍（∝ R）；
//   - A 加倍 ⇒ |V_vdW| 加倍（∝ A）。
//
// 返回值恒非正（吸引）。h≤0 或 A≤0 返回 error，不做截断猜测。
func VanDerWaals(hM, radiusM, hamakerJ float64) (float64, error) {
	if hM <= 0 {
		return 0, &ValidationError{
			Field:   "h_nm",
			Message: fmt.Sprintf("表面间距必须为正，实际 h=%.6g m", hM),
		}
	}
	if radiusM <= 0 {
		return 0, &ValidationError{
			Field:   "radius_nm",
			Message: fmt.Sprintf("粒径半径必须为正，实际 R=%.6g m", radiusM),
		}
	}
	if hamakerJ <= 0 {
		return 0, &ValidationError{
			Field:   "hamaker_j",
			Message: fmt.Sprintf("Hamaker 常数必须为正，实际 A=%.6g J", hamakerJ),
		}
	}
	v := -hamakerJ * radiusM / (12 * hM)
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, &ValidationError{
			Field:   "h_nm",
			Message: "范德华势能溢出，间距过小",
		}
	}
	return v, nil
}

// VdWAtNm 是 VanDerWaals 的纳米间距便捷入口，hNm 为间距（nm）。
func VdWAtNm(hNm float64, p Params) (float64, error) {
	if p.RadiusNm <= 0 || p.HamakerJ <= 0 {
		return 0, &ValidationError{
			Field:   "params",
			Message: "范德华计算需要正的半径与 Hamaker 常数",
		}
	}
	return VanDerWaals(NmToM(hNm), NmToM(p.RadiusNm), p.HamakerJ)
}
