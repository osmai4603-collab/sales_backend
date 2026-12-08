# ADR-003: مزامنة التعرض الائتماني

- **الحالة:** مقبول، بانتظار توفير Endpoint في المحاسبة
- **التاريخ:** 2026-12-08

## العقد
نقطة الاستعلام المعتمدة أولًا:

```text
GET /v1/outbound/customers/{customer_ref}/exposure
```

حقول الاستجابة الإلزامية:

- `tenant_id`
- `company_id`
- `customer_ref`
- `currency`
- `open_ar_balance` كنص decimal
- `overdue_amount` كنص decimal
- `oldest_overdue_days`
- `as_of` بصيغة RFC3339 UTC
- `source_sequence` من النوع int64

## قرارات السلوك
- **stale_threshold:** 15 دقيقة افتراضيًا، قابل لتضييعه عبر سياسة الشركة.
- **الحداثة:** يرفض sales_backend أي تحديث إذا كان `as_of <= current.as_of` أو `source_sequence <= current.source_sequence`.
- **انقطاع المحاسبة أو اللقطة القديمة:** يستمر البيع النقدي والمدفوع مقدمًا، بينما تنتقل طلبات البيع الآجل إلى `RequiresManagerApproval` مع سبب `ExposureSnapshotStale`.
- **المبالغ:** لا تستخدم float للتعرض الائتماني أو الرصيد المفتوح أو المبالغ المتأخرة.

## العواقب
لا يمتلك sales_backend أرصدة محاسبية رسمية؛ يستهلك اللقطة فقط لاتخاذ قرار اعتماد تجاري محافظ.
