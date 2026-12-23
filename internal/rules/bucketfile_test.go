package rules

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestIsBucket_ShouldJudgeTheFileByItsNameAndLayer(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{
			name: "should flag types.go when it sits in a package",
			path: "/app/internal/loan/types.go",
			want: true,
		},
		{
			name: "should flag a test file when it is named for helpers",
			path: "/app/internal/loan/helpers_test.go",
			want: true,
		},
		{
			name: "should accept types.go when it holds a use case contract",
			path: "/app/internal/app/loan/usecase/renew/types.go",
			want: false,
		},
		{
			name: "should flag utils.go when it sits in a use case",
			path: "/app/internal/app/loan/usecase/renew/utils.go",
			want: true,
		},
		{
			name: "should accept a file when it is named after what it models",
			path: "/app/internal/loan/member.go",
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, isBucket(tt.path))
		})
	}
}

func TestBucketFile_ShouldReportTheFile(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), bucketFile(), "bucketfile")
}
