# الخطة التنفيذية لمعالجة `ARCH-005` — إغلاق `cmd/worker` المتدرج، تأمين `/metrics`، وتغطية أحداث التحصيل في `acl`

> **المرجع التحليلي للمشكلة:** [ARCH-005 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-005--فجوات-دورة-حياة-التشغيل-وتغطية-الأحداث-المحاسبية-worker-httpapi-acl)  
> **مراجع تحليلية إضافية:** [مواصفات التكامل (§4.2)](../../../SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md#42-الأحداث-المسجلة-حاليًا-لقطاع-sales-في-accountant_integration) | [تحليل integration](../../../analysis/11-integration.md)  
> **الأولوية:** `P1` | **الخطورة:** `Medium` | **مؤشر المخاطرة:** `12 / 25` | **الجهد المقدر:** `S–M`

---

## 1. توصيف المشكلة والهدف التنفيذي

1. `cmd/worker/main.go:57-64` يطلق 4 goroutines (`publishLoop`, `statusLoop`, `RunProjectionWorker`, `creditSyncLoop`) ويخرج فورًا عند `<-ctx.Done()` دون `sync.WaitGroup` أو انتظار انتهاء المعاملات الجارية، ولا يوفر `/healthz` أو `/readyz`.
2. `internal/modules/integration/internal/acl/acl.go:80-87` يغطي 6 أحداث فقط ولا يدعم أحداث التحصيل (`CustomerPaymentRecorded`) ورد المبالغ (`RefundIssued`) والتسويات.
3. `internal/platform/server/server.go:64` يستثني `/metrics` من وسطاء المصادقة.
4. `cmd/api/main.go:65` يمرر `nil` لـ `clock.Clock` في `quotations.NewPostgresQuotationService(pool, nil)`.

---

## 2. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: الإغلاق المتدرج (`Graceful Shutdown`) وفحوصات الصحة في `cmd/worker`

1. تعديل `reconciler.Run(ctx context.Context, pool *pgxpool.Pool, config Config) *sync.WaitGroup` (أو قبول `*sync.WaitGroup` / إرجاع دالة `wait()`) في `internal/modules/integration/reconciler/worker.go:92-99` بحيث تتبع `publishLoop` و`statusLoop` عبر `wg.Add(2)` و`defer wg.Done()`.
2. في `cmd/worker/main.go`:
   - استبدال `pgxpool.New(ctx, databaseURL)` بـ `db.NewPool(ctx, databaseURL)` للاستفادة من ضبط `MaxConns`/`MinConns` وفحص `Ping` عند البدء.
   - استخدام `sync.WaitGroup` لجميع الـ 4 goroutines، وعند استلام `<-ctx.Done()` يتم الانتظار بمهلة محددة (`ShutdownTimeout` مثل `30s`) قبل إغلاق `pool.Close()`.
   - إضافة خادم HTTP خفيف لـ `/healthz` و`/readyz` في `cmd/worker` (عبر `WORKER_HEALTH_ADDR` اختياري) لفحص اتصال PostgreSQL.

### الخطوة 2: حماية نقطة `/metrics`

1. في `internal/platform/server/server.go:61-70` (`wrapExceptHealth`):
   - إزالة `r.URL.Path == "/metrics"` من الاستثناء العام؛ بحيث يخضع `/metrics` إما لـ `JWTClaimsMiddleware` + `AuthorizationMiddleware("integration.read")`، أو يُنقل إلى منفذ/مستمع إداري داخلي منفصل (`METRICS_ADDR`, مثل `:9090`) غير مكشوف على المنفذ العام للـ API.
   - إبقاء `/healthz` و`/readyz` فقط مستثنيين لموازنات الأحمال (Load Balancers).

### الخطوة 3: استكمال تغطية أحداث التحصيل والرد في `acl.go`

1. في `internal/modules/integration/internal/acl/acl.go:80-87`:
   - التنسيق مع عقد `accountant_integration` لإضافة:
     - `"CustomerPaymentRecorded": "sales.payment.received"` (أو حسب التسمية الرسمية المعتمدة في `accountant_integration/internal/sectors/sales.go`)
     - `"RefundIssued": "sales.refund.issued"`
   - إضافة حالات التحويل المقابلة في `MapEvent` و`aggregateKeys` في `reconciler/worker.go`.
   - تحديث `tests/contract/accounting_contract_test.go` لتغطية هذه الأحداث.

### الخطوة 4: حقن `clock.SystemClock{}` صراحة في `cmd/api/main.go`

- تعديل `cmd/api/main.go:65` من `quotations.NewPostgresQuotationService(pool, nil)` إلى `quotations.NewPostgresQuotationService(pool, clock.SystemClock{})` لإزالة الاعتماد على fallback ضمني.

---

## 3. معايير التحقق والقبول

1. اختبار وحدة/إغلاق في `cmd/worker/main_test.go` يثبت أن إلغاء `ctx` ينتظر اكتمال الحلقات الجارية قبل العودة.
2. الطلب إلى `/metrics` بدون مصادقة على المنفذ العام يرفض بـ `401` (أو يُنقل لمنفذ داخلي معزول).
3. نجاح `tests/contract/accounting_contract_test.go` شاملةً أحداث التحصيل والرد بعد اعتمادها في `accountant_integration`.
