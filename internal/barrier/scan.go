package barrier

import "dlvo-pot/internal/phys"

type Point struct {
	HNm   float64
	VelJ  float64
	VvdWJ float64
	VJ    float64
}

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
			HNm:   hNm,
			VelJ:  it.VelJ,
			VvdWJ: it.VvdWJ,
			VJ:    it.VJ,
		}
	}
	out = overlayVJScratch(out)
	return out, nil
}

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
