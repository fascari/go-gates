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

type (
	project struct {
		fsys   fs.FS
		fset   *token.FileSet
		parsed map[string]*ast.File
	}
)

func newProject(root string) *project {
	return &project{
		fsys:   os.DirFS(root),
		fset:   token.NewFileSet(),
		parsed: map[string]*ast.File{},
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
	err = fs.WalkDir(p.fsys, dir, func(name string, entry fs.DirEntry, walkErr error) error {
		if errors.Is(walkErr, fs.ErrNotExist) {
			return nil
		}
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && entry.Name() == ".git" {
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

func (p *project) goFiles(dirs ...string) ([]string, error) {
	var found []string
	for _, dir := range dirs {
		files, _, err := p.walk(dir)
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

func (p *project) parse(rel string) (*ast.File, error) {
	if file, ok := p.parsed[rel]; ok {
		return file, nil
	}
	source, err := fs.ReadFile(p.fsys, rel)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", rel, err)
	}
	file, err := parser.ParseFile(p.fset, rel, source, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", rel, err)
	}
	p.parsed[rel] = file
	return file, nil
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
