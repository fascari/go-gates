# What go-gates never does, and which Go it uses

## What it never does

- It never edits, formats or tidies your files. `gofmt` only lists, and `golangci-lint` runs with `--fix=false`, even when your config asks for fixes.
- It never rewrites your `go.mod`, `go.sum` or `go.work`. When `GOFLAGS` asks for `-mod=mod`, written `-mod=mod` or `--mod=mod`, go-gates runs the tools with `-mod=readonly` instead. `golangci-lint` runs with `--modules-download-mode=readonly`, or `vendor` when the project has a `vendor/modules.txt`, even when its config asks for `mod`.
- It never lets your golangci-lint config write report files into the project. Every report format other than text is sent to the null device.
- It writes only its log file and a temporary lint config, both in the operating system's temp directory. `go-gates hook` also keeps what passed and the blocks of each session in the user's cache directory.
- It never counts a skipped check or a check that only runs in CI as a pass.

It does run your tests and every `--repo-lint` command, so whatever those do still happens.

## Interrupting

A first SIGINT or SIGTERM stops the running check and its processes, which may take a few seconds. A second one ends go-gates at once and leaves whatever the running check was still doing.

## `go run` and exit codes

`go run` turns any non-zero exit of the program into 1 and prints `exit status N` on stderr. When you use `go run`, read that line for the real code, or install the binary and call it directly.

## Which Go it uses

go-gates needs Go 1.27.5 to build. The module you check can use any Go version.

When you start it with `go run`, Go may have switched to the 1.27.5 toolchain and put it first on `PATH`. go-gates then looks for the `go` you had before the switch and runs `go vet`, `go test`, the style analyzers and `--repo-lint` commands with that one. If it cannot find one, or it was not started by `go run`, it uses the `go` found on `PATH`. It recognizes `go run` by a `go-build` directory in the path of its own binary, so a cached binary under a `GOCACHE` whose path has no `go-build` element is taken for an installed one.

The first build needs the network or a warm module cache. If go-gates cannot build, treat the change as "not checked", never as passed.

## Requirements in detail

- `git`, to find the files a change touches. It is not needed with `--all`.
- `go` and `gofmt`, on your `PATH` or in one of the [places go-gates adds to it](check.md#where-it-looks-for-tools).
- Optional: `golangci-lint`. Without it the lint check fails, unless the project waived `golangci-lint`.
- Optional: `bash`, only to run `--repo-lint` commands.
