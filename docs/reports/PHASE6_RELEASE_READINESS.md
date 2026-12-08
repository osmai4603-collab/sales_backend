# Phase 6 Release Readiness Report

## Scope

Phase 6 adds the acceptance matrix, local accountant sandbox, outbox/monitoring endpoints, administration replay commands, CI release gates, and operational recovery documentation.

## Release gate

- [ ] 12 acceptance scenarios pass in the Docker/PostgreSQL sandbox.
- [ ] `go vet ./...` passes.
- [ ] `go test -race ./...` passes.
- [ ] `go test ./tests/architecture/...` passes.
- [ ] Migration reapplication succeeds.
- [ ] `/readyz` and `/metrics` pass smoke checks.
- [ ] DLQ and reconciliation runbooks have been exercised.

## Sign-off

Release sign-off must include database backup verification, accountant contract verification, and the evidence links in `docs/evidences/`.
