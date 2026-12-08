# تقرير التدقيق المعماري المستقل — `sales_backend`

> **المشروع / المستودع:** `sales_backend` (`github.com/osmai4603-collab/sales_backend`)  
> **المراجعة / الـ Commit:** `9000b0c` (الفرع `main`)  
> **تاريخ المراجعة:** 2026-12-09  
> **الدور النشط:** Independent Software Architecture Auditor (مهندس برمجيات معماري مستقل)  
> **النطاق:** النظام كاملًا (`cmd/`, `internal/`, `configs/`, `migrations/`, `tests/`, `docs/`, `.github/workflows/`)  
> **وضع المراجعة:** Audit-only (فحص ثابت للقراءة فقط دون تعديل الكود)  
> **خط الأساس (Baseline):** `Baseline unavailable` — تؤسس هذه المراجعة خط الأساس المعماري الأولي؛ لا يُدّعى أي تحسن أو تراجع تاريخي.

> [!NOTE]
> **إعادة تحقق لاحقة — 2026-12-09:** اجتاز المستودع حاليًا `go test ./tests/architecture/...` و`go test -race ./...`.
> يبقى هذا التقرير سجل التدقيق الأصلي؛ استخدمه مع [جدول حالة الوحدات المحدث](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md).

---

## 1. التقييم التنفيذي (Executive Assessment)

- **التقييم العام:** يُظهر `sales_backend` تصميمًا توثيقيًا ناضجًا وطموحًا (Modular Monolith + Selective DDD + Transactional Outbox)، لكنه يعاني **فجوة تنفيذية وحوكمية حادة** في الكود الفعلي. البنية السطحية للمجلدات توحي بعزل الوحدات، غير أن الفحص الفعلي يثبت أن **العزل منهار على مستوى قاعدة البيانات** (48 خرقًا فعليًا لملكية الجداول عبر استعلامات SQL و`JOIN` مباشرة) و**منتهك على مستوى الاعتماديات** (استيراد `fulfillment` و`invoicing` لوحدة `integration` مباشرة). الأهم من ذلك أن بوابة الاختبار المعماري الآلي (`tests/architecture/boundaries_test.go`) **تفشل حاليًا** في كلٍ من `TestModuleBoundaries` و`TestTableOwnershipContainment`.
- **المعمارية الملاحظة فعليًا (Evidence-Based):** **Monolithic Application with Nominal Module Folders & Shared-Database Coupling** (تطبيق أحادي مترابط عبر قاعدة بيانات مشتركة مع تقسيم اسمي إلى 14 مجلد وحدة، وتطبيق جزئي لـ Hexagonal/DDD في 5 وحدات أساسية فقط: `orders`, `fulfillment`, `invoicing`, `payments`, `returns`).
- **إحصاءات النتائج حسب الخطورة:**
  - **Critical (حرج):** 1 (`ARCH-001`)
  - **High (عالي):** 4 (`ARCH-002`, `ARCH-003`, `ARCH-004`, `ARCH-010`)
  - **Medium (متوسط):** 3 (`ARCH-005`, `ARCH-006`, `ARCH-007`)
  - **Low (منخفض):** 0
  - **Informational (معلوماتي):** 1 (`ARCH-008`)
- **أعلى المخاطر والقرارات المطلوبة فورًا:**
  1. **تآكل حدود الوحدات (`ARCH-001`, `ARCH-002`):** استمرار كتابة استعلامات SQL عابرة للوحدات واستيراد `integration` من الوحدات التجارية يجعل فصل الوحدات مستحيلًا ويفشل بوابة CI.
  2. **صلاحيات RBAC في الذاكرة (`ARCH-004`):** تجاهل جداول الصلاحيات في PostgreSQL والاعتماد على خريطة ثابتة في `security.go` مع غياب التحقق من `exp`/`iss`/`aud` في JWT ووجود `WEBHOOK_SECRET` غير مستخدم.
  3. **الانحراف التوثيقي (`ARCH-010`):** وجود حزم `internal/` فارغة في 6 وحدات (`customers`, `catalog`, `pricing`, `quotations`, `sales_reporting`, `security/auth`) بينما يُنفذ المنطق في الجذر أو عبر stubs.
- **قيود النطاق والمناطق غير المفحوصة:** لم تُشغّل اختبارات التكامل/التزامن المعتمدة على PostgreSQL (`tests/integration/`, `postgres_*_test.go`) لعدم توفر قاعدة بيانات تشغيلية في بيئة التدقيق الآمن؛ التقييم يستند إلى الفحص الثابت للكود والوثائق وتشغيل `go list` و`go vet` و`tests/architecture`.
- **قيود التنفيذ الآمن (Safe-Execution Limitations):** تم الالتزام بوضع القراءة فقط؛ لم تُنفّذ أي هجرات أو تعديلات أو اتصالات شبكية.

---

## 2. أهداف النظام وسمات الجودة (System Goals and Quality Attributes)

- **الغرض والقدرات الحرجة:** نظام خلفي لإدارة دورة المبيعات الكاملة (Order-to-Cash: العملاء، الكتالوج، التسعير، عروض الأسعار، الائتمان، الأوامر، التسليم، الفوترة، التحصيل، المرتجعات، والتقارير التشغيلية) يعمل كقطاع خارجي مستقل (`External Sector`) يتكامل مع النظام المحاسبي (`accountant_integration`).
- **المستخدمون والجهات الخارجية:** مندوبو المبيعات، مدراء المبيعات، محاسبو المبيعات، أمناء الصندوق، مدققو المبيعات، مشغلو التكامل، ومدراء النظام، بالإضافة إلى خدمة `accountant_integration` الخارجية عبر HTTP.
- **القيود وبيئة التشغيل:** لغة Go (`1.26.3`)، قاعدة بيانات PostgreSQL مستقلة (`pgx/v5`)، حسابات مالية دقيقة (`shopspring/decimal`)، وفصل تشغيلي إلى وحدات تنفيذية (`cmd/api`, `cmd/worker`, `cmd/admin`, `cmd/migrate`).

| سمة الجودة / الهدف | الحالة | المصدر | السيناريو / معيار الاستجابة | الدعم المعماري / الدليل | الفجوة أو المقايضة | الثقة |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Modifiability & Modularity** (عزل الوحدات) | Explicit | `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md` | تغيير نموذج بيانات وحدة لا يكسر استعلامات وحدة أخرى؛ نجاح `boundaries_test.go` | تقسيم `internal/modules/*` + `boundaries_test.go` | **فجوة حرجة:** 48 خرق ملكية جداول + 9 خروقات حزم (`ARCH-001`, `ARCH-002`) | High |
| **Data Integrity & Financial Accuracy** | Explicit | `SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md` | استخدام `decimal` + `UnitOfWork` + `Transactional Outbox` | `shopspring/decimal`, `db.UnitOfWork`, `integration_outbox` | قراءة/كتابة عبر وحدات متعددة تقلل وضوح حدود المعاملة (`ARCH-001`) | High |
| **Availability & Decoupling from Accounting** | Explicit | `SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md` | استمرار إنشاء الفواتير محليًا عند تعطل `accountant_integration` | حفظ المستند والحدث في نفس المعاملة ثم النشر عبر `cmd/worker` | تغطية أحداث غير مكتملة في ACL (`ARCH-005`) وغياب Graceful Drain في `worker` | High |
| **Security & Tenant Isolation** | Explicit | `docs/analysis/14-security.md`, `migrations/0001` | عزل `tenant_id`/`company_id`، فرض `RBAC` و`SoD` | `JWTClaimsMiddleware`, `AuthorizationMiddleware`, `sod.Conflicts` | RBAC ثابت في الذاكرة، ترتيب أدوار متعارض، `/metrics` مكشوف (`ARCH-004`, `ARCH-005`) | High |
| **Observability & Operability** | Inferred | `internal/platform/observability`, `server.go`, `Makefile` | توفر `/healthz`, `/readyz`, `/metrics`, و`X-Correlation-ID` | `platform/server` و`platform/observability` في `cmd/api` | `cmd/worker` يفتقد `/healthz` و`/readyz` و`WaitGroup` للإغلاق الآمن (`ARCH-005`) | High |

---

## 3. مصفوفة تغطية المستودع (Repository Coverage Matrix)

| المنطقة | النطاق المتوقع | الحالة | الأدلة المفحوصة | الاستثناءات / الفجوات | السبب / القيود |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Entry Points & Composition Roots** | `cmd/api`, `cmd/worker`, `cmd/admin`, `cmd/migrate` | `Inspected` | `cmd/api/main.go`, `cmd/worker/main.go`, `cmd/worker/credit_sync.go`, `cmd/admin/main.go` | `cmd/accountant-mock` فُحص عبر `go list` فقط | أداة محاكاة اختبارية خارج المسار الإنتاجي |
| **Core O2C Modules** | `orders`, `fulfillment`, `invoicing`, `payments`, `returns` | `Inspected` | الملفات الجذرية + محولات `postgres` + `events.go` + `return_handler.go` | فحص سطور `domain/` بالتفصيل في كل وحدة | الأدلة على خروقات الحدود مكتملة من المحولات و`boundaries_test.go` |
| **Supporting & Incomplete Modules** | `customers`, `catalog`, `pricing`, `quotations`, `credit`, `sales_reporting` | `Inspected` | `customers.go`, `pricing.go`, `quotations.go`, `credit.go`, `internal/credit/exposure.go`, `sales_reporting/doc.go` | — | — |
| **Integration & Cross-Cutting** | `integration`, `security`, `audit` | `Inspected` | `integration/doc.go`, `acl/acl.go`, `reconciler/worker.go`, `security.go`, `rbac.go`, `sod.go`, `audit.go` | تفاصيل `webhook.go` و`recorder.go` فُحصت جزئيًا | كافية لإثبات نمط التخزين وتجاوز الجداول |
| **Platform & Transport** | `internal/platform/*`, `internal/transport/httpapi`, `configs` | `Inspected` | `db.go`, `eventbus.go`, `server.go`, `config.go`, `routes.go`, `errors.go` | `migrate/*.go`, `money.go`, `clock.go` | — |
| **Architecture & CI Gates** | `tests/architecture/*`, `.github/workflows/*`, `Makefile` | `Inspected` | `boundaries_test.go`, `phase5.yml`, `phase6.yml`, `Makefile`, `docker-compose.phase6.yml` | اختبارات `tests/integration` و`postgres_*_test.go` لم تُشغّل | عدم توفر PostgreSQL في بيئة التدقيق الآمن |
| **Documentation & Analysis** | `docs/*.md`, `docs/analysis/*.md` | `Partial` | `README.md`, `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md`, `SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md`, `IMPLEMENTATION_PLAN_V1.md`, `MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md`, `06-orders.md`, `11-integration.md` | باقي ملفات `01`–`14` و`ADR/` | تم التحقق من التوافق العام وبانرات `ARCH-010` |

> **ملاحظة التغطية:** التغطية ليست درجة جودة، ولا تُختزل في نسبة مئوية واحدة لعدم تجانس وحدات القياس.

---

## 4. خريطة النظام والمعمارية (System and Architecture Map)

- **نقاط الدخول والوحدات التشغيلية:**
  - `cmd/api`: خادم HTTP (`internal/platform/server`) يركّب 12 وحدة عبر `httpapi.RegisterRoutes` ويستخدم `eventbus.OutboxEventBus` داخل الذاكرة.
  - `cmd/worker`: عامل خلفي يشغّل 3 حلقات متزامنة: `reconciler.Run` (نشر `integration_outbox` واستطلاع الحالة)، `sales_reporting.RunProjectionWorker`، و`creditSyncLoop`.
  - `cmd/admin`: أداة CLI لأوامر `migrate`, `reconcile`, `dlq-replay`.
  - `cmd/migrate`: منفذ الهجرات (`migrations/0001` إلى `0016`).
- **تخزين البيانات وملكيتها:** قاعدة بيانات PostgreSQL واحدة مشتركة (`pgxpool`) مع 16 ملف هجرة. اسميًا تملك كل وحدة جداولها، وعمليًا تقرأ عدة وحدات جداول وحدات أخرى مباشرة.
- **التكامل الخارجي:** التواصل مع `accountant_integration` يتم عبر `POST /v1/inbound/sales/events` و`GET /v1/inbound/sales/events/{event_id}` (في `integration/reconciler`) و`GET /v1/outbound/customers/{customer_ref}/exposure` (في `cmd/worker/credit_sync.go`).
- **نموذج الرسم البياني للاعتماديات (Dependency Graph Contract):**
  - **المستوى:** Module-to-Module (`internal/modules/<module>`).
  - **الاتجاه:** `consumer -> dependency` (استيراد Go المباشر عند الترجمة).
  - **الدلالة:** حواف الاستيراد الثابت المباشر المجمعة من الحزم الفرعية لكل وحدة، مع استبعاد الاستيراد الذاتي وحزم `platform` والمكتبات الخارجية.

```mermaid
flowchart LR
    subgraph Observed_Go_Imports ["الاعتماديات البرمجية الفعلية (Go Imports)"]
        customers --> security
        catalog --> security
        pricing --> security
        quotations --> security
        orders --> security
        orders --> audit
        orders --> credit
        fulfillment --> security
        fulfillment --> audit
        fulfillment -. "خرق DAG وSink!" .-> integration
        invoicing --> security
        invoicing --> audit
        invoicing -. "خرق DAG وSink!" .-> integration
        payments --> security
        payments --> audit
        returns --> security
        returns --> audit
    end
```

---

## 5. نقاط القوة المعمارية المثبتة (Demonstrated Architecture Strengths)

| نقطة القوة | الدليل الفعلي | القيمة العملية / سمة الجودة المدعومة |
| :--- | :--- | :--- |
| **نواة DDD نظيفة في الوحدات الخمس الأساسية** | حزم `internal/domain` في `orders`, `fulfillment`, `invoicing`, `payments`, `returns` لا تستورد `pgx` أو `http` (تُثبته مخرجات `go list`) | قابلية اختبار قواعد العمل وآلات الحالات بمعزل عن البنية التحتية |
| **استخدام `shopspring/decimal` عبر النظام** | `go.mod`, `internal/platform/money/money.go`, `pricing`, `orders`, `invoicing` | منع أخطاء التقريب العشري (`float64`) في الحسابات المالية |
| **آلية Transactional Outbox + Reconciliation** | `integration/doc.go`, `integration/reconciler/worker.go`, `migrations/0012_integration.sql` | ضمان عدم ضياع الأحداث المحاسبية عند تعطل الخدمة المحاسبية، مع دعم `DLQ` و`RECONCILIATION_REQUIRED` |
| **دورة حياة خادم HTTP منظمة في `platform/server`** | `internal/platform/server/server.go:92-129` | دعم `DrainDelay` على `/readyz` و`ShutdownTimeout` و`ReadHeaderTimeout` |
| **وجود اختبارات حدود معمارية آلية في المستودع** | `tests/architecture/boundaries_test.go` | آلية موضوعية لكشف خروقات الطبقات وملكية الجداول (رغم فشلها حاليًا) |

---

## 6. المقاييس المعمارية وخط الأساس (Architecture Metrics and Baseline / Trends)

- **سؤال القياس:** ما هي درجة الترابط الفعلي (Ca/Ce/Instability) بين الوحدات الـ 14 على مستوى استيراد Go، وهل تعكس الاستقلالية الموصوفة في المخطط المعماري؟
- **الطريقة والأداة:** `go list -json ./internal/modules/...` مع تحليل عبر Python على المراجعة `9000b0c` بتاريخ `2026-12-09`.
- **خط الأساس:** `Baseline unavailable` — هذه المراجعة تؤسس خط الأساس الأولي.

| الوحدة (`internal/modules/*`) | `Ca` (مستوردون) | `Ce` (اعتماديات صادرة) | Instability `Ce/(Ca+Ce)` | الاعتماديات الصادرة الفعلية | التفسير المعماري |
| :--- | :---: | :---: | :---: | :--- | :--- |
| `security` | 9 | 0 | `0.00` | `[]` | وحدة أفقية مستقرة (Cross-cutting leaf) |
| `audit` | 5 | 0 | `0.00` | `[]` | وحدة أفقية مستقرة (Cross-cutting leaf) |
| `integration` | **2** | 0 | `0.00` | `[]` | **شذوذ معماري:** يُفترض أن تكون Sink (`Ca=0`) لكن `fulfillment` و`invoicing` تستوردانها |
| `credit` | 1 | 0 | `0.00` | `[]` | مستوردة من `orders/internal/adapters/postgres` فقط |
| `orders` | **0** | 3 | `1.00` | `audit, credit, security` | `Ca=0` مضللة: الوحدات اللاحقة تقرأ جداولها بـ SQL بدل استيراد واجهتها |
| `fulfillment` | **0** | 3 | `1.00` | `audit, integration, security` | تستورد `integration` بالمخالفة للـ DAG وتقرأ `sales_orders` بـ SQL |
| `invoicing` | **0** | 3 | `1.00` | `audit, integration, security` | تستورد `integration` بالمخالفة للـ DAG وتقرأ جداول 4 وحدات بـ SQL |
| `payments` | 0 | 2 | `1.00` | `audit, security` | تقرأ `customers`, `sales_invoices`, `credit_notes` بـ SQL |
| `returns` | 0 | 2 | `1.00` | `audit, security` | تقرأ `sales_invoices`, `deliveries`, `sales_order_lines` بـ SQL |
| `customers` | **0** | 1 | `1.00` | `security` | `Ca=0`: لا تستوردها أي وحدة تجارية برمجيًا رغم كونها مرجعية |
| `catalog` | **0** | 1 | `1.00` | `security` | `Ca=0`: تُستعلم جداولها مباشرة بـ SQL من `pricing`, `orders`, `invoicing` |
| `pricing` | **0** | 1 | `1.00` | `security` | `Ca=0`: تُستعلم جداولها مباشرة بـ SQL من `orders` |
| `quotations` | **0** | 1 | `1.00` | `security` | `Ca=0`: غير مستوردة من `orders` رغم المخطط المعتمد |
| `sales_reporting` | 0 | 0 | `N/A` | `[]` | وحدة قراءة معزولة برمجيًا (Sink) |

> **القيود:** هذه المقاييس تقيس حواف استيراد Go فقط؛ الترابط الحقيقي في قاعدة البيانات (48 مرجع جدول عابر للحدود) مخفي عن هذا المقياس ويظهر في `TestTableOwnershipContainment`.

---

## 7. النتائج التفصيلية (Findings)

### ARCH-001 — انهيار حدود ملكية البيانات عبر استعلامات SQL و`JOIN` عابرة للوحدات

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** Critical
- **الثقة (Confidence):** High — مدعوم بمخرجات `TestTableOwnershipContainment` وفحص ملفات المحولات مباشرة.
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** 5/5 (أفق: دورة التغيير والتشغيل القادمة) — الاستعلامات العابرة للحدود مدمجة في مسارات التنفيذ الأساسية.
- **الأثر (Impact):** 4/5 — كسر أي تعديل في مخطط جداول وحدة (`customers`, `catalog`, `orders`, `invoicing`) يتسبب في تعطل صامت أو كسر SQL في 4–5 وحدات أخرى، ويمنع استخراج أي وحدة مستقبلًا.
- **مؤشر المخاطر (Risk Index):** `20 / 25` (نطاق حرج `Critical`)
- **نطاق الانفجار (Blast Radius):** شامل لكل دورة O2C (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, `integration`).
- **جهد المعالجة:** XL — يتطلب نقل الاستعلامات إلى واجهات القراءة العامة (`Public API`) أو بناء `Read Models` محلية عبر الأحداث.
- **حالة التحقق:** Static evidence only (اختبار `TestTableOwnershipContainment` فشل محليًا).
- **المكونات المتأثرة:** `orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, `integration`.
- **السمة / الحدود المتأثرة:** Modifiability, Data Ownership, Bounded Context Isolation.
- **الحالة المرصودة:** الوحدات اللاحقة لا تستدعي الواجهات العامة للوحدات السابقة (`Ca = 0` لـ `customers`, `catalog`, `pricing`, `orders`, `fulfillment`, `invoicing`)، بل تنفذ `SELECT` و`JOIN` مباشرة على جداول مملوكة لوحدات أخرى.
- **الأدلة:**
  - `go test -v ./tests/architecture/...` سجل 49 مخالفة في `TestTableOwnershipContainment` (منها 48 مخالفة حقيقية).
  - `internal/modules/invoicing/internal/adapters/postgres/return_handler.go:17-52`: استعلام مباشر على `sales_returns` و`sales_return_lines` (ملكية `returns`) و`JOIN customers` (ملكية `customers`).
  - `internal/modules/integration/doc.go:132-273`: استعلامات `JOIN` عابرة لـ 7 جداول (`deliveries`, `sales_orders`, `customers`, `delivery_lines`, `sales_order_lines`, `products`, `units_of_measure`, `sales_invoices`, `sales_invoice_lines`).
  - `internal/modules/orders/internal/adapters/postgres/service.go`: مراجع مباشرة لـ `customers`, `products`, `units_of_measure`, `price_lists`, `price_list_items`, `discount_rules`, `credit_limits`, `credit_exposure_snapshots`.
  - `internal/modules/pricing/pricing.go:54-63`: `JOIN` مباشر على `products` و`units_of_measure` (ملكية `catalog`).
- **الأدلة المضادة المفحوصة:** في `internal/modules/sales_reporting/doc.go:123,146` ظهر اسم `payments` في `TestTableOwnershipContainment` لكنه اسم لـ CTE محلي (`payments AS (...)`) وليس جدول وحدة `payments`، لذا تم استبعاده من العدد الحقيقي (48 بدل 49).
- **السيناريو والأثر:** عند تعديل عمود أو إعادة هيكلة جدول `sales_order_lines` في `orders`، تنكسر استعلامات `fulfillment` و`invoicing` و`returns` و`integration` في وقت التشغيل رغم نجاح الترجمة.
- **التوصية:** استبدال الـ `JOIN` العابر للوحدات باستدعاء واجهات القراءة العامة (`Public API`) داخل جذور الوحدات المالكة (أو تمرير لقطات البيانات في حمولة الأحداث الغنية)، وإعادة تفعيل `TestTableOwnershipContainment` كبوابة إلزامية.
- **معايير التحقق:** نجاح `go test ./tests/architecture/...` بعد استبعاد الـ CTEs دون أي مخالفة ملكية جداول.

---

### ARCH-002 — خرق اتجاه الاعتماديات وعزل المصب: استيراد `fulfillment` و`invoicing` لوحدة `integration`

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** High
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** 4/5 (أفق: دورة التطوير القادمة)
- **الأثر (Impact):** 4/5 — ربط الوحدات التجارية الأساسية بعقود السلك المحاسبية (`Wire Payload`) يكسر عزل ACL.
- **مؤشر المخاطر (Risk Index):** `16 / 25` (نطاق عالٍ `High`)
- **نطاق الانفجار:** `fulfillment`, `invoicing`, `integration`.
- **جهد المعالجة:** M — فصل بناء حمولة السلك عن محولات Postgres ونقله إلى `integration` أو إثراء حدث المجال.
- **حالة التحقق:** Static evidence only (`TestModuleBoundaries` فشل).
- **الحالة المرصودة:** محولات Postgres في `fulfillment` و`invoicing` تستورد حزمة `internal/modules/integration` مباشرة لاستدعاء `BuildDeliveryWirePayload` و`BuildInvoiceWirePayload` قبل النشر في `eventbus`.
- **الأدلة:**
  - `internal/modules/fulfillment/internal/adapters/postgres/service.go:10,132`
  - `internal/modules/invoicing/internal/adapters/postgres/service.go:10,297`
  - فشل `TestModuleBoundaries` في `tests/architecture/boundaries_test.go:112,116` بـ 4 أخطاء (`DAG violation` و`sink isolation violation`).
- **الأدلة المضادة المفحوصة:** بقية الوحدات التجارية (`orders`, `payments`, `returns`) لا تستورد `integration`.
- **السيناريو والأثر:** أي تغيير في شكل `InboundWireEvent` أو متطلبات `accountant_integration` يفرض تعديلًا وإعادة اختبار داخل وحدتي `fulfillment` و`invoicing`.
- **التوصية:** تنشر `fulfillment` و`invoicing` أحداث مجال تجارية مكتفية ذاتيًا عبر `eventbus`، وتتولى `integration` داخل `RegisterOutboxSubscriber` بناء/ترجمة حمولة السلك دون استيراد عكسي.
- **معايير التحقق:** زوال أخطاء `DAG violation` و`sink isolation violation` في `TestModuleBoundaries`.

---

### ARCH-003 — ازدواجية التنفيذ (In-Memory vs Postgres) وانتهاك نقاء النطاق في الحزم الجذرية

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** High
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** 4/5 — صيانة مسارين متوازيين تسبب تباين السلوك بين اختبارات الوحدة والإنتاج.
- **الأثر (Impact):** 4/5 — وجود stubs فارغة (`credit.NewCreditEvaluator`) وواجهات غير متجانسة يهدد صحة قواعد العمل.
- **مؤشر المخاطر (Risk Index):** `16 / 25` (نطاق عالٍ `High`)
- **نطاق الانفجار:** `orders`, `invoicing`, `credit`, `audit`, `security`, `sales_reporting`, `customers`, `catalog`, `pricing`, `quotations`.
- **جهد المعالجة:** M–L
- **الحالة المرصودة:**
  1. الحزم الجذرية لخمس وحدات (`audit`, `security`, `invoicing`, `credit`, `sales_reporting`) تستورد `pgxpool` أو `net/http` مباشرة، مما يفشل `TestModuleBoundaries` بـ 5 أخطاء `domain purity violation`.
  2. وجود مسارين منفصلين في الوحدات: تنفيذ في الذاكرة (`NewOrderService()`, `NewInvoicingService()`, إلخ) لا يشارك منطق التطبيق مع تنفيذ Postgres (`NewPostgres*`) في بعض الحالات، بل إن `credit.NewCreditEvaluator()` يعيد دوالًا فارغة (`SetCreditLimit` و`SyncExposureSnapshot` تعيدان `nil` بلا أثر) في `internal/modules/credit/credit.go:66-67`.
  3. وجود حزمة مكررة/قديمة `internal/credit/exposure.go` خارج `internal/modules/credit`.
- **الأدلة:**
  - `tests/architecture/boundaries_test.go:74` (5 أخطاء `domain purity violation`).
  - `internal/modules/credit/credit.go:66-77`، و`internal/credit/exposure.go:1-50`.
  - `internal/modules/invoicing/invoicing.go:43-89` (خلط `invoicingService` في الذاكرة مع `UpdateDocumentAccountingStatus` الذي يستعلم SQL مباشرة بـ `pgxpool`).
- **الأدلة المضادة المفحوصة:** الحزم الداخلية `internal/modules/*/internal/domain` نقية في الوحدات الخمس الأساسية؛ الخلل في خلط الجذر العام للوحدة بالبنية التحتية وبقايا الـ in-memory.
- **التوصية:** نقل أي منطق SQL/HTTP من جذور الوحدات إلى `internal/adapters/`، إزالة حزمة `internal/credit` المكررة، وحصر الاختبارات على واجهات التطبيق أو مستودعات وهمية (In-memory Repositories) خلف الـ Ports بدل تكرار الخدمات.
- **معايير التحقق:** نجاح `domain purity` في `TestModuleBoundaries` وإزالة `internal/credit`.

---

### ARCH-004 — قصور معماري في `security`: RBAC ثابت في الذاكرة وتضارب أولوية الأدوار وإهمال `WEBHOOK_SECRET`

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** High
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** 4/5 — يحدث مع أي مستخدم يحمل أكثر من دور أو عند تدوير الصلاحيات.
- **الأثر (Impact):** 4/5 — عدم فعالية جداول الصلاحيات في DB، واحتمال رفض أو السماح غير المقصود، ومخاطر انتهاء صلاحية JWT غير المفحوص.
- **مؤشر المخاطر (Risk Index):** `16 / 25` (نطاق عالٍ `High`)
- **نطاق الانفجار:** كل مسارات `/api/v1/*` المحمية بـ `JWTClaimsMiddleware` و`AuthorizationMiddleware`.
- **جهد المعالجة:** M
- **الحالة المرصودة:**
  1. `internal/modules/security/security.go:218-240` يعتمد خريطة `rolePermissions` ثابتة في الكود، ويتجاهل كليًا جداول `roles`, `permissions`, `role_permissions`, `user_role_assignments` المنشأة في `migrations/0001_security_and_audit.sql`.
  2. في `Authorize` (`security.go:70-89`)، يُفحص `Sales Auditor` و`Integration Operator` قبل `System Administrator` وقبل تجميع صلاحيات باقي الأدوار؛ إذا حمل مستخدم دوري `Sales Auditor` و`Sales Manager` معًا تُرفض عمليات الكتابة.
  3. `JWTClaimsMiddleware` (`security.go:122-155`) يتحقق من التوقيع HS256 لكنه لا يفرض التحقق من `exp` أو `iss` أو `aud` بشكل صريح في خيارات `jwt.Parse`، ويثق بـ `roles` داخل الـ Token دون مراجعة DB.
  4. `configs/config.go:43-45` يُلزم بتوفير `WEBHOOK_SECRET` عند بدء `cmd/api`، لكن `cfg.WebhookSecret` غير مستخدم في أي مكان في المشروع ولا يوجد مسار Webhook مسجل في `httpapi/routes.go`.
- **الأدلة:** `internal/modules/security/security.go:70-89,122-155,218-240`، و`configs/config.go:43-45`، ونتيجة `grep -rn "WebhookSecret"`.
- **الأدلة المضادة المفحوصة:** `internal/modules/security/internal/webhook/webhook.go` موجودة ومختبرة، لكنها غير مربوطة بأي مسار HTTP في `httpapi/routes.go`.
- **التوصية:** ربط `security` بمخزن PostgreSQL أو Cache محدث للصلاحيات، توحيد تجميع الصلاحيات لجميع أدوار المستخدم (مع معالجة `Sales Auditor` كقيد صريح لا يتجاوز `System Administrator` بالصدفة)، تفعيل `jwt.WithExpirationRequired()`، وإزالة إلزامية `WEBHOOK_SECRET` من `cmd/api` أو ربط مسار Webhook فعليًا.
- **معايير التحقق:** اختبارات وحدة وتكامل تثبت قراءة الصلاحيات من DB، رفض التوكن المنتهي، وعدم تعطل `cmd/api` أو ربط مسار Webhook.

---

### ARCH-005 — فجوات دورة حياة التشغيل وتغطية الأحداث المحاسبية (`worker`, `httpapi`, `acl`)

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** Medium
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** 3/5 — يظهر عند إعادة تشغيل `cmd/worker` أثناء المعالجة أو عند إرسال دفعات/مرتجعات غير مغطاة.
- **الأثر (Impact):** 4/5 — قطع مهام الترحيل أو المزامنة منتصف التنفيذ، أو بقاء أحداث `payments`/`adjustments` دون ترحيل محاسبي.
- **مؤشر المخاطر (Risk Index):** `12 / 25` (نطاق عالٍ `High` وفق مصفوفة الفرز، والخطورة `Medium` لكون الحدث محصورًا في الإغلاق والتغطية المرحلية).
- **نطاق الانفجار:** `cmd/worker`, `internal/modules/integration/internal/acl`, `internal/platform/server`.
- **جهد المعالجة:** S–M
- **الحالة المرصودة:**
  1. `cmd/worker/main.go:57-64` يطلق 4 goroutines (`publishLoop`, `statusLoop` داخل `reconciler.Run`, و`RunProjectionWorker`, و`creditSyncLoop`) ثم ينتظر `<-ctx.Done()` ويعود فورًا دون `sync.WaitGroup`؛ لا ينتظر انتهاء الدورات الجارية، ولا يعرض `/healthz` أو `/readyz`.
  2. `internal/modules/integration/internal/acl/acl.go:80-87` يدعم 6 أنواع أحداث فقط؛ أحداث `CustomerPaymentRecorded` و`RefundIssued` و`InvoiceAdjustment` غير مسجلة في `eventTypes`.
  3. `internal/platform/server/server.go:64` يستثني `/metrics` من middleware المصادقة، ما يكشف مقاييس الطابور والـ DLQ (`PendingOutbox`, `DLQOutbox`) دون مصادقة على نفس المنفذ العام.
  4. `cmd/api/main.go:65` يمرر `nil` كـ `clock.Clock` إلى `quotations.NewPostgresQuotationService(pool, nil)` (يعتمد على fallback داخلي).
- **الأدلة:** `cmd/worker/main.go:57-64`، `acl.go:80-87`، `server.go:64`، `cmd/api/main.go:65`.
- **التوصية:** إضافة `sync.WaitGroup` في `cmd/worker` لضمان Graceful Shutdown، فصل `/metrics` على منفذ داخلي أو حمايته، واستكمال عقود أحداث التحصيل والتسويات بالتنسيق مع `accountant_integration`.
- **معايير التحقق:** اختبار إغلاق `cmd/worker` يتحقق من انتظار انتهاء الـ goroutines قبل الخروج.

---

### ARCH-006 — فشل بوابة الحوكمة المعمارية في CI وقصور أداة الفحص الثابت

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** Medium
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** 5/5 — البوابة تفشل حاليًا على الفرع `main` (`9000b0c`).
- **الأثر (Impact):** 3/5 — تعطل بوابة الجودة في `.github/workflows/phase5.yml` و`phase6.yml` يفقد الفريق الثقة في الفحص الآلي.
- **مؤشر المخاطر (Risk Index):** `15 / 25`
- **الحالة المرصودة:** تشغيل `go test ./tests/architecture/...` يفشل حاليًا. كما أن `boundaries_test.go:153` يستخدم تعبيرًا نمطيًا بسيطًا (`sqlTableReferencePattern`) يخطئ في CTEs مثل `LEFT JOIN payments` في `sales_reporting/doc.go:146`، ويعامل حزم الجذر في `internal/modules/<mod>` كحزم Domain (`boundaries_test.go:141-151`).
- **الأدلة:** `.github/workflows/phase5.yml:44`, `phase6.yml:39`, `tests/architecture/boundaries_test.go:141-153`, ومخرجات `go test -v ./tests/architecture/...`.
- **التوصية:** إصلاح المخالفات الفعلية أولًا، ثم تحسين `boundaries_test.go` للتمييز بين `internal/domain` وواجهات الجذر واستبعاد أسماء CTEs من فحص الجداول.
- **معايير التحقق:** مرور `go test ./tests/architecture/...` بنجاح في CI.

---

### ARCH-007 — تشوه حدود الطبقات في `httpapi` و`integration/reconciler` وملفات `doc.go` تنفيذية

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** Medium
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** 3/5
- **الأثر (Impact):** 3/5 — صعوبة الصيانة وتشتت أماكن التنفيذ عن المجلدات المعلنة.
- **مؤشر المخاطر (Risk Index):** `9 / 25`
- **الحالة المرصودة:**
  1. `internal/transport/httpapi/routes.go:29,60` يحقن `*pgxpool.Pool` مباشرة ويستدعي `reconciler.ReadMetrics` (الموجود في حزمة مصدرة `integration/reconciler` بدل `internal/`).
  2. `internal/modules/integration/doc.go` (273 سطرًا) و`internal/modules/sales_reporting/doc.go` (412 سطرًا) يحتويان على منطق SQL وتنفيذ كامل داخل ملفات اسمها `doc.go`، بينما الحزم الفرعية `internal/projections`, `internal/queries`, `internal/postgres`, `internal/service`, `internal/application`, `internal/adapters` في عدة وحدات فارغة تحوي `doc.go` فقط.
  3. `fulfillment/internal/adapters/postgres/service.go:41` يستخدم `args ...any` في `RecordDelivery`، ما يلغي التحقق الصارم من الأنواع عند الترجمة.
- **الأدلة:** `routes.go:29,60`, `integration/doc.go`, `sales_reporting/doc.go`, `fulfillment/internal/adapters/postgres/service.go:41`.
- **التوصية:** نقل الكود التنفيذي من `doc.go` إلى ملفات مسماة بوضوح، تغليف قراءة المقاييس في واجهة `integration`، واستبدال `args ...any` بتوقيع صريح ومطابق لـ `FulfillmentService`.
- **معايير التحقق:** خلو ملفات `doc.go` من منطق SQL وإزالة `*pgxpool.Pool` من `httpapi.RouteDependencies`.

---

### ARCH-008 — اعتماد `httpapi` على توثيق أخطاء عام دون فصل أخطاء المجال في كل وحدة

- **تصنيف الدليل:** Informational
- **الخطورة (Severity):** Informational
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** Not scored — ملاحظة تنظيمية.
- **الحالة المرصودة:** `internal/transport/httpapi/errors.go:49-91` يعتمد على `fallbackStatus` الممرر من كل معالج مسار في `routes.go` لترجمة أخطاء المجال (مثل `ErrCreditBlocked` أو `ErrSegregationOfDuties`) إلى كود عام (`422` أو `409`) بدل مطابقة أخطاء المجال الصريحة إلى أكواد HTTP ورموز أخطاء دلالية موثقة في OpenAPI.
- **التوصية:** توسيع `mapError` لتمييز أخطاء المجال الشائعة (مثل `403` لانتهاك `SoD`، `409` لتعارض الحالة) عند تطوير الـ API.

---

### ARCH-010 — انحراف حاد بين التوثيق المعماري والتنفيذ الفعلي (Documentation-to-Code Drift)

- **تصنيف الدليل:** Confirmed finding
- **الخطورة (Severity):** High
- **الثقة (Confidence):** High
- **حالة دورة الحياة:** Open
- **الاحتمالية (Likelihood):** 5/5 — التوثيق المعماري يصف حالة مستهدفة غير منفذة في 6 وحدات على الأقل.
- **الأثر (Impact):** 4/5 — تضليل المطورين الجدد أو المراجعين للاعتقاد بوجود عزل DDD/Hexagonal مكتمل وبوابة CI خضراء.
- **مؤشر المخاطر (Risk Index):** `20 / 25` (نطاق حرج `Critical` لكونه يؤثر على قرارات التطوير والاعتماد).
- **الحالة المرصودة:**
  - وثائق `docs/MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md` و`docs/analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md` و`01`–`14` تصف 14 وحدة معزولة بحزم `internal/` مكتملة، و`integration` كـ Sink لا يُستورد، وRBAC من قاعدة البيانات، ونجاح `boundaries_test.go`.
  - في الكود الفعلي: 6 وحدات (`customers`, `catalog`, `pricing`, `quotations`, `sales_reporting`, `security/internal/auth`) تملك مجلدات `internal/` فارغة، و`boundaries_test.go` تفشل، والاستعلامات العابرة للوحدات هي السائدة.
  - **ملاحظة إيجابية (Counter-evidence):** أضيفت حديثًا تنبيهات `[!WARNING]` و`[!IMPORTANT]` في `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md` و`MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md` و`06-orders.md` و`11-integration.md` تشير إلى `ARCH-010` وتوضح أن الوثائق تمثل تصميمًا مستهدفًا، مما يخفف خطر التضليل التوثيقي لكنه لا يغلق الانحراف التنفيذي.
- **التوصية:** إبقاء جدول `Implementation Status` في `MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md` محدثًا ومربوطًا بهذه النتائج، وعدم إغلاق `ARCH-010` إلا بعد تنفيذ معايير `ARCH-001` إلى `ARCH-006`.
- **معايير التحقق:** تطابق البنية الفعلية للحزم والاعتماديات ونجاح `boundaries_test.go` مع المخططات الموثقة.

---

## 8. تحليل حدود المسؤوليات (Responsibility Boundary Analysis)

- **تداخل المسؤوليات في `invoicing` و`fulfillment`:** تتحمل هذه الوحدات حاليًا مسؤولية **بناء حمولة السلك المحاسبية** (`BuildInvoiceWirePayload` / `BuildDeliveryWirePayload`) عبر استيراد `integration`، بدل الاكتفاء بمسؤوليتها التجارية ونشر حدث مجال نقي.
- **تداخل المسؤوليات في `httpapi`:** تحمل `RouteDependencies` اتصال `pgxpool.Pool` مباشرة لقراءة مقاييس `integration/reconciler`، وهي مسؤولية يجب أن تكون خلف واجهة في `integration`.
- **تداخل `doc.go`:** ملفات التوثيق البرمجي (`integration/doc.go`, `sales_reporting/doc.go`) تحمل منطق الإنتاج الفعلي.

---

## 9. تحليل الترابط والتماسك (Coupling and Cohesion Analysis)

- **الترابط المخفي عبر قاعدة البيانات (Shared-Database Coupling):** رغم أن قياس `Ca` في Go يظهر `0` لمعظم الوحدات التجارية، فإن الترابط الفعلي عالٍ جدًا عبر 48 مرجع SQL عابر للحدود. هذا أسوأ من الترابط البرمجي الصريح لأنه لا يظهر للمترجم (`go build`).
- **التماسك الداخلي (Qualitative Cohesion):**
  - الوحدات الخمس الأساسية (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`) ذات تماسك جيد في طبقة `domain/`، لكن تماسكها يضعف في `adapters/postgres` بسبب استعلامات التجميع من جداول الآخرين.
  - وحدتا `credit` و`security` منخفضتا التماسك بسبب وجود stubs أو خلط منطق الذاكرة مع Postgres في الجذر.

---

## 10. تحليل الاعتماديات والطبقات (Dependency and Layering Analysis)

- **اتجاه الاعتماديات:** منتهك في نقطتين: `fulfillment -> integration` و`invoicing -> integration` (`ARCH-002`).
- **نقاء الطبقات:** حزم `internal/domain` نقية في الوحدات الخمس الأساسية، لكن الحزم الجذرية لـ 5 وحدات تخلط الواجهة العامة بـ `pgxpool` و`net/http` (`ARCH-003`).
- **تسرب `reconciler`:** تصدير `internal/modules/integration/reconciler` خارج `internal/` سمح لـ `httpapi`, `cmd/admin`, `cmd/worker` بالاعتماد على تفاصيل التنفيذ الداخلي للتكامل.

---

## 11. تحليل حدود المجال والبيانات والتكامل (Domain, Data, and Integration Boundary Analysis)

- **ملكية البيانات:** غير محترمة عمليًا (`ARCH-001`). الحل القياسي وفق معمارية المشروع هو إما: (أ) قراءة بيانات المرجع عبر `Public API` للوحدة المالكة (مثال: `orders` يستدعي `customers.CustomerFacade` و`pricing.PricingEngine`)، أو (ب) نسخ البيانات الضرورية محليًا في جدول Read Model خاص بالوحدة عبر أحداث `EventBus`.
- **حدود التكامل الخارجي:** `integration/internal/acl` يوفر عزلًا جيدًا للـ 6 أحداث المدعومة (`sales.order.confirmed` إلخ) مع `OrderingKey` معزول بالصيغة `{tenant_id}:{company_id}:sales:{aggregate_id}`، لكن أحداث `payments` (`CustomerPaymentRecorded`, `RefundIssued`) لم تُربط بعد (`ARCH-005`).

---

## 12. دورة حياة التشغيل والمعمارية التشغيلية (Runtime Lifecycle and Operational Architecture)

- **`cmd/api`:** يستخدم `configs.Load()` و`platform/server` مع مهلات قراءة/كتابة وإغلاق متدرج (`DrainDelay` + `ShutdownTimeout`).
- **`cmd/worker`:** لا يستخدم `configs.Load()` بل يقرأ `os.Getenv` مباشرة، ويفتقد `WaitGroup` لإغلاق الـ goroutines بأمان، ولا يوفر نقاط فحص صحة (`/healthz`, `/readyz`).

---

## 13. الموثوقية والأمن واعتبارات التنفيذ الآمن (Reliability, Security, and Safe-Execution Considerations)

- **تعقيم الأدلة الحساسة:** `Yes` — لم تُنسخ أي أسرار أو كلمات مرور أو بيانات عملاء حقيقية؛ استُشهد فقط بأسماء المتغيرات (`JWT_SECRET`, `WEBHOOK_SECRET`, `DATABASE_URL`) من ملفات الكود و`.env.example`.
- **الأوامر المنفذة فعليًا (2026-12-09، بيئة Linux المحلية، وضع القراءة فقط):**
  - `git rev-parse --short HEAD && git branch --show-current`: نجح (`9000b0c`, `main`).
  - `go list -f ...` و`go list -json ./internal/modules/...`: نجح (جمع رسم الاعتماديات ومقاييس Ca/Ce/Instability).
  - `go vet ./...`: نجح (exit code 0).
  - `go test -v ./tests/architecture/...`: فشل (exit code 1) — أكد 9 أخطاء في `TestModuleBoundaries` و49 خطأ في `TestTableOwnershipContainment`.
- **الفحوصات غير المنفذة والسبب:** `go test -race ./...` و`tests/integration/acceptance_test.go` واختبارات `postgres_*_test.go` — `Not run` لعدم توفر خادم PostgreSQL تشغيلي معزول في بيئة التدقيق الآمن.
- **عدم تنفيذ آثار جانبية غير مصرح بها:** `Yes` — لم يُعدّل أي كود، ولم تُشغّل هجرات أو حاويات.

---

## 14. القابلية للاختبار واللياقة المعمارية (Testability and Architecture Fitness)

- اختبارات قواعد العمل في `domain/` قابلة للاختبار السريع بمعزل عن DB.
- ومع ذلك، وجود مسارين منفصلين (In-Memory vs Postgres) يعني أن نجاح اختبارات الوحدة لا يثبت صحة استعلامات SQL المعقدة في محولات Postgres.
- بوابة اللياقة المعمارية (`boundaries_test.go`) موجودة لكنها معطلة حاليًا (تفشل على `main`).

---

## 15. الانحراف بين التوثيق والكود (Documentation-to-Code Drift)

| الجانب | الموثق في `docs/` | الواقع في الكود | التصنيف |
| :--- | :--- | :--- | :--- |
| **التزام الوحدات بحدود الجداول** | ممنوع أي `JOIN` أو استعلام عابر للوحدات | 48 مرجع جدول عابر للوحدات في 7 وحدات | Implementation drift |
| **عزل `integration` كـ Sink** | الوحدات التجارية لا تستورد `integration` | `fulfillment` و`invoicing` تستوردان `integration` | Implementation drift |
| **بنية `internal/` في الوحدات** | 14 وحدة بحزم `internal/` مكتملة | 6 وحدات تحوي مجلدات `internal/` فارغة (`doc.go` فقط) | Implementation drift |
| **RBAC من قاعدة البيانات** | جداول `roles`, `permissions`, `role_permissions` | خريطة ثابتة في الذاكرة (`security.go:218-240`) | Implementation drift |
| **تحذيرات `ARCH-010` في الوثائق** | بانرات تحذيرية حديثة في `docs/` | تشير إلى `ARCH-010` وتوضح حالة التنفيذ الجزئية | Aligned disclosure |

---

## 16. خارطة طريق المعالجة ذات الأولوية (Prioritized Remediation Roadmap)

| الأولوية | معرف النتيجة | الإجراء الموصى به | الاعتماديات | الجهد | التحقق |
| :--- | :--- | :--- | :---: | :---: | :--- |
| **P0** | `ARCH-002` | فك استيراد `integration` من `fulfillment` و`invoicing` عبر نقل بناء حمولة السلك إلى `integration` أو إثراء حدث المجال | — | M | زوال أخطاء DAG وSink في `TestModuleBoundaries` |
| **P0** | `ARCH-004` | ربط `security` بجداول RBAC في PostgreSQL، توحيد أولوية الأدوار، تفعيل `exp` في JWT، وحسم `WEBHOOK_SECRET` | — | M | نجاح اختبارات RBAC وJWT وWebhook |
| **P1** | `ARCH-001` | استبدال استعلامات الـ `JOIN` العابرة للوحدات باستدعاءات `Public API` أو Read Models محلية | `ARCH-002` | XL | نجاح `TestTableOwnershipContainment` |
| **P1** | `ARCH-003`, `ARCH-006` | تنظيف جذور الوحدات من `pgxpool`/`net/http`، إزالة `internal/credit`، وضبط `boundaries_test.go` (استبعاد CTEs) | `ARCH-001`, `ARCH-002` | M | نجاح `go test ./tests/architecture/...` في CI |
| **P2** | `ARCH-005`, `ARCH-007` | إضافة `WaitGroup` و`/healthz` في `cmd/worker`، حماية `/metrics`، تفريغ `doc.go` التنفيذية، واستكمال أحداث `payments` | — | M | اختبار إغلاق `worker` وفحص `go vet` و`httpapi` |
| **P2** | `ARCH-010` | تحديث `MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md` وإغلاق الفجوات في الوحدات الـ 6 غير المكتملة | كل ما سبق | L | تطابق مصفوفة الحالة مع الكود الفعلي |

---

## 17. مخاطر التغيير والترحيل (Change and Migration Risks)

- **استبدال الـ `JOIN` باستدعاءات `Public API` (`ARCH-001`):** قد يزيد عدد الاستعلامات في المعاملة الواحدة (N+1 أو استعلامات متسلسلة) ما لم تُصمم واجهات القراءة كاستعلامات مجمعة (Batch Queries) أو تمرير `db.Tx` ضمن `UnitOfWork` بضوابط واضحة.
- **تعديل `security` (`ARCH-004`):** الانتقال من خريطة الذاكرة إلى جداول PostgreSQL يتطلب التأكد من بذر بيانات الأدوار (`Seed`) في الهجرات/التشغيل كي لا تُرفض كل الطلبات في بيئة الاختبار.

---

## 18. المجهولات والتحقق المطلوب (Unknowns and Required Validation)

1. **سلوك التزامن الفعلي في PostgreSQL:** لم تُختبر `tests/integration/acceptance_test.go` و`postgres_concurrency_test.go` ضد قاعدة بيانات حية في هذه المراجعة؛ يجب تشغيلها في بيئة Docker/CI المعزولة.
2. **حالة دعم `customer_payment` و`sales_refund` في `accountant_integration`:** يلزم التأكد من جاهزية الطرف المحاسبي لاستقبال هذه الأحداث قبل إضافتها في `acl.go`.

---

## 19. الحكم المعماري النهائي (Final Architecture Verdict)

- **ما هو سليم (Sound):** التصميم المرجعي الموثق، نقاء طبقة `domain/` في الوحدات الخمس الأساسية (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`)، استخدام `shopspring/decimal`، وآلية `Transactional Outbox` مع المصالحة و`DLQ`.
- **ما هو هش (Fragile):** حدود الوحدات على مستوى قاعدة البيانات (48 خرقًا)، استيراد `integration` من الوحدات التجارية، بوابة CI المعمارية الفاشلة حاليًا، وطبقة الأمان المعتمدة على خريطة ثابتة في الذاكرة.
- **ما يمنع الثقة / الجاهزية:** فشل `go test ./tests/architecture/...` على الفرع الرئيسي `main` وغياب تنفيذ فعلي لـ 6 وحدات خلف مجلدات `internal/` الفارغة.
- **ما يجب معالجته أولًا:** (1) فك ارتباط `fulfillment`/`invoicing` بـ `integration` (`ARCH-002`)، (2) إصلاح ثغرات `security` (`ARCH-004`)، (3) خطة تدريجية لإزالة الـ `JOIN` العابرة للوحدات (`ARCH-001`) حتى تصبح `tests/architecture` خضراء في CI.
- **مقايضات مهمة تتطلب قرارًا:** حسم ما إذا كان استدعاء `Public API` داخل نفس معاملة `UnitOfWork` (عبر تمرير `db.Tx` أو لقطات Read Model) هو النمط المعتمد بدل الـ `JOIN` المباشر، لتجنب تضخم زمن الاستجابة دون التضحية بحدود الوحدات.
