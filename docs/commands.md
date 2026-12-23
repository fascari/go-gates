# arch, ide and the small commands

Run `go-gates <command> -h` for the usage of a command. `check`, `hook`, `arch`, `ide`, `golangci-config`, `rules` and `version` accept it and exit 0. See [check](check.md) for the main command and [hook](hook.md) for the one an agent harness runs.

## arch

Checks a Go service built as domains, with a use case and a handler per operation, against the layout rules. It only reads the project.

```bash
go-gates arch path/to/service
```

Rules U1 to U10 are errors and fail the run. Rules W1 to W9 only warn. A project without `internal/app` is not a domain service: nothing is checked and the exit code is 0. What each rule means is written in the [go-service-architecture skill](https://github.com/fascari/skills/tree/main/skills/go/go-service-architecture).

The rules follow the `conformance.sh` script that this command replaces, with a few differences on purpose. U10 flags only routes written with a string literal, as in `r.Get("/x", ...)`, where the script flagged any `r.Get(`. A finding names the file and line and does not print the source line. W9 lists the file it found.

| Exit code | Meaning |
|---|---|
| 0 | no rule raised an error, or there was nothing to check |
| 1 | a rule raised an error, or the run was interrupted |
| 2 | usage error such as an unknown flag or a `ROOT` that is not a directory, or the project cannot be read |

## ide

Runs the IDE's file inspection through its MCP server. It needs a JetBrains IDE with the project open and its MCP server enabled.

```bash
go-gates ide --url http://127.0.0.1:64422/stream --project "$PWD" internal/ide/ide.go
```

It prints `PASS` or `FAIL` for each file. A failing file does not stop the run.

| Exit code | Meaning |
|---|---|
| 0 | no file has a problem |
| 1 | a file has a problem |
| 2 | usage error, or the server cannot be reached, or it answered with an HTTP error, a JSON-RPC error or a body that cannot be read |

## golangci-config

Prints the golangci-lint config that `check` uses when neither the project nor the user has one.

```bash
go-gates golangci-config > .golangci.yml
```

It exits 0, 1 if it cannot write its output, or 2 when given any argument other than `-h`.

## rules

Prints the [style rules](rules.md) of the version you run, with the level of each one, so an agent or a script never needs a copy of the list.

```bash
go-gates rules
```

It exits 0, 1 if it cannot write its output, or 2 when given any argument other than `-h`.

## version

Prints the go-gates version and the Go it was built with.

```bash
go-gates version
```

```text
go-gates vX.Y.Z built with goX.Y.Z
```

## help

Prints the list of commands. `go-gates -h` and `go-gates --help` do the same.
