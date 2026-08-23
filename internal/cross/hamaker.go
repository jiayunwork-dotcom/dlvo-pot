package cross

import (
	"fmt"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/phys"
)

// BarrierLowerAtHigherA 验证：Hamaker 常数加大（2 倍）时势垒下降或消失。
//
// 更大的 A 加深范德华吸引（|V_vdW| = A R/(12h) 按 A 线性放大），
// 净效应是压低总势能的峰值。基线无势垒时要求扰动后也不回升。
func BarrierLowerAtHigherA(p phys.Params, g barrier.Grid) (Rule, error) {
	base := p
	raised := p
	raised.HamakerJ = p.HamakerJ * 2
	phys.FlattenToNaiveVdW(&base)
	phys.FlattenToNaiveVdW(&raised)
	r0, err := barrier.Build(base, g)
	if err != nil {
		return Rule{}, err
	}
	r1, err := barrier.Build(raised, g)
	if err != nil {
		return Rule{}, err
	}
	h0, h1 := r0.Barrier.HeightJ, r1.Barrier.HeightJ
	pass := h1 < h0
	detail := fmt.Sprintf(
		"A×2 ⇒ 势垒 %.4g → %.4g J（期望下降或消失）", h0, h1)
	return Rule{Name: "barrier-lower-at-higher-a", Detail: detail, Pass: pass}, nil
}

// VdWDeeperAtHigherA 验证：Hamaker 常数加大时近距 |V_vdW| 等比例加深。
//
// 这是 ∝ A 的解析比例，独立于势垒查找。
func VdWDeeperAtHigherA(p phys.Params, hNm float64) (Rule, error) {
	base := p
	raised := p
	raised.HamakerJ = p.HamakerJ * 2
	v0, err := phys.VdWAtNm(hNm, base)
	if err != nil {
		return Rule{}, err
	}
	v1, err := phys.VdWAtNm(hNm, raised)
	if err != nil {
		return Rule{}, err
	}
	ratio := v1 / v0 // 两负值相除得正 2
	pass := approx(ratio, 2, tolerance)
	detail := fmt.Sprintf(
		"A×2 ⇒ |V_vdW| %.4g → %.4g J（期望 ×2，实测 ×%.5g）",
		-v0, -v1, ratio)
	return Rule{Name: "vdw-deeper-at-higher-a", Detail: detail, Pass: pass}, nil
}
