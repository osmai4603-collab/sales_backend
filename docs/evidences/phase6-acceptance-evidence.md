# Phase 6 Acceptance Evidence

The acceptance matrix is implemented in `tests/integration/acceptance_test.go`.

## Evidence checklist

| Area | Evidence |
|---|---|
| 12 acceptance scenarios | Matrix test, with database-backed and sandbox-gated cases |
| Architecture boundaries | `tests/architecture/boundaries_test.go` |
| Accounting contract | `tests/contract/accounting_contract_test.go` |
| Race and vet gates | `Makefile: phase6` and `.github/workflows/phase6.yml` |
| Sandbox | `docker-compose.phase6.yml` and `cmd/accountant-mock` |
| Operations | `docs/operations/` |

Run the release gate with:

```bash
make phase6
```

Start the integration sandbox with:

```bash
docker compose -f docker-compose.phase6.yml up --build
```
