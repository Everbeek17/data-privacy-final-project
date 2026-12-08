package main

import (
	"math"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testConfig(n int) Config {
	c := Config{Version: 1, EpsilonTotal: 2, Bands: []Band{{0, 20}, {21, 40}, {41, 60}, {61, 80}, {81, 100}}}
	for i := 0; i < n; i++ {
		id := string(rune('a' + i))
		c.Targets = append(c.Targets, Target{ID: id, Label: id})
	}
	return c
}

func randomReport(cfg Config, bands []int, rng *rand.Rand) Report {
	p := math.Exp(cfg.EpsilonPerTarget()/2) / (math.Exp(cfg.EpsilonPerTarget()/2) + 1)
	r := Report{Version: cfg.Version, Epsilon: cfg.EpsilonTotal}
	for i, t := range cfg.Targets {
		r.Targets = append(r.Targets, t.ID)
		bits := make([]int, len(cfg.Bands))
		for b := range bits {
			prob := 1 - p
			if b == bands[i] {
				prob = p
			}
			if rng.Float64() < prob {
				bits[b] = 1
			}
		}
		r.Bits = append(r.Bits, bits)
	}
	return r
}

func TestConfigValidate(t *testing.T) {
	if err := testConfig(4).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := testConfig(0).Validate(); err == nil {
		t.Error("empty target list accepted")
	}
	dup := testConfig(2)
	dup.Targets[1].ID = dup.Targets[0].ID
	if err := dup.Validate(); err == nil {
		t.Error("duplicate ids accepted")
	}
	gap := testConfig(1)
	gap.Bands[2].Min = 45
	if err := gap.Validate(); err == nil {
		t.Error("non-contiguous bands accepted")
	}
}

func TestValidateReport(t *testing.T) {
	cfg := testConfig(3)
	good := randomReport(cfg, []int{0, 1, 2}, rand.New(rand.NewSource(1)))
	if err := cfg.ValidateReport(good); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*Report){
		"version": func(r *Report) { r.Version = 2 },
		"epsilon": func(r *Report) { r.Epsilon = 5 },
		"ids":     func(r *Report) { r.Targets[0] = "zzz" },
		"count":   func(r *Report) { r.Bits = r.Bits[:2] },
		"length":  func(r *Report) { r.Bits[0] = r.Bits[0][:4] },
		"bit":     func(r *Report) { r.Bits[1][1] = 2 },
	} {
		bad := randomReport(cfg, []int{0, 1, 2}, rand.New(rand.NewSource(1)))
		mutate(&bad)
		if cfg.ValidateReport(bad) == nil {
			t.Errorf("%s: invalid report accepted", name)
		}
	}
}

// The configured target list alone determines report shape and estimates.
func TestEstimateAgainstTruth(t *testing.T) {
	for _, n := range []int{1, 4, 7} {
		cfg := testConfig(n)
		rng := rand.New(rand.NewSource(int64(n)))
		games := 40000
		sums := make([][]int, n)
		for i := range sums {
			sums[i] = make([]int, 5)
		}
		trueMean := 0.0
		for g := 0; g < games; g++ {
			bands := make([]int, n)
			for i := range bands {
				// extreme distribution: everyone in the top band on target 0, mixed elsewhere
				if i == 0 {
					bands[i] = 4
				} else {
					bands[i] = rng.Intn(5)
				}
			}
			rep := randomReport(cfg, bands, rng)
			for i := range rep.Bits {
				for b, v := range rep.Bits[i] {
					sums[i][b] += v
				}
			}
		}
		s := Estimate(cfg, games, sums)
		if len(s.Targets) != n {
			t.Fatalf("n=%d: got %d targets", n, len(s.Targets))
		}
		if got := s.Targets[0].Bands[4].Fraction; math.Abs(got-1) > 3*s.Targets[0].Bands[4].FractionCI/1.96 {
			t.Errorf("n=%d: top band fraction %.3f, want 1", n, got)
		}
		if n > 1 {
			trueMean = (90.5 + float64(n-1)*50.5) / float64(n) // mixed targets: uniform bands average 50.5
			if math.Abs(s.OverallMean-trueMean) > 3*s.OverallMeanCI/1.96 {
				t.Errorf("n=%d: overall mean %.2f, want %.2f (ci %.2f)", n, s.OverallMean, trueMean, s.OverallMeanCI)
			}
		}
	}
}

func TestEmptySummary(t *testing.T) {
	s := Estimate(testConfig(2), 0, nil)
	if s.N != 0 || !s.SmallSample || len(s.Targets) != 0 {
		t.Errorf("unexpected empty summary: %+v", s)
	}
}

func newTestServer(t *testing.T, cfg Config) (http.Handler, string) {
	dir := t.TempDir()
	store, err := NewStore(dir, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return NewHandler(cfg, store, dir, "config.json"), dir
}

func do(h http.Handler, method, path, body, remote string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = remote
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestEndpointsAndPersistence(t *testing.T) {
	cfg := testConfig(2)
	h, dir := newTestServer(t, cfg)
	good := `{"version":1,"epsilon":2,"targets":["a","b"],"bits":[[1,0,0,0,0],[0,1,1,0,0]]}`
	if w := do(h, "POST", "/api/report", good, "192.168.1.5:1"); w.Code != 204 {
		t.Fatalf("good report: %d", w.Code)
	}
	for _, bad := range []string{
		`{"version":1,"epsilon":2,"targets":["a","b"],"bits":[[1,0,0,0,0],[0,1,1,0,2]]}`,
		`{"version":9,"epsilon":2,"targets":["a","b"],"bits":[[1,0,0,0,0],[0,1,1,0,0]]}`,
		`{"version":1,"epsilon":2,"targets":["a","b"],"bits":[[1,0,0,0,0],[0,1,1,0,0]],"exact":5}`,
		`not json`,
	} {
		if w := do(h, "POST", "/api/report", bad, "192.168.1.5:1"); w.Code != 400 {
			t.Errorf("bad report %q: %d", bad, w.Code)
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, "reports.csv"))
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "version,epsilon,a_0") || strings.TrimSpace(lines[1]) != "1,2,1,0,0,0,0,0,1,1,0,0" {
		t.Errorf("unexpected csv:\n%s", data)
	}
	if w := do(h, "GET", "/api/summary", "", "192.168.1.5:1"); w.Code != 404 {
		t.Errorf("summary reachable remotely: %d", w.Code)
	}
	w := do(h, "GET", "/api/summary", "", "127.0.0.1:1")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"n":1`) {
		t.Errorf("summary: %d %s", w.Code, w.Body.String())
	}
}

func TestStoreRejectsDifferentConfig(t *testing.T) {
	dir := t.TempDir()
	if _, err := NewStore(dir, testConfig(2)); err != nil {
		t.Fatal(err)
	}
	if _, err := NewStore(dir, testConfig(3)); err == nil {
		t.Error("store reopened with a different config")
	}
}

func TestShippedConfigIsValid(t *testing.T) {
	if _, err := LoadConfig("config.json"); err != nil {
		t.Fatal(err)
	}
}
