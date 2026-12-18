//go:build integration

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	binary string
)

type (
	invocation struct {
		root string
		args []string
		env  []string
	}
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "go-gates-e2e.*")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()
	binary = filepath.Join(dir, "go-gates")
	out, err := exec.CommandContext(context.Background(), "go", "build", "-o", binary, ".").CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "building go-gates: %v\n%s", err, out)
		return
	}
	m.Run()
}

func TestCheck_ShouldPassEveryGateOnACleanModule(t *testing.T) {
	out, exit := check(t, invocation{
		root: copyFixture(t, "clean"),
		args: everything(slices.Concat([]string{"--race"}, waive("golangci-lint"))...),
	})

	require.Equal(t, 0, exit, out)
	for _, want := range []string{"PASS     format (gofmt)", "PASS     vet", "PASS     tests"} {
		require.Contains(t, out, want)
	}
}

func TestCheck_ShouldStopWithAUsageError(t *testing.T) {
	committed := newRepo(t, "1.26", map[string]string{
		"x.go": "package x\n\nfunc a( ) {}\n",
	})
	tests := []struct {
		name     string
		root     string
		args     []string
		wantOut  string
		denyText string
	}{
		{
			name:     "should stop when the base is not a commit",
			root:     committed,
			args:     untested("--base", "origin/does-not-exist"),
			wantOut:  "--base origin/does-not-exist is not a commit",
			denyText: "nothing to check",
		},
		{
			name:    "should stop when the root is not a module",
			root:    t.TempDir(),
			wantOut: "no go.mod in",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, exit := check(t, invocation{
				root: tt.root,
				args: tt.args,
			})

			require.Equal(t, 2, exit, out)
			require.Contains(t, out, tt.wantOut)
			if tt.denyText != "" {
				require.NotContains(t, out, tt.denyText)
			}
		})
	}
}

func TestCheck_ShouldExplainAMissingHistoryInOneLine(t *testing.T) {
	noCommits := newModule(t, "", nil)
	git(t, noCommits, "init", "-q")
	tests := []struct {
		name    string
		root    string
		wantOut string
	}{
		{
			name:    "should name the cause when the root is outside git",
			root:    newModule(t, "", nil),
			wantOut: "is not inside a git work tree; pass --all to check the whole module\n",
		},
		{
			name:    "should name the cause when the repository has no commits",
			root:    noCommits,
			wantOut: "has no commits yet; pass --all to check the whole module\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, exit := check(t, invocation{
				root: tt.root,
			})

			require.Equal(t, 2, exit, out)
			require.Equal(t, 1, strings.Count(out, "\n"), out)
			require.True(t, strings.HasSuffix(out, tt.wantOut), out)
		})
	}
}

func TestCheck_ShouldReportNothingToDoWhenNoGoFileChanged(t *testing.T) {
	out, exit := check(t, invocation{
		root: newRepo(t, "1.22", nil),
	})

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "no changed Go files")
}

func TestCheck_ShouldPrintItsUsageOnStdout(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), binary, checkArgs("-h")...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	require.NoError(t, cmd.Run())
	require.Contains(t, stdout.String(), "Usage: go-gates check")
	require.Empty(t, stderr.String())
}

func TestCheck_ShouldGateOnlyTheFilesDotDotDotReaches(t *testing.T) {
	root := newModule(t, "1.26", map[string]string{
		"testdata/bad.go": "package bad\nfunc  F( ) {}\n",
		"nested/go.mod":   "module example.com/nested\n",
		"nested/n.go":     "package nested\nfunc  G( ) {}\n",
	})

	out, exit := check(t, invocation{
		root: root,
		args: withoutLintAndTests(),
	})

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "PASS     format (gofmt)")
}

func TestCheck_ShouldNotChangeTheAnalyzedProject(t *testing.T) {
	tests := []struct {
		name    string
		goflags string
	}{
		{
			name:    "should leave the files as they were when GOFLAGS is not set",
			goflags: "",
		},
		{
			name:    "should leave the files as they were when GOFLAGS selects mod mode",
			goflags: "-mod=mod",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newModule(t, "", nil)
			before := snapshot(t, root)

			out, exit := check(t, invocation{
				root: root,
				args: withoutLintAndTests(),
				env:  []string{"GOFLAGS=" + tt.goflags},
			})

			require.Equal(t, 0, exit, out)
			require.Equal(t, before, snapshot(t, root))
		})
	}
}

func TestCheck_ShouldFailWhenTheProjectToolchainIsUnavailable(t *testing.T) {
	out, exit := check(t, invocation{
		root: newModule(t, "1.99", nil),
		args: withoutLintAndTests(),
		env:  []string{"GOTOOLCHAIN=auto", "GOPROXY=off"},
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     vet")
	require.Contains(t, out, "FAIL     style rules")
	require.Contains(t, out, "go1.99")
}

func TestCheck_ShouldRunTheAnalyzersUnderAnOlderGo(t *testing.T) {
	olderGo := os.Getenv("GO_GATES_OLDER_GO")
	if olderGo == "" {
		t.Skip("GO_GATES_OLDER_GO is not set")
	}
	root := copyFixture(t, "analyzers")
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/analyzers\n\ngo 1.26\n")

	out, _ := check(t, invocation{
		root: root,
		args: withoutLintAndTests(),
		env: []string{
			"PATH=" + olderGo + string(os.PathListSeparator) + os.Getenv("PATH"),
			"GOTOOLCHAIN=local",
		},
	})

	require.Contains(t, out, "PASS     vet")
	require.Contains(t, out, "WARN  S18  goroutine.go:8")
}

func TestCheck_ShouldGradeEachFixture(t *testing.T) {
	tests := []struct {
		name       string
		fixture    string
		args       []string
		wantExit   int
		wantOutput []string
	}{
		{
			name:     "should pass when the project is clean",
			fixture:  "clean",
			wantExit: 0,
			wantOutput: []string{
				"PASS     format (gofmt)",
				"PASS     vet",
				"PASS     style rules (0 hard, 0 warn, 2 file(s) checked)",
			},
		},
		{
			name:     "should fail when a rule finds hard violations",
			fixture:  "violations",
			wantExit: 1,
			wantOutput: []string{
				"FAIL     style rules (7 hard, 8 warn, 5 file(s) checked)",
				"HARD  S1   bad_name.go:1",
				"HARD  S2   export_test.go:1",
				"HARD  S3   rules_test.go:23",
				"HARD  S6   rules_test.go:20",
				"HARD  S8   lib.go:10",
				"HARD  S13  lib.go:18",
				"HARD  S17  rules_test.go:20",
			},
		},
		{
			name:     "should mark a script finding when the project waived its rule",
			fixture:  "violations",
			args:     waive("S11"),
			wantExit: 1,
			wantOutput: []string{
				"S11  lib.go:1",
				"(waived by the project)",
			},
		},
		{
			name:     "should fail when an analyzer finds a hard violation",
			fixture:  "analyzers",
			wantExit: 1,
			wantOutput: []string{
				"FAIL     style rules (2 hard, 1 warn, 2 file(s) checked)",
				"HARD  S15  modern.go:15",
				"HARD  S17  modern.go:19",
				"WARN  S18  goroutine.go:8",
			},
		},
		{
			name:     "should pass and say so when the project waived the hard rules",
			fixture:  "analyzers",
			args:     waive("S15,S17"),
			wantExit: 0,
			wantOutput: []string{
				"PASS     style rules (0 hard, 3 warn, 2 file(s) checked)",
				"WARN  S15  modern.go:15  nested append; use slices.Concat (waived by the project)",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, exit := check(t, invocation{
				root: copyFixture(t, tt.fixture),
				args: withoutLintAndTests(tt.args...),
			})

			require.Equal(t, tt.wantExit, exit, out)
			for _, want := range tt.wantOutput {
				require.Contains(t, out, want)
			}
		})
	}
}

func TestCheck_ShouldFireEveryScriptRuleOnTheViolations(t *testing.T) {
	out, _ := check(t, invocation{
		root: copyFixture(t, "violations"),
		args: withoutLintAndTests(),
	})

	require.Subset(t, findingCodes(out), []string{"S2", "S3", "S5", "S6", "S7", "S9", "S10", "S11", "S12", "S13"})
}

func TestCheck_ShouldFailOnHandWrittenDoublesOnlyWhenMocksAreGenerated(t *testing.T) {
	root := copyFixture(t, "violations")
	before, _ := check(t, invocation{
		root: root,
		args: withoutLintAndTests(),
	})
	writeFile(t, filepath.Join(root, ".mockery.yaml"), "all: true\n")

	after, _ := check(t, invocation{
		root: root,
		args: withoutLintAndTests(),
	})

	require.Contains(t, before, "WARN  S7")
	require.Contains(t, after, "HARD  S7")
}

func TestCheck_ShouldPassWhenOnlyWarningsWereFound(t *testing.T) {
	root := newRepo(t, "1.26", nil)
	writeFile(t, filepath.Join(root, "w.go"), "package x\n\nfunc Any(v interface{}) {\n\t_ = v\n}\n")

	out, exit := check(t, invocation{
		root: root,
		args: lintless(),
	})

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "PASS     style rules (0 hard, 1 warn, 1 file(s) checked)")
	require.Contains(t, out, "WARN  S12  w.go:3")
}

func TestCheck_ShouldReportOnlyAddedLinesWithAddedOnly(t *testing.T) {
	nested := func(a, b int) string {
		return fmt.Sprintf("\treturn append(append([]int(nil), %d), %d)\n", a, b)
	}
	tests := []struct {
		name     string
		before   string
		after    string
		wantOld  string
		wantLine string
	}{
		{
			name:     "should report a script rule when the change adds a function",
			before:   "package x\n\nfunc a() int { return 1 }\n",
			after:    "package x\n\nfunc a() int { return 1 }\n\nfunc b() int { return 2 }\n",
			wantOld:  "y.go:3",
			wantLine: "HARD  S13  y.go:5",
		},
		{
			name:     "should report an analyzer when the change adds a function",
			before:   "package x\n\nfunc a() []int {\n" + nested(1, 2) + "}\n",
			after:    "package x\n\nfunc a() []int {\n" + nested(1, 2) + "}\n\nfunc b() []int {\n" + nested(3, 4) + "}\n",
			wantOld:  "y.go:4",
			wantLine: "HARD  S15  y.go:8",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRepo(t, "1.26", map[string]string{
				"y.go": tt.before,
			})
			writeFile(t, filepath.Join(root, "y.go"), tt.after)

			all, _ := check(t, invocation{
				root: root,
				args: lintless(),
			})
			added, _ := check(t, invocation{
				root: root,
				args: lintless("--base", "HEAD", "--added-only"),
			})

			require.Contains(t, all, tt.wantOld)
			require.NotContains(t, added, tt.wantOld)
			require.Contains(t, added, tt.wantLine)
		})
	}
}

func TestCheck_ShouldReadATaggedFileOnlyWithItsTag(t *testing.T) {
	root := newModule(t, "1.26", map[string]string{
		"i.go": "//go:build integration\n\npackage x\n\nfunc a() []int {\n\treturn append(append([]int(nil), 1), 2)\n}\n",
	})

	without, _ := check(t, invocation{
		root: root,
		args: withoutLintAndTests(),
	})
	tagged, _ := check(t, invocation{
		root: root,
		args: withoutLintAndTests("--integration"),
	})

	require.Contains(t, without, "WARN  SKIP i.go:1  not read by the analyzers")
	require.NotContains(t, without, "HARD  S15")
	require.Contains(t, tagged, "HARD  S15  i.go:6")
	require.NotContains(t, tagged, "WARN  SKIP")
}

func TestCheck_ShouldSkipWhatTheRulesMustNotRead(t *testing.T) {
	nested := "func a() []int {\n\treturn append(append([]int(nil), 1), 2)\n}\n"
	tests := []struct {
		name      string
		goVersion string
		file      string
		text      string
	}{
		{
			name:      "should skip a file when a tool generated it",
			goVersion: "1.26",
			file:      "gen.go",
			text:      "// Code generated by a tool. DO NOT EDIT.\n\npackage x\n\n" + nested,
		},
		{
			name:      "should skip an idiom when the go.mod version does not allow it",
			goVersion: "1.21",
			file:      "old.go",
			text:      "package x\n\n" + nested,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _ := check(t, invocation{
				root: newModule(t, tt.goVersion, map[string]string{
					tt.file: tt.text,
				}),
				args: withoutLintAndTests(),
			})

			require.NotContains(t, out, "S15")
		})
	}
}

func TestCheck_ShouldNameTheGolangciConfigItUses(t *testing.T) {
	requireGolangci(t)
	root := changedRepo(t)
	userDir := t.TempDir()
	run := func() string {
		out, _ := check(t, invocation{
			root: root,
			args: untested(),
			env:  userConfigDir(userDir),
		})
		return out
	}

	kit := run()
	writeFile(t, filepath.Join(userDir, "golangci.yml"), "version: \"2\"\n")
	user := run()
	writeFile(t, filepath.Join(root, ".golangci.yml"), "version: \"2\"\n")
	project := run()

	require.Contains(t, kit, "golangci-lint, kit config")
	require.Contains(t, user, "golangci-lint, user config")
	require.Contains(t, project, "golangci-lint, project config")
}

func TestCheck_ShouldApplyTheUserConfigInPlaceOfTheKit(t *testing.T) {
	requireGolangci(t)
	root := changedRepo(t)
	writeFile(t, filepath.Join(root, "global.go"), "package x\n\nvar Global = 1\n")
	userDir := t.TempDir()
	writeFile(t, filepath.Join(userDir, "golangci.yml"),
		"version: \"2\"\nlinters:\n  default: none\n  enable:\n    - gochecknoglobals\n")

	out, exit := check(t, invocation{
		root: root,
		args: untested(),
		env:  userConfigDir(userDir),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     lint (golangci-lint, user config)")
}

func TestCheck_ShouldWarnWhenTheProjectWaivedGolangci(t *testing.T) {
	requireGolangci(t)
	root := copyFixture(t, "clean")
	writeFile(t, filepath.Join(root, "global.go"),
		"package clean\n\nvar counter = 0\n\nfunc Count() int {\n\treturn counter\n}\n")
	userDir := t.TempDir()
	run := func(extra ...string) (string, int) {
		return check(t, invocation{
			root: root,
			args: everything(untested(extra...)...),
			env:  userConfigDir(userDir),
		})
	}

	failing, _ := run()
	waived, exit := run(waive("golangci-lint")...)

	require.Contains(t, failing, "FAIL     lint (golangci-lint")
	require.Equal(t, 0, exit, waived)
	require.Regexp(t, `WARN     lint \(golangci-lint.*\(waived by the project\)`, waived)
	require.Contains(t, waived, "full output in ")
}

func TestCheck_ShouldLintOnlyWhatTheChangeAdds(t *testing.T) {
	requireGolangci(t)
	root := newRepo(t, "1.26", map[string]string{
		"old.go": "package x\n\nvar Old = 1\n",
	})
	writeFile(t, filepath.Join(root, "old.go"), "package x\n\nvar Old = 1\n\nvar Edited = 2\n")
	writeFile(t, filepath.Join(root, "new.go"), "package x\n\nvar Fresh = 3\n")
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(root, link))

	out, _ := check(t, invocation{
		root: link,
		args: untested(),
		env:  userConfigDir(t.TempDir()),
	})

	detail := withLog(t, out)
	require.Contains(t, detail, "old.go:5")
	require.Contains(t, detail, "new.go:3")
	require.NotContains(t, detail, "old.go:3")
}

func TestCheck_ShouldEnforceTheKitRulesTheGoVersionAllows(t *testing.T) {
	requireGolangci(t)
	files := map[string]string{
		"pointer_helper.go": "package x\n\nimport \"os\"\n\nfunc ptr[T any](v T) *T {\n\treturn &v\n}\n\n" +
			"func Cfg() *int {\n\treturn ptr(30)\n}\n\nfunc Die() {\n\tos.Exit(1)\n}\n",
		"x_test.go": "package x\n\nimport (\n\t\"context\"\n\t\"testing\"\n\t\"time\"\n)\n\n" +
			"func TestX(t *testing.T) {\n\t_ = context.Background()\n\ttime.Sleep(time.Millisecond)\n}\n",
	}
	tests := []struct {
		name      string
		goVersion string
		want      []string
		deny      []string
	}{
		{
			name:      "should catch the former style greps when go.mod allows them",
			goVersion: "1.26",
			want: []string{
				`(?m)^\s+pointer_helper\.go:\d+:\d+: filename-format`,
				`(?m)^\s+pointer_helper\.go:\d+:\d+: deep-exit: calls to os\.Exit`,
				`call of ptr\(x\) can be simplified to new\(x\) \(modernize\)`,
				`could be replaced by t\.Context\(\) .*\(usetesting\)`,
				"x_test\\.go:\\d+:\\d+: use of `time\\.Sleep` forbidden",
			},
		},
		{
			name:      "should leave idioms alone when go.mod does not allow them",
			goVersion: "1.21",
			deny: []string{
				`modernize`,
				`usetesting`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _ := check(t, invocation{
				root: newModule(t, tt.goVersion, files),
				args: everything(untested()...),
				env:  userConfigDir(t.TempDir()),
			})

			detail := withLog(t, out)
			require.Contains(t, detail, "golangci-lint, kit config")
			for _, pattern := range tt.want {
				require.Regexp(t, pattern, detail)
			}
			for _, pattern := range tt.deny {
				require.NotRegexp(t, pattern, detail)
			}
		})
	}
}

func TestCheck_ShouldHonorTheProjectChecks(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantExit   int
		wantOutput []string
	}{
		{
			name:     "should fail when a project check fails",
			args:     []string{"--repo-lint", "echo broken; exit 3"},
			wantExit: 1,
			wantOutput: []string{
				"FAIL     project check: echo broken; exit 3\n           broken",
			},
		},
		{
			name:     "should report a check as not run when it runs only in CI",
			args:     []string{"--repo-lint", "true", "--ci-only", "image build"},
			wantExit: 0,
			wantOutput: []string{
				"PASS     project check: true",
				"NOT RUN  CI check: image build (runs only in CI)",
				"1 CI-only check(s) not run",
			},
		},
		{
			name:     "should skip the checks when none were recorded",
			wantExit: 0,
			wantOutput: []string{
				"SKIPPED  project checks: none recorded",
			},
		},
		{
			name:     "should run the gates when the last argument ends in cfg",
			args:     []string{"--ci-source", "ci.cfg"},
			wantExit: 0,
			wantOutput: []string{
				"PASS     style rules (0 hard, 0 warn, 2 file(s) checked)",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, exit := check(t, invocation{
				root: copyFixture(t, "clean"),
				args: withoutLintAndTests(tt.args...),
			})

			require.Equal(t, tt.wantExit, exit, out)
			for _, want := range tt.wantOutput {
				require.Contains(t, out, want)
			}
		})
	}
}

func TestCheck_ShouldWarnWhenACIFileChangedAfterTheChecksWereRecorded(t *testing.T) {
	root := newRepo(t, "1.26", map[string]string{
		"ci.yml": "steps: []\n",
	})
	run := func(recorded string) string {
		out, _ := check(t, invocation{
			root: root,
			args: withoutLintAndTests("--ci-source", "ci.yml", "--config-date", recorded),
		})
		return out
	}

	stale := run("2000-01-01")
	fresh := run("2999-01-01")

	require.Regexp(t,
		`WARN     CI file ci\.yml changed on \d{4}-\d{2}-\d{2}, after the checks were recorded on 2000-01-01`, stale)
	require.NotContains(t, fresh, "CI file ci.yml changed")
}

func TestCheck_ShouldWarnWhenTheHistoryOfACIFileCannotBeRead(t *testing.T) {
	out, _ := check(t, invocation{
		root: newModule(t, "1.26", nil),
		args: withoutLintAndTests("--ci-source", "ci.yml", "--config-date", "2026-01-01"),
	})

	require.Contains(t, out, "WARN     cannot tell when CI file ci.yml last changed")
}

func TestCheck_ShouldStopTheGatesWhenTerminated(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	args := withoutLintAndTests("--repo-lint", "sleep 30 & echo $! > "+pidFile+"; wait")
	root := []string{"--root", copyFixture(t, "clean")}
	cmd := exec.CommandContext(t.Context(), binary, checkArgs(slices.Concat(root, args)...)...)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	lines := bufio.NewScanner(stdout)
	for lines.Scan() && !strings.HasPrefix(lines.Text(), "PASS     vet") {
		continue
	}
	require.Eventually(t, func() bool {
		_, err := os.Stat(pidFile)
		return err == nil
	}, 10*time.Second, 50*time.Millisecond)

	require.NoError(t, cmd.Process.Signal(syscall.SIGTERM))
	var rest strings.Builder
	for lines.Scan() {
		rest.WriteString(lines.Text() + "\n")
	}
	waitErr := cmd.Wait()

	require.NotEqual(t, 0, exitCode(t, waitErr))
	require.Contains(t, rest.String(), "go-gates: interrupted")
	require.NotContains(t, rest.String(), "style rules")
	require.False(t, isRunning(t, pidFile))
}

func TestGoRun_ShouldNameTheRealExitCodeOnStderr(t *testing.T) {
	args := checkArgs("--root", newRepo(t, "", nil), "--base", "origin/does-not-exist")
	cmd := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"run", "."}, args)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr

	err := cmd.Run()

	require.Equal(t, 1, exitCode(t, err))
	require.Contains(t, stderr.String(), "--base origin/does-not-exist is not a commit")
	require.Contains(t, stderr.String(), "exit status 2")
}

func TestGoRun_ShouldRefuseToGateItsOwnModule(t *testing.T) {
	args := slices.Concat([]string{"run", "-C", filepath.Join("..", ".."), "./cmd/go-gates"},
		checkArgs(everything(untested()...)...))

	out, err := exec.CommandContext(t.Context(), "go", args...).CombinedOutput()

	require.Error(t, err)
	require.Contains(t, string(out), "pass --root")
}

func TestExecute_ShouldExplainAUsageError(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), binary, "nope").CombinedOutput()

	require.Equal(t, 2, exitCode(t, err))
	require.Contains(t, string(out), `unknown command "nope"`)
}

func check(t *testing.T, in invocation) (string, int) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binary, checkArgs(slices.Concat([]string{"--root", in.root}, in.args)...)...)
	cmd.Env = slices.Concat(os.Environ(), gitIsolation(), in.env)
	out, err := cmd.CombinedOutput()
	return string(out), exitCode(t, err)
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode()
	}
	require.NoError(t, err)
	return 0
}

func checkArgs(args ...string) []string {
	return slices.Concat([]string{"check"}, args)
}

func everything(args ...string) []string {
	return slices.Concat([]string{"--all"}, args)
}

func untested(args ...string) []string {
	return slices.Concat([]string{"--no-test"}, args)
}

func waive(list string) []string {
	return []string{"--waive", list}
}

func lintless(args ...string) []string {
	return untested(slices.Concat(waive("golangci-lint"), args)...)
}

func withoutLintAndTests(args ...string) []string {
	return everything(lintless(args...)...)
}

func userConfigDir(dir string) []string {
	return []string{"AGENT_SKILLS_CONFIG_DIR=" + dir}
}

func requireGolangci(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		t.Skip("golangci-lint is not installed")
	}
}

func copyFixture(t *testing.T, name string) string {
	t.Helper()
	dst := t.TempDir()
	require.NoError(t, os.CopyFS(dst, os.DirFS(filepath.Join("..", "..", "testdata", "fixtures", name))))
	return dst
}

func newModule(t *testing.T, goVersion string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	gomod := "module example.com/x\n"
	if goVersion != "" {
		gomod += "\ngo " + goVersion + "\n"
	}
	all := map[string]string{
		"go.mod": gomod,
		"x.go":   "package x\n",
	}
	maps.Copy(all, files)
	names := slices.Sorted(maps.Keys(all))
	for _, name := range names {
		writeFile(t, filepath.Join(root, name), all[name])
	}
	return root
}

func newRepo(t *testing.T, goVersion string, files map[string]string) string {
	t.Helper()
	root := newModule(t, goVersion, files)
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "init")
	return root
}

func changedRepo(t *testing.T) string {
	t.Helper()
	root := newRepo(t, "1.26", nil)
	writeFile(t, filepath.Join(root, "f.go"), "package x\n\nfunc F() {}\n")
	return root
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	identity := []string{"-c", "user.name=test", "-c", "user.email=test@example.com"}
	cmd := exec.CommandContext(t.Context(), "git", slices.Concat(identity, args)...)
	cmd.Dir = dir
	cmd.Env = slices.Concat(os.Environ(), gitIsolation())
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func gitIsolation() []string {
	return []string{"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		files[path] = string(content)
		return err
	})
	require.NoError(t, err)
	return files
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
}

func withLog(t *testing.T, out string) string {
	t.Helper()
	m := regexp.MustCompile(`full output in (\S+) ==`).FindStringSubmatch(out)
	require.NotNil(t, m, out)
	log, err := os.ReadFile(m[1])
	require.NoError(t, err)
	return out + string(log)
}

func findingCodes(out string) []string {
	codes := regexp.MustCompile(`(?m)^\s*(?:HARD|WARN)\s+(S\d+)`).FindAllStringSubmatch(out, -1)
	var found []string
	for _, m := range codes {
		found = append(found, m[1])
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func isRunning(t *testing.T, pidFile string) bool {
	t.Helper()
	content, err := os.ReadFile(pidFile)
	require.NoError(t, err)
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	require.NoError(t, err)
	return syscall.Kill(pid, 0) == nil
}
