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

## التحقق

1. استعلم عن العنصر الجديد في `accounting_references` وبعده في `integration_outbox`.
2. تأكد أن المفتاح الخارجي وحالة الحدث متطابقان مع نتيجة المحاسبة الفعلية.
3. لا تعدل حالة الحدث يدويًا قبل التحقق من الاستعلام أو سجل المعالج الرسمي.
4. بعد الإقرار، تحقق من توقف `sales_accounting_reconciliation_required_count` واستقرار حالة الـoutbox.
