package phys

// 物理与数值常量（CODATA 2018）。
//
// 静电排斥与 Debye 参数共用这一组常量，保证 κ 和两势能之间
// 不存在单位换算上的不一致。
const (
	// ElementaryCharge 是元电荷，单位 C。
	ElementaryCharge = 1.602176634e-19

	// Avogadro 是阿伏伽德罗常数，单位 1/mol。
	Avogadro = 6.02214076e23

	// Boltzmann 是玻尔兹曼常数，单位 J/K。
	Boltzmann = 1.380649e-23

	// VacuumPermittivity 是真空介电常数，单位 F/m。
	VacuumPermittivity = 8.8541878128e-12

	// WaterRelPermittivity 是 25°C 下水的相对介电常数。
	WaterRelPermittivity = 78.5

	// DefaultTemperature 是默认热力学温度，单位 K。
	DefaultTemperature = 298.15
)

// RelPermittivity 返回水在给定温度下的相对介电常数。
//
// 25°C 以下直接使用 78.5；温度偏离较大时按线性经验斜率
// −0.36/K 校正，仍保持在物理合理范围（55~90）内。
// 参数 temperatureK 必须大于 0，否则返回 0。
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
