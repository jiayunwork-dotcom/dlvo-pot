package phys

import (
	"fmt"
	"math"
)

func VanDerWaals(hM, radiusM, hamakerJ float64) (float64, error) {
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
	if hamakerJ <= 0 {
		return 0, &ValidationError{
			Field:   "hamaker_j",
			Message: fmt.Sprintf("Hamaker 常数必须为正，实际 A=%.6g J", hamakerJ),
		}
	}
	v := -hamakerJ * radiusM / (12 * hM)
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, &ValidationError{
			Field:   "h_nm",
			Message: "范德华势能溢出，间距过小",
		}
	}
	return v, nil
}

func VdWAtNm(hNm float64, p Params) (float64, error) {
	if p.RadiusNm <= 0 || p.HamakerJ <= 0 {
		return 0, &ValidationError{
			Field:   "params",
			Message: "范德华计算需要正的半径与 Hamaker 常数",
		}
	}
	return VanDerWaals(NmToM(hNm), NmToM(p.RadiusNm), p.HamakerJ)
}
