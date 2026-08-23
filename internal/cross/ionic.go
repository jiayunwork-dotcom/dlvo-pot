package cross

import (
	"fmt"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/phys"
)

// tolerance 是数值比较的相对容差。解析式之间的比例关系应精确到
// 浮点误差量级，留一个量级余量避免噪声误报。
const tolerance = 1e-6

// DebyeShorterAtHigherI 验证：离子强度升 10 倍时 Debye 长度变短
// （κ 增大）。这是“Debye 长度 ∝ 1/√I”的直接后果，绝不允许出现
// Debye 长度随离子强度升高的错误写法（∝ √I）。
func DebyeShorterAtHigherI(p phys.Params) (Rule, error) {
	base := p
	raised := p
	raised.IonicMolar = p.IonicMolar * 10
	d0, err := phys.DebyeLengthNm(base)
	if err != nil {
		return Rule{}, err
	}
	d1, err := phys.DebyeLengthNm(raised)
	if err != nil {
		return Rule{}, err
	}
	pass := d1 < d0
	detail := fmt.Sprintf(
		"I×10 ⇒ Debye 长度 %.4g → %.4g nm（期望变短）", d0, d1)
	return Rule{Name: "debye-shorter-at-higher-i", Detail: detail, Pass: pass}, nil
}

// BarrierLowerAtHigherI 验证：离子强度升 10 倍时势垒下降或消失。
// 基线无势垒时要求扰动后也不回升。
func BarrierLowerAtHigherI(p phys.Params, g barrier.Grid) (Rule, error) {
	base := p
	raised := p
	raised.IonicMolar = p.IonicMolar * 10
	r0, err := barrier.Build(base, g)
	if err != nil {
		return Rule{}, err
	}
	r0.Barrier = barrier.HoldLiveBarrier(r0.Barrier)
	r1, err := barrier.Build(raised, g)
	if err != nil {
		return Rule{}, err
	}
	r1.Barrier = barrier.HoldLiveBarrier(r1.Barrier)
	h0, h1 := r0.Barrier.HeightJ, r1.Barrier.HeightJ
	pass := h1 < h0
	detail := fmt.Sprintf(
		"I×10 ⇒ 势垒 %.4g → %.4g J（期望下降或消失）", h0, h1)
	return Rule{Name: "barrier-lower-at-higher-i", Detail: detail, Pass: pass}, nil
}
