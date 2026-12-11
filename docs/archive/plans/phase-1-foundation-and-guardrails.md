# المرحلة 1: تأسيس مشروع Go وحواجز المعمارية (`Phase 1`)

> **المرجع الرئيسي:** [IMPLEMENTATION_PLAN_V1.md](../../IMPLEMENTATION_PLAN_V1.md)  
> **الهدف:** بناء الهيكل التنفيذي للـ Modular Monolith بلغة Go مع حماية الحدود آليًا قبل كتابة أي منطق تجاري.  
> **شروط الدخول:** إغلاق مهام المرحلة 0 الأساسية.

---

## الخطوة 1.1: تهيئة `go.mod` وإعدادات المشروع

1. تشغيل `go mod init github.com/osmai4603-collab/sales_backend` (أو المسار المعتمد للمستودع).
2. إضافة التبعيات الأساسية المطابقة لمنصة المحاسبة:
   - `github.com/jackc/pgx/v5`
   - `github.com/shopspring/decimal`
   - `github.com/google/uuid`
   - `golang.org/x/tools` (للاختبارات المعمارية عبر `go/packages`).
3. إنشاء `.gitignore`, `Makefile`, و`configs/` (نموذج إعدادات البيئة عبر متغيرات البيئة فقط دون أسرار).

---

## الخطوة 1.2: بناء البنية التحتية المشتركة (`internal/platform/`)

1. **`internal/platform/db`:**
   - تهيئة `pgxpool.Pool` مع مهلات الاتصال وصحة المجمع.
   - تعريف واجهات `UnitOfWork` و`Tx` الصريحة (**يُمنع تمرير `pgx.Tx` عبر `context.Context`**):

     ```go
     type Tx interface {
         // تغليف عمليات التنفيذ أو تمرير المعاملة للمستودعات صراحةً
     }
     type UnitOfWork interface {
         WithinTx(ctx context.Context, fn func(tx Tx) error) error
     }
     ```

2. **`internal/platform/eventbus`:**
   - ناقل أحداث داخلي صريح (`PublishWithinTx(ctx, tx, events...)`) يعمل داخل نفس المعاملة لتسجيل `integration_outbox` و`sales_report_projections` بذرية كاملة.
3. **`internal/platform/server`:**
   - إعداد خادم `net/http` وفق دورة حياة الخادم الكاملة:
     - `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`.
     - مسارات الصحة: `GET /healthz` (Liveness) و`GET /readyz` (Readiness يفحص اتصال PostgreSQL).
     - إيقاف رشيق (`Graceful Shutdown`) عند استلام `SIGINT`/`SIGTERM` مع `DrainDelay` ومهلة إغلاق.
4. **`internal/platform/clock` و`internal/platform/money`:**
   - واجهة `Clock` (`Now() time.Time`) لتسهيل الاختبارات الحتمية لانتهاء الصلاحية (`quotations`, `credit`).
   - دوال مساعدة لـ `shopspring/decimal` (التقريب، التحقق من عدم وجود قيم سالبة، مقارنة المجاميع).

---

## الخطوة 1.3: إنشاء هيكل الوحدات الـ 14 (`internal/modules/`)

1. إنشاء المجلدات الـ 14 تحت `internal/modules/`:
   - `customers`, `catalog`, `pricing`, `quotations`, `credit`, `orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `integration`, `sales_reporting`, `audit`, `security`.
2. داخل كل وحدة:
   - إنشاء `doc.go` يحدد المالك، التصنيف، والغرض.
   - إنشاء مجلد `internal/` داخل الوحدة لتفعيل الحماية الصارمة من مترجم Go.
   - للوحدات المعقدة (`pricing`, `quotations`, `credit`, `orders`, `fulfillment`, `invoicing`, `payments`, `returns`): إنشاء `internal/{domain,application,adapters}`.
   - للوحدات البسيطة (`customers`, `catalog`): إنشاء `internal/{service,postgres}`.
   - لوحدة `integration`: إنشاء `internal/{acl,outbox,client,reconciler}`.
   - لوحدة `sales_reporting`: إنشاء `internal/{projections,queries}`.
   - لوحدتي `audit` و`security`: إنشاء `internal/postgres` و`internal/{rbac,sod,auth}` على التوالي.

---

## الخطوة 1.4: إنشاء نقاط التشغيل (`cmd/`)

1. `cmd/api/main.go`: تحميل الإعدادات، تهيئة `pgxpool`، ربط الوحدات، تشغيل خادم HTTP مع `Graceful Shutdown`.
2. `cmd/worker/main.go`: تشغيل عمال الخلفية (`Outbox Publisher`, `Status Poller`, `Credit Sync`, `Projections`) مع إيقاف رشيق عبر `context.Context`.
3. `cmd/admin/main.go`: هيكل CLI لأوامر الهجرة (`migrate`) والمصالحة وإعادة تشغيل `DLQ`.
4. استخدام مهارة go-server-lifecycle

---

## الخطوة 1.5: كتابة اختبارات المعمارية الآلية (`tests/architecture/boundaries_test.go`)

1. استخدام `golang.org/x/tools/go/packages` لفحص جميع حزم `internal/modules/...`.
2. تطبيق القواعد الآلية التالية (أي خرق يُفشل الاختبار):
   - **قاعدة 1 (DAG):** التأكد من مطابقة كل استيراد لمصفوفة الاعتماديات المسموح بها في `MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md`.
   - **قاعدة 2 (Domain Purity):** منع استيراد `github.com/jackc/pgx/v5`, `database/sql`, أو `net/http` داخل أي حزمة مسارها يحتوي `/internal/domain`.
   - **قاعدة 3 (Sink Isolation):** منع أي وحدة تجارية من استيراد `integration` أو `sales_reporting`.
   - **قاعدة 4 (Cross-Cutting Leaf):** منع `security` و`audit` من استيراد أي وحدة تجارية.

---

## التحقق ومعايير الخروج (Exit Criteria)

- [x] `go build ./cmd/...` ينجح دون أخطاء.
- [x] `go test -race ./tests/architecture/...` يمر بنسبة 100%.
- [x] `go vet ./...` يمر بلا تحذيرات.
