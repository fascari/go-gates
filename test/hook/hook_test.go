//go:build integration && unix

package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fascari/go-gates/test/clitest"
)

const (
	decisionBlock = "block"
	adoptedConfig = "adopted.md"

	formattedFixture   = "formatted"
	unformattedFixture = "unformatted"
)

type (
	answer struct {
		Decision      string `json:"decision"`
		Reason        string `json:"reason"`
		SystemMessage string `json:"systemMessage"`
	}

	harness struct {
		root string
		env  []string
	}
)

func TestMain(m *testing.M) {
	os.Exit(clitest.Main(m))
}

func TestHook_ShouldStaySilentWhenThereIsNothingToFix(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		config  string
	}{
		{
			name:    "should be silent when every gate passes",
			fixture: formattedFixture,
			config:  adoptedConfig,
		},
		{
			name:    "should be silent when the repository did not adopt go-gates",
			fixture: unformattedFixture,
			config:  "notadopted.md",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t, clitest.Changed(t, tt.fixture), tt.config)

			require.Empty(t, h.stop(t, "s1"))
		})
	}
}

func TestHook_ShouldHoldASessionOnlyForItsOwnWork(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		act     func(t *testing.T, h harness, project clitest.Project)
		want    string
	}{
		{
			name:    "should be silent when the failure was there before the session",
			fixture: unformattedFixture,
			act:     func(*testing.T, harness, clitest.Project) {},
		},
		{
			name:    "should be silent when the session only adds good code next to the failure",
			fixture: unformattedFixture,
			act: func(t *testing.T, _ harness, project clitest.Project) {
				project.Overlay(t, "goodfile")
			},
		},
		{
			name:    "should block when the session breaks a gate",
			fixture: formattedFixture,
			act: func(t *testing.T, _ harness, project clitest.Project) {
				project.Overlay(t, "unformatted/after")
			},
			want: decisionBlock,
		},
		{
			name:    "should block when the session breaks a gate and commits it",
			fixture: formattedFixture,
			act: func(t *testing.T, _ harness, project clitest.Project) {
				project.Git(t, "switch", "-q", "-c", "topic")
				project.Overlay(t, "unformatted/after")
				project.Commit(t)
			},
			want: decisionBlock,
		},
		{
			name:    "should block when the session breaks a gate and is resumed",
			fixture: formattedFixture,
			act: func(t *testing.T, h harness, project clitest.Project) {
				project.Overlay(t, "unformatted/after")
				h.begin(t, "resume")
			},
			want: decisionBlock,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			project := clitest.Changed(t, tt.fixture)
			h := newHarness(t, project, adoptedConfig)
			h.begin(t, "startup")

			tt.act(t, h, project)

			require.Equal(t, tt.want, h.stop(t, "s1").Decision)
		})
	}
}

func TestHook_ShouldCheckTheWholeBranchWhenItDidNotSeeTheSessionStart(t *testing.T) {
	t.Parallel()
	h := newHarness(t, clitest.Changed(t, unformattedFixture), adoptedConfig)
	h.begin(t, "resume")

	require.Equal(t, decisionBlock, h.stop(t, "s1").Decision)
}

func TestHook_ShouldNotBlockOnTheProjectLintOfAFileTheSessionDidNotTouch(t *testing.T) {
	t.Parallel()
	project := clitest.Changed(t, "projectlint")
	h := newLintingHarness(t, project)
	h.begin(t, "startup")
	project.Overlay(t, "goodfile")

	require.Empty(t, h.stop(t, "s1"))
}

func TestHook_ShouldBlockOnceForTheSameTree(t *testing.T) {
	t.Parallel()
	project := clitest.Changed(t, unformattedFixture)
	h := newHarness(t, project, adoptedConfig)
	before := project.Snapshot(t)

	first := h.stop(t, "s1")
	again := h.stop(t, "s1")

	require.Equal(t, decisionBlock, first.Decision)
	require.Contains(t, first.Reason, "FAIL format (gofmt)\nloan.go\n")
	require.Empty(t, again.Decision)
	require.Contains(t, again.SystemMessage, "go-gates still fails")
	require.Equal(t, before, project.Snapshot(t))
}

func TestHook_ShouldReleaseTheAgentAfterThreeBlocks(t *testing.T) {
	t.Parallel()
	h := newHarness(t, clitest.Changed(t, unformattedFixture), adoptedConfig)

	var decisions []string
	for range 4 {
		decisions = append(decisions, h.stop(t, "s1").Decision)
		h.edit(t)
	}

	require.Equal(t, []string{decisionBlock, decisionBlock, decisionBlock, ""}, decisions)
}

func TestHook_ShouldCheckAgainOnlyWhenSomethingChanged(t *testing.T) {
	t.Parallel()
	h := newHarness(t, clitest.Changed(t, formattedFixture), "counting.md")
	runs := filepath.Join(t.TempDir(), "runs")
	h.env = append(h.env, "RUNS="+runs)
	runsAfterStop := func(session string) int {
		require.Empty(t, h.stop(t, session))
		text, err := os.ReadFile(runs)
		require.NoError(t, err)
		return strings.Count(string(text), "run\n")
	}

	first := runsAfterStop("s1")
	sameTree := runsAfterStop("s2")
	h.edit(t)
	edited := runsAfterStop("s1")
	h.env = append(h.env, clitest.RecordedConfig(t, "countingedited.md"))
	configEdited := runsAfterStop("s1")

	require.Equal(t, []int{1, 1, 2, 3}, []int{first, sameTree, edited, configEdited})
}

func TestHook_ShouldCheckWhatTheAgentCommitted(t *testing.T) {
	t.Parallel()
	project := clitest.Changed(t, unformattedFixture)
	project.Git(t, "switch", "-q", "-c", "topic")
	project.Commit(t)

	got := newHarness(t, project, adoptedConfig).stop(t, "s1")

	require.Equal(t, decisionBlock, got.Decision)
	require.Contains(t, got.Reason, "loan.go")
}

func TestHook_ShouldTellTheUserOnceAboutLintTheProjectDoesNotEnforce(t *testing.T) {
	t.Parallel()
	project := clitest.Changed(t, "linted")
	h := newLintingHarness(t, project)

	first := h.stop(t, "s1")
	sameTree := h.stop(t, "s1")
	h.edit(t)
	sameFindings := h.stop(t, "s1")
	otherSession := h.stop(t, "s2")
	project.Overlay(t, "lintedagain")
	otherFindings := h.stop(t, "s1")

	require.Empty(t, first.Decision)
	require.Contains(t, first.SystemMessage, "loan.go:3:5: Limit is a global variable")
	require.Empty(t, sameTree)
	require.Empty(t, sameFindings)
	require.Equal(t, first.SystemMessage[:80], otherSession.SystemMessage[:80])
	require.Empty(t, otherFindings.Decision)
	require.Contains(t, otherFindings.SystemMessage, "fee.go:3:5: Fee is a global variable")
}

func TestHook_ShouldKeepLintTheProjectDoesNotEnforceApartFromWhatBlocks(t *testing.T) {
	t.Parallel()
	h := newLintingHarness(t, clitest.Changed(t, "lintedandunformatted"))

	got := h.stop(t, "s1")

	require.Equal(t, decisionBlock, got.Decision)
	fix, leave, isSplit := strings.Cut(got.Reason, "Leave these alone and report them to the user")
	require.True(t, isSplit, got.Reason)
	require.Contains(t, fix, "FAIL format (gofmt)\nloan.go\n")
	require.NotContains(t, fix, "global variable")
	require.Contains(t, leave, "loan.go:3:5: Limit is a global variable")
}

func TestHook_ShouldBlockOnTheLintOfTheProject(t *testing.T) {
	t.Parallel()
	h := newLintingHarness(t, clitest.Changed(t, "projectlint"))

	got := h.stop(t, "s1")

	require.Equal(t, decisionBlock, got.Decision)
	require.Contains(t, got.Reason, "FAIL lint (golangci-lint, project config)\nloan.go:3:5: Limit is a global variable")
}

func TestHook_ShouldNotSendTheViolationsOfOldCode(t *testing.T) {
	t.Parallel()
	h := newHarness(t, clitest.Changed(t, "oldviolation"), adoptedConfig)

	got := h.stop(t, "s1")

	require.Equal(t, decisionBlock, got.Decision)
	require.Contains(t, got.Reason, "S21")
	require.NotContains(t, got.Reason, "S22")
}

func TestHook_ShouldNameTheLintThatDidNotRunNextToAFailure(t *testing.T) {
	t.Parallel()
	clitest.SkipWithSystemGolangci(t)
	h := newHarness(t, clitest.Changed(t, unformattedFixture), "nowaiver.md")

	got := h.stop(t, "s1")

	require.Equal(t, decisionBlock, got.Decision)
	require.Contains(t, got.Reason, "FAIL format (gofmt)\nloan.go\n")
	require.Contains(t, got.Reason, "\nNOT RUN lint (golangci-lint): golangci-lint was not found on PATH")
}

func TestHook_ShouldSayWhenItCouldNotCheck(t *testing.T) {
	tests := []struct {
		name    string
		config  string
		args    []string
		wantOut string
	}{
		{
			name:    "should say so when golangci-lint is missing",
			config:  "nowaiver.md",
			wantOut: "golangci-lint was not found on PATH or in the mise shims",
		},
		{
			name:    "should say so when the command of a check is missing",
			config:  "missingcommand.md",
			wantOut: "no-such-command-here",
		},
		{
			name:    "should say so when the config is broken",
			config:  "unknownlabel.md",
			wantOut: `unknown label "Domain:"`,
		},
		{
			name:    "should say so when its time runs out",
			config:  "slow.md",
			args:    []string{"--timeout", "3s"},
			wantOut: "the time limit of the hook ran out",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.config == "nowaiver.md" {
				clitest.SkipWithSystemGolangci(t)
			}
			h := newHarness(t, clitest.Changed(t, formattedFixture), tt.config)

			got := h.stop(t, "s1", tt.args...)

			require.Empty(t, got.Decision)
			require.Contains(t, got.SystemMessage, "go-gates verified nothing")
			require.Contains(t, got.SystemMessage, tt.wantOut)
		})
	}
}

func newHarness(t *testing.T, project clitest.Project, config string) harness {
	t.Helper()
	return harness{
		root: project.Root,
		env:  append(clitest.WithoutGolangci(t), clitest.RecordedConfig(t, config)),
	}
}

func newLintingHarness(t *testing.T, project clitest.Project) harness {
	t.Helper()
	_, err := exec.LookPath("golangci-lint")
	require.NoError(t, err, "these tests need golangci-lint, run mise install")
	h := newHarness(t, project, "nowaiver.md")
	h.env = append(h.env, "PATH="+os.Getenv("PATH"))
	return h
}

func (h harness) stop(t *testing.T, session string, args ...string) answer {
	t.Helper()
	result := clitest.Run(t, clitest.Command{
		Args:  slices.Concat([]string{"hook"}, args),
		Env:   h.env,
		Stdin: fmt.Sprintf(`{"session_id":%q,"cwd":%q,"stop_hook_active":false}`, session, h.root),
	})
	require.Equal(t, 0, result.Exit, result.Stderr)
	var got answer
	if result.Stdout != "" {
		require.NoError(t, json.Unmarshal([]byte(result.Stdout), &got), result.Stdout)
	}
	return got
}

func (h harness) begin(t *testing.T, source string) {
	t.Helper()
	result := clitest.Run(t, clitest.Command{
		Args:  []string{"hook"},
		Env:   h.env,
		Stdin: fmt.Sprintf(`{"hook_event_name":"SessionStart","source":%q,"session_id":"s1","cwd":%q}`, source, h.root),
	})
	require.Equal(t, 0, result.Exit, result.Stderr)
	require.Empty(t, result.Stdout)
}

func (h harness) edit(t *testing.T) {
	t.Helper()
	file, err := os.OpenFile(filepath.Join(h.root, "loan.go"), os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = file.WriteString("\n// TODO: edited.\n")
	require.NoError(t, err)
	require.NoError(t, file.Close())
}
