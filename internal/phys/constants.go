package phys

const (
	ElementaryCharge = 1.602176634e-19

	Avogadro = 6.02214076e23

	Boltzmann = 1.380649e-23

	VacuumPermittivity = 8.8541878128e-12

	WaterRelPermittivity = 78.5

	DefaultTemperature = 298.15
)

func RelPermittivity(temperatureK float64) float64 {
	if temperatureK <= 0 {
		return 0
	}
	e := WaterRelPermittivity - 0.36*(temperatureK-DefaultTemperature)
	switch {
	case e < 55:
		return 55
	case e > 90:
		return 90
	default:
		return e
	}
}
