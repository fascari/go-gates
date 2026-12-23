<!-- go-skills:start -->
## Go skills

Before writing Go, read the `## Go` section of `~/.config/agent-skills/repos/<owner>-<repo>.md` (owner and repo from the `origin` remote) for the Go version, the project's CI checks and its waivers. When it is missing, suggest `/setup-go-skills` and continue with the kit defaults.

- Writing or editing `.go` files: load `go-style`, `go-errors` when creating or handling errors, and `go-modern` for idioms.
- Writing or editing `*_test.go`, fixtures or mocks: load `go-testing`.
- Goroutines, channels, locks or context cancellation: load `go-concurrency`.
- Creating, moving or splitting a package or file: load `go-design`.
- After changes: run `go-gates` with the config's CI checks and waivers before reporting done.
- Review: run `review-change`, which uses `go-review` for Go standards.
<!-- go-skills:end -->

## go-gates project rules

- go-gates only reads the project it analyzes. Never add code that edits, formats or tidies the analyzed files, or that rewrites its `go.mod`, `go.sum` or `go.work`. Child processes run with `-mod=readonly` and golangci-lint with `--fix=false`.
- The end to end suite is the single file `cmd/go-gates/e2e_test.go`, behind `//go:build integration && unix`. Run it with `go test -race -tags integration ./...`. A second test file would need an underscore in its name, which the filename rule forbids.
- `GO_GATES_OLDER_GO` is the `bin` directory of an older Go. Two e2e tests run only when it is set.
- Gating this repository needs `--root "$PWD"`, because the default `.` is refused as the module of go-gates itself. Pass `--integration` so the analyzers read `e2e_test.go`.
- Tasks, with mise: `mise run test`, `lint`, `gates`, `build`, `fmt`, `tidy`. The CI in `.github/workflows/ci.yml` is the source of truth for what must pass.
- A new style rule is added to `sourceRules()`, `designRules()`, `behaviorRules()` or `testRules()` in `internal/rules/rules.go` only, so the vet tool and the gate always agree. S34 and S42 are the exceptions and not analyzers: S34 compares two versions of a file and lives in `internal/testloss`, and S42 needs positions that a `//line` directive cannot move and lives in `internal/gates`. Document its code in the table of `docs/rules.md`.
- The code a rule is tested on is a real Go file under `internal/rules/testdata/src/<rule>/`, with a `// want` comment on each line that must be reported. Never write it as a string in the test.
- Help text lives in `usage.txt` files embedded with `go:embed`, never in a Go constant.

### Package layout

| Path | Role |
|---|---|
| `cmd/go-gates` | entry point, also the vet tool that `go vet` calls to run the analyzers |
| `internal/cli` | command dispatch, `help`, `version`, `rules` and `golangci-config` |
| `docs` | the user docs. `docs.go` embeds `rules.md` for the `rules` command |
| `internal/gates` | the `check` gates and their report |
| `internal/gitdiff` | changed files, added lines and the tree fingerprint from git |
| `internal/testloss` | tests a change removes or skips, rule S34 |
| `internal/hook` | the `hook` command, the answer to an agent harness and its memory |
| `internal/rules` | the style rules as `go/analysis` analyzers |
| `internal/ide` | the `ide` command, a JSON-RPC client for the IDE's MCP server |
| `internal/arch` | the `arch` command, the service layout checks |
| `internal/assets` | files embedded in the binary, such as the kit golangci config |
| `testdata/fixtures` | projects the end to end tests run on |
