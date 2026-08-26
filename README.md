# evaldiff-go

Compare two evaluation runs and flag the cases that regressed. Cases are
matched by `case_id`; a case counts as regressed when its score drops past
`--threshold` or when it flips from passing to failing.

```sh
go run . base.json new.json --threshold 0.02
```

Exit codes are `0` for a clean run, `1` when regressions are found and `2`
for bad input. Pass `--json` for machine readable output. Run the tests with
`go test ./...`.
