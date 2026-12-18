package arch

import (
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/fascari/go-gates/internal/rules"
)

const (
	handlerFileName = "handler.go"
	routerReceiver  = "r"

	messageU1Ok   = "U1 internal/bootstrap present (base wiring)"
	messageU1Fail = "U1 missing internal/bootstrap (base wiring layer)"
	messageU2Ok   = "U2 composition wiring present (cmd/*/modules or fx)"
	messageU2Fail = "U2 no composition layer (expected cmd/{app}/modules or uber/fx)"
	messageU3Ok   = "U3 every internal/app/{domain} has domain/"
	messageU3Fail = "U3 domain(s) without a domain/ layer"
	messageU4Ok   = "U4 use cases are per-operation (usecase/{op}/)"
	messageU4Fail = "U4 monolithic use case file(s) directly under usecase/ (split into usecase/{op}/)"
	messageU5Ok   = "U5 handlers are per-operation (handler/{op}/)"
	messageU5Fail = "U5 monolithic handler file(s) directly under handler/ (split into handler/{op}/)"
	messageU6Ok   = "U6 handlers hold the concrete use case (no handler-local interface)"
	messageU6Fail = "U6 handler-local interface (wrong-layer mocking; use the concrete use case)"
	messageU7Ok   = "U7 no hand-written fakes/stubs in tests (mockery only)"
	messageU7Fail = "U7 hand-written test double(s); generate mocks with mockery"
	messageU8Ok   = "U8 handler tests assert whole objects (no field-by-field float asserts)"
	messageU8Fail = "U8 field-by-field float assert(s) in handler tests; assert whole object vs golden " +
		"testdata"
	messageU9Ok   = "U9 no gock/transport monkeypatching"
	messageU9Fail = "U9 gock detected; use the httptest-based upstream stub (modern, dependency-free " +
		"interception)"
	messageU10Ok         = "U10 handlers expose RegisterRoutes and modules hardcode no routes"
	messageU10NoRegister = "U10 handler(s) without func RegisterRoutes (route must live next to its handler)"
	messageU10Hardcoded  = "U10 module hardcodes route string(s); call each handler.RegisterRoutes instead"
)

var (
	handlerInterface = regexp.MustCompile(`^(service|useCase|UseCase)$`)
	gockImport       = regexp.MustCompile(`h2non/gock|gopkg\.in/gock`)
	fxImport         = regexp.MustCompile(`^go\.uber\.org/fx$`)
)

type (
	check func(p *project) ([]result, error)
)

func universalChecks() []check {
	return []check{
		checkBootstrap,
		checkComposition,
		checkDomainLayer,
		checkUseCasePerOperation,
		checkHandlerPerOperation,
		checkHandlerUseCase,
		checkHandWrittenDoubles,
		checkHandlerFloatAsserts,
		checkGock,
		checkRoutes,
	}
}

func checkBootstrap(p *project) ([]result, error) {
	if p.isDir("internal/bootstrap") {
		return []result{pass(messageU1Ok)}, nil
	}
	return []result{fail(messageU1Fail)}, nil
}

func checkComposition(p *project) ([]result, error) {
	apps, err := p.subdirs("cmd")
	if err != nil {
		return nil, err
	}
	if len(p.childrenOfEach(apps, "modules")) > 0 {
		return []result{pass(messageU2Ok)}, nil
	}
	usesFx, err := p.importsInSource(fxImport)
	if err != nil {
		return nil, err
	}
	if usesFx {
		return []result{pass(messageU2Ok)}, nil
	}
	return []result{fail(messageU2Fail)}, nil
}

func checkDomainLayer(p *project) ([]result, error) {
	domains, err := p.subdirs("internal/app")
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, domain := range domains {
		if !p.isDir(path.Join(domain, "domain")) {
			missing = append(missing, domain+"/")
		}
	}
	if len(missing) == 0 {
		return []result{pass(messageU3Ok)}, nil
	}
	return []result{fail(messageU3Fail, missing...)}, nil
}

func checkUseCasePerOperation(p *project) ([]result, error) {
	stray, err := p.goFilesDirectlyUnder("usecase")
	if err != nil {
		return nil, err
	}
	if len(stray) == 0 {
		return []result{pass(messageU4Ok)}, nil
	}
	return []result{fail(messageU4Fail, stray...)}, nil
}

func checkHandlerPerOperation(p *project) ([]result, error) {
	stray, err := p.goFilesDirectlyUnder("handler")
	if err != nil {
		return nil, err
	}
	if len(stray) == 0 {
		return []result{pass(messageU5Ok)}, nil
	}
	return []result{fail(messageU5Fail, stray...)}, nil
}

func (p *project) goFilesDirectlyUnder(layer string) ([]string, error) {
	domains, err := p.subdirs("internal/app")
	if err != nil {
		return nil, err
	}
	var stray []string
	for _, dir := range p.childrenOfEach(domains, layer) {
		files, err := p.filesIn(dir)
		if err != nil {
			return nil, err
		}
		for _, name := range files {
			if strings.HasSuffix(name, ".go") {
				stray = append(stray, name)
			}
		}
	}
	return stray, nil
}

func checkHandlerUseCase(p *project) ([]result, error) {
	isHandler := func(name string) bool {
		return path.Base(name) == handlerFileName
	}
	hits, err := p.appTypes(isHandler, func(spec *ast.TypeSpec) bool {
		_, isInterface := spec.Type.(*ast.InterfaceType)
		return isInterface && handlerInterface.MatchString(spec.Name.Name)
	})
	if err != nil {
		return nil, err
	}
	if len(hits) == 0 {
		return []result{pass(messageU6Ok)}, nil
	}
	return []result{fail(messageU6Fail, hits...)}, nil
}

func checkHandWrittenDoubles(p *project) ([]result, error) {
	isTest := func(name string) bool {
		return strings.HasSuffix(name, "_test.go")
	}
	hits, err := p.appTypes(isTest, func(spec *ast.TypeSpec) bool {
		_, isStruct := spec.Type.(*ast.StructType)
		return isStruct && rules.IsDoubleName(spec.Name.Name)
	})
	if err != nil {
		return nil, err
	}
	if len(hits) == 0 {
		return []result{pass(messageU7Ok)}, nil
	}
	return []result{fail(messageU7Fail, hits...)}, nil
}

func (p *project) appTypes(keep func(name string) bool, match func(*ast.TypeSpec) bool) ([]string, error) {
	files, err := p.goFiles("internal/app")
	if err != nil {
		return nil, err
	}
	return p.typeDeclarations(slices.DeleteFunc(files, func(name string) bool {
		return !keep(name)
	}), match)
}

func (p *project) typeDeclarations(names []string, match func(*ast.TypeSpec) bool) ([]string, error) {
	sources, err := p.parseAll(names, modeFull)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, source := range sources {
		ast.Inspect(source.syntax, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if ok && match(spec) {
				found = append(found, p.position(source.name, spec))
			}
			return true
		})
	}
	return found, nil
}

func checkHandlerFloatAsserts(p *project) ([]result, error) {
	domains, err := p.subdirs("internal/app")
	if err != nil {
		return nil, err
	}
	files, err := p.goFiles(p.childrenOfEach(domains, "handler")...)
	if err != nil {
		return nil, err
	}
	tests := slices.DeleteFunc(files, func(name string) bool {
		return !strings.HasSuffix(name, "_test.go")
	})
	sources, err := p.parseAll(tests, modeFull)
	if err != nil {
		return nil, err
	}
	var hits []string
	for _, source := range sources {
		if usesIdentifierWithPrefix(source.syntax, "InDelta", "InEpsilon") {
			hits = append(hits, source.name)
		}
	}
	if len(hits) == 0 {
		return []result{pass(messageU8Ok)}, nil
	}
	return []result{fail(messageU8Fail, hits...)}, nil
}

func usesIdentifierWithPrefix(file *ast.File, prefixes ...string) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)
		if ok && slices.ContainsFunc(prefixes, func(prefix string) bool {
			return strings.HasPrefix(ident.Name, prefix)
		}) {
			found = true
		}
		return !found
	})
	return found
}

func checkGock(p *project) ([]result, error) {
	usesGock, err := p.importsInSource(gockImport)
	if err != nil {
		return nil, err
	}
	if usesGock {
		return []result{fail(messageU9Fail)}, nil
	}
	return []result{pass(messageU9Ok)}, nil
}

func checkRoutes(p *project) ([]result, error) {
	unregistered, err := p.handlersWithoutRegisterRoutes()
	if err != nil {
		return nil, err
	}
	hardcoded, err := p.hardcodedRoutes()
	if err != nil {
		return nil, err
	}
	if len(unregistered) == 0 && len(hardcoded) == 0 {
		return []result{pass(messageU10Ok)}, nil
	}
	var results []result
	if len(unregistered) > 0 {
		results = append(results, fail(messageU10NoRegister, unregistered...))
	}
	if len(hardcoded) > 0 {
		results = append(results, fail(messageU10Hardcoded, hardcoded...))
	}
	return results, nil
}

func (p *project) handlersWithoutRegisterRoutes() ([]string, error) {
	files, err := p.goFiles("internal/app")
	if err != nil {
		return nil, err
	}
	handlers := slices.DeleteFunc(files, func(name string) bool {
		return !isOperationHandler(name)
	})
	sources, err := p.parseAll(handlers, modeFull)
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, source := range sources {
		if !declaresFunc(source.syntax, "RegisterRoutes") {
			missing = append(missing, source.name)
		}
	}
	return missing, nil
}

func isOperationHandler(name string) bool {
	parts := strings.Split(name, "/")
	return len(parts) > 5 && parts[3] == "handler" && parts[len(parts)-1] == handlerFileName
}

func declaresFunc(file *ast.File, name string) bool {
	return slices.ContainsFunc(file.Decls, func(decl ast.Decl) bool {
		fn, ok := decl.(*ast.FuncDecl)
		return ok && fn.Recv == nil && fn.Name.Name == name
	})
}

func (p *project) hardcodedRoutes() ([]string, error) {
	apps, err := p.subdirs("cmd")
	if err != nil {
		return nil, err
	}
	files, err := p.goFiles(p.childrenOfEach(apps, "modules")...)
	if err != nil {
		return nil, err
	}
	sources, err := p.parseAll(files, modeFull)
	if err != nil {
		return nil, err
	}
	var hits []string
	for _, source := range sources {
		ast.Inspect(source.syntax, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && isRouteCall(call) {
				hits = append(hits, p.position(source.name, call))
			}
			return true
		})
	}
	return hits, nil
}

func isRouteCall(call *ast.CallExpr) bool {
	routeMethods := []string{"Get", "Post", "Put", "Patch", "Delete", "Head", "Options"}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !slices.Contains(routeMethods, selector.Sel.Name) || len(call.Args) == 0 {
		return false
	}
	receiver, ok := selector.X.(*ast.Ident)
	if !ok || receiver.Name != routerReceiver {
		return false
	}
	route, ok := call.Args[0].(*ast.BasicLit)
	return ok && route.Kind == token.STRING
}

func (p *project) importsInSource(pattern *regexp.Regexp) (bool, error) {
	return p.importsAny(pattern, "internal", "cmd", "pkg")
}

func (p *project) importsAny(pattern *regexp.Regexp, dirs ...string) (bool, error) {
	files, err := p.goFiles(dirs...)
	if err != nil {
		return false, err
	}
	sources, err := p.parseAll(files, modeImports)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(sources, func(source sourceFile) bool {
		return slices.ContainsFunc(importPaths(source.syntax), pattern.MatchString)
	}), nil
}
