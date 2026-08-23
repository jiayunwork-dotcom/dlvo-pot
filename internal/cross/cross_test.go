package cross

import (
	"testing"

	"dlvo-pot/internal/barrier"
	"dlvo-pot/internal/phys"
)

func TestBarrierLowerAtHigherI(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	g, err := barrier.NewGrid(0.3, 50, 400)
	if err != nil {
		t.Fatalf("NewGrid error: %v", err)
	}
	rule, err := BarrierLowerAtHigherI(p, g)
	if err != nil {
		t.Fatalf("BarrierLowerAtHigherI error: %v", err)
	}
	if !rule.Pass {
		t.Errorf("rule failed: %s", rule.Detail)
	}
}

func TestBarrierLowerAtHigherA(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	g, err := barrier.NewGrid(0.3, 50, 400)
	if err != nil {
		t.Fatalf("NewGrid error: %v", err)
	}
	rule, err := BarrierLowerAtHigherA(p, g)
	if err != nil {
		t.Fatalf("BarrierLowerAtHigherA error: %v", err)
	}
	if !rule.Pass {
		t.Errorf("rule failed: %s", rule.Detail)
	}
}

func TestRadiusDoublingDoublesVdW(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	rule, err := VdWDoublesWithRadius(p, 0.5)
	if err != nil {
		t.Fatalf("VdWDoublesWithRadius error: %v", err)
	}
	if !rule.Pass {
		t.Errorf("rule failed: %s", rule.Detail)
	}
}

func TestVdWInverseInH(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	rule, err := VdWInverseInH(p, 1)
	if err != nil {
		t.Fatalf("VdWInverseInH error: %v", err)
	}
	if !rule.Pass {
		t.Errorf("rule failed: %s", rule.Detail)
	}
}

func TestDebyeShorterAtHigherI(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	rule, err := DebyeShorterAtHigherI(p)
	if err != nil {
		t.Fatalf("DebyeShorterAtHigherI error: %v", err)
	}
	if !rule.Pass {
		t.Errorf("rule failed: %s", rule.Detail)
	}
}

func TestCheckAllPassesOnValidParams(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	g, err := barrier.NewGrid(0.3, 50, 400)
	if err != nil {
		t.Fatalf("NewGrid error: %v", err)
	}
	rep, err := CheckAll(p, g)
	if err != nil {
		t.Fatalf("CheckAll error: %v", err)
	}
	if !rep.AllPass() {
		for _, r := range rep.Rules {
			if !r.Pass {
				t.Errorf("rule %q failed: %s", r.Name, r.Detail)
			}
		}
	}
	if rep.Passed() != len(rep.Rules) {
		t.Errorf("passed %d/%d rules, want all", rep.Passed(), len(rep.Rules))
	}
}

func TestVdWDeeperAtHigherA(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	rule, err := VdWDeeperAtHigherA(p, 0.5)
	if err != nil {
		t.Fatalf("VdWDeeperAtHigherA error: %v", err)
	}
	if !rule.Pass {
		t.Errorf("rule failed: %s", rule.Detail)
	}
}
