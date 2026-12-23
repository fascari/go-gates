//go:build integration && unix

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	stopDeadline = 2 * time.Second

	widgetsOrigin = "git@example.com:acme/widgets.git"
	widgetsConfig = "acme-widgets.md"
	noConfigNote  = "config: none (run the setup-go-skills skill)"
	nestedNote    = "config: not read, running inside a go-gates run"
	flagsNote     = "config: not read, the check flags on the command line are used"
	nestedEnv     = "GO_GATES_NESTED"
	flagRepoLint  = "--repo-lint"
	flagRoot      = "--root"
	goSection     = "## Go\nGo version: 1.26\nCI checks:\n- echo first-check (CI: ci.yml:3)\n" +
		"- CI only: image build (CI: ci.yml:9), needs the registry\n- echo second-check\n" +
		"CI sources: ci.yml other.yml\nTest: go test ./...\nWaivers:\n" +
		"- S7: hand-written doubles, per CODEOWNERS:24\n- golangci-lint: the lint is not under test, per lint.yml:2\n" +
		"Updated: 2000-01-01\n"
	hookSection = "## Go\nWaivers:\n- golangci-lint: not under test\n"
)

var (
	binary         string
	emptyConfigDir string
)

type (
	invocation struct {
		root string
		dir  string
		args []string
		env  []string
	}

	harness struct {
		dir string
		env []string
	}

	hookAnswer struct {
		Decision      string `json:"decision"`
		Reason        string `json:"reason"`
		SystemMessage string `json:"systemMessage"`
	}

	configFile struct {
		dir  string
		path string
	}
)

func TestMain(m *testing.M) {
	os.Exit(runSuite(m))
}

func runSuite(m *testing.M) int {
	dir, err := os.MkdirTemp("", "go-gates-e2e.*")
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()
	binary = filepath.Join(dir, "go-gates")
	emptyConfigDir = filepath.Join(dir, "empty-config")
	out, err := exec.CommandContext(context.Background(), "go", "build", "-o", binary, ".").CombinedOutput()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "building go-gates: %v\n%s", err, out)
		return 1
	}
	return m.Run()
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

func TestCheck_ShouldStopWhenTheBaseIsNotACommit(t *testing.T) {
	root := newRepo(t, "1.26", map[string]string{
		"x.go": "package x\n\nfunc a( ) {}\n",
	})

	out, exit := check(t, invocation{
		root: root,
		args: untested("--base", "origin/does-not-exist"),
	})

	require.Equal(t, 2, exit, out)
	require.Contains(t, out, "--base origin/does-not-exist is not a commit")
	require.NotContains(t, out, "nothing to check")
}

func TestCheck_ShouldStopWhenThereIsNoHistoryToDiff(t *testing.T) {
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
			wantOut: "is not inside a git work tree; pass --all to check the whole module",
		},
		{
			name:    "should name the cause when the repository has no commits",
			root:    noCommits,
			wantOut: "has no commits yet; pass --all to check the whole module",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, exit := check(t, invocation{
				root: tt.root,
			})

			require.Equal(t, 2, exit, out)
			require.Contains(t, out, tt.wantOut)
		})
	}
}

func TestCheck_ShouldStopWhenTheRootIsNotAGoModule(t *testing.T) {
	out, exit := check(t, invocation{
		root: t.TempDir(),
		args: everything(),
	})

	require.Equal(t, 2, exit, out)
	require.Contains(t, out, "no go.mod in ")
	require.Contains(t, out, "; not a Go module root")
}

func TestCheck_ShouldFailTheFormatGateWhenAChangedFileIsNotFormatted(t *testing.T) {
	root := newRepo(t, "1.26", nil)
	writeFile(t, filepath.Join(root, "f.go"), "package x\n\nfunc  F( ) {}\n")

	out, exit := check(t, invocation{
		root: root,
		args: lintless(),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     format (gofmt)")
	require.Contains(t, out, "f.go")
}

func TestCheck_ShouldReportNothingToDoWhenNoGoFileChanged(t *testing.T) {
	out, exit := check(t, invocation{
		root: newRepo(t, "1.22", nil),
	})

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "no changed Go files")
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
		{
			name:    "should leave the files as they were when GOFLAGS selects mod mode with a double dash",
			goflags: "--mod=mod",
		},
		{
			name:    "should leave the files as they were when GOFLAGS mixes other flags with a double dash mod mode",
			goflags: "-v --mod=mod",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := moduleMissingARequirement(t)
			before := snapshot(t, root)

			out, _ := check(t, invocation{
				root: root,
				args: withoutLintAndTests(),
				env:  slices.Concat([]string{"GOFLAGS=" + tt.goflags}, offlineProxy(t)),
			})

			require.Equal(t, before, snapshot(t, root), out)
		})
	}
}

func TestCheck_ShouldNotChangeTheProjectWhenTheGoEnvFileSelectsModMode(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), "env")
	writeFile(t, envFile, "GOFLAGS=-mod=mod\n")
	root := moduleMissingARequirement(t)
	before := snapshot(t, root)

	out, _ := check(t, invocation{
		root: root,
		args: withoutLintAndTests(),
		env:  slices.Concat([]string{"GOFLAGS=", "GOENV=" + envFile}, offlineProxy(t)),
	})

	require.Equal(t, before, snapshot(t, root), out)
}

func TestCheck_ShouldNotChangeAWorkspaceWhenGoflagsSelectsModMode(t *testing.T) {
	root := newModule(t, "1.26", map[string]string{
		"go.work": "go 1.26\n\nuse .\n",
	})
	before := snapshot(t, root)

	out, exit := check(t, invocation{
		root: root,
		args: withoutLintAndTests(),
		env:  []string{"GOFLAGS=-mod=mod"},
	})

	require.Equal(t, 0, exit, out)
	require.Equal(t, before, snapshot(t, root))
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

func TestGoRun_ShouldRunTheChecksWithTheGoTheUserHad(t *testing.T) {
	olderGo := os.Getenv("GO_GATES_OLDER_GO")
	if olderGo == "" {
		t.Skip("GO_GATES_OLDER_GO is not set")
	}
	userGo := filepath.Join(olderGo, "go")
	versionCmd := exec.CommandContext(t.Context(), userGo, "env", "GOVERSION")
	versionCmd.Dir = t.TempDir()
	version, err := versionCmd.Output()
	require.NoError(t, err)
	args := goRunArgs(checkArgs(flagRoot, copyFixture(t, "clean"), "--all", "--no-test", "--waive", "golangci-lint",
		flagRepoLint, "go version; exit 1")...)
	cmd := exec.CommandContext(t.Context(), userGo, args...)
	cmd.Env = slices.Concat(os.Environ(), isolatedConfig(), []string{
		"PATH=" + olderGo + string(os.PathListSeparator) + os.Getenv("PATH"),
		"GOTOOLCHAIN=auto",
		"GOROOT=",
	})

	out, _ := cmd.CombinedOutput()

	require.Contains(t, string(out), "go version "+strings.TrimSpace(string(version)))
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
				"FAIL     style rules (10 hard, 5 warn, 5 file(s) checked)",
				"HARD  S1   bad_name.go:1",
				"HARD  S2   export_test.go:1",
				"HARD  S3   rules_test.go:23",
				"HARD  S6   rules_test.go:20",
				"WARN  S11  lib.go:1",
				"HARD  S8   lib.go:10",
				"HARD  S13  lib.go:18",
				"HARD  S17  rules_test.go:20",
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

func TestCheck_ShouldReportEachDriftOfTheFixture(t *testing.T) {
	root := copyFixture(t, "drift")
	withOrigin(t, root, widgetsOrigin)
	cfg := writeRepoConfig(t, widgetsConfig, "## Go\nDomains: internal/loan internal/catalog\nWaivers:\n- golangci-lint: not under test\n")

	out, exit := checkWithConfig(t, root, cfg, "--all")

	require.Equal(t, 1, exit, out)
	for _, want := range []string{
		"HARD  S19  internal/loan/loan.go:17",
		"HARD  S20  internal/loan/loan.go:8",
		"HARD  S21  internal/loan/loan.go:43",
		"HARD  S22  internal/loan/loan.go:25",
		"HARD  S23  internal/loan/loan.go:34",
		"HARD  S24  internal/loan/loan.go:31",
		"HARD  S25  internal/loan/types.go:1",
		"HARD  S26  internal/loan/fixtures_test.go:1",
		"HARD  S27  internal/loan/renewal_test.go:1",
		"HARD  S28  internal/loan/renewal_test.go:9",
		"WARN  S29  internal/loan/closing.go:3",
		"HARD  S30  internal/loan/desk.go:20",
		"HARD  S31  internal/loan/desk.go:15",
		"HARD  S32  internal/loan/desk_test.go:10",
	} {
		require.Contains(t, out, want)
	}
}

func TestCheck_ShouldFindTheDriftsTheKitConfigOwns(t *testing.T) {
	requireGolangci(t)
	out, _ := check(t, invocation{
		root: newModule(t, "1.26", map[string]string{
			"loan.go": "package x\n\nimport \"os\"\n\ntype Loan struct {\n\tid string\n}\n\n" +
				"func (l Loan) Load() ([]byte, error) {\n\traw, err := os.ReadFile(l.id)\n\tif err != nil {\n\t\treturn nil, nil\n\t}\n" +
				"\treturn raw, nil\n}\n\ntype Fee struct {\n\tdays int\n}\n\n" +
				"func (f Fee) Total(late bool) int {\n\tif late {\n\t\treturn f.days\n\t}\n\treturn 0\n}\n",
		}),
		args: everything(untested()...),
		env:  userConfigDir(t.TempDir()),
	})

	detail := withLog(t, out)
	require.Contains(t, detail, "but it returns nil (nilerr)")
	require.Contains(t, detail, "flag-parameter: parameter 'late'")
	require.NotContains(t, detail, "decorder")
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
			name:     "should report a collapsed body when the change adds a function",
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

func TestCheck_ShouldFailWhenTheProjectGolangciConfigIsBroken(t *testing.T) {
	requireGolangci(t)
	root := changedRepo(t)
	writeFile(t, filepath.Join(root, ".golangci.yml"), "version: \"2\"\nlinters: [\n")

	out, exit := check(t, invocation{
		root: root,
		args: untested(),
		env:  userConfigDir(t.TempDir()),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     lint (golangci-lint)")
	require.Contains(t, out, "reading the golangci-lint config")
	require.NotContains(t, out, "kit config")
}

func TestCheck_ShouldNotRewriteSourceWhenTheProjectConfigAsksForFixes(t *testing.T) {
	requireGolangci(t)
	root := changedRepo(t)
	writeFile(t, filepath.Join(root, ".golangci.yml"),
		"version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable:\n    - gofmt\nissues:\n  fix: true\n")
	source := "package x\n\nfunc F( ) {}\n"
	writeFile(t, filepath.Join(root, "f.go"), source)

	out, exit := check(t, invocation{
		root: root,
		args: untested(),
		env:  userConfigDir(t.TempDir()),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     lint (golangci-lint, project config)")
	got, err := os.ReadFile(filepath.Join(root, "f.go"))
	require.NoError(t, err)
	require.Equal(t, source, string(got))
}

func TestCheck_ShouldNotChangeGoModWhenTheProjectConfigAsksToDownloadModules(t *testing.T) {
	requireGolangci(t)
	root := moduleMissingARequirement(t)
	writeFile(t, filepath.Join(root, ".golangci.yml"), "version: \"2\"\nrun:\n  modules-download-mode: mod\n")
	before := snapshot(t, root)

	out, _ := check(t, invocation{
		root: root,
		args: everything(untested()...),
		env:  slices.Concat(userConfigDir(t.TempDir()), offlineProxy(t)),
	})

	require.Equal(t, before, snapshot(t, root), out)
}

func TestCheck_ShouldWriteNoReportFileWhenTheProjectConfigNamesOne(t *testing.T) {
	requireGolangci(t)
	root := newModule(t, "1.26", map[string]string{
		"global.go": "package x\n\nvar Global = 1\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable:\n    - gochecknoglobals\n" +
			"output:\n  formats:\n    text:\n      path: stdout\n    json:\n      path: report.json\n" +
			"    checkstyle:\n      path: report.xml\n    sarif:\n      path: report.sarif\n",
	})
	before := snapshot(t, root)

	out, exit := check(t, invocation{
		root: root,
		args: everything(untested()...),
		env:  userConfigDir(t.TempDir()),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     lint (golangci-lint, project config)")
	require.Contains(t, out, "global.go:3")
	require.Equal(t, before, snapshot(t, root), out)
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

	out, _ := check(t, invocation{
		root: newModule(t, "1.26", files),
		args: everything(untested()...),
		env:  userConfigDir(t.TempDir()),
	})

	detail := withLog(t, out)
	require.Contains(t, detail, "golangci-lint, kit config")
	for _, pattern := range []string{
		`(?m)^\s+pointer_helper\.go:\d+:\d+: filename-format`,
		`(?m)^\s+pointer_helper\.go:\d+:\d+: deep-exit: calls to os\.Exit`,
		`call of ptr\(x\) can be simplified to new\(x\) \(modernize\)`,
		`could be replaced by t\.Context\(\) .*\(usetesting\)`,
		"x_test\\.go:\\d+:\\d+: use of `time\\.Sleep` forbidden",
	} {
		require.Regexp(t, pattern, detail)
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
			args:     []string{flagRepoLint, "echo broken; exit 3"},
			wantExit: 1,
			wantOutput: []string{
				"FAIL     project check: echo broken; exit 3\n           broken",
			},
		},
		{
			name:     "should report a check as not run when it runs only in CI",
			args:     []string{flagRepoLint, "true", "--ci-only", "image build"},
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

func TestCheck_ShouldRunWhatTheRepoConfigRecords(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, goSection+"\n## Branch\nName: x\n")

	out, exit := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg)

	require.Equal(t, 0, exit, out)
	require.Equal(t, "config: "+cfg.path, strings.Split(out, "\n")[1])
	for _, want := range []string{
		"PASS     project check: echo first-check\n",
		"PASS     project check: echo second-check\n",
		"NOT RUN  CI check: image build (runs only in CI)",
		"1 CI-only check(s) not run",
	} {
		require.Contains(t, out, want)
	}
	require.Regexp(t, `WARN     CI file ci\.yml changed on \d{4}-\d{2}-\d{2}, after the checks were recorded on 2000-01-01`, out)
	require.NotContains(t, out, "CI file other.yml changed")
}

func TestCheck_ShouldApplyTheWaiversOfTheRepoConfig(t *testing.T) {
	root := copyFixture(t, "analyzers")
	withOrigin(t, root, widgetsOrigin)
	cfg := writeRepoConfig(t, widgetsConfig, "## Go\nWaivers:\n- S15: nested appends are the convention, per x.go:1\n")

	waived, _ := checkWithConfig(t, root, cfg, "--all")
	direct, _ := checkWithConfig(t, root, cfg, "--all", "--no-config")

	require.Contains(t, waived, "WARN  S15  modern.go:15  nested append; use slices.Concat (waived by the project)")
	require.NotContains(t, direct, "waived by the project")
}

func TestCheck_ShouldKeepTheOtherSectionsOutOfTheRepoConfig(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, "## Go\nCI checks:\n- echo only-check (CI: ci.yml:1)\nWaivers: none\n"+
		"Updated: 2999-01-01\n\n## Branch\nCI checks:\n- echo leaked\nWaivers:\n- S7: leaked\n")

	out, _ := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg)

	require.Contains(t, out, "PASS     project check: echo only-check\n")
	require.NotContains(t, out, "leaked")
}

func TestCheck_ShouldSayThereIsNoConfigWhenNoFileApplies(t *testing.T) {
	tests := []struct {
		name   string
		origin string
	}{
		{
			name:   "should say so when no file is named after the origin",
			origin: "git@example.com:acme/gadgets.git",
		},
		{
			name:   "should say so when the repository has no origin",
			origin: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := writeRepoConfig(t, widgetsConfig, goSection)

			out, _ := checkWithConfig(t, repoWithOrigin(t, tt.origin), cfg)

			require.Equal(t, noConfigNote, strings.Split(out, "\n")[1])
			require.Contains(t, out, "SKIPPED  project checks: none recorded")
			require.NotContains(t, out, "echo first-check")
		})
	}
}

func TestCheck_ShouldFindTheConfigOfAnHTTPSOrigin(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, goSection)

	out, _ := checkWithConfig(t, repoWithOrigin(t, "https://example.com/acme/widgets.git"), cfg)

	require.Equal(t, "config: "+cfg.path, strings.Split(out, "\n")[1])
}

func TestCheck_ShouldSayWhenTheConfigHasNoGoSection(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, "## Branch\nName: x\n")

	out, _ := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg)

	want := "config: none (" + cfg.path + " has no ## Go section, run the setup-go-skills skill)"
	require.Equal(t, want, strings.Split(out, "\n")[1])
	require.Contains(t, out, "SKIPPED  project checks: none recorded")
}

func TestCheck_ShouldReadTheConfigFromTheHomeDirectoryByDefault(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".config", "agent-skills", "repos", widgetsConfig)
	writeFile(t, path, goSection)

	out, _ := check(t, invocation{
		root: repoWithOrigin(t, widgetsOrigin),
		args: untested(),
		env:  []string{"HOME=" + home, "AGENT_SKILLS_CONFIG_DIR="},
	})

	require.Equal(t, "config: "+path, strings.Split(out, "\n")[1])
	require.Contains(t, out, "PASS     project check: echo first-check\n")
}

func TestCheck_ShouldReadTheFileNamedByTheConfigFlag(t *testing.T) {
	cfg := writeRepoConfig(t, "custom.md", "## Go\nCI checks:\n- echo from-custom\n")

	out, _ := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg, "--config", cfg.path)

	require.Equal(t, "config: "+cfg.path, strings.Split(out, "\n")[1])
	require.Contains(t, out, "PASS     project check: echo from-custom\n")
}

func TestCheck_ShouldStopWhenTheConfigFlagNamesNoFile(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, goSection)
	tests := []struct {
		name string
		path string
	}{
		{
			name: "should stop when the path does not exist",
			path: filepath.Join(cfg.dir, "nope.md"),
		},
		{
			name: "should stop when the path is a directory",
			path: filepath.Join(cfg.dir, "repos"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, exit := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg, "--config", tt.path)

			require.Equal(t, 2, exit, out)
			require.Contains(t, out, "go-gates: --config "+tt.path+" is not a file")
			require.NotContains(t, out, "PASS")
		})
	}
}

func TestCheck_ShouldNameTheConfigFlagPathAsAbsoluteWhateverTheWorkingDirectory(t *testing.T) {
	cfg := writeRepoConfig(t, "custom.md", "## Go\nCI checks:\n- echo from-custom\nWaivers:\n- golangci-lint: not under test\n")
	want, err := filepath.EvalSymlinks(cfg.path)
	require.NoError(t, err)

	out, exit := check(t, invocation{
		root: repoWithOrigin(t, widgetsOrigin),
		dir:  filepath.Dir(cfg.path),
		args: untested("--config", "custom.md"),
	})

	require.Equal(t, 0, exit, out)
	require.Equal(t, "config: "+want, strings.Split(out, "\n")[1])
}

func TestCheck_ShouldStopWhenTheConfigFileCannotBeRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads files whatever their mode")
	}
	cfg := writeRepoConfig(t, widgetsConfig, goSection)
	require.NoError(t, os.Chmod(cfg.path, 0o000))

	out, exit := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg, "--config", cfg.path)

	require.Equal(t, 2, exit, out)
	require.Contains(t, out, "go-gates: reading "+cfg.path)
	require.NotContains(t, out, "PASS")
}

func TestCheck_ShouldStopWhenTheConfigFlagIsCombinedWithWhatReplacesIt(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "should stop when --no-config is present",
			args: []string{"--no-config"},
		},
		{
			name: "should stop when a check flag is present",
			args: []string{flagRepoLint, "true"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := writeRepoConfig(t, widgetsConfig, goSection)
			args := slices.Concat([]string{"--config", cfg.path}, tt.args)

			out, exit := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg, args...)

			require.Equal(t, 2, exit, out)
			require.Contains(t, out, "go-gates: --config cannot be combined with")
			require.NotContains(t, out, "PASS")
		})
	}
}

func TestCheck_ShouldStopWhenARecordedCheckHoldsAPlaceholder(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig,
		"## Go\nCI checks:\n- echo ok (CI: ci.yml:1)\n- tools/check.sh ./<service>/... (CI: ci.yml:2)\nUpdated: 2999-01-01\n")

	out, exit := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg)

	require.Equal(t, 2, exit, out)
	require.Contains(t, out, "go-gates: "+cfg.path+" records a check with a placeholder, which cannot run as written: "+
		"tools/check.sh ./<service>/...")
	require.Contains(t, out, "rerun the setup-go-skills skill")
	require.Contains(t, out, "or pass --repo-lint")
	require.NotContains(t, out, "PASS")
	require.NotContains(t, out, "FAIL")
}

func TestCheck_ShouldRunWhenACheckFlagTakesThePlaceOfAPlaceholderConfig(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, "## Go\nCI checks:\n- tools/check.sh ./<service>/...\n")

	out, exit := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg, flagRepoLint, "true", "--waive", "golangci-lint")

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "PASS     project check: true\n")
}

func TestCheck_ShouldRunARecordedCheckThatRedirectsItsInput(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig,
		"## Go\nCI checks:\n- cat < /dev/null > /dev/null (CI: ci.yml:1)\nWaivers:\n- golangci-lint: not under test\n")

	out, exit := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg)

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "PASS     project check: cat < /dev/null > /dev/null\n")
}

func TestCheck_ShouldIgnoreTheConfigWithNoConfig(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, goSection)

	out, _ := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg, "--no-config")

	require.Equal(t, "config: none (--no-config)", strings.Split(out, "\n")[1])
	require.NotContains(t, out, "echo first-check")
}

func TestCheck_ShouldNotReadTheConfigWhenACheckFlagIsGiven(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "should not read it when --repo-lint is given",
			args: []string{flagRepoLint, "echo explicit"},
		},
		{
			name: "should not read it when --ci-only is given",
			args: []string{"--ci-only", "explicit deploy"},
		},
		{
			name: "should not read it when --ci-source is given",
			args: []string{"--ci-source", "ci.yml"},
		},
		{
			name: "should not read it when --config-date is given",
			args: []string{"--config-date", "2999-01-01"},
		},
		{
			name: "should not read it when --waive is given",
			args: []string{"--waive", "S7"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := writeRepoConfig(t, widgetsConfig, goSection)

			out, _ := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg, tt.args...)

			require.Equal(t, flagsNote, strings.Split(out, "\n")[1])
			require.NotContains(t, out, "echo first-check")
			require.NotContains(t, out, "image build")
		})
	}
}

func TestCheck_ShouldNotReadTheConfigInsideAGoGatesRun(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, goSection)

	out, _ := check(t, invocation{
		root: repoWithOrigin(t, widgetsOrigin),
		args: untested(),
		env:  slices.Concat(userConfigDir(cfg.dir), []string{nestedEnv + "=1"}),
	})

	require.Equal(t, nestedNote, strings.Split(out, "\n")[1])
	require.NotContains(t, out, "echo first-check")
}

func TestCheck_ShouldReadTheConfigWhenTheNestedVariableIsNotOn(t *testing.T) {
	cfg := writeRepoConfig(t, widgetsConfig, goSection)

	out, _ := check(t, invocation{
		root: repoWithOrigin(t, widgetsOrigin),
		args: untested(),
		env:  slices.Concat(userConfigDir(cfg.dir), []string{nestedEnv + "=0"}),
	})

	require.Equal(t, "config: "+cfg.path, strings.Split(out, "\n")[1])
}

func TestCheck_ShouldReadTheConfigFlagInsideAGoGatesRun(t *testing.T) {
	cfg := writeRepoConfig(t, "custom.md", "## Go\nCI checks:\n- echo from-custom\n")

	out, _ := check(t, invocation{
		root: repoWithOrigin(t, widgetsOrigin),
		args: untested("--config", cfg.path),
		env:  []string{nestedEnv + "=1"},
	})

	require.Equal(t, "config: "+cfg.path, strings.Split(out, "\n")[1])
	require.Contains(t, out, "PASS     project check: echo from-custom\n")
}

func TestCheck_ShouldMarkTheProcessesItStartsAsNested(t *testing.T) {
	out, exit := check(t, invocation{
		root: copyFixture(t, "clean"),
		args: withoutLintAndTests(flagRepoLint, `test "$`+nestedEnv+`" = 1`),
	})

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, `PASS     project check: test "$`+nestedEnv+`" = 1`)
}

func TestCheck_ShouldNotLoopWhenARecordedCheckRunsGoGatesOnTheSameProject(t *testing.T) {
	root := copyFixture(t, "clean")
	withOrigin(t, root, widgetsOrigin)
	nestedRun := `"` + binary + `" check --root "$PWD" --all --no-test | grep -q '` + nestedNote + `'`
	cfg := writeRepoConfig(t, widgetsConfig, "## Go\nCI checks:\n- "+nestedRun+"\nWaivers:\n- golangci-lint: not under test\n")

	out, exit := checkWithConfig(t, root, cfg, "--all")

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "PASS     project check: "+nestedRun)
}

func TestCheck_ShouldStopTheGatesWhenTerminated(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")

	out, exit := terminated(t, "sleep 30 & echo $! > "+pidFile+"; wait", pidFile)

	require.NotEqual(t, 0, exit)
	require.Contains(t, out, "go-gates: interrupted")
	require.NotContains(t, out, "style rules")
	requireStopped(t, pidFile)
}

func TestCheck_ShouldLetAProjectCheckCleanUpWhenTerminated(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	marker := filepath.Join(dir, "cleaned")
	script := "trap 'echo done > " + marker + "; exit 0' TERM; sleep 30 & echo $! > " + pidFile + "; wait"

	out, exit := terminated(t, script, pidFile)

	require.NotEqual(t, 0, exit)
	require.Contains(t, out, "go-gates: interrupted")
	require.FileExists(t, marker)
	requireStopped(t, pidFile)
}

func TestCheck_ShouldKillAProjectCheckThatIgnoresTermination(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	script := "trap '' TERM; sleep 30 & echo $! > " + pidFile + "; wait"

	out, exit := terminated(t, script, pidFile)

	require.NotEqual(t, 0, exit)
	require.Contains(t, out, "go-gates: interrupted")
	requireStopped(t, pidFile)
}

func TestCheck_ShouldQuitAtOnceOnASecondInterrupt(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	script := "trap '' TERM; sleep 30 & echo $! > " + pidFile + "; wait"
	args := slices.Concat([]string{flagRoot, copyFixture(t, "clean")}, withoutLintAndTests(flagRepoLint, script))
	cmd := exec.CommandContext(t.Context(), binary, checkArgs(args...)...)
	cmd.Env = slices.Concat(os.Environ(), isolatedConfig())
	require.NoError(t, cmd.Start())
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		_ = cmd.Wait()
	}()
	require.Eventually(t, func() bool {
		_, err := os.Stat(pidFile)
		return err == nil
	}, 10*time.Second, 50*time.Millisecond)
	t.Cleanup(func() {
		content, err := os.ReadFile(pidFile)
		require.NoError(t, err)
		pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
		require.NoError(t, err)
		_ = syscall.Kill(pid, syscall.SIGKILL)
	})

	require.Eventually(t, func() bool {
		_ = cmd.Process.Signal(syscall.SIGINT)
		select {
		case <-exited:
			return true
		default:
			return false
		}
	}, stopDeadline, 100*time.Millisecond, "the process is still running after repeated interrupts")
}

func TestGoRun_ShouldRefuseToGateItsOwnModule(t *testing.T) {
	args := goRunArgs(checkArgs(everything(untested()...)...)...)
	cmd := exec.CommandContext(t.Context(), "go", args...)
	cmd.Env = slices.Concat(os.Environ(), isolatedConfig())

	out, err := cmd.CombinedOutput()

	require.Error(t, err)
	require.Contains(t, string(out), "pass --root")
}

func TestGoRun_ShouldNameTheRealExitCodeOfTheProgram(t *testing.T) {
	args := goRunArgs(checkArgs(flagRoot, newRepo(t, "1.26", nil), "--base", "origin/does-not-exist")...)
	cmd := exec.CommandContext(t.Context(), "go", args...)
	cmd.Env = slices.Concat(os.Environ(), isolatedConfig())
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()

	require.Equal(t, 1, exitCode(t, err))
	require.Contains(t, stderr.String(), "--base origin/does-not-exist is not a commit")
	require.Contains(t, stderr.String(), "exit status 2")
}

func TestGolangciConfig_ShouldPrintTheKitConfig(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), binary, "golangci-config").Output()

	require.NoError(t, err)
	require.Contains(t, string(out), "linters:")
}

func TestCheck_ShouldFailWhenTheChangeBreaksAPackageThatImportsIt(t *testing.T) {
	root := newRepo(t, "1.26", map[string]string{
		"member/member.go": "package member\n\ntype Member struct {\n\tID string\n}\n",
		"loan/loan.go": "package loan\n\nimport \"example.com/x/member\"\n\n" +
			"func Owner(m member.Member) string {\n\treturn m.ID\n}\n",
	})
	writeFile(t, filepath.Join(root, "member/member.go"), "package member\n\ntype Member struct {\n\tKey string\n}\n")

	out, exit := check(t, invocation{
		root: root,
		args: lintless(),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     vet")
	require.Contains(t, out, "m.ID undefined")
}

func TestCheck_ShouldRunTheTestsOfAPackageThatImportsTheChange(t *testing.T) {
	root := newRepo(t, "1.26", map[string]string{
		"fee/fee.go": "package fee\n\nfunc Daily() int {\n\treturn 1\n}\n",
		"loan/loan.go": "package loan\n\nimport \"example.com/x/fee\"\n\n" +
			"func Total(days int) int {\n\treturn days * fee.Daily()\n}\n",
		"loan/loan_test.go": "package loan\n\nimport \"testing\"\n\nfunc TestTotal_ShouldChargeEachDay(t *testing.T) {\n" +
			"\tif got := Total(3); got != 3 {\n\t\tt.Fatalf(\"total = %d\", got)\n\t}\n}\n",
	})
	writeFile(t, filepath.Join(root, "fee/fee.go"), "package fee\n\nfunc Daily() int {\n\treturn 2\n}\n")

	out, exit := check(t, invocation{
		root: root,
		args: waive("golangci-lint"),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     tests")
	require.Contains(t, out, "total = 6")
}

func TestCheck_ShouldCountARemovalAndAModuleFileAsAChange(t *testing.T) {
	tests := []struct {
		name    string
		change  func(t *testing.T, root string)
		wantOut string
	}{
		{
			name: "should fail when a file others need is removed",
			change: func(t *testing.T, root string) {
				t.Helper()
				require.NoError(t, os.Remove(filepath.Join(root, "member/member.go")))
			},
			wantOut: "FAIL     vet",
		},
		{
			name: "should fail when go.mod is broken",
			change: func(t *testing.T, root string) {
				t.Helper()
				writeFile(t, filepath.Join(root, "go.mod"), "module example.com/x\n\ngo 1.26\n\ngarbage\n")
			},
			wantOut: "unknown directive: garbage",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRepo(t, "1.26", map[string]string{
				"member/member.go": "package member\n\nconst Limit = 3\n",
				"loan/loan.go":     "package loan\n\nimport \"example.com/x/member\"\n\nconst Limit = member.Limit\n",
			})
			tt.change(t, root)

			out, exit := check(t, invocation{
				root: root,
				args: lintless(),
			})

			require.Equal(t, 1, exit, out)
			require.Contains(t, out, tt.wantOut)
		})
	}
}

func TestCheck_ShouldNameANestedModuleItDoesNotCheck(t *testing.T) {
	root := newRepo(t, "1.26", map[string]string{
		"tools/go.mod": "module example.com/tools\n",
	})
	writeFile(t, filepath.Join(root, "tools/t.go"), "package tools\n")

	out, exit := check(t, invocation{
		root: root,
	})

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "WARN     changed but not checked, because each is a module of its own: tools")
}

func TestCheck_ShouldFailWhenGolangciIsMissing(t *testing.T) {
	in := invocation{
		root: copyFixture(t, "clean"),
		args: everything(untested()...),
		env:  withoutGolangci(t),
	}

	out, exit := check(t, in)
	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "FAIL     lint (golangci-lint)")
	require.Contains(t, out, "golangci-lint is not installed")

	in.args = withoutLintAndTests()
	waived, exit := check(t, in)
	require.Equal(t, 0, exit, waived)
	require.Contains(t, waived, "SKIPPED  lint (golangci-lint is not installed, waived by the project)")
	require.Contains(t, waived, "0 failed gate(s), 3 skipped,")
}

func TestCheck_ShouldStopWhenTheConfigNamesWhatDoesNotExist(t *testing.T) {
	tests := []struct {
		name    string
		section string
		wantErr string
	}{
		{
			name:    "should stop when a label is unknown",
			section: "Domain: internal/loan\n",
			wantErr: `unknown label "Domain:"`,
		},
		{
			name:    "should stop when a domain is not a directory",
			section: "Domains: internal/lone\n",
			wantErr: "domain internal/lone is not a directory of ",
		},
		{
			name:    "should stop when a waiver names no rule",
			section: "Waivers:\n- S99: typo\n",
			wantErr: `waiver "S99" names no style rule`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := writeRepoConfig(t, widgetsConfig, "## Go\n"+tt.section)

			out, exit := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), cfg)

			require.Equal(t, 2, exit, out)
			require.Contains(t, out, tt.wantErr)
			require.NotContains(t, out, "PASS")
		})
	}
}

func TestCheck_ShouldKeepTheDomainsWhenACheckFlagIsGiven(t *testing.T) {
	root := copyFixture(t, "drift")
	withOrigin(t, root, widgetsOrigin)
	cfg := writeRepoConfig(t, widgetsConfig, "## Go\nDomains: internal/loan internal/catalog\n")

	out, _ := checkWithConfig(t, root, cfg, everything(waive("golangci-lint")...)...)

	require.Contains(t, out, flagsNote+"; only Domains: comes from "+cfg.path)
	require.Contains(t, out, "HARD  S20  internal/loan/loan.go:8")
}

func TestCheck_ShouldSayWhenTheDomainRulesAreOff(t *testing.T) {
	const note = "style rules S20 and S31 are off"
	unknown, _ := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), writeRepoConfig(t, widgetsConfig, goSection))
	none, _ := checkWithConfig(t, repoWithOrigin(t, widgetsOrigin), writeRepoConfig(t, widgetsConfig, goSection+"Domains: none\n"))

	require.Contains(t, unknown, note)
	require.NotContains(t, none, note)
}

func TestCheck_ShouldFailWhenALineDirectiveHidesAFile(t *testing.T) {
	root := newRepo(t, "1.26", nil)
	writeFile(t, filepath.Join(root, "f.go"), "package x\n\n//line /elsewhere/f.go:1\nfunc GetFee(a, b, c, d int) int {\n\treturn a\n}\n")

	out, exit := check(t, invocation{
		root: root,
		args: lintless(),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "HARD  S42  f.go:3")
}

func TestCheck_ShouldRejectANolintWithNoReason(t *testing.T) {
	requireGolangci(t)
	root := newRepo(t, "1.26", nil)
	writeFile(t, filepath.Join(root, "f.go"), "package x\n\nimport \"os\"\n\nfunc Drop(name string) {\n\tos.Remove(name) //nolint\n}\n")

	out, exit := check(t, invocation{
		root: root,
		args: untested(),
		env:  userConfigDir(t.TempDir()),
	})

	require.Equal(t, 1, exit, out)
	require.Contains(t, out, "(nolintlint)")
}

func TestCheck_ShouldWarnAboutATestTheChangeRemoves(t *testing.T) {
	root := copyFixture(t, "clean")
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "init")
	require.NoError(t, os.Remove(filepath.Join(root, "loan_test.go")))

	out, exit := check(t, invocation{
		root: root,
		args: lintless(),
	})

	require.Equal(t, 0, exit, out)
	require.Contains(t, out, "WARN  S34  loan_test.go:1  test file removed with 1 test(s)")
}

func TestHook_ShouldStaySilentWhenThereIsNothingToFix(t *testing.T) {
	adopted := writeRepoConfig(t, widgetsConfig, hookSection)
	clean := newRepo(t, "1.26", nil)
	withOrigin(t, clean, widgetsOrigin)
	unformatted := brokenRepo(t)
	tests := []struct {
		name string
		cwd  string
		cfg  configFile
	}{
		{
			name: "should be silent when every gate passes",
			cwd:  repoWithOrigin(t, widgetsOrigin),
			cfg:  adopted,
		},
		{
			name: "should be silent when no go.mod is found",
			cwd:  t.TempDir(),
			cfg:  adopted,
		},
		{
			name: "should be silent when nothing changed",
			cwd:  clean,
			cfg:  adopted,
		},
		{
			name: "should be silent when the repository has no config",
			cwd:  unformatted,
			cfg:  writeRepoConfig(t, "acme-other.md", hookSection),
		},
		{
			name: "should be silent when the config has no Go section",
			cwd:  unformatted,
			cfg:  writeRepoConfig(t, widgetsConfig, "## Branch\nName: x\n"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Empty(t, newHarness(t, tt.cfg).stop(t, stopEvent("s1", tt.cwd)))
		})
	}
}

func TestHook_ShouldBlockOnceForTheSameTree(t *testing.T) {
	root := brokenRepo(t)
	h := newHarness(t, writeRepoConfig(t, widgetsConfig, hookSection))
	before := snapshot(t, root)

	first := h.stop(t, stopEvent("s1", root))
	again := h.stop(t, stopEvent("s1", root))
	otherSession := h.stop(t, stopEvent("s2", root))

	require.Equal(t, "block", first.Decision)
	require.Empty(t, first.SystemMessage)
	require.Contains(t, first.Reason, "FAIL format (gofmt)\nf.go\n")
	require.Contains(t, first.Reason, "Full output in ")
	require.NotContains(t, first.Reason, "PASS")
	require.NotContains(t, first.Reason, "S20")
	require.Empty(t, again.Decision)
	require.Contains(t, again.SystemMessage, "go-gates still fails")
	require.Contains(t, again.SystemMessage, "FAIL format (gofmt)\nf.go\n")
	require.Equal(t, "block", otherSession.Decision)
	require.Equal(t, before, snapshot(t, root))
}

func TestHook_ShouldReleaseTheAgentAfterThreeBlocksInARow(t *testing.T) {
	root := brokenRepo(t)
	h := newHarness(t, writeRepoConfig(t, widgetsConfig, hookSection))
	stopWith := func(source string) hookAnswer {
		writeFile(t, filepath.Join(root, "f.go"), source)
		return h.stop(t, stopEvent("s1", root))
	}

	for i := range 3 {
		require.Equal(t, "block", stopWith(fmt.Sprintf("package x\n\nfunc  F%d( ) {}\n", i)).Decision)
	}
	released := stopWith("package x\n\nfunc  F3( ) {}\n")
	require.Empty(t, released.Decision)
	require.Contains(t, released.SystemMessage, "go-gates still fails")

	require.Empty(t, stopWith("package x\n\nfunc F() {}\n"))
	require.Equal(t, "block", stopWith("package x\n\nfunc  F4( ) {}\n").Decision)
}

func TestHook_ShouldNotRunAgainOnATreeThatPassed(t *testing.T) {
	root := repoWithOrigin(t, widgetsOrigin)
	runs := filepath.Join(t.TempDir(), "runs")
	section := func(comment string) string {
		return hookSection + "CI checks:\n- echo run >> " + runs + " # " + comment + "\n"
	}
	cfg := writeRepoConfig(t, widgetsConfig, section("first"))
	h := newHarness(t, cfg)
	countAfterStop := func(session string) int {
		require.Empty(t, h.stop(t, stopEvent(session, root)))
		text, err := os.ReadFile(runs)
		require.NoError(t, err)
		return strings.Count(string(text), "run\n")
	}

	require.Equal(t, 1, countAfterStop("s1"))
	require.Equal(t, 1, countAfterStop("s2"))
	writeFile(t, filepath.Join(root, "f.go"), "package x\n\nfunc G() {}\n")
	require.Equal(t, 2, countAfterStop("s1"))
	writeFile(t, cfg.path, section("second"))
	require.Equal(t, 3, countAfterStop("s1"))
}

func TestHook_ShouldCheckWhatTheAgentCommitted(t *testing.T) {
	tests := []struct {
		name  string
		start []string
	}{
		{
			name:  "should block when the commit is on a topic branch",
			start: []string{"switch", "-q", "-c", "topic"},
		},
		{
			name:  "should block when the commit is on the default branch and was not pushed",
			start: []string{"update-ref", "refs/remotes/origin/main", "HEAD"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := brokenRepo(t)
			git(t, root, tt.start...)
			git(t, root, "add", "-A")
			git(t, root, "commit", "-q", "-m", "change")
			h := newHarness(t, writeRepoConfig(t, widgetsConfig, hookSection))

			got := h.stop(t, stopEvent("s1", root))

			require.Equal(t, "block", got.Decision)
			require.Contains(t, got.Reason, "f.go")
		})
	}
}

func TestHook_ShouldRunAgainWhenTheDefaultBranchMoves(t *testing.T) {
	root := brokenRepo(t)
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "change")
	git(t, root, "switch", "-q", "-c", "topic")
	writeFile(t, filepath.Join(root, "g.go"), "package x\n\nfunc G() {}\n")
	h := newHarness(t, writeRepoConfig(t, widgetsConfig, hookSection))
	require.Empty(t, h.stop(t, stopEvent("s1", root)))

	git(t, root, "branch", "-f", "main", "HEAD~1")

	require.Equal(t, "block", h.stop(t, stopEvent("s1", root)).Decision)
}

func TestHook_ShouldSayWhenItCouldNotCheck(t *testing.T) {
	tests := []struct {
		name    string
		section string
		args    []string
		wantOut string
	}{
		{
			name:    "should say so when golangci-lint is missing",
			section: "## Go\n",
			wantOut: "golangci-lint is not installed",
		},
		{
			name:    "should say so when the command of a check is missing",
			section: hookSection + "CI checks:\n- no-such-command-here\n",
			wantOut: "no-such-command-here",
		},
		{
			name:    "should say so when the config is broken",
			section: hookSection + "Domain: loan\n",
			wantOut: `unknown label "Domain:"`,
		},
		{
			name:    "should say so when the flags are wrong",
			section: hookSection,
			args:    []string{"--nope"},
			wantOut: "flag provided but not defined",
		},
		{
			name:    "should say so when its time runs out",
			section: hookSection + "CI checks:\n- sleep 30\n",
			args:    []string{"--timeout", "3s"},
			wantOut: "the time limit of the hook ran out",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, writeRepoConfig(t, widgetsConfig, tt.section))

			got := h.stop(t, stopEvent("s1", repoWithOrigin(t, widgetsOrigin)), tt.args...)

			require.Empty(t, got.Decision)
			require.Contains(t, got.SystemMessage, "go-gates verified nothing")
			require.Contains(t, got.SystemMessage, tt.wantOut)
		})
	}
}

func TestHook_ShouldUseTheWorkingDirectoryWhenStdinIsUnusable(t *testing.T) {
	for _, stdin := range []string{"", "not json", `{"cwd":"/no/such/directory"}`} {
		t.Run("should block when stdin is "+stdin, func(t *testing.T) {
			h := newHarness(t, writeRepoConfig(t, widgetsConfig, hookSection))
			h.dir = brokenRepo(t)

			require.Equal(t, "block", h.stop(t, stdin).Decision)
			require.Contains(t, h.stop(t, stdin).SystemMessage, "go-gates still fails")
		})
	}
}

func TestHook_ShouldAnswerEachSessionWhenTheyStopAtOnce(t *testing.T) {
	root := brokenRepo(t)
	h := newHarness(t, writeRepoConfig(t, widgetsConfig, hookSection))
	var outs [4][]byte
	var errs [4]error
	var wg sync.WaitGroup
	for i := range outs {
		cmd := h.command(t, stopEvent(fmt.Sprintf("s%d", i), root))
		wg.Go(func() {
			outs[i], errs[i] = cmd.Output()
		})
	}
	wg.Wait()

	for i, out := range outs {
		require.NoError(t, errs[i])
		require.Equal(t, "block", decodeAnswer(t, out).Decision)
	}
}

func newHarness(t *testing.T, cfg configFile) harness {
	t.Helper()
	home := t.TempDir()
	return harness{
		dir: t.TempDir(),
		env: slices.Concat(withoutGolangci(t), userConfigDir(cfg.dir), []string{
			"HOME=" + home,
			"XDG_CACHE_HOME=" + filepath.Join(home, "cache"),
			"GOCACHE=" + goEnv(t, "GOCACHE"),
			"GOMODCACHE=" + goEnv(t, "GOMODCACHE"),
			nestedEnv + "=",
		}),
	}
}

func (h harness) command(t *testing.T, stdin string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binary, slices.Concat([]string{"hook"}, args)...)
	cmd.Dir = h.dir
	cmd.Env = slices.Concat(os.Environ(), gitIsolation(), h.env)
	cmd.Stdin = strings.NewReader(stdin)
	return cmd
}

func (h harness) stop(t *testing.T, stdin string, args ...string) hookAnswer {
	t.Helper()
	out, err := h.command(t, stdin, args...).Output()
	require.NoError(t, err)
	return decodeAnswer(t, out)
}

func decodeAnswer(t *testing.T, out []byte) hookAnswer {
	t.Helper()
	var got hookAnswer
	if len(out) > 0 {
		require.NoError(t, json.Unmarshal(out, &got), string(out))
	}
	return got
}

func stopEvent(session, cwd string) string {
	return fmt.Sprintf(`{"session_id":%q,"cwd":%q,"stop_hook_active":false,"hook_event_name":"Stop"}`, session, cwd)
}

func brokenRepo(t *testing.T) string {
	t.Helper()
	root := repoWithOrigin(t, widgetsOrigin)
	writeFile(t, filepath.Join(root, "f.go"), "package x\n\nfunc  F( ) {}\n")
	return root
}

// withoutGolangci leaves on PATH only the tools the gates need, since golangci-lint may share a directory with go.
func withoutGolangci(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"go", "gofmt", "git", "bash"} {
		path, err := exec.LookPath(name)
		require.NoError(t, err)
		require.NoError(t, os.Symlink(path, filepath.Join(dir, name)))
	}
	return []string{"PATH=" + strings.Join([]string{dir, "/usr/bin", "/bin"}, string(os.PathListSeparator))}
}

func check(t *testing.T, in invocation) (string, int) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binary, checkArgs(slices.Concat([]string{flagRoot, in.root}, in.args)...)...)
	cmd.Dir = in.dir
	cmd.Env = slices.Concat(os.Environ(), gitIsolation(), isolatedConfig(), in.env)
	out, err := cmd.CombinedOutput()
	return string(out), exitCode(t, err)
}

func isolatedConfig() []string {
	return slices.Concat(userConfigDir(emptyConfigDir), []string{nestedEnv + "="})
}

func terminated(t *testing.T, script, pidFile string) (string, int) {
	t.Helper()
	root := []string{flagRoot, copyFixture(t, "clean")}
	args := withoutLintAndTests(flagRepoLint, script)
	cmd := exec.CommandContext(t.Context(), binary, checkArgs(slices.Concat(root, args)...)...)
	cmd.Env = slices.Concat(os.Environ(), isolatedConfig())
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	require.Eventually(t, func() bool {
		_, err := os.Stat(pidFile)
		return err == nil
	}, 10*time.Second, 50*time.Millisecond)

	require.NoError(t, cmd.Process.Signal(syscall.SIGTERM))
	out, err := io.ReadAll(stdout)
	require.NoError(t, err)
	return string(out), exitCode(t, cmd.Wait())
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode()
	}
	require.NoError(t, err)
	return 0
}

func goRunArgs(args ...string) []string {
	return slices.Concat([]string{"run", "-C", filepath.Join("..", ".."), "./cmd/go-gates"}, args)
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

func goEnv(t *testing.T, name string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "go", "env", name).Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(out))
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

func repoWithOrigin(t *testing.T, origin string) string {
	t.Helper()
	root := newRepo(t, "1.26", map[string]string{
		"ci.yml": "steps: []\n",
	})
	writeFile(t, filepath.Join(root, "f.go"), "package x\n\nfunc F() {}\n")
	if origin != "" {
		withOrigin(t, root, origin)
	}
	return root
}

func withOrigin(t *testing.T, root, url string) {
	t.Helper()
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "remote", "add", "origin", url)
}

func writeRepoConfig(t *testing.T, name, text string) configFile {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "repos", name)
	writeFile(t, path, text)
	return configFile{
		dir:  dir,
		path: path,
	}
}

func checkWithConfig(t *testing.T, root string, cfg configFile, args ...string) (string, int) {
	t.Helper()
	return check(t, invocation{
		root: root,
		args: untested(args...),
		env:  userConfigDir(cfg.dir),
	})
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

func moduleMissingARequirement(t *testing.T) string {
	t.Helper()
	return newModule(t, "1.26", map[string]string{
		"needs.go": "package x\n\nimport _ \"github.com/stretchr/testify/require\"\n",
	})
}

func offlineProxy(t *testing.T) []string {
	t.Helper()
	return []string{
		"GOPROXY=file://" + filepath.Join(goEnv(t, "GOMODCACHE"), "cache", "download"),
		"GOSUMDB=off",
	}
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

func requireStopped(t *testing.T, pidFile string) {
	t.Helper()
	content, err := os.ReadFile(pidFile)
	require.NoError(t, err)
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return !isRunning(t, pid)
	}, stopDeadline, 20*time.Millisecond, "process %d is still running", pid)
}

// A killed process whose parent died stays a zombie until init reaps it, and kill(pid, 0) still succeeds on a zombie.
func isRunning(t *testing.T, pid int) bool {
	t.Helper()
	if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		return false
	}
	state, err := exec.CommandContext(t.Context(), "ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return false
	}
	return !strings.HasPrefix(strings.TrimSpace(string(state)), "Z")
}
