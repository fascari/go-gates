# check

`go-gates check` runs the checks on a Go change, in this order: format (`gofmt`), `go vet`, project checks, `golangci-lint`, style rules, tests.

```bash
go-gates check --base origin/main --race
```

## What "the change" is

By default, the Go files that differ from `HEAD`, uncommitted and untracked ones included. A removed Go file and a change to `go.mod`, `go.sum`, `go.work` or `go.work.sum` count too. With `--base REF`, every Go file that differs from the merge base of `REF` and `HEAD`. With `--all`, the whole module.

A change can break a package it does not touch. So `go vet` and the tests also read every package that imports a changed one, directly or not, and the ones that imported a package the change removed. A changed file that is not Go, such as an embedded one or a C header, counts for the package it sits in. A package that none of this reaches is not read, so one that cannot build does not fail a change that has nothing to do with it. When `go.mod`, `go.sum`, `go.work` or `go.work.sum` changes, or with `--all`, both read the whole module.

Format, lint and the style rules read only the changed files. Lint and the style rules fail only on what the change adds or edits (see [old code](#old-code)).

A changed file that belongs to a nested module is not checked. `check` names that module in a `WARN` line, and `--root` checks it.

When the change has none of these, `check` says so and exits 0 without running any check, unless you pass `--all`.

## Flags

| Flag | What it does |
|---|---|
| `--root DIR` | the project to check, which must hold a `go.mod` (default: the current directory) |
| `--base REF` | compare against the merge base with `REF` instead of `HEAD` |
| `--all` | check every package instead of the changed ones |
| `--no-test` | skip the tests |
| `--race` | run the tests with the race detector |
| `--integration` | also run tests tagged `integration`. The other checks always read files with that tag |
| `--added-only` | with `--base`, leave out the style findings the change did not make, for reviewing a pull request |
| `--repo-lint CMD` | run a check your CI runs, with `bash`, from `--root`. It must pass |
| `--ci-only NAME` | name a CI check that cannot run here. It is printed as `NOT RUN`, never as a pass |
| `--ci-source FILE` | a CI file the recorded checks came from. If it changed after `--config-date`, `check` warns |
| `--config-date DATE` | the date, as `YYYY-MM-DD`, the checks were recorded |
| `--waive LIST` | style codes or linters your project chose not to follow. A waived check warns |
| `--config FILE` | read the project's checks from `FILE` instead of the default path |
| `--no-config` | read no config file |

`--repo-lint`, `--ci-only`, `--ci-source`, `--config-date` and `--waive` take the place of the config file, so the file is not read when you pass any of them. `--config` cannot be combined with `--no-config` or with any of those five. `check` then exits 2 and says so.

## Which lint config it uses

`golangci-lint` must be installed, in one of the places in [where it looks for tools](#where-it-looks-for-tools). Without it the check fails, unless the project waived `golangci-lint`.

The lint check uses your project's golangci-lint config, else `~/.config/agent-skills/golangci.yml` (or `$AGENT_SKILLS_CONFIG_DIR/golangci.yml`), else the config bundled in go-gates, which `go-gates golangci-config` prints. The output names which one ran. Without `--all`, lint reports only findings on lines the change adds or edits.

## Packages this machine cannot build

A package that uses cgo needs a C compiler, and often a C library that `pkg-config` finds. When `go vet` fails because this machine lacks one of them, `check` prints a `FAIL` line named `packages this machine cannot build`, with the packages of the change that need it and what is missing. It then leaves those packages out of vet, lint, the style rules and the tests, and checks the others as usual.

The run exits 1, because those packages were not checked. The [hook](hook.md) tells the user and does not block the agent for it.

Any other error is a failure of the check that found it. That includes a C header that is not found, because the code may name it wrong.

## Where it looks for tools

A coding agent often starts with a short `PATH`. So before it runs any tool or project check, go-gates adds the directories below to the end of the `PATH` it uses and gives to the commands it runs, when they exist and are not there yet. What is already on your `PATH` always wins, and your shell files are not touched.

| Directory | Where |
|---|---|
| mise shims | `$MISE_DATA_DIR/shims`, else `$XDG_DATA_HOME/mise/shims`, else `~/.local/share/mise/shims` |
| asdf shims | `$ASDF_DATA_DIR/shims`, else `~/.asdf/shims` |
| `go install` | `$GOBIN`, else the `bin` directory of each `$GOPATH` entry, else `~/go/bin` |
| system | `/opt/homebrew/bin` and `/usr/local/bin` |

Only environment variables are read, so a `GOBIN` set with `go env -w` is not seen.

When a tool is in none of them, the output names it. A mise or asdf shim with no version set for the project counts as a missing tool, and the output says so. For `golangci-lint` alone, go-gates then goes on to the next directory. To install it:

```bash
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
```

## Old code

Without `--all`, a `HARD` style finding fails the run only when the change makes it. One that was there before becomes a `WARN` that ends in `(existing code)`. What decides depends on the rule:

| Rules | The change makes the finding when |
|---|---|
| most rules | it adds or edits the reported line |
| S15, S19, S22, S23, S24, S30, S31, S32, S33, S36 | it touches any line that causes the finding, such as the log and the return of S23, or the signature of S19. Removing the line that prevented it counts too |
| S1, S2, S25, S26, S27 | it adds or renames the file, or creates the violation, for example by removing the last test or the source file of a test |
| S20 | the file did not import that domain before |
| S45, S46, S47 | the file did not have that comment, with the same text, before. Moving it, or editing the code next to it, does not count |
| S28 | it adds or edits the call, or removes the build constraint |

An untracked file is all new. In a file renamed in git, the code it kept is old. Run `git add` after a plain `mv`, since git cannot tell an untracked file was renamed.

Three cases are read as old code, because nothing in the lines shows them: a function that falls to one caller because another caller was removed (S30), a function that becomes exported or starts to take a context (S31), and a project that starts to generate mocks (S7). `--all` reports them.

## Files with a build tag

`go vet`, `golangci-lint` and the style rules always read files tagged `integration`, even without `--integration`. That flag only decides whether the integration tests run, since they may need a database or a container. `go vet` runs without the tag and then with it, so files marked `!integration` are read too. Each run finds the packages that import the change with its own tags.

Tags in `GOFLAGS`, and for lint the ones in the golangci-lint config, are kept. A file that needs another tag or another system is not read. The style rules report it as `WARN SKIP`, so you know it was not checked.

## The repo config

`check` can read the checks your CI runs, the CI files, the waivers and the date they were recorded from the `## Go` section of `${AGENT_SKILLS_CONFIG_DIR:-$HOME/.config/agent-skills}/repos/<owner>-<repo>.md`. The `<owner>-<repo>` part comes from the `origin` remote, in any of the forms `git@host:owner/repo.git`, `ssh://git@host:22/owner/repo.git` and `https://host/owner/repo`, with or without `.git`. The [setup-go-skills skill](https://github.com/fascari/skills) writes the section. Only that section is read, up to the next `## ` heading:

| Label | Becomes |
|---|---|
| `CI checks:` bullets | `- CI only: <name> (CI: file:line), <why>` is a `--ci-only`. Any other bullet, minus its trailing ` (CI: file:line)`, is a `--repo-lint` |
| `CI sources:` | the `--ci-source` files, separated by spaces |
| `Updated:` | the `--config-date` |
| `Domains:` | the directories that hold a domain each, separated by spaces, for rules S20 and S31, or `none`. It has no flag, so it is read even when a check flag takes the place of the file |
| `Doc comments:` | `required by the linter`, or `none`, the default. See [doc comments](#doc-comments). Like `Domains:`, it is read even when a check flag takes the place of the file |
| `Waivers:` bullets | the part before the first `:` is a `--waive`. `Waivers: none` means no waivers |

The file is refused with exit 2, before any check, when it would be only partly understood: a label that is not one of the above or `Go version:`, `Test:`, `golangci config:` and `Mocks:`, a value written on the line of a bullet list, a domain that is not a directory of the module, another value for `Doc comments:`, or a waiver such as `S99` that names no rule.

The second line of the output, right after the header, says which file was used or why none was:

| Second line | When |
|---|---|
| `config: <path>` | the file was read |
| `config: none (run the setup-go-skills skill)` | there is no `origin` remote, or no file for it |
| `config: none (<path> has no ## Go section, run the setup-go-skills skill)` | the file has no `## Go` section |
| `config: none (--no-config)` | you passed `--no-config` |
| `config: not read, the check flags on the command line are used` | you passed any of the five flags that take the place of the file. When the file holds `Domains:` or `Doc comments:`, the line also says that those were read |
| `config: not read, running inside a go-gates run` | `check` was started by a go-gates run, which sets `GO_GATES_NESTED=1` for every process it starts, and no `--config` was given. Any other value of `GO_GATES_NESTED`, such as `0`, does not count |

When no check is recorded, the project checks line stays `SKIPPED  project checks: none recorded`.

A recorded check runs as written, so one that holds a placeholder such as `<service>` would be read by the shell as a redirect and prove nothing. `check` stops with exit 2 before any check, names the file and the command on stderr, and does not guess the service. Rerun the setup-go-skills skill so the file holds runnable commands, or pass `--repo-lint`. A `<` used as a redirect, as in `cmd < file`, is not a placeholder.

The nested rule is what lets a repository record, as its own check, a command that runs go-gates on itself, as this one does: the nested run does not read the file again, so it cannot start itself forever. A `--config FILE` given on the command line is still read, because a recorded check does not pass one.

## Domains

Rule S20 reports a domain that imports another, and S31 a domain operation that returns a sentinel error with no context. Every directory under `internal/app/` counts as a domain. In any other layout, list them in the repo config, relative to the module root:

```text
Domains: internal/loan internal/catalog
```

With neither, both rules check nothing and a `WARN` line says so. Write `Domains: none` when the project has no domains. A composition root that connects the domains is not a domain, so leave it out of the list.

## Doc comments

Rule S45 reports a comment that gives no reason, and most doc comments give none. When the linter of the project demands them, record it in the repo config:

```text
Doc comments: required by the linter
```

S45 then accepts a doc comment of one line right above an exported declaration. A longer one, and any other comment, still has to give a reason.

## Output and logs

Each check except the style rules prints its first 40 lines and how many more the log holds. `golangci-lint` runs with no limit on repeated findings and without the source lines. The style rules print every finding. The full output of every check goes to the log file named in the last line, in the operating system's temp directory.

Each check prints how long it took, as in `[1.5s]`, and the last line the time of the whole run. The log lists every check too, passed and skipped ones included, and a `setup` line with the time spent before the first one.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no check failed, or the change has no Go file |
| 1 | a check failed, or the run was interrupted |
| 2 | usage error, such as an unknown `--base`, a root that is not a Go module, a `--config` that is not a file, a recorded check with a placeholder, or a repo config that names what does not exist |
