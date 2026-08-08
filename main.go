// Command evaldiff compares two evaluation runs and reports regressed cases.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/orker-power/evaldiff-go/internal/evaldiff"
)

const usage = "usage: evaldiff <base.json> <new.json> [--threshold 0.02] [--json]"

var errHelp = errors.New("help requested")

type options struct {
	threshold float64
	asJSON    bool
	base      string
	next      string
}

func parseArgs(argv []string) (options, error) {
	opts := options{threshold: 0.02}
	var positional []string
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case arg == "--json":
			opts.asJSON = true
		case arg == "--threshold" || strings.HasPrefix(arg, "--threshold="):
			raw := strings.TrimPrefix(arg, "--threshold=")
			if arg == "--threshold" {
				if i+1 >= len(argv) {
					return opts, fmt.Errorf("--threshold requires a value")
				}
				i++
				raw = argv[i]
			}
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil || math.IsNaN(value) || value < 0 {
				return opts, fmt.Errorf("invalid threshold %q", raw)
			}
			opts.threshold = value
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 2 {
		return opts, fmt.Errorf("expected two run files, got %d", len(positional))
	}
	opts.base, opts.next = positional[0], positional[1]
	return opts, nil
}

func run(argv []string, stdout, stderr io.Writer) (int, error) {
	opts, err := parseArgs(argv)
	if err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprintln(stdout, usage)
			return 0, nil
		}
		fmt.Fprintln(stderr, usage)
		return 2, err
	}
	base, err := evaldiff.LoadRun(opts.base)
	if err != nil {
		return 2, err
	}
	next, err := evaldiff.LoadRun(opts.next)
	if err != nil {
		return 2, err
	}
	report := evaldiff.Compare(base, next, opts.threshold)
	if opts.asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			return 2, err
		}
	} else {
		report.WriteText(stdout)
	}
	if report.Regressed() {
		return 1, nil
	}
	return 0, nil
}

func main() {
	code, err := run(os.Args[1:], os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "evaldiff: %v\n", err)
	}
	os.Exit(code)
}
