package arch

const (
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
	messageU9Fail = "U9 gock detected; use the httptest-based upstream stub (modern, dependency-free " +
		"interception)"
	messageU9Ok     = "U9 no gock/transport monkeypatching"
	messageU10Ok    = "U10 handlers expose RegisterRoutes and modules hardcode no routes"
	messageU10Fail  = "U10 handler(s) without func RegisterRoutes (route must live next to its handler)"
	messageU10Fail2 = "U10 module hardcodes route string(s); call each handler.RegisterRoutes instead"
	messageW1Ok     = "W1 mockery config present"
	messageW1Warn   = "W1 no .mockery.yaml (test doubles should be generated, not hand-written)"
	messageW2Warn   = "W2 no chi router detected in internal (confirm router choice is intentional)"
	messageW2Ok     = "W2 chi router + middleware chain wired"
	messageW2Warn2  = "W2 chi present but no middleware chain (r.Use(...)) in bootstrap"
	messageW3Ok     = "W3 structured logger present"
	messageW3Warn   = "W3 no structured logger detected (slog/zap/zerolog/pkg logger)"
	messageW4Warn   = "W4 e2e package misplaced; move it under internal/app/{domain}/test/e2e/{operation}"
	messageW4Warn2  = "W4 external HTTP client but no per-operation e2e suite (expected " +
		"internal/app/*/test/e2e/{operation} + internal/testing/integration harness)"
	messageW4Warn3 = "W4 e2e test file(s) missing //go:build integration"
	messageW4Ok    = "W4 external HTTP client + per-operation e2e suite (correct location, tagged) present"
	messageW5Ok    = "W5 database + YAML fixtures + integration tests present"
	messageW5Warn  = "W5 database detected but missing fixtures dir and/or //go:build integration repository " +
		"tests"
	messageW6Ok   = "W6 testdata/ has no Go factory packages"
	messageW6Warn = "W6 Go file(s) under testdata/; factories belong in a *fixtures_test.go file or a " +
		"<pkg>test sibling"
	messageW7Warn = "W7 HTTP handlers but no OpenAPI spec under docs/ (document the API as OpenAPI, not a " +
		"README table)"
	messageW7Ok    = "W7 OpenAPI spec present under docs/"
	messageW7Warn2 = "W7 README has an HTTP endpoint table (move the API contract to the docs/ OpenAPI spec)"
	messageW9Warn  = "W9 per-operation error-mapping file found under handler/{op}/: centralize one Mapping " +
		"per domain and render via pkg/httperror"
	messageW9Ok   = "W9 no per-operation error mapping (centralized per domain)"
	messageW8Warn = "W8 package.json at repo root: a browser frontend must be self-contained under web/ " +
		"(web/app source, web/static generated)"
	messageW8Ok = "W8 frontend self-contained under web/"
)
