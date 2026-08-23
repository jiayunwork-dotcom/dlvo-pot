package webapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

const latexExampleJSON = `{
  "name": "latex-1mM",
  "description": "latex low salt",
  "params": {
    "radius_nm": 50,
    "psi_v": 0.05,
    "hamaker_j": 1e-20,
    "ionic_molar": 0.001,
    "temperature_k": 298.15
  }
}`

// setupServer builds a handler backed by a temp root containing web/
// and one example file.
func setupServer(t *testing.T) http.Handler {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "web"), 0o755); err != nil {
		t.Fatalf("mkdir web: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "web", "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatalf("write index.html: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "example"), 0o755); err != nil {
		t.Fatalf("mkdir example: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "example", "latex-1mM.json"), []byte(latexExampleJSON), 0o644); err != nil {
		t.Fatalf("write example: %v", err)
	}
	h, err := NewServer(root)
	if err != nil {
		t.Fatalf("NewServer error: %v", err)
	}
	return h
}

func post(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPIVValid(t *testing.T) {
	h := setupServer(t)
	body := map[string]any{
		"radius_nm":   50,
		"psi_v":       0.05,
		"hamaker_j":   1e-20,
		"ionic_molar": 0.001,
		"h_nm":        5,
	}
	rec := post(t, h, "/api/v", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		OK     bool    `json:"ok"`
		VelJ   float64 `json:"v_el_J"`
		VvdWJ  float64 `json:"v_vdW_J"`
		VJ     float64 `json:"v_J"`
		Debye  float64 `json:"debye_length_nm"`
		Units  string  `json:"units"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !out.OK {
		t.Errorf("ok = false, want true; body=%s", rec.Body.String())
	}
	if out.VelJ <= 0 {
		t.Errorf("v_el_J = %g, want positive", out.VelJ)
	}
	if out.VvdWJ >= 0 {
		t.Errorf("v_vdW_J = %g, want negative (attractive)", out.VvdWJ)
	}
	if out.Debye <= 0 {
		t.Errorf("debye_length_nm = %g, want positive", out.Debye)
	}
	if out.Units == "" {
		t.Error("units field is empty, want explicit unit declaration")
	}
}

func TestAPIVInvalid(t *testing.T) {
	h := setupServer(t)
	cases := []struct {
		name string
		body map[string]any
	}{
		{"zero radius", map[string]any{"radius_nm": 0, "psi_v": 0.05, "hamaker_j": 1e-20, "ionic_molar": 0.001, "h_nm": 5}},
		{"negative radius", map[string]any{"radius_nm": -5, "psi_v": 0.05, "hamaker_j": 1e-20, "ionic_molar": 0.001, "h_nm": 5}},
		{"zero ionic", map[string]any{"radius_nm": 50, "psi_v": 0.05, "hamaker_j": 1e-20, "ionic_molar": 0, "h_nm": 5}},
		{"zero hamaker", map[string]any{"radius_nm": 50, "psi_v": 0.05, "hamaker_j": 0, "ionic_molar": 0.001, "h_nm": 5}},
		{"zero separation", map[string]any{"radius_nm": 50, "psi_v": 0.05, "hamaker_j": 1e-20, "ionic_molar": 0.001, "h_nm": 0}},
		{"missing h", map[string]any{"radius_nm": 50, "psi_v": 0.05, "hamaker_j": 1e-20, "ionic_molar": 0.001}},
		{"below min separation", map[string]any{"radius_nm": 50, "psi_v": 0.05, "hamaker_j": 1e-20, "ionic_molar": 0.001, "h_nm": 0.2}},
	}
	for _, c := range cases {
		rec := post(t, h, "/api/v", c.body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", c.name, rec.Code)
			continue
		}
		var errBody struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
			t.Errorf("%s: decode error body: %v", c.name, err)
			continue
		}
		if errBody.OK {
			t.Errorf("%s: ok = true in error body", c.name)
		}
		if errBody.Error == "" {
			t.Errorf("%s: error message is empty", c.name)
		}
	}
}

func TestAPIVBadJSON(t *testing.T) {
	h := setupServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v", bytes.NewReader([]byte("{not json")))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad JSON status = %d, want 400", rec.Code)
	}
}

func TestAPICurveValid(t *testing.T) {
	h := setupServer(t)
	body := map[string]any{
		"radius_nm":   50,
		"psi_v":       0.05,
		"hamaker_j":   1e-20,
		"ionic_molar": 0.001,
		"h_min_nm":    0.3,
		"h_max_nm":    50,
		"points":      300,
	}
	rec := post(t, h, "/api/curve", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/curve status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		OK              bool  `json:"ok"`
		BarrierPresent  bool  `json:"barrier_present"`
		BarrierHeightJ  float64 `json:"barrier_height_J"`
		CoagulationProne bool `json:"coagulation_prone"`
		Points          []struct {
			HNm float64 `json:"h_nm"`
			VJ  float64 `json:"v_J"`
		} `json:"points"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode curve response: %v", err)
	}
	if !out.OK {
		t.Errorf("ok = false, want true")
	}
	if !out.BarrierPresent {
		t.Errorf("barrier_present = false, want true for low salt")
	}
	if out.BarrierHeightJ <= 0 {
		t.Errorf("barrier_height_J = %g, want > 0", out.BarrierHeightJ)
	}
	if len(out.Points) != 300 {
		t.Errorf("points count = %d, want 300", len(out.Points))
	}
	if out.Points[0].HNm != 0.3 {
		t.Errorf("first point h = %g, want 0.3", out.Points[0].HNm)
	}
	if out.CoagulationProne {
		t.Errorf("coagulation_prone = true, want false for low salt")
	}
}

func TestAPICurveCoagulation(t *testing.T) {
	h := setupServer(t)
	body := map[string]any{
		"radius_nm":   100,
		"psi_v":       0.02,
		"hamaker_j":   5e-20,
		"ionic_molar": 0.1,
		"h_min_nm":    0.3,
		"h_max_nm":    50,
		"points":      300,
	}
	rec := post(t, h, "/api/curve", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/curve status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		CoagulationProne bool `json:"coagulation_prone"`
		BarrierPresent   bool `json:"barrier_present"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode curve response: %v", err)
	}
	if !out.CoagulationProne {
		t.Errorf("coagulation_prone = false, want true for high salt")
	}
	if out.BarrierPresent {
		t.Errorf("barrier_present = true, want false")
	}
}

func TestAPICurveInvalid(t *testing.T) {
	h := setupServer(t)
	rec := post(t, h, "/api/curve", map[string]any{
		"radius_nm":   50,
		"psi_v":       0.05,
		"hamaker_j":   1e-20,
		"ionic_molar": 0.001,
		"h_min_nm":    0.3,
		"h_max_nm":    0.2, // reversed bounds
		"points":      300,
	})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("reversed h bounds status = %d, want 400", rec.Code)
	}
}

func TestAPICheckValid(t *testing.T) {
	h := setupServer(t)
	rec := post(t, h, "/api/check", map[string]any{
		"radius_nm":   50,
		"psi_v":       0.05,
		"hamaker_j":   1e-20,
		"ionic_molar": 0.001,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/check status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		AllPass bool `json:"all_pass"`
		Passed  int  `json:"passed"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode check response: %v", err)
	}
	if !out.AllPass {
		t.Errorf("all_pass = false, want true")
	}
	if out.Passed < 1 {
		t.Errorf("passed = %d, want >= 1", out.Passed)
	}
}

func TestAPIExamplesAndExample(t *testing.T) {
	h := setupServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/examples", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/examples status = %d, want 200", rec.Code)
	}
	var list struct {
		Examples []struct {
			Name string `json:"name"`
		} `json:"examples"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode examples: %v", err)
	}
	if len(list.Examples) != 1 || list.Examples[0].Name != "latex-1mM.json" {
		t.Errorf("examples = %+v, want [latex-1mM.json]", list.Examples)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/example?name=latex-1mM.json", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/example status = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/example?name=../etc/passwd", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("path traversal status = %d, want 400", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/example?name=missing.json", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing example status = %d, want 404", rec.Code)
	}
}

func TestAPIVMethodNotAllowed(t *testing.T) {
	h := setupServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/v status = %d, want 405", rec.Code)
	}
}

func TestAPIModel(t *testing.T) {
	h := setupServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/model", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/model status = %d, want 200", rec.Code)
	}
	var out struct {
		OK           bool   `json:"ok"`
		Electrostatic string `json:"electrostatic_model"`
		MinSeparation float64 `json:"min_separation_nm"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode model response: %v", err)
	}
	if !out.OK {
		t.Errorf("ok = false, want true")
	}
	if out.Electrostatic == "" {
		t.Error("electrostatic_model empty, want model description")
	}
	if out.MinSeparation <= 0 {
		t.Errorf("min_separation_nm = %g, want positive cutoff", out.MinSeparation)
	}
}

func TestHealthAndVersion(t *testing.T) {
	h := setupServer(t)
	for _, path := range []string{"/api/health", "/api/version"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, want 200", path, rec.Code)
		}
	}
}
