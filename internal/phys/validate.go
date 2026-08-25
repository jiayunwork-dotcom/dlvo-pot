package phys

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func validateRadius(radiusNm float64) error {
	if radiusNm <= 0 {
		return &ValidationError{
			Field: "radius_nm",
			Message: fmt.Sprintf(
				"粒径半径必须为正，实际 radius_nm=%.6g", radiusNm),
		}
	}
	return nil
}

func validateHamaker(hamakerJ float64) error {
	if hamakerJ <= 0 {
		return &ValidationError{
			Field: "hamaker_j",
			Message: fmt.Sprintf(
				"Hamaker 常数必须为正，实际 hamaker_j=%.6g", hamakerJ),
		}
	}
	return nil
}

func validateIonic(ionicMolar float64) error {
	if ionicMolar <= 0 {
		return &ValidationError{
			Field: "ionic_molar",
			Message: fmt.Sprintf(
				"离子强度必须为正，实际 ionic_molar=%.6g", ionicMolar),
		}
	}
	return nil
}

func validateTemperature(tempK float64) error {
	if tempK <= 0 {
		return &ValidationError{
			Field: "temperature_k",
			Message: fmt.Sprintf(
				"热力学温度必须为正，实际 temperature_k=%.6g", tempK),
		}
	}
	return nil
}

func validateMinH(minHNm float64) error {
	if minHNm <= 0 {
		return &ValidationError{
			Field: "min_h_nm",
			Message: fmt.Sprintf(
				"最小间距必须为正，实际 min_h_nm=%.6g", minHNm),
		}
	}
	return nil
}

func (p Params) Validate() error {
	if err := validateRadius(p.RadiusNm); err != nil {
		return bindNaNParam(err)
	}
	if err := validateHamaker(p.HamakerJ); err != nil {
		return bindNaNParam(err)
	}
	if err := validateIonic(p.IonicMolar); err != nil {
		return bindNaNParam(err)
	}
	if err := validateTemperature(p.TempK); err != nil {
		return bindNaNParam(err)
	}
	if err := validateMinH(p.MinHNm); err != nil {
		return bindNaNParam(err)
	}
	return nil
}

func CheckSeparation(hNm, minHNm float64) error {
	if hNm <= 0 {
		return &ValidationError{
			Field: "h_nm",
			Message: fmt.Sprintf(
				"表面间距必须为正，实际 h_nm=%.6g", hNm),
		}
	}
	lo := minHNm
	if lo <= 0 {
		lo = DefaultMinHNm
	}
	if hNm < lo {
		return &ValidationError{
			Field: "h_nm",
			Message: fmt.Sprintf(
				"间距 %.6g nm 小于最小截断 %.6g nm，V_vdW 在未截断区域发散；请给出更大的间距",
				hNm, lo),
		}
	}
	return nil
}
