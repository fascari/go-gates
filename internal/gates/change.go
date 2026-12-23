package gates

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type (
	// change holds what a diff touches besides the Go files that can still be read.
	change struct {
		removed []string
		// widowed holds the tests whose source file is gone, renamed or removed.
		widowed []string
		module  bool
		nested  []string
	}
)

func changeIn(root string, names []string) change {
	var found change
	for _, name := range names {
		if isIgnoredByGo(name) {
			continue
		}
		nested, isNested := nestedModuleOf(root, name)
		isModule := isModuleFile(filepath.Base(name))
		switch {
		case isNested && (isModule || strings.HasSuffix(name, ".go")):
			found.nested = append(found.nested, nested)
		case isNested:
		case isModule && filepath.Dir(name) == ".":
			found.module = true
		case strings.HasSuffix(name, ".go") && !isRegularFile(filepath.Join(root, name)):
			found.removed = append(found.removed, name)
			test := strings.TrimSuffix(name, ".go") + "_test.go"
			if !inSkippedDir(root, name) && isRegularFile(filepath.Join(root, test)) {
				found.widowed = append(found.widowed, test)
			}
		default:
		}
	}
	slices.Sort(found.nested)
	found.nested = slices.Compact(found.nested)
	return found
}

func isModuleFile(base string) bool {
	return slices.Contains([]string{"go.mod", "go.sum", "go.work", "go.work.sum"}, base)
}

func isIgnoredByGo(name string) bool {
	dirs := strings.Split(filepath.ToSlash(filepath.Dir(name)), "/")
	return slices.ContainsFunc(dirs, func(dir string) bool {
		return dir != "." && hasIgnoredName(dir)
	})
}

func nestedModuleOf(root, name string) (string, bool) {
	for dir := filepath.Dir(name); dir != "."; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(root, dir, "go.mod")); err == nil {
			return filepath.ToSlash(dir), true
		}
	}
	return "", false
}

func nestedNote(modules []string) string {
	return fmt.Sprintf("changed but not checked, because each is a module of its own: %s (run check with --root for each)",
		strings.Join(modules, ", "))
}
