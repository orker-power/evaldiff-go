package evaldiff

import (
	"fmt"
	"io"
	"strings"
)

// WriteText prints a compact human readable summary of the report.
func (r Report) WriteText(w io.Writer) {
	fmt.Fprintf(w, "base: %s\nnext: %s\nthreshold: %.4g\n", r.Base, r.Next, r.Threshold)
	if len(r.Regressions) == 0 {
		fmt.Fprintln(w, "regressions: none")
	} else {
		fmt.Fprintf(w, "regressions: %d\n", len(r.Regressions))
		for _, d := range r.Regressions {
			fmt.Fprintf(w, "  %-9s %s  %.4f -> %.4f (%+.4f)\n", d.Status, d.CaseID, d.Base, d.Next, d.Change)
		}
	}
	if len(r.Improvements) > 0 {
		fmt.Fprintf(w, "improvements: %d\n", len(r.Improvements))
		for _, d := range r.Improvements {
			fmt.Fprintf(w, "  %-9s %s  %.4f -> %.4f (%+.4f)\n", d.Status, d.CaseID, d.Base, d.Next, d.Change)
		}
	}
	fmt.Fprintf(w, "missing: %d  added: %d  unchanged: %d\n", len(r.Missing), len(r.Added), r.Unchanged)
	if len(r.Missing) > 0 {
		fmt.Fprintf(w, "missing cases: %s\n", strings.Join(r.Missing, ", "))
	}
}
