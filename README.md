# go-gates

![go-gates: the Go Gopher points to a conveyor carrying checks through a gate](docs/banner.png)

One command that checks a Go change: format, vet, lint, style rules and tests, each with a clear PASS or FAIL.

## The problem

You finish a Go change, or an AI coding agent does, and "it looks fine" is all you have. The checks that prove it is sound are spread across tools: `gofmt`, `go vet`, `golangci-lint`, the commands your CI runs, your team's style rules and the tests. You have to remember each one, they all print differently, and a check that was skipped looks the same as one that passed.

## What go-gates does

It runs those checks for you, only on the Go files you changed, and prints one list.

- Every check ends as `PASS`, `FAIL`, `WARN`, `SKIPPED` or `NOT RUN`. A skipped check is never counted as a pass.
- The exit code says whether anything failed, so a script, a CI job or an agent can rely on it.
- It reads your project and never edits it, although it does run your tests, so whatever they do still happens.
- No AI model is involved, because commands decide pass or fail.

Use it before you push, in CI, or as the "is it really done?" step for a coding agent. It was built for the agent skills at [github.com/fascari/skills](https://github.com/fascari/skills), and it works the same by hand.

## Install

You need Go 1.27.5 or newer (an older Go downloads that version on first use), `git`, and optionally [`golangci-lint`](https://golangci-lint.run), without which the lint check fails unless your project waives it.

```bash
go install github.com/fascari/go-gates/cmd/go-gates@latest
```

Or run it without installing:

```bash
go run github.com/fascari/go-gates/cmd/go-gates@latest check
```

## Use

Go to your project and run:

```bash
go-gates check
```

By default it checks the Go files you changed since the last commit, new files included. Add `--all` to check the whole module, or `--base origin/main` to check a branch against its base.

A sample of the output, what each status means and the exit codes are in [docs/output.md](docs/output.md).

## What it checks

In this order:

| Check | What it runs |
|---|---|
| format | `gofmt -l` on the changed files |
| vet | `go vet` on the changed packages and on every package that imports one, since a change can break a package it does not touch |
| project checks | the commands your CI runs, when your project records them (see [the repo config](docs/check.md#the-repo-config)) |
| lint | `golangci-lint` with your project's config, else a default one bundled in go-gates |
| style rules | go-gates' own rules about names, tests and error handling (see [the rules](docs/rules.md)) |
| tests | `go test` on the changed packages and the ones that import them. `--race` adds the race detector |

## Other commands

| Command | What it does |
|---|---|
| `go-gates check` | the checks above |
| `go-gates hook` | answers an AI agent's harness that asks whether the agent may stop (see [hook](docs/hook.md)) |
| `go-gates arch [ROOT]` | checks that a Go service keeps the layered layout of the [go-service-architecture skill](https://github.com/fascari/skills/tree/main/skills/go/go-service-architecture) |
| `go-gates ide --url URL --project DIR FILE...` | runs the inspections of a JetBrains IDE on each file |
| `go-gates golangci-config` | prints the default golangci-lint config |
| `go-gates rules` | prints [the style rules](docs/rules.md) of the version you run |
| `go-gates version` | prints the version |

Run `go-gates <command> -h` for the options of `check`, `arch` and `ide`. Everything else is in [docs/](docs).

## Documentation

- [Reading the output](docs/output.md): a sample, what each status means and the exit codes
- [check](docs/check.md): every flag, what counts as "the change", and how it reads your CI setup
- [hook](docs/hook.md): what it answers to an agent's harness
- [Style rules](docs/rules.md): each rule, its code and whether it fails the run
- [arch, ide and the small commands](docs/commands.md)
- [What it never does](docs/safety.md), and which Go it runs your checks with
- [Development](docs/development.md): build and test go-gates itself

## License

MIT, see [LICENSE](LICENSE).

The banner is based on the [Go Gopher](https://go.dev/blog/gopher) by Renée French, licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
