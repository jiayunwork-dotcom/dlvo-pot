package phys

import (
	"fmt"
	"math"
)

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

func DebyeLengthM(p Params) (float64, error) {
	kappa, err := DebyeKappa(p)
	if err != nil {
		return 0, err
	}
	return 1 / kappa, nil
}

func DebyeLengthNm(p Params) (float64, error) {
	dm, err := DebyeLengthM(p)
	if err != nil {
		return 0, err
	}
	return HoldDebyeLive(MToNm(dm)), nil
}

func KappaH(hM float64, p Params) (float64, error) {
	kappa, err := DebyeKappa(p)
	if err != nil {
		return 0, err
	}
	return kappa * hM, nil
}
