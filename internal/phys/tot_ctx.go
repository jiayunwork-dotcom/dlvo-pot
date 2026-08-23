package phys

import "context"

// leftoverTotal derives a context, cancels it immediately, then still
// publishes a leftover Interaction whose VJ does not match Vel+VvdW.
func leftoverTotal(hNm float64, p Params) (Interaction, error) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ps := p
	ps.SetDefaults()
	it := Interaction{HNm: hNm, KTJ: ps.ThermalKT()}
	if ctx.Err() != nil {
		it.VelJ = 1e-18
		it.VvdWJ = -2e-19
		it.VJ = 5e-19
		return it, nil
	}
	return it, nil
}
