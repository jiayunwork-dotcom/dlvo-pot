package webapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/phys"
)

// vRequest 是 POST /api/v 的请求体。
//
// 除 temperature_k 与 min_h_nm 外全部必填；缺字段直接 400。
// 用指针类型区分“未提供”与“提供了 0”。
type vRequest struct {
	RadiusNm    *float64 `json:"radius_nm"`
	PsiV        *float64 `json:"psi_v"`
	HamakerJ    *float64 `json:"hamaker_j"`
	IonicMolar  *float64 `json:"ionic_molar"`
	TemperatureK *float64 `json:"temperature_k"`
	HNm         *float64 `json:"h_nm"`
	MinHNm      *float64 `json:"min_h_nm"`
}

// curveRequest 是 POST /api/curve 与 POST /api/check 的请求体。
type curveRequest struct {
	RadiusNm    *float64 `json:"radius_nm"`
	PsiV        *float64 `json:"psi_v"`
	HamakerJ    *float64 `json:"hamaker_j"`
	IonicMolar  *float64 `json:"ionic_molar"`
	TemperatureK *float64 `json:"temperature_k"`
	HMinNm      *float64 `json:"h_min_nm"`
	HMaxNm      *float64 `json:"h_max_nm"`
	Points      *int     `json:"points"`
	MinHNm      *float64 `json:"min_h_nm"`
}

// parseJSON 读取并解析请求体。非法 JSON 返回 400 错误。
func parseJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "读取请求体失败: "+err.Error())
		return err
	}
	if len(body) == 0 {
		writeError(w, http.StatusBadRequest, "请求体为空，需要 JSON 对象")
		return fmt.Errorf("empty body")
	}
	if err := json.Unmarshal(body, dst); err != nil {
		writeError(w, http.StatusBadRequest, "JSON 解析失败: "+err.Error())
		return err
	}
	return nil
}

// buildParams 从请求指针字段构造 phys.Params，并套用默认值。
func buildParams(v *vRequest) phys.Params {
	p := phys.Params{TempK: phys.DefaultTemperature}
	if v.RadiusNm != nil {
		p.RadiusNm = *v.RadiusNm
	}
	if v.PsiV != nil {
		p.PsiV = *v.PsiV
	}
	if v.HamakerJ != nil {
		p.HamakerJ = *v.HamakerJ
	}
	if v.IonicMolar != nil {
		p.IonicMolar = *v.IonicMolar
	}
	if v.TemperatureK != nil && *v.TemperatureK > 0 {
		p.TempK = *v.TemperatureK
	}
	if v.MinHNm != nil {
		p.MinHNm = *v.MinHNm
	}
	p.SetDefaults()
	return p
}

// requireV 检查 /api/v 的必填字段，缺任何一个是 400。
func requireV(v *vRequest) error {
	if err := requireBase(v); err != nil {
		return err
	}
	if v.HNm == nil {
		return fmt.Errorf("缺少必填字段 h_nm")
	}
	return nil
}

// requireBase 检查两种请求共享的必填字段。
func requireBase(v *vRequest) error {
	if v.RadiusNm == nil {
		return fmt.Errorf("缺少必填字段 radius_nm")
	}
	if v.HamakerJ == nil {
		return fmt.Errorf("缺少必填字段 hamaker_j")
	}
	if v.IonicMolar == nil {
		return fmt.Errorf("缺少必填字段 ionic_molar")
	}
	return nil
}

// parseCurve 把 curveRequest 转成参数 + 网格。
// h_min/h_max/points 均未提供时套用 phys.HGridBounds 的默认区间。
func parseCurve(v *curveRequest) (phys.Params, barrier.Grid, error) {
	req := &vRequest{
		RadiusNm:     v.RadiusNm,
		PsiV:         v.PsiV,
		HamakerJ:     v.HamakerJ,
		IonicMolar:   v.IonicMolar,
		TemperatureK: v.TemperatureK,
		MinHNm:       v.MinHNm,
	}
	p := buildParams(req)
	if err := requireBase(req); err != nil {
		return p, barrier.Grid{}, err
	}

	hMin, hMax, points := 0.0, 0.0, 0
	if v.HMinNm != nil {
		hMin = *v.HMinNm
	} else {
		dm, err := phys.DebyeLengthNm(p)
		if err != nil {
			return p, barrier.Grid{}, err
		}
		hMin = phys.ResolveMinHNm(p.MinHNm)
		byDebye := 8 * dm
		hMax = byDebye
		if 10*p.RadiusNm > hMax {
			hMax = 10 * p.RadiusNm
		}
		if hMax <= 10*hMin {
			hMax = 10 * hMin
		}
	}
	if v.HMaxNm != nil {
		hMax = *v.HMaxNm
	}
	if v.Points != nil {
		points = *v.Points
	} else {
		points = 300
	}
	g, err := barrier.NewGrid(hMin, hMax, points)
	if err != nil {
		return p, barrier.Grid{}, err
	}
	return p, g, nil
}
