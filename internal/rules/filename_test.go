package rules

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFileName_ShouldReportAFileNameWithAnUnderscore(t *testing.T) {
	runAnalyzer(t, fileName(), map[string]string{
		"bad_name.go": `package sample // want "file name has an underscore"
`,
		"fine.go":    emptyPackage,
		"ok_test.go": emptyPackage,
	})
}

func TestTestFileName_ShouldReportTestFilesThatTestTheInternals(t *testing.T) {
	runAnalyzer(t, testFileName(), map[string]string{
		"export_test.go": `package sample // want "forbidden test file name"
`,
		"store_internal_test.go": `package sample // want "forbidden test file name"
`,
		"store_test.go": emptyPackage,
	})
}

func TestHasUnderscore_ShouldJudgeTheNameBeforeTheBuildConstraintSuffixes(t *testing.T) {
	tests := []struct {
		name string
		file string
		want bool
	}{
		{
			name: "should flag a name that joins words with an underscore",
			file: "bad_name.go",
			want: true,
		},
		{
			name: "should accept a test file suffix",
			file: "name_test.go",
			want: false,
		},
		{
			name: "should accept an operating system suffix",
			file: "conn_linux.go",
			want: false,
		},
		{
			name: "should accept an architecture suffix",
			file: "conn_amd64.go",
			want: false,
		},
		{
			name: "should accept an operating system and architecture suffix before the test suffix",
			file: "conn_linux_amd64_test.go",
			want: false,
		},
		{
			name: "should flag an underscore before the suffix",
			file: "conn_pool_linux.go",
			want: true,
		},
		{
			name: "should flag a name whose last word is not a platform",
			file: "conn_pool.go",
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, hasUnderscore(tt.file))
		})
	}
}
