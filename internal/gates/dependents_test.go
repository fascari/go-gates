package gates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	loanPackage   = "x/loan"
	memberPackage = "x/member"
	clockPackage  = "x/clock"
	serverPackage = "x/server"
)

func TestDependents_ShouldFollowImportsAndTestImports(t *testing.T) {
	pkgs := []listedPackage{
		{
			ImportPath: serverPackage,
			Imports:    []string{loanPackage},
		},
		{
			ImportPath: loanPackage,
			Imports:    []string{memberPackage},
		},
		{
			ImportPath: memberPackage,
		},
		{
			ImportPath:   clockPackage,
			XTestImports: []string{loanPackage},
		},
		{
			ImportPath: "x/watch",
			Imports:    []string{clockPackage},
		},
	}

	got := dependents(pkgs, []string{memberPackage})

	require.Equal(t, []string{serverPackage, loanPackage, memberPackage, clockPackage}, got)
}

func TestDependents_ShouldFindWhatImportedARemovedPackage(t *testing.T) {
	pkgs := []listedPackage{
		{
			ImportPath: serverPackage,
			Imports:    []string{memberPackage},
		},
		{
			ImportPath: loanPackage,
		},
	}

	got := dependents(pkgs, []string{memberPackage})

	require.Equal(t, []string{serverPackage}, got)
}

func TestTouchedPackages_ShouldNameThePackageOfEachFile(t *testing.T) {
	root := t.TempDir()
	module := listedModule{
		Path: "x",
	}
	pkgs := []listedPackage{
		{
			ImportPath: "x",
			Module:     module,
		},
		{
			ImportPath: loanPackage,
			Module:     module,
		},
	}
	tests := []struct {
		name string
		file string
		want []string
	}{
		{
			name: "should name the package of a Go file",
			file: "loan/loan.go",
			want: []string{loanPackage},
		},
		{
			name: "should name the package of a removed Go file when nothing is left of it",
			file: "member/member.go",
			want: []string{memberPackage},
		},
		{
			name: "should name the root package when the file is at the root",
			file: "main.go",
			want: []string{"x"},
		},
		{
			name: "should name the package that may embed or test with the file when it is not a Go file",
			file: "loan/testdata/receipts/one.json",
			want: []string{loanPackage},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, touchedPackages(root, []string{tt.file}, pkgs))
		})
	}
}
