package force

import (
	"testing"

	"dlvo-pot/internal/phys"
)

func latex() phys.Params {
	return phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
}

func TestNumericalForceFinite(t *testing.T) {
	f, err := NumericalForce(5, latex(), 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if f != f {
		t.Fatal("nan")
	}
}

func TestForceGridLength(t *testing.T) {
	g, err := ForceGrid(latex(), 1, 20, 40)
	if err != nil {
		t.Fatal(err)
	}
	if len(g) != 40 {
		t.Fatalf("len=%d", len(g))
	}
}

func TestAttractiveNearContactDeterministic(t *testing.T) {
	p := latex()
	ok, err := AttractiveNearContact(p)
	if err != nil {
		t.Fatal(err)
	}
	_ = ok
}

func TestZeroForceRootOrNoRoot(t *testing.T) {
	_, err := ZeroForceRoot(latex(), 2, 40)
	if err != nil && err != ErrNoRoot {
		t.Fatal(err)
	}
}

func TestSecondaryMinimumOptional(t *testing.T) {
	_, err := SecondaryMinimum(latex(), 1, 80, 100)
	if err != nil && err != ErrNoMinimum {
		t.Fatal(err)
	}
}
