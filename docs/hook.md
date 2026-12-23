# hook

`go-gates hook` answers the harness of a coding agent, which runs it each time the agent is about to stop. It runs the checks of [check](check.md) on everything that changed since the default branch, committed or not, so an agent cannot call a change done while a check fails.

The default branch is the first of `origin/HEAD`, `origin/main`, `origin/master`, `main` and `master` that exists and shares history with `HEAD`. The remote one comes first, so commits made on the default branch itself are checked until they are pushed. Without any of them, only what differs from `HEAD` is checked.

It reads one JSON object from stdin, always exits 0 and prints at most one JSON object on stdout.

| Field read from stdin | Use |
|---|---|
| `cwd` | where the agent works. The module is the nearest directory up that holds a `go.mod`. Without it, the working directory is used |
| `session_id` | counts the blocks of each session apart |
| `stop_hook_active` | without a `session_id`, `false` starts a new count |

Every field is optional, other fields are ignored, and an empty or malformed stdin is accepted.

| Answer | When |
|---|---|
| nothing | the checks passed, or there was nothing to do |
| `{"decision":"block","reason":"..."}` | a check failed. The reason lists what to fix, at most 20 lines for each check and 60 in all, how many lines were left out, and the log. A check that could not run, such as lint without `golangci-lint`, is always named there in a `NOT RUN` line. Style findings on code that was there before the change are never sent |
| `{"systemMessage":"go-gates passed..."}` | only lint findings of the user's config or the bundled one are left. See [lint the project does not enforce](#lint-the-project-does-not-enforce) |
| `{"systemMessage":"go-gates still fails..."}` | the agent stopped again with the same files after a block, or was already blocked 3 times in a row in the session. A pass ends the row |
| `{"systemMessage":"go-gates verified nothing..."}` | nothing failed, but something could not be checked: a missing tool, a broken config, a wrong flag, an internal error or the time limit |

There is nothing to do when no `go.mod` is found, when nothing that `check` counts as a change differs from the default branch, or when the [repo config](check.md#the-repo-config) of the repository has no `## Go` section. That section is the opt-in, so the hook can be registered once for every project.

The harness may start the hook with a short `PATH`. go-gates adds the usual directories of mise, asdf, `go install` and Homebrew to the end of it, as `check` does. See [where it looks for tools](check.md#where-it-looks-for-tools).

`--timeout` sets the time limit, 5 minutes by default. Keep it below the limit of the harness, which would end the hook with no answer.

## Lint the project does not enforce

When the project has no golangci-lint config, `check` uses the user's or the one bundled in go-gates, and the CI of the project knows neither. `check` still fails on those findings. The hook does not block on them:

- When something else blocks, the reason lists them last, under a line that tells the agent to leave them alone and report them to the user.
- When they are the only findings, the answer is a `systemMessage`, once in a session while the findings stay the same. A finding that only moved to another line is the same one.

A golangci-lint config of the project blocks as any other check.

## What it remembers

A tree that passed is not checked again, and what the user should know about it is kept with it. The memory is in `go-gates/hook` under the user's cache directory, never in the repository. Its key covers `HEAD`, the commit it is compared with, every uncommitted file that git does not ignore, the go-gates binary, the repo config and the user's golangci config. It does not cover ignored files, environment variables or the versions of other tools. Entries are dropped after 30 days.
