package phys

import (
	"math"
	"testing"
)

// latex returns the low-salt latex baseline shared by several tests.
func latex() Params {
	return Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
}

func TestDebyeLengthInverseSqrtI(t *testing.T) {
	base := latex()
	d0, err := DebyeLengthNm(base)
	if err != nil {
		t.Fatalf("DebyeLengthNm(base) error: %v", err)
	}
	raised := base
	raised.IonicMolar = base.IonicMolar * 100
	d1, err := DebyeLengthNm(raised)
	if err != nil {
		t.Fatalf("DebyeLengthNm(raised) error: %v", err)
	}
	// Debye length is proportional to 1/sqrt(I); at 100x ionic
	// strength it must shrink by exactly 10x.
	want := d0 / 10
	if math.Abs(d1-want) > 1e-6*d0 {
		t.Errorf("DebyeLengthNm at I*100 = %g nm, want %g nm (1/sqrt scaling)", d1, want)
	}
	if d1 >= d0 {
		t.Errorf("DebyeLengthNm raised I should be shorter: got %g, base %g", d1, d0)
	}
}

func TestValidateRejectsNonPositive(t *testing.T) {
	cases := []struct {
		name string
		p    Params
	}{
		{"negative radius", Params{RadiusNm: -5, PsiV: 0.05, HamakerJ: 1e-20, IonicMolar: 0.001, TempK: 298.15, MinHNm: 0.3}},
		{"zero radius", Params{RadiusNm: 0, PsiV: 0.05, HamakerJ: 1e-20, IonicMolar: 0.001, TempK: 298.15, MinHNm: 0.3}},
		{"zero ionic strength", Params{RadiusNm: 50, PsiV: 0.05, HamakerJ: 1e-20, IonicMolar: 0, TempK: 298.15, MinHNm: 0.3}},
		{"negative ionic strength", Params{RadiusNm: 50, PsiV: 0.05, HamakerJ: 1e-20, IonicMolar: -0.5, TempK: 298.15, MinHNm: 0.3}},
		{"zero hamaker", Params{RadiusNm: 50, PsiV: 0.05, HamakerJ: 0, IonicMolar: 0.001, TempK: 298.15, MinHNm: 0.3}},
		{"negative hamaker", Params{RadiusNm: 50, PsiV: 0.05, HamakerJ: -1e-20, IonicMolar: 0.001, TempK: 298.15, MinHNm: 0.3}},
		{"zero temperature", Params{RadiusNm: 50, PsiV: 0.05, HamakerJ: 1e-20, IonicMolar: 0.001, TempK: 0, MinHNm: 0.3}},
	}
	for _, c := range cases {
		if err := c.p.Validate(); err == nil {
			t.Errorf("%s: Validate() returned nil, want error", c.name)
		}
	}
}

func TestTotalAtNmZeroSeparation(t *testing.T) {
	p := latex()
	if _, err := TotalAtNm(0, p); err == nil {
		t.Error("TotalAtNm(h=0) returned nil error, want error")
	}
	if _, err := TotalAtNm(-3, p); err == nil {
		t.Error("TotalAtNm(h=-3) returned nil error, want error")
	}
	// Below the min-separation cutoff the vdW term is divergent;
	// it must be rejected rather than silently truncated.
	if _, err := TotalAtNm(0.2, p); err == nil {
		t.Error("TotalAtNm(h=0.2 < min 0.3) returned nil error, want divergence error")
	}
}

func TestVdWInverseH(t *testing.T) {
	p := latex()
	v1, err := VdWAtNm(4, p)
	if err != nil {
		t.Fatalf("VdWAtNm(4) error: %v", err)
	}
	v2, err := VdWAtNm(8, p)
	if err != nil {
		t.Fatalf("VdWAtNm(8) error: %v", err)
	}
	if v1 >= 0 || v2 >= 0 {
		t.Fatalf("vdW must be attractive: v1=%g, v2=%g", v1, v2)
	}
	ratio := v2 / v1 // both negative; expect ~0.5
	if math.Abs(ratio-0.5) > 1e-9 {
		t.Errorf("|V_vdW| at 2h / at h = %g, want 0.5 (inverse-h law)", ratio)
	}
}

func TestVdWDoublesWithRadius(t *testing.T) {
	p := latex()
	vSmall, err := VdWAtNm(4, p)
	if err != nil {
		t.Fatalf("VdWAtNm base error: %v", err)
	}
	big := p
	big.RadiusNm = p.RadiusNm * 2
	vBig, err := VdWAtNm(4, big)
	if err != nil {
		t.Fatalf("VdWAtNm doubled error: %v", err)
	}
	ratio := vBig / vSmall // expect 2
	if math.Abs(ratio-2) > 1e-9 {
		t.Errorf("|V_vdW| with R*2 / with R = %g, want 2", ratio)
	}
}

func TestVElectricPositiveAndDecaying(t *testing.T) {
	p := latex()
	hPrev := math.Inf(1)
	for _, h := range []float64{0.5, 1, 2, 5, 10, 25} {
		it, err := TotalAtNm(h, p)
		if err != nil {
			t.Fatalf("TotalAtNm(%g) error: %v", h, err)
		}
		if it.VelJ <= 0 {
			t.Errorf("V_el at h=%g = %g, want positive (like-charge repulsion)", h, it.VelJ)
		}
		if it.VelJ >= hPrev {
			t.Errorf("V_el at h=%g = %g, should decay from previous %g", h, it.VelJ, hPrev)
		}
		hPrev = it.VelJ
	}
}

func TestTotalSumConsistent(t *testing.T) {
	p := latex()
	for _, h := range []float64{0.5, 2, 8} {
		it, err := TotalAtNm(h, p)
		if err != nil {
			t.Fatalf("TotalAtNm(%g) error: %v", h, err)
		}
		sum := it.VelJ + it.VvdWJ
		if math.Abs(sum-it.VJ) > 1e-9*math.Abs(it.VJ+1e-300) {
			t.Errorf("V at h=%g = %g, want V_el+V_vdW = %g", h, it.VJ, sum)
		}
		if it.KTJ <= 0 {
			t.Errorf("kT at h=%g = %g, want positive", h, it.KTJ)
		}
	}
}

func TestNearFieldVdWDominates(t *testing.T) {
	// High salt, low potential, large Hamaker: the electric double
	// layer is crushed, so near contact the total energy is pulled
	// down by the vdW term and stays negative.
	p := Params{
		RadiusNm:   100,
		PsiV:       0.02,
		HamakerJ:   5e-20,
		IonicMolar: 0.1,
		TempK:      298.15,
	}
	it, err := TotalAtNm(0.5, p)
	if err != nil {
		t.Fatalf("TotalAtNm(0.5) error: %v", err)
	}
	// At very close approach the vdW term should be the dominant
	// contribution to the total energy (deep attraction well).
	if it.VJ >= 0 {
		t.Errorf("V at h=0.5 = %g, want negative (vdW dominant near contact)", it.VJ)
	}
	if -it.VvdWJ <= it.VelJ {
		t.Errorf("at h=0.5: |V_vdW|=%g should exceed V_el=%g", it.VvdWJ, it.VelJ)
	}
}
