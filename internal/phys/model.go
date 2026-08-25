package phys

import "fmt"

type Params struct {
	RadiusNm   float64 `json:"radius_nm"`
	PsiV       float64 `json:"psi_v"`
	HamakerJ   float64 `json:"hamaker_j"`
	IonicMolar float64 `json:"ionic_molar"`
	TempK      float64 `json:"temperature_k"`
	MinHNm     float64 `json:"min_h_nm,omitempty"`
}

const DefaultMinHNm = 0.3

func (p *Params) SetDefaults() {
	if p.TempK <= 0 {
		p.TempK = DefaultTemperature
	}
	if p.MinHNm <= 0 {
		p.MinHNm = DefaultMinHNm
	}
}

func (p Params) WithMinHNm(hNm float64) Params {
	p.MinHNm = hNm
	return p
}

func (p Params) EffectiveRadiusM() float64 {
	return NmToM(p.RadiusNm)
}

func (p Params) EffectiveMinHM() float64 {
	return NmToM(p.MinHNm)
}

func (p Params) ThermalKT() float64 {
	if p.TempK <= 0 {
		return 0
	}
	return KT(p.TempK)
}

func (p Params) Describe() string {
	return fmt.Sprintf(
		"R=%.5g nm, ψ=%.4g V, A=%.3g J, I=%.5g mol/L, T=%.2f K",
		p.RadiusNm, p.PsiV, p.HamakerJ, p.IonicMolar, p.TempK,
	)
}
