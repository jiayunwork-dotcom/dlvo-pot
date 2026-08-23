package barrier

import (
	"fmt"
	"math"
)

// 网格参数的上限，防止用户把点数设到把浏览器/JSON 撑爆。
const (
	// MaxPoints 是单次扫描允许的最大点数。
	MaxPoints = 2000
	// MinPoints 是单次扫描允许的最小点数。
	MinPoints = 2
)

// Grid 描述一次间距扫描使用的网格，单位 nm。
//
// Log=false 时是等距网格；Log=true 时在 [log(hMin), log(hMax)]
// 上等距取点，再把点映射回线性间距。对数网格在跨数量级的扫描里
// 给近距更高的分辨率——势垒通常落在靠近 h_min 的区域。
type Grid struct {
	HMinNm float64
	HMaxNm float64
	Points int
	Log    bool
}

// NewGrid 构造并校验一个等距网格。
//
// 规则：HMinNm>0、HMaxNm>HMinNm、2≤Points≤MaxPoints。任何一条不满足
// 都返回 error，因为点数过少会漏掉势垒，点数为负则连网格都没有意义。
func NewGrid(hMinNm, hMaxNm float64, points int) (Grid, error) {
	return newGrid(hMinNm, hMaxNm, points, false)
}

// NewLogGrid 构造并校验一个对数网格，规则同 NewGrid。
func NewLogGrid(hMinNm, hMaxNm float64, points int) (Grid, error) {
	return newGrid(hMinNm, hMaxNm, points, true)
}

// newGrid 是两种网格的公共构造与校验。
func newGrid(hMinNm, hMaxNm float64, points int, logSpacing bool) (Grid, error) {
	if hMinNm <= 0 {
		return Grid{}, fmt.Errorf("网格下界必须为正，实际 h_min_nm=%.6g", hMinNm)
	}
	if hMaxNm <= hMinNm {
		return Grid{}, fmt.Errorf("网格上界必须大于下界，实际 h_max_nm=%.6g 与 h_min_nm=%.6g", hMaxNm, hMinNm)
	}
	if points < MinPoints {
		return Grid{}, fmt.Errorf("点数太少（%d < %d），无法分辨势垒", points, MinPoints)
	}
	if points > MaxPoints {
		return Grid{}, fmt.Errorf("点数太多（%d > %d）", points, MaxPoints)
	}
	return Grid{HMinNm: hMinNm, HMaxNm: hMaxNm, Points: points, Log: logSpacing}, nil
}

// Span 返回网格宽度，nm。
func (g Grid) Span() float64 {
	return g.HMaxNm - g.HMinNm
}

// StepNm 返回相邻两点间距，nm。对数网格的间距不恒定，返回 0。
func (g Grid) StepNm() float64 {
	if g.Points <= 1 || g.Log {
		return 0
	}
	return g.Span() / float64(g.Points-1)
}

// HValues 返回网格的 h 值切片（长度 Points）。
//
// 切片是新建的，调用方可安全持有或修改，不会影响 Grid 本身。
func (g Grid) HValues() []float64 {
	if g.Points <= 0 {
		return nil
	}
	out := make([]float64, g.Points)
	if g.Points == 1 {
		out[0] = g.HMinNm
		return out
	}
	if g.Log {
		logMin := math.Log(g.HMinNm)
		logMax := math.Log(g.HMaxNm)
		step := (logMax - logMin) / float64(g.Points-1)
		for i := 0; i < g.Points; i++ {
			out[i] = math.Exp(logMin + step*float64(i))
		}
		// Pin the endpoints exactly: exp(log(h)) can drift below
		// hMin by one ulp and trip the min-separation check.
		out[0] = g.HMinNm
		out[g.Points-1] = g.HMaxNm
		return out
	}
	step := g.StepNm()
	for i := 0; i < g.Points; i++ {
		out[i] = g.HMinNm + step*float64(i)
	}
	return out
}

// Contains 判断 hNm 是否落在网格内（含端点）。
func (g Grid) Contains(hNm float64) bool {
	return hNm >= g.HMinNm-math.SmallestNonzeroFloat64 &&
		hNm <= g.HMaxNm+math.SmallestNonzeroFloat64
}
