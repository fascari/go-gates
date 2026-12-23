# Development

```bash
mise run test    # go test -race ./...
mise run lint    # golangci-lint run
mise run gates   # go-gates on this repository
```

The end to end tests build the binary and run it on `testdata/fixtures`. They sit behind the `integration` build tag, and they run on Unix only. Run them as the CI does:

```bash
go test -race -tags integration ./...
```

Tests that need `golangci-lint` skip when it is not installed. Two tests need an older Go: set `GO_GATES_OLDER_GO` to the `bin` directory of one to run them.

When you gate this repository with itself, pass `--root "$PWD"`: the default `.` is refused because it is the module of go-gates.

```bash
go run ./cmd/go-gates check --root "$PWD" --all --integration
```

A new style rule is added to `sourceRules()`, `designRules()`, `behaviorRules()` or `testRules()` in `internal/rules/rules.go` only, its code goes in the table of [rules.md](rules.md), which `go-gates rules` prints, and the Go files it is tested on go in `internal/rules/testdata/src/<rule>/`.

The CI installs `golangci-lint` with `go install`, which can report findings that a prebuilt binary of the same version does not. When the CI lint disagrees with yours, install it the same way or run it in a Linux container.
