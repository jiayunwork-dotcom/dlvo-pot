package cross

import (
	"fmt"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/phys"
)

func CheckAll(p phys.Params, g barrier.Grid) (Report, error) {
	var rep Report
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return rep, err
	}

	r1, err := DebyeShorterAtHigherI(ps)
	if err != nil {
		return rep, err
	}
	rep.Add(r1)

	r2, err := BarrierLowerAtHigherI(ps, g)
	if err != nil {
		return rep, err
	}
	rep.Add(r2)

	r3, err := BarrierLowerAtHigherA(ps, g)
	if err != nil {
		return rep, err
	}
	rep.Add(r3)

	refH := g.HMinNm
	r4, err := VdWDoublesWithRadius(ps, refH)
	if err != nil {
		return rep, err
	}
	rep.Add(r4)

	r5, err := VdWInverseInH(ps, refH)
	if err != nil {
		return rep, err
	}
	rep.Add(r5)

	r6, err := VdWDeeperAtHigherA(ps, refH)
	if err != nil {
		return rep, err
	}
	rep.Add(r6)
	return rep, nil
}

func RunAll(p phys.Params, g barrier.Grid) Report {
	rep, err := CheckAll(p, g)
	if err != nil {
		return Report{Rules: []Rule{{
			Name:   "setup",
			Detail: fmt.Sprintf("规则检查无法执行: %v", err),
			Pass:   false,
		}}}
	}
	return rep
}
