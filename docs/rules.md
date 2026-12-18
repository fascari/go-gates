# Style rules

The style check reads the changed Go files with analyzers. A `HARD` finding fails the run and a `WARN` finding does not. A rule your project does not follow can be waived with `--waive`, which turns its `HARD` findings into warnings.

| Code | Level | What it reports |
|---|---|---|
| S1 | HARD | a file name with an underscore, other than `_test.go` and platform suffixes such as `_linux` |
| S2 | HARD | a test file named `export_test.go` or `*_internal_test.go` |
| S3 | HARD | a test that uses testify `assert` instead of `require` |
| S5 | WARN | `time.Now` in a test |
| S6 | HARD | a table test row written on one line |
| S7 | WARN, HARD when the project generates mocks | a hand-written fake, stub or mock struct in a test |
| S8 | HARD | `os.Exit` or `log.Fatal` outside package `main` |
| S9 | WARN | a ticket id in a test or subtest name |
| S10 | WARN | an `ID` field set to an integer literal in a test |
| S11 | WARN | a package doc comment that starts with `Package` |
| S13 | HARD | a function or closure body collapsed onto the signature line |
| S15 | HARD | a nested `append` when the Go version of the file has `slices.Concat` |
| S17 | HARD | a struct literal with several named fields on one line |
| S18 | WARN | a goroutine that does not recover from a panic |

S4, S14 and S16 are not part of go-gates. They live in the rules of the golangci config.

Each finding prints the code, the file, the line and a short fix, for example:

```text
HARD  S8   lib.go:10  exit outside package main skips deferred cleanup
```
