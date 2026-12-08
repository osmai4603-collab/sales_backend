# الخطة التنفيذية لمعالجة `ARCH-003` — إنهاء ازدواجية التنفيذ وتنقية جذور الوحدات من البنية التحتية

> **المرجع التحليلي للمشكلة:** [ARCH-003 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-003--ازدواجية-التنفيذ-in-memory-vs-postgres-وانتهاك-نقاء-النطاق-في-الحزم-الجذرية)  
> **الأولوية:** `P0` | **الخطورة:** `High` | **مؤشر المخاطرة:** `16 / 25` | **الجهد المقدر:** `M–L`

---

## 1. توصيف المشكلة والهدف التنفيذي

1. خمس حزم جذرية (`audit`, `security`, `invoicing`, `credit`, `sales_reporting`) تستورد `github.com/jackc/pgx/v5/pgxpool` أو `net/http` مباشرة، مما يُسقط `TestModuleBoundaries` بـ 5 أخطاء `domain purity violation`.
2. وجود تنفيذين منفصلين (`in-memory` و`postgres`) في الوحدات، مع وجود دوال `no-op` في `credit.NewCreditEvaluator()` (`credit.go:66-67`) وحزمة قديمة مكررة `internal/credit/exposure.go`.
**الهدف:** فصل الواجهة العامة (`Public API`) في جذور الوحدات عن تفاصيل `pgxpool` و`net/http` بنقلها إلى `internal/adapters/` أو `internal/transport/`، وإزالة الازدواجية والـ stubs الوهمية.

---

## 2. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: تنقية جذور الوحدات الخمس من `pgxpool` و`net/http`

1. **`internal/modules/invoicing/invoicing.go`:**
   - نقل منطق `UpdateDocumentAccountingStatus` (الأسطر 60-89) من `invoicing.go` إلى `internal/modules/invoicing/internal/adapters/postgres/accounting_status.go` باستخدام `db.UnitOfWork` بدل `*pgxpool.Pool`.
   - استبدال التجميع النصي لاسم الجدول (`"UPDATE " + table + ...`) بـ `switch` صريح يحتوي على استعلامات ثابتة لكل جدول (`sales_invoices`, `credit_notes`, `debit_notes`).
   - إزالة استيراد `github.com/jackc/pgx/v5/pgxpool` من `invoicing.go:8`.
2. **`internal/modules/credit/credit.go`:**
   - نقل `postgresExposureSnapshotSyncer` (الأسطر 71-111) إلى `internal/modules/credit/internal/adapters/postgres/exposure_syncer.go` باستخدام `db.UnitOfWork` (أو حقن منفذ من `adapters/postgres`).
   - توفير دالة بناء `NewPostgresExposureSnapshotSyncer(uow db.UnitOfWork) ExposureSnapshotSyncer` في الجذر دون استيراد `pgxpool`.
3. **`internal/modules/audit/audit.go`:**
   - تغيير `NewPostgresRecorder(pool *pgxpool.Pool)` (`audit.go:23`) ليقبل `uow db.UnitOfWork` أو `db.Tx`/`db.Pool` من `internal/platform/db` (أو واجهة محلية `SQLExecutor`) بدل `*pgxpool.Pool` مباشرة، مما يحرر `audit.go` من استيراد `pgxpool`.
4. **`internal/modules/sales_reporting/`:**
   - نقل استعلامات SQL ومعالجات `ApplyProjection` و`RunProjectionWorker` من `sales_reporting/doc.go` إلى `internal/modules/sales_reporting/internal/queries/` و`internal/modules/sales_reporting/internal/projections/` (المذكورتين في الخطة التنفيذية لـ `ARCH-007` أيضًا).
   - إبقاء `ReportingQueries` كواجهة في جذر `sales_reporting` دون استيراد `pgxpool`.
5. **`internal/modules/security/security.go`:**
   - نقل `JWTClaimsMiddleware` و`AuthorizationMiddleware` (الأسطر 49-63، 122-163) إلى حزمة النقل `internal/transport/httpapi/middleware/` (أو `internal/modules/security/internal/http/` مع تصدير واجهة `Authorizer` و`TokenValidator` فقط من الجذر)، لإزالة استيراد `net/http` من جذر `security`.

### الخطوة 2: إزالة `no-op` في `credit` وحزمة `internal/credit` المكررة

1. البحث عن جميع مستخدمي `github.com/osmai4603-collab/sales_backend/internal/credit`:
   - نقل أي اختبارات أو مراجع إلى `internal/modules/credit` مباشرة، ثم حذف المجلد `internal/credit/` (`exposure.go` و`exposure_test.go`).
2. في `internal/modules/credit/credit.go:66-67`:
   - إزالة الدوال الفارغة `SetCreditLimit` و`SyncExposureSnapshot` التي تعيد `nil` دون تنفيذ؛ إما ربطها بمخزن حقيقي (`in-memory` للاختبار الصريح أو `postgres` في الإنتاج) أو فصل `CreditEvaluator` (منطق تقييم نقي) عن `CreditLimitRepository` (تخزين).

### الخطوة 3: ضبط مسار الاختبارات لتوحيد السلوك

- في الوحدات الأساسية (`orders`, `invoicing`, `fulfillment`, `payments`, `returns`)، حصر الخدمات على مسار `application` واحد يقبل واجهة `Repository` (`Port`)، واستخدام `InMemoryRepository` في اختبارات الوحدة بدل تكرار كامل منطق الخدمة في `invoicingService` و`orderService` داخل الجذر.

---

## 3. معايير التحقق والقبول

1. `go test -v ./tests/architecture/...` ينجح في فحص `domain purity` بـ **0 أخطاء**.
2. `internal/credit/` محذوف ولا توجد أي مراجع له في المستودع.
3. لا توجد دوال `return nil` صامتة (`no-op`) في `internal/modules/credit`.
4. `go vet ./...` و`go test -race ./...` ينجحان.
