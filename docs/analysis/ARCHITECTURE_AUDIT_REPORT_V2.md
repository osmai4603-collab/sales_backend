# تقرير التدقيق المعماري المستقل — `sales_backend` (المراجعة المحدثة)

> **المشروع / المستودع:** `sales_backend` (`github.com/osmai4603-collab/sales_backend`)  
> **المراجعة / الـ Commit:** `008d479` (الفرع `main`)  
> **تاريخ المراجعة:** 2026-12-09  
> **الدور النشط:** Independent Software Architecture Auditor (مهندس برمجيات معماري مستقل)  
> **النطاق:** النظام كاملًا (`cmd/`, `internal/`, `integration/`, `configs/`, `migrations/`, `tests/`, `docs/`, `.github/workflows/`)  
> **وضع المراجعة:** Audit-only (فحص ثابت للقراءة فقط دون تعديل الكود)  
> **خط الأساس المرجعي (Baseline):** المراجعة `9000b0c` بتاريخ `2026-12-09` في [ARCHITECTURE_AUDIT_REPORT.md](./ARCHITECTURE_AUDIT_REPORT.md)

---

## 1. التقييم التنفيذي (Executive Assessment)

- **التقييم العام:** حقق `sales_backend` قفزة معمارية ملموسة بين خط الأساس (`9000b0c`) والمراجعة الحالية (`008d479`). فقد أُغلقت جميع خروقات استيراد الحزم الـ 9 ومخالفات ملكية الجداول الـ 48 في الكود، وباتت بوابة اللياقة المعمارية (`tests/architecture/boundaries_test.go`) و`go vet ./...` تجتازان بنجاح، كما رُبطت طبقة الأمان بـ PostgreSQL RBAC وفُعّلت ضوابط دورة حياة `cmd/worker` وحماية `/metrics`. ومع ذلك، لا يزال النظام يحتفظ ببعض بقايا المرحلة الانتقالية التي تمنع اعتباره خاليًا تمامًا من الديون المعمارية: أبرزها استخدام معاملات `readers ...any` غير المقيدة بالنوع في منشئات 6 وحدات، ووجود منطق SQL في جذور حزم `customers` و`catalog` و`orders/events.go`، وبقاء تطبيقات `in-memory` موازية في الجذر، والاعتماد على متغير عام (`Global Singleton`) في `security`.
- **المعمارية الملاحظة فعليًا (Evidence-Based):** **Go Modular Monolith with Selective Hexagonal/DDD & Shared-Database Referential Integrity** — تطبيق أحادي مقسم فعليًا إلى 14 وحدة معزولة برمجيًا على مستوى حزم Go (`internal/modules/*`)، مع تطبيق نمط **Ports & Adapters + Tactical DDD** في 7 وحدات (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, `credit`)، ونمط **Layered** في `customers` و`catalog`، ونمط **ACL + Transactional Outbox** في `integration`، ونمط **CQRS-lite / Read Model** في `sales_reporting`، مع فصل تشغيلي إلى `cmd/api`, `cmd/worker`, `cmd/admin`, `cmd/migrate`.
- **إحصاءات النتائج الحالية المفتوحة حسب الخطورة:**
  - **Critical (حرج):** 0 (أُغلق `ARCH-001` وتم التحقق منه)
  - **High (عالي):** 0 (أُغلقت `ARCH-002`, `ARCH-004`, وجوهر `ARCH-003`/`ARCH-010`)
  - **Medium (متوسط):** 2 (`ARCH-011`, `ARCH-012`)
  - **Low (منخفض):** 1 (`ARCH-013`)
  - **Informational (معلوماتي):** 1 (`ARCH-014`)
- **حالة نتائج خط الأساس (`9000b0c`):**
  - **Verified (تم التحقق من إغلاقها):** `ARCH-001`, `ARCH-002`, `ARCH-004`, `ARCH-005`, `ARCH-006`, `ARCH-008`
  - **Fixed جزئيًا / أُعيد تصنيف المتبقي:** `ARCH-003` ← متبقيه موثق في `ARCH-011`؛ `ARCH-007` ← متبقيه موثق في `ARCH-012`؛ `ARCH-010` ← تحسن جوهريًا وبقي أثره المحدود في `integration/` الفارغ وتوثيق جاهزية المرحلة 6.
- **أعلى المخاطر والقرارات المطلوبة حاليًا:**
  1. **غياب التحقق من الأنواع في تجميع الاعتماديات (`ARCH-012`):** تمرير `readers ...any` في منشئات 6 وحدات قد يسمح بإغفال أو تمرير اعتمادية خاطئة بصمت وقت الترجمة.
  2. **تضخم جذور الوحدات بالـ SQL والـ In-Memory (`ARCH-011`):** وجود 409 سطرًا في `customers.go` و344 سطرًا في `catalog.go` يضعف توحيد التغليف، كما أن `orders.NewOrderService()` في الذاكرة يتجاوز قواعد الخصم والائتمان.
  3. **عدم التحقق من الاختبارات الحية ضد PostgreSQL:** لم تُشغّل اختبارات التزامن والقبول (`tests/integration/`, `postgres_*_test.go`) في بيئة التدقيق الآمن لعدم توفر قاعدة بيانات حية.
- **قيود النطاق والتنفيذ الآمن:** المراجعة تمت بوضع القراءة فقط (`Audit-only`)؛ نُفّذت فحوصات Go الثابتة (`go vet ./...`, `go test -v ./tests/architecture/...`, `go list -json`) دون تشغيل حاويات Docker أو قواعد بيانات أو تعديل أي ملف مصدر.

---

## 2. أهداف النظام وسمات الجودة (System Goals and Quality Attributes)

- **الغرض والقدرات الحرجة:** نظام خلفي لإدارة دورة المبيعات الكاملة (**Order-to-Cash**: العملاء، الكتالوج، التسعير، عروض الأسعار، الائتمان، أوامر البيع، التسليم، الفوترة، التحصيل، المرتجعات، والتقارير التشغيلية) يعمل كقطاع خارجي مستقل (`External Sector`) متكامل مع النظام المحاسبي `accountant_integration`.
- **المستخدمون والجهات الخارجية:** مندوبو المبيعات، مدراء المبيعات، محاسبو المبيعات، أمناء الصندوق، مدققو المبيعات، مشغلو التكامل، ومدراء النظام، إضافة إلى خدمة `accountant_integration` عبر HTTP.
- **القيود وبيئة التشغيل:** لغة Go (`1.26.3`)، قاعدة بيانات PostgreSQL 16 (`pgx/v5`)، حسابات مالية دقيقة (`shopspring/decimal`)، وفصل تنفيذي إلى `cmd/api`, `cmd/worker`, `cmd/admin`, `cmd/migrate` (مع `cmd/accountant-mock` للاختبار المحلي).

| سمة الجودة / الهدف | الحالة | المصدر | السيناريو / معيار الاستجابة | الدعم المعماري / الدليل | الفجوة أو المقايضة | الثقة |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Modifiability & Modularity** (عزل الوحدات) | Explicit | `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md` | كل وحدة تملك جداولها وحزمها الداخلية، وتجتاز `boundaries_test.go` | `internal/` داخل الوحدات + نجاح `TestModuleBoundaries` و`TestTableOwnershipContainment` | وجود SQL في جذور `customers`/`catalog` (`ARCH-011`) ومفاتيح أجنبية عابرة في PostgreSQL (`ARCH-014`) | High |
| **Data Integrity & Financial Accuracy** | Explicit | `SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md` | حفظ المستندات والالتزام المالي بدقة عشرية وذرية (`UnitOfWork`) | `shopspring/decimal`, `db.UnitOfWork`, `OutboxEventBus.PublishWithinTx` | مسار `in-memory` في `orders.go` لا يطبق نفس قيود الائتمان والتسعير (`ARCH-011`) | High |
| **Availability & Decoupling from Accounting** | Explicit | `SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md` | استمرار العمليات التجارية محليًا عند تعطل المحاسبة | `integration_outbox` + `reconciler.Run` + `DLQ` + `Reconcile` | تغطية الـ 9 أحداث في `acl.go` جاهزة، لكن الجاهزية التشغيلية تتطلب تحقق Docker الحي | High |
| **Security & Tenant Isolation** | Explicit | `docs/analysis/14-security.md`, `migrations/0001` | فرض `tenant_id`/`company_id`، `RBAC` من DB، `SoD`، وصلاحية `JWT` | `securitypostgres.NewCachedPermissionResolver` (`30s` TTL)، `JWTClaimsWithOptions` (`exp`, `iss`, `aud`)، حماية `/metrics`، وحقن `Authorizer` صراحةً | — | High |
| **Observability & Operability** | Inferred | `platform/server`, `cmd/worker`, `Makefile` | توفر `/healthz`, `/readyz`, `/metrics`, وإغلاق آمن متدرج | `DrainDelay` + `ShutdownTimeout` في `api`؛ `runWorker` + `sync.WaitGroup` + `WORKER_HEALTH_ADDR` في `worker` | لا توجد قيود زمنية مقاسة (SLOs) موثقة في المستودع | High |

---

## 3. مصفوفة تغطية المستودع (Repository Coverage Matrix)

| المنطقة | النطاق المتوقع | الحالة | الأدلة المفحوصة | الاستثناءات / الفجوات | السبب / القيود |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Entry Points & Composition Roots** | `cmd/api`, `cmd/worker`, `cmd/admin`, `cmd/migrate` | `Inspected` | `cmd/api/main.go`, `cmd/worker/main.go`, `lifecycle.go`, `credit_sync.go`, `cmd/admin/main.go` | `cmd/accountant-mock` فُحص وجوده عبر `Dockerfile` و`docker-compose.phase6.yml` | أداة محاكاة اختبارية خارج المسار الإنتاجي |
| **Core & Supporting Modules (14)** | `internal/modules/*` (66 حزمة Go) | `Inspected` | `go list -json`, جذور الوحدات، `security`, `credit`, `orders`, `fulfillment`, `invoicing`, `integration`, `sales_reporting`, `customers`, `catalog` | تفاصيل سطور بعض اختبارات الوحدات الداخلية | الفحص الثابت و`boundaries_test.go` غطيا جميع الحزم الـ 66 |
| **Transport, Platform & Configs** | `internal/transport/httpapi/*`, `internal/platform/*`, `configs/*` | `Inspected` | `routes.go`, `errors.go`, `middleware/security.go`, `server.go`, `eventbus.go`, `config.go` | `migrate/*.go`, `clock.go`, `money.go` فُحصت جزئيًا | كافية لتأكيد دورة الحياة والأخطاء والأمان |
| **Database Migrations** | `migrations/0001`–`0016` | `Inspected` | فحص `CREATE TABLE` (عبر `boundaries_test.go`) وفحص `REFERENCES` في جميع ملفات `.sql` | محتوى الـ Triggers/Indexes التفصيلي | — |
| **Architecture & CI Gates** | `tests/architecture/*`, `.github/workflows/*`, `Makefile` | `Inspected` | `boundaries_test.go` (كاملًا)، `phase6.yml`, `Makefile`, `Dockerfile` | `tests/integration/acceptance_test.go` و`postgres_*_test.go` | `Not run` لعدم توفر خادم PostgreSQL معزول في بيئة التدقيق الآمن |
| **Documentation & Prior Analyses** | `docs/*.md`, `docs/analysis/*.md`, `docs/reports/*` | `Inspected` | `ARCHITECTURE_AUDIT_REPORT.md`, `MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md`, `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md`, `SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md`, `PHASE6_RELEASE_READINESS.md` | مراجعة سطرية لكل ملفات `01`–`14` | رُوجعت الوثائق المرجعية وتقارير التدقيق والتحليل الكلية |

> **ملاحظة التغطية:** التغطية ليست درجة جودة، ولا تُختزل في نسبة مئوية واحدة لعدم تجانس وحدات القياس.

---

## 4. خريطة النظام والمعمارية (System and Architecture Map)

- **نقاط الدخول والوحدات التشغيلية:**
  - `cmd/api`: خادم HTTP (`internal/platform/server`) يركب 11 اعتمادية عبر `httpapi.RegisterRoutes`، ويستخدم `eventbus.OutboxEventBus` لتنفيذ المستمعات داخل نفس المعاملة (`Tx`)، ويربط `securitypostgres.NewCachedPermissionResolver` مع JWT (`HS256` + `exp` + `iat` + `iss`/`aud` اختياريين).
  - `cmd/worker`: عامل خلفي يستخدم `runWorker` (`sync.WaitGroup` + مهلة إغلاق `defaultShutdownTimeout = 30s`) لتشغيل 3 حلقات متزامنة: `integration.RunWorker` (نشر `integration_outbox` واستطلاع الحالة)، `sales_reporting.RunProjectionWorker`، و`creditSyncLoop`، مع خادم صحة اختياري (`WORKER_HEALTH_ADDR`).
  - `cmd/admin` و`cmd/migrate`: أدوات CLI لتشغيل الهجرات (`migrations/0001`–`0016`) وإعادة تشغيل أحداث `reconcile` و`dlq-replay`.
- **تخزين البيانات وملكيتها:** قاعدة بيانات PostgreSQL 16 واحدة (`pgxpool`) تحوي 41 جدولًا موزعة على 14 وحدة في `tableOwners` داخل `boundaries_test.go`. لا توجد أي استعلامات SQL عابرة للوحدات في طبقة التطبيق، بينما تستعمل `sales_reporting/internal/queries/reports.go` جدولها الخاص (`sales_report_projections`) فقط بنمط CQRS-lite.
- **التكامل الخارجي:** التواصل مع `accountant_integration` عبر `POST /v1/inbound/sales/events` و`GET /v1/inbound/sales/events/{event_id}` (داخل `integration/internal/reconciler`) وعبر `GET /v1/outbound/customers/{customer_ref}/exposure` (في `cmd/worker/credit_sync.go`).
- **نموذج الرسم البياني للاعتماديات (Dependency Graph Contract):**
  - **المستوى:** Module-to-Module (`internal/modules/<module>`).
  - **الاتجاه:** `consumer -> dependency` (استيراد Go المباشر عند الترجمة عبر `go list -json`).
  - **الدلالة:** حواف الاستيراد الثابت المباشر المجمعة من الحزم الفرعية الـ 66 لكل وحدة، مع استبعاد الاستيراد الذاتي وحزم `platform` والمكتبات الخارجية.

```mermaid
flowchart LR
    subgraph CompileTime_DAG ["الاعتماديات البرمجية الفعلية في Go (008d479) — DAG نظيف"]
        customers --> security
        catalog --> security
        pricing --> catalog
        pricing --> security
        quotations --> security
        orders --> customers
        orders --> catalog
        pricing -. "Public Reader" .-> catalog
        orders --> pricing
        orders --> credit
        orders --> security
        orders --> audit
        fulfillment --> orders
        fulfillment --> security
        fulfillment --> audit
        invoicing --> orders
        invoicing --> customers
        invoicing --> security
        invoicing --> audit
        payments --> invoicing
        payments --> customers
        payments --> security
        payments --> audit
        returns --> orders
        returns --> fulfillment
        returns --> invoicing
        returns --> security
        returns --> audit
    end

    subgraph Sinks ["وحدات المصب المعزولة (Ca=0, Ce=0)"]
        integration["integration (ACL + Outbox + Reconciler)"]
        sales_reporting["sales_reporting (Projections + Queries)"]
    end
```

- **الروابط الديناميكية / وقت التشغيل (`EventBus` داخل المعاملة):** تشترك `integration.RegisterOutboxSubscriber`, `orders.RegisterEventListeners`, `invoicing.RegisterReturnApprovalHandler`, و`sales_reporting.RegisterProjectionHandlers` في `eventbus.OutboxEventBus` وتُنفّذ متزامنة داخل نفس `db.Tx` في `PublishWithinTx` (`internal/platform/eventbus/eventbus.go:52-92`).

---

## 5. نقاط القوة المعمارية المثبتة (Demonstrated Architecture Strengths)

| نقطة القوة | الدليل الفعلي | القيمة العملية / سمة الجودة المدعومة |
| :--- | :--- | :--- |
| **التزام فعلي بـ DAG وحدود ملكية الجداول** | نجاح `TestModuleBoundaries` و`TestTableOwnershipContainment` و`TestReaderImplementationsAreInPostgresAdapters` على `008d479` | إمكانية تعديل مخطط أو بنية وحدة دون كسر استعلامات وحدة أخرى |
| **نقاء طبقة `domain/` في الوحدات السبع الأساسية** | `go list -json` و`isStrictDomainPackage` يؤكدان خلو `internal/domain` من `pgx` و`net/http` و`os` و`internal/platform` | قابلية اختبار قواعد العمل وآلات الحالات بمعزل تام عن البنية التحتية |
| **عزل `integration` و`sales_reporting` كـ Sinks حقيقية** | `Ca = 0, Ce = 0` لكلٍ منهما؛ `integration` لا تستوردها أي وحدة تجارية، و`sales_reporting` تقرأ من `sales_report_projections` فقط | فصل تام بين لغة المبيعات وعقد المحاسبة (`acl.go`)، وفصل التقارير عن جداول المعاملات |
| **Transactional Outbox + Reconciliation + DLQ** | `OutboxEventBus.PublishWithinTx` + `integration_outbox` + `cmd/worker` + `cmd/admin` (`reconcile`, `dlq-replay`) | ضمان ذرية حفظ المستند والحدث المحاسبي دون ربط توفر المبيعات بتوفر المحاسبة |
| **أمان DB-Backed RBAC وحماية النقل** | `securitypostgres.NewCachedPermissionResolver`، `JWTClaimsWithOptions` (`exp`, `iat`, `iss`, `aud`)، حماية `/metrics` بـ `integration.read` | تقليل مخاطر الصلاحيات الثابتة في الذاكرة وكشف مقاييس الطابور |
| **دورة حياة تشغيل وإغلاق منضبطة** | `platform/server.go` (`DrainDelay` + `ShutdownTimeout`) و`cmd/worker/lifecycle.go` (`sync.WaitGroup` + مهلة إغلاق) | منع قطع الطلبات أو مهام Outbox في منتصف التنفيذ أثناء إعادة التشغيل |

---

## 6. المقاييس المعمارية وخط الأساس (Architecture Metrics and Baseline / Trends)

- **سؤال القياس:** كيف تغيّرت درجة الترابط الفعلي (`Ca` / `Ce` / `Instability`) بين الوحدات الـ 14 على مستوى استيراد Go مقارنةً بخط الأساس (`9000b0c`)، وهل اختفت حالات الشذوذ المعماري؟
- **الطريقة والأداة:** `go list -json ./internal/modules/...` (Go `1.26.3`) مع تحليل عبر Python على المراجعة `008d479` بتاريخ `2026-12-09`.
- **خط الأساس المقارن:** `9000b0c` (`2026-12-09`) — متطابق في وحدة التحليل (Module-to-Module)، ونموذج الرسم البياني (`consumer -> dependency`)، والأداة (`go list -json`).

| الوحدة (`internal/modules/*`) | الحزم | `Ca` (`008d479`) | `Ca` (خط الأساس) | `Ce` (`008d479`) | `I = Ce/(Ca+Ce)` | الاعتماديات الصادرة (`008d479`) | التفسير والمقارنة مع خط الأساس |
| :--- | :---: | :---: | :---: | :---: | :---: | :--- | :--- |
| `security` | 6 | 9 | 9 | 0 | `0.00` | `[]` | مستقر — وحدة أفقية مستقرة |
| `audit` | 2 | 5 | 5 | 0 | `0.00` | `[]` | مستقر — وحدة أفقية مستقرة |
| `integration` | 5 | **0** | 2 | 0 | `N/A` | `[]` | **تحسن حرج:** تحول إلى Sink معزول (`Ca: 2 -> 0`) |
| `credit` | 6 | 1 | 1 | 0 | `0.00` | `[]` | مستقر — مستورد من `orders` |
| `customers` | 3 | **3** | 0 | 1 | `0.25` | `security` | **تحسن:** استُبدلت استعلامات SQL باستيراد `Public Reader` |
| `catalog` | 3 | **2** | 0 | 1 | `0.33` | `security` | **تحسن:** استُبدلت استعلامات SQL باستيراد `Public Reader` |
| `pricing` | 6 | **1** | 0 | 2 | `0.67` | `catalog, security` | **تحسن:** تستورده `orders` وتستورد `catalog` |
| `orders` | 5 | **3** | 0 | 6 | `0.67` | `audit, catalog, credit, customers, pricing, security` | **تحسن:** تستورده `fulfillment, invoicing, returns` عبر `OrderReader` |
| `fulfillment` | 6 | **1** | 0 | 3 | `0.75` | `audit, orders, security` | **تحسن:** أزيل استيراد `integration` وتستوردها `returns` |
| `invoicing` | 6 | **2** | 0 | 4 | `0.67` | `audit, customers, orders, security` | **تحسن:** أزيل استيراد `integration` وتستوردها `payments, returns` |
| `payments` | 5 | 0 | 0 | 4 | `1.00` | `audit, customers, invoicing, security` | **تحسن:** تستورد `customers, invoicing` بدل SQL المباشر |
| `returns` | 5 | 0 | 0 | 5 | `1.00` | `audit, fulfillment, invoicing, orders, security` | **تحسن:** تستورد `orders, fulfillment, invoicing` بدل SQL المباشر |
| `quotations` | 5 | 0 | 0 | 1 | `1.00` | `security` | مستقر — لم تُربط بعد مع `orders` برمجيًا |
| `sales_reporting` | 3 | 0 | 0 | 0 | `N/A` | `[]` | مستقر — وحدة قراءة معزولة (`Sink`) |

> **القيود:** تقيس هذه المقاييس حواف استيراد Go بين الوحدات الـ 14 (إجمالي 66 حزمة) فقط؛ ولا تقيس المفاتيح الأجنبية في PostgreSQL (`ARCH-014`) أو الترابط عبر `EventBus`.

---

## 7. النتائج التفصيلية (Findings)

### سجل إغلاق نتائج خط الأساس (`9000b0c` ← `008d479`)

| المعرف | الوصف المختصر | الحالة في `008d479` | دليل التحقق |
| :--- | :--- | :---: | :--- |
| `ARCH-001` | خروقات ملكية الجداول (48 خرقًا) | `Verified` | نجاح `TestTableOwnershipContainment` و`TestReaderImplementationsAreInPostgresAdapters` |
| `ARCH-002` | استيراد `fulfillment`/`invoicing` لـ `integration` | `Verified` | `integration` أصبحت `Ca=0` ونجاح `TestModuleBoundaries` |
| `ARCH-004` | RBAC ثابت في الذاكرة، أولوية الأدوار، JWT، `WEBHOOK_SECRET` | `Verified` | `cmd/api/main.go:51`, `security.go:96`, `middleware/security.go:40-50`, `configs/config.go:47-48` |
| `ARCH-005` | `WaitGroup` و`/healthz` في `worker`، حماية `/metrics`، `clock`، `acl` | `Verified` | `cmd/worker/main.go:64-97`, `lifecycle.go`, `httpapi/routes.go:57`, `acl.go:80-90` |
| `ARCH-006` | فشل `boundaries_test.go` وخطأ CTEs | `Verified` | `go test -v ./tests/architecture/...` (4/4 `PASS`) |
| `ARCH-008` | ترجمة أخطاء المجال في `httpapi/errors.go` | `Verified` | إضافة `mapDomainError` في `internal/transport/httpapi/errors.go:82` |
| `ARCH-003` | ازدواجية `in-memory` وتضخم الجذور (جزئي) | `Reclassified -> ARCH-011` | أُزيل `internal/credit` والـ stubs، وبقي SQL الجذر و`in-memory` |
| `ARCH-007` | `pgxpool` في `httpapi` و`doc.go` التنفيذية و`...any` (جزئي) | `Reclassified -> ARCH-012` | نُظّفت `doc.go` و`httpapi`، وبقي `readers ...any` |
| `ARCH-010` | انحراف التوثيق والكود (جزئي) | `Improved / Minor Residual` | اكتملت حزم الوحدات، وبقي مجلد `integration/` الفارغ في الجذر |

---

### ARCH-011 — استمرار منطق SQL في جذور `customers`/`catalog`/`orders` وبقاء مسارات `in-memory` غير متكافئة

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** Medium
- **الثقة (Confidence):** High — مستند إلى فحص ملفات الجذر مباشرة.
- **حالة دورة الحياة:** Open (امتداد متبقي من `ARCH-003`)
- **الاحتمالية (Likelihood):** 3/5 (أفق: دورة الصيانة والاختبار القادمة)
- **الأثر (Impact):** 3/5 — يبقي تفاوتًا في بنية التغليف بين الوحدات ويسمح باختلاف سلوك اختبارات `in-memory` عن Postgres.
- **مؤشر المخاطر (Risk Index):** `9 / 25` (نطاق متوسط `Medium`)
- **نطاق الانفجار (Blast Radius):** `customers`, `catalog`, `orders` (والمستهلكون عبر واجهاتها).
- **جهد المعالجة:** M — نقل تنفيذ SQL إلى `internal/adapters/postgres/` وحصر `in-memory` على مستودعات الاختبار خلف الـ Ports.
- **حالة التحقق:** Static evidence only.
- **المكونات المتأثرة:** `internal/modules/customers/customers.go`, `internal/modules/catalog/catalog.go`, `internal/modules/orders/orders.go`, `internal/modules/orders/events.go`.
- **السمة / الحدود المتأثرة:** Encapsulation, Layering Consistency, Testability.
- **الحالة المرصودة:**
  1. `internal/modules/customers/customers.go` (409 سطرًا) و`internal/modules/catalog/catalog.go` (344 سطرًا) يحتويان تنفيذ Postgres SQL كاملًا في حزمة الجذر العامة، ويتجاوزان `isForbiddenModuleRootImport` في `boundaries_test.go` فقط لأنهما يستوردان `db.UnitOfWork` بدل `pgxpool`.
  2. `internal/modules/orders/events.go` (168 سطرًا) ينفذ استعلامات `UPDATE` SQL مباشرة في حزمة الجذر.
  3. `internal/modules/orders/orders.go:82-116` لا يزال يحتفظ بـ `orderService` في الذاكرة يثبت `MaximumDiscountPct: 100` ويتجاوز فحص الائتمان والتسعير والتدقيق.
- **الأدلة المضادة المفحوصة:** في `customers` و`catalog` يُبرر نمط `Pragmatic Layered` تبسيط الطبقات مقارنة بـ DDD، لكن وضع كود SQL داخل الجذر العام بدل `internal/adapters/postgres/` يخالف قاعدة `Encapsulation` المعلنة في `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md:47`.
- **السيناريو والأثر:** عند تعديل معالجة `OrderConfirmed` أو إضافة تحقق جديد في Postgres، قد تنجح اختبارات تعتمد على `NewOrderService()` في الذاكرة رغم اختلاف قواعد الخصم أو غياب التحقق من الائتمان.
- **التوصية:** نقل `postgresCustomerFacade`, `postgresCatalogService`, ومعالجات SQL في `orders/events.go` إلى `internal/adapters/postgres/` داخل كل وحدة، وتوحيد اختبارات الوحدة عبر مستودعات وهمية (`InMemoryRepository`) خلف الـ Ports.
- **معايير التحقق:** خلو جميع جذور `internal/modules/*/*.go` من استعلامات SQL المباشرة، واجتياز `go test ./tests/architecture/...` بعد توسيع الفحص ليشمل منع استعلامات SQL في حزم الجذر.

---

### ARCH-012 — ضعف أمان الأنواع عند تركيب الاعتماديات عبر `readers ...any` في 6 وحدات

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** Medium
- **الثقة (Confidence):** High — مدعوم بنتائج البحث عبر الكود وفحص المنشئات.
- **حالة دورة الحياة:** Open (امتداد متبقي من `ARCH-007`)
- **الاحتمالية (Likelihood):** 3/5 (أفق: عند إضافة أو تعديل قارئ وحدة جديدة في `cmd/api/main.go`)
- **الأثر (Impact):** 3/5 — تمرير اعتمادية بنوع خاطئ أو نسيانها لا يكتشفه المترجم، بل يسقط صامتًا للـ fallback الافتراضي أو يفشل وقت التشغيل.
- **مؤشر المخاطر (Risk Index):** `9 / 25` (نطاق متوسط `Medium`)
- **نطاق الانفجار (Blast Radius):** `orders`, `pricing`, `fulfillment`, `invoicing`, `payments`, `returns`, `cmd/api/main.go`.
- **جهد المعالجة:** S — استبدال `readers ...any` بمعاملات مكتوبة الأنواع (`Typed Parameters`) أو `Deps struct`.
- **حالة التحقق:** Static evidence only.
- **الحالة المرصودة:** منشئات 6 وحدات أساسية (`NewPostgresOrderService`, `NewPostgresOrderReader`, `NewPostgresPricingEngine`, `NewPostgresFulfillmentService`, `NewPostgresInvoicingService`, `NewPostgresPaymentService`, `NewPostgresReturnsService`) تقبل `readers ...any` وتستخرج الواجهات بـ `type switch` في `internal/adapters/postgres/service.go` (مثل `fulfillment/internal/adapters/postgres/service.go:33-42`).
- **الأدلة المضادة المفحوصة:** استخدام `...any` يبدو خيارًا مقصودًا للحفاظ على توافق التوقيعات أثناء إعادة هيكلة `ARCH-001` دون كسر نداءات الاختبارات القديمة.
- **السيناريو والأثر:** إذا مرّر مطور قارئًا خاطئًا أو نسي تمرير `creditReader` في نقطة تركيب جديدة، فلن يصدر خطأ ترجمة، بل قد يستخدم الخدمة قارئًا افتراضيًا بلا حقن صريح.
- **التوصية:** استبدال `readers ...any` في الجذور ومحولات Postgres بهيكل `Dependencies` أو معاملات صريحة الأنواع.
- **معايير التحقق:** خلو منشئات `internal/modules/*` من `...any` واجتياز `go build ./...` و`go vet ./...`.

---

### ARCH-013 — الاعتماد على متغير عام في `security` وبقاء مجلد `integration/` فارغًا في جذر المستودع

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** Low
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Resolved
- **الاحتمالية (Likelihood):** 2/5
- **الأثر (Impact):** 2/5 — صعوبة تشغيل اختبارات متوازية تغيّر `defaultResolver`، وإرباك بسيط للمطورين الجدد بسبب مجلد فارغ.
- **مؤشر المخاطر (Risk Index):** `4 / 25` (نطاق منخفض `Low`)
- **الحالة عند التدقيق:**
  1. `internal/modules/security/security.go:53-78` يعتمد على `defaultResolver` كـ Global Singleton يُضبط عبر `SetDefaultAuthorizerResolver` في `cmd/api/main.go:51`، وتستدعي `httpapi/middleware/security.go:21` و`invoicing` و`orders` الدالة `security.NewAuthorizer()` مباشرة داخل الطلبات.
  2. المجلد `integration/` في جذر المستودع لا يحتوي أي ملفات Go (بقايا هيكلية).
- **المعالجة:** أزيل `defaultResolver` و`SetDefaultAuthorizerResolver`؛ يُنشأ محلل الصلاحيات مرة واحدة في `cmd/api/main.go` ويُمرر عبر `RouteDependencies` ومنشئات خدمتي `orders` و`invoicing`. كما حُذف مجلد الجذر `integration/` وحدّثت اختبارات الحدود للإشارة إلى وحدات `internal/modules/integration`.
- **التحقق:** لا توجد استدعاءات إنتاجية لـ `SetDefaultAuthorizerResolver`، ولا يوجد مجلد `integration/` في الجذر، ونجاح `go test ./...`.

---

### ARCH-014 — مفاتيح أجنبية عابرة للوحدات في مخطط PostgreSQL (مقايضة Modular Monolith)

- **تصنيف الدليل:** Informational
- **الخطورة (Severity):** Informational
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Mitigated / Accepted Architectural Trade-off
- **الاحتمالية / الأثر:** `Not scored` — ملاحظة بنيوية موثقة.
- **الحالة المرصودة:** ملفات الهجرة (`migrations/0004` إلى `0011`) تعرف قيود `REFERENCES` بين جداول مملوكة لوحدات مختلفة (مثل `credit_limits.customer_id -> customers(id)`، `deliveries.order_id -> sales_orders(id)`، `payment_allocations.invoice_id -> sales_invoices(id)`).
- **التحليل:** في نمط **Modular Monolith** بقاعدة بيانات PostgreSQL واحدة، تُعد هذه القيود مقايضة واعية ومفيدة لأنها تمنع البيانات اليتيمة (Orphan Records) على مستوى المحرك، لكنها تعني أن فصل أي وحدة إلى قاعدة بيانات مستقلة مستقبلًا سيتطلب إزالة هذه القيود واستبدالها بتحقق تطبيقي وأحداث تعويضية.
- **المعالجة:** أضيف اختبار معماري صريح يطابق جميع مفاتيح `REFERENCES` العابرة للوحدات الفعلية مقابل سجل قبول موثق. أي ربط جديد غير مسجل يفشل بوابة CI، ويحذف السجل تلقائيًا مددله عند حذف أو إعادة تسمية العلاقة.

---

## 8. تحليل حدود المسؤوليات (Responsibility Boundary Analysis)

- تحسنت حدود المسؤوليات بشكل جوهري مقارنة بخط الأساس:
  - لم تعد `fulfillment` أو `invoicing` تتحمل مسؤولية بناء عقود السلك المحاسبية (`integration` معزولة تمامًا).
  - لم تعد `httpapi.RouteDependencies` تحمل `*pgxpool.Pool` مباشرة لقراءة المقاييس، بل تعتمد على `integration.MetricsReader`.
  - تحول `doc.go` في جميع الوحدات الـ 14 إلى توثيق نقي (سطران لكل ملف).
- التداخل المتبقي محصور في احتواء جذور `customers.go`, `catalog.go`, و`orders/events.go` على تنفيذ SQL بدل عزله في `internal/adapters/postgres/` (`ARCH-011`).

---

## 9. تحليل الترابط والتماسك (Coupling and Cohesion Analysis)

- **الترابط عبر Go Imports:** أصبح الرسم البياني متوافقًا 100% مع اتجاه دورة O2C (`payments -> invoicing -> orders -> pricing -> catalog`) وجميعها تستورد `customers`/`security`/`audit` عند الحاجة دون أي دورة اعتماد (`Cycle-Free DAG`).
- **زوال الترابط المخفي في طبقة التطبيق:** استُبدلت الاستعلامات العابرة للحدود بواجهات `Public Reader` (`CustomerReader`, `CatalogReader`, `PricingReader`, `CreditReader`, `OrderReader`, `DeliveryReader`, `InvoiceReader`).
- **التماسك:** ارتفع تماسك `credit`, `integration`, و`sales_reporting` بشكل واضح بعد إزالة الـ stubs ونقل التنفيذ إلى حزم داخلية متخصصة.

---

## 10. تحليل الاعتماديات والطبقات (Dependency and Layering Analysis)

- **اتجاه الاعتماديات:** سليم بالكامل (`TestModuleBoundaries` ناجح).
- **نقاء الطبقات:** حزم `internal/domain` نقية في جميع الوحدات السبع المطبقة لـ DDD.
- **قيود التغليف والتركيب:** تمرير `readers ...any` (`ARCH-012`) يقلل صرامة العقود عند التركيب، ووجود `customers.go`/`catalog.go` كملفات SQL في الجذر (`ARCH-011`) يترك ثغرة تغليف غير مغطاة بـ `isForbiddenModuleRootImport` لأنها تستخدم `db.UnitOfWork` لا `pgxpool`.

---

## 11. تحليل حدود المجال والبيانات والتكامل (Domain, Data, and Integration Boundary Analysis)

- **ملكية البيانات:** محترمة بالكامل على مستوى استعلامات Go (`TestTableOwnershipContainment` ناجح).
- **CQRS-lite في `sales_reporting`:** تقرأ `sales_reporting/internal/queries/reports.go` من `sales_report_projections` فقط، وتُحدّثه عبر `sales_reporting_outbox` داخل نفس المعاملة، مما يحقق عزلًا حقيقيًا عن جداول المعاملات التشغيلية.
- **حدود التكامل الخارجي (`acl.go`):** يغطي `acl.go:80-90` الآن 9 أسماء أحداث تشمل `OrderConfirmed`, `DeliveryCompleted`, `InvoiceCommercialPosted`, `CreditNoteIssued`, `DebitNoteIssued`, `AdvanceReceived`, `CustomerPaymentRecorded`, `SalesRefundIssued`, `RefundIssued`، مع `OrderingKey` معزول بالمستأجر والشركة.

---

## 12. دورة حياة التشغيل والمعمارية التشغيلية (Runtime Lifecycle and Operational Architecture)

- **`cmd/api`:** يعتمد `configs.Load()` و`platform/server.go` مع `DrainDelay` (`5s` افتراضيًا) و`ShutdownTimeout` (`30s` افتراضيًا) و`ReadHeaderTimeout` (`5s`).
- **`cmd/worker`:** تحسن جذريًا عبر `runWorker` في `lifecycle.go` باستخدام `sync.WaitGroup` ومهلة إغلاق (`WORKER_SHUTDOWN_TIMEOUT`)، ودعم خادم فحص صحة اختياري عبر `WORKER_HEALTH_ADDR`. (ملاحظة طفيفة: يقرأ `cmd/worker` متغيرات البيئة مباشرة عبر `os.Getenv` بدل توحيدها في `configs.Load()`).

---

## 13. الموثوقية والأمن واعتبارات التنفيذ الآمن (Reliability, Security, and Safe-Execution Considerations)

- **تعقيم الأدلة الحساسة:** `Yes` — لم تُنسخ أي أسرار أو كلمات مرور أو بيانات عملاء؛ اقتصر التقرير على ذكر أسماء المتغيرات والملفات.
- **الأوامر المنفذة فعليًا (2026-12-09، بيئة Linux المحلية، وضع القراءة فقط):**
  - `git rev-parse --short HEAD && git branch --show-current`: نجح (`008d479`, `main`).
  - `go version`: نجح (`go1.26.3 linux/amd64`).
  - `go vet ./...`: نجح (exit code `0`).
  - `go test -v ./tests/architecture/...`: نجح (exit code `0` — نجاح جميع الاختبارات الأربعة: `TestModuleBoundaries`, `TestTableOwnershipContainment`, `TestOwnedTableReferenceDetection`, `TestReaderImplementationsAreInPostgresAdapters`).
  - `go list -json ./internal/modules/...`: نجح (حساب مقاييس `Ca`, `Ce`, `Instability` لـ 66 حزمة عبر 14 وحدة).
- **الفحوصات غير المنفذة والسبب:** `go test -race ./...` و`tests/integration/acceptance_test.go` واختبارات `postgres_*_test.go` — `Not run` لعدم توفر خادم PostgreSQL تشغيلي معزول في بيئة التدقيق الآمن.
- **عدم تنفيذ آثار جانبية غير مصرح بها:** `Yes` — لم يُعدّل أي كود برمجي، ولم تُشغّل هجرات أو حاويات أو اتصالات شبكية.

---

## 14. القابلية للاختبار واللياقة المعمارية (Testability and Architecture Fitness)

- بوابة اللياقة المعمارية (`tests/architecture/boundaries_test.go`) فعالة وخضراء حاليًا وتمنع التراجع في استيراد الحزم أو استعلام جداول الوحدات الأخرى أو وضع `Reader` خارج `internal/adapters/postgres/`.
- تبقى فجوة قابلية الاختبار محصورة في احتفاظ `orders/orders.go` بمسار `in-memory` يثبت قيمًا مخالفة لمسار Postgres (`ARCH-011`)، وفي اعتماد `security` على حالة عامة (`ARCH-013`).

---

## 15. الانحراف بين التوثيق والكود (Documentation-to-Code Drift)

| الجانب | الموثق في `docs/` | الواقع في الكود (`008d479`) | التصنيف |
| :--- | :--- | :--- | :--- |
| **حدود الجداول والاعتماديات** | DAG نظيف ومنع SQL عابر للوحدات | محقق بالكامل وتجتازه `boundaries_test.go` | Aligned |
| **عزل `integration` كـ Sink** | الوحدات التجارية لا تستورد `integration` | محقق بالكامل (`Ca = 0`) | Aligned |
| **RBAC من قاعدة البيانات** | جداول `roles`, `permissions`, `role_permissions` | مربوط بـ `CachedPermissionResolver` في `cmd/api` | Aligned |
| **تغليف `customers` و`catalog`** | تنفيذ داخلي معزول في `internal/` | تنفيذ SQL موجود في ملفات الجذر `customers.go` و`catalog.go` | Minor implementation drift |
| **جاهزية المرحلة 6 (`PHASE6_RELEASE_READINESS.md`)** | بنود الإطلاق `[ ]` بانتظار أدلة التشغيل | بوابة المعمارية و`go vet` ناجحة، وأدلة Docker الحية غير موثقة بعد | Aligned disclosure |

---

## 16. خارطة طريق المعالجة ذات الأولوية (Prioritized Remediation Roadmap)

| الأولوية | معرف النتيجة | الإجراء الموصى به | الاعتماديات | الجهد | التحقق |
| :--- | :--- | :--- | :---: | :---: | :--- |
| **P1** | `ARCH-012` | استبدال `readers ...any` في منشئات الوحدات الـ 6 بمعاملات صريحة الأنواع | — | S | خلو `internal/modules/` من `...any` ونجاح `go test ./...` |
| **P2** | `ARCH-011` | نقل SQL من جذور `customers.go` و`catalog.go` و`orders/events.go` إلى `internal/adapters/postgres/` وتوحيد مسار `in-memory` | — | M | خلو ملفات الجذر من SQL وتوسيع `boundaries_test.go` |
| **P3** | `ARCH-013` | **مكتمل:** حقن `security.Authorizer` عبر `RouteDependencies` ومنشئات الخدمات وحذف مجلد `integration/` الفارغ | — | S | لا يوجد `defaultResolver` عام؛ حُذفت `integration/` |

---

## 17. مخاطر التغيير والترحيل (Change and Migration Risks)

- **استبدال `readers ...any` (`ARCH-012`):** قد يتطلب تحديث نداءات المنشئات في اختبارات الوحدات والتكامل الحالية لتمرير جميع الـ Readers صراحةً، وهو تغيير آمن يكشفه المترجم فورًا.
- **فصل قواعد بيانات الوحدات مستقبلًا (`ARCH-014`):** في حال تقرر تحويل أي وحدة إلى Microservice بقاعدة بيانات مستقلة، ستكون المفاتيح الأجنبية (`REFERENCES`) في `migrations/*.sql` أول عائق يتطلب إزالة وإعادة تصميم للتحقق المرجعي.

---

## 18. المجهولات والتحقق المطلوب (Unknowns and Required Validation)

1. **اختبارات التكامل والتزامن الحية:** يجب تشغيل `make phase6` و`make phase6-sandbox` في بيئة Docker/PostgreSQL المعزولة للتحقق من نجاح اختبارات التزامن (`postgres_concurrency_test.go`) وسيناريوهات القبول الـ 12 (`tests/integration/acceptance_test.go`) وتحديث `docs/reports/PHASE6_RELEASE_READINESS.md`.
2. **التكامل الفعلي مع `accountant_integration`:** التحقق من قبول الطرف المحاسبي الفعلي لأحداث `sales.payment.received` و`sales.refund.issued` المضافة حديثًا في `acl.go`.

---

## 19. الحكم المعماري النهائي (Final Architecture Verdict)

- **ما هو سليم (Sound):** البنية الكلية للـ **Modular Monolith** أصبحت متحققة فعليًا على مستوى Go Imports وملكية الجداول (`tests/architecture` ناجحة 4/4)، وطبقة `domain/` نقية في الوحدات السبع الأساسية، وآليات الأمان (`DB RBAC` + `JWT` + حماية `/metrics`) ودورة حياة `api`/`worker` (مع `WaitGroup` و`DrainDelay`) ناضجة ومنضبطة.
- **ما هو هش (Fragile):** بقايا انتقالية محدودة تتمثل في غياب صرامة الأنواع عند تمرير `readers ...any` (`ARCH-012`) ووجود منطق SQL في جذور `customers`, `catalog`, `orders/events.go` مع مسار `in-memory` غير متكافئ (`ARCH-011`).
- **ما يمنع الثقة / الجاهزية الكاملة للإطلاق:** عدم التحقق من اختبارات التكامل والتزامن ضد PostgreSQL حي وتوقيع بنود `PHASE6_RELEASE_READINESS.md` في بيئة التشغيل.
- **ما يجب معالجته أولًا:** (1) استبدال `readers ...any` بتوقيعات صريحة الأنواع (`ARCH-012`)، (2) تشغيل بوابة المرحلة 6 الكاملة مع PostgreSQL (`tests/integration/` و`-race`)، (3) تنظيف جذور `customers`/`catalog`/`orders` (`ARCH-011`).
- **مقايضات مهمة مقبولة حاليًا:** الإبقاء على المفاتيح الأجنبية العابرة للوحدات في PostgreSQL (`ARCH-014`) لضمان التكامل المرجعي في قاعدة البيانات المشتركة ما دام النظام يعمل كـ Modular Monolith.
