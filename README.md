# go-gates

One command that tells you whether a Go change is clean: formatting, `go vet`, lint, style rules and tests, with a clear PASS or FAIL for each and no AI model involved.

## Why

"Done" is easy to say and hard to trust. When a person or an AI coding agent finishes a Go change, the checks that prove it is sound are scattered: `gofmt`, `go vet`, `golangci-lint`, the commands your CI runs, your team's style rules and the tests. Each tool prints in its own way, and a check that was skipped looks the same as one that passed.

go-gates runs them all, only on the Go files your change touches, and prints one list:

- every gate ends as `PASS`, `FAIL`, `WARN`, `SKIPPED` or `NOT RUN`, so a skipped check is never counted as a pass;
- the exit code says whether anything failed, so a script, a CI job or an agent can rely on it;
- it only reads your project. It does not fix anything for you.

It is built for the agent skills at [github.com/fascari/skills](https://github.com/fascari/skills), and it also works by hand or in CI.

## Requirements

- Go 1.27.5 to build go-gates. An older Go downloads that toolchain on first use, unless `GOTOOLCHAIN=local` forbids it.
- `git`, to find the files a change touches. It is not needed with `--all`.
- `go` and `gofmt` on your `PATH`, for the gates themselves.
- Optional: `golangci-lint`. Without it the lint gate is `SKIPPED`.
- Optional: `bash`, only to run `--repo-lint` commands.

The first build needs the network or a warm module cache. If go-gates cannot build, treat the change as "not checked", never as passed.

## Install

Run it without installing:

```bash
go run github.com/fascari/go-gates/cmd/go-gates@latest check
```

Or install the binary:

```bash
go install github.com/fascari/go-gates/cmd/go-gates@latest
```

There is no release tag yet, so `@latest` is the newest commit. Once releases exist, pin a tag or a commit instead of `@latest`.

## Quick start

Go to your project and run:

```bash
go-gates check
```

This checks the Go files you changed since the last commit, including new ones. To check everything in the module use `--all`. To check a branch against its base use `--base origin/main`.

This is the real output of `go-gates check --root testdata/fixtures/violations --all --no-test` on the sample project in this repository, trimmed. It was run with an empty `AGENT_SKILLS_CONFIG_DIR`, so no [repo config](#the-repo-config) applied:

```text
== go-gates :: violations :: 1 package scope(s) ==
config: none (run the setup-go-skills skill)
PASS     format (gofmt)
PASS     vet
SKIPPED  project checks: none recorded, so what the CI runs is unknown, run /setup-go-skills
FAIL     lint (golangci-lint, project config)
           lib.go:10:2: deep-exit: calls to os.Exit only in main() or init() functions (revive)
           lib.go:18:6: func one is unused (unused)
           5 issues:
FAIL     style rules (7 hard, 5 warn, 5 file(s) checked)
           HARD  S1   bad_name.go:1  file name has an underscore; concatenate words
           WARN  S11  lib.go:1  package doc comment; the package name is the documentation
           HARD  S8   lib.go:10  exit outside package main skips deferred cleanup
           HARD  S3   rules_test.go:23  use require, assert lets the test continue after a failure
SKIPPED  tests (--no-test)
== go-gates: 2 failed gate(s), 0 CI-only check(s) not run, full output in /tmp/go-gates.1943457428 ==
```

Each gate prints its first 40 lines. The full output of every gate goes to the log file named in the last line.

## Commands

Run `go-gates <command> -h` for the usage of a command. Every command accepts it and exits 0.

### check

Runs the gates on a Go change, in this order: format (`gofmt`), `go vet`, project checks, `golangci-lint`, style rules, tests.

```bash
go-gates check --base origin/main --race
```

"The change" is the Go files that differ from `HEAD`, uncommitted and untracked ones included. With `--base REF` it is every Go file that differs from the merge base of `REF` and `HEAD`. When the change has no Go file, `check` says so and exits 0 without running any gate, unless you pass `--all`.

The flags you will use most:

| Flag | What it does |
|---|---|
| `--root DIR` | the project to check, which must hold a `go.mod` (default: the current directory) |
| `--base REF` | compare against the merge base with `REF` instead of `HEAD` |
| `--all` | check every package instead of the changed ones |
| `--no-test` | skip the tests |
| `--race` | run the tests with the race detector |
| `--integration` | also run tests tagged `integration`, and read files with that tag in the style rules |
| `--repo-lint CMD` | run a check your CI runs, with `bash`, from `--root`. It must pass. |
| `--ci-only NAME` | name a CI check that cannot run here. It is printed as `NOT RUN`, never as a pass. |
| `--waive LIST` | style codes or linters your project chose not to follow. A waived gate warns. |
| `--config FILE` | read the project's checks from `FILE` instead of the default path. It is read even inside a go-gates run. A `FILE` that is not a file or cannot be read exits 2. A relative `FILE` is resolved against the current directory, not `--root`. |
| `--no-config` | read no config file |

`--config` cannot be combined with `--no-config` or with any of `--repo-lint`, `--ci-only`, `--ci-source`, `--config-date` and `--waive`: they contradict each other, so `check` exits 2 and says so. The shell script that came before go-gates accepted those combinations and let `--no-config` or the check flags win.

The lint gate uses your project's golangci-lint config, else `~/.config/agent-skills/golangci.yml` (or `$AGENT_SKILLS_CONFIG_DIR/golangci.yml`), else the config bundled in go-gates. The output names which one ran.

A file that a build constraint excludes, such as one tagged `integration`, is not read by the style rules. It is reported as `WARN SKIP` so you know it was not checked.

#### The repo config

`check` reads the checks your CI runs, the CI files, the waivers and the date they were recorded from the `## Go` section of `${AGENT_SKILLS_CONFIG_DIR:-$HOME/.config/agent-skills}/repos/<owner>-<repo>.md`. The `<owner>-<repo>` part comes from the `origin` remote, in any of the forms `git@host:owner/repo.git`, `ssh://git@host:22/owner/repo.git` and `https://host/owner/repo`, with or without `.git`. The [setup-go-skills skill](https://github.com/fascari/skills) writes the section. Only that section is read, up to the next `## ` heading:

| Label | Becomes |
|---|---|
| `CI checks:` bullets | `- CI only: <name> (CI: file:line), <why>` is a `--ci-only`. Any other bullet, minus its trailing ` (CI: file:line)`, is a `--repo-lint`. |
| `CI sources:` | the `--ci-source` files, separated by spaces |
| `Updated:` | the `--config-date` |
| `Waivers:` bullets | the part before the first `:` is a `--waive`. `Waivers: none` means no waivers. |

The second line of the output, right after the header, says which file was used or why none was:

| Second line | When |
|---|---|
| `config: <path>` | the file was read |
| `config: none (run the setup-go-skills skill)` | there is no `origin` remote, or no file for it |
| `config: none (<path> has no ## Go section, run the setup-go-skills skill)` | the file has no `## Go` section |
| `config: none (--no-config)` | you passed `--no-config` |
| `config: not read, the check flags on the command line are used` | you passed any of `--repo-lint`, `--ci-only`, `--ci-source`, `--config-date` or `--waive`, which take the place of the file |
| `config: not read, running inside a go-gates run` | `check` was started by a go-gates run, which sets `GO_GATES_NESTED=1` for every process it starts, and no `--config` was given. Any other value of `GO_GATES_NESTED`, such as `0`, does not count. |

When no check is recorded, the project checks line stays `SKIPPED  project checks: none recorded`.

A recorded check runs as written, so one that holds a placeholder such as `<service>` would be read by the shell as a redirect and prove nothing. `check` stops with exit 2 before any gate, names the file and the command on stderr, and does not guess the service. Rerun the setup-go-skills skill so the file holds runnable commands, or pass `--repo-lint`. A `<` used as a redirect, as in `cmd < file`, is not a placeholder.

The nested rule is what lets a repository record, as its own check, a command that runs go-gates on itself, as this one does: the nested run does not read the file again, so it cannot start itself forever. A `--config FILE` given on the command line is still read, because a recorded check does not pass one.

### arch

Checks a Go service built as domains, with a use case and a handler per operation, against the layout rules. It only reads the project.

```bash
go-gates arch path/to/service
```

Rules U1 to U10 are errors and fail the gate. Rules W1 to W9 only warn. A project without `internal/app` is not a domain service: nothing is checked and the exit code is 0. What each rule means is written in the [go-service-architecture skill](https://github.com/fascari/skills/tree/main/skills/go/go-service-architecture).

The rules follow the `conformance.sh` script of that skill, with a few differences on purpose. U10 flags only routes written with a string literal, as in `r.Get("/x", ...)`, where the script flagged any `r.Get(`. A finding names the file and line and does not print the source line. W9 lists the file it found.

### ide

Runs the IDE's file inspection through its MCP server. It needs a JetBrains IDE with the project open and its MCP server enabled.

```bash
go-gates ide --url http://127.0.0.1:64422/stream --project "$PWD" internal/ide/ide.go
```

It prints `PASS` or `FAIL` for each file. A failing file does not stop the run.

### golangci-config

Prints the golangci-lint config that `check` uses when neither the project nor the user has one.

```bash
go-gates golangci-config > .golangci.yml
```

### version

Prints the go-gates version and the Go it was built with.

```bash
go-gates version
```

```text
go-gates v0.0.0-20261218175629-b19afcc9243d+dirty built with go1.27.5
```

### help

Prints the list of commands. `go-gates -h` and `go-gates --help` do the same.

## Exit codes

| Code | `check` | `arch` | `ide` |
|---|---|---|---|
| 0 | no gate failed, or the change has no Go file | no rule raised an error, or nothing to check | no file has a problem |
| 1 | a gate failed, or the run was interrupted | a rule raised an error, or the run was interrupted | a file has a problem |
| 2 | usage error, such as an unknown `--base`, a root that is not a Go module, a `--config` that is not a file, or a recorded check with a placeholder | usage error, or the project cannot be read | usage error, or the server cannot be reached or answered with an error |

`golangci-config` and `version` exit 0, also for `-h`, or 2 when given any other argument. `golangci-config` exits 1 if it cannot write its output.

A first SIGINT or SIGTERM stops the running gate and its processes, which may take a few seconds. A second one ends go-gates at once and leaves whatever the running check was still doing.

`go run` turns any non-zero exit of the program into 1 and prints `exit status N` on stderr. When you use `go run`, read that line for the real code, or install the binary and call it directly.

## What it never does

- It never edits, formats or tidies your files. `gofmt` only lists, and `golangci-lint` runs with `--fix=false`, even when your config asks for fixes.
- It never rewrites your `go.mod`, `go.sum` or `go.work`. When `GOFLAGS` asks for `-mod=mod`, written `-mod=mod` or `--mod=mod`, go-gates runs the tools with `-mod=readonly` instead. `golangci-lint` runs with `--modules-download-mode=readonly`, or `vendor` when the project has a `vendor/modules.txt`, even when its config asks for `mod`.
- It never lets your golangci-lint config write report files into the project. Every report format other than text is sent to the null device.
- It writes only its log file and a temporary lint config, both in the operating system's temp directory.
- It never counts a skipped check or a check that only runs in CI as a pass.

It does run your tests and every `--repo-lint` command. Whatever those do still happens.

## Which Go it uses

go-gates needs Go 1.27.5 to build. The module you check can use any Go version.

When you start it with `go run`, Go may have switched to the 1.27.5 toolchain and put it first on `PATH`. go-gates then looks for the `go` you had before the switch and runs `go vet`, `go test`, the style analyzers and `--repo-lint` commands with that one. If it cannot find one, or it was not started by `go run`, it uses the `go` found on `PATH`. It recognizes `go run` by a `go-build` directory in the path of its own binary, so a cached binary under a `GOCACHE` whose path has no `go-build` element is taken for an installed one.

## Style rules

The style gate reads the changed files with analyzers. A HARD finding fails the gate and a WARN finding does not. A rule your project does not follow can be waived with `--waive`, which turns its HARD findings into warnings.

<details>
<summary>The rules</summary>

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

</details>

## Development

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

## License

MIT, see [LICENSE](LICENSE).
