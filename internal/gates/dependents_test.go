package gates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	loanPackage   = "x/loan"
	memberPackage = "x/member"
	clockPackage  = "x/clock"
)

func TestDependents_ShouldFollowImportsAndTestImports(t *testing.T) {
	pkgs := []listedPackage{
		{
			ImportPath: "x/server",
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

	got := dependents(pkgs, func(pkg listedPackage) bool {
		return pkg.ImportPath == memberPackage
	})

	require.Equal(t, []string{"x/server", loanPackage, memberPackage, clockPackage}, got)
}
