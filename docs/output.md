# Reading the output

This is real output, with lines left out, of `go-gates check --all --no-test` on the sample project in `test/check/testdata/violations`:

```text
== go-gates :: violations :: 1 package scope(s) ==
PASS     format (gofmt) [0.0s]
PASS     vet [0.2s]
SKIPPED  project checks: none recorded, so what the CI runs is unknown, run /setup-go-skills [0.0s]
FAIL     lint (golangci-lint, kit config) [0.3s]
           lib.go:10:2: deep-exit: calls to os.Exit only in main() or init() functions (revive)
           lib.go:18:6: func one is unused (unused)
FAIL     style rules (10 hard, 5 warn, 5 file(s) checked) [0.1s]
           HARD  S1   bad_name.go:1  file name has an underscore; concatenate words
           HARD  S8   lib.go:10  exit outside package main skips deferred cleanup
           WARN  S5   rules_test.go:14  time.Now in a test; inject the clock
SKIPPED  tests (--no-test) [0.0s]
== go-gates: 2 failed gate(s), 2 skipped, 0 CI-only check(s) not run, took 0.6s, full output in /tmp/go-gates.3226656635 ==
```

The time in brackets is how long the check took. A style finding that ends in `(existing code)` was there before the change, so it does not fail the run.

Read the result like this:

| Line starts with | Meaning |
|---|---|
| `PASS` | the check ran and found nothing |
| `FAIL` | the check ran and found a problem. Fix it and run again |
| `WARN` | worth reading, but it does not fail the run |
| `SKIPPED` | the check did not run, for example because of `--no-test`. It is not a pass, and the last line counts it |
| `NOT RUN` | a check your CI runs that cannot run on this machine. It is not a pass |

The exit code is `0` when no check failed, `1` when one did, and `2` when go-gates could not check at all, for example because of an unknown `--base` or a directory that is not a Go module. Treat `2` as "not checked".
