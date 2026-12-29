package hook

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fascari/go-gates/internal/gitdiff"
)

func TestRememberStart_ShouldKeepTheFirstOneOfEachSession(t *testing.T) {
	isolateCache(t)
	first := gitdiff.Snapshot{
		Top:   "/project",
		Head:  "a1",
		Files: map[string]string{"loan.go": "h1"},
	}
	later := gitdiff.Snapshot{
		Top:  "/project",
		Head: "b2",
	}
	require.NoError(t, rememberStart("mine", first))
	require.NoError(t, rememberStart("mine", later))

	got, found := startOf("mine", "/project")
	require.True(t, found)
	require.Equal(t, first, got)

	_, found = startOf("other", "/project")
	require.False(t, found)
	_, found = startOf("mine", "/elsewhere")
	require.False(t, found)
}

func TestEvent_BeginsSession_ShouldAcceptOnlyASessionWithNoEarlierWork(t *testing.T) {
	tests := []struct {
		name string
		in   event
		want bool
	}{
		{
			name: "should accept a new session",
			in: event{
				SessionID: "s",
				Source:    "startup",
			},
			want: true,
		},
		{
			name: "should accept a session when it was cleared",
			in: event{
				SessionID: "s",
				Source:    "clear",
			},
			want: true,
		},
		{
			name: "should refuse a resumed session",
			in: event{
				SessionID: "s",
				Source:    "resume",
			},
		},
		{
			name: "should refuse a forked session",
			in: event{
				SessionID: "s",
				Source:    "fork",
			},
		},
		{
			name: "should refuse a session when it has no id",
			in: event{
				Source: "startup",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.in.beginsSession())
		})
	}
}
