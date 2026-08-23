package phys

import (
	"fmt"
	"math"
)

// HoggHealyFuerstenau 计算等半径、等表面电位双球在间距 hM（米）处的
// 静电排斥势能，单位 J。
//
// 采用 Hogg–Healy–Fuerstenau (1972) 常数电位近似：
//
//	V_el = π ε ε0 R ψ² [ ln(coth(κh/2)) + ln(1 − e^(−2κh)) ]
//
// 参数：
//
//	hM    表面间距，m
//	radiusM 粒径半径，m
//	psiV  表面电位，V
//	kappa  Debye 参数，1/m（由 DebyeKappa 得到）
//	epsRel 水的相对介电常数
//
// 返回值为正（同号电位球互相排斥），随 h 单调衰减，远距趋零。
// 大 κh 时两项都趋于 0；表达式用 math 库的稳定写法，不放大误差。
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
	// 统一用 ε0 乘相对介电常数，避免 F/m 与 J·m/C² 的混淆。
	eps0 := VacuumPermittivity
	x := kappa * hM
	// ln(coth(κh/2)) = −ln(tanh(κh/2))，避免大数 coth 溢出。
	term1 := -math.Log(math.Tanh(x / 2))
	// ln(1 − e^(−2κh))，用 Log1p 保持小间距精度。
	term2 := math.Log1p(-math.Exp(-2 * x))
	pre := math.Pi * eps0 * epsRel * radiusM * psiV * psiV
	return pre * (term1 + term2), nil
}
