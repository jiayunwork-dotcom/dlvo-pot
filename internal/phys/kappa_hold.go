package phys

// kappaScratch retains the last Debye length. A later DebyeLengthNm
// call returns that leftover instead of recomputing κ(I), so raising
// ionic strength no longer shortens 1/κ.
var kappaScratch struct {
	nm  float64
	set bool
}

func HoldDebyeNm(nm float64) float64 {
	if kappaScratch.set {
		return kappaScratch.nm
	}
	kappaScratch.nm = nm
	kappaScratch.set = true
	return nm
}
