//go:build integration && unix

package check

import (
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

	"github.com/fascari/go-gates/test/clitest"
)

const (
	flagAll    = "--all"
	flagNoTest = "--no-test"
	failVet    = "FAIL     vet"
	failTests  = "FAIL     tests"
)

var (
	gateLine    = regexp.MustCompile(`(?m)^(PASS|FAIL|WARN|SKIPPED|NOT RUN) .*$`)
	styleLine   = regexp.MustCompile(`(?m)^ +(HARD|WARN) +(S\d+) +(\S+:\d+)`)
	lintFinding = regexp.MustCompile(`(?m)^ +(\S+\.go:\d+):\d+: .*\((\w+)\)$`)
)

func TestMain(m *testing.M) {
	os.Exit(clitest.Main(m))
}

func TestCheck_ShouldPassACleanProject(t *testing.T) {
	t.Parallel()
	requireGolangci(t)
	project := clitest.Copy(t, "clean")

	got := check(t, project, flagAll, "--race")

	require.Equal(t, 0, got.Exit, got.Stdout)
	require.Equal(t, []string{
		"PASS     format (gofmt)",
		"PASS     vet",
		"SKIPPED  project checks: none recorded, so what the CI runs is unknown, run /setup-go-skills",
		"PASS     lint (golangci-lint, kit config)",
		"WARN     style rules S20 and S31 are off: no domain is known, record Domains: in the repo config, or Domains: none",
		"PASS     style rules (0 hard, 0 warn, 3 file(s) checked)",
		"PASS     tests",
	}, gateLine.FindAllString(got.Stdout, -1))
}

func TestCheck_ShouldFailWhenTheChangeBreaksAGate(t *testing.T) {
	tests := []struct {
		name       string
		fixture    string
		remove     string
		wantGate   string
		wantDetail string
	}{
		{
			name:       "should fail when a changed file is not formatted",
			fixture:    "unformatted",
			wantGate:   "FAIL     format (gofmt)",
			wantDetail: "loan.go",
		},
		{
			name:       "should fail when a package that imports the change stops compiling",
			fixture:    "brokenimporter",
			wantGate:   failVet,
			wantDetail: "m.ID undefined",
		},
		{
			name:       "should fail when a file others need is removed",
			fixture:    "unchanged",
			remove:     "member/member.go",
			wantGate:   failVet,
			wantDetail: "example.com/x/member",
		},
		{
			name:       "should fail when go.mod is broken",
			fixture:    "brokengomod",
			wantGate:   failVet,
			wantDetail: "unknown directive: garbage",
		},
		{
			name:       "should fail when a test of a package that imports the change fails",
			fixture:    "failingimporter",
			wantGate:   failTests,
			wantDetail: "total = 6",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			project := clitest.Changed(t, tt.fixture)
			if tt.remove != "" {
				require.NoError(t, os.Remove(filepath.Join(project.Root, tt.remove)))
			}

			got := check(t, project, "--waive", "golangci-lint")

			require.Equal(t, 1, got.Exit, got.Stdout)
			require.Contains(t, got.Stdout, tt.wantGate)
			require.Contains(t, got.Stdout, tt.wantDetail)
		})
	}
}

func TestCheck_ShouldFailOnHardStyleFindings(t *testing.T) {
	t.Parallel()
	project := clitest.Copy(t, "violations")

	got := check(t, project, flagAll, flagNoTest, "--waive", "golangci-lint")

	require.Equal(t, 1, got.Exit, got.Stdout)
	require.Contains(t, got.Stdout, "FAIL     style rules")
	require.Equal(t, []string{
		"HARD S1 bad_name.go:1",
		"HARD S13 lib.go:18",
		"HARD S17 rules_test.go:20",
		"HARD S2 export_test.go:1",
		"HARD S26 export_test.go:1",
		"HARD S27 export_test.go:1",
		"HARD S27 rules_test.go:1",
		"HARD S3 rules_test.go:23",
		"HARD S6 rules_test.go:20",
		"HARD S8 lib.go:10",
		"WARN S10 rules_test.go:15",
		"WARN S11 lib.go:1",
		"WARN S5 rules_test.go:14",
		"WARN S7 rules_test.go:10",
		"WARN S9 rules_test.go:12",
	}, matches(styleLine, got.Stdout))
}

func TestCheck_ShouldEnforceTheKitLintConfig(t *testing.T) {
	t.Parallel()
	requireGolangci(t)
	project := clitest.Copy(t, "kitrules")

	got := check(t, project, flagAll, flagNoTest)

	require.Contains(t, got.Stdout, "FAIL     lint (golangci-lint, kit config)")
	require.Equal(t, []string{
		"loan.go:12 nilerr",
		"loan.go:21 revive",
		"loan.go:29 nolintlint",
		"loan.go:33 revive",
		"loan_test.go:10 usetesting",
		"loan_test.go:11 forbidigo",
		"loan_test.go:9 revive",
		"pointer_helper.go:1 revive",
		"pointer_helper.go:3 modernize",
		"pointer_helper.go:8 modernize",
	}, matches(lintFinding, got.Stdout))
}

func TestCheck_ShouldLintOnlyWhatTheChangeAdds(t *testing.T) {
	t.Parallel()
	requireGolangci(t)
	project := clitest.Changed(t, "lintadded")

	got := check(t, project, flagNoTest)

	require.Equal(t, 1, got.Exit, got.Stdout)
	require.Equal(t, []string{
		"edited.go:5 gochecknoglobals",
		"new.go:3 gochecknoglobals",
	}, matches(lintFinding, got.Stdout))
}

func TestCheck_ShouldFailWhenItCannotLint(t *testing.T) {
	t.Parallel()
	project := clitest.Copy(t, "clean")

	command := checkCommand(project, flagAll, flagNoTest)
	command.Env = []string{clitest.WithoutGolangci(t)}

	got := clitest.Run(t, command)

	require.Equal(t, 1, got.Exit, got.Stdout)
	require.Contains(t, got.Stdout, "golangci-lint is not installed")
}

func TestCheck_ShouldFailWhenTheToolchainIsMissing(t *testing.T) {
	t.Parallel()
	project := clitest.Copy(t, "futurego")

	command := checkCommand(project, flagAll, flagNoTest, "--waive", "golangci-lint")
	command.Env = []string{"GOTOOLCHAIN=auto", "GOPROXY=off"}

	got := clitest.Run(t, command)

	require.Equal(t, 1, got.Exit, got.Stdout)
	require.Contains(t, got.Stdout, failVet)
	require.Contains(t, got.Stdout, "FAIL     style rules")
}

func TestCheck_ShouldReadIntegrationFilesWithoutTheFlag(t *testing.T) {
	t.Parallel()
	requireGolangci(t)
	project := clitest.Copy(t, "integrationmistakes")

	got := check(t, project, flagAll, flagNoTest)

	require.Equal(t, 1, got.Exit, got.Stdout)
	require.Contains(t, got.Stdout, failVet+"\n")
	require.Contains(t, got.Stdout, "loan_test.go:11:14: fmt.Printf format %d has arg \"late\" of wrong type string")
	require.Equal(t, []string{"loan_test.go:11 govet"}, matches(lintFinding, got.Stdout))
	require.Equal(t, []string{"HARD S13 loan_test.go:14"}, matches(styleLine, got.Stdout))
}

func TestCheck_ShouldRunIntegrationTestsOnlyWithTheFlag(t *testing.T) {
	t.Parallel()
	project := clitest.Copy(t, "integrationfailure")

	without := check(t, project, flagAll, "--waive", "golangci-lint")
	with := check(t, project, flagAll, "--waive", "golangci-lint", "--integration")

	require.Equal(t, 0, without.Exit, without.Stdout)
	require.Equal(t, 1, with.Exit, with.Stdout)
	require.Contains(t, with.Stdout, failTests)
}

func TestCheck_ShouldRunWhatTheRepoConfigRecords(t *testing.T) {
	t.Parallel()
	project := clitest.Changed(t, "unchanged")
	project.Overlay(t, "newfile")
	config := clitest.RecordedConfig(t, "recorded.md")

	command := checkCommand(project, flagNoTest)
	command.Env = []string{config, clitest.WithoutGolangci(t)}

	got := clitest.Run(t, command)

	require.Equal(t, 1, got.Exit, got.Stdout)
	lines := gateLine.FindAllString(got.Stdout, -1)
	require.Regexp(t, `^WARN     CI file ci\.yml changed on .*, after the checks were recorded on 2000-01-01`, lines[5])
	require.Equal(t, []string{
		"PASS     format (gofmt)",
		"PASS     vet",
		"PASS     project check: echo first-check",
		"FAIL     project check: echo broken; exit 3",
		"NOT RUN  CI check: image build (runs only in CI)",
		"SKIPPED  lint (golangci-lint is not installed, waived by the project)",
		"PASS     style rules (0 hard, 0 warn, 1 file(s) checked)",
		"SKIPPED  tests (--no-test)",
	}, slices.Delete(lines, 5, 6))
}

func TestCheck_ShouldStopWhenTheBaseIsUnknown(t *testing.T) {
	t.Parallel()
	project := clitest.Changed(t, "unformatted")

	got := check(t, project, "--base", "origin/does-not-exist")

	require.Equal(t, 2, got.Exit, got.Stdout)
	require.Empty(t, got.Stdout)
	require.Contains(t, got.Stderr, "--base origin/does-not-exist is not a commit")
}

func TestCheck_ShouldNotChangeGoModWhenGoflagsAsksForIt(t *testing.T) {
	t.Parallel()
	project := clitest.Copy(t, "missingrequirement")
	before := project.Snapshot(t)

	command := checkCommand(project, flagAll, flagNoTest, "--waive", "golangci-lint")
	command.Env = []string{
		"GOFLAGS=-mod=mod",
		"GOPROXY=file://" + filepath.Join(clitest.GoEnv(t, "GOMODCACHE"), "cache", "download"),
		"GOSUMDB=off",
	}

	got := clitest.Run(t, command)

	require.Contains(t, got.Stdout, "import lookup disabled by -mod=readonly")
	require.Equal(t, before, project.Snapshot(t))
}

func TestCheck_ShouldNotWriteWhatTheLintConfigAsksFor(t *testing.T) {
	t.Parallel()
	requireGolangci(t)
	project := clitest.Copy(t, "writinglintconfig")
	before := project.Snapshot(t)

	got := check(t, project, flagAll, flagNoTest)

	require.Contains(t, got.Stdout, "FAIL     lint (golangci-lint, project config)")
	require.Equal(t, []string{
		"loan.go:3 gochecknoglobals",
		"loan.go:5 gofmt",
	}, matches(lintFinding, got.Stdout))
	require.Equal(t, before, project.Snapshot(t))
}

func TestCheck_ShouldLetAProjectCheckCleanUpWhenTerminated(t *testing.T) {
	t.Parallel()
	project := clitest.Copy(t, "cleanup")
	cmd := clitest.Prepare(t, checkCommand(project, flagAll, flagNoTest, "--repo-lint", "bash cleanup.sh"))
	var out strings.Builder
	cmd.Stdout = &out
	require.NoError(t, cmd.Start())
	require.Eventually(t, func() bool {
		_, err := os.Stat(filepath.Join(project.Root, "started"))
		return err == nil
	}, 30*time.Second, 50*time.Millisecond)

	require.NoError(t, cmd.Process.Signal(syscall.SIGTERM))
	_ = cmd.Wait()

	require.Equal(t, 1, cmd.ProcessState.ExitCode(), out.String())
	require.Contains(t, out.String(), "go-gates: interrupted")
	require.NotContains(t, out.String(), "style rules")
	require.FileExists(t, filepath.Join(project.Root, "cleaned"))
	require.Eventually(t, func() bool {
		return !isRunning(t, filepath.Join(project.Root, "pid"))
	}, 2*time.Second, 20*time.Millisecond, "the child of the project check is still running")
}

func check(t *testing.T, project clitest.Project, args ...string) clitest.Result {
	t.Helper()
	return clitest.Run(t, checkCommand(project, args...))
}

func checkCommand(project clitest.Project, args ...string) clitest.Command {
	return clitest.Command{
		Args: slices.Concat([]string{"check", "--root", project.Root}, args),
	}
}

func requireGolangci(t *testing.T) {
	t.Helper()
	_, err := exec.LookPath("golangci-lint")
	require.NoError(t, err, "these tests need golangci-lint, run mise install")
}

func matches(pattern *regexp.Regexp, out string) []string {
	var found []string
	groups := pattern.FindAllStringSubmatch(out, -1)
	for _, group := range groups {
		found = append(found, strings.Join(group[1:], " "))
	}
	slices.Sort(found)
	return found
}

// A killed process whose parent died stays a zombie until init reaps it, and it no longer runs.
func isRunning(t *testing.T, pidFile string) bool {
	t.Helper()
	content, err := os.ReadFile(pidFile)
	require.NoError(t, err)
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	require.NoError(t, err)
	state, err := exec.CommandContext(t.Context(), "ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && !strings.HasPrefix(strings.TrimSpace(string(state)), "Z")
}
