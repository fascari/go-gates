# go-gates

Quality gates for a Go change, in one binary that costs no model tokens: gofmt, `go vet`, golangci-lint, the checks a project's CI runs, style rules written as `go/analysis` analyzers, and the tests. It only reads the project it analyzes.

## Use

```bash
go run github.com/fascari/go-gates/cmd/go-gates@<version> check --root "$PWD" --base origin/main
```

`--root` is required when you run it from this repository, because the default `.` would gate go-gates itself. See `go-gates check -h` for every flag.

`go run` turns any non-zero exit of the program into 1 and prints `exit status N` on stderr. Read that line for the real code, or install the binary and call it directly, which keeps the code:

```bash
go install github.com/fascari/go-gates/cmd/go-gates@<version>
```

| Code | Meaning |
|---|---|
| 0 | every gate passed |
| 1 | at least one gate failed, or the run was interrupted |
| 2 | usage error, no gate ran |

Without network and without a module cache the tool cannot build. Treat that as "not checked", never as a pass.

The module requires Go 1.27.5. An older Go downloads that toolchain on first use, unless `GOTOOLCHAIN=local` forbids it. This only decides which toolchain builds go-gates, and the `go.mod` of the analyzed project is never touched.

The gates never rewrite the analyzed project's `go.mod`, `go.sum` or `go.work`. When `GOFLAGS` selects `-mod=mod`, the child processes run with `-mod=readonly` instead.

Print the golangci-lint config used when neither the project nor the user has one:

```bash
go-gates golangci-config
```

Run the IDE's file inspection through its MCP server, with no `curl` or `python3`. The exit code is 0 when no file has a problem, 1 when one has and 2 when the server cannot be read:

```bash
go-gates ide --url http://127.0.0.1:64422/stream --project "$PWD" internal/ide/ide.go
```

Check a Go service built as domains, with a use case and a handler per operation, against the layout invariants. The exit code is 0 when no universal rule (U1 to U10) raised an error and 1 when one did. The concerns W1 to W9 only warn:

```bash
go-gates arch path/to/service
```

## Develop

```bash
mise run test    # go test -race ./...
mise run lint    # golangci-lint run
mise run gates   # go-gates on this repository
```

The end to end tests build the binary and run it on `testdata/fixtures`. They sit behind the `integration` build tag, so run them with `go test -race -tags integration ./...`, as the CI does. The tests that need golangci-lint skip when it is not installed. One test runs the analyzers under an older `go vet` than the Go release that built the binary: set `GO_GATES_OLDER_GO` to the `bin` directory of an older Go to run it.

## Layout

```
cmd/go-gates/     entry point, also the vet tool that go vet calls for the analyzers
internal/cli/     command dispatch
internal/gates/   the gates and their report
internal/gitdiff/ changed files and added lines from git
internal/rules/   the style rules as analyzers
internal/assets/  the files embedded in the binary
testdata/         fixtures for the end to end tests
```

## License

MIT, see [LICENSE](LICENSE).
