package rules

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// An interface from another package fixes the name and the parameters of the methods that satisfy it.
func isRequiredMethod(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	method, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok || fn.Recv == nil {
		return false
	}
	receiver := method.Signature().Recv().Type()
	for _, imported := range pass.Pkg.Imports() {
		if hasInterfaceRequiring(imported, receiver, method.Name()) {
			return true
		}
	}
	return false
}

func hasInterfaceRequiring(pkg *types.Package, receiver types.Type, method string) bool {
	names := pkg.Scope().Names()
	for _, name := range names {
		declared, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok || !declared.Exported() {
			continue
		}
		contract, ok := declared.Type().Underlying().(*types.Interface)
		if ok && requires(contract, method) && types.Implements(receiver, contract) {
			return true
		}
	}
	return false
}

func requires(contract *types.Interface, method string) bool {
	for i := range contract.NumMethods() {
		if contract.Method(i).Name() == method {
			return true
		}
	}
	return false
}
