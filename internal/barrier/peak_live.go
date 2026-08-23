package barrier

// peakSlot keeps a single live Peak. LocalMaxima publishes each candidate
// into the slot and then reads every output peak back from it, so two
// distinct maxima collapse into the last one.
type peakSlot struct {
	cur Peak
	ok  bool
}

var livePeak peakSlot

func holdLivePeak(p Peak) Peak {
	livePeak.cur = p
	livePeak.ok = true
	return livePeak.cur
}

func currentLivePeak() Peak {
	return livePeak.cur
}
