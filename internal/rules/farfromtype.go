package rules

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeFarFromType = "S29"
)

func farFromType() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "farfromtype",
		Doc:  "reports, once per type and file, a constructor or a method in another file than its type",
		Run: func(pass *analysis.Pass) (any, error) {
			type place struct {
				owner *types.TypeName
				file  string
			}
			reported := map[place]bool{}
			inspectSource(pass, func(n ast.Node) {
				fn, ok := n.(*ast.FuncDecl)
				if !ok {
					return
				}
				owner := ownerOf(pass, fn)
				if owner == nil || owner.Pkg() != pass.Pkg || !isInAnotherFile(pass, fn, owner) {
					return
				}
				at := place{
					owner: owner,
					file:  pass.Fset.File(fn.Pos()).Name(),
				}
				if !reported[at] {
					reported[at] = true
					pass.Report(diagnostic(fn, codeFarFromType,
						"constructor or method away from its type; move it there, or split a type that serves two roles"))
				}
			})
			return nil, nil
		},
	}
}

func ownerOf(pass *analysis.Pass, fn *ast.FuncDecl) *types.TypeName {
	declared, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return nil
	}
	signature := declared.Signature()
	if receiver := signature.Recv(); receiver != nil {
		return typeNameOf(receiver.Type())
	}
	if signature.Results().Len() == 0 {
		return nil
	}
	built := typeNameOf(signature.Results().At(0).Type())
	if built == nil || !strings.EqualFold(fn.Name.Name, "new"+built.Name()) {
		return nil
	}
	return built
}

func typeNameOf(t types.Type) *types.TypeName {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil
	}
	return named.Obj()
}

// A file built for one platform holds the methods that only that platform has.
func isInAnotherFile(pass *analysis.Pass, fn *ast.FuncDecl, owner *types.TypeName) bool {
	path := pass.Fset.File(fn.Pos()).Name()
	name := strings.TrimSuffix(path, ".go")
	if path == pass.Fset.File(owner.Pos()).Name() || withoutPlatform(name) != name {
		return false
	}
	for _, file := range pass.Files {
		if pass.Fset.File(file.Pos()).Name() == path {
			return !hasBuildConstraint(file)
		}
	}
	return false
}
