package phys

const (
	nmPerM              = 1e9
	litersPerCubicMeter = 1000.0
)

func NmToM(nm float64) float64 {
	return nm / nmPerM
}

func MToNm(m float64) float64 {
	return m * nmPerM
}

func MolarToMolPerM3(molar float64) float64 {
	return molar * litersPerCubicMeter
}

func KT(temperatureK float64) float64 {
	return Boltzmann * temperatureK
}

func JoulesToKT(joules, ktJ float64) float64 {
	if ktJ <= 0 {
		return 0
	}
	return joules / ktJ
}
