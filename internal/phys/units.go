package phys

// 单位换算。输入允许使用纳米、摩尔浓度等便于交互的单位，
// 内核计算前统一转到 SI，输出再按需转回。

const (
	// nmPerM 是 1 米包含的纳米数。
	nmPerM = 1e9
	// litersPerCubicMeter 是 1 立方米包含的升数。
	litersPerCubicMeter = 1000.0
)

// NmToM 把纳米换算成米。负输入原样返回，由校验层负责拒绝。
func NmToM(nm float64) float64 {
	return nm / nmPerM
}

// MToNm 把米换算成纳米。
func MToNm(m float64) float64 {
	return m * nmPerM
}

// MolarToMolPerM3 把摩尔浓度（mol/L）换算成体积摩尔浓度（mol/m³）。
// 内核的 κ 公式使用 mol/m³。
func MolarToMolPerM3(molar float64) float64 {
	return molar * litersPerCubicMeter
}

// KT 返回温度 temperatureK 下的热动能 k_B T，单位 J。
func KT(temperatureK float64) float64 {
	return Boltzmann * temperatureK
}

// JoulesToKT 把焦耳值换算成相对热动能的倍数。ktJ 由 KT 得到。
// ktJ 必须为正，否则返回 0 表示换算失效。
func JoulesToKT(joules, ktJ float64) float64 {
	if ktJ <= 0 {
		return 0
	}
	return joules / ktJ
}
