
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestDemoScoreAndBand(t *testing.T) {
	d := Demo()
	// 322 + 162 + 90 + 60 + 66.67 = 700.67 -> 701
	if d.Score != 701 || d.Band != "good" {
		t.Fatalf("demo score=%d band=%s, want 701 good", d.Score, d.Band)
	}
	if len(d.Factors) != 5 || len(d.Rows) != 5 || len(d.Stats) != 4 {
		t.Fatalf("factors/rows/stats sizes wrong")
	}
}
func TestPerfectAndWorstProfiles(t *testing.T) {
	perfect, _ := Analyze(Profile{100, 0, 10, 5, 0})
	if perfect.Score != 1000 || perfect.Band != "excellent" {
		t.Fatalf("perfect=%d %s", perfect.Score, perfect.Band)
	}
	worst, _ := Analyze(Profile{0, 100, 0, 0, 6})
	if worst.Score != 300 || worst.Band != "poor" {
		t.Fatalf("worst=%d %s (floor 300)", worst.Score, worst.Band)
	}
}
func TestImprovementPlanRankedAndPositive(t *testing.T) {
	d := Demo()
	if len(d.Plan) == 0 {
		t.Fatal("empty plan")
	}
	for i, p := range d.Plan {
		if p.PotentialGain <= 0 || p.NewScore != d.Score+p.PotentialGain {
			t.Fatalf("bad plan entry %+v", p)
		}
		if i > 0 && d.Plan[i-1].PotentialGain < p.PotentialGain {
			t.Fatal("plan not ranked by gain")
		}
	}
	// Cutting utilization 46% -> 10% must be the top lever here (+108).
	if d.Plan[0].Action != "utilization_to_10pct" {
		t.Fatalf("top lever=%s", d.Plan[0].Action)
	}
}
func TestValidation(t *testing.T) {
	for _, p := range []Profile{{101, 0, 0, 0, 0}, {0, -1, 0, 0, 0}, {0, 0, 0, 6, 0}, {0, 0, 0, 0, -1}} {
		if _, err := Analyze(p); err == nil {
			t.Fatalf("expected error for %+v", p)
		}
	}
}
func TestGraficoDeterministic(t *testing.T) {
	svg := GraficoSVG()
	if svg != GraficoSVG() || !strings.Contains(svg, "payment_history") || !strings.Contains(svg, "#34d399") {
		t.Fatal("chart not deterministic / missing content")
	}
}
func TestHTTPHealthDemoAndScore(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"porta\":15160") {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/score", strings.NewReader(`{"payment_history_pct":100,"utilization_pct":0,"credit_age_years":10,"account_mix":5,"inquiries_12m":0}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"score\":1000") {
		t.Fatalf("score %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/score", strings.NewReader(`{"payment_history_pct":999}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid should be 400, got %d", rec.Code)
	}
}
func dictKeys(t *testing.T, lang string) []string {
	t.Helper()
	start := strings.Index(pageHTML, lang+":{")
	if start < 0 {
		t.Fatalf("%s dictionary missing", lang)
	}
	rest := pageHTML[start+len(lang)+1:]
	end := strings.Index(rest, "},\n")
	var m map[string]string
	if err := json.Unmarshal([]byte(rest[:end+1]), &m); err != nil {
		t.Fatalf("%s dictionary not JSON: %v", lang, err)
	}
	keys := make([]string, 0, len(m))
	for k, v := range m {
		if strings.TrimSpace(v) == "" {
			t.Fatalf("%s.%s empty", lang, k)
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func TestTrilingualPageAndReadmes(t *testing.T) {
	en := dictKeys(t, "en")
	if len(en) < 15 {
		t.Fatalf("en keys %v", en)
	}
	for _, lang := range []string{"pt", "es"} {
		got := dictKeys(t, lang)
		if strings.Join(got, ",") != strings.Join(en, ",") {
			t.Fatalf("%s keys differ: %v vs %v", lang, got, en)
		}
	}
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(pageHTML, "data-lang=\""+l+"\"") {
			t.Fatalf("selector %s missing", l)
		}
	}
	if !strings.Contains(pageHTML, "localStorage.getItem(\"ara1516-lang\")||\"en\"") {
		t.Fatal("EN default + localStorage missing")
	}
	if strings.Contains(pageHTML, "https://") {
		t.Fatal("external resource/CDN in page")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s missing", f)
		}
		head := string(data)
		if len(head) > 1400 {
			head = head[:1400]
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if other != f && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at top", f, other)
			}
		}
		if !strings.Contains(string(data), "assets/demo.gif") || !strings.Contains(string(data), "127.0.0.1:15160") {
			t.Fatalf("%s missing demo.gif/port", f)
		}
	}
}
