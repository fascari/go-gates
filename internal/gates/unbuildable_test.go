package gates

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	coverPackage = "x/cover"
	shelfPackage = "x/shelf"

	noLibrary = "# x/cover\n# [pkg-config --cflags  -- vips]\nPackage vips was not found"
)

func TestUnbuildableIn_ShouldBlameTheMachineOnlyForWhatItLacks(t *testing.T) {
	cgo := t.TempDir()
	writeFile(t, filepath.Join(cgo, "cover.go"), "package cover\n\nimport \"C\"\n")
	writeFile(t, filepath.Join(cgo, "other.go"), "package cover\n")
	tests := []struct {
		name  string
		cover builtPackage
		want  []string
	}{
		{
			name: "should blame it when pkg-config finds no library",
			cover: builtPackage{
				Error: loadError{
					Err: noLibrary,
				},
			},
			want: []string{shelfPackage},
		},
		{
			name: "should blame it when there is no C compiler",
			cover: builtPackage{
				Error: loadError{
					Err: "# runtime/cgo\ncgo: C compiler \"clang\" not found: exec: \"clang\"",
				},
			},
			want: []string{shelfPackage},
		},
		{
			name: "should blame it when cgo is off and the package needs it",
			cover: builtPackage{
				Dir:            cgo,
				IgnoredGoFiles: []string{"cover.go"},
				Error: loadError{
					Err: "build constraints exclude all Go files in /x/cover",
				},
			},
			want: []string{shelfPackage},
		},
		{
			name: "should not blame it when a build tag excludes the package",
			cover: builtPackage{
				Dir:            cgo,
				IgnoredGoFiles: []string{"other.go"},
				Error: loadError{
					Err: "build constraints exclude all Go files in /x/cover",
				},
			},
		},
		{
			name: "should not blame it when the package does not compile",
			cover: builtPackage{
				Error: loadError{
					Err: "cover.go:3:11: fatal error: 'cover.h' file not found",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.cover.ImportPath = coverPackage
			tt.cover.DepOnly = true
			built := []builtPackage{
				tt.cover,
				{
					ImportPath: loanPackage,
				},
				{
					ImportPath: shelfPackage,
					DepsErrors: []loadError{tt.cover.Error},
				},
			}

			require.Equal(t, tt.want, unbuildableIn(built).missing())
		})
	}
}

func TestUnbuildableIn_ShouldCountAPackageWhenOnlyItsTestNeedsTheLibrary(t *testing.T) {
	failure := loadError{
		Err: noLibrary,
	}
	got := unbuildableIn([]builtPackage{
		{
			ImportPath: coverPackage,
			DepOnly:    true,
			Error:      failure,
		},
		{
			ImportPath: loanPackage,
			Dir:        "/m/loan",
		},
		{
			ImportPath: "x/loan_test [x/loan.test]",
			ForTest:    loanPackage,
			DepsErrors: []loadError{failure},
		},
		{
			ImportPath: "x/loan.test",
			DepsErrors: []loadError{failure},
		},
		{
			ImportPath: memberPackage,
			Dir:        "/m/member",
		},
	})

	require.Equal(t, []string{loanPackage}, got.missing())
	require.Equal(t, []string{memberPackage}, got.without([]string{loanPackage, memberPackage}))
	require.Equal(t, []string{memberPackage}, got.without([]string{wholeModule}))
	require.Equal(t, []string{"./member", "./other"}, got.withoutDirs("/m", []string{"./loan", "./member", "./other"}))
}
