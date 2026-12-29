package gates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

type (
	listedModule struct {
		Path string
	}

	listedPackage struct {
		ImportPath   string
		Module       listedModule
		Imports      []string
		TestImports  []string
		XTestImports []string
	}
)

func (c *checker) affectedPackages(ctx context.Context, tagFlags []string) ([]string, error) {
	if c.opts.all || c.change.module {
		return []string{wholeModule}, nil
	}
	fields := []string{"-json=ImportPath,Module,Imports,TestImports,XTestImports"}
	pkgs, err := goList[listedPackage](ctx, c, slices.Concat(fields, tagFlags, []string{wholeModule}))
	if err != nil {
		return nil, err
	}
	return dependents(pkgs, touchedPackages(c.root, c.names, pkgs)), nil
}

func goList[T any](ctx context.Context, c *checker, args []string) ([]T, error) {
	cmd := c.command(ctx, "go", slices.Concat([]string{"list", "-e"}, args)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("listing the packages of the module: %w\n%s", err, stderr.String())
	}
	var pkgs []T
	decoder := json.NewDecoder(strings.NewReader(string(out)))
	for {
		var pkg T
		err := decoder.Decode(&pkg)
		if errors.Is(err, io.EOF) {
			return pkgs, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reading the packages go list printed: %w", err)
		}
		pkgs = append(pkgs, pkg)
	}
}

func touchedPackages(root string, names []string, pkgs []listedPackage) []string {
	if len(pkgs) == 0 {
		return nil
	}
	module := pkgs[0].Module.Path
	listed := map[string]bool{}
	for _, pkg := range pkgs {
		listed[pkg.ImportPath] = true
	}
	var touched []string
	for _, name := range names {
		if _, isNested := nestedModuleOf(root, name); isNested {
			continue
		}
		dir := path.Dir(filepath.ToSlash(name))
		// A removed package is not listed, so only a file that is no source climbs to the package that may read it.
		isSource := strings.HasSuffix(name, ".go") && !isIgnoredByGo(name)
		for !isSource && dir != "." && !listed[path.Join(module, dir)] {
			dir = path.Dir(dir)
		}
		touched = append(touched, path.Join(module, dir))
	}
	slices.Sort(touched)
	return slices.Compact(touched)
}

func dependents(pkgs []listedPackage, changed []string) []string {
	affected := map[string]bool{}
	for _, pkg := range changed {
		affected[pkg] = true
	}
	imports := func(paths []string) bool {
		return slices.ContainsFunc(paths, func(imported string) bool {
			return affected[imported]
		})
	}
	for grew := true; grew; {
		grew = false
		for _, pkg := range pkgs {
			if !affected[pkg.ImportPath] && imports(pkg.Imports) {
				affected[pkg.ImportPath] = true
				grew = true
			}
		}
	}
	var found []string
	for _, pkg := range pkgs {
		if affected[pkg.ImportPath] || imports(pkg.TestImports) || imports(pkg.XTestImports) {
			found = append(found, pkg.ImportPath)
		}
	}
	return found
}
