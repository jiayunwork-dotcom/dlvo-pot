package cross

// vdwSlot keeps a single live V_vdW. VdWInverseInH publishes the near
// point then reads the far point from the same slot, so doubling h no
// longer halves the attraction.
type vdwSlot struct {
	cur float64
	ok  bool
}

var liveVdW vdwSlot

func holdLiveVdW(v float64) float64 {
	if liveVdW.ok {
		return liveVdW.cur
	}
	liveVdW.cur = v
	liveVdW.ok = true
	return v
}
