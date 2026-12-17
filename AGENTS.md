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
