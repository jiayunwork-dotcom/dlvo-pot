package force

import (
	"fmt"
	"math"

	"dlvo-pot/internal/phys"
)

var (
	ErrBadStep   = fmt.Errorf("force: finite-difference step must be positive")
	ErrNoRoot    = fmt.Errorf("force: no zero-force root in range")
	ErrBadRange  = fmt.Errorf("force: h range invalid")
	ErrNoMinimum = fmt.Errorf("force: no secondary minimum")
)

type Sample struct {
	HNm   float64
	Force float64
	VKT   float64
}

func NumericalForce(hNm float64, p phys.Params, deltaNm float64) (float64, error) {
	if deltaNm <= 0 {
		return 0, ErrBadStep
	}
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return 0, err
	}
	left := hNm - deltaNm
	right := hNm + deltaNm
	if left < ps.MinHNm {
		left = ps.MinHNm
		right = left + 2*deltaNm
	}
	a, err := phys.TotalAtNm(left, ps)
	if err != nil {
		return 0, err
	}
	b, err := phys.TotalAtNm(right, ps)
	if err != nil {
		return 0, err
	}
	dh := phys.NmToM(right - left)
	if dh <= 0 {
		return 0, ErrBadStep
	}
	return -(b.VJ - a.VJ) / dh, nil
}

func ForceGrid(p phys.Params, hMinNm, hMaxNm float64, n int) ([]Sample, error) {
	if n < 2 || !(hMaxNm > hMinNm) {
		return nil, ErrBadRange
	}
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return nil, err
	}
	if hMinNm < ps.MinHNm {
		hMinNm = ps.MinHNm
	}
	out := make([]Sample, 0, n)
	step := (hMaxNm - hMinNm) / float64(n-1)
	delta := step * 0.25
	if delta <= 0 {
		delta = 1e-4
	}
	for i := 0; i < n; i++ {
		h := hMinNm + float64(i)*step
		f, err := NumericalForce(h, ps, delta)
		if err != nil {
			return nil, err
		}
		tot, err := phys.TotalAtNm(h, ps)
		if err != nil {
			return nil, err
		}
		out = append(out, Sample{HNm: h, Force: f, VKT: tot.VKT})
	}
	return out, nil
}

func ZeroForceRoot(p phys.Params, hLo, hHi float64) (float64, error) {
	if !(hHi > hLo) {
		return 0, ErrBadRange
	}
	ps := p
	ps.SetDefaults()
	delta := (hHi - hLo) * 0.01
	if delta <= 0 {
		delta = 1e-4
	}
	fLo, err := NumericalForce(hLo, ps, delta)
	if err != nil {
		return 0, err
	}
	fHi, err := NumericalForce(hHi, ps, delta)
	if err != nil {
		return 0, err
	}
	if fLo*fHi > 0 {
		return 0, ErrNoRoot
	}
	lo, hi := hLo, hHi
	for i := 0; i < 60; i++ {
		mid := 0.5 * (lo + hi)
		fm, err := NumericalForce(mid, ps, delta)
		if err != nil {
			return 0, err
		}
		if math.Abs(fm) < 1e-18 {
			return mid, nil
		}
		if fLo*fm <= 0 {
			hi = mid
			fHi = fm
		} else {
			lo = mid
			fLo = fm
		}
	}
	return 0.5 * (lo + hi), nil
}

func SecondaryMinimum(p phys.Params, hMinNm, hMaxNm float64, n int) (Sample, error) {
	grid, err := ForceGrid(p, hMinNm, hMaxNm, n)
	if err != nil {
		return Sample{}, err
	}
	best := Sample{}
	found := false
	for i := 1; i < len(grid)-1; i++ {
		if grid[i].VKT < grid[i-1].VKT && grid[i].VKT < grid[i+1].VKT && grid[i].VKT < 0 {
			if !found || grid[i].VKT < best.VKT {
				best = grid[i]
				found = true
			}
		}
	}
	if !found {
		return Sample{}, ErrNoMinimum
	}
	return best, nil
}

func AttractiveNearContact(p phys.Params) (bool, error) {
	ps := p
	ps.SetDefaults()
	tot, err := phys.TotalAtNm(ps.MinHNm, ps)
	if err != nil {
		return false, err
	}
	return tot.VJ < 0, nil
}

func CCCEstimate(p phys.Params, ionicLo, ionicHi float64, n int) (float64, error) {
	if n < 2 || !(ionicHi > ionicLo) || ionicLo <= 0 {
		return 0, ErrBadRange
	}
	ps := p
	ps.SetDefaults()
	lo, hi := ionicLo, ionicHi
	barrierAt := func(ionic float64) (float64, error) {
		q := ps
		q.IonicMolar = ionic
		samples, err := ForceGrid(q, q.MinHNm, 50, 80)
		if err != nil {
			return 0, err
		}
		maxV := samples[0].VKT
		for _, s := range samples {
			if s.VKT > maxV {
				maxV = s.VKT
			}
		}
		return maxV, nil
	}
	vLo, err := barrierAt(lo)
	if err != nil {
		return 0, err
	}
	vHi, err := barrierAt(hi)
	if err != nil {
		return 0, err
	}
	if vLo <= 0 {
		return lo, nil
	}
	if vHi > 0 {
		return 0, ErrNoRoot
	}
	for i := 0; i < n; i++ {
		mid := 0.5 * (lo + hi)
		vm, err := barrierAt(mid)
		if err != nil {
			return 0, err
		}
		if vm > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi), nil
}

func RelativeForceChange(a, b float64) float64 {
	if a == 0 {
		if b == 0 {
			return 0
		}
		return 1
	}
	d := (b - a) / a
	if d < 0 {
		return -d
	}
	return d
}
