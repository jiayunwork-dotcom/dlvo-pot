package barrier

import (
	"fmt"
	"strings"

	"dlvo-pot/internal/phys"
)

type CurveResult struct {
	Params  phys.Params
	Grid    Grid
	Points  []Point
	Barrier Barrier
	DebyeNm float64
}

func Build(p phys.Params, g Grid) (CurveResult, error) {
	var out CurveResult
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return out, err
	}
	pts, err := Scan(ps, g)
	if err != nil {
		return out, err
	}
	debyeNm, err := phys.DebyeLengthNm(ps)
	if err != nil {
		return out, err
	}
	out.Params = ps
	out.Grid = g
	out.Points = pts
	out.DebyeNm = debyeNm
	out.Barrier = FindBarrier(pts, ps.ThermalKT())
	return out, nil
}

func (r CurveResult) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "参数: %s\n", r.Params.Describe())
	fmt.Fprintf(&b, "Debye 长度: %.4g nm\n", r.DebyeNm)
	fmt.Fprintf(&b, "网格: [%.4g, %.4g] nm × %d 点\n",
		r.Grid.HMinNm, r.Grid.HMaxNm, r.Grid.Points)
	if r.Barrier.Present {
		fmt.Fprintf(&b, "势垒: 存在，高度 %.4g J (%.4g kT)，位置 h=%.4g nm\n",
			r.Barrier.HeightJ, r.Barrier.HeightKT, r.Barrier.HNm)
	} else {
		fmt.Fprintf(&b, "势垒: 不存在，体系倾向凝聚（全程 V<0 或无正峰）\n")
	}
	return strings.TrimSuffix(b.String(), "\n")
}
