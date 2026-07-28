// Package evaldiff compares two evaluation runs case by case.
package evaldiff

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

// CaseResult is one scored case inside a run file.
type CaseResult struct {
	CaseID string  `json:"case_id"`
	Score  float64 `json:"score"`
	Passed bool    `json:"passed"`
}

// Run is a single evaluation run loaded from disk.
type Run struct {
	Name  string       `json:"name"`
	Model string       `json:"model"`
	Cases []CaseResult `json:"cases"`
}

// Delta records how one case moved between the base and the new run.
type Delta struct {
	CaseID string  `json:"case_id"`
	Base   float64 `json:"base_score"`
	Next   float64 `json:"next_score"`
	Change float64 `json:"change"`
	Status string  `json:"status"`
}

// Report is the full comparison of two runs.
type Report struct {
	Base         string   `json:"base"`
	Next         string   `json:"next"`
	Threshold    float64  `json:"threshold"`
	Regressions  []Delta  `json:"regressions"`
	Improvements []Delta  `json:"improvements"`
	Missing      []string `json:"missing_cases"`
	Added        []string `json:"added_cases"`
	Unchanged    int      `json:"unchanged"`
}

// Regressed reports whether any case got worse or started failing.
func (r Report) Regressed() bool { return len(r.Regressions) > 0 }

// LoadRun reads a run file and validates its case list.
func LoadRun(path string) (Run, error) {
	var run Run
	raw, err := os.ReadFile(path)
	if err != nil {
		return run, fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, &run); err != nil {
		return run, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := run.validate(); err != nil {
		return run, fmt.Errorf("%s: %w", path, err)
	}
	return run, nil
}

func (r Run) validate() error {
	if len(r.Cases) == 0 {
		return fmt.Errorf("run has no cases")
	}
	seen := make(map[string]bool, len(r.Cases))
	for i, c := range r.Cases {
		if c.CaseID == "" {
			return fmt.Errorf("case %d has an empty case_id", i)
		}
		if seen[c.CaseID] {
			return fmt.Errorf("duplicate case_id %q", c.CaseID)
		}
		seen[c.CaseID] = true
		if math.IsNaN(c.Score) || math.IsInf(c.Score, 0) {
			return fmt.Errorf("case %q has a non-finite score", c.CaseID)
		}
	}
	return nil
}

func (r Run) index() map[string]CaseResult {
	idx := make(map[string]CaseResult, len(r.Cases))
	for _, c := range r.Cases {
		idx[c.CaseID] = c
	}
	return idx
}

// Compare pairs cases by id and classifies each movement.
func Compare(base, next Run, threshold float64) Report {
	report := Report{
		Base:         base.Name,
		Next:         next.Name,
		Threshold:    threshold,
		Regressions:  []Delta{},
		Improvements: []Delta{},
		Missing:      []string{},
		Added:        []string{},
	}
	baseIdx := base.index()
	nextIdx := next.index()

	for _, bc := range base.Cases {
		nc, ok := nextIdx[bc.CaseID]
		if !ok {
			report.Missing = append(report.Missing, bc.CaseID)
			continue
		}
		change := nc.Score - bc.Score
		status := classify(bc, nc, change, threshold)
		if status == "" {
			report.Unchanged++
			continue
		}
		delta := Delta{
			CaseID: bc.CaseID,
			Base:   bc.Score,
			Next:   nc.Score,
			Change: round(change, 4),
			Status: status,
		}
		if status == "regressed" || status == "broken" {
			report.Regressions = append(report.Regressions, delta)
		} else {
			report.Improvements = append(report.Improvements, delta)
		}
	}

	for _, nc := range next.Cases {
		if _, ok := baseIdx[nc.CaseID]; !ok {
			report.Added = append(report.Added, nc.CaseID)
		}
	}

	sortDeltas(report.Regressions)
	sortDeltas(report.Improvements)
	sort.Strings(report.Missing)
	sort.Strings(report.Added)
	return report
}

func classify(base, next CaseResult, change, threshold float64) string {
	switch {
	case base.Passed && !next.Passed:
		return "broken"
	case change < 0 && change <= -threshold:
		return "regressed"
	case !base.Passed && next.Passed:
		return "fixed"
	case change > 0 && change >= threshold:
		return "improved"
	default:
		return ""
	}
}

func sortDeltas(deltas []Delta) {
	sort.SliceStable(deltas, func(i, j int) bool {
		ai, aj := math.Abs(deltas[i].Change), math.Abs(deltas[j].Change)
		if ai != aj {
			return ai > aj
		}
		return deltas[i].CaseID < deltas[j].CaseID
	})
}

func round(v float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(v*scale) / scale
}
