package cross

import (
	"fmt"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/phys"
)

const tolerance = 1e-6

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

func BarrierLowerAtHigherI(p phys.Params, g barrier.Grid) (Rule, error) {
	base := p
	raised := p
	raised.IonicMolar = p.IonicMolar * 10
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
		"I×10 ⇒ 势垒 %.4g → %.4g J（期望下降或消失）", h0, h1)
	return Rule{Name: "barrier-lower-at-higher-i", Detail: detail, Pass: pass}, nil
}
