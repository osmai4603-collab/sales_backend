# تقرير التدقيق المعماري المستقل (Independent Software Architecture Review)

> **المشروع / المستودع:** `sales_backend` (`github.com/osmai4603-collab/sales_backend`)  
> **المراجعة / Commit:** `15f28ee` وبالإصلاحات اللاحقة المراجعة والمثبتة في المستودع
> **تاريخ المراجعة:** 2026-12-08  
> **الدور النشط:** مدقق معماري مستقل (`Independent Software Architecture Auditor`)  
> **النطاق:** المستودع بالكامل (`cmd/`, `internal/`, `integration/`, `migrations/`, `tests/`, `configs/`, `docs/`)  
> **نمط المراجعة:** تدقيق فقط (`Audit-only`) — فحص ساكن للقراءة فقط دون تنفيذ اختبارات أو تعديل كود  
> **خط الأساس (`Baseline`):** `Baseline unavailable` — هذه المراجعة تؤسس نقطة المرجع الأولى؛ لا يُدّعى أي تحسن أو تراجع تاريخي.

---

## 1. التقييم التنفيذي (Executive Assessment)

- **التقييم العام:**  
  المشروع يمتلك **تصميماً ورقياً وتوثيقياً متقدماً جداً** (`Modular Monolith + Selective DDD + Hexagonal`)، لكن **التنفيذ الفعلي في الكود ينحرف بشكل جوهري وخطير عن المعمارية المعلنة**. البنية الفعلية هي **Monolith مترابط في طبقة قاعدة البيانات (`Shared-Database Monolith`)** مع فجوات حادة في عزل الوحدات، وأمان الوصول (`RBAC`)، وتنفيذ طبقة التطبيق (`Application Layer`)، والاعتماد على بدائل في الذاكرة (`In-Memory Stubs`) لوحدات أساسية داخل خادم الـ API.

- **المعمارية المرصودة فعلياً (Evidence-Based Observed Architecture):**  
  نظام Go أحادي النشر (`Single Repository`) يضم 3 نقاط دخول تشغيلية (`cmd/api`, `cmd/worker`, `cmd/admin`) بالإضافة إلى محاكي (`cmd/accountant-mock`)، فوق قاعدة بيانات PostgreSQL واحدة (`14` ملف هجرة). رغم وجود `14` مجلداً تحت `internal/modules/` و`8` حزم `domain/` نقية، إلا أن:
  1. الوحدات التجارية الخلفية (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`) تتجاوز حدود الوحدات عبر استعلامات SQL و`JOIN` وتحديثات مباشرة على جداول وحدات أخرى.
  2. أربع وحدات (`customers`, `catalog`, `pricing`, `quotations`) تعمل في `cmd/api` كمحركات ذاكرة (`In-Memory`) أو حاسبات مجردة بلا محولات PostgreSQL، بينما تقرأ `orders` جداولها من PostgreSQL مباشرة.
  3. طبقة `cmd/worker` و`internal/platform/eventbus` تستحوذان على مسؤوليات وحدة `integration`، بينما تظل حزم `client` و`outbox` و`reconciler` داخل `integration` مجرد ملفات `doc.go` فارغة.

- **إحصاء النتائج حسب الخطورة (Finding Counts):**
  - **حرج (`Critical`):** `3` (`ARCH-001`, `ARCH-002`, `ARCH-003`)
  - **مرتفع (`High`):** `4` (`ARCH-004`, `ARCH-005`, `ARCH-006`, `ARCH-007`)
  - **متوسط (`Medium`):** `3` (`ARCH-008`, `ARCH-009`, `ARCH-010`)
  - **منخفض (`Low`):** `0`
  - **معلوماتي (`Informational`):** `1` (`ARCH-011`)

- **أعلى المخاطر والقرارات المطلوبة فوراً:**
  1. **ثغرة تفويض شاملة (`ARCH-002`):** غياب فحص الصلاحيات (`RBAC`) على أكثر من 20 مسار HTTP حساس، مما يسمح لأدوار مقيدة (مثل `Sales Auditor` أو `Cashier`) بإنشاء أوامر وفواتير واعتمادها.
  2. **انفصام بين API وقاعدة البيانات (`ARCH-003`):** تشغيل `customers` و`catalog` و`quotations` في الذاكرة داخل `cmd/api` مع انعدام عزل المستأجرين (`Tenant Isolation`) في دوال القراءة في الذاكرة.
  3. **انهيار عزل البيانات (`ARCH-001`):** اختراق ملكية الجداول (`Table Ownership`) بالوصول والتعديل المباشر عبر الوحدات، مما يجعل اختبارات المعمارية الحالية (`boundaries_test.go`) تعطي **أماناً زائفاً** (`ARCH-004`).

- **حدود النطاق والمناطق غير المفحوصة:**  
  تمت قراءة وتحليل الوحدات الأساسية ونقاط الدخول والمنصة والوثائق الحاكمة ومخططات SQL. لم تُقرأ جميع أسطر ملفات الاختبارات التشغيلية أو جميع وثائق `docs/plans/` و`docs/references/` التفصيلية لأنها خطط ومراجع وليست كوداً تنفيذياً.

- **قيود التنفيذ الآمن (`Safe-Execution Limitations`):**  
  التزاماً ببروتوكول الفحص الساكن الآمن (`SAFE_EXECUTION_PROTOCOL.md`)، لم يتم تشغيل `go test` أو `docker compose` أو أي أوامر تعدّل البيئة أو تتصل بقواعد بيانات. تم استخدام `go list` فقط لتحليل الاعتماديات الساكنة.

---

## 2. أهداف النظام وسمات الجودة (System Goals and Quality Attributes)

- **الغرض والقدرات الحرجة:** إدارة دورة المبيعات التجارية (`Order-to-Cash / O2C`): العملاء، الكتالوج، التسعير، عروض الأسعار، الائتمان، أوامر البيع، التسليم، الفوترة والإشعارات الدائنة/المدينة، التحصيل والاسترداد، المرتجعات، التقارير، والتكامل المحاسبي غير المتزامن مع `accountant_integration`.
- **المستخدمون والجهات الفاعلة:** `Sales Representative`, `Sales Manager`, `Sales Accountant`, `Cashier`, `Sales Auditor`, `Integration Operator`, `System Administrator`، بالإضافة إلى النظام الخارجي `accountant_integration`.
- **القيود وبيئة التشغيل:** Go `1.26.3`، `pgx/v5`، `shopspring/decimal`، قاعدة بيانات PostgreSQL مستقلة (`Database per Sector`)، نشر كحاويات عبر Docker (`api`, `worker`, `migrate`, `accountant-mock`).

| سمة الجودة / الهدف | الحالة | المصدر | سيناريو / معيار القياس | الدعم المعماري / الدليل | الفجوة أو المقايضة | الثقة |
| --- | --- | --- | --- | --- | --- | --- |
| **سلامة البيانات المالية والدقة العشرية (`Data Integrity`)** | `Explicit` | `SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md` | منع استخدام `float`؛ تطابق سطور الفواتير والضرائب والخصومات | استخدام `shopspring/decimal` و`numeric` في PostgreSQL و`acl.go` | تعديل جداول `orders` مباشرة من `fulfillment` و`invoicing` يخلق تداخلاً في التزامن والملكية (`ARCH-001`) | عالية |
| **العزل المنطقي للوحدات (`Modularity & Encapsulation`)** | `Explicit` | `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md` | منع استيراد التفاصيل الداخلية ومنع استعلام جداول وحدة أخرى | وجود `internal/domain/` نقي في 8 وحدات و`boundaries_test.go` | فشل تام في عزل SQL (`ARCH-001`)، و26 حزمة فرعية فارغة (`ARCH-007`)، واختبار حدود ناقص (`ARCH-004`) | عالية |
| **الأمان وفصل المهام (`Security, RBAC, SoD, Tenant Isolation`)** | `Explicit` | `docs/analysis/14-security.md` | فرض RBAC على كل عملية، SoD على الاعتمادات، وعزل `tenant_id`/`company_id` | `JWTClaimsMiddleware` و`security.Authorizer` و`audit_logs` | `Authorize` غائب في ~90% من مسارات API (`ARCH-002`)؛ وحدات الذاكرة تفتقر لعزل المستأجرين (`ARCH-003`) | عالية |
| **الاعتمادية والتكامل غير المتزامن (`Reliability & Availability`)** | `Explicit` | `SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md` | استمرار البيع عند توقف المحاسبة عبر `Transactional Outbox` ومنع التكرار | جدول `integration_outbox`، `FOR UPDATE SKIP LOCKED`، `idempotency_key`، `ordering_key` | منطق الـ Worker مكدس في `cmd/worker/main.go` مع خطر انتهاء مهلة القفل `60s` قبل إتمام دفعة `25` حدثاً (`ARCH-005`, `ARCH-008`) | عالية |
| **القابلية للاختبار (`Testability`)** | `Explicit` | `IMPLEMENTATION_PLAN_V1.md` | اختبار كل وحدة عبر واجهتها العامة وعزل `domain/` | حزم `domain/` نقية وقابلة للاختبار بمعزل عن DB | تضخم محولات Postgres بـ SQL عابر للوحدات يجعل اختبار العزل مستحيلاً دون قاعدة بيانات كاملة (`ARCH-007`) | عالية |
| **الأداء وقابلية التوسع (`Performance & Scalability`)** | `Unknown` | — | لا توجد أهداف زمن استجابة (`SLO/SLA`) أو أحجام حركة معلنة | وجود `pgxpool` (`MaxConns=20`) و`FOR UPDATE SKIP LOCKED` | `ARCH-008` عولج بصفحات مزامنة ائتمان محدودة، وتزامن أقصاه خمسة، ومهلة كلية للدورة؛ يلزم تحقق التشغيل بعد النشر | متوسطة |

---

## 3. مصفوفة تغطية المستودع (Repository Coverage Matrix)

| المنطقة (`Area`) | النطاق المتوقع | الحالة | الأدلة المفحوصة | الاستثناءات / الفجوات | السبب / القيود |
| --- | --- | --- | --- | --- | --- |
| **هيكل المستودع والملفات المرجعية** | `go.mod`, `Makefile`, `docker-compose.phase6.yml`, `configs/` | `Inspected` | قراءة كاملة لجميع الملفات المذكورة | — | مكتمل |
| **نقاط الدخول (`cmd/`)** | `api`, `worker`, `admin`, `accountant-mock` | `Inspected` | قراءة كاملة لـ `cmd/api/main.go`, `cmd/worker/main.go`, `cmd/admin/main.go` | فحص `cmd/accountant-mock` عبر `go list` فقط | محاكي اختباري خارج نطاق الإنتاج |
| **القاعدة والمنصة (`internal/platform/`)** | `db`, `eventbus`, `server`, `observability`, `clock`, `money`, `migrate` | `Inspected` | قراءة `db.go`, `eventbus.go`, `server.go`, `observability.go` وفحص اعتماديات الباقي عبر `go list` | لم تُقرأ تفاصيل `migrate.go` و`money.go` سطراً بسطر | كافٍ لتقييم الحدود والاعتماديات |
| **الوحدات التجارية والداعمة (`internal/modules/`)** | الـ 14 وحدة + `internal/credit/` | `Inspected` | قراءة واجهات الجذر، محولات Postgres الرئيسية، `orders/events.go`, `return_handler.go`, `acl.go`, `recorder.go`, `sales_reporting/doc.go` | لم تُقرأ كل سطور ملفات `domain/*_test.go` | التركيز على البنية والحدود والتدفقات |
| **التكامل الجذري (`integration/`)** | `integration/internal/acl/ordering_key.go` | `Inspected` | قراءة كاملة للملف | — | مكتمل |
| **قاعدة البيانات (`migrations/`)** | `0001` – `0014` | `Partial` | فحص جميع علاقات `REFERENCES` عبر `grep` | لم تُقرأ تعريفات الفهارس والـ Triggers التفصيلية | كافٍ لرصد الترابط العابر للوحدات |
| **الاختبارات (`tests/`)** | `boundaries_test.go`, `acceptance_test.go`, `accounting_contract_test.go` | `Partial` | قراءة كاملة لـ `boundaries_test.go` وجزئية لـ `acceptance_test.go` | لم يُنفذ `go test` الفعلي | التزام ببروتوكول الفحص الساكن الآمن |
| **التوثيق والتحليلات (`docs/`)** | الوثائق الحاكمة، `docs/analysis/*`, `docs/reports/*`, `docs/evidences/*` | `Partial` | قراءة `README.md`, `GOVERNANCE`, `SPEC_V1`, `IMPLEMENTATION_PLAN_V1`, `MODULE_ANALYSIS`, `11-integration`, `14-security`, `PHASE6_RELEASE_READINESS` | لم تُقرأ جميع ملفات `01`–`13` و`plans/` فردياً | كافٍ لتحديد الانحراف بين التوثيق والكود |

> **ملاحظة التغطية:** التغطية ليست مقياس جودة، ولم يتم احتساب نسبة مئوية إجمالية لأن وحدات التحليل غير متجانسة الحجم.

---

## 4. خريطة النظام والمعمارية (System and Architecture Map)

- **المكونات والمسؤوليات الفعلية:**
  - `cmd/api`: خادم HTTP يجمع تهيئة الاعتماديات (`Composition Root`) وجميع معالجات المسارات الـ 25+ واستعلامات `/metrics` مباشرة.
  - `cmd/worker`: عملية خلفية تنفذ 3 حلقات متزامنة (`publisherLoop`, `statusPollerLoop`, `creditSyncLoop`) مع SQL مباشر وHTTP مباشر.
  - `cmd/admin`: أداة CLI لتطبيق الهجرات (`migrate`) وإعادة تشغيل المصالحة (`reconcile`) وDLQ (`dlq-replay`) عبر SQL مباشر.
  - `internal/modules/*`: 14 مجلداً مقسمة نظرياً إلى:
    - وحدات بـ Postgres + Domain نقي: `orders`, `fulfillment`, `invoicing`, `payments`, `returns` (تحوي أيضاً نسخاً في الذاكرة غير مستخدمة في `cmd/api`).
    - وحدات في الذاكرة / منطق نقي فقط في `cmd/api`: `customers`, `catalog`, `pricing`, `quotations`.
    - وحدات أفقية: `security` (RBAC/SoD/JWT/Webhook), `audit` (Postgres Append-Only + Redaction).
    - وحدات منقوصة أو مبعثرة: `credit` (مقسمة بين `internal/modules/credit` و`internal/credit`)، `integration` (تحتوي ACL فقط في `internal/modules/integration` + نسخة مكررة جزئياً في `integration/internal/acl`)، `sales_reporting` (تحتوي `ReportingQueries` و`RegisterProjectionHandlers` داخل `doc.go`).
- **مخازن البيانات والملكية:** قاعدة بيانات PostgreSQL واحدة (`14` هجرة، من `0001` إلى `0014`). نظرياً كل وحدة تملك جداولها، وعملياً معظم المحولات تقرأ أو تعدل جداول وحدات أخرى، مع وجود قيود `FOREIGN KEY` عبر الوحدات في SQL.
- **الأنظمة الخارجية:** `accountant_integration` عبر HTTP (`POST /v1/inbound/sales/events`, `GET /v1/inbound/sales/events/{event_id}`, `GET /v1/outbound/customers/{customer_ref}/exposure`).
- **نموذج الرسم البياني للاعتماديات (`Dependency Graph`):**
  - مستوى التحليل: حزم Go (`Go Packages`) عبر `go list`.
  - الاتجاه: `consumer -> dependency` (المستهلك يعتمد على التبعية).
  - الروابط الديناميكية/غير المباشرة: تسجيل مستمعات `EventBus` في `cmd/api/main.go` (`orders.RegisterEventListeners`, `invoicing.RegisterReturnApprovalHandler`, `sales_reporting.RegisterProjectionHandlers`)، بالإضافة إلى الاقتران الضمني عبر جداول PostgreSQL المشتركة.

---

## 5. نقاط القوة المعمارية المثبتة (Demonstrated Architecture Strengths)

| نقطة القوة | الدليل من الكود | القيمة العملية / سمة الجودة المدعومة |
| :--- | :--- | :--- |
| **نقاء طبقة المجال (`Pure Domain`) في 8 وحدات** | `internal/modules/{orders,fulfillment,invoicing,payments,returns,pricing,quotations,credit}/internal/domain/*.go` لا تستورد `pgx` أو `net/http` (مؤكد عبر `go list`) | حماية قواعد العمل والحسابات العشرية (`shopspring/decimal`) وسهولة اختبارها بمعزل عن البنية التحتية |
| **تطبيق فعلي لـ Transactional Outbox وSKIP LOCKED** | `internal/platform/eventbus/eventbus.go:98-108` و`cmd/worker/main.go:85-100` | ضمان عدم ضياع أحداث المحاسبة عند تعطل `accountant_integration` ومنع معالجة الحدث مرتين بين العمال |
| **طبقة ACL صارمة في `integration` وقواعد عزل المفتاح** | `internal/modules/integration/internal/acl/acl.go:107-261` | التحقق من توازن الإجماليات، منع `supplier_ref`، وبناء `ordering_key` و`idempotency_key` معزولين بالمستأجر والشركة |
| **تنقيح البيانات الحساسة في التدقيق (`Audit Redaction`)** | `internal/modules/audit/internal/postgres/recorder.go:238-320` | حماية سجل `audit_logs` من تسريب حقول `password`, `token`, `secret`, `api_key` باستخدام Reflection |
| **قابلية التتبع والتشغيل الأساسي (`Health/Readiness/Metrics`)** | `internal/platform/server/server.go:40-41,72-90` و`cmd/api/main.go:62-77` | توفير نقاط فحص الجاهزية ومؤشرات Prometheus لطابور Outbox وDLQ والمصالحة |

---

## 6. مقاييس المعمارية وخط الأساس (Architecture Metrics and Baseline / Trends)

- **خط الأساس:** `Baseline unavailable — this review establishes the initial reference point. No historical improvement or regression is claimed.`

| المقياس / السؤال | النطاق ونموذج الرسم | التعريف / الصيغة | الأداة / الطريقة | التاريخ / المراجعة | النتيجة | التفسير | مقارنة الأساس | القيود |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **الاعتمادية الصادرة والواردة (`Ca`, `Ce`, `Instability`)** | حزم Go في `./cmd/...`, `./internal/...`, `./integration/...` (`consumer -> dependency`، حواف مباشرة داخل المشروع فقط) | `Ca` = المستهلكون المباشرون؛ `Ce` = التبعيات المباشرة الداخلية؛ `I = Ce / (Ca + Ce)` | `go list -f '{{.ImportPath}} \| {{join .Imports ", "}}' ./cmd/... ./internal/... ./integration/...` (تحليل يدوي للمخرجات) | 2026-12-08 / `15f28ee` | `cmd/api`: `Ce=17, Ca=0, I=1.00`<br>`platform/db`: `Ce=0, Ca=11, I=0.00`<br>`platform/eventbus`: `Ce=1, Ca=11, I=0.09`<br>`modules/audit`: `Ce=2, Ca=6, I=0.25`<br>`modules/security`: `Ce=3, Ca=7, I=0.30`<br>`platform/observability`: `Ce=1 (security), Ca=1, I=0.50` | `cmd/api` نقطة تجميع مركزية (`Ce=17`). `security` و`audit` و`db` و`eventbus` نوى مستقرة (`I <= 0.30`). **شذوذ:** `platform/observability` يعتمد على `modules/security`! | `N/A` | يقيس استيراد Go فقط؛ لا يكشف الاقتران الضمني عبر SQL |
| **دورات الاعتماد (`Dependency Cycles`)** | حزم Go في المشروع (`./cmd/...`, `./internal/...`, `./integration/...`) | المكونات المترابطة بقوة (`SCC > 1`) | مترجم Go + فحص مخرجات `go list` | 2026-12-08 / `15f28ee` | `0` دورات على مستوى حزم Go | يمنعها مترجم Go، لكن هناك **ترابط ثنائي الاتجاه فعلياً عبر SQL والأحداث** بين `orders` و`fulfillment`/`invoicing`/`payments` | `N/A` | لا يشمل الاعتماديات غير المباشرة عبر قاعدة البيانات |
| **الحزم الفارغة (`Empty Placeholder Packages`)** | حزم `internal/modules/*/internal/*` | عدد الحزم التي لا تحتوي إلا على `doc.go` (بلا استيرادات أو منطق) | مخرجات `go list` + `find` | 2026-12-08 / `15f28ee` | `26` حزمة فارغة من أصل `54` حزمة داخل `internal/modules/` | يثبت أن هيكلة `application/` و`adapters/` و`outbox/` و`reconciler/` هيكلية شكلية في معظم الوحدات | `N/A` | — |
| **تغطية SQL العابر للحدود (`Cross-Module Table Access`)** | جميع ملفات `.go` الإنتاجية مقابل ملكية الجداول المعلنة في `docs/analysis/01-14` | عدد الوحدات/نقاط الدخول التي تقرأ أو تعدل جداول وحدة أخرى | `grep -rnE` على استعلامات SQL ومراجعة المصدر | 2026-12-08 / `15f28ee` | `8` مكونات تخترق حدود الجداول (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `cmd/worker`, `cmd/api`, `cmd/admin`) | انتهاك منهجي واسع للضابط 6 و9 من وثيقة الحوكمة | `N/A` | فحص يدوي/نصي للاستعلامات الثابتة |
| **الأداء الفعلي وزمن الاستجابة / تغطية الاختبارات** | نظام التشغيل والاختبارات | — | `Not measured` | 2026-12-08 / `15f28ee` | `Not measured` | لم تُنفذ اختبارات التشغيل أو قواعد البيانات التزاماً بـ `Safe Execution` | `N/A` | يتطلب بيئة اختبار معزولة مع PostgreSQL |

---

## 7. النتائج التفصيلية (Findings)

### ARCH-001 — انهيار حدود ملكية البيانات عبر الوحدات وتعديل جداول الغير مباشرة في SQL

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `Critical`
- **الثقة (`Confidence`):** `High` — تم التحقق مباشرة من استعلامات SQL في محولات Postgres ونقاط الدخول.
- **حالة دورة الحياة:** `Open`
- **الاحتمالية (`Likelihood`):** `5` — أفق التقييم: دورة التغيير أو الإطلاق القادمة (التأثير قائم فعلياً في كل معاملة).
- **الأثر (`Impact`):** `5` — يهدد مبدأ عزل الوحدات الأساسي، ويسبب تضارب كتابة مزدوجة (`Double Write`) وتكسّر متسلسل عند أي تعديل مخطط.
- **مؤشر المخاطرة (`Risk Index`):** `25` (`Critical`)
- **نطاق التأثير (`Blast Radius`):** النظام بأكمله (الطبقة التجارية + العمال + قاعدة البيانات).
- **جهد الإصلاح:** `XL` — يتطلب بناء Public APIs ومستودعات حقيقية للوحدات وفصل التحديثات عبر الأحداث أو العقود.
- **حالة التحقق:** `Static evidence only`
- **المكونات المتأثرة:** `orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `cmd/worker`, `cmd/api`, `cmd/admin`, `migrations/*`.
- **الحدود المتأثرة:** `Data Ownership`، `Module Encapsulation`، `Maintainability`.
- **الحالة المرصودة (حقائق):**
  1. `orders/internal/adapters/postgres/service.go`: يقرأ مباشرة من `customers` (سطر 74)، و`discount_rules` (سطر 101)، ويعمل `JOIN` رباعي على `products`, `units_of_measure`, `price_list_items`, `price_lists` (أسطر 118-130)، ويقرأ `credit_limits` و`credit_exposure_snapshots` (أسطر 224-247).
  2. `fulfillment/internal/adapters/postgres/service.go`: يقفل ويعدل مباشرة `sales_order_lines.delivered_quantity` (سطر 100) و`sales_orders.fulfillment_status` (سطر 139)، ثم ينشر أحداث `DeliveryRecorded`/`OrderFulfillmentCompleted` (أسطر 156-160) التي تعيد `orders/events.go` (أسطر 18-37) تنفيذ `UPDATE sales_orders` لها في نفس المعاملة! كما ينفذ `buildDeliveryWirePayload` (أسطر 176-189) `JOIN` على 7 جداول عبر 4 وحدات.
  3. `invoicing/internal/adapters/postgres/service.go`: يقفل `sales_orders` و`sales_order_lines` (أسطر 93-123) ويعدل `sales_order_lines.invoiced_quantity` (سطر 272)، ويربط `customers` (أسطر 322, 418)، و`return_handler.go` يقرأ `sales_returns` و`sales_return_lines` و`customers` مباشرة (أسطر 19, 49, 95).
  4. `orders/events.go` (أسطر 78-108): يستعلم `sales_invoices` و`payment_allocations` مباشرة في `updateOrderPaymentStatusSQL`.
  5. `payments` و`returns`: يقرآن `customers`, `sales_invoices`, `credit_notes`, `delivery_lines`, `sales_order_lines` مباشرة.
  6. `cmd/worker/main.go`: يعدل `sales_invoices`, `credit_notes`, `debit_notes` مباشرة (أسطر 593-605) ويقرأ `customers` (سطر 503).
- **الأدلة المضادة المدروسة:** الدافع العملي الواضح هو تجنب استدعاءات N+1 أو ضمان قفل `FOR UPDATE` في معاملة واحدة في PostgreSQL. لكن هذا تم على حساب **هدم حدود الوحدات بالكامل** ودون توثيقه كاستثناء معماري في أي ADR، مع التناقض الصريح مع الضابط 6 في `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md`.
- **سيناريو الفشل / التغيير:** أي تعديل في بنية جدول `sales_order_lines` أو `customers` أو تغيير سياسة تسعير في `pricing` سيكسر `orders` و`fulfillment` و`invoicing` و`returns` و`cmd/worker` في آنٍ واحد دون أي إنذار من المترجم أو `boundaries_test.go`. كما أن التعديل المزدوج لـ `sales_orders.fulfillment_status` يخلق خطر تعارض منطقي إذا تغيرت شروط التحديث في أحد المكانين دون الآخر.
- **التوصية:**
  - *احتواء فوري:* إزالة الكتابة المزدوجة في `fulfillment` أو `orders/events.go` وتوحيد مالك تحديث `sales_orders`؛ ونقل تحديث `accounting_status` في `cmd/worker` عبر واجهة عامة في `invoicing`.
  - *إصلاح هيكلي:* حصر استعلامات كل وحدة في جداولها، واستبدال الـ `JOIN` العابرة للوحدات إما بـ **Read Models/Projections محلية** أو استدعاء **Public API/Ports** الخاصة بالوحدة المالكة، وإدخال فحص SQL آلي في CI.
- **معايير التحقق:** عدم وجود أي اسم جدول خارج ملكية الوحدة في `internal/modules/<name>/` و`cmd/`، واجتياز اختبار آلي لملكية الجداول.

---

### ARCH-002 — غياب فرض الصلاحيات (`RBAC`) على أكثر من 90% من مسارات API والعمليات التجارية

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `Critical`
- **الثقة (`Confidence`):** `High` — تم التحقق بـ `grep -rn "Authorize("` على المستودع بأكمله.
- **حالة دورة الحياة:** `Mitigated in code; deployment verification pending`
- **الاحتمالية (`Likelihood`):** `5` — أي مستخدم مصادق بـ JWT صالح (بغض النظر عن دوره) يمكنه استدعاء نقاط النهاية غير المحمية في التشغيل العادي.
- **الأثر (`Impact`):** `5` — خرق مباشر للضوابط المالية والأمنية (`BR-SEC-01`, `BR-SEC-03`, `BR-SEC-04`)، وإمكانية إنشاء/اعتماد فواتير أو مرتجعات أو إشعارات دائنة من أدوار غير مخولة.
- **مؤشر المخاطرة (`Risk Index`):** `25` (`Critical`)
- **نطاق التأثير (`Blast Radius`):** جميع العمليات التجارية والمالية عبر HTTP API.
- **جهد الإصلاح:** `S` — إضافة Middleware أو فحص `security.Authorizer().Authorize` عند كل مسار/عملية.
- **حالة التحقق:** `HTTP authorization tests with signed JWTs and invoice-service authorization tests pass`
- **المكونات المتأثرة:** `cmd/api/main.go`, `internal/modules/{customers,catalog,pricing,quotations,orders,fulfillment,invoicing,payments,returns}`.
- **الحدود المتأثرة:** `Security & Trust Boundaries`، `Authorization Responsibility`.
- **الحالة المرصودة عند إعداد التقرير (قبل المعالجة):**
  1. `security.JWTClaimsMiddleware` (`cmd/api/main.go:59`) يتحقق فقط من صحة توقيع JWT ووجود `user_id`, `tenant_id`, `company_id`.
  2. استدعاء `Authorize(ctx, permission)` موجود **فقط في موضعين**: `cmd/api/main.go:563` (لتقارير `sales.read`) و`orders/internal/adapters/postgres/service.go:483` (`sales.approve` داخل `ApproveOrder`).
  3. جميع المسارات الأخرى في `cmd/api/main.go:101-500` (إنشاء/تعديل عملاء، منتجات، تسعير، عروض، إنشاء/تأكيد/إلغاء أوامر، تسليمات، إنشاء/اعتماد فواتير، إشعارات دائنة/مدينة، مدفوعات، دفعات مقدمة، استردادات، طلب/اعتماد/رفض مرتجعات) **لا تستدعي `Authorize` مطلقاً**.
  4. في `invoicing/internal/adapters/postgres/service.go:231`، يتم فحص `CheckSegregationOfDuties` فقط دون فحص `Authorize(ctx, "sales.approve")`؛ وبالتالي أي مستخدم آخر (حتى `Sales Auditor` أو `Cashier`) يمكنه اعتماد وترحيل فاتورة لم ينشئها!
- **الأدلة المضادة المدروسة:** يوجد `security_test.go` يختبر `Authorizer` في العزلة، مما يعطي انطباعاً بوجود RBAC، لكنه غير موصول بمسارات التنفيذ الفعلية باستثناء موضعين.
- **سيناريو الفشل / التغيير:** مستخدم بدور `Sales Auditor` (المفترض أن يكون للقراءة فقط حسب `security.go:54-59`) يرسل `POST /api/v1/invoices/{id}/approve` أو `POST /api/v1/credit-notes` ويتم تنفيذ العملية بنجاح وإرسالها للمحاسبة.
- **التوصية:** فرض `Authorize(ctx, permission)` بشكل إلزامي على مستوى طبقة التوجيه في `cmd/api` (أو عبر Decorator/Middleware لكل مسار) وأيضاً داخل طبقة التطبيق لكل وحدة، بحيث يكون الرفض الافتراضي (`Deny-by-Default`) هو القاعدة.
- **معايير التحقق:** اختبارات HTTP لكل مسار تتحقق من عودة `403 Forbidden` للأدوار غير المخولة (مثل `Sales Auditor` و`Cashier` و`Integration Operator`) على عمليات الكتابة والاعتماد. اجتازت الاختبارات هذه المعايير للمسارات الحالية.
- **سجل المعالجة:** رُبطت مسارات `/api/v1` الثلاثون بصلاحية محددة، وتمنع اختبارات HTTP كل دور من الأدوار المقيدة من تنفيذ مسارات الكتابة. أضيف فحص داخل طبقة خدمة الفواتير للإنشاء والاعتماد والترحيل والإشعارات الدائنة والمدينة. يلزم التحقق بعد النشر على بيئة التشغيل.

---

### ARCH-003 — انفصام التشغيل: وحدات أساسية تعمل في الذاكرة (`In-Memory`) في `cmd/api` مع غياب عزل المستأجرين

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `Critical`
- **الثقة (`Confidence`):** `High` — مؤكد في `cmd/api/main.go` وملفات الوحدات المعنية.
- **حالة دورة الحياة:** `Open`
- **الاحتمالية (`Likelihood`):** `5` — يحدث بمجرد تشغيل `cmd/api` واستخدام مسارات العملاء أو الكتالوج أو العروض.
- **الأثر (`Impact`):** `4` — ضياع البيانات عند إعادة التشغيل، فشل إنشاء الأوامر المرتبطة بعملاء/منتجات أنشئت عبر API، وتسريب بيانات عبر المستأجرين (`Cross-Tenant Data Leak`) في الذاكرة.
- **مؤشر المخاطرة (`Risk Index`):** `20` (`Critical`)
- **نطاق التأثير (`Blast Radius`):** وحدات `customers`, `catalog`, `pricing`, `quotations`، وتدفق `orders`/`invoicing`/`returns` عبر HTTP.
- **جهد الإصلاح:** `L`
- **حالة التحقق:** `Static evidence only`
- **المكونات المتأثرة:** `cmd/api/main.go`, `internal/modules/customers/customers.go`, `internal/modules/catalog/catalog.go`, `internal/modules/quotations/quotations.go`, `internal/modules/pricing/pricing.go`.
- **الحالة المرصودة (حقائق):**
  1. `cmd/api/main.go:79-82` يهيئ: `customers.NewCustomerFacade()`, `catalog.NewCatalogService()`, `pricing.NewPricingEngine()`, `quotations.NewQuotationService(...)`. جميعها تخزن البيانات في `map` في الذاكرة أو لا تتصل بـ PostgreSQL (ومجلدات `internal/postgres/` و`internal/adapters/` داخلها تحوي `doc.go` فارغة فقط).
  2. في المقابل، `orders` (`cmd/api/main.go:94`) يستخدم `NewPostgresOrderService` الذي يبحث عن العملاء والمنتجات والأسعار في جداول PostgreSQL! أي عميل يُنشأ عبر `POST /api/v1/customers` غير موجود في قاعدة البيانات عند إنشاء أمر عبر `POST /api/v1/orders`.
  3. دوال القراءة والتعديل في الذاكرة لا تتحقق من `tenant_id`/`company_id`:
     - `customers.go:167`: `GetCustomerProfile(ctx, id)` و`ChangeCustomerStatus(ctx, id, status)` تبحث بـ `id` فقط دون مطابقة `auth.TenantID`/`auth.CompanyID`.
     - `catalog.go:115-135`: `GetSellableItems(ctx)` ترجع منتجات **جميع المستأجرين والشركات**!
     - `catalog.go:94`: تكرار `SKU` يعيد خطأ مضللاً `ErrInvalidTaxCode`.
  4. `cmd/api/main.go:317` يمرر `nil, nil, nil` إلى `invoicingService.CreateInvoice` و`cmd/api/main.go:442` يمرر `nil, nil` إلى `returnsService.RequestReturn`، و`cmd/api/main.go:292-301` يطلب من عميل HTTP تمرير `OrderStatus`, `Ordered`, `Delivered` في جسم الطلب!
- **الأدلة المضادة المدروسة:** وجود محولات Postgres لوحدات `orders`–`returns` يعني أن الفريق وصل إليها في Phase 4 ولم يستبدل واجهات Phase 3 (`customers`, `catalog`, `quotations`, `pricing`) بمحولات PostgreSQL الفعلية.
- **سيناريو الفشل / التغيير:** مستخدم من المستأجر `A` يستدعي `GET /api/v1/products` فيرى منتجات المستأجر `B`، أو ينشئ عميلاً ثم يفشل `POST /api/v1/orders` لأن العميل غير موجود في PostgreSQL.
- **التوصية:** تنفيذ محولات PostgreSQL الفعلية للوحدات الأربع (`customers`, `catalog`, `pricing`, `quotations`) وتقييد جميع الاستعلامات بـ `security.ExtractScope(ctx)`، وإزالة المعاملات الزائدة من واجهات `invoicing`/`fulfillment`/`returns` التي تمرر قيم `nil` أو حقولاً من العميل.
- **معايير التحقق:** استمرارية بيانات العملاء والمنتجات وعروض الأسعار عبر إعادة تشغيل `cmd/api`، ونجاح اختبارات عزل المستأجرين على جميع المسارات.

---

### ARCH-004 — اختبارات المعمارية (`boundaries_test.go`) قاصرة وتمنح ثقة زائفة بسلامة الحدود

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `High`
- **الثقة (`Confidence`):** `High` — قراءة كاملة لملف `tests/architecture/boundaries_test.go`.
- **حالة دورة الحياة:** `Open`
- **الاحتمالية (`Likelihood`):** `5` — الخوارزمية الحالية تتجاهل بالفعل الانتهاكات القائمة اليوم.
- **الأثر (`Impact`):** `4` — فشل بوابة الجودة (`Phase 6 Gate`) في اكتشاف انحرافات المعمارية الحقيقية.
- **مؤشر المخاطرة (`Risk Index`):** `20` (`High`)
- **نطاق التأثير (`Blast Radius`):** حوكمة المستودع بالكامل وخط الـ CI.
- **جهد الإصلاح:** `M`
- **حالة التحقق:** `Static evidence only`
- **المكونات المتأثرة:** `tests/architecture/boundaries_test.go`.
- **الحالة المرصودة (حقائق):**
  1. `boundaries_test.go:45` يفحص `./internal/modules/...` فقط، ويستثني `cmd/...`, `internal/platform/...`, `internal/credit/...`, `integration/...`.
  2. نتيجة هذا الاستثناء، لم يكتشف الاختبار استيراد `internal/platform/observability` لوحدة `internal/modules/security`، ولا استعلامات SQL المباشرة في `cmd/api`, `cmd/worker`, `cmd/admin`.
  3. لا يوجد أي فحص لملكية الجداول (`SQL Boundary Check` المنصوص عليه في `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md` البند 3 من القسم 4)، رغم أن الوثيقة تجعله إلزامياً.
  4. فحص `isForbiddenDomainImport` (سطر 63) يقتصر على المسارات التي تحتوي `/internal/domain`، بينما وحدات مثل `customers`, `catalog`, `audit`, `security`, `sales_reporting` تضع منطقها في الجذر مباشرة دون `/internal/domain`.
- **الأدلة المضادة المدروسة:** وجود `boundaries_test.go` في `Makefile` و`.github/workflows/phase6.yml` يوفر حماية أساسية لدورة الاعتماديات بين جذور الوحدات، لكنه غير كافٍ مقارنة بضوابط الحوكمة التسعة.
- **سيناريو الفشل / التغيير:** يضيف مطور استعلام `JOIN` عابر للوحدات أو استيراداً من `internal/platform` إلى `internal/modules`، ويجتاز `make phase6` بنجاح تام.
- **التوصية:** توسيع `boundaries_test.go` ليشمل `./cmd/...` و`./internal/...` و`./integration/...`، ومنع استيراد `internal/platform/*` لأي حزمة في `internal/modules/*`، وإضافة فحص AST/Regex لملكية الجداول في استعلامات SQL.
- **معايير التحقق:** فشل `boundaries_test.go` آلياً عند وجود استعلام SQL لجدول غير مملوك للوحدة أو استيراد عكسي من `platform` إلى `modules`.

---

### ARCH-005 — تشتت وازدواجية مسؤوليات التكامل (`integration`) والـ `Outbox` و`ACL`

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `High`
- **الثقة (`Confidence`):** `High`
- **حالة دورة الحياة:** `Open`
- **الاحتمالية (`Likelihood`):** `4` — أي تعديل في عقد `accountant_integration` يتطلب تعديل 5+ أماكن متفرقة.
- **الأثر (`Impact`):** `4` — صعوبة الصيانة، تسرب تفاصيل العقد المحاسبي إلى الوحدات التجارية، وتكرار المنطق.
- **مؤشر المخاطرة (`Risk Index`):** `16` (`High`)
- **نطاق التأثير (`Blast Radius`):** `integration`, `platform/eventbus`, `cmd/worker`, `cmd/api`, `cmd/admin`, `fulfillment`, `invoicing`, `payments`.
- **جهد الإصلاح:** `L`
- **حالة التحقق:** `Static evidence only`
- **المكونات المتأثرة:** `internal/modules/integration/*`, `integration/internal/acl/ordering_key.go`, `internal/platform/eventbus/eventbus.go`, `cmd/worker/main.go`, `fulfillment/.../service.go`, `invoicing/.../service.go`.
- **الحالة المرصودة (حقائق):**
  1. حزم `internal/modules/integration/internal/{client,outbox,reconciler}/` تحوي `doc.go` فارغة فقط؛ ولم يتم استخدام `OutboxStore` المعرف في `integration/doc.go:50-82` في أي مكان إنتاجي.
  2. `internal/platform/eventbus/eventbus.go:98-122` يدرج الأحداث مباشرة في `integration_outbox` ويثبت قائمة أنواع أحداث التكامل الـ 6 داخل حزمة منصة عامة (`platform/eventbus`) بدلاً من اشتراك `integration` كـ Subscriber.
  3. `cmd/worker/main.go` (608 أسطر) ينفذ مباشرة منطق الـ Outbox، وبناء عميل HTTP جديد في كل طلب (`&http.Client{Timeout: 15*time.Second}` في الأسطر 150, 411, 529)، وإدارة `accounting_references`، وقراءة `os.Getenv("ACCOUNTANT_INTEGRATION_URL")` داخل كل دورة `creditSyncLoop` (سطر 476).
  4. تسرب الـ ACL إلى الوحدات التجارية: `fulfillment/.../service.go:175-246` (`buildDeliveryWirePayload`) و`invoicing/.../service.go` (`buildInvoiceWirePayload`) يبنيان حمولة السلك المحاسبية (`item_ref`, `customer_ref`, `taxes`, `discounts`) داخل الوحدات التجارية!
  5. ازدواجية حزمة: وجود `integration/internal/acl/ordering_key.go` في جذر المستودع يكرر `BuildOrderingKey` الموجودة في `internal/modules/integration/internal/acl/acl.go:89-105`.
- **الأدلة المضادة المدروسة:** `integration/internal/acl/acl.go` يؤدي دوراً حقيقياً في التحقق والتطبيع عند الإرسال في `cmd/worker`، لكنه مجرد جزء من المسؤولية المبعثرة.
- **سيناريو الفشل / التغيير:** عند إضافة حدث تحصيل جديد (`customer_payment`) كما هو مخطط في `SPEC_V1.md`، سيضطر الفريق لتعديل `payments`, `platform/eventbus`, `integration/acl`, و`cmd/worker` في 4 مواضع منفصلة، مع خطر نسيان أحدها.
- **التوصية:** نقل منطق `integration_outbox` و`HTTP Client` و`Status Poller` و`Reconciler` إلى `internal/modules/integration/internal/{outbox,client,reconciler}`، وجعل `cmd/worker` مجرد غلاف تشغيلي رقيق يستدعي `integration`، وإزالة حزمة `integration/internal/acl` المكررة في الجذر، ونقل بناء حمولة السلك من `fulfillment`/`invoicing` إلى `integration` ACL.
- **معايير التحقق:** خلو `platform/eventbus` من أي SQL، وخلو `fulfillment`/`invoicing` من أسماء حقول السلك المحاسبية، وتركز منطق الإرسال والمصالحة داخل `internal/modules/integration`.

---

### ARCH-006 — تبعية معكوسة من المنصة إلى الأمان (`platform/observability -> modules/security`) وخلل Middleware والإغلاق اللطيف

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `High`
- **الثقة (`Confidence`):** `High`
- **حالة دورة الحياة:** `Open`
- **الاحتمالية (`Likelihood`):** `5` — يحدث في كل طلب HTTP وفي كل إغلاق للخادم.
- **الأثر (`Impact`):** `3` — كسر اتجاه الاعتماديات (`platform -> modules`)، فقدان `tenant_id` و`company_id` في سجلات HTTP، وتجاوز مهلة التصريف `DrainDelay` عند الإغلاق.
- **مؤشر المخاطرة (`Risk Index`):** `15` (`High`)
- **نطاق التأثير (`Blast Radius`):** المراقبة والتتبع (`Observability`) وإتاحة الخادم أثناء إعادة النشر (`Zero-downtime deployment`).
- **جهد الإصلاح:** `XS`
- **حالة التحقق:** `Static evidence only`
- **المكونات المتأثرة:** `internal/platform/observability/observability.go`, `internal/platform/server/server.go`, `cmd/api/main.go`.
- **الحالة المرصودة (حقائق):**
  1. `internal/platform/observability/observability.go:13,55-58` يستورد `internal/modules/security` لقراءة `security.FromContext(r.Context())`.
  2. في `cmd/api/main.go:56-60`، يحيط `CorrelationMiddleware` بـ `JWTClaimsMiddleware`. ولأن `JWTClaimsMiddleware` ينشئ نسخة طلب جديدة عبر `r.WithContext(...)` (`security.go:137`) ولا يعدل `r` الأصلي، فإن استدعاء `security.FromContext(r.Context())` في `observability.go:55` بعد عودة `next.ServeHTTP` يعيد دائماً `false`؛ وبالتالي **لا يُسجل `tenant_id` أو `company_id` مطلقاً في `http_request` logs**.
  3. في `internal/platform/server/server.go:111-120`: بعد تحقق `case <-ctx.Done():`، يدخل الكود في `select` داخلي ينتظر `case <-timer.C:` أو `case <-ctx.Done():`. وبما أن `ctx` مغلق بالفعل، فإن `<-ctx.Done()` جاهز فوراً ويلغي `DrainDelay`!
- **الأدلة المضادة المدروسة:** الفحص الساكن يثبت سلوك Go في `r.WithContext` و`select` على قناة مغلقة بشكل قاطع.
- **سيناريو الفشل / التغيير:** أثناء حادث أمني أو إعادة نشر (`Rolling Update`)، تنقطع الطلبات النشطة فوراً لعدم انتظار `DrainDelay`، وتخلو السجلات من معرفات المستأجرين المتأثرين.
- **التوصية:** فك ارتباط `observability` عن `security` بتمرير دالة مستخرجة (`TenantExtractor` hook) أو نقل واجهة `Scope/Context` لطبقة محايدة؛ وتبديل ترتيب Middleware أو تسجيل الـ Access Log داخل/بعد استخراج الهوية؛ واستخدام `time.Sleep` أو مؤقت مرتبط بسياق جديد في `DrainDelay`.
- **معايير التحقق:** اختبار وحدة لـ `CorrelationMiddleware` + `JWTClaimsMiddleware` يثبت ظهور `tenant_id` في السجل، واختبار لـ `server.Run` يثبت انتظار `DrainDelay`.

---

### ARCH-007 — غياب طبقة التطبيق (`Application Layer`)، وتضخم محولات Postgres، وازدواجية نماذج الخدمة

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `High`
- **الثقة (`Confidence`):** `High`
- **حالة دورة الحياة:** `Open`
- **الاحتمالية (`Likelihood`):** `4`
- **الأثر (`Impact`):** `4` — تعقيد الاختبار، تشتت منطق العمل داخل محولات SQL، وتباين السلوك بين النسخ في الذاكرة ونسخ Postgres.
- **مؤشر المخاطرة (`Risk Index`):** `16` (`High`)
- **نطاق التأثير (`Blast Radius`):** `orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `credit`.
- **جهد الإصلاح:** `L`
- **حالة التحقق:** `Static evidence only`
- **المكونات المتأثرة:** `internal/modules/{orders,fulfillment,invoicing,payments,returns,credit}`, `internal/credit/exposure.go`.
- **الحالة المرصودة (حقائق):**
  1. جميع حزم `internal/application/` الـ 8 فارغة (`doc.go` فقط).
  2. محولات `internal/adapters/postgres/service.go` تبتلع منطق Use Cases وحسابات الأسعار/الضرائب/الائتمان وإدارة المعاملات والتدقيق والنشر (`orders`: 678 سطراً، `invoicing`: 771 سطراً، `returns`: 443 سطراً، `payments`: 400 سطر).
  3. وجود تنفيذين متوازيين لكل خدمة (`NewOrderService()` في الذاكرة مقابل `NewPostgresOrderService()`، ونفس الشيء في `fulfillment`, `invoicing`, `payments`, `returns`) بسلوكيات مختلفة؛ مثلاً `orders.go` في الذاكرة لا يطبق قواعد الائتمان أو سقف الخصم، بينما `postgres/service.go` يطبقها.
  4. وجود حزمة `internal/credit/exposure.go` خارج `internal/modules/credit` تكرر منطق صلاحية لقطات التعرض الائتماني (`AcceptSnapshot`).
- **الأدلة المضادة المدروسة:** يمكن اعتبار وجود تنفيذين ميزة لاختبارات الوحدات، لكن اختبارات `orders_concurrency_test.go` وغيرها تتحقق من نسخة الذاكرة وليس السلوك الفعلي المستخدم في الإنتاج (`Postgres`).
- **سيناريو الفشل / التغيير:** تعديل قاعدة حساب خصم أو ضريبة في `postgres/service.go` لا ينعكس على اختبارات الذاكرة، مما يؤدي إلى اختبارات خضراء تخفي أخطاء في الإنتاج.
- **التوصية:** نقل منطق الـ Use Cases إلى `internal/application/` عبر واجهات مستودعات (`Repository Ports`)، وإزالة النسخ المكررة في الذاكرة لصالح اختبارات وحدة ضد `Mock/Stub Repositories`، ودمج `internal/credit` في `internal/modules/credit`.
- **معايير التحقق:** خلو محولات Postgres من حسابات المجال المعقدة، وعدم وجود تنفيذين متباينين لنفس واجهة الخدمة.

#### تحديث المعالجة المعمارية

- تم إنشاء حزم `internal/application/` ومنافذ مستودعات استخدام حقيقية لوحدات `orders`, `fulfillment`, `invoicing`, `payments`, `returns`, و`credit`.
- تم توحيد حساب أسعار الطلبات والإضافات والضريبة في `CalculatePricing` واستخدامه من مسار الذاكرة ومسار Postgres.
- تم توحيد التحقق من لقطات التعرض الائتماني في طبقة domain/application الخاصة بوحدة `credit`، مع إبقاء حزمة `internal/credit` كواجهة توافقية فقط.
- تبقى إزالة ازدواجية نماذج الخدمة بالكامل واستبدال PostgreSQL adapters بالrepository adapters أعمالاً بنطاق انتقال طويل؛ وقد تم تقليل تباين منطق المجال دون الادعاء بإغلاق كامل الملاحظة.

---

### ARCH-008 — مخاطر التزامن وتضخم المعاملات في `EventBus` و`cmd/worker`

- **تصنيف الدليل:** `Strong inference`
- **الخطورة (`Severity`):** `Medium`
- **الثقة (`Confidence`):** `High` — مبني على قراءة `eventbus.go` و`cmd/worker/main.go`.
- **حالة دورة الحياة:** `Mitigated in code; deployment verification pending`
- **الاحتمالية (`Likelihood`):** `3` — عند ارتفاع حجم الأحداث أو بطء `accountant_integration` أو تعطل `sales_reporting`.
- **الأثر (`Impact`):** `4` — فشل المعاملات التجارية الأساسية بسبب فشل مستمعات ثانوية، أو تكرار إرسال أحداث Outbox، أو اختناق `creditSyncLoop`.
- **مؤشر المخاطرة (`Risk Index`):** `12` (`High` triage band — المصنف `Medium` لارتباطه بحجم التشغيل).
- **نطاق التأثير (`Blast Radius`):** موثوقية المعاملات التجارية وعامل الخلفية.
- **جهد الإصلاح:** `M`
- **حالة التحقق:** اختبارات وحدات مركزة ناجحة؛ تطبيق الهجرة والتحقق التشغيلي ما زالا معلقين.
- **المكونات المتأثرة:** `internal/platform/eventbus/eventbus.go`, `cmd/worker/main.go`, `internal/modules/customers/active_scope.go`, `internal/modules/integration/reconciler/worker.go`, `internal/modules/sales_reporting/doc.go`, `migrations/0015_sales_reporting_outbox.sql`, `migrations/0016_customers_active_scope.sql`.
- **الحالة المرصودة (حقائق):**
  1. ما زال `OutboxEventBus.PublishWithinTx` ينفذ معالجات المجال المتزامنة داخل معاملة العملية الأصلية، لكن معالج `sales_reporting` أصبح يسجل الحدث في `sales_reporting_outbox` فقط؛ تنفيذ الإسقاط وإعادة محاولته يجريان في عامل مستقل، فلا يعود فشل الإسقاط نفسه سبباً لتراجع معاملة البيع.
  2. `publishDue` يحجز ثلاث أحداث كحد أقصى بمهلة دفعة `60s` وحجز `90s` لكل حدث، ويعيد استخدام عميل HTTP بمهلة `15s`. اختبار بطء HTTP يؤكد توقف الدفعة عند انتهاء المهلة قبل انتهاء الحجز.
  3. أعيد تشغيل مزامنة `syncCreditExposure` دورياً مع ترقيم صفحات لمراجع العملاء (100 لكل صفحة)، وبحد أقصى خمسة طلبات متزامنة ومهلة كلية قدرها `2m`، مع إعادة استخدام عميل HTTP محدد المهلة. الاستعلام عن مراجع العملاء يمر عبر وحدة `customers` بدلاً من وصول العامل المباشر إلى جدولها.
- **الأدلة المضادة المدروسة:** يظل تنفيذ معالجات `orders` و`invoicing` ضمن المعاملة ضرورياً للاتساق التجاري. كما أن تسجيل حدث الإسقاط في جدول Outbox يظل جزءاً من المعاملة لضمان عدم فقد الحدث، لكن أخطاء تطبيق Read Model وإعادة محاولته لا تعطل تلك المعاملة.
- **سيناريو الفشل / التغيير:** إذا استغرق كل طلب HTTP `15s`، فلا تتجاوز الدفعة المتسلسلة `45s` كحد نظري، ويوقفها سقف `60s` قبل انتهاء الحجز عند `90s`؛ ويعاد حدث الإسقاط المتعذر حتى عشر محاولات قبل وضعه في `DEAD_LETTER`.
- **التوصية:** نشر الهجرتين `0015_sales_reporting_outbox.sql` و`0016_customers_active_scope.sql` والتحقق من العاملين في بيئة PostgreSQL.
- **معايير التحقق:** اختبارات الوحدات لـ `sales_reporting` و`integration/reconciler` و`cmd/worker` ناجحة؛ اختبارات HTTP بطيئة تثبت احترام مهلة الدفعة وحدود التزامن والمهلة الكلية. يلزم اختبار نشر للهجرة وتشغيل العامل ضد PostgreSQL قبل إغلاق الملاحظة نهائياً.

---

### ARCH-009 — تضخم `cmd/api/main.go` كـ God Composition Root وغياب معالجة أخطاء موحدة

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `Medium`
- **الثقة (`Confidence`):** `High`
- **حالة دورة الحياة:** `Closed`
- **الاحتمالية (`Likelihood`):** `4`
- **الأثر (`Impact`):** `3` — صعوبة الصيانة، احتمال تسريب تفاصيل أخطاء SQL/النظام عبر `http.Error(w, err.Error(), ...)`.
- **مؤشر المخاطرة (`Risk Index`):** `12`
- **نطاق التأثير (`Blast Radius`):** طبقة النقل (`HTTP Transport`).
- **جهد الإصلاح:** `M`
- **حالة التحقق:** `Verified by focused unit and API package tests`
- **المكونات المتأثرة:** `cmd/api/main.go`, `internal/transport/httpapi`.
- **الحالة المرصودة (حقائق):**
  - عولجت المشكلة: أصبح `cmd/api/main.go` مسؤولاً عن التهيئة والتركيب فقط، ونُقلت المسارات ومعالجاتها إلى `internal/transport/httpapi/routes.go`. توحّدت استجابات الأخطاء في `internal/transport/httpapi/errors.go` بصيغة عقد `Error` في OpenAPI؛ وأخطاء PostgreSQL والاتصال تُسجل داخلياً وتُحوّل إلى استجابة `500` عامة دون كشف التفاصيل. فشل جمع مقاييس `/metrics` يعيد استجابة عامة ويسجل السبب داخلياً.
- **الأدلة المضادة المدروسة:** في مشاريع Go الصغيرة قد يبدأ `main.go` بجمع المسارات، لكن مع 14 وحدة و25+ مساراً أصبح الملف مركز احتكاك دائم.
- **سيناريو الفشل / التغيير:** خطأ اتصال أو قيد PostgreSQL يُعاد حرفياً في جسم الاستجابة HTTP للعميل كخطأ `422` أو `409` كاشفاً أسماء جداول وقيود داخلية.
- **التوصية:** تم نقل المعالجات إلى محول نقل HTTP واعتماد دالة ترجمة أخطاء موحدة.
- **معايير التحقق:** تحقّق فصل المسارات عن `main.go`، واجتازت الاختبارات المركزة؛ لا تُعاد رسائل `pgx`/`SQL` في الاستجابات.

---

### ARCH-010 — انحراف حاد بين التوثيق المعماري والتنفيذ الفعلي (`Documentation-to-Code Drift`)

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `Medium`
- **الثقة (`Confidence`):** `High`
- **حالة دورة الحياة:** `Mitigated — documentation drift corrected`
- **الاحتمالية (`Likelihood`):** `5`
- **الأثر (`Impact`):** `3` — تضليل المطورين والمراجعين الجدد حول الحالة الحقيقية للنظام وجاهزيته الإنتاجية.
- **مؤشر المخاطرة (`Risk Index`):** `15`
- **نطاق التأثير (`Blast Radius`):** جميع وثائق `docs/analysis/*`, `docs/MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md`, `docs/reports/PHASE6_RELEASE_READINESS.md`.
- **جهد الإصلاح:** `M`
- **حالة التحقق:** `Static evidence only`
- **المكونات المتأثرة:** مجلد `docs/` مقابل `internal/modules/` و`cmd/`.
- **الحالة المرصودة (حقائق):**
  - تحليلات `docs/analysis/01-customers.md` إلى `14-security.md` و`MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md` تصنف الحالة على أنها تطبيق للضوابط التسعة مع `application/` و`adapters/` و`RBAC` كامل وملكية جداول صارمة.
  - في الواقع، الكود لم ينفذ 26 حزمة فرعية (تركها `doc.go` فارغة)، ولم ينفذ Postgres لأربع وحدات، وخالف الضوابط 2 و4 و6 و9، كما أن `PHASE6_RELEASE_READINESS.md` يترك جميع بنود بوابة الإطلاق غير مؤشرة `[ ]` بينما البنية الأساسية للوحدات لم تكتمل بعد.
- **الأدلة المضادة المدروسة:** تحليلات `docs/analysis/` كُتبت كتصميم مستهدف (`Target Design`) قبل أو أثناء التنفيذ، لكنها لم تُحدّث لتعكس الفجوات التنفيذية الحالية.
- **سيناريو الفشل / التغيير:** اعتماد قرار إطلاق أو تسليم بناءً على أن النظام يحقق ضوابط `Modular Monolith` الموثقة بينما الواقع يعاني من ثغرات `RBAC` وبيانات غير مستدامة في الذاكرة.
- **التوصية:** إضافة حالة تنفيذ حقيقية (`Implementation Status`) في `docs/analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md` وربطها بهذا التقرير حتى لا تُقرأ الوثائق التصميمية على أنها واقع منفذ.
- **الإصلاح المطبق:** أُضيفت تنبيهات صريحة إلى ملفات التحليل وملف الحوكمة وتقرير جاهزية الإطلاق؛ وأضيف جدول حالة تنفيذ فعلي يميز التنفيذ النسبي والجزئي وغير المكتمل لكل وحدة ويُربط بـ ARCH-010.
- **معايير التحقق:** تطابق قائمة المكونات المنفذة وحالة كل وحدة بين `docs/analysis/` والكود الفعلي. يجب تحديث الجدول عند اكتمال كل حزمة ومعادلة فحوصات الملكية والضوابط التسعة.

---

### ARCH-011 — ملاحظة إعلامية: تداخل تغييرات غير مثبتة في بيئة العمل (`Uncommitted Workspace Changes`)

- **تصنيف الدليل:** `Confirmed finding`
- **الخطورة (`Severity`):** `Informational`
- **الثقة (`Confidence`):** `High`
- **حالة دورة الحياة:** `Closed`
- **الاحتمالية (`Likelihood`):** `N/A`
- **الأثر (`Impact`):** `N/A`
- **مؤشر المخاطرة (`Risk Index`):** `Not scored` — ملاحظة حوكمة مستودع فقط.
- **الحالة المرصودة:** وجود تعديلات غير مثبتة (`git status -s`) في `Makefile`, `cmd/admin/main.go`, `docs/operations/deployment-runbook.md` وحزمة جديدة `internal/platform/migrate/` غير مدمجة في commit `15f28ee`.
- **التوصية:** تثبيت أو مراجعة هذه التعديلات قبل أي تدقيق خط أساس لاحق.
- **الإصلاح المطبق:** تمت مراجعة الحزمة المحلية وإغلاق أثر التداخل بإدخال التغييرات في commit واحد؛ ويسجل المشروع الآن خط أساس نظيفاً بعد التثبيت.

---

## 8. تحليل حدود المسؤوليات (Responsibility Boundary Analysis)

| المكون | المسؤولية المقصودة (حسب التوثيق) | المسؤولية الفعلية المرصودة في الكود | الدليل | المالك الصحيح |
| --- | --- | --- | --- | --- |
| `cmd/api/main.go` | نقطة تركيب (`Composition Root`) وتشغيل خادم HTTP فقط | تركيب + معالجة 25+ مسار HTTP + فك JSON + استعلامات SQL مباشرة لـ `/metrics` | `cmd/api/main.go:62-550` | نقل المعالجات لمحولات HTTP، ونقل استعلامات `/metrics` إلى `integration` |
| `cmd/worker/main.go` | تشغيل جدولة المهام الخلفية فقط | إدارة Outbox، HTTP Client، Retry/DLQ، Poller، تحديث جداول الفواتير، قراءة العملاء | `cmd/worker/main.go:71-608` | نقل المنطق إلى `internal/modules/integration` |
| `internal/platform/eventbus` | ناقل أحداث داخلي للمعاملة | ناقل أحداث + إدراج مباشر في `integration_outbox` + قائمة أحداث تكامل صلبة | `internal/platform/eventbus/eventbus.go:98-122` | `internal/modules/integration` يمتلك الاشتراك والإدراج في Outbox |
| `fulfillment` & `invoicing` | منطق التسليم والفوترة التجارية | تسليم/فوترة + بناء حمولات السلك المحاسبية (`Wire Payload`) + تعديل جداول `orders` | `fulfillment/.../service.go:175-246`, `invoicing/.../service.go:272` | `integration` (ACL) لبناء السلك؛ `orders` لتعديل جداول `orders` |

---

## 9. تحليل الاقتران والتماسك (Coupling and Cohesion Analysis)

- **الاقتران على مستوى قاعدة البيانات (`Shared-Schema Coupling`):** هو نوع الاقتران الأخطر في المشروع؛ إذ تتصل 5 وحدات تجارية + 3 تطبيقات `cmd/` مباشرة بجداول بعضها البعض، مدعومةً بقيود `FOREIGN KEY` في `migrations/` تربط كل شيء بـ `customers` و`products` و`sales_orders` و`sales_invoices`.
- **انخفاض التماسك في محولات Postgres (`Low Cohesion`):** تجمع ملفات `service.go` في `orders` و`invoicing` و`returns` و`payments` بين التحقق الأمني، واستعلامات التسعير/الائتمان، ومنطق الحالة، والتدقيق، وبناء حمولات المحاسبة في دوال طويلة جداً.
- **الاقتران التنظيمي المقلوب (`Inverted Coupling`):** استيراد `internal/platform/observability` لوحدة `internal/modules/security`.
- **الازدواجية وتعدد أسباب التغيير:** وجود نسخ في الذاكرة داخل `orders.go`, `fulfillment.go`, `invoicing.go`, `payments.go`, `returns.go` لا تشارك محولات Postgres نفس المسار المنطقي، مما يضاعف جهد الصيانة.

---

## 10. تحليل الاعتماديات والطبقات (Dependency and Layering Analysis)

- **مقارنة مخطط الاعتماديات الموثق (`MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md`) بالواقع:**
  - يظهر المخطط الموثق اعتماداً متزامناً نظيفاً مثل `orders -> customers, catalog, pricing, credit, quotations` و`invoicing -> orders, fulfillment, pricing, customers`.
  - في الكود الفعلي (`go list`)، **لا تستورد** `orders`, `fulfillment`, `invoicing`, `payments`, `returns` أياً من هذه الوحدات التجارية عبر Go! والسبب ليس العزل عبر الأحداث، بل لأنها **استبدلت استدعاء الـ Public API باستعلامات SQL مباشرة على جداولها**، ولأن `customers`/`catalog`/`pricing`/`quotations` تعمل في الذاكرة فقط في `cmd/api`.
- **فجوة الطبقات الداخلية (`Micro Architecture`):** المعمارية المعلنة تفترض `domain/ <- application/ <- adapters/`. الواقع يطبق `domain/` و`adapters/postgres/` فقط، مع ترك 26 حزمة فرعية (`application/`, `adapters/`, `outbox/`, `client/`, `reconciler/`, `projections/`, `queries/`) فارغة.

---

## 11. تحليل حدود المجال والبيانات والتكامل (Domain, Data, and Integration Boundary Analysis)

- **النجاح النسبي:** فصل الجوانب المالية المحاسبية عن المبيعات عبر `integration_outbox` و`ACL` (`acl.go`) سليم في تصميمه ويوفر تحققاُ صارماً من الأرقام العشرية (`decimal`) ومنع `supplier_ref` وعزل `ordering_key`.
- **الاختراق:** تسرب تنسيق السلك المحاسبي (`customer_ref`, `item_ref`, `taxes`, `discounts`) إلى داخل `fulfillment` و`invoicing`، واستخدام `orders/events.go` لـ `JOIN` مباشر عبر `sales_invoices` و`payment_allocations` لتحديث حالة الدفع.

---

## 12. دورة حياة التشغيل والمعمارية التشغيلية (Runtime Lifecycle and Operational Architecture)

- **البدء والإغلاق:** `internal/platform/server/server.go` يدعم `/healthz` و`/readyz` وإشارات الإغلاق، لكن `DrainDelay` معطل عملياً بسبب `select` على `ctx.Done()` المغلق (`ARCH-006`).
- **العمال الخلفيون (`cmd/worker`):** يعمل `publisherLoop` (كل 2s)، `statusPollerLoop` (كل 10s)، و`creditSyncLoop` (كل 60s) في `goroutines` مستقلة، لكن مع ثغرة قفل `60s` لدفعة 25 حدثاً (`ARCH-008`) وإنشاء `http.Client` جديد في كل استدعاء.
- **التكوين (`configs/config.go`):** يتحقق بشكل جيد من إلزامية `DATABASE_URL` و`JWT_SECRET` و`WEBHOOK_SECRET` في `cmd/api`، بينما يقرأ `cmd/worker` متغيرات البيئة مباشرة عبر `os.Getenv` دون استخدام `configs.Load()`.

---

## 13. اعتبارات الموثوقية والأمان والتنفيذ الآمن (Reliability, Security, and Safe-Execution Considerations)

- **تنقيح الأدلة الحساسة:** نعم (`Yes`) — لم يتم نسخ أي أسرار أو كلمات مرور أو مفاتيح حقيقية في هذا التقرير.
- **الأوامر المنفذة فعلياً:**
  1. `git rev-parse --short HEAD && git status -s && find ...` — الغرض: تحديد المراجعة وهيكل الملفات — البيئة: محلية ساكنة — التاريخ: 2026-12-08 — النتيجة: نجح.
  2. `go list -f '{{.ImportPath}} | {{join .Imports ", "}}' ./cmd/... ./internal/... ./integration/...` — الغرض: قياس الاعتماديات الساكنة وحساب `Ca/Ce/I` — البيئة: محلية ساكنة — التاريخ: 2026-12-08 — النتيجة: نجح.
  3. `grep -rn ...` على `Authorize(`, `CheckSegregationOfDuties(`, أسماء الجداول في SQL، و`REFERENCES` في `migrations/` — الغرض: رسم مصفوفة الأمان وملكية الجداول — التاريخ: 2026-12-08 — النتيجة: نجح.
- **الفحوصات غير المنفذة ولماذا:** `go test -race ./...` و`docker compose` (`Not run`) — التزاماً ببروتوكول الفحص الساكن الآمن (`SAFE_EXECUTION_PROTOCOL.md`) وعدم تعديل حالة البيئة أو الاتصال بقواعد بيانات.
- **عدم تنفيذ آثار جانبية غير مصرح بها:** نعم (`Yes`) — لم يتم تعديل أي كود أو تشغيل أي عملية نشر أو تهجير.

---

## 14. القابلية للاختبار واللياقة المعمارية (Testability and Architecture Fitness)

- طبقة `domain/` في 8 وحدات ممتازة من حيث القابلية لاختبار الوحدة.
- في المقابل، اختبارات التكامل/التزامن في `orders`, `fulfillment`, `invoicing`, `payments`, `returns` تعتمد على وجود مخطط قاعدة البيانات الكامل للنظام بأكمله بسبب الـ `JOIN` العابرة للوحدات، مما يعطل قابلية اختبار كل وحدة باستقلالية (`Module Testing` - الضابط 8).
- اختبار اللياقة المعمارية (`boundaries_test.go`) يحتاج لتوسيع فوري ليشمل `cmd/`, `platform/`, وملكية جداول SQL (`ARCH-004`).

---

## 15. الانحراف بين التوثيق والكود (Documentation-to-Code Drift)

| الجانب | الموثق في `docs/` | الواقع في الكود | التصنيف |
| --- | --- | --- | --- |
| **تغليف الوحدات (`internal/`)** | كل وحدة تغلف تفاصيلها في `internal/` مع `application/` و`adapters/` | `26` حزمة فرعية فارغة (`doc.go` فقط)؛ و4 وحدات بلا Postgres | `Implementation drift` |
| **ملكية الجداول (الضابط 6)** | يُمنع أي SQL أو `JOIN` عابر للوحدات | 8 مكونات تقرأ أو تعدل جداول وحدات أخرى مباشرة | `Implementation drift` |
| **فرض الأمان (`RBAC`)** | `BR-SEC-01`: فرض الصلاحيات قبل أي أمر تجاري أو مالي | غائب عن جميع مسارات API باستثناء التقارير و`ApproveOrder` | `Implementation drift` |
| **ملكية `integration`** | تملك `outbox`, `client`, `reconciler` وتشغّل عبر `cmd/worker` | كلها فارغة في `integration`؛ المنطق مكدس في `cmd/worker` و`platform/eventbus` | `Implementation drift` |
| **جاهزية المرحلة 6** | تقارير تتحدث عن بوابة إطلاق ومصفوفة قبول | بنود قائمة التحقق في `PHASE6_RELEASE_READINESS.md` غير مؤشرة، والأساس المعماري للوحدات لم يكتمل | `Unresolved intent` |

---

## 16. خارطة طريق المعالجة المرتبة حسب الأولوية (Prioritized Remediation Roadmap)

| الأولوية | معرف النتيجة | الإجراء الموصى به | التبعيات | الجهد | المالك | التحقق |
| --- | --- | --- | --- | --- | --- | --- |
| **P0 (فوري)** | `ARCH-002` | فرض `Authorize(ctx, permission)` على جميع مسارات `cmd/api` وداخل `ApproveAndPostInvoice` وباقي العمليات الحساسة | — | `S` | `Not supplied` | اختبارات تكامل HTTP تثبت رفض `403` للأدوار غير المخولة |
| **P0 (فوري)** | `ARCH-006` | إصلاح `DrainDelay` في `server.go`، فك ارتباط `observability` عن `security`، وضمان تسجيل `tenant_id`/`company_id` | — | `XS` | `Not supplied` | اختبارات وحدة لـ `server` و`observability` |
| **P1 (عاجل)** | `ARCH-003` | بناء محولات PostgreSQL لوحدات `customers`, `catalog`, `pricing`, `quotations` مع فرض `Tenant/Company Scope` وإزالة `nil` من واجهات `cmd/api` | `P0` | `L` | `Not supplied` | اختبارات API تثبت حفظ البيانات في PostgreSQL وعزل المستأجرين |
| **P1 (عاجل)** | `ARCH-004` | توسيع `boundaries_test.go` لفحص `cmd/`, `platform/`, `integration/` وإضافة فحص ملكية جداول SQL | — | `M` | `Not supplied` | فشل CI عند أي استيراد عكسي أو استعلام لجدول غير مملوك |
| **P1 (عاجل)** | `ARCH-005`, `ARCH-008` | نقل `outbox`/`client`/`reconciler` إلى `internal/modules/integration`، إزالة SQL من `platform/eventbus`، معالجة مهلة الـ `60s` في `publishDue`، وإزالة `integration/` الجذرية المكررة | `ARCH-004` | `L` | `Not supplied` | اختبارات `cmd/worker` و`integration` مع محاكاة بطء الشبكة |
| **P2 (هيكلي)** | `ARCH-001`, `ARCH-007` | إزالة التعديلات المباشرة على جداول الغير (توحيد تحديث `sales_orders`)، تفكيك الـ `JOIN` العابرة للوحدات عبر `Public API` أو `Read Models`، وإدخال `application/` وإزالة ازدواجية الذاكرة | `ARCH-003`, `ARCH-004` | `XL` | `Not supplied` | نجاح فحص ملكية الجداول `100%` عبر كل الوحدات |
| **P2 (تحسين)** | `ARCH-009`, `ARCH-010` | تفكيك `cmd/api/main.go` إلى معالجات مع Error Mapper موحد، وتحديث `docs/analysis/` لتعكس الحالة الفعلية | `P1` | `M` | `Not supplied` | خلو `cmd/api/main.go` من منطق المسارات وتطابق التوثيق مع الكود |

---

## 17. مخاطر التغيير والترحيل (Change and Migration Risks)

1. **خطر الأداء عند إزالة الـ `JOIN` العابرة للوحدات:** استبدال استعلام واحد يربط `orders` مع `pricing` و`catalog` و`customers` باستدعاءات متسلسلة عبر Go interfaces قد يزيد زمن الاستجابة وعدد استعلامات DB إذا لم يُصمم عبر `Batch Queries` في الـ `Public API` أو `Read Models` محلية.
2. **خطر كسر المعاملات (`Transaction Atomicity`):** فصل الكتابة بين الوحدات يتطلب تمرير `db.Tx` أو `UnitOfWork` بشكل منضبط عبر الواجهات العامة أو التحول المدروس إلى `Eventual Consistency` في الحالات غير الحرجة (مثل `sales_reporting`).
3. **خطر التوافق في `cmd/api`:** تصحيح عقود `POST /api/v1/orders/{id}/deliveries` و`POST /api/v1/payments/{id}/allocate` و`POST /api/v1/credit-notes` (التي تطلب حالياً بيانات داخلية من العميل مثل `Original` أو `OrderStatus`) سيكسر أي عميل يعتمد على هذه الحقول في الطلب، ويجب تنسيقه مع `docs/openapi/v1/openapi.yaml`.

---

## 18. المجهولات والتحقق المطلوب (Unknowns and Required Validation)

1. **نتائج التشغيل الفعلي (`go test -race ./...` و`acceptance_test.go`):** لم تُشغل؛ يلزم تشغيلها في بيئة PostgreSQL معزولة للتحقق من عدم وجود أعطال وقت التشغيل أو سباقات البيانات (`Data Races`).
2. **حالة بيئة العمل غير المثبتة:** يلزم حسم حالة التغييرات المحلية في `Makefile` و`cmd/admin/main.go` و`internal/platform/migrate/`.
3. **أهداف الأداء والتوسع (`SLOs`):** غير موثقة؛ يلزم تحديد معدل الطلبات والأحداث المتوقع لتقييم كفاية `pool.MaxConns=20` وآلية `creditSyncLoop`.

---

## 19. الحكم المعماري النهائي (Final Architecture Verdict)

- **ما هو سليم (`What is sound`):**
  طبقة المجال (`domain/`) في الوحدات التجارية الثماني، استخدام `shopspring/decimal`، تصميم `ACL` في `internal/modules/integration/internal/acl/acl.go`، وبنية `Transactional Outbox` مع `FOR UPDATE SKIP LOCKED` وتنقيح سجلات التدقيق.
- **ما هو هش (`What is fragile`):**
  حدود الوحدات في طبقة البيانات (مخترقة بالكامل بـ SQL مباشر)، بوابة الأمان (`RBAC` غائب عن معظم المسارات)، الاعتماد على الذاكرة لوحدات رئيسية في `cmd/api` دون عزل مستأجرين، وتركيز منطق التكامل والعمال خارج وحدة `integration`.
- **ما يمنع الثقة والجاهزية الإنتاجية (`What blocks readiness`):**
  لا يمكن اعتماد النظام للإنتاج بوضعه الحالي قبل سد ثغرة `ARCH-002` (RBAC)، وإزالة الـ In-Memory Stubs من `cmd/api` (`ARCH-003`)، وإيقاف التعديل المتضارب على جداول `orders` و`invoicing` من خارج وحداتها (`ARCH-001`)، والتحقق الفعلي من الاختبارات ضد PostgreSQL.
- **ما يجب معالجته أولاً (`What should be addressed first`):**
  1) فرض `RBAC` على كل مسارات `cmd/api` و`invoicing` (`ARCH-002`)؛  
  2) إصلاح `DrainDelay` وسجلات `tenant_id` (`ARCH-006`)؛  
  3) ربط `customers`, `catalog`, `pricing`, `quotations` بـ PostgreSQL في `cmd/api` (`ARCH-003`)؛  
  4) تفعيل فحص ملكية جداول SQL وتوسيع `boundaries_test.go` (`ARCH-004`).
- **المقايضات المهمة التي تتطلب قراراً:**
  هل يُسمح بالوصول للقراءة فقط عبر `Read Views` موثقة بين الوحدات المتقاربة في دورة O2C لتقليل تكلفة الاستعلامات، أم يُفرض العزل الصارم عبر `Public API` + نسخ البيانات محلياً بالأحداث (`Local Projections`)؟ يجب توثيق هذا القرار في `ADR` رسمي وتنفيذه باتساق.
