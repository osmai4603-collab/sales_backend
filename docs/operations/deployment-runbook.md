# Deployment Runbook

## Services

Deploy in this order:

1. Apply all SQL migrations with `go run ./cmd/migrate`.
2. Start `cmd/worker`.
3. Start `cmd/api`.

The migration command records each applied version and SHA-256 checksum in
`schema_migrations`, applies each file transactionally, and serializes concurrent
runs with a PostgreSQL advisory lock. Migration files must use contiguous versions
starting at `0001` and are immutable after application: make schema changes in a
new, higher-numbered migration. A checksum mismatch or missing historical file
stops the migration run.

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

## تحقق بوابة الإطلاق

بعد إعادة تشغيل الخدمات نفذ:

1. `GET /healthz` ويجب أن يعيد liveness.
2. `GET /readyz` ويجب أن يفحص قاعدة البيانات ويعمل فقط بعد اكتمال الهجرات.
3. تحقق من اتصال العامل بخادم المحاسبة ومن عدم وجود DLQ أو مصالحة فورية غير متوقعة.
4. راجع سجلات Correlation للطلب التجريبي وتحقق من عدم ظهور أسرار أو تفاصيل قاعدة بيانات.
