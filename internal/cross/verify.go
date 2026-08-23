package cross

import (
	"fmt"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/phys"
)

// CheckAll 对参数基准体系执行全部交叉规则自查。
//
// 参数基准必须本身合法（radius/hamaker/ionic/temp 都为正），网格
// 下界不得低于最小截断。任一规则数值异常都会返回 error。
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
	phys.BindRuleLive(r1.Name)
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

	// 近距参考间距取网格下界，保证仍在有效区间内。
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

// RunAll 是 CheckAll 的便捷包装，任何一步失败都折叠成一条 FAIL 规则，
// 供 CLI 打印而不崩。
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
