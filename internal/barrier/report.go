package barrier

import (
	"fmt"
	"strings"

	"dlvo-pot/internal/phys"
)

// CurveResult 是一次完整扫描的输出，直接序列化给前端或 CLI。
type CurveResult struct {
	// Params 是本次扫描使用的参数。
	Params phys.Params
	// Grid 是使用的网格。
	Grid Grid
	// Points 是逐点势能，按 h 升序。
	Points []Point
	// Barrier 是势垒结论。
	Barrier Barrier
	// DebyeNm 是 Debye 长度，nm。
	DebyeNm float64
}

// Build 执行一次完整扫描并给出势垒结论。
//
// 任何一步失败（参数非法、网格下界小于截断、某点计算溢出）都返回
// error，不产生部分结果。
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

// Summary 返回一份文本摘要，供 CLI 与自检展示。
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
