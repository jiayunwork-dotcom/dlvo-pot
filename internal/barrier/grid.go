package barrier

import (
	"fmt"
	"math"
)

const (
	MaxPoints = 2000
	MinPoints = 2
)

type Grid struct {
	HMinNm float64
	HMaxNm float64
	Points int
	Log    bool
}

func NewGrid(hMinNm, hMaxNm float64, points int) (Grid, error) {
	return newGrid(hMinNm, hMaxNm, points, false)
}

func NewLogGrid(hMinNm, hMaxNm float64, points int) (Grid, error) {
	return newGrid(hMinNm, hMaxNm, points, true)
}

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

func (g Grid) Span() float64 {
	return g.HMaxNm - g.HMinNm
}

func (g Grid) StepNm() float64 {
	if g.Points <= 1 || g.Log {
		return 0
	}
	return g.Span() / float64(g.Points-1)
}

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

func (g Grid) Contains(hNm float64) bool {
	return hNm >= g.HMinNm-math.SmallestNonzeroFloat64 &&
		hNm <= g.HMaxNm+math.SmallestNonzeroFloat64
}
