package rules

import (
	"fmt"
	"go/ast"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeDomainImport = "S20"

	domainImportName = "domainimport"
	domainsFlag      = "domains"
	domainsUsage     = "comma separated module directories that hold a domain each"
)

var (
	layoutDomain = regexp.MustCompile(`/internal/app/[^/]+/`)
)

func domainImport() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: domainImportName,
		Doc:  "reports a domain package that imports another domain",
	}
	domains := analyzer.Flags.String(domainsFlag, "", domainsUsage)
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		listed := splitDomains(*domains)
		from := domainOf(strings.TrimSuffix(pass.Pkg.Path(), "_test"), listed)
		if from == "" {
			return nil, nil
		}
		for _, file := range pass.Files {
			reportDomainImports(pass, file.Imports, func(path string) bool {
				to := domainOf(path, listed)
				return to != "" && to != from
			})
		}
		return nil, nil
	}
	return analyzer
}

func DomainsArguments(domains []string) []string {
	listed := strings.Join(domains, ",")
	return []string{
		fmt.Sprintf("-%s.%s=%s", domainImportName, domainsFlag, listed),
		fmt.Sprintf("-%s.%s=%s", bareSentinelName, domainsFlag, listed),
	}
}

func splitDomains(listed string) []string {
	return strings.FieldsFunc(listed, func(r rune) bool {
		return r == ','
	})
}

func reportDomainImports(pass *analysis.Pass, imports []*ast.ImportSpec, isForeign func(path string) bool) {
	for _, spec := range imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err == nil && isForeign(path) {
			found := diagnostic(spec, codeDomainImport,
				"a domain imports another domain; declare an interface here and connect them in the composition root")
			pass.Report(related(found, spec, spec.Path.Value))
		}
	}
}

func domainOf(path string, listed []string) string {
	whole := "/" + path + "/"
	for _, domain := range listed {
		if strings.Contains(whole, "/"+strings.Trim(domain, "/")+"/") {
			return domain
		}
	}
	return layoutDomain.FindString(whole)
}
