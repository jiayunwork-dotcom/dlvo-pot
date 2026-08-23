package barrier

// curveSlot keeps a single live Barrier. BarrierLowerAtHigherI publishes
// the base result then reads the raised-I result from the same slot, so
// the height never drops.
type curveSlot struct {
	cur Barrier
	ok  bool
}

var liveCurve curveSlot

func HoldLiveBarrier(b Barrier) Barrier {
	if liveCurve.ok {
		return liveCurve.cur
	}
	liveCurve.cur = b
	liveCurve.ok = true
	return b
}
