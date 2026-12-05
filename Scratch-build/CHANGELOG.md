# CHANGELOG

## Unreleased

- Spec placed in Scratch-build/; Phase 0 docs (README, TRACK,
  ARCHITECTURE, DECISIONS, TESTING, CHANGELOG) written.
- Go 1.24.0 installed in the sandbox (`~/go-dist/go`).
- Go foundation scaffolded: server entrypoint, health endpoints,
  correlation/trace IDs, structured logging, tenant context,
  module registry, identity domain slice (in-memory, no database yet).
- Verified 2026-12-06: `gofmt` clean, `go vet` pass, `go test ./...`
  7/7 pass, live smoke on :18080 (health live 200, ready 503
  degraded without DB, tenant isolation, correlation IDs).
