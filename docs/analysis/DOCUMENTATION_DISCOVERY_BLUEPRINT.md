# مخطط اكتشاف المعرفة والتوثيق لمشروع `sales_backend` (Documentation Blueprint)

> **تاريخ التحليل:** 2026-12-09  
> **النطاق:** `sales_backend` (`cmd/`, `internal/`, `configs/`, `migrations/`, `tests/`, `docs/`)  
> **المرجع المنهجي:** مهارة `documentation-discovery-planner` ([SKILL.md](../../.agent/skills/documentation-discovery-planner-v1.0.0/SKILL.md))  
> **الحالة:** مسودة مخطط توثيق (Blueprint) للمراجعة والاعتماد قبل تنفيذ التعديلات على الوثائق

---

## 1. ملخص فهم المشروع والتقييم التنفيذي (Executive Assessment)

### 1.1 ما هو المشروع فعليًا؟ (ملاحظ ومؤكد)

`sales_backend` هو نظام خلفي بلغة **Go (`1.26.3`)** مبني بنمط **Modular Monolith** مع تطبيق انتقائي لـ **Tactical DDD وHexagonal Architecture**، يخدم دورة المبيعات الكاملة **Order-to-Cash (O2C)** بوصفه **قطاعًا تجاريًا مستقلًا (External Sector: `sales`)** يتكامل مع النظام المحاسبي `accountant_integration` عبر HTTP غير متزامن.

يتكون النظام تشغيليًا من أربعة برامج تنفيذية رئيسية (بالإضافة إلى محاكي اختباري):

- **`cmd/api`** ([cmd/api/main.go](../../cmd/api/main.go)): خادم HTTP لعمليات المبيعات، المصادقة (`JWT HS256`)، صلاحيات `RBAC/SoD`، ومراقبة `/healthz` و`/readyz` و`/metrics`.
- **`cmd/worker`** ([cmd/worker/main.go](../../cmd/worker/main.go)): عامل خلفي يشغّل 3 حلقات متزامنة (نشر `integration_outbox` والمصالحة، إسقاطات `sales_reporting`، ومزامنة التعرض الائتماني `creditSyncLoop`).
- **`cmd/admin`** ([cmd/admin/main.go](../../cmd/admin/main.go)): أداة إدارية للهجرات وإعادة جدولة أحداث `reconcile` و`dlq-replay`.
- **`cmd/migrate`**: أداة تطبيق هجرات SQL المرقمة (`migrations/0001`–`0016`).
- **`cmd/accountant-mock`**: خادم محاكاة محاسبي للاختبار في بيئة الـ Sandbox.

### 1.2 الحالة العامة للتوثيق الحالي (التقييم الكيفي)

يمتلك المشروع قاعدة توثيقية غنية نسبيًا مقارنة بالمشاريع المماثلة؛ إذ توجد خريطة SSOT واضحة في [docs/README.md](../README.md)، ووثيقة حوكمة معمارية، و14 ملف تحليل للوحدات، و5 قرارات معمارية (`ADR-001`–`ADR-005`)، ومواصفة OpenAPI، وأدلة تشغيل مبدئية.

ومع ذلك، تكشف المراجعة عن **أربع مشكلات جوهرية** في التوثيق الحالي:

1. **تقادم وتعارض في المواصفة المرجعية الرئيسية:** مواصفة التكامل ([SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md](../SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md#L85-L100)) لا تزال تصف أحداث التحصيل والاسترداد كفجوة غير مسجلة قبل المرحلة 3، بينما [ADR-001](../architecture/ADR/ADR-001-sales-posting-events.md) وكود `ACL` الفعلي ([acl.go](../../internal/modules/integration/internal/acl/acl.go#L80-L90)) يترجمانها بالفعل (`sales.payment.received`, `sales.refund.issued`)، في حين لم يُترجم `sales.adjustment.posted` بعد.
2. **فجوة التمييز بين «التصميم المستهدف» و«السلوك المنفّذ فعليًا»:** جميع ملفات `docs/analysis/01`–`14` موسومة كـ«وثيقة تصميم مستهدف»، ولا توجد وثيقة محدثة تشرح التدفق الفعلي المتكامل لـ O2C عبر المعاملات والأحداث كما هو مركب في `cmd/api/main.go`.
3. **نقص التوثيق العميق للآليات المشتركة والعرضية الحرجة:** وثيقة المنصة ([PLATFORM_AND_RUNTIME_ARCHITECTURE.md](../architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md)) مختصرة جدًا (37 سطرًا) ولا تشرح نمط **Dual-Outbox** (`integration_outbox` + `sales_reporting_outbox`)، ولا دورة حياة الإغلاق المتدرج، ولا تفاصيل مزامنة التعرض الائتماني أو تحويل الأخطاء (`errors.go`).
4. **تشظي وفجوات في الفهرس وأدلة التشغيل:** عدة ملفات تشغيلية وتقارير موجودة في `docs/` غير مفهرسة في `docs/README.md`، وأدلة التشغيل (`runbooks`) شديدة الاختصار (20–31 سطرًا) وتحتاج توثيقًا أوضح للإجراءات والتحقق.

---

## 2. النطاق والقيود (Scope & Limitations)

- **المناطق المفحوصة:** جذر المستودع (`README.md`, `go.mod`, `Makefile`, `configs/config.go`)، نقاط الدخول (`cmd/api/main.go`, `cmd/worker/main.go`, `cmd/worker/credit_sync.go`, `cmd/admin/main.go`)، البنية المشتركة (`internal/platform/{db,eventbus,money}` و`internal/transport/httpapi/{routes.go,errors.go,middleware/security.go}`)، الوحدات الحرجة (`security`, `integration`, `sales_reporting`, `orders`, `invoicing`)، الهجرات (`migrations/0001`–`0016`)، اختبارات المعمارية (`tests/architecture/boundaries_test.go`)، وهيكل ومحتوى `docs/` بالكامل تقريبًا.
- **مصادر الحوكمة المكتشفة:** [docs/README.md](../README.md) (خريطة SSOT)، [README_DOCUMENTATION_STANDARD.md](../references/README_DOCUMENTATION_STANDARD.md)، و[NORMATIVE_SPECIFICATION_METHODOLOGY.md](../references/NORMATIVE_SPECIFICATION_METHODOLOGY.md).
- **المناطق غير المفحوصة تفصيليًا / القيود:**
  - لم تُقرأ جميع أسطر ملفات المجال الداخلية للوحدات الـ 14 أو اختبارات القبول الحيّة (`tests/integration/acceptance_test.go`) سطرًا بسطر؛ اعتمدت المراجعة على الفحص البنيوي ونقاط التكامل والربط، إضافة إلى نتائج التدقيق المحدثة في [ARCHITECTURE_AUDIT_REPORT_V2.md](./ARCHITECTURE_AUDIT_REPORT_V2.md).
  - لم تُشغّل أوامر اختبار أو حاويات Docker في هذه المهمة التخطيطية.
  - **درجة الثقة الكلية في التحليل:** **مرتفعة (High)** للخريطة المعمارية، الآليات المشتركة، وفجوات التوثيق؛ **متوسطة (Medium)** للتفاصيل الدقيقة لقواعد بعض الوحدات الفرعية التي لم تُقرأ ملفاتها الداخلية كاملة.

---

## 3. خريطة المفاهيم الرئيسية للمشروع (Conceptual Map)

1. **الغرض وسياق النظام (System Identity):**
   - `sales_backend` هو مصدر الحقيقة التجاري لبيانات العملاء، الكتالوج، التسعير، عروض الأسعار، أوامر البيع، التسليم، الفوترة التجارية، التحصيل، والمرتجعات.
   - `accountant_integration` هو مصدر الحقيقة المحاسبي لدليل الحسابات، القيود، الأستاذ العام، والأرصدة المفتوحة الرسمية (`Open AR`).
2. **الفاعلون الرئيسيون (Actors):**
   - **بشريون:** مندوب المبيعات، مدير المبيعات (اعتماد الاستثناءات)، محاسب المبيعات (اعتماد/ترحيل الفواتير)، أمين الصندوق (التحصيل)، مدقق المبيعات (قراءة فقط)، مشغل التكامل (المصالحة وDLQ)، ومدير النظام.
   - **أنظمة ومكونات:** `accountant_integration` (مستقبل الأحداث ومصدر التعرض الائتماني)، `cmd/worker` (المنفذ الخلفي)، `OutboxEventBus` (منسق الأحداث داخل المعاملة).
3. **القدرات والوحدات (14 وحدة تطبيقية):**
   - **داعمة (Supporting CRUD):** `customers`, `catalog`.
   - **نطاقات جوهرية (DDD Core):** `pricing`, `quotations`, `credit`, `orders`, `fulfillment`, `invoicing`, `payments`, `returns`.
   - **تأليف/تكامل/عرضية:** `integration` (ACL + Outbox + Reconciler)، `sales_reporting` (CQRS-lite)، `security` (Auth/RBAC/SoD)، `audit` (سجل تدقيق append-only).
4. **التدفقات الحرجة ودورة الحياة:**
   - **دورة O2C:** عميل/منتج ← تسعير ← عرض سعر ← فحص ائتمان ← أمر بيع (بأبعاد حالة أربعة: `Order`, `Fulfillment`, `Invoicing`, `Payment`) ← تسليم ← فوترة (بسياسة `Ordered` أو `Delivered`) ← تحصيل/دفعة مقدمة ← مرتجع ← إشعار دائن تلقائي عبر حدث `ReturnApproved`.
   - **التزامن الذري:** أي تغيير حالة مهم يُنفّذ داخل `UnitOfWork.WithinTx`، ويسجل سجل التدقيق + يطلق أحداث `OutboxEventBus.PublishWithinTx` التي تكتب في نفس المعاملة إلى `integration_outbox` و`sales_reporting_outbox` وتُحدّث حالات `orders` أو `invoicing`.
5. **الحدود وملكية البيانات:**
   - عزل الحزم عبر `internal/modules/<name>/internal/` (مفروض بـ Go compiler) واختبارات [boundaries_test.go](../../tests/architecture/boundaries_test.go).
   - قاعدة بيانات PostgreSQL مشتركة لكن بملكية جداول حصرية لكل وحدة، مع استثناء موثق للمفاتيح الأجنبية العابرة (`acceptedCrossModuleForeignKeys`).
6. **القيود والمخاطر والأسئلة المفتوحة:**
   - وجود بقايا انتقالية (`in-memory` في `orders`، SQL في جذور `customers`/`catalog`، معاملات `readers ...any`، ومجلد `internal/credit` الفارغ).
   - تفعيل `WEBHOOK_SECRET` في الإعدادات دون وجود مسار Webhook مربوط فعليًا بعد.
   - عدم توفر أدلة تشغيلية موقّعة لاختبارات القبول الحية في المرحلة 6 حتى الآن.

---

## 4. سجل المفاهيم المرشحة للتوثيق (مع الأدلة والأولويات)

تم تقييم المفاهيم وفق نموذج الأولويات في `references/prioritization-model.md` (أقصى درجة: 15، موزعة على: أثر سوء الفهم، المركزية والانتشار، صعوبة إعادة الاكتشاف، ضغط التغيير والتنسيق، واحتياج الجمهور/التشغيل).

| المعرف | المفهوم | حالة التوثيق الحالية | الأولوية (الدرجة) | المالك المرجعي المقترح (SSOT) | القرار |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **DOC-01** | تدفق O2C المتكامل وتنسيق الأحداث العكسية بين الوحدات | جزئية ومشتتة | **حرجة (14/15)** | `docs/architecture/O2C_WORKFLOW_AND_EVENT_CHOREOGRAPHY.md` (مقترح) | إنشاء وثيقة جديدة |
| **DOC-03** | عقد التكامل المحاسبي، طبقة ACL، والمصالحة وDLQ | متعارضة ومتقادمة | **حرجة (14/15)** | [SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md](../SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md) + [11-integration.md](./11-integration.md) | تحديث ومواءمة |
| **DOC-02** | آلية المعاملات الذرية، `OutboxEventBus`، والـ Outbox المزدوج | جزئية | **حرجة (13/15)** | [PLATFORM_AND_RUNTIME_ARCHITECTURE.md](../architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md) | توسيع وتحديث |
| **DOC-04** | نموذج الأمان الفعلي: `JWT`، `RBAC` من DB، عزل النطاق، و`SoD` | جزئية / متقادمة | **حرجة (13/15)** | [14-security.md](./14-security.md) | تحديث ومواءمة مع الكود |
| **DOC-05** | مزامنة التعرض الائتماني وسياسة الائتمان التحفظية | جزئية | **مرتفعة (11/15)** | [05-credit.md](./05-credit.md) + [PLATFORM_AND_RUNTIME_ARCHITECTURE.md](../architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md) | تحديث وربط بـ ADR-003 |
| **DOC-06** | طبقة النقل، عقد تحويل أخطاء المجال، وسلسلة Correlation | جزئية | **مرتفعة (10/15)** | [errors-contract.md](../openapi/v1/errors-contract.md) + [observability-and-slos.md](../operations/observability-and-slos.md) | توسيع |
| **DOC-07** | دورة حياة التشغيل، الإغلاق الآمن (`Drain/Shutdown`)، والعامل الخلفي | جزئية | **مرتفعة (10/15)** | [PLATFORM_AND_RUNTIME_ARCHITECTURE.md](../architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md) | توسيع |
| **DOC-10** | الازدواجية الانتقالية (`in-memory` vs `postgres`) والقيود للمساهمين | جزئية (في تقرير تدقيق فقط) | **مرتفعة (10/15)** | [MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md) | إضافة قسم مخصص |
| **DOC-11** | اكتمال أدلة التشغيل (`Runbooks`) وإثبات جاهزية الإطلاق | جزئية (مختصرة وبها خطأ نحوي) | **مرتفعة (10/15)** | `docs/operations/*-runbook.md` + [PHASE6_RELEASE_READINESS.md](../reports/PHASE6_RELEASE_READINESS.md) | تحديث وتصحيح |
| **DOC-08** | نموذج القراءة `CQRS-lite` وإسقاطات التقارير المقاومة للتكرار | جزئية / متقادمة | **متوسطة (9/15)** | [12-sales-reporting.md](./12-sales-reporting.md) | تحديث |
| **DOC-12** | القاموس الموحد للمجال وثوابت الدقة المالية (`Decimal`) | جزئية ومشتتة | **متوسطة (9/15)** | `docs/architecture/GLOSSARY_AND_FINANCIAL_INVARIANTS.md` (مقترح) | إنشاء وثيقة مرجعية |
| **DOC-09** | حوكمة هجرات SQL، ثبات الـ Checksum، والمفاتيح الأجنبية العابرة | مشتتة بين 3 وثائق | **متوسطة (8/15)** | [PLATFORM_AND_RUNTIME_ARCHITECTURE.md](../architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md) + [MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md) | توحيد وإزالة التكرار |

### تفاصيل المفاهيم المرشحة (الأدلة، التغطية المطلوبة، ومبررات الأولوية)

#### DOC-01 — تدفق O2C المتكامل وتنسيق الأحداث العكسية بين الوحدات

- **حاجة القارئ:** يحتاج المهندس الجديد إلى فهم كيف تترابط الوحدات الـ 14 أثناء دورة بيع حقيقية من عرض السعر حتى التسوية والمرتجع دون تتبع كل ملف في `cmd/api/main.go`.
- **لماذا يستحق التوثيق (14/15 — حرجة):** قاعدة الاعتماديات تمنع استدعاء الوحدات السابقة للاحقة مباشرة، لذا تتم التحديثات العكسية (تحديث حالة الأمر، إنشاء إشعار دائن عند اعتماد المرتجع) عبر اشتراكات ديناميكية غير ظاهرة في شجرة الاستيراد الثابتة.
- **التغطية المطلوبة:** تسلسل O2C الكامل، أبعاد حالة أمر البيع الأربعة، سياسة الفوترة (`Ordered` vs `Delivered`)، خريطة المشتركين في `EventBus` (`orders.RegisterEventListeners`, `invoicing.RegisterReturnApprovalHandler` على حدث `ReturnApproved`, `integration.RegisterOutboxSubscriber`, `sales_reporting.RegisterProjectionHandlers`).
- **الأدلة:** [cmd/api/main.go](../../cmd/api/main.go#L86-L105) (ملاحظ: تسجيل المستمعين الأربعة وربط الخدمات)، [return_handler.go](../../internal/modules/invoicing/internal/adapters/postgres/return_handler.go#L17-L71) (ملاحظ: إنشاء `credit_notes` آليًا عند `ReturnApproved`)، [orders/events.go](../../internal/modules/orders/events.go#L8-L10).
- **قوة الدليل / الثقة:** قوي / مرتفعة.
- **الاعتماديات:** DOC-02، DOC-12.

#### DOC-02 — آلية المعاملات الذرية، `OutboxEventBus`، والـ Outbox المزدوج

- **حاجة القارئ:** يجب أن يفهم المطورون أن `OutboxEventBus` ليس وسيط رسائل غير متزامن داخل الذاكرة فحسب، بل ينفّذ المستمعين **بالتزامن داخل معاملة `db.Tx` نفسها**.
- **لماذا يستحق التوثيق (13/15 — حرجة):** سوء فهم هذا السلوك يؤدي إلى كتابة كود خارج المعاملة أو كسر ذرية الـ Outbox وفقدان اتساق المحاسبة والتقارير.
- **التغطية المطلوبة:** `db.UnitOfWork.WithinTx`، سلوك `PublishWithinTx`، استخراج `TenantID`/`CompanyID` الإلزامي، آلية الـ Outbox المزدوج (`integration_outbox` + `sales_reporting_outbox`)، وتأثير فشل أي مستمع على تراجع المعاملة بالكامل.
- **الأدلة:** [internal/platform/db/db.go](../../internal/platform/db/db.go#L23-L77)، [internal/platform/eventbus/eventbus.go](../../internal/platform/eventbus/eventbus.go#L52-L92)، [migrations/0015_sales_reporting_outbox.sql](../../migrations/0015_sales_reporting_outbox.sql)، [projections.go](../../internal/modules/sales_reporting/internal/projections/projections.go#L83-L100).
- **قوة الدليل / الثقة:** قوي / مرتفعة.

#### DOC-03 — عقد التكامل المحاسبي، طبقة ACL، والمصالحة وDLQ

- **حاجة القارئ:** يحتاج مطورو التكامل ومشغلو النظام إلى معرفة الأحداث المدعومة فعليًا، صيغة `InboundWireEvent`، قواعد `ordering_key`، وما يحدث عند انقطاع الشبكة أو الرفض الدلالي.
- **لماذا يستحق التوثيق (14/15 — حرجة):** يوجد تعارض صريح بين المواصفة الحالية و`ADR-001` وكود `ACL` الفعلي؛ كما أن أخطاء التكامل المالي عالية الخطورة.
- **التغطية المطلوبة:** جدول الأحداث الفعلي (الـ 9 أحداث في `acl.go` وحالة `sales.adjustment.posted`)، حظر `supplier_ref`، صيغة `ordering_key` (`{tenant_id}:{company_id}:sales:{aggregate_id}`)، حالات `integration_outbox` و`accounting_references` (`RECONCILIATION_REQUIRED`, `PARTIALLY_POSTED`, `ADMIN_ACTION_REQUIRED`, `DLQ`)، وسياسة إعادة المحاولة (`INTEGRATION_MAX_ATTEMPTS=8`).
- **الأدلة:** [acl.go](../../internal/modules/integration/internal/acl/acl.go#L80-L100)، [ADR-001](../architecture/ADR/ADR-001-sales-posting-events.md)، [ADR-002](../architecture/ADR/ADR-002-ordering-key-scope.md)، [SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md](../SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md#L76-L100).
- **قوة الدليل / الثقة:** قوي ومؤكد من عدة مصادر / مرتفعة.

#### DOC-04 — نموذج الأمان الفعلي: `JWT`، `RBAC` من قاعدة البيانات، عزل النطاق، و`SoD`

- **حاجة القارئ:** يحتاج المطورون ومراجعو الأمان لمعرفة كيف تُفرض الهوية والصلاحيات والنطاق في وقت التشغيل الفعلي.
- **لماذا يستحق التوثيق (13/15 — حرجة):** أي خطأ في فهم `JWTClaimsWithOptions` أو تخزين الصلاحيات المؤقت (`30s TTL`) أو قواعد `SoD` يسبب ثغرات أمنية أو تعطيلًا في الصلاحيات.
- **التغطية المطلوبة:** التحقق من `HS256` و`exp`/`iat` و`iss`/`aud` الاختيارية؛ استخراج `TenantID`/`CompanyID`؛ `NewCachedPermissionResolver` (مدة `30s` TTL) مقابل `StaticPermissionResolver` للاختبارات؛ نموذج `Union RBAC`؛ الحالات الثلاث لـ `sod.Conflicts`؛ حماية `/metrics` بصلاحية `integration.read`؛ وحالة `WEBHOOK_SECRET` المؤجلة.
- **الأدلة:** [middleware/security.go](../../internal/transport/httpapi/middleware/security.go#L43-L100)، [security.go](../../internal/modules/security/security.go#L31-L80)، [sod.go](../../internal/modules/security/internal/sod/sod.go#L5-L18)، [routes.go](../../internal/transport/httpapi/routes.go#L62)، [configs/config.go](../../configs/config.go#L47-L48).
- **قوة الدليل / الثقة:** قوي / مرتفعة.

#### DOC-05 — مزامنة التعرض الائتماني وسياسة الائتمان التحفظية

- **حاجة القارئ:** فهم أن `sales_backend` يستهلك لقطة ائتمانية خارجية ولا يحسب الأستاذ العام، وكيف يتصرف عند تقادم اللقطة.
- **لماذا يستحق التوثيق (11/15 — مرتفعة):** يربط بين `cmd/worker`، وحدة `customers` (`ListActiveScopes`)، وحدة `credit`، وعقد `accountant_integration`.
- **التغطية المطلوبة:** آلية الاستطلاع الدورية (`1m` interval، 5 عمال، حجم صفحة 100)، رفض التحديثات الأقدم (`as_of`, `source_sequence`)، عتبة التقادم (`15m`)، وتصعيد البيع الآجل إلى `RequiresManagerApproval` مع استمرار البيع النقدي/المدفوع مقدمًا.
- **الأدلة:** [cmd/worker/credit_sync.go](../../cmd/worker/credit_sync.go#L24-L88)، [ADR-003](../architecture/ADR/ADR-003-credit-exposure-sync.md)، [migrations/0016_customers_active_scope.sql](../../migrations/0016_customers_active_scope.sql).
- **قوة الدليل / الثقة:** قوي / مرتفعة.

#### DOC-06 — طبقة النقل، عقد تحويل أخطاء المجال، وسلسلة Correlation

- **حاجة القارئ:** كيف تتحول أخطاء Go وPostgreSQL إلى استجابات HTTP آمنة موحدة دون تسريب تفاصيل قاعدة البيانات، وكيف يُنشر `X-Correlation-ID`.
- **لماذا يستحق التوثيق (10/15 — مرتفعة):** يمنع كشف أخطاء السائقين (`pgconn`) ويضمن اتساق العقود للعملاء الأماميين.
- **التغطية المطلوبة:** قواعد حجب `pgconn.PgError`/`ConnectError` إلى `500`، تحويل `pgx.ErrNoRows` (`404`) و`DeadlineExceeded` (`504`) و`net.Error` (`503`)، ربط `mapDomainError`، وحقن `TenantID`/`CompanyID` في `CorrelationMiddlewareWithTenantExtractor`.
- **الأدلة:** [httpapi/errors.go](../../internal/transport/httpapi/errors.go#L33-L100)، [cmd/api/main.go](../../cmd/api/main.go#L66-L72)، [errors-contract.md](../openapi/v1/errors-contract.md).
- **قوة الدليل / الثقة:** قوي / مرتفعة.

#### DOC-07 — دورة حياة التشغيل، الإغلاق الآمن (`Drain/Shutdown`)، والعامل الخلفي

- **حاجة القارئ:** كيف يبدأ النظام ويتوقف بأمان تحت الإشارات (`SIGINT`/`SIGTERM`) دون قطع الطلبات أو المعاملات.
- **لماذا يستحق التوثيق (10/15 — مرتفعة):** ضروري للتشغيل في الحاويات وKubernetes وموازنات الأحمال.
- **التغطية المطلوبة:** مرحلة `DrainDelay` (`5s` افتراضيًا) التي تحول `/readyz` إلى `503`، مهلة `ShutdownTimeout` (`30s`)، إدارة `sync.WaitGroup` في `cmd/worker` للحلقات الثلاث، وخادم صحة العامل الاختياري (`WORKER_HEALTH_ADDR`).
- **الأدلة:** [cmd/api/main.go](../../cmd/api/main.go#L53-L61)، [cmd/worker/main.go](../../cmd/worker/main.go#L60-L102)، [observability-and-slos.md](../operations/observability-and-slos.md#L11-L18).
- **قوة الدليل / الثقة:** قوي / مرتفعة.

#### DOC-08 — نموذج القراءة `CQRS-lite` وإسقاطات التقارير المقاومة للتكرار

- **حاجة القارئ:** كيف تُبنى تقارير المبيعات دون `JOIN` على جداول المعاملات، وكيف تضمن عدم التكرار عند إعادة التشغيل.
- **التغطية المطلوبة:** التدفق عبر `sales_reporting_outbox` (`0015`)، عامل `RunProjectionWorker`، جدول `processed_reporting_events` (`ON CONFLICT DO NOTHING`)، وتحديث `sales_report_projections` مع الفارق عن تقارير الأستاذ العام.
- **الأدلة:** [projections.go](../../internal/modules/sales_reporting/internal/projections/projections.go#L17-L100)، [migrations/0015_sales_reporting_outbox.sql](../../migrations/0015_sales_reporting_outbox.sql).
- **قوة الدليل / الثقة:** قوي / مرتفعة (9/15 — متوسطة).

#### DOC-09 — حوكمة هجرات SQL، ثبات الـ Checksum، والمفاتيح الأجنبية العابرة

- **حاجة القارئ:** قواعد إضافة الهجرات الجديدة وحذفها، ومتى يُسمح بربط جداول وحدتين.
- **التغطية المطلوبة:** الترقيم المتسلسل (`0001`–`0016`)، ثبات `SHA-256` في `schema_migrations`، القفل الاستشاري في PostgreSQL، وسياسة `acceptedCrossModuleForeignKeys` في `boundaries_test.go`.
- **الأدلة:** [PLATFORM_AND_RUNTIME_ARCHITECTURE.md](../architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md#L13-L16)، [MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md#L56-L62)، [deployment-runbook.md](../operations/deployment-runbook.md#L11-L16).
- **قوة الدليل / الثقة:** قوي / مرتفعة (8/15 — متوسطة).

#### DOC-10 — الازدواجية الانتقالية (`in-memory` vs `postgres`) والقيود للمساهمين

- **حاجة القارئ:** تحذير المطورين الجدد من مسارات `in-memory` غير المطبقة لقواعد العمل الكاملة، وتوضيح الديون الانتقالية المسموحة مؤقتًا مقابل الممنوعة.
- **التغطية المطلوبة:** عدم استخدام `orders.NewOrderService()` في الإنتاج، وجود SQL في جذور `customers`/`catalog`، تقييد `readers ...any` (`ARCH-012`)، ومجلد `internal/credit` الفارغ.
- **الأدلة:** [ARCHITECTURE_AUDIT_REPORT_V2.md](./ARCHITECTURE_AUDIT_REPORT_V2.md#L15-L29)، وجود مجلد `internal/credit/` فارغًا.
- **قوة الدليل / الثقة:** قوي / مرتفعة (10/15 — مرتفعة).

#### DOC-11 — اكتمال أدلة التشغيل (`Runbooks`) وإثبات جاهزية الإطلاق

- **حاجة القارئ:** إجراءات تشغيلية قابلة للتنفيذ الفوري ومُختبرة لترقية النظام، استرداد النسخ الاحتياطية، إعادة تشغيل DLQ، والمصالحة.
- **التغطية المطلوبة:** تصحيح أمر `pg_dump` في `backup-recovery-runbook.md` (قوس مغلق ناقص في السطر 8)، إضافة أمثلة تحقق ومخرجات متوقعة في الأدلة الأربعة، وربط نتائج Sandbox الفعلية عند توفرها بـ [PHASE6_RELEASE_READINESS.md](../reports/PHASE6_RELEASE_READINESS.md).
- **الأدلة:** [backup-recovery-runbook.md](../operations/backup-recovery-runbook.md#L8)، [dlq-replay-runbook.md](../operations/dlq-replay-runbook.md)، [reconciliation-runbook.md](../operations/reconciliation-runbook.md)، [PHASE6_RELEASE_READINESS.md](../reports/PHASE6_RELEASE_READINESS.md).
- **قوة الدليل / الثقة:** قوي / مرتفعة (10/15 — مرتفعة).

#### DOC-12 — القاموس الموحد للمجال وثوابت الدقة المالية (`Decimal`)

- **حاجة القارئ:** توحيد المصطلحات المتداخلة (`Commercial Posted` vs `Accounting Posted`، `Credit Exposure` vs `Open AR`، `Ordered` vs `Delivered`) وقواعد الحساب العشري.
- **التغطية المطلوبة:** القاموس الموحد عبر الوحدات، استخدام `shopspring/decimal` ومنع `float64`/`IEEE-754` في JSON، دوال `internal/platform/money` (`Round`, `RequireNonNegative`, `Sum`, `Equal`).
- **الأدلة:** [internal/platform/money/money.go](../../internal/platform/money/money.go#L1-L32)، [ADR-004](../architecture/ADR/ADR-004-rest-and-state-contract.md)، [PLATFORM_AND_RUNTIME_ARCHITECTURE.md](../architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md#L17-L20).
- **قوة الدليل / الثقة:** قوي / مرتفعة (9/15 — متوسطة).

---

## 5. المفاهيم الموثقة بالكامل والموثقة جزئيًا

- **موثقة بشكل كافٍ (Adequate):**
  - حوكمة Modular Monolith والضوابط التسعة وملكية الجداول الـ 41 ([MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md)).
  - مرجع متغيرات البيئة وإعدادات Sandbox ([configuration-reference.md](../operations/configuration-reference.md)).
  - مصفوفة تتبع قواعد العمل الـ 76 ([BR_TRACEABILITY_MATRIX.md](../reports/BR_TRACEABILITY_MATRIX.md)) وعقد OpenAPI ([openapi.yaml](../openapi/v1/openapi.yaml)).
  - قرارات المرحلة 0 (`ADR-001`–`ADR-005`).
- **موثقة جزئيًا (Partial) — وتحتاج توسعة أو تحديثًا:**
  - `DOC-01`، `DOC-02`، `DOC-04`، `DOC-05`، `DOC-06`، `DOC-07`، `DOC-08`، `DOC-09`، `DOC-10`، `DOC-11`، `DOC-12` (كما فُصّل في القسم 4).

---

## 6. الفجوات والتعارضات والتكرار في التوثيق الحالي

1. **تعارض مباشر بين المواصفة والكود (`DOC-03`):**
   - `docs/SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md` (السطور 98–100) ينص على أن أحداث التحصيل والرد والتسوية غير مسجلة ويجب حسمها قبل المرحلة 3، بينما `ADR-001` أقرّها، و`internal/modules/integration/internal/acl/acl.go` (السطور 87–90) يترجم فعليًا `CustomerPaymentRecorded` و`SalesRefundIssued`/`RefundIssued`، مع بقاء `sales.adjustment.posted` غير مضاف بعد.
2. **تقادم جزئي في وثائق `docs/analysis/01`–`14`:**
   - لا تزال موسومة بأنها «تصميم مستهدف»، وبعضها لا يعكس إضافات المراحل 5 و6 (مثل `0015_sales_reporting_outbox.sql` في `12-sales-reporting.md` و`NewCachedPermissionResolver` في `14-security.md`).
3. **تشظي وتكرار موضوع الهجرات (`DOC-09`):**
   - قواعد الهجرات مكررة جزئيًا في `PLATFORM_AND_RUNTIME_ARCHITECTURE.md` و`deployment-runbook.md`، بينما سياسة المفاتيح الأجنبية العابرة في `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md`.
4. **قصور الفهرس المركزي (`docs/README.md`):**
   - لا يدرج `docs/README.md` روابط لـ: `deployment-runbook.md`، `backup-recovery-runbook.md`، `dlq-replay-runbook.md`، `reconciliation-runbook.md`، `PHASE6_RELEASE_READINESS.md`، `phase6-acceptance-evidence.md`، و`ARCHITECTURE_AUDIT_REPORT_V2.md`.
5. **خطأ نحوي في دليل التشغيل:**
   - `docs/operations/backup-recovery-runbook.md` السطر 8 ينقصه قوس الإغلاق `)` في تعبير `$(date -u +%Y%m%dT%H%M%SZ.dump`.

---

## 7. الهيكل المقترح لمجلد `docs/`

يحترم الهيكل التالي التنظيم القائم لـ `docs/` وخريطة SSOT في `docs/README.md` مع أقل عدد ممكن من الملفات الجديدة (ملفان فقط مقترحان):

```text
docs/
  README.md                                           [تحديث] فهرس SSOT الشامل (إضافة الروابط المفقودة)
  SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md [تحديث] مواءمة القسم 4 مع ACL وADR-001 (DOC-03)
  MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md              [تحديث] إضافة قيود الازدواجية الانتقالية (DOC-10) وربط الهجرات (DOC-09)
  IMPLEMENTATION_PLAN_V1.md                           [إبقاء] خارطة المراحل
  architecture/
    PLATFORM_AND_RUNTIME_ARCHITECTURE.md              [توسيع] Dual-Outbox، دورة الحياة، العامل، الهجرات، ومزامنة الائتمان (DOC-02, DOC-05, DOC-07, DOC-09)
    O2C_WORKFLOW_AND_EVENT_CHOREOGRAPHY.md            [جديد مقترح] دورة O2C المتكاملة وتدفق الأحداث العكسية (DOC-01)
    GLOSSARY_AND_FINANCIAL_INVARIANTS.md              [جديد مقترح] القاموس الموحد وقواعد الدقة المالية (DOC-12)
    ADR/                                              [إبقاء] ADR-001 حتى ADR-005
  analysis/
    01-customers.md .. 14-security.md                 [تحديث انتقائي] خصوصًا 05-credit، 11-integration، 12-sales-reporting، 14-security (DOC-03, DOC-04, DOC-05, DOC-08)
    MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md       [إبقاء/تحديث طفيف] خريطة الوحدات والاعتماديات
    ARCHITECTURE_AUDIT_REPORT_V2.md                   [إبقاء] تقرير التدقيق المحدث
    DOCUMENTATION_DISCOVERY_BLUEPRINT.md              [هذا الملف] مخطط اكتشاف المعرفة والتوثيق
  openapi/v1/
    openapi.yaml                                      [إبقاء] عقد REST
    errors-contract.md                                [توسيع] آلية تحويل أخطاء DB والمجال في httpapi (DOC-06)
  operations/
    configuration-reference.md                        [إبقاء] مرجع التهيئة
    observability-and-slos.md                         [توسيع] سلسلة Correlation واستخراج Tenant/Company (DOC-06)
    deployment-runbook.md                             [توسيع] خطوات التحقق والاعتماديات (DOC-11)
    backup-recovery-runbook.md                        [تحديث] تصحيح أمر pg_dump وإضافة خطوات التحقق (DOC-11)
    dlq-replay-runbook.md                             [توسيع] أمثلة الفحص والتحقق بعد التشغيل (DOC-11)
    reconciliation-runbook.md                         [توسيع] إجراءات المصالحة والتحقق من Idempotency (DOC-11)
  reports/
    BR_TRACEABILITY_MATRIX.md                         [إبقاء]
    PHASE6_RELEASE_READINESS.md                       [تحديث عند التحقق الحي]
  evidences/
    phase6-acceptance-evidence.md                     [إبقاء/تحديث عند التشغيل الحي]
  references/ & archive/                              [إبقاء كما هي دون تكرار]
```

---

## 8. قائمة الوثائق الجديدة والمحدثة ومصفوفة التتبع

### 8.1 الوثائق الجديدة المقترحة (2 وثيقتان فقط)

1. **`docs/architecture/O2C_WORKFLOW_AND_EVENT_CHOREOGRAPHY.md`** (`DOC-01`) — الغرض: توضيح رحلة O2C عبر الوحدات الـ 14 وأبعاد حالة الأمر والتحديثات العكسية عبر `OutboxEventBus`.
2. **`docs/architecture/GLOSSARY_AND_FINANCIAL_INVARIANTS.md`** (`DOC-12`) — الغرض: توحيد المفاهيم المشتركة وقواعد الدقة العشرية (`Decimal`) كمرجع موحد يمنع التكرار.

### 8.2 الوثائق الموجودة التي تحتاج إلى تحديث

- [docs/README.md](../README.md): إضافة الوثائق التشغيلية والتقارير وتقرير التدقيق V2 والوثيقتين الجديدتين.
- [docs/SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md](../SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md): تحديث القسم 4 ليتطابق مع `acl.go` و`ADR-001` (`DOC-03`).
- [docs/architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md](../architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md): توسيع أقسام `Dual-Outbox` ودورة حياة التشغيل وحلقة مزامنة الائتمان (`DOC-02`, `DOC-05`, `DOC-07`, `DOC-09`).
- [docs/MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md): إضافة قسم قيود الازدواجية الانتقالية (`in-memory` vs `postgres`، `readers ...any`، و`internal/credit` الفارغ) (`DOC-10`).
- [docs/analysis/14-security.md](./14-security.md)، [11-integration.md](./11-integration.md)، [12-sales-reporting.md](./12-sales-reporting.md)، [05-credit.md](./05-credit.md): مواءمتها مع السلوك المنفّذ فعليًا (`DOC-03`, `DOC-04`, `DOC-05`, `DOC-08`).
- [docs/openapi/v1/errors-contract.md](../openapi/v1/errors-contract.md) و[docs/operations/observability-and-slos.md](../operations/observability-and-slos.md): توثيق آلية التحويل الآمن للأخطاء وسلسلة Correlation (`DOC-06`).
- `docs/operations/*-runbook.md`: تصحيح خطأ `pg_dump` وإضافة خطوات التحقق (`DOC-11`).

### 8.3 الموضوعات المستبعدة أو المؤجلة (Anti-patterns)

- **توثيق كل ملف Go أو جدول SQL أو Endpoint على حدة:** مستبعد؛ مغطى بالكود و`boundaries_test.go` و`openapi.yaml`.
- **تفاصيل `cmd/accountant-mock`:** مستبعد؛ أداة اختبار محلية فقط لا تحتاج وثيقة مستقلة.
- **إعادة كتابة `docs/archive/plans/*`:** مستبعد؛ أرشيف تاريخي ويجب بقاؤه كما هو وفق سياسة الأرشيف.

---

## 9. خطة تنفيذ مرتبة حسب الأولوية (Waves)

1. **الموجة 1 — الفهم الأساسي والمخاطر الحرجة (Critical):**
   - **النطاق:** `DOC-01` (خريطة O2C)، `DOC-02` (المعاملات والـ Dual-Outbox)، `DOC-03` (مواءمة عقد التكامل وACL)، `DOC-04` (الأمان وRBAC/SoD الفعلي).
   - **معيار القبول:** تطابق مصفوفة الأحداث في المواصفة مع `acl.go` و`ADR-001`، ووضوح مسار `ReturnApproved` و`OutboxEventBus` و`RBAC` لمهندس جديد دون قراءة الكود.
2. **الموجة 2 — سلوك التشغيل والاعتماديات البينية (High):**
   - **النطاق:** `DOC-05` (مزامنة الائتمان)، `DOC-06` (تحويل الأخطاء وCorrelation)، `DOC-07` (دورة الحياة والإغلاق الآمن)، `DOC-10` (الازدواجية الانتقالية)، `DOC-11` (تحديث Runbooks وإصلاح `pg_dump`).
   - **معيار القبول:** خلو أدلة التشغيل من الأخطاء النحوية، وتوضيح قيود `in-memory` و`Drain/Shutdown` بوضوح.
3. **الموجة 3 — المعرفة المساندة والموحدة (Medium):**
   - **النطاق:** `DOC-08` (تحديث `12-sales-reporting.md`)، `DOC-09` (توحيد مرجعية الهجرات والـ FK)، `DOC-12` (القاموس الموحد وقواعد `Decimal`).
   - **معيار القبول:** عدم وجود تكرار لقواعد الهجرات، ووجود مرجع واحد للقاموس الموحد.
4. **الموجة 4 — الحوكمة والفهرسة (Governance):**
   - **النطاق:** تحديث [docs/README.md](../README.md) ليشمل جميع الوثائق الجديدة والمحدثة وأدلة التشغيل.
   - **معيار القبول:** صحة جميع الروابط النسبية وعدم وجود وثائق تشغيلية أو تحليلية يتيمة خارج الفهرس.

---

## 10. أسئلة مفتوحة وقرارات مطلوبة

1. **حالة حدث `sales.adjustment.posted`:** ورد في `ADR-001` لكنه غير مضاف في `acl.go` حتى الآن؛ هل هو مؤجل لمرحلة لاحقة أم متروك عمدًا؟
2. **حالة `WEBHOOK_SECRET`:** مهيأ في `configs/config.go` مع تعليق أنه بانتظار ربط مسار webhook؛ هل هناك خطة لتفعيله قريبًا أم يُوثّق كميزة غير مفعلة حاليًا؟
3. **سياسة التوسيم في `docs/analysis/01`–`14`:** هل يرغب الفريق في تحويل هذه الملفات تدريجيًا من «تصميم مستهدف» إلى «مواصفة متحققة بالكود» أم الإبقاء عليها كتصميم مستهدف مع إسناد التوثيق التنفيذي لوثائق `architecture/`؟
4. **مجلد `internal/credit` الفارغ:** هل يُخطط لإزالته ضمن تنظيف الديون المعمارية أم له غرض مستقبلي؟

---

## 11. التحقق من بوابات الجودة وحالة التنفيذ (Validation & Status)

- **بوابة النطاق والفهم (A):** **Pass** — حُددت حدود المشروع، نقاط الدخول، الوحدات الـ 14، والفصل عن `accountant_integration`.
- **بوابة اختيار المفاهيم (B):** **Pass** — جميع المرشحات تمثل معرفة معمارية/وظيفية/تشغيلية مترابطة وليست جردًا للملفات.
- **بوابة الأدلة والدقة (C):** **Pass** — كل مرشح مدعوم بمسارات ملفات وأرقام أسطر أو رموز مؤكدة، مع فصل الملاحظ عن غير المؤكد.
- **بوابة SSOT والتوثيق القائم (D):** **Pass** — روجعت خريطة `docs/README.md` وكُشفت التعارضات والتكرار قبل اقتراح أي ملف جديد.
- **بوابة الهيكلة والأولويات (E, F):** **Pass** — الهيكل المقترح يمتد من التنظيم الحالي بأقل إضافة، والأولويات مبررة ومرتبطة بموجات تنفيذية.
- **بوابة سلامة النطاق (G):** **Pass** — حُفظ المخطط فقط دون تعديل أي ملف مصدر أو وثيقة أخرى في المشروع، وصُرح بحدود الفحص بوضوح.
