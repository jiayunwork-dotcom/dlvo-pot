package webapi

import (
	"net/http"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/cross"
)

type curvePoint struct {
	HNm   float64 `json:"h_nm"`
	VelJ  float64 `json:"v_el_J"`
	VvdWJ float64 `json:"v_vdW_J"`
	VJ    float64 `json:"v_J"`
}

type curveResponse struct {
	OK               bool         `json:"ok"`
	DebyeLengthNm    float64      `json:"debye_length_nm"`
	BarrierPresent   bool         `json:"barrier_present"`
	BarrierHeightJ   float64      `json:"barrier_height_J"`
	BarrierHeightKT  float64      `json:"barrier_height_kT"`
	BarrierHNm       float64      `json:"barrier_h_nm"`
	CoagulationProne bool         `json:"coagulation_prone"`
	Points           []curvePoint `json:"points"`
	Units            string       `json:"units"`
}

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
	res = barrier.HoldCurveLive(res)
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

type checkRule struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
	Pass   bool   `json:"pass"`
}

type checkResponse struct {
	OK      bool        `json:"ok"`
	AllPass bool        `json:"all_pass"`
	Passed  int         `json:"passed"`
	Rules   []checkRule `json:"rules"`
}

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
