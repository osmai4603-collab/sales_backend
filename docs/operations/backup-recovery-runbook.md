# Backup and Recovery Runbook

## Backup

Create a consistent PostgreSQL backup before migrations or destructive replay:

```bash
pg_dump "$DATABASE_URL" --format=custom --file=sales-backend-$(date -u +%Y%m%dT%H%M%SZ.dump
```

For managed PostgreSQL, use the provider snapshot mechanism and retain it according to the agreed RPO.

## Recovery

1. Restore the sales database snapshot to a recovery instance.
2. Verify the migration set and outbox/integration tables.
3. Start the API in read-only or maintenance mode.
4. Run `go run ./cmd/admin migrate`.
5. Start the worker and reconcile `RECONCILIATION_REQUIRED` events.
6. Restore API traffic only after `/readyz` and accounting reconciliation checks pass.
