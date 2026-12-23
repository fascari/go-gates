package rules

import (
	"go/ast"
	"go/constant"
	"net"
	"net/url"
	"slices"

	"golang.org/x/tools/go/analysis"
)

const (
	codeExternalCall    = "S28"
	externalCallMessage = "untagged test reaches a database or the network; put it behind //go:build integration"
)

func externalCallInTest() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "externalcallintest",
		Doc:  "reports a database or a remote address opened by a test with no build constraint",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				if !isTestFile(pass, file) || hasBuildConstraint(file) {
					continue
				}
				ast.Inspect(file, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if ok && (opensDatabase(pass, call) || callsRemote(pass, call)) {
						pass.Report(diagnostic(call, codeExternalCall, externalCallMessage))
					}
					return true
				})
			}
			return nil, nil
		},
	}
}

func opensDatabase(pass *analysis.Pass, call *ast.CallExpr) bool {
	return slices.Contains([]string{
		"database/sql.Open",
		"gorm.io/gorm.Open",
		"github.com/jmoiron/sqlx.Open",
		"github.com/jmoiron/sqlx.Connect",
		"github.com/jackc/pgx/v5.Connect",
		"github.com/jackc/pgx/v5/pgxpool.New",
	}, calledName(pass, call))
}

func callsRemote(pass *analysis.Pass, call *ast.CallExpr) bool {
	address := map[string]int{
		"net.Dial":                    1,
		"net.DialTimeout":             1,
		"(*net.Dialer).Dial":          1,
		"(*net.Dialer).DialContext":   2,
		"net/http.Get":                0,
		"net/http.Head":               0,
		"net/http.Post":               0,
		"net/http.PostForm":           0,
		"(*net/http.Client).Get":      0,
		"(*net/http.Client).Head":     0,
		"(*net/http.Client).Post":     0,
		"(*net/http.Client).PostForm": 0,
	}
	index, ok := address[calledName(pass, call)]
	if !ok || index >= len(call.Args) {
		return false
	}
	value := pass.TypesInfo.Types[call.Args[index]].Value
	return value != nil && value.Kind() == constant.String && isRemote(constant.StringVal(value))
}

func isRemote(address string) bool {
	host := address
	if parsed, err := url.Parse(address); err == nil && parsed.Host != "" {
		host = parsed.Hostname()
	}
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	ip := net.ParseIP(host)
	return host != "" && host != "localhost" && (ip == nil || !ip.IsLoopback())
}
