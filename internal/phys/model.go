package phys

import "fmt"

// Params 描述一个胶体双球体系的计算参数。
//
// 输入单位的约定如下（README 与 API 文档同款）：
//
//	RadiusNm  粒径半径，nm
//	PsiV      表面电位，V
//	HamakerJ  Hamaker 常数，J
//	IonicMolar 离子强度，mol/L（1-1 电解质）
//	TempK     热力学温度，K
//	MinHNm    允许的最小表面间距，nm；小于它的请求按发散拒绝
//
// 零值 Params 没有意义，必须先填充再调用 Validate。
// JSON 字段名与 API 请求一致（snake_case），example/*.json 的 params
// 也直接解到本结构。
type Params struct {
	RadiusNm   float64 `json:"radius_nm"`
	PsiV       float64 `json:"psi_v"`
	HamakerJ   float64 `json:"hamaker_j"`
	IonicMolar float64 `json:"ionic_molar"`
	TempK      float64 `json:"temperature_k"`
	MinHNm     float64 `json:"min_h_nm,omitempty"`
}

// DefaultMinHNm 是未显式指定时采用的最小间距，单位 nm。
//
// V_vdW = −A R / (12 h) 在 h→0 时发散，HHF 项在该区域也失去物理意义，
// 因此所有请求 h < MinHNm 都按发散拒绝。默认取 0.3 nm，接近两个
// 水合表面的经典截断厚度。
const DefaultMinHNm = 0.3

// SetDefaults 用默认值补齐零字段：
//
//   - TempK ≤ 0 时取 DefaultTemperature；
//   - MinHNm ≤ 0 时取 DefaultMinHNm。
//
// RadiusNm、HamakerJ、IonicMolar、PsiV 不做默认，必须由调用方给出。
func (p *Params) SetDefaults() {
	if p.TempK <= 0 {
		p.TempK = DefaultTemperature
	}
	if p.MinHNm <= 0 {
		p.MinHNm = DefaultMinHNm
	}
}

// WithMinHNm 返回一个把最小间距设为 hNm 的参数副本。
func (p Params) WithMinHNm(hNm float64) Params {
	p.MinHNm = hNm
	return p
}

// EffectiveRadiusM 返回换算成米的粒径半径。调用前应先 Validate。
func (p Params) EffectiveRadiusM() float64 {
	return NmToM(p.RadiusNm)
}

// EffectiveMinHM 返回换算成米的最小间距。调用前应先 SetDefaults。
func (p Params) EffectiveMinHM() float64 {
	return NmToM(p.MinHNm)
}

// ThermalKT 返回当前温度下的热动能 k_B T，单位 J。
// TempK 非法时返回 0。
func (p Params) ThermalKT() float64 {
	if p.TempK <= 0 {
		return 0
	}
	return KT(p.TempK)
}

// Describe 返回参数的一句话描述，用于报告与日志。
func (p Params) Describe() string {
	return fmt.Sprintf(
		"R=%.5g nm, ψ=%.4g V, A=%.3g J, I=%.5g mol/L, T=%.2f K",
		p.RadiusNm, p.PsiV, p.HamakerJ, p.IonicMolar, p.TempK,
	)
}
