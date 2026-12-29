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
	duration    = regexp.MustCompile(` \[\d+\.\ds\]$`)
	hardLine    = regexp.MustCompile(`(?m)^ +HARD +(S\d+) +(\S+:\d+)`)
	oldLine     = regexp.MustCompile(`(?m)^ +WARN +(S\d+) +(\S+:\d+).* \(existing code\)$`)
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
	}, gateLines(got.Stdout))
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
			name:       "should fail when a package that imports the change only with the integration tag stops compiling",
			fixture:    "brokentaggedimporter",
			wantGate:   failVet,
			wantDetail: "loan/loan.go:8:9: invalid operation",
		},
		{
			name:       "should fail when a file others need is removed",
			fixture:    "unchanged",
			remove:     "member/member.go",
			wantGate:   failVet,
			wantDetail: "example.com/x/member",
		},
		{
			name:       "should fail when only go.mod changes and breaks the imports",
			fixture:    "renamedmodule",
			wantGate:   failVet,
			wantDetail: "no required module provides package example.com/x/member",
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

func TestCheck_ShouldPassWhenAnUnrelatedPackageCannotBuildHere(t *testing.T) {
	t.Parallel()
	project := clitest.Changed(t, "missinglibrary")

	got := check(t, project, "--waive", "golangci-lint")

	require.Equal(t, 0, got.Exit, got.Stdout)
	require.Contains(t, got.Stdout, "PASS     vet")
	require.Contains(t, got.Stdout, "PASS     tests")
	require.NotContains(t, got.Stdout, "go-gates-no-such-library")
}

func TestCheck_ShouldSayWhichPackagesCannotBuildHereAndCheckTheOthers(t *testing.T) {
	t.Parallel()
	project := clitest.Changed(t, "missinglibraryimported")

	without := check(t, project, "--waive", "golangci-lint")
	project.Overlay(t, "textfee")
	with := check(t, project, "--waive", "golangci-lint")

	require.Equal(t, 1, without.Exit, without.Stdout)
	require.Contains(t, without.Stdout, "FAIL     packages this machine cannot build")
	require.Contains(t, without.Stdout, "example.com/x/shelf\n")
	require.Contains(t, without.Stdout, "go-gates-no-such-library")
	require.Contains(t, without.Stdout, "PASS     vet")
	require.Contains(t, without.Stdout, "PASS     tests")
	require.Equal(t, 1, with.Exit, with.Stdout)
	require.Contains(t, with.Stdout, "FAIL     packages this machine cannot build")
	require.Contains(t, with.Stdout, failVet)
	require.Contains(t, with.Stdout, "loan/loan.go:6:9: invalid operation")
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

func TestCheck_ShouldFailOnlyOnTheStyleViolationsTheChangeMakes(t *testing.T) {
	tests := []struct {
		name     string
		fixture  string
		remove   string
		wantExit int
		wantHard []string
		wantOld  []string
	}{
		{
			name:     "should warn when the edited files already had the violations",
			fixture:  "oldviolations",
			wantExit: 0,
			wantOld: []string{
				"S1 internal/app/loan/late_days.go:1",
				"S19 internal/app/loan/loan.go:19",
				"S20 internal/app/loan/loan.go:9",
				"S22 internal/app/loan/loan.go:24",
				"S23 internal/app/loan/loan.go:32",
				"S24 internal/app/loan/loan.go:43",
				"S26 internal/app/loan/fixtures_test.go:1",
				"S27 internal/app/loan/fixtures_test.go:1",
				"S30 internal/app/loan/loan.go:70",
				"S31 internal/app/loan/loan.go:55",
				"S33 internal/app/loan/loan.go:62",
				"S36 internal/app/loan/loan.go:48",
				"S45 internal/app/loan/fee.go:10",
				"S45 internal/app/loan/fee.go:14",
				"S46 internal/app/loan/fee.go:5",
				"S47 internal/app/loan/fee_test.go:5",
			},
		},
		{
			name:     "should fail when an added file or an edit of old code makes the violations",
			fixture:  "madeviolations",
			wantExit: 1,
			wantHard: []string{
				"S19 internal/app/loan/loan.go:68",
				"S20 internal/app/loan/loan.go:9",
				"S23 internal/app/loan/loan.go:22",
				"S23 internal/app/loan/loan.go:31",
				"S24 internal/app/loan/loan.go:40",
				"S25 internal/app/loan/utils.go:1",
				"S26 internal/app/loan/member_test.go:1",
				"S28 internal/app/loan/remote_test.go:9",
				"S30 internal/app/loan/loan.go:60",
				"S32 internal/app/loan/loan_test.go:11",
				"S33 internal/app/loan/loan.go:52",
				"S36 internal/app/loan/loan.go:45",
				"S45 internal/app/loan/desk.go:13",
				"S45 internal/app/loan/desk.go:3",
				"S46 internal/app/loan/desk.go:6",
				"S47 internal/app/loan/desk_test.go:6",
			},
			wantOld: []string{"S45 internal/app/loan/desk.go:12"},
		},
		{
			name:     "should fail on the name of a renamed file and warn about the code it kept",
			fixture:  "renamedfile",
			remove:   "loan.go",
			wantExit: 1,
			wantHard: []string{"S1 loan_days.go:1", "S27 loan_test.go:1"},
			wantOld:  []string{"S22 loan_days.go:7"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			project := clitest.Changed(t, tt.fixture)
			if tt.remove != "" {
				require.NoError(t, os.Remove(filepath.Join(project.Root, tt.remove)))
				project.Git(t, "add", "-A")
			}

			got := check(t, project, flagNoTest, "--waive", "golangci-lint")

			require.Equal(t, tt.wantExit, got.Exit, got.Stdout)
			require.Equal(t, tt.wantHard, matches(hardLine, got.Stdout))
			require.Equal(t, tt.wantOld, matches(oldLine, got.Stdout))
		})
	}
}

func TestCheck_ShouldEnforceTheKitLintConfig(t *testing.T) {
	t.Parallel()
	requireGolangci(t)
	project := clitest.Copy(t, "kitrules")

	got := check(t, project, flagAll, flagNoTest)

	require.Contains(t, got.Stdout, "FAIL     lint (golangci-lint, kit config)")
	require.Equal(t, []string{
		"loan.go:12 nilerr",
		"loan.go:17 decorder",
		"loan.go:21 revive",
		"loan.go:29 nolintlint",
		"loan.go:33 revive",
		"loan.go:5 grouper",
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
		"new.go:4 gochecknoglobals",
	}, matches(lintFinding, got.Stdout))
}

func TestCheck_ShouldFailWhenItCannotLint(t *testing.T) {
	t.Parallel()
	clitest.SkipWithSystemGolangci(t)
	project := clitest.Copy(t, "clean")

	command := checkCommand(project, flagAll, flagNoTest)
	command.Env = clitest.WithoutGolangci(t)

	got := clitest.Run(t, command)

	require.Equal(t, 1, got.Exit, got.Stdout)
	require.Contains(t, got.Stdout, "golangci-lint was not found on PATH or in the mise shims")
}

func TestCheck_ShouldFindAToolThatOnlyTheMiseShimsHold(t *testing.T) {
	t.Parallel()
	project := clitest.Copy(t, "clean")
	data := t.TempDir()
	shims := filepath.Join(data, "shims")
	require.NoError(t, os.Mkdir(shims, 0o750))
	succeeds, err := exec.LookPath("true")
	require.NoError(t, err)
	require.NoError(t, os.Symlink(succeeds, filepath.Join(shims, "golangci-lint")))
	require.NoError(t, os.Symlink(succeeds, filepath.Join(shims, "only-in-shims")))

	command := checkCommand(project, flagAll, flagNoTest, "--repo-lint", "only-in-shims")
	command.Env = append(clitest.WithoutGolangci(t), "MISE_DATA_DIR="+data)

	got := clitest.Run(t, command)

	require.Equal(t, 0, got.Exit, got.Stdout)
	require.Contains(t, got.Stdout, "PASS     project check: only-in-shims")
	require.Contains(t, got.Stdout, "PASS     lint (golangci-lint, project config)")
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
	require.Contains(t, got.Stdout, failVet+" [")
	require.Contains(t, got.Stdout, "loan_test.go:8:10: (*testing.common).Logf format %d has arg \"late\" of wrong type string")
	require.Equal(t, []string{"loan_test.go:8 govet"}, matches(lintFinding, got.Stdout))
	require.Equal(t, []string{"HARD S13 loan_test.go:11"}, matches(styleLine, got.Stdout))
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
	clitest.SkipWithSystemGolangci(t)
	project := clitest.Changed(t, "unchanged")
	project.Overlay(t, "newfile")
	config := clitest.RecordedConfig(t, "recorded.md")

	command := checkCommand(project, flagNoTest)
	command.Env = append(clitest.WithoutGolangci(t), config)

	got := clitest.Run(t, command)

	require.Equal(t, 1, got.Exit, got.Stdout)
	lines := gateLines(got.Stdout)
	require.Regexp(t, `^WARN     CI file ci\.yml changed on .*, after the checks were recorded on 2000-01-01`, lines[5])
	require.Equal(t, []string{
		"PASS     format (gofmt)",
		"PASS     vet",
		"PASS     project check: echo first-check",
		"FAIL     project check: echo broken; exit 3",
		"NOT RUN  CI check: image build (runs only in CI)",
		"SKIPPED  lint (golangci-lint was not found, waived by the project)",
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

func gateLines(out string) []string {
	lines := gateLine.FindAllString(out, -1)
	for i, line := range lines {
		lines[i] = duration.ReplaceAllString(line, "")
	}
	return lines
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

func isRunning(t *testing.T, pidFile string) bool {
	t.Helper()
	content, err := os.ReadFile(pidFile)
	require.NoError(t, err)
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	require.NoError(t, err)
	state, err := exec.CommandContext(t.Context(), "ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && !strings.HasPrefix(strings.TrimSpace(string(state)), "Z")
}
