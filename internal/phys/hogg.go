package phys

import (
	"fmt"
	"math"
)

func HoggHealyFuerstenau(hM, radiusM, psiV, kappa, epsRel float64) (float64, error) {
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
	if kappa <= 0 {
		return 0, &ValidationError{
			Field:   "ionic_molar",
			Message: "Debye 参数非正，无法计算静电排斥",
		}
	}
	eps0 := VacuumPermittivity
	x := kappa * hM
	term1 := -math.Log(math.Tanh(x / 2))
	term2 := math.Log1p(-math.Exp(-2 * x))
	pre := math.Pi * eps0 * epsRel * radiusM * psiV * psiV
	return pre * (term1 + term2), nil
}
