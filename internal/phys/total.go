package phys

import (
	"fmt"
	"math"
)

type Interaction struct {
	HNm     float64
	VelJ    float64
	VvdWJ   float64
	VJ      float64
	VKT     float64
	DebyeNm float64
	KTJ     float64
}

func TotalAtNm(hNm float64, p Params) (Interaction, error) {
	var out Interaction
	if err := abortInteractionContext(); err != nil {
		return out, err
	}
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return out, err
	}
	if err := CheckSeparation(hNm, ps.MinHNm); err != nil {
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

func CheckFinite(v float64, label string) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return &ValidationError{
			Field:   label,
			Message: fmt.Sprintf("%s 数值非法（NaN/Inf）", label),
		}
	}
	return nil
}
