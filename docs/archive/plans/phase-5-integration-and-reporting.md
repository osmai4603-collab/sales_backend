# المرحلة 5: التكامل المحاسبي والتقارير (`Phase 5`)

> **المرجع الرئيسي:** [IMPLEMENTATION_PLAN_V1.md](../../IMPLEMENTATION_PLAN_V1.md)  
> **الوحدات المستهدفة:** [11-integration.md](../../analysis/11-integration.md) و[12-sales-reporting.md](../../analysis/12-sales-reporting.md)  
> **شروط الدخول:** اكتمال المرحلة 4 وإغلاق بوابات المرحلة 0 (`ordering_key` وعقد الائتمان).

---

## الخطوة 5.1: هجرات قاعدة البيانات (`migrations/0012` – `0013`)

1. `0012_integration.sql`:
   - `integration_outbox (event_id PK, source_event_id UNIQUE, event_type, schema_version, tenant_id, company_id, idempotency_key UNIQUE, ordering_key, payload jsonb, status, attempt_count, next_attempt_at, created_at, published_at)` مع فهرس على `(status, next_attempt_at)`.
   - `integration_attempts (id, event_id, attempt_no, http_status, error_code, error_message, attempted_at)`.
   - `accounting_references (id, tenant_id, company_id, source_document_type, source_document_id, accountant_event_id, accounting_status, posting_reference, last_sync_at, last_error_code, last_error_message)` مع قيد Unique على `(tenant_id, company_id, source_document_type, source_document_id)`.
2. `0013_sales_reporting.sql`:
   - `sales_report_projections` (جداول تجميعية للمبيعات اليومية، التسليم المعلق، وأعمار الفواتير التجارية).
   - `processed_reporting_events (event_id PK, processed_at)` لضمان Idempotency الإسقاط (`BR-REP-02`).

---

## الخطوة 5.2: تنفيذ وحدة `integration` — طبقة ACL والـ Outbox

1. **ACL Mapper (`internal/acl/`):**
   - ترجمة الأحداث الداخلية إلى `inboundWireEvent` و`financialPayload` المعتمد في `accountant_integration`:
     - `OrderConfirmed` ← `sales.order.confirmed`
     - `DeliveryCompleted` ← `sales.delivery.completed`
     - `InvoiceCommercialPosted` ← `sales.invoice.posted`
     - `CreditNoteIssued` ← `sales.credit_note.issued` (مع `original_invoice_id`)
     - `DebitNoteIssued` ← `sales.debit_note.issued`
     - `AdvanceReceived` ← `sales.advance.received`
   - تفرض واجهات الإشعارات الدائنة/المدينة بنودًا مرتبطة بأسطر الفاتورة الأصلية؛ تُحفظ البنود ذريًا مع الإشعار لضمان توافق أحداثها مع عقد المحاسبة الذي يشترط السطور والتوازن المالي.
   - فرض قواعد `BR-INT-01..03`:
     - منع `supplier_ref` نهائيًا.
     - التحقق من `company_id` بصيغة `UUID`.
     - توليد `ordering_key` بالصيغة `{tenant_id}:{company_id}:sales:{aggregate_id}`.
2. **Outbox Enqueuer:**
   - التسجيل في `integration_outbox` داخل نفس `UnitOfWork` عند نشر الأحداث من `orders`, `fulfillment`, `invoicing`, `payments`.

---

## الخطوة 5.3: تنفيذ عمال الخلفية في `cmd/worker` (`integration`)

1. **Outbox Publisher:**
   - سحب الدفعات المستحقة باستخدام `FOR UPDATE SKIP LOCKED`.
   - الإرسال إلى `POST /v1/inbound/sales/events` مع ترويسة `Idempotency-Key` و`X-Correlation-ID`.
   - تصنيف الاستجابات:
     - `Timeout / 503 / Network Error` ← `Retry` مع Exponential Backoff + Jitter، وبعد الحد الأقصى ← `DLQ`.
     - `400 / 422 / Mapping Error` ← إيقاف Retry وتسجيل خطأ يحتاج تدخلًا إداريًا (`BR-INT-05`).
2. **Status Poller:**
   - استطلاع `GET /v1/inbound/sales/events/{event_id}` للأحداث التي حالتها غير نهائية (`RECEIVED`, `ACCEPTED`, `QUEUED`, `PROCESSING`, `SUBMITTED`, `PARTIALLY_POSTED`, `RETRY_WAIT`).
   - تحديث `accounting_references.accounting_status` وحقول المستند التجاري.
3. **Reconciler (`BR-INT-06`):**
   - معالجة حالات `RECONCILIATION_REQUIRED` أو انقطاع الشبكة بعد الإرسال بالاستعلام عن الحالة الفعلية في `accountant_integration` قبل السماح بأي إعادة إرسال.
4. **Credit Sync Worker:**
   - جلب أرصدة/تعثر العملاء وفق العقد المحسوم في المرحلة 0.3 ونشر `CreditExposureSynced` لوحدة `credit`.

---

## الخطوة 5.4: تنفيذ وحدة `sales_reporting` (CQRS-lite)

1. **Projections (`internal/projections/`):**
   - الاستماع لأحداث المبيعات وتحديث `sales_report_projections` مع فحص `processed_reporting_events` لمنع المضاعفة (`BR-REP-02`).
2. **Queries (`internal/queries/`):**
   - استعلامات قراءة مقيدة بـ `(tenant_id, company_id)` (`BR-REP-01`) مع Pagination ووسم التقارير بأنها تشغيلية (`BR-REP-04`).

---

## معايير الخروج (Exit Criteria)

- [ ] اجتياز Contract Tests ضد البنية الفعلية لـ `accountant_integration` (`inboundWireEvent` و`financialPayload`)؛ البيئة الحالية مسجلة كـ`BLOCKED` لعدم توفر `ACCOUNTANT_INTEGRATION_URL`.
- [ ] اجتياز اختبارات `BR-INT-01..06` و`BR-REP-01..04`.
- [x] اجتياز `boundaries_test.go` (عدم استيراد أي وحدة تجارية لـ `integration` أو `sales_reporting`).

سجل التحقق المحلي والبيئي مضاف في [خطة إكمال المرحلة الخامسة](./phase-5-completion-plan.md). تم توفير PostgreSQL وContract Test وCredit Exposure كبوابات pipeline، ولا تُعتبر البوابات الخارجية ناجحة إلا عند تشغيل الخدمة.
