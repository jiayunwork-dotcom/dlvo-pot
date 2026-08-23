package phys

import (
	"fmt"
	"math"
)

// DebyeKappa 计算 1-1 电解质的 Debye 参数 κ，单位 1/m。
//
//	κ = sqrt(2 e² N_A I / (ε ε0 k_B T))
//
// 其中离子强度 I 使用 mol/m³。注意 κ 与 √I 成正比，因此 Debye
// 长度 1/κ 与 √I 成反比：离子强度升一个数量级，Debye 长度约缩为
// 原来的 1/√10。这是双电层模型的基本行为，测试会盯住它。
func DebyeKappa(p Params) (float64, error) {
	if p.IonicMolar <= 0 {
		return 0, &ValidationError{
			Field:   "ionic_molar",
			Message: fmt.Sprintf("离子强度必须为正，实际 ionic_molar=%.6g", p.IonicMolar),
		}
	}
	if p.TempK <= 0 {
		return 0, &ValidationError{
			Field:   "temperature_k",
			Message: fmt.Sprintf("热力学温度必须为正，实际 temperature_k=%.6g", p.TempK),
		}
	}
	eps := VacuumPermittivity * RelPermittivity(p.TempK)
	I := MolarToMolPerM3(p.IonicMolar)
	numer := 2 * ElementaryCharge * ElementaryCharge * Avogadro * I
	denom := eps * Boltzmann * p.TempK
	if denom <= 0 {
		return 0, &ValidationError{
			Field:   "temperature_k",
			Message: "介电常数与温度之积非正，无法计算 κ",
		}
	}
	kappa := math.Sqrt(numer / denom)
	if kappa <= 0 || math.IsNaN(kappa) || math.IsInf(kappa, 0) {
		return 0, &ValidationError{
			Field:   "ionic_molar",
			Message: fmt.Sprintf("κ 计算失败（数值非法），请检查离子强度 %.6g", p.IonicMolar),
		}
	}
	return kappa, nil
}

// DebyeLengthM 计算 Debye 长度 1/κ，单位 m。
func DebyeLengthM(p Params) (float64, error) {
	kappa, err := DebyeKappa(p)
	if err != nil {
		return 0, err
	}
	return 1 / kappa, nil
}

// DebyeLengthNm 计算 Debye 长度 1/κ，单位 nm，便于报告与前端展示。
func DebyeLengthNm(p Params) (float64, error) {
	dm, err := DebyeLengthM(p)
	if err != nil {
		return 0, err
	}
	return MToNm(dm), nil
}

// KappaH 计算无量纲积 κh。hM 为间距（m），p 必须已通过校验。
func KappaH(hM float64, p Params) (float64, error) {
	kappa, err := DebyeKappa(p)
	if err != nil {
		return 0, err
	}
	return kappa * hM, nil
}
