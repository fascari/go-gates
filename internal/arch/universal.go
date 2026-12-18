package arch

import (
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strings"
)

const (
	handlerFileName = "handler.go"
)

var (
	handlerInterface = regexp.MustCompile(`^(service|useCase|UseCase)$`)
	doubleName       = regexp.MustCompile(`^(fake|stub|mock)[A-Za-z0-9_]*$`)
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
	files, err := p.goFiles("internal/app")
	if err != nil {
		return nil, err
	}
	var hits []string
	for _, name := range files {
		if path.Base(name) != handlerFileName {
			continue
		}
		found, err := p.typeDeclarations(name, func(spec *ast.TypeSpec) bool {
			_, isInterface := spec.Type.(*ast.InterfaceType)
			return isInterface && handlerInterface.MatchString(spec.Name.Name)
		})
		if err != nil {
			return nil, err
		}
		hits = append(hits, found...)
	}
	if len(hits) == 0 {
		return []result{pass(messageU6Ok)}, nil
	}
	return []result{fail(messageU6Fail, hits...)}, nil
}

func checkHandWrittenDoubles(p *project) ([]result, error) {
	files, err := p.goFiles("internal/app")
	if err != nil {
		return nil, err
	}
	var hits []string
	for _, name := range files {
		if !strings.HasSuffix(name, "_test.go") {
			continue
		}
		found, err := p.typeDeclarations(name, func(spec *ast.TypeSpec) bool {
			_, isStruct := spec.Type.(*ast.StructType)
			return isStruct && doubleName.MatchString(spec.Name.Name)
		})
		if err != nil {
			return nil, err
		}
		hits = append(hits, found...)
	}
	if len(hits) == 0 {
		return []result{pass(messageU7Ok)}, nil
	}
	return []result{fail(messageU7Fail, hits...)}, nil
}

func (p *project) typeDeclarations(name string, match func(*ast.TypeSpec) bool) ([]string, error) {
	file, err := p.parse(name)
	if err != nil {
		return nil, err
	}
	var found []string
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if ok && match(spec) {
			found = append(found, p.position(name, spec))
		}
		return true
	})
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
	var hits []string
	for _, name := range files {
		if !strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := p.parse(name)
		if err != nil {
			return nil, err
		}
		if usesIdentifier(file, "InDelta", "InEpsilon") {
			hits = append(hits, name)
		}
	}
	if len(hits) == 0 {
		return []result{pass(messageU8Ok)}, nil
	}
	return []result{fail(messageU8Fail, hits...)}, nil
}

func usesIdentifier(file *ast.File, names ...string) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)
		if ok && slices.Contains(names, ident.Name) {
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
		results = append(results, fail(messageU10Fail, unregistered...))
	}
	if len(hardcoded) > 0 {
		results = append(results, fail(messageU10Fail2, hardcoded...))
	}
	return results, nil
}

func (p *project) handlersWithoutRegisterRoutes() ([]string, error) {
	files, err := p.goFiles("internal/app")
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, name := range files {
		if !isOperationHandler(name) {
			continue
		}
		file, err := p.parse(name)
		if err != nil {
			return nil, err
		}
		if !declaresFunc(file, "RegisterRoutes") {
			missing = append(missing, name)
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
	var hits []string
	for _, name := range files {
		file, err := p.parse(name)
		if err != nil {
			return nil, err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && isRouteCall(call) {
				hits = append(hits, p.position(name, call))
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
	for _, name := range files {
		file, err := p.parse(name)
		if err != nil {
			return false, err
		}
		if slices.ContainsFunc(importPaths(file), pattern.MatchString) {
			return true, nil
		}
	}
	return false, nil
}
