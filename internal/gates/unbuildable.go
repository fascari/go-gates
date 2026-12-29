package gates

import (
	"cmp"
	"context"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	unbuildableTitle = "packages this machine cannot build"
	allFilesExcluded = "build constraints exclude all Go files"
)

var (
	missingLibrary = regexp.MustCompile(`(?m)^# \[pkg-config `)
	noCompiler     = regexp.MustCompile(`(?m)^cgo: C compiler .* not found`)
)

type (
	loadError struct {
		Err string
	}

	builtPackage struct {
		ImportPath     string
		Dir            string
		ForTest        string
		DepOnly        bool
		IgnoredGoFiles []string
		Error          loadError
		DepsErrors     []loadError
	}

	// unbuildable is empty until vet fails, so a machine that builds everything pays nothing for it.
	unbuildable struct {
		dirs   map[string]string
		broken map[string]bool
		causes []string
	}
)

func (c *checker) findUnbuildable(ctx context.Context, tagFlags, pkgs []string) (unbuildable, error) {
	fields := []string{"-compiled", "-test", "-deps", "-json=ImportPath,Dir,ForTest,DepOnly,IgnoredGoFiles,Error,DepsErrors"}
	built, err := goList[builtPackage](ctx, c, slices.Concat(fields, tagFlags, pkgs))
	if err != nil {
		return unbuildable{}, err
	}
	return unbuildableIn(built), nil
}

func mayLackSomething(output string) bool {
	return missingLibrary.MatchString(output) || noCompiler.MatchString(output) || strings.Contains(output, allFilesExcluded)
}

func unbuildableIn(built []builtPackage) unbuildable {
	found := unbuildable{
		dirs:   map[string]string{},
		broken: map[string]bool{},
	}
	for _, pkg := range built {
		if pkg.isBlamedOnMachine() {
			found.causes = append(found.causes, strings.TrimSpace(pkg.Error.Err))
		}
	}
	for _, pkg := range built {
		if pkg.DepOnly {
			continue
		}
		name := cmp.Or(pkg.ForTest, strings.TrimSuffix(pkg.ImportPath, ".test"))
		if pkg.ForTest == "" && name == pkg.ImportPath {
			found.dirs[name] = pkg.Dir
		}
		if slices.ContainsFunc(append(pkg.DepsErrors, pkg.Error), found.isCause) {
			found.broken[name] = true
		}
	}
	slices.Sort(found.causes)
	found.causes = slices.Compact(found.causes)
	return found
}

func (p builtPackage) isBlamedOnMachine() bool {
	switch {
	case missingLibrary.MatchString(p.Error.Err), noCompiler.MatchString(p.Error.Err):
		return true
	case strings.Contains(p.Error.Err, allFilesExcluded):
		return slices.ContainsFunc(p.IgnoredGoFiles, func(name string) bool {
			return usesCgo(filepath.Join(p.Dir, name))
		})
	default:
		return false
	}
}

func usesCgo(file string) bool {
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	if err != nil {
		return false
	}
	for _, imported := range parsed.Imports {
		if imported.Path.Value == `"C"` {
			return true
		}
	}
	return false
}

func (u unbuildable) isCause(failure loadError) bool {
	return slices.Contains(u.causes, strings.TrimSpace(failure.Err))
}

func (u unbuildable) missing() []string {
	return slices.Sorted(maps.Keys(u.broken))
}

func (u unbuildable) without(pkgs []string) []string {
	if len(u.broken) == 0 {
		return pkgs
	}
	if slices.Equal(pkgs, []string{wholeModule}) {
		pkgs = slices.Sorted(maps.Keys(u.dirs))
	}
	return slices.DeleteFunc(slices.Clone(pkgs), func(pkg string) bool {
		return u.broken[pkg]
	})
}

func (u unbuildable) withoutDirs(root string, dirs []string) []string {
	if len(u.broken) == 0 {
		return dirs
	}
	if slices.Equal(dirs, []string{wholeModule}) {
		return u.without(dirs)
	}
	broken := map[string]bool{}
	for pkg := range u.broken {
		if rel, err := filepath.Rel(root, u.dirs[pkg]); err == nil {
			broken["./"+filepath.ToSlash(rel)] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(dirs), func(dir string) bool {
		return broken[dir]
	})
}
