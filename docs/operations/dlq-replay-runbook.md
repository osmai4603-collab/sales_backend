# DLQ and Replay Runbook

## Inspect

Query the outbox and attempt history:

```sql
SELECT event_id, event_type, status, attempt_count, next_attempt_at, created_at
FROM integration_outbox
WHERE status IN ('DLQ', 'ADMIN_ACTION_REQUIRED')
ORDER BY created_at;

SELECT * FROM integration_attempts
WHERE event_id = '<event-id>'
ORDER BY attempt_no;
```

## Replay

Correct the external dependency or payload first. Then run:

```bash
go run ./cmd/admin dlq-replay
```

The command resets DLQ events to retry, clears the attempt count, and schedules them immediately. Verify new attempts and accounting references afterward.
