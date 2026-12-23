package gates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
)

type (
	listedPackage struct {
		ImportPath   string
		Dir          string
		Imports      []string
		TestImports  []string
		XTestImports []string
	}
)

// testPackages adds to the changed packages every package whose code or tests import one, directly or not.
func (c *checker) testPackages(ctx context.Context) ([]string, error) {
	if c.opts.all || c.change.module {
		return []string{wholeModule}, nil
	}
	list := []string{"list", "-e", "-json=ImportPath,Dir,Imports,TestImports,XTestImports"}
	args := slices.Concat(list, c.testTagFlags(), []string{wholeModule})
	cmd := c.command(ctx, "go", args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("listing the packages of the module: %w\n%s", err, stderr.String())
	}
	pkgs, err := decodePackages(string(out))
	if err != nil {
		return nil, err
	}
	changed := packagesOf(slices.Concat(c.files, c.change.removed))
	return dependents(pkgs, func(pkg listedPackage) bool {
		rel, err := filepath.Rel(c.root, pkg.Dir)
		return err == nil && slices.Contains(changed, "./"+filepath.ToSlash(rel))
	}), nil
}

func decodePackages(text string) ([]listedPackage, error) {
	var pkgs []listedPackage
	decoder := json.NewDecoder(strings.NewReader(text))
	for {
		var pkg listedPackage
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

func dependents(pkgs []listedPackage, isChanged func(listedPackage) bool) []string {
	affected := map[string]bool{}
	imports := func(paths []string) bool {
		return slices.ContainsFunc(paths, func(path string) bool {
			return affected[path]
		})
	}
	for grew := true; grew; {
		grew = false
		for _, pkg := range pkgs {
			if !affected[pkg.ImportPath] && (isChanged(pkg) || imports(pkg.Imports)) {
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
