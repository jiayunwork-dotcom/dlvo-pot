package webapi

import (
	"net/http"

	"dlvo-pot/internal/phys"
)

// modelResponse 是 GET /api/model 的响应：描述本服务使用的模型、
// 单位约定与能力边界，供页面“关键约定”区块与外部调用方核对。
type modelResponse struct {
	OK               bool     `json:"ok"`
	Name             string   `json:"name"`
	Version          string   `json:"version"`
	Electrostatic    string   `json:"electrostatic_model"`
	VanDerWaals      string   `json:"van_der_waals_model"`
	Debye            string   `json:"debye_parameter"`
	Units            string   `json:"units"`
	Constants        []kv     `json:"constants"`
	Validation       []string `json:"validation_rules"`
	MinSeparationNm  float64  `json:"min_separation_nm"`
	WaterPermittivity float64 `json:"water_relative_permittivity"`
}

// kv 是一对名称/数值，用于常量表。
type kv struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// handleModel 处理 GET /api/model。
func (s *Server) handleModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 GET")
		return
	}
	writeJSON(w, http.StatusOK, modelResponse{
		OK:                true,
		Name:              "dlvo-pot",
		Version:           version,
		Electrostatic:     "Hogg–Healy–Fuerstenau 常数电位近似（等半径等电位双球）",
		VanDerWaals:       "等半径球闭合形式 V_vdW = −A R / (12 h)",
		Debye:             "κ = sqrt(2 e² N_A I / (ε ε0 k_B T))，1-1 电解质",
		Units:             "输入：半径 nm、电位 V、Hamaker J、离子强度 mol/L、温度 K；输出：势能 J 与 kT 倍数",
		Constants: []kv{
			{Name: "elementary_charge_C", Value: phys.ElementaryCharge},
			{Name: "avogadro_1_per_mol", Value: phys.Avogadro},
			{Name: "boltzmann_J_per_K", Value: phys.Boltzmann},
			{Name: "vacuum_permittivity_F_per_m", Value: phys.VacuumPermittivity},
		},
		Validation: []string{
			"h≤0、R≤0、I≤0、A≤0、T≤0 一律拒绝",
			"h 小于最小截断（0.3 nm）时范德华发散，拒绝",
			"势垒消失（全程 V<0 或无正峰）明确标凝聚倾向",
		},
		MinSeparationNm:   phys.DefaultMinHNm,
		WaterPermittivity: phys.WaterRelPermittivity,
	})
}
