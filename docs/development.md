# Development

```bash
mise run test               # go test -race ./...
mise run test-integration   # every test, the end to end ones included
mise run lint               # golangci-lint run
mise run gates              # go-gates on this repository
```

The end to end tests, in `test/check` and `test/hook`, build the binary and run it on the projects in their `testdata`. They sit behind the `integration` build tag, and they run on Unix only. Run them as the CI does:

```bash
go test -count=1 -race -tags integration ./...
```

Keep `-count=1`. Go caches a result by the test binary, and these tests run a go-gates built apart from it, so without the flag a change in `internal/` alone can show an old pass.

Tests that need `golangci-lint` fail when it is not installed. `mise install` installs it.

When you gate this repository with itself, pass `--root "$PWD"`: the default `.` is refused because it is the module of go-gates.

```bash
go run ./cmd/go-gates check --root "$PWD" --all --integration
```

A new style rule is added to `sourceRules()`, `designRules()`, `behaviorRules()` or `testRules()` in `internal/rules/rules.go` only, its code goes in the table of [rules.md](rules.md), which `go-gates rules` prints, and the Go files it is tested on go in `internal/rules/testdata/src/<rule>/`.

The CI installs `golangci-lint` with `go install`, which can report findings that a prebuilt binary of the same version does not. When the CI lint disagrees with yours, install it the same way or run it in a Linux container.
