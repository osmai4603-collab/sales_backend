# الخطة التنفيذية لمعالجة `ARCH-007` — تنظيف حدود `httpapi` و`integration/reconciler` وملفات `doc.go` وتوقيع `RecordDelivery`

> **المرجع التحليلي للمشكلة:** [ARCH-007 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-007--تشوه-حدود-الطبقات-في-httpapi-وintegrationreconciler-وملفات-docgo-تنفيذية)  
> **الأولوية:** `P2` | **الخطورة:** `Medium` | **مؤشر المخاطرة:** `9 / 25` | **الجهد المقدر:** `M`

---

## 1. توصيف المشكلة والهدف التنفيذي

1. `internal/transport/httpapi/routes.go:29,60` يحقن `*pgxpool.Pool` مباشرة في `RouteDependencies` ويستورد `integration/reconciler` (حزمة مكشوفة خارج `integration/internal/`) لقراءة مقاييس `/metrics`.
2. ملفات `internal/modules/integration/doc.go` (273 سطرًا) و`internal/modules/sales_reporting/doc.go` (412 سطرًا) تحتويان على منطق إنتاجي واستعلامات SQL كاملة بدل الاكتفاء بتوثيق الحزمة، بينما الحزم الفرعية `internal/{projections,queries,postgres,service,application,adapters,outbox,reconciler}` فارغة.
3. `fulfillment/internal/adapters/postgres/service.go:41` و`fulfillment/fulfillment.go:27` يستخدمان `args ...any` في `RecordDelivery` مما يُفقد التوقيع أمان الأنواع.

---

## 2. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: عزل `reconciler` وإزالة `*pgxpool.Pool` من `httpapi`

1. نقل `internal/modules/integration/reconciler/worker.go` إلى `internal/modules/integration/internal/reconciler/worker.go` (باستخدام الحزمة الداخلية الموجودة أصلًا).
2. تصدير واجهة/دوال خفيفة من جذر `internal/modules/integration`:
   - `type Metrics struct { PendingOutbox, DLQOutbox, OutboxLagSeconds, ReconciliationNeeded int64 }`
   - `type MetricsReader interface { ReadMetrics(ctx context.Context) (Metrics, error) }` (أو دالة `NewMetricsReader(uow db.UnitOfWork)`).
   - تصدير `RunWorker(ctx, ...)` و`Reconcile(ctx, ...)` و`ReplayDLQ(ctx, ...)` من جذر `integration` لاستخدامها في `cmd/worker` و`cmd/admin`.
3. في `internal/transport/httpapi/routes.go`:
   - إزالة `Pool *pgxpool.Pool` واستيراد `pgxpool` و`integration/reconciler`.
   - إضافة `MetricsReader` إلى `RouteDependencies` وحقنه من `cmd/api/main.go`.

### الخطوة 2: تفريغ ملفات `doc.go` التنفيذية وتعبئة الحزم الداخلية الفارغة

1. **`integration`**:
   - نقل `OutboxStore`, `RegisterOutboxSubscriber`, `MapEvent` من `integration/doc.go` إلى `integration/internal/outbox/` و`integration/integration.go`.
   - إبقاء `integration/doc.go` للتعليق التوثيقي للحزمة فقط (`// Package integration ...`).
2. **`sales_reporting`**:
   - نقل `ReportingQueries` من `sales_reporting/doc.go` إلى `internal/modules/sales_reporting/internal/queries/queries.go`.
   - نقل `ApplyProjection`, `RegisterProjectionHandlers`, `RunProjectionWorker` إلى `internal/modules/sales_reporting/internal/projections/projections.go`.
   - إبقاء الواجهات وDTOs فقط في `sales_reporting/reporting.go` والتوثيق في `doc.go`.
3. **الحزم الفارغة الأخرى (`customers`, `catalog`, `pricing`, `quotations`, `security/internal/auth`)**:
   - نقل تنفيذ Postgres والخدمة من جذور `customers.go`, `catalog.go`, `pricing.go`, `quotations.go` إلى حزم `internal/` المقابلة لها، أو حذف المجلدات الفارغة غير المخطط لها في الوحدات البسيطة (`customers`, `catalog`) مع تحديث التوثيق.

### الخطوة 3: استبدال `args ...any` في `fulfillment.RecordDelivery`

1. في `internal/modules/fulfillment/fulfillment.go:27` و`internal/modules/fulfillment/internal/adapters/postgres/service.go:41`:
   - استبدال `RecordDelivery(ctx context.Context, orderID uuid.UUID, args ...any)` بتوقيع صريح وآمن نوعيًا، مثل:
     `RecordDelivery(ctx context.Context, cmd RecordDeliveryCommand) (*Delivery, error)`
   - تحديث `httpapi/routes.go` والاختبارات في `fulfillment_concurrency_test.go` و`postgres_concurrency_test.go` لاستخدام التوقيع الصريح.

---

## 3. معايير التحقق والقبول

1. `internal/transport/httpapi/routes.go` لا يستورد `pgxpool` ولا `integration/reconciler`.
2. جميع ملفات `doc.go` في `internal/modules/` تحتوي على `package <name>` وتعليقات التوثيق فقط (0 دوال أو استعلامات SQL).
3. اختفاء `...any` من واجهة `FulfillmentService`.
4. نجاح `go vet ./...` و`go build ./cmd/...` و`go test -race ./...`.
