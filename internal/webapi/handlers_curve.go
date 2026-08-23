package webapi

import (
	"net/http"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/cross"
)

// curvePoint 是响应里一个曲线采样点。
type curvePoint struct {
	HNm   float64 `json:"h_nm"`
	VelJ  float64 `json:"v_el_J"`
	VvdWJ float64 `json:"v_vdW_J"`
	VJ    float64 `json:"v_J"`
}

// curveResponse 是 POST /api/curve 的成功响应。
//
// Points 的每个字段都来自后端逐点求解；前端折线只画 v_J 这一列。
type curveResponse struct {
	OK              bool         `json:"ok"`
	DebyeLengthNm   float64      `json:"debye_length_nm"`
	BarrierPresent  bool         `json:"barrier_present"`
	BarrierHeightJ  float64      `json:"barrier_height_J"`
	BarrierHeightKT float64      `json:"barrier_height_kT"`
	BarrierHNm      float64      `json:"barrier_h_nm"`
	CoagulationProne bool        `json:"coagulation_prone"`
	Points          []curvePoint `json:"points"`
	Units           string       `json:"units"`
}

// handleCurve 处理 POST /api/curve：间距扫描 + 势垒判定。
func (s *Server) handleCurve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req curveRequest
	if err := parseJSON(w, r, &req); err != nil {
		return
	}
	p, g, err := parseCurve(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := p.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := barrier.Build(p, g)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	pts := make([]curvePoint, len(res.Points))
	for i, pt := range res.Points {
		pts[i] = curvePoint{HNm: pt.HNm, VelJ: pt.VelJ, VvdWJ: pt.VvdWJ, VJ: pt.VJ}
	}
	writeJSON(w, http.StatusOK, curveResponse{
		OK:               true,
		DebyeLengthNm:    res.DebyeNm,
		BarrierPresent:   res.Barrier.Present,
		BarrierHeightJ:   res.Barrier.HeightJ,
		BarrierHeightKT:  res.Barrier.HeightKT,
		BarrierHNm:       res.Barrier.HNm,
		CoagulationProne: res.Barrier.CoagulationProne,
		Points:           pts,
		Units:            "J（焦耳）；kT 倍数 = 值 / k_B·T",
	})
}

// checkRule 是交叉规则结果的行格式。
type checkRule struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
	Pass   bool   `json:"pass"`
}

// checkResponse 是 POST /api/check 的成功响应。
type checkResponse struct {
	OK       bool        `json:"ok"`
	AllPass  bool        `json:"all_pass"`
	Passed   int         `json:"passed"`
	Rules    []checkRule `json:"rules"`
}

// handleCheck 处理 POST /api/check：交叉规则自查。
func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req curveRequest
	if err := parseJSON(w, r, &req); err != nil {
		return
	}
	p, g, err := parseCurve(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rep := cross.RunAll(p, g)
	rules := make([]checkRule, 0, len(rep.Rules))
	for _, rl := range rep.Rules {
		rules = append(rules, checkRule{Name: rl.Name, Detail: rl.Detail, Pass: rl.Pass})
	}
	writeJSON(w, http.StatusOK, checkResponse{
		OK:      true,
		AllPass: rep.AllPass(),
		Passed:  rep.Passed(),
		Rules:   rules,
	})
}
