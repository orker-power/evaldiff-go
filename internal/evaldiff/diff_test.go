package evaldiff

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleRuns() (Run, Run) {
	base := Run{Name: "base-0712", Model: "model-a", Cases: []CaseResult{
		{CaseID: "steady", Score: 0.75, Passed: true},
		{CaseID: "dip", Score: 0.60, Passed: true},
		{CaseID: "lift", Score: 0.40, Passed: false},
		{CaseID: "flip", Score: 0.80, Passed: true},
		{CaseID: "recover", Score: 0.30, Passed: false},
		{CaseID: "gone", Score: 0.55, Passed: true},
	}}
	next := Run{Name: "base-0713", Model: "model-a", Cases: []CaseResult{
		{CaseID: "steady", Score: 0.75, Passed: true},
		{CaseID: "dip", Score: 0.55, Passed: true},
		{CaseID: "lift", Score: 0.44, Passed: false},
		{CaseID: "flip", Score: 0.79, Passed: false},
		{CaseID: "recover", Score: 0.31, Passed: true},
		{CaseID: "fresh", Score: 0.20, Passed: false},
	}}
	return base, next
}

func TestCompareTable(t *testing.T) {
	base, next := sampleRuns()
	tests := []struct {
		name         string
		threshold    float64
		regressions  int
		improvements int
		unchanged    int
	}{
		{"tight threshold", 0.02, 2, 2, 1},
		{"loose threshold", 0.10, 1, 1, 3},
		{"zero threshold", 0.0, 2, 2, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Compare(base, next, tc.threshold)
			if len(got.Regressions) != tc.regressions {
				t.Fatalf("regressions = %d, want %d", len(got.Regressions), tc.regressions)
			}
			if len(got.Improvements) != tc.improvements {
				t.Fatalf("improvements = %d, want %d", len(got.Improvements), tc.improvements)
			}
			if got.Unchanged != tc.unchanged {
				t.Fatalf("unchanged = %d, want %d", got.Unchanged, tc.unchanged)
			}
			if len(got.Missing) != 1 || got.Missing[0] != "gone" {
				t.Fatalf("missing = %v, want [gone]", got.Missing)
			}
			if len(got.Added) != 1 || got.Added[0] != "fresh" {
				t.Fatalf("added = %v, want [fresh]", got.Added)
			}
		})
	}
}

func TestRegressionOrder(t *testing.T) {
	base, next := sampleRuns()
	got := Compare(base, next, 0.02)
	if got.Regressions[0].CaseID != "dip" {
		t.Fatalf("first regression = %q, want dip", got.Regressions[0].CaseID)
	}
	if got.Regressions[1].Status != "broken" {
		t.Fatalf("second regression status = %q, want broken", got.Regressions[1].Status)
	}
}

func TestLoadRunValidation(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"valid", `{"name":"r","cases":[{"case_id":"a","score":0.5,"passed":true}]}`, ""},
		{"empty cases", `{"name":"r","cases":[]}`, "no cases"},
		{"duplicate id", `{"name":"r","cases":[{"case_id":"a","score":0.1},{"case_id":"a","score":0.2}]}`, "duplicate case_id"},
		{"empty id", `{"name":"r","cases":[{"case_id":"","score":0.1}]}`, "empty case_id"},
		{"bad json", `{`, "parse"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "run.json")
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := LoadRun(path)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestWriteTextSummary(t *testing.T) {
	base, next := sampleRuns()
	var buf strings.Builder
	Compare(base, next, 0.02).WriteText(&buf)
	out := buf.String()
	for _, want := range []string{"regressions: 2", "improvements: 2", "missing: 1", "dip"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}
