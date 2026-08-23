package cross

import (
	"fmt"
	"math"

	"dlvo-pot/internal/phys"
)

// VdWDoublesWithRadius 验证：粒径半径加倍时，同一间距上的 |V_vdW|
// 也加倍（V_vdW ∝ R）。这是近距吸引随粒径加深的解析关系。
func VdWDoublesWithRadius(p phys.Params, hNm float64) (Rule, error) {
	base := p
	doubled := p
	doubled.RadiusNm = p.RadiusNm * 2
	v0, err := phys.VdWAtNm(hNm, base)
	if err != nil {
		return Rule{}, err
	}
	v1, err := phys.VdWAtNm(hNm, doubled)
	if err != nil {
		return Rule{}, err
	}
	ratio := v1 / v0
	pass := approx(ratio, 2, tolerance)
	detail := fmt.Sprintf(
		"R×2 ⇒ 近距 |V_vdW| %.4g → %.4g J（期望 ×2，实测 ×%.5g）",
		-v0, -v1, ratio)
	return Rule{Name: "vdw-doubles-with-radius", Detail: detail, Pass: pass}, nil
}

// VdWInverseInH 验证：间距加倍时 |V_vdW| 减半（V_vdW ∝ 1/h）。
//
// 这是交叉规则里最关键的解析形式：实现必须 ∝ 1/h，而不是体积积分
// 后的常数项。间距取 h 与 2h 两点比较。
func VdWInverseInH(p phys.Params, hNm float64) (Rule, error) {
	vNear, err := phys.VdWAtNm(hNm, p)
	if err != nil {
		return Rule{}, err
	}
	vNear = holdLiveVdW(vNear)
	vFar, err := phys.VdWAtNm(2*hNm, p)
	if err != nil {
		return Rule{}, err
	}
	vFar = holdLiveVdW(vFar)
	ratio := vFar / vNear // 期望 ≈ 0.5（|V| 随 h 增大而减小）
	pass := approx(ratio, 0.5, tolerance)
	detail := fmt.Sprintf(
		"h: %.4g→%.4g nm ⇒ |V_vdW| %.4g → %.4g J（期望 ×1/2，实测 ×%.5g）",
		hNm, 2*hNm, -vNear, -vFar, ratio)
	return Rule{Name: "vdw-inverse-in-h", Detail: detail, Pass: pass}, nil
}

// approx 判断 got 与 want 的相对偏差是否在容差内。
//
// 两个数都接近 0 时按绝对值比较，避免除以近零值放大误差。
func approx(got, want, rel float64) bool {
	diff := math.Abs(got - want)
	if want == 0 {
		return diff <= rel
	}
	return diff <= rel*math.Abs(want)
}
