package hook

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type (
	brokenReader struct{}
)

func TestReadEvent_ShouldFallBackToAnEmptyEventWhenTheInputIsUnusable(t *testing.T) {
	for _, text := range []string{"", "not json", "[1]", `{"session_id": 7}`, "null"} {
		t.Run("should accept "+text, func(t *testing.T) {
			require.Equal(t, event{}, readEvent(strings.NewReader(text)))
		})
	}
	require.Equal(t, event{}, readEvent(brokenReader{}))
}

func TestReadEvent_ShouldIgnoreUnknownFields(t *testing.T) {
	isActive := true

	got := readEvent(strings.NewReader(`{"session_id":"s","cwd":"/w","stop_hook_active":true,"transcript_path":"/t"}`))

	require.Equal(t, event{
		SessionID:      "s",
		Cwd:            "/w",
		StopHookActive: &isActive,
	}, got)
}

func TestModuleRoot_ShouldFindTheNearestModuleUp(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "internal", "loan")
	require.NoError(t, os.MkdirAll(deep, 0o755))
	_, found, err := moduleRoot(deep)
	require.NoError(t, err)
	require.False(t, found)

	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n"), 0o600))
	got, found, err := moduleRoot(deep)

	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, root, got)
}

func TestRun_ShouldSayNothingWasVerifiedWhenTheFlagsAreWrong(t *testing.T) {
	var out bytes.Buffer

	code := Run(t.Context(), []string{"--nope"}, Env{
		Stdin:  strings.NewReader(""),
		Stdout: &out,
	})

	require.Equal(t, 0, code)
	require.Contains(t, out.String(), `{"systemMessage":"go-gates verified nothing`)
	require.Contains(t, out.String(), "flag provided but not defined")
}

func (brokenReader) Read([]byte) (int, error) {
	return 0, errors.New("closed")
}
