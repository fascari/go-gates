package gates

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func existingGoFiles(root string, names []string) []string {
	var files []string
	for _, name := range names {
		if strings.HasSuffix(name, ".go") && !inSkippedDir(root, name) && isRegularFile(filepath.Join(root, name)) {
			files = append(files, name)
		}
	}
	return files
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func inSkippedDir(root, name string) bool {
	for dir := filepath.Dir(name); dir != "."; dir = filepath.Dir(dir) {
		if isSkippedDir(filepath.Join(root, dir)) {
			return true
		}
	}
	return false
}

func walkGoFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != root && isSkippedDir(path) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	return files, err
}

func isSkippedDir(path string) bool {
	if hasIgnoredName(filepath.Base(path)) {
		return true
	}
	_, err := os.Stat(filepath.Join(path, "go.mod"))
	return err == nil
}

func hasIgnoredName(dir string) bool {
	return slices.Contains([]string{"vendor", "testdata"}, dir) || strings.HasPrefix(dir, ".") || strings.HasPrefix(dir, "_")
}

func isGenerated(root, name string) bool {
	return hasGeneratedName(name) || hasGeneratedHeader(root, name)
}

func hasGeneratedName(name string) bool {
	slashed := "/" + name
	return strings.Contains(slashed, "/mocks/") ||
		strings.Contains(slashed, "/vendor/") ||
		strings.HasSuffix(name, ".pb.go") ||
		strings.HasSuffix(name, ".gen.go") ||
		strings.HasSuffix(name, "_gen.go")
}

func hasGeneratedHeader(root, name string) bool {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return false
	}
	defer func() {
		_ = dir.Close()
	}()
	src, err := dir.ReadFile(name)
	if err != nil {
		return false
	}
	mode := parser.ParseComments | parser.PackageClauseOnly | parser.SkipObjectResolution
	file, err := parser.ParseFile(token.NewFileSet(), name, src, mode)
	return err == nil && ast.IsGenerated(file)
}

func packagesOf(files []string) []string {
	var dirs []string
	for _, name := range files {
		dirs = append(dirs, "./"+filepath.ToSlash(filepath.Dir(name)))
	}
	slices.Sort(dirs)
	return slices.Compact(dirs)
}

func chunkByLength(names []string, limit int) [][]string {
	var chunks [][]string
	used := 0
	for _, name := range names {
		size := len(name) + 1
		if len(chunks) == 0 || used+size > limit {
			chunks = append(chunks, nil)
			used = 0
		}
		last := len(chunks) - 1
		chunks[last] = append(chunks[last], name)
		used += size
	}
	return chunks
}
