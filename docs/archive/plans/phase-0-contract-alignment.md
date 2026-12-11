# المرحلة 0: حسم عقود التكامل وبوابة ما قبل التنفيذ (`Phase 0`)

> **الحالة:** مؤرشفة — اكتملت معايير الخروج المسجلة في هذه الخطة.  
> **المرجع الحالي للخارطة:** [IMPLEMENTATION_PLAN_V1.md](../../IMPLEMENTATION_PLAN_V1.md).  
> **القرارات والعقود الناتجة:** [سجل ADR](../../architecture/ADR/README.md)، [OpenAPI](../../openapi/v1/openapi.yaml)، و[مصفوفة التتبع](../../reports/BR_TRACEABILITY_MATRIX.md).  
> **المرجع الرئيسي وقت التنفيذ:** [IMPLEMENTATION_PLAN_V1.md](../../IMPLEMENTATION_PLAN_V1.md)  
> **الهدف:** إغلاق جميع الثغرات العقدية والتوثيقية مع `accountant_integration` قبل كتابة أي كود تطبيق أو هجرات قاعدة بيانات.  
> **شروط الدخول (Entry Criteria):** اعتماد المواصفة المعمارية وتحليل الوحدات الـ 14.

---

## الخطوة 0.1: حسم أحداث التحصيل والردود والتسويات في `accountant_integration`

1. مراجعة ملف `accountant_integration/internal/sectors/sales.go`.
2. حسم القرار بين خيارين:
   - **الخيار أ (الموصى به):** إضافة `sales.payment.received` (`customer_payment`)، `sales.refund.issued` (`sales_refund`)، و`sales.adjustment.posted` (`sales_adjustment`) إلى `salesSector.Events` مع تحديد `ValidationPolicy` و`UFISOutcome` لكل منها، وإضافة قواعد الاشتقاق المقابلة لها في `derivation`/`rules`.
   - **الخيار ب:** تأجيلها إلى دفعة لاحقة، والاكتفاء في الإطلاق الأول بالأحداث الستة المسجلة حاليًا (`sales.order.confirmed`, `sales.delivery.completed`, `sales.invoice.posted`, `sales.credit_note.issued`, `sales.debit_note.issued`, `sales.advance.received`).
3. توثيق القرار في سجل القرارات المعمارية (`ADR-001`).

---

## الخطوة 0.2: معالجة نطاق `ordering_key`

1. **في `accountant_integration`:**
   - فتح تذكرة تعديل في `internal/persistence/postgres/ingestion/lifecycle_store.go` لتقييد شرط `prior.ordering_key = q.ordering_key` بـ `prior.tenant_id = q.tenant_id AND prior.company_id = q.company_id AND prior.source_system = q.source_system`.
   - إضافة فهرس مركب داعم في PostgreSQL على `(tenant_id, company_id, source_system, ordering_key, received_at, event_id)`.
2. **في `sales_backend`:**
   - تثبيت دالة توليد إلزامية في `integration/internal/acl`:
     `ordering_key = fmt.Sprintf("%s:%s:sales:%s", tenantID, companyID, aggregateID)`
   - التحقق من عدم تجاوز الطول الأقصى المسموح به في `accountant_integration/internal/ingestion/service.go` (`maxOrderingKeyLength`).

---

## الخطوة 0.3: تصميم وحسم عقد مزامنة الائتمان (`Credit Exposure Sync`)

1. التحقق من عدم وجود Endpoint أرصدة عملاء حالي في `accountant_integration/cmd/api`.
2. تحديد المواصفة النهائية لنقطة الاستعلام في المحاسبة (مثل `GET /v1/outbound/customers/{customer_ref}/exposure` أو Batch Endpoint):
   - **الحقول الإلزامية:** `tenant_id`, `company_id` (UUID), `customer_ref`, `currency`, `open_ar_balance` (string decimal), `overdue_amount` (string decimal), `oldest_overdue_days` (int), `as_of` (RFC3339 UTC), `source_sequence` (int64).
3. تحديد معلمات `credit` في `sales_backend`:
   - `stale_threshold`: مدة الصلاحية القصوى للّقطة (مثلاً `15m` أو حسب سياسة الشركة).
   - **قاعدة الأحداث المتأخرة:** رفض أي تحديث يحمل `as_of <= current.as_of` أو `source_sequence <= current.source_sequence`.
   - **سياسة الانقطاع:** استمرار البيع النقدي/المدفوع مقدمًا، وتحويل البيع الآجل إلى `RequiresManagerApproval`.

---

## الخطوة 0.4: توثيق عقود REST API والقاموس الموحد

1. كتابة مسودة `OpenAPI v1.0` لمسارات `/api/v1/...` (العملاء، الأصناف، التسعير، العروض، الطلبات، التسليم، الفواتير، التحصيل، المرتجعات، والتكامل).
2. تثبيت الترويسات الموحدة: `Authorization`, `X-Tenant-ID`, `X-Company-ID`, `Idempotency-Key`, `X-Correlation-ID`.
3. تثبيت القاموس الرسمي لحالات الفواتير: `commercial_status = COMMERCIAL_POSTED`، الحدث الداخلي `InvoiceCommercialPosted`، الحدث الخارجي `sales.invoice.posted`، وحقل مستقل `accounting_status`.

---

## الخطوة 0.5: بوابة التوثيق والتتبع (ADRs & Traceability)

1. إنشاء مجلد `docs/architecture/ADR/` وتوثيق القرارات الأساسية (`ADR-001`..`ADR-005`).
2. إنشاء مصفوفة تتبع قواعد العمل (`Business Rules Traceability Matrix`) لربط كل قاعدة `BR-*` بمصدرها واختبار قبولها.
3. تنظيف وتصنيف الروابط القديمة في `docs/references/`.

---

## معايير الخروج (Exit Criteria)

- [x] حسم قرار أحداث الدفع/الردود مع `accountant_integration` وتنفيذ ثلاثة تعريفات الحدث في قطاع `sales`؛ اجتاز اختبار `internal/sectors`.
- [x] تنفيذ عزل نطاق `ordering_key` في lifecycle store وإضافة فهرس `idx_inbox_events_ordering_scope`؛ اجتاز اختبارات ingestion وPostgres.
- [x] تنفيذ عقد `Credit Exposure Sync` كـ `GET /v1/outbound/customers/{customer_ref}/exposure` مع الجدول الداعم والـ handler؛ تحديد `stale_threshold = 15m` ورفض التحديث المتأخر في [ADR-003](../../architecture/ADR/ADR-003-credit-exposure-sync.md).
- [x] اعتماد `OpenAPI v1.0` والقاموس الموحد في [openapi.yaml](../../openapi/v1/openapi.yaml) و[ADR-004](../../architecture/ADR/ADR-004-rest-and-state-contract.md).
- [x] وجود سجل ADR ومصفوفة 76 قاعدة `BR-*` جاهزة في [ADR/README.md](../../architecture/ADR/README.md) و[مصفوفة التتبع](../../reports/BR_TRACEABILITY_MATRIX.md).

## حالة بوابات التنفيذ خارج المستودع

| البند | الحالة | الشرط للفتح الكامل |
| :--- | :--- | :--- |
| أحداث التحصيل والرد والتسوية في المحاسبة | منفذ ومختبر في `accountant_integration` | اكتمال اشتقاقات المحاسبة الخاصة بكل نوع حسب سياسة المنتج |
| حصر `ordering_key` بالنطاق | منفذ ومختبر في `accountant_integration`; مولد المبيعات منفذ ومختبر | تشغيل الهجرة 000018 في بيئة PostgreSQL ورفع التغطية التكاملية |
| Endpoint مزامنة التعرض الائتماني | منفذ في API مع جدول snapshots؛ منطق freshness منفذ في sales_backend | تغذية الجدول فعليًا من الـ subledger واختبار التكامل عبر شبكتين |
| كود sales_backend وGo migrations | مكونات Phase 0 منفذة؛ المشروع الكامل لا يزال خارج نطاق P0 | تنفيذ P1–P6 واختبارات القبول |
