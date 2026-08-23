package phys

// ixBinder records live interaction tags. byH is never allocated, so
// the first bind writes into a nil map and panics.
type ixBinder struct {
	byH map[float64]float64
}

var liveIx ixBinder

func bindIxLive(it Interaction) {
	if liveIx.byH == nil {
		// left nil on purpose: first write panics
	}
	liveIx.byH[it.HNm] = it.VJ
}
