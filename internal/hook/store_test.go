package hook

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStore_Blocks_ShouldHoldTheRowOfOneSession(t *testing.T) {
	isolateCache(t)
	mine := opened(t, "mine")
	other := opened(t, "other")
	first := block{
		Tree:      "t1",
		Remaining: "vet",
	}
	second := block{
		Tree:      "t2",
		Remaining: "tests",
	}
	for _, b := range []block{first, first, second} {
		require.NoError(t, mine.record(b))
	}

	got, err := mine.blocks()
	require.NoError(t, err)
	require.Equal(t, []block{first, second}, got)
	untouched, err := other.blocks()
	require.NoError(t, err)
	require.Empty(t, untouched)

	require.NoError(t, mine.recordPass(pass{
		Tree: "t3",
	}))
	ended, err := mine.blocks()
	require.NoError(t, err)
	require.Empty(t, ended)
	_, passed := other.passOf("t3")
	require.True(t, passed)
}

func TestStore_Record_ShouldLoseNoBlockWhenHooksRunAtOnce(t *testing.T) {
	isolateCache(t)
	const writers = 20
	s := opened(t, "shared")
	errs := make([]error, writers)
	var wg sync.WaitGroup
	for i := range writers {
		wg.Go(func() {
			errs[i] = s.record(block{
				Tree: fmt.Sprintf("tree-%d", i),
			})
		})
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	got, err := s.blocks()
	require.NoError(t, err)
	require.Len(t, got, writers)
}

func isolateCache(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
}

func opened(t *testing.T, session string) store {
	t.Helper()
	s, err := openStore(session, "/project")
	require.NoError(t, err)
	return s
}
