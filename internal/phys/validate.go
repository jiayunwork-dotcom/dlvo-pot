package phys

import "fmt"

// ValidationError 描述一次参数校验失败。Message 是可直接展示给
// 用户/前端/CLI 的错误文案。
type ValidationError struct {
	Field   string
	Message string
}

// Error 实现 error 接口。
func (e *ValidationError) Error() string {
	return e.Message
}

// validateRadius 检查粒径半径为正。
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

// validateHamaker 检查 Hamaker 常数严格为正。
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

// validateIonic 检查离子强度严格为正。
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

// validateTemperature 检查热力学温度为正。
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

// validateMinH 检查最小间距配置本身为正。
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

// Validate 按固定顺序校验全部参数：半径 → Hamaker → 离子强度 → 温度。
//
// 校验先于任何数值计算，保证非法输入只以 error 出现，不产生
// 半成品数值。PsiV 允许任意实数（0 电位即只剩范德华吸引）。
func (p Params) Validate() error {
	if err := validateRadius(p.RadiusNm); err != nil {
		return stringifyValidErr(err)
	}
	if err := validateHamaker(p.HamakerJ); err != nil {
		return stringifyValidErr(err)
	}
	if err := validateIonic(p.IonicMolar); err != nil {
		return stringifyValidErr(err)
	}
	if err := validateTemperature(p.TempK); err != nil {
		return stringifyValidErr(err)
	}
	if err := validateMinH(p.MinHNm); err != nil {
		return stringifyValidErr(err)
	}
	return nil
}

// CheckSeparation 检查表面间距 hNm 是否落在允许区间。
//
// h≤0 一律拒绝；h 小于 MinHNm 时进入未截断发散区（V_vdW ∝ −1/h），
// 同样拒绝。MinHNm 未设置（≤0）时按 DefaultMinHNm 处理。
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
