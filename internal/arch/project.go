package arch

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
)

const (
	modeFull    = parser.SkipObjectResolution
	modeImports = parser.SkipObjectResolution | parser.ImportsOnly
)

type (
	project struct {
		fsys fs.FS
		fset *token.FileSet
	}

	sourceFile struct {
		name   string
		syntax *ast.File
	}
)

func newProject(root string) *project {
	return &project{
		fsys: os.DirFS(root),
		fset: token.NewFileSet(),
	}
}

func (p *project) isDir(rel string) bool {
	info, err := fs.Stat(p.fsys, rel)
	return err == nil && info.IsDir()
}

func (p *project) isFile(rel string) bool {
	info, err := fs.Stat(p.fsys, rel)
	return err == nil && info.Mode().IsRegular()
}

func (p *project) subdirs(dir string) ([]string, error) {
	entries, err := fs.ReadDir(p.fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir, err)
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, path.Join(dir, entry.Name()))
		}
	}
	return dirs, nil
}

func (p *project) childrenOfEach(parents []string, child string) []string {
	var found []string
	for _, parent := range parents {
		dir := path.Join(parent, child)
		if p.isDir(dir) {
			found = append(found, dir)
		}
	}
	return found
}

func (p *project) filesIn(dir string) ([]string, error) {
	entries, err := fs.ReadDir(p.fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir, err)
	}
	var files []string
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			files = append(files, path.Join(dir, entry.Name()))
		}
	}
	return files, nil
}

func (p *project) walk(dir string) (files, dirs []string, err error) {
	return p.walkSkipping(dir, isVersionControl)
}

func (p *project) walkSkipping(dir string, skip func(name string) bool) (files, dirs []string, err error) {
	err = fs.WalkDir(p.fsys, dir, func(name string, entry fs.DirEntry, walkErr error) error {
		if errors.Is(walkErr, fs.ErrNotExist) {
			return nil
		}
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && skip(entry.Name()) {
			return fs.SkipDir
		}
		if entry.IsDir() {
			dirs = append(dirs, name)
			return nil
		}
		files = append(files, name)
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("walking %s: %w", dir, err)
	}
	return files, dirs, nil
}

func isVersionControl(name string) bool {
	return name == ".git"
}

func isNotSource(name string) bool {
	return isVersionControl(name) || name == "testdata" || name == "vendor"
}

func (p *project) goFiles(dirs ...string) ([]string, error) {
	var found []string
	for _, dir := range dirs {
		files, _, err := p.walkSkipping(dir, isNotSource)
		if err != nil {
			return nil, err
		}
		for _, name := range files {
			if strings.HasSuffix(name, ".go") {
				found = append(found, name)
			}
		}
	}
	return found, nil
}

func (p *project) parseAll(names []string, mode parser.Mode) ([]sourceFile, error) {
	parsed := make([]sourceFile, 0, len(names))
	for _, name := range names {
		source, err := fs.ReadFile(p.fsys, name)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", name, err)
		}
		syntax, err := parser.ParseFile(p.fset, name, source, mode)
		if err != nil {
			// A template or partial Go file must not stop the run for the rest of the project.
			continue
		}
		parsed = append(parsed, sourceFile{
			name:   name,
			syntax: syntax,
		})
	}
	return parsed, nil
}

func (p *project) position(rel string, node ast.Node) string {
	return rel + ":" + strconv.Itoa(p.fset.Position(node.Pos()).Line)
}

func importPaths(file *ast.File) []string {
	paths := make([]string, 0, len(file.Imports))
	for _, spec := range file.Imports {
		unquoted, err := strconv.Unquote(spec.Path.Value)
		if err == nil {
			paths = append(paths, unquoted)
		}
	}
	return paths
}

func (p *project) firstLine(rel string) (string, error) {
	source, err := fs.ReadFile(p.fsys, rel)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", rel, err)
	}
	line, _, _ := strings.Cut(string(source), "\n")
	return line, nil
}
