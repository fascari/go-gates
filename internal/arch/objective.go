package arch

import (
	"go/ast"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

const (
	messageW1Ok           = "W1 mockery config present"
	messageW1Warn         = "W1 no .mockery.yaml (test doubles should be generated, not hand-written)"
	messageW2NoChi        = "W2 no chi router detected in internal (confirm router choice is intentional)"
	messageW2Ok           = "W2 chi router + middleware chain wired"
	messageW2NoMiddleware = "W2 chi present but no middleware chain (r.Use(...)) in bootstrap"
	messageW3Ok           = "W3 structured logger present"
	messageW3Warn         = "W3 no structured logger detected (slog/zap/zerolog/pkg logger)"
	messageW4Misplaced    = "W4 e2e package misplaced; move it under internal/app/{domain}/test/e2e/{operation}"
	messageW4NoSuite      = "W4 external HTTP client but no per-operation e2e suite (expected " +
		"internal/app/*/test/e2e/{operation} + internal/testing/integration harness)"
	messageW4Untagged = "W4 e2e test file(s) missing //go:build integration"
	messageW4Ok       = "W4 external HTTP client + per-operation e2e suite (correct location, tagged) present"
	messageW5Ok       = "W5 database + YAML fixtures + integration tests present"
	messageW5Warn     = "W5 database detected but missing fixtures dir and/or //go:build integration repository " +
		"tests"
	messageW6Ok   = "W6 testdata/ has no Go factory packages"
	messageW6Warn = "W6 Go file(s) under testdata/; factories belong in a *fixtures_test.go file or a " +
		"<pkg>test sibling"
	messageW7NoSpec = "W7 HTTP handlers but no OpenAPI spec under docs/ (document the API as OpenAPI, not a " +
		"README table)"
	messageW7Ok          = "W7 OpenAPI spec present under docs/"
	messageW7ReadmeTable = "W7 README has an HTTP endpoint table (move the API contract to the docs/ OpenAPI spec)"
	messageW9Warn        = "W9 per-operation error-mapping file found under handler/{op}/: centralize one Mapping " +
		"per domain and render via pkg/httperror"
	messageW9Ok = "W9 no per-operation error mapping (centralized per domain)"
)

var (
	chiImport      = regexp.MustCompile(`go-chi/chi`)
	loggerImport   = regexp.MustCompile(`pkg/logger|/internal/.*logger|log/slog|uber-go/zap|go\.uber\.org/zap|rs/zerolog`)
	databaseImport = regexp.MustCompile(`gorm\.io/gorm|^database/sql(/|$)|jackc/pgx|jmoiron/sqlx`)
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
	sources, err := p.parseAll(files, modeImports)
	if err != nil {
		return nil, err
	}
	mentionsUseCase := func(value string) bool {
		return strings.Contains(value, "usecase")
	}
	hasUseCases := slices.ContainsFunc(sources, func(source sourceFile) bool {
		return mentionsUseCase(source.syntax.Name.Name) || slices.ContainsFunc(importPaths(source.syntax), mentionsUseCase)
	})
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
		return []result{warn(messageW2NoChi)}, nil
	}
	files, err := p.goFiles("internal/bootstrap")
	if err != nil {
		return nil, err
	}
	sources, err := p.parseAll(files, modeFull)
	if err != nil {
		return nil, err
	}
	hasMiddleware := slices.ContainsFunc(sources, func(source sourceFile) bool {
		return callsMethod(source.syntax, "Use")
	})
	if hasMiddleware {
		return []result{pass(messageW2Ok)}, nil
	}
	return []result{warn(messageW2NoMiddleware)}, nil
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
		return []result{warn(messageW4Misplaced, misplaced...)}, nil
	}
	if !hasSuite || !hasHarness {
		return []result{warn(messageW4NoSuite)}, nil
	}
	if len(untagged) > 0 {
		return []result{warn(messageW4Untagged, untagged...)}, nil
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
	sources, err := p.parseAll(files, modeFull)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(sources, func(source sourceFile) bool {
		return usesHTTPClientSelector(source.syntax)
	}), nil
}

func usesHTTPClientSelector(file *ast.File) bool {
	local := httpName(file)
	if local == "" {
		return false
	}
	clientUses := []string{"Client", "Get", "Post", "NewRequest"}
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		if !ok {
			return !found
		}
		pkg, ok := selector.X.(*ast.Ident)
		isClientUse := ok && pkg.Name == local && slices.ContainsFunc(clientUses, func(prefix string) bool {
			return strings.HasPrefix(selector.Sel.Name, prefix)
		})
		if isClientUse {
			found = true
		}
		return !found
	})
	return found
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
	files, _, err := p.walk("internal")
	if err != nil {
		return nil, err
	}
	var factories []string
	for _, name := range files {
		if strings.HasSuffix(name, ".go") && strings.Contains(name, "/testdata/") {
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
	results := []result{warn(messageW7NoSpec)}
	if hasSpec {
		results = []result{pass(messageW7Ok)}
	}
	readme, err := fs.ReadFile(p.fsys, "README.md")
	if err == nil && endpointTable.Match(readme) {
		results = append(results, warn(messageW7ReadmeTable))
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
		return []result{warn(messageW9Warn, perOperation...)}, nil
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
