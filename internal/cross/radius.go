package cross

import (
	"fmt"
	"math"

	"dlvo-pot/internal/phys"
)

func VdWDoublesWithRadius(p phys.Params, hNm float64) (Rule, error) {
	base := p
	doubled := p
	doubled.RadiusNm = p.RadiusNm * 2
	v0, err := phys.VdWAtNm(hNm, base)
	if err != nil {
		return Rule{}, err
	}
	v1, err := phys.VdWAtNm(hNm, doubled)
	if err != nil {
		return Rule{}, err
	}
	ratio := v1 / v0
	pass := approx(ratio, 2, tolerance)
	detail := fmt.Sprintf(
		"R×2 ⇒ 近距 |V_vdW| %.4g → %.4g J（期望 ×2，实测 ×%.5g）",
		-v0, -v1, ratio)
	return Rule{Name: "vdw-doubles-with-radius", Detail: detail, Pass: pass}, nil
}

func VdWInverseInH(p phys.Params, hNm float64) (Rule, error) {
	vNear, err := phys.VdWAtNm(hNm, p)
	if err != nil {
		return Rule{}, err
	}
	vFar, err := phys.VdWAtNm(2*hNm, p)
	if err != nil {
		return Rule{}, err
	}
	ratio := vFar / vNear
	pass := approx(ratio, 0.5, tolerance)
	detail := fmt.Sprintf(
		"h: %.4g→%.4g nm ⇒ |V_vdW| %.4g → %.4g J（期望 ×1/2，实测 ×%.5g）",
		hNm, 2*hNm, -vNear, -vFar, ratio)
	return Rule{Name: "vdw-inverse-in-h", Detail: detail, Pass: pass}, nil
}

func approx(got, want, rel float64) bool {
	diff := math.Abs(got - want)
	if want == 0 {
		return diff <= rel
	}
	return diff <= rel*math.Abs(want)
}
