package arch

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	bootstrapFile = "internal/bootstrap/bootstrap.go"
	modulesFile   = "cmd/app/modules/loans.go"
	clientFile    = "internal/loansclient/client.go"
	e2eTestFile   = "internal/app/loans/test/e2e/renew/renew_test.go"
	packageRenew  = "package renew\n"
	httpClient    = "package loansclient\n\nimport \"net/http\"\n\nvar _ = http.Client{}\n"
	handlerFile   = "internal/app/loans/handler/renew/handler.go"
	routesStub    = "package renew\n\nfunc RegisterRoutes() {}\n"
	warnW4NoSuite = "WARN   W4 external HTTP client but no per-operation e2e suite"
)

func conformingService() map[string]string {
	return map[string]string{
		bootstrapFile: `package bootstrap

import (
	"log/slog"

	"github.com/go-chi/chi/v5"
)

func Router() {
	r := chi.NewRouter()
	r.Use(nil)
	_ = slog.Default()
}
`,
		modulesFile:                                 "package modules\n",
		"internal/app/loans/domain/loan.go":         "package domain\n",
		"internal/app/loans/errormapping.go":        "package loans\n",
		"internal/app/loans/usecase/renew/renew.go": packageRenew,
		handlerFile: `package renew

import _ "example.com/app/internal/app/loans/usecase/renew"

func RegisterRoutes() {}
`,
		".mockery.yaml":     "all: true\n",
		"docs/openapi.yaml": "openapi: 3.0.0\n",
		"README.md":         "# app\n",
	}
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	return root
}

func TestRun_ShouldPassAServiceThatFollowsTheLayout(t *testing.T) {
	root := writeTree(t, conformingService())
	var out, errOut bytes.Buffer

	code := Run(t.Context(), []string{root}, Env{
		Stdout: &out,
		Stderr: &errOut,
	})

	require.Equal(t, 0, code, out.String()+errOut.String())
	require.Contains(t, out.String(), "PASS   U1 internal/bootstrap present (base wiring)\n")
	require.Contains(t, out.String(), "PASS   U10 handlers expose RegisterRoutes and modules hardcode no routes\n")
	require.Contains(t, out.String(), "PASS   W7 OpenAPI spec present under docs/\n")
	require.Contains(t, out.String(), "== Summary: 0 error(s), 0 warning(s) ==\n")
}

func TestRun_ShouldSayNothingIsToCheckOutsideTheLayout(t *testing.T) {
	root := writeTree(t, map[string]string{
		"main.go": "package main\n",
	})
	var out, errOut bytes.Buffer

	code := Run(t.Context(), []string{root}, Env{
		Stdout: &out,
		Stderr: &errOut,
	})

	require.Equal(t, 0, code)
	require.Equal(t, "no internal/app: not a domain service layout; nothing to check\n", out.String())
}

func TestRun_ShouldExitFailedWhenAnInvariantBreaks(t *testing.T) {
	tests := []struct {
		name   string
		remove []string
		add    map[string]string
		want   []string
	}{
		{
			name:   "should error when internal/bootstrap is missing",
			remove: []string{bootstrapFile},
			want:   []string{"ERROR  U1 missing internal/bootstrap (base wiring layer)\n"},
		},
		{
			name:   "should error when no composition layer exists",
			remove: []string{modulesFile},
			want:   []string{"ERROR  U2 no composition layer (expected cmd/{app}/modules or uber/fx)\n"},
		},
		{
			name:   "should error when a domain has no domain layer",
			remove: []string{"internal/app/loans/domain/loan.go"},
			want: []string{
				"ERROR  U3 domain(s) without a domain/ layer\n",
				"         internal/app/loans/\n",
			},
		},
		{
			name: "should error when a use case file sits directly under usecase",
			add: map[string]string{
				"internal/app/loans/usecase/service.go": "package usecase\n",
			},
			want: []string{
				"ERROR  U4 monolithic use case file(s) directly under usecase/ (split into usecase/{op}/)\n",
				"         internal/app/loans/usecase/service.go\n",
			},
		},
		{
			name: "should error when a handler file sits directly under handler",
			add: map[string]string{
				"internal/app/loans/handler/handler.go": "package handler\n\nfunc RegisterRoutes() {}\n",
			},
			want: []string{
				"ERROR  U5 monolithic handler file(s) directly under handler/ (split into handler/{op}/)\n",
				"         internal/app/loans/handler/handler.go\n",
			},
		},
		{
			name: "should error when a handler declares its own use case interface",
			add: map[string]string{
				handlerFile: routesStub + "\ntype service interface {\n\tRenew()\n}\n",
			},
			want: []string{
				"ERROR  U6 handler-local interface (wrong-layer mocking; use the concrete use case)\n",
				"         internal/app/loans/handler/renew/handler.go:5\n",
			},
		},
		{
			name: "should error when a test hand-writes a double",
			add: map[string]string{
				"internal/app/loans/usecase/renew/renew_test.go": "package renew\n\ntype fakeRepo struct{}\n",
			},
			want: []string{
				"ERROR  U7 hand-written test double(s); generate mocks with mockery\n",
				"         internal/app/loans/usecase/renew/renew_test.go:3\n",
			},
		},
		{
			name: "should error when a handler test asserts a float field by field",
			add: map[string]string{
				"internal/app/loans/handler/renew/handler_test.go": `package renew

import "github.com/stretchr/testify/require"

func f() {
	require.InDelta(nil, 1, 1, 1)
}
`,
			},
			want: []string{
				"ERROR  U8 field-by-field float assert(s) in handler tests; assert whole object vs golden testdata\n",
				"         internal/app/loans/handler/renew/handler_test.go\n",
			},
		},
		{
			name: "should error when a handler test asserts floats with an InDelta variant",
			add: map[string]string{
				"internal/app/loans/handler/renew/handler_test.go": `package renew

import "github.com/stretchr/testify/require"

func f() {
	require.InDeltaSlice(nil, nil, nil, 1)
}
`,
			},
			want: []string{
				"ERROR  U8 field-by-field float assert(s) in handler tests; assert whole object vs golden testdata\n",
				"         internal/app/loans/handler/renew/handler_test.go\n",
			},
		},
		{
			name: "should error when the code imports gock",
			add: map[string]string{
				"pkg/client/client.go": "package client\n\nimport _ \"github.com/h2non/gock\"\n",
			},
			want: []string{
				"ERROR  U9 gock detected; use the httptest-based upstream stub " +
					"(modern, dependency-free interception)\n",
			},
		},
		{
			name: "should error when a handler does not register its routes",
			add: map[string]string{
				handlerFile: packageRenew,
			},
			want: []string{
				"ERROR  U10 handler(s) without func RegisterRoutes (route must live next to its handler)\n",
				"         internal/app/loans/handler/renew/handler.go\n",
			},
		},
		{
			name: "should error when a module hardcodes a route",
			add: map[string]string{
				modulesFile: "package modules\n\nfunc wire(r router) {\n\tr.Get(\"/loans\", nil)\n}\n",
			},
			want: []string{
				"ERROR  U10 module hardcodes route string(s); call each handler.RegisterRoutes instead\n",
				"         cmd/app/modules/loans.go:4\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, code := runService(t, tt.remove, tt.add)

			require.Equal(t, 1, code, out)
			for _, line := range tt.want {
				require.Contains(t, out, line)
			}
		})
	}
}

func TestRun_ShouldWarnWithoutFailingWhenAConcernIsOff(t *testing.T) {
	tests := []struct {
		name   string
		remove []string
		add    map[string]string
		want   []string
	}{
		{
			name:   "should warn when a service with use cases has no mockery config",
			remove: []string{".mockery.yaml"},
			want: []string{
				"WARN   W1 no .mockery.yaml (test doubles should be generated, not hand-written)\n",
			},
		},
		{
			name: "should warn when the router has no chi",
			add: map[string]string{
				bootstrapFile: "package bootstrap\n\nimport \"log/slog\"\n\nvar _ = slog.Default\n",
			},
			want: []string{"WARN   W2 no chi router detected in internal (confirm router choice is intentional)\n"},
		},
		{
			name: "should warn when no structured logger is imported",
			add: map[string]string{
				bootstrapFile: `package bootstrap

import "github.com/go-chi/chi/v5"

func Router() {
	r := chi.NewRouter()
	r.Use(nil)
}
`,
			},
			want: []string{"WARN   W3 no structured logger detected (slog/zap/zerolog/pkg logger)\n"},
		},
		{
			name: "should warn when an external HTTP client has no e2e suite",
			add: map[string]string{
				clientFile: httpClient,
			},
			want: []string{warnW4NoSuite},
		},
		{
			name: "should warn when an external request is built with a context",
			add: map[string]string{
				clientFile: "package loansclient\n\nimport \"net/http\"\n\nvar _ = http.NewRequestWithContext\n",
			},
			want: []string{warnW4NoSuite},
		},
		{
			name: "should warn when a form is posted with the default client",
			add: map[string]string{
				clientFile: "package loansclient\n\nimport \"net/http\"\n\nvar _ = http.PostForm\n",
			},
			want: []string{warnW4NoSuite},
		},
		{
			name: "should warn when an e2e package is misplaced",
			add: map[string]string{
				clientFile:                        httpClient,
				"internal/loansclient/e2e/e2e.go": "package e2e\n",
			},
			want: []string{
				"WARN   W4 e2e package misplaced; move it under internal/app/{domain}/test/e2e/{operation}\n",
				"         internal/loansclient/e2e\n",
			},
		},
		{
			name: "should warn when an e2e test file lacks the integration tag",
			add: map[string]string{
				clientFile: httpClient,
				"internal/testing/integration/harness.go": "package integration\n",
				e2eTestFile: packageRenew,
			},
			want: []string{
				"WARN   W4 e2e test file(s) missing //go:build integration\n",
				"         internal/app/loans/test/e2e/renew/renew_test.go\n",
			},
		},
		{
			name: "should warn when the e2e suite has no integration harness",
			add: map[string]string{
				clientFile:  httpClient,
				e2eTestFile: "//go:build integration\n\npackage renew\n",
			},
			want: []string{warnW4NoSuite},
		},
		{
			name: "should warn when a database has no fixtures or integration tests",
			add: map[string]string{
				"internal/app/loans/repository/repository.go": "package repository\n\nimport _ \"database/sql\"\n",
			},
			want: []string{
				"WARN   W5 database detected but missing fixtures dir and/or " +
					"//go:build integration repository tests\n",
			},
		},
		{
			name: "should warn when a database subpackage has no fixtures or integration tests",
			add: map[string]string{
				"internal/app/loans/repository/driver.go": "package repository\n\nimport _ \"database/sql/driver\"\n",
			},
			want: []string{
				"WARN   W5 database detected but missing fixtures dir and/or " +
					"//go:build integration repository tests\n",
			},
		},
		{
			name: "should warn when a Go factory lives under testdata",
			add: map[string]string{
				"internal/app/loans/testdata/factory.go": "package testdata\n",
			},
			want: []string{
				"WARN   W6 Go file(s) under testdata/",
				"         internal/app/loans/testdata/factory.go\n",
			},
		},
		{
			name:   "should warn when handlers have no OpenAPI spec",
			remove: []string{"docs/openapi.yaml"},
			want:   []string{"WARN   W7 HTTP handlers but no OpenAPI spec under docs/"},
		},
		{
			name: "should warn when the README documents the endpoints as a table",
			add: map[string]string{
				"README.md": "| GET | /loans |\n",
			},
			want: []string{"WARN   W7 README has an HTTP endpoint table"},
		},
		{
			name: "should warn when package.json sits at the repo root",
			add: map[string]string{
				"package.json": "{}\n",
			},
			want: []string{"WARN   W8 package.json at repo root"},
		},
		{
			name: "should warn when a handler operation has its own error mapping file",
			add: map[string]string{
				"internal/app/loans/handler/renew/errormapping.go": packageRenew,
			},
			want: []string{
				"WARN   W9 per-operation error-mapping file found under handler/{op}/",
				"         internal/app/loans/handler/renew/errormapping.go\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, code := runService(t, tt.remove, tt.add)

			require.Equal(t, 0, code, out)
			for _, line := range tt.want {
				require.Contains(t, out, line)
			}
		})
	}
}

func TestRun_ShouldPassWhenAnAlternativeFollowsTheLayout(t *testing.T) {
	tests := []struct {
		name   string
		remove []string
		add    map[string]string
		want   []string
	}{
		{
			name:   "should accept fx as the composition layer",
			remove: []string{modulesFile},
			add:    map[string]string{"cmd/app/main.go": "package main\n\nimport _ \"go.uber.org/fx\"\n"},
			want:   []string{"PASS   U2 composition wiring present (cmd/*/modules or fx)\n"},
		},
		{
			name: "should accept zap as the structured logger",
			add: map[string]string{
				bootstrapFile: `package bootstrap

import (
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func Router() {
	r := chi.NewRouter()
	r.Use(nil)
	_ = zap.NewNop
}
`,
			},
			want: []string{"PASS   W3 structured logger present\n"},
		},
		{
			name: "should pass when the e2e suite is placed and tagged",
			add: map[string]string{
				clientFile: httpClient,
				"internal/testing/integration/harness.go": "package integration\n",
				e2eTestFile: "//go:build integration\n\npackage renew\n",
			},
			want: []string{"PASS   W4 external HTTP client + per-operation e2e suite (correct location, tagged) present\n"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, code := runService(t, tt.remove, tt.add)

			require.Equal(t, 0, code, out)
			for _, line := range tt.want {
				require.Contains(t, out, line)
			}
		})
	}
}

func runService(t *testing.T, remove []string, add map[string]string) (string, int) {
	t.Helper()
	files := conformingService()
	for _, name := range remove {
		delete(files, name)
	}
	maps.Copy(files, add)
	var out, errOut bytes.Buffer

	code := Run(t.Context(), []string{writeTree(t, files)}, Env{
		Stdout: &out,
		Stderr: &errOut,
	})

	return out.String() + errOut.String(), code
}

func TestRun_ShouldNotAnalyzeGoFilesInTestdataAndVendor(t *testing.T) {
	tests := []struct {
		name string
		add  map[string]string
		want []string
	}{
		{
			name: "should ignore a handler in testdata without RegisterRoutes",
			add: map[string]string{
				"internal/app/loans/handler/renew/testdata/handler.go": packageRenew,
			},
			want: []string{"PASS   U10 handlers expose RegisterRoutes and modules hardcode no routes\n"},
		},
		{
			name: "should ignore a vendored handler without RegisterRoutes",
			add: map[string]string{
				"internal/app/loans/handler/renew/vendor/lib/handler.go": packageRenew,
			},
			want: []string{"PASS   U10 handlers expose RegisterRoutes and modules hardcode no routes\n"},
		},
		{
			name: "should list an unparseable testdata file under W6 without parsing it",
			add: map[string]string{
				"internal/app/loans/testdata/factory.go": "{{ .Template }}\n",
			},
			want: []string{
				"WARN   W6 Go file(s) under testdata/",
				"         internal/app/loans/testdata/factory.go\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := conformingService()
			maps.Copy(files, tt.add)
			var out, errOut bytes.Buffer

			code := Run(t.Context(), []string{writeTree(t, files)}, Env{
				Stdout: &out,
				Stderr: &errOut,
			})

			require.Equal(t, 0, code, out.String()+errOut.String())
			for _, line := range tt.want {
				require.Contains(t, out.String(), line)
			}
		})
	}
}

func TestRun_ShouldSkipAGoFileThatDoesNotParse(t *testing.T) {
	files := conformingService()
	files["internal/app/loans/usecase/renew/broken.go"] = "{{ .Template }}\n"
	var out, errOut bytes.Buffer

	code := Run(t.Context(), []string{writeTree(t, files)}, Env{
		Stdout: &out,
		Stderr: &errOut,
	})

	require.Equal(t, 0, code, out.String()+errOut.String())
	require.Contains(t, out.String(), "== Summary: 0 error(s), 0 warning(s) ==\n")
}

func TestRun_ShouldNotTreatModuleCallsOnOtherReceiversAsRoutes(t *testing.T) {
	files := conformingService()
	files[modulesFile] = `package modules

import "net/http"

func wire(v config) {
	_ = v.Get("db.url")
	_, _ = http.Get("https://example.com")
}
`
	var out, errOut bytes.Buffer

	code := Run(t.Context(), []string{writeTree(t, files)}, Env{
		Stdout: &out,
		Stderr: &errOut,
	})

	require.Equal(t, 0, code, out.String()+errOut.String())
	require.Contains(t, out.String(), "PASS   U10 handlers expose RegisterRoutes and modules hardcode no routes\n")
}

func TestRun_ShouldPrintUsageForHelpFlags(t *testing.T) {
	for _, flagName := range []string{"-h", "--help"} {
		t.Run("should print usage and exit zero for "+flagName, func(t *testing.T) {
			var out, errOut bytes.Buffer

			code := Run(t.Context(), []string{flagName}, Env{
				Stdout: &out,
				Stderr: &errOut,
			})

			require.Equal(t, 0, code)
			require.Equal(t, usage, out.String())
		})
	}
}

func TestRun_ShouldRejectBadArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "should reject an unknown flag",
			args: []string{"--bogus"},
		},
		{
			name: "should reject two project roots",
			args: []string{".", ".."},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer

			code := Run(t.Context(), tt.args, Env{
				Stdout: &out,
				Stderr: &errOut,
			})

			require.Equal(t, 2, code)
			require.Empty(t, out.String())
			require.Contains(t, errOut.String(), "Usage: go-gates arch [ROOT]")
		})
	}
}
