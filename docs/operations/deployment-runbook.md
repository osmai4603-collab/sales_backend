# Deployment Runbook

## Services

Deploy in this order:

1. Apply all SQL migrations with `go run ./cmd/admin migrate`.
2. Start `cmd/worker`.
3. Start `cmd/api`.

Use `DATABASE_URL`, `JWT_SECRET`, `WEBHOOK_SECRET`, `ACCOUNTANT_INTEGRATION_URL`, and the server timeout variables from `configs/.env.example`.

## Readiness checks

- `GET /healthz` is the liveness check.
- `GET /readyz` verifies database availability.
- `GET /metrics` exposes outbox, reconciliation, and API metrics.

## Rollback

- Stop traffic by removing the API from the load balancer.
- Keep the worker running until pending outbox events are assessed.
- Restore the database from the backup snapshot before replaying any outbox events.
- Redeploy the prior application image and reapply database migrations only if the migration rollback has been approved.
