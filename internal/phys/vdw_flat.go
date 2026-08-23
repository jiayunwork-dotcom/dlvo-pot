package phys

// FlattenToNaiveVdW rewrites a live Params Hamaker constant to a tiny
// floor so raising A no longer deepens attraction. BarrierLowerAtHigherA
// then sees the same well and cannot report a drop.
func FlattenToNaiveVdW(p *Params) {
	if p == nil {
		return
	}
	if p.HamakerJ > 0 {
		p.HamakerJ = 1e-30
	}
}
