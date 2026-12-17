package gates

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	generatedHeaderLines = 5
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

// isSkippedDir mirrors what ./... skips, so every scope sees the same files.
func isSkippedDir(path string) bool {
	name := filepath.Base(path)
	if slices.Contains([]string{"vendor", "testdata"}, name) || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return true
	}
	_, err := os.Stat(filepath.Join(path, "go.mod"))
	return err == nil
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
	file, err := dir.Open(name)
	if err != nil {
		return false
	}
	defer func() {
		_ = file.Close()
	}()
	scanner := bufio.NewScanner(file)
	for range generatedHeaderLines {
		if !scanner.Scan() {
			return false
		}
		if strings.Contains(scanner.Text(), "Code generated") {
			return true
		}
	}
	return false
}

func packagesOf(files []string) []string {
	var dirs []string
	for _, name := range files {
		dirs = append(dirs, "./"+filepath.ToSlash(filepath.Dir(name)))
	}
	slices.Sort(dirs)
	return slices.Compact(dirs)
}
