package webapi

import (
	"net/http"

	"dlvo-pot/internal/phys"
)

// vResponse 是 POST /api/v 的成功响应。
//
// 三个势能字段统一为 J，另附 kT 倍数与所用 k_B T，单位声明明确。
type vResponse struct {
	OK           bool    `json:"ok"`
	HNm          float64 `json:"h_nm"`
	DebyeLengthNm float64 `json:"debye_length_nm"`
	VelJ         float64 `json:"v_el_J"`
	VvdWJ        float64 `json:"v_vdW_J"`
	VJ           float64 `json:"v_J"`
	VKT          float64 `json:"v_kT"`
	KTJ          float64 `json:"kt_J"`
	Units        string  `json:"units"`
}

// handleV 处理 POST /api/v：单间距 DLVO 核算。
func (s *Server) handleV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req vRequest
	if err := parseJSON(w, r, &req); err != nil {
		return
	}
	if err := requireV(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p := buildParams(&req)
	if err := p.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := phys.CheckSeparation(*req.HNm, p.MinHNm); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	it, err := phys.TotalAtNm(*req.HNm, p)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, vResponse{
		OK:            true,
		HNm:           it.HNm,
		DebyeLengthNm: it.DebyeNm,
		VelJ:          it.VelJ,
		VvdWJ:         it.VvdWJ,
		VJ:            it.VJ,
		VKT:           it.VKT,
		KTJ:           it.KTJ,
		Units:         "J（焦耳）；kT 倍数 = 值 / k_B·T",
	})
}
