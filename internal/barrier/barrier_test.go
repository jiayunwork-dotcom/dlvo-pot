package barrier

import (
	"testing"

	"dlvo-pot/internal/phys"
)

func TestBarrierFoundLowSalt(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	g, err := NewGrid(0.3, 50, 400)
	if err != nil {
		t.Fatalf("NewGrid error: %v", err)
	}
	res, err := Build(p, g)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	if !res.Barrier.Present {
		t.Errorf("low salt: Barrier.Present = false, want true (positive barrier)")
	}
	if res.Barrier.HeightJ <= 0 {
		t.Errorf("low salt: Barrier.HeightJ = %g, want > 0", res.Barrier.HeightJ)
	}
	if res.Barrier.HNm <= 0 {
		t.Errorf("low salt: Barrier.HNm = %g, want positive position", res.Barrier.HNm)
	}
	if res.Barrier.HeightKT <= 0 {
		t.Errorf("low salt: Barrier.HeightKT = %g, want > 0", res.Barrier.HeightKT)
	}
}

func TestBarrierCoagulationHighSalt(t *testing.T) {
	p := phys.Params{
		RadiusNm:   100,
		PsiV:       0.02,
		HamakerJ:   5e-20,
		IonicMolar: 0.1,
		TempK:      298.15,
	}
	g, err := NewGrid(0.3, 50, 400)
	if err != nil {
		t.Fatalf("NewGrid error: %v", err)
	}
	res, err := Build(p, g)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	if !res.Barrier.CoagulationProne {
		t.Errorf("high salt: CoagulationProne = false, want true (barrier vanished)")
	}
	if res.Barrier.Present {
		t.Errorf("high salt: Barrier.Present = true, want false")
	}
}

func TestGridRejectsBadInput(t *testing.T) {
	cases := []struct {
		name             string
		hMin, hMax      float64
		points           int
	}{
		{"zero lower bound", 0, 50, 300},
		{"negative lower bound", -1, 50, 300},
		{"max not above min", 50, 50, 300},
		{"reversed bounds", 50, 1, 300},
		{"too few points", 0.3, 50, 1},
		{"too many points", 0.3, 50, 5000},
	}
	for _, c := range cases {
		if _, err := NewGrid(c.hMin, c.hMax, c.points); err == nil {
			t.Errorf("%s: NewGrid(%g,%g,%d) returned nil, want error",
				c.name, c.hMin, c.hMax, c.points)
		}
	}
}

func TestLocalMaximaDetectsPeaks(t *testing.T) {
	pts := []Point{
		{HNm: 0.3, VJ: -1},
		{HNm: 0.5, VJ: 2},
		{HNm: 0.7, VJ: 5},
		{HNm: 0.9, VJ: 3},
		{HNm: 1.1, VJ: -2},
		{HNm: 1.3, VJ: -1},
		{HNm: 1.5, VJ: 4},
		{HNm: 1.7, VJ: 1},
	}
	peaks := LocalMaxima(pts)
	if len(peaks) != 2 {
		t.Fatalf("LocalMaxima found %d peaks, want 2", len(peaks))
	}
	if peaks[0].HNm != 0.7 {
		t.Errorf("first peak h = %g, want 0.7", peaks[0].HNm)
	}
	if peaks[1].HNm != 1.5 {
		t.Errorf("second peak h = %g, want 1.5", peaks[1].HNm)
	}
	best, ok := HighestPeak(peaks)
	if !ok {
		t.Fatal("HighestPeak returned ok=false, want true")
	}
	if best.HNm != 0.7 {
		t.Errorf("highest peak h = %g, want 0.7", best.HNm)
	}
}

func TestLocalMaximaFlatPlateauNoPeak(t *testing.T) {
	// A monotone decreasing curve must not produce a spurious peak.
	pts := []Point{
		{HNm: 0.3, VJ: 10},
		{HNm: 0.5, VJ: 8},
		{HNm: 0.7, VJ: 6},
		{HNm: 0.9, VJ: 4},
		{HNm: 1.1, VJ: 2},
	}
	if peaks := LocalMaxima(pts); len(peaks) != 0 {
		t.Errorf("monotone curve produced %d peaks, want 0", len(peaks))
	}
}

func TestScanRejectsBelowMinSeparation(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	// Grid lower bound below the min-separation cutoff must fail.
	g, err := NewGrid(0.1, 50, 300)
	if err != nil {
		t.Fatalf("NewGrid error: %v", err)
	}
	if _, err := Scan(p, g); err == nil {
		t.Error("Scan with h_min below cutoff returned nil, want divergence error")
	}
}

func TestDebyeLengthReportedInCurve(t *testing.T) {
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	g, err := NewGrid(0.3, 50, 100)
	if err != nil {
		t.Fatalf("NewGrid error: %v", err)
	}
	res, err := Build(p, g)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	if res.DebyeNm <= 0 {
		t.Errorf("DebyeNm = %g, want positive", res.DebyeNm)
	}
	// 1 mM 1:1 electrolyte at 25 C gives about 9.6 nm.
	if res.DebyeNm < 8 || res.DebyeNm > 11 {
		t.Errorf("DebyeNm = %g, want roughly 9.6 nm for 1 mM", res.DebyeNm)
	}
}

func TestLogGridResolvesNearField(t *testing.T) {
	// A log grid must keep many points close to h_min, so the
	// near-field peak is resolved with far fewer points than a
	// uniform grid needs.
	gLin, err := NewGrid(0.3, 50, 400)
	if err != nil {
		t.Fatalf("NewGrid error: %v", err)
	}
	gLog, err := NewLogGrid(0.3, 50, 80)
	if err != nil {
		t.Fatalf("NewLogGrid error: %v", err)
	}
	p := phys.Params{
		RadiusNm:   50,
		PsiV:       0.05,
		HamakerJ:   1e-20,
		IonicMolar: 0.001,
		TempK:      298.15,
	}
	lin, err := Build(p, gLin)
	if err != nil {
		t.Fatalf("Build linear error: %v", err)
	}
	logged, err := Build(p, gLog)
	if err != nil {
		t.Fatalf("Build log error: %v", err)
	}
	if !lin.Barrier.Present || !logged.Barrier.Present {
		t.Fatalf("both grids should find a barrier: lin=%v log=%v",
			lin.Barrier.Present, logged.Barrier.Present)
	}
	// Log grid with 5x fewer points should locate the peak close to
	// the uniform-grid result.
	dev := absDiff(lin.Barrier.HNm, logged.Barrier.HNm)
	if dev > 2.0 {
		t.Errorf("log grid peak at h=%g, linear grid peak at h=%g (diff %g > 2 nm)",
			logged.Barrier.HNm, lin.Barrier.HNm, dev)
	}
	// Spacing must grow with h for a log grid: dense near h_min,
	// sparse near h_max.
	hs := gLog.HValues()
	first := hs[1] - hs[0]
	last := hs[len(hs)-1] - hs[len(hs)-2]
	if first >= last {
		t.Errorf("log grid spacing should grow with h: first=%g last=%g", first, last)
	}
}

func absDiff(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}
