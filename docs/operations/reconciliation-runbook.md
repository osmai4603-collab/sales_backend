# Reconciliation Runbook

## Detect

`RECONCILIATION_REQUIRED` and the `sales_accounting_reconciliation_required_count` metric indicate that an HTTP response or status could not be confirmed.

Poll accounting status and reconcile the source/outbox pair:

```sql
SELECT * FROM accounting_references
WHERE accounting_status='RECONCILIATION_REQUIRED';
```

If the accounting system confirms `POSTED`, update the reference and outbox through the reconciler or approved SQL procedure. Do not resend by hand until idempotency has been checked.

If the event is genuinely missing or the response was lost, queue it safely:

```bash
go run ./cmd/admin reconcile
```
