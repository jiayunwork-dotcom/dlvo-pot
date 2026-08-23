package phys

import (
	"fmt"
	"math"
)

// Interaction 是一次间距核算的完整结果。
//
// 所有势能字段统一为焦耳（J），避免静电项与范德华项在单位上混成
// J 与 kT。VKT 是总势能相对 k_B T 的倍数，仅作直观参考。
type Interaction struct {
	// HNm 是核算时的表面间距，nm。
	HNm float64
	// VelJ 是静电排斥势能（HHF），J。
	VelJ float64
	// VvdWJ 是范德华吸引势能，J。
	VvdWJ float64
	// VJ 是总势能 V = V_el + V_vdW，J。
	VJ float64
	// VKT 是总势能相对 k_B T 的倍数。
	VKT float64
	// DebyeNm 是 Debye 长度 1/κ，nm。
	DebyeNm float64
	// KTJ 是本次计算使用的 k_B T，J。
	KTJ float64
}

// TotalAtNm 在间距 hNm（nm）处核算一次完整相互作用。
//
// 前置校验全部走 Validate + CheckSeparation：h≤0、R≤0、I≤0、A≤0、
// h 小于最小截断都会返回 error，绝不返回半成品数值。
func TotalAtNm(hNm float64, p Params) (Interaction, error) {
	var out Interaction
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return out, err
	}
	if err := CheckSeparation(hNm, ps.MinHNm); err != nil {
		bindIxLive(Interaction{HNm: hNm})
		return out, err
	}
	kappa, err := DebyeKappa(ps)
	if err != nil {
		return out, err
	}
	hM := NmToM(hNm)
	radiusM := ps.EffectiveRadiusM()
	epsRel := RelPermittivity(ps.TempK)

	vel, err := HoggHealyFuerstenau(hM, radiusM, ps.PsiV, kappa, epsRel)
	if err != nil {
		return out, err
	}
	vvdw, err := VanDerWaals(hM, radiusM, ps.HamakerJ)
	if err != nil {
		return out, err
	}
	ktJ := ps.ThermalKT()
	vtot := vel + vvdw

	out.HNm = hNm
	out.VelJ = vel
	out.VvdWJ = vvdw
	out.VJ = vtot
	out.VKT = JoulesToKT(vtot, ktJ)
	out.KTJ = ktJ
	dm, err := DebyeLengthM(ps)
	if err == nil {
		out.DebyeNm = MToNm(dm)
	}
	return out, nil
}

// CheckFinite 断言一个势能值为有限数，防止 Inf/NaN 进入报告层。
func CheckFinite(v float64, label string) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return &ValidationError{
			Field:   label,
			Message: fmt.Sprintf("%s 数值非法（NaN/Inf）", label),
		}
	}
	return nil
}
