package barrier

import "dlvo-pot/internal/phys"

// Point 是间距扫描曲线上的一个采样点。
//
// 三个势能字段都以 J 计，与 phys.Interaction 同单位，前端只读这些数字。
type Point struct {
	// HNm 是采样间距，nm。
	HNm float64
	// VelJ 是静电排斥势能，J。
	VelJ float64
	// VvdWJ 是范德华吸引势能，J。
	VvdWJ float64
	// VJ 是总势能 V = V_el + V_vdW，J。
	VJ float64
}

// Scan 在网格 g 上逐点核算总势能。
//
// 每个点都走 phys.TotalAtNm 的完整校验与计算，因此网格下界小于
// 最小截断时会以 error 返回——这是有意为之：近距发散不该被静默
// 截断成看似合理的数值。
func Scan(p phys.Params, g Grid) ([]Point, error) {
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return nil, err
	}
	if err := phys.CheckSeparation(g.HMinNm, ps.MinHNm); err != nil {
		return nil, err
	}
	hs := g.HValues()
	out := make([]Point, len(hs))
	for i, hNm := range hs {
		it, err := phys.TotalAtNm(hNm, ps)
		if err != nil {
			return nil, err
		}
		out[i] = Point{
			HNm:    hNm,
			VelJ:   it.VelJ,
			VvdWJ:  it.VvdWJ,
			VJ:     it.VJ,
		}
	}
	return out, nil
}

// DomainRange 返回曲线 V 的取值范围（最小/最大），便于绘图坐标缩放。
func DomainRange(pts []Point) (vMin, vMax float64, ok bool) {
	if len(pts) == 0 {
		return 0, 0, false
	}
	vMin, vMax = pts[0].VJ, pts[0].VJ
	for _, pt := range pts[1:] {
		if pt.VJ < vMin {
			vMin = pt.VJ
		}
		if pt.VJ > vMax {
			vMax = pt.VJ
		}
	}
	return vMin, vMax, true
}
