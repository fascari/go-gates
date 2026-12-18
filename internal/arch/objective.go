package arch

import (
	"go/ast"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	chiImport      = regexp.MustCompile(`go-chi/chi`)
	loggerImport   = regexp.MustCompile(`pkg/logger|/internal/.*logger|log/slog|uber-go/zap|go\.uber\.org/zap|rs/zerolog`)
	databaseImport = regexp.MustCompile(`gorm\.io/gorm|^database/sql$|jackc/pgx|jmoiron/sqlx`)
	endpointTable  = regexp.MustCompile(`(?m)^\|\s*(GET|POST|PUT|PATCH|DELETE)\s*\|`)
	openAPIFile    = regexp.MustCompile(`(?i)^(openapi\..*|.*\.openapi\..*)$`)
)

func objectiveChecks() []check {
	return []check{
		checkMockeryConfig,
		checkRouter,
		checkLogger,
		checkExternalHTTP,
		checkDatabase,
		checkTestdata,
		checkAPIContract,
		checkErrorMapping,
	}
}

func checkMockeryConfig(p *project) ([]result, error) {
	files, err := p.goFiles("internal/app")
	if err != nil {
		return nil, err
	}
	hasUseCases := false
	for _, name := range files {
		file, err := p.parse(name)
		if err != nil {
			return nil, err
		}
		mentionsUseCase := func(value string) bool {
			return strings.Contains(value, "usecase")
		}
		if mentionsUseCase(file.Name.Name) || slices.ContainsFunc(importPaths(file), mentionsUseCase) {
			hasUseCases = true
			break
		}
	}
	if !hasUseCases {
		return nil, nil
	}
	if p.isFile(".mockery.yaml") || p.isFile(".mockery.yml") {
		return []result{pass(messageW1Ok)}, nil
	}
	return []result{warn(messageW1Warn)}, nil
}

func checkRouter(p *project) ([]result, error) {
	if !p.isDir("internal/bootstrap") {
		return nil, nil
	}
	hasChi, err := p.importsAny(chiImport, "internal")
	if err != nil {
		return nil, err
	}
	if !hasChi {
		return []result{warn(messageW2Warn)}, nil
	}
	files, err := p.goFiles("internal/bootstrap")
	if err != nil {
		return nil, err
	}
	for _, name := range files {
		file, err := p.parse(name)
		if err != nil {
			return nil, err
		}
		if callsMethod(file, "Use") {
			return []result{pass(messageW2Ok)}, nil
		}
	}
	return []result{warn(messageW2Warn2)}, nil
}

func callsMethod(file *ast.File, name string) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if ok && selector.Sel.Name == name {
			found = true
		}
		return !found
	})
	return found
}

func checkLogger(p *project) ([]result, error) {
	hasLogger, err := p.importsInSource(loggerImport)
	if err != nil {
		return nil, err
	}
	if hasLogger {
		return []result{pass(messageW3Ok)}, nil
	}
	return []result{warn(messageW3Warn)}, nil
}

func checkExternalHTTP(p *project) ([]result, error) {
	usesClient, err := p.usesHTTPClient()
	if err != nil || !usesClient {
		return nil, err
	}
	_, internalDirs, err := p.walk("internal")
	if err != nil {
		return nil, err
	}
	_, cmdDirs, err := p.walk("cmd")
	if err != nil {
		return nil, err
	}
	var misplaced []string
	for _, dir := range slices.Concat(internalDirs, cmdDirs) {
		if path.Base(dir) == "e2e" && !strings.HasSuffix(dir, "/test/e2e") {
			misplaced = append(misplaced, dir)
		}
	}
	files, dirs, err := p.walk("internal/app")
	if err != nil {
		return nil, err
	}
	hasSuite := slices.ContainsFunc(dirs, isInsideE2E)
	_, harnessDirs, err := p.walk("internal/testing")
	if err != nil {
		return nil, err
	}
	hasHarness := slices.ContainsFunc(harnessDirs, func(dir string) bool {
		return strings.Contains(dir, "integration")
	})
	untagged, err := p.untaggedE2ETests(files)
	if err != nil {
		return nil, err
	}
	if len(misplaced) > 0 {
		return []result{warn(messageW4Warn, misplaced...)}, nil
	}
	if !hasSuite || !hasHarness {
		return []result{warn(messageW4Warn2)}, nil
	}
	if len(untagged) > 0 {
		return []result{warn(messageW4Warn3, untagged...)}, nil
	}
	return []result{pass(messageW4Ok)}, nil
}

func isInsideE2E(dir string) bool {
	return strings.Contains(dir, "/test/e2e/")
}

func (p *project) untaggedE2ETests(files []string) ([]string, error) {
	var untagged []string
	for _, name := range files {
		if !isInsideE2E(name) || !strings.HasSuffix(name, "_test.go") {
			continue
		}
		line, err := p.firstLine(name)
		if err != nil {
			return nil, err
		}
		if !strings.Contains(line, "go:build integration") {
			untagged = append(untagged, name)
		}
	}
	return untagged, nil
}

func (p *project) usesHTTPClient() (bool, error) {
	files, err := p.goFiles("internal")
	if err != nil {
		return false, err
	}
	clientUses := []string{"Client", "Get", "Post", "NewRequest"}
	for _, name := range files {
		file, err := p.parse(name)
		if err != nil {
			return false, err
		}
		local := httpName(file)
		found := false
		ast.Inspect(file, func(n ast.Node) bool {
			selector, ok := n.(*ast.SelectorExpr)
			if !ok || local == "" {
				return !found
			}
			pkg, ok := selector.X.(*ast.Ident)
			if ok && pkg.Name == local && slices.Contains(clientUses, selector.Sel.Name) {
				found = true
			}
			return !found
		})
		if found {
			return true, nil
		}
	}
	return false, nil
}

func httpName(file *ast.File) string {
	for _, spec := range file.Imports {
		if spec.Path.Value != `"net/http"` {
			continue
		}
		if spec.Name == nil {
			return "http"
		}
		if spec.Name.Name != "_" && spec.Name.Name != "." {
			return spec.Name.Name
		}
	}
	return ""
}

func checkDatabase(p *project) ([]result, error) {
	usesDatabase, err := p.importsInSource(databaseImport)
	if err != nil || !usesDatabase {
		return nil, err
	}
	files, dirs, err := p.walk(".")
	if err != nil {
		return nil, err
	}
	hasFixtures := slices.ContainsFunc(dirs, func(dir string) bool {
		return path.Base(dir) == "fixtures"
	})
	hasIntegrationTests := false
	for _, name := range files {
		if !strings.HasSuffix(name, "_test.go") {
			continue
		}
		source, err := fs.ReadFile(p.fsys, name)
		if err != nil {
			return nil, err
		}
		if strings.Contains(string(source), "//go:build integration") {
			hasIntegrationTests = true
			break
		}
	}
	if hasFixtures && hasIntegrationTests {
		return []result{pass(messageW5Ok)}, nil
	}
	return []result{warn(messageW5Warn)}, nil
}

func checkTestdata(p *project) ([]result, error) {
	files, err := p.goFiles("internal")
	if err != nil {
		return nil, err
	}
	var factories []string
	for _, name := range files {
		if strings.Contains(name, "/testdata/") {
			factories = append(factories, name)
		}
	}
	if len(factories) == 0 {
		return []result{pass(messageW6Ok)}, nil
	}
	return []result{warn(messageW6Warn, factories...)}, nil
}

func (p *project) handlerFiles() ([]string, error) {
	files, _, err := p.walk("internal/app")
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(files, func(name string) bool {
		return path.Base(name) != handlerFileName
	}), nil
}

func checkAPIContract(p *project) ([]result, error) {
	handlers, err := p.handlerFiles()
	if err != nil || len(handlers) == 0 {
		return nil, err
	}
	docs, _, err := p.walk("docs")
	if err != nil {
		return nil, err
	}
	hasSpec := slices.ContainsFunc(docs, func(name string) bool {
		return openAPIFile.MatchString(path.Base(name))
	})
	results := []result{warn(messageW7Warn)}
	if hasSpec {
		results = []result{pass(messageW7Ok)}
	}
	readme, err := fs.ReadFile(p.fsys, "README.md")
	if err == nil && endpointTable.Match(readme) {
		results = append(results, warn(messageW7Warn2))
	}
	return results, nil
}

func checkErrorMapping(p *project) ([]result, error) {
	files, _, err := p.walk("internal/app")
	if err != nil {
		return nil, err
	}
	var perOperation []string
	for _, name := range files {
		base := path.Base(name)
		if (base == "errormapping.go" || base == "error_mapping.go") && isUnderOperation(name) {
			perOperation = append(perOperation, name)
		}
	}
	if len(perOperation) > 0 {
		return []result{warn(messageW9Warn)}, nil
	}
	handlers, err := p.handlerFiles()
	if err != nil || len(handlers) == 0 {
		return nil, err
	}
	return []result{pass(messageW9Ok)}, nil
}

func isUnderOperation(name string) bool {
	parts := strings.Split(name, "/")
	for i, part := range parts {
		if part == "handler" && len(parts)-i > 2 {
			return true
		}
	}
	return false
}
