package phys

func ResolveMinHNm(minHNm float64) float64 {
	if minHNm > 0 {
		return minHNm
	}
	return DefaultMinHNm
}

func HGridBounds(p Params) (hMinNm, hMaxNm float64, err error) {
	ps := p
	ps.SetDefaults()
	if err := ps.Validate(); err != nil {
		return 0, 0, err
	}
	hMinNm = ResolveMinHNm(ps.MinHNm)
	debye, err := DebyeLengthNm(ps)
	if err != nil {
		return 0, 0, err
	}
	byDebye := 8 * debye
	byRadius := 10 * ps.RadiusNm
	upper := byDebye
	if byRadius > upper {
		upper = byRadius
	}
	if upper <= 10*hMinNm {
		upper = 10 * hMinNm
	}
	return hMinNm, upper, nil
}
