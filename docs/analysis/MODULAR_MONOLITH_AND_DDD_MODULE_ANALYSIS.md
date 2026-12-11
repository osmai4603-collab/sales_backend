# التحليل الهندسي التفصيلي لوحدات `sales_backend` (Modular Monolith + Selective DDD)

> [!NOTE]
> **حالة الوثيقة: مواءمة توثيقية متحققة جزئيًا.**
>
> هذا الجدول يعكس اختبارات المعمارية والتقسيم الفعلي لحزم Go.
> تقرير التدقيق القديم محفوظ كسجل تاريخي؛ راجع سجل حالة التنفيذ في [تقرير التدقيق المعماري المستقل](ARCHITECTURE_AUDIT_REPORT.md).

> **الوثائق المرجعية المرتبطة:**  
>
> - [SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md](../SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md)  
> - [MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md)  
> - [DDD_AND_MODULAR_MONOLITH_REFERENCES.md](../references/DDD_AND_MODULAR_MONOLITH_REFERENCES.md)

---

## 1.0 حالة التنفيذ الفعلية (`Implementation Status`)

هذه القائمة هي خط أساس تشغيلي قابل للمراجعة؛ لا تتحول بنية المجلدات وحدها إلى كيان معماري منفذ.

| الوحدة | الحالة الفعلية الراهنة | ما هو موجود فعليًا | الفجوة الأساسية |
| :--- | :--- | :--- | :--- |
| `customers` | `جزئي / Postgres` | واجهة عامة ومحول Postgres ضمن `internal/adapters/postgres` وعزل المستأجر | الحزم الداخلية contracts/adapters موجودة؛ اتساق اتفاقيات الوحدة واختبارات الحدود يحتاج إكمال |
| `catalog` | `جزئي / Postgres` | واجهة عامة ومحول Postgres للمنتجات والوحدات | الحزم الداخلية contracts/adapters موجودة؛ لا يتضمن كل التصميم المستهدف domain/application منفصلين |
| `pricing` | `جزئي / Domain + تطبيقات` | Domain وapplication وcontracts وadapters/Postgres في الحزم الداخلية | اكتمال محول التخزين وسطح التنفيذ يحتاج دليل اختبارات وتكامل إضافي |
| `credit` | `جزئي / Domain + Postgres` | Domain وapplication وcontracts وadapters/Postgres واختبارات Domain | الاعتماديات وضبط الحدود وسطح التكامل يحتاج تحققًا إضافيًا |
| `quotations` | `جزئي / Domain + Postgres` | Domain وapplication وcontracts وadapters/Postgres | اكتمال قواعد التحويل والتكامل يحتاج أدلة اختبارات وتشغيلية |
| `orders` | `Verified معمارياً / Postgres` | Domain وApplication وadapters/Postgres واختبارات | اجتياز اختبارات حدود الوحدة وملكية SQL؛ لا يُستنتج اكتمال الحكم التجاري من بوابة المعمارية وحدها |
| `fulfillment` | `Verified معمارياً / Postgres` | Domain وApplication وadapters/Postgres واختبارات | اجتياز اختبارات حدود الوحدة وملكية SQL؛ لا توجد تبعية تجارية مباشرة إلى `integration` |
| `invoicing` | `Verified معمارياً / Postgres` | Domain وApplication وadapters/Postgres واختبارات | اجتياز اختبارات حدود الوحدة وملكية SQL؛ التحقق التجاري مرتبط باختبارات الوحدة والتكامل |
| `payments` | `Verified معمارياً / Postgres` | Domain وApplication وadapters/Postgres واختبارات | اجتياز اختبارات حدود الوحدة وملكية SQL؛ الواجهات التجارية تتطلب تحققًا مستقلًا |
| `returns` | `Verified معمارياً / Postgres` | Domain وApplication وadapters/Postgres واختبارات | اجتياز اختبارات حدود الوحدة وملكية SQL؛ توافق دورة الإرجاع والفوترة موثق في ملف الوحدة |
| `integration` | `جزئي / Operational` | ACL وOutbox وHTTP Client وreconciler واختبارات | اكتمال عقود الحوض الخارجي والتشغيلية يحتاج تحقق تكامل كامل |
| `sales_reporting` | `جزئي / Postgres` | جذر الوحدة واستعلامات إسقاط وتقارير Postgres؛ حزم projections وqueries موجودة | حزم القراءة والتوقعات تحتاج تكاملًا واختبارات قبول أوضح |
| `security` | `جزئي / RBAC + Postgres` | JWT وRBAC وSoD وWebhook وعزل النطاق وحزمة Postgres | اعتماد الصلاحيات بالكامل كبيانات PostgreSQL واختبارات التهيئة يحتاجان توثيقًا تشغيليًا |
| `audit` | `جزئي / Postgres` | مسجل Postgres وواجهات عامة واختبارات | إكمال تكامل كل الوحدات وسجل append-only آمن تشغيليًا |

حالات التقييم المستخدمة أعلاه:

- **Verified معمارياً:** اجتازت الحزمة اختبارات حدود الوحدة وملكية SQL؛ لا يعني ذلك اكتمال كل قاعدة عمل أو تكامل خارجي.
- **جزئي:** واجهات أو كود تشغيلي موجود، لكن الحزم أو الطبقات أو التخزين المطلوب غير مكتمل.
- **غير مكتمل:** التنفيذ لا يحقق جوهر الوحدة أو يقتصر على Domain/doc packages.

هذه الحالة مشتقة من الكود والاختبارات الحالية ويجب تحديثها عند تنفيذ كل صنف أو عند فتح/إغلاق بند ARCH-010.

## 1. المعمارية المعتمدة على المستويين (Macro & Micro Architecture)

### 1.1 على مستوى النظام الكلي (Macro Level): Application Modules مقابل Bounded Contexts

يُبنى `sales_backend` بوصفه **Modular Monolith** مقسمًا برمجيًا إلى **14 وحدة تطبيقية (Application Modules)** داخل وحدة نشر واحدة، مع فصل تشغيلي بين `cmd/api` و`cmd/worker` و`cmd/admin`.

> **تمييز معماري مهم:** ليست كل وحدة تطبيقية بالضرورة `Bounded Context` بالمعنى الضيق لـ DDD:
>
> - **سياقات المجال التجاري (Domain Bounded Contexts):** `customers`, `catalog`, `pricing`, `quotations`, `credit`, `orders`, `fulfillment`, `invoicing`, `payments`, `returns`.
> - **وحدة التكامل والترجمة (ACL Module):** `integration`.
> - **وحدة نماذج القراءة (Read Model Module):** `sales_reporting`.
> - **الوحدات العرضية (Cross-Cutting Modules):** `security`, `audit`.

### 1.2 على مستوى المكونات الداخلية (Micro Level): Hexagonal / Clean أم Layered؟

وفقًا لإرشادات Microsoft (*Common Web Application Architectures*, *Use Tactical DDD*) ومبدأ تجنب التعقيد غير المبرر، **لا نطبق معمارية واحدة جامدة على كل الوحدات**، بل نختار المعمارية الداخلية حسب مستوى تعقيد قواعد العمل في كل وحدة:

| التصنيف المعماري | أين يُستخدم؟ | البنية الداخلية في Go | لماذا هذا المستوى؟ |
| :--- | :--- | :--- | :--- |
| **1. Hexagonal Architecture (Ports & Adapters) + Tactical DDD** | `orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, `credit` | `domain/` (نقي بلا `pgx` أو `http`) ← `application/` (Use Cases + Ports) ← `adapters/` (Postgres, HTTP, Event Bus) داخل `internal/` | تتطابق Hexagonal مع Clean Architecture في **قاعدة الاعتماد للداخل (Dependency Rule)**، وتناسب Go لأنها تحمي الـ Aggregates والـ State Machines من تفاصيل التخزين والنقل دون طبقات زائدة |
| **2. Pragmatic Layered (Simple CRUD + Validation)** | `customers`, `catalog` | `public api` ← `service` (تحقق وسياسات بسيطة) ← `postgres store` | لا توجد دورات حياة معقدة أو قواعد توازن مالي تبرر Aggregates وDomain Events ثقيلة |
| **3. Hexagonal + Anti-Corruption Layer (ACL) + Outbox** | `integration` | `ports` + `acl_mapper` (تحويل أحداث المبيعات إلى `inboundWireEvent`) + `outbox_store` + `http_client` + `reconciler` | عزل تام بين لغة مجال المبيعات وعقود `accountant_integration` (`sales.go` / `financial.go`) |
| **4. CQRS-lite / Read Models** | `sales_reporting` | مستمعات أحداث (`event projections`) + استعلامات قراءة (`query handlers`) | فصل قراءة التقارير والتحليلات عن جداول المعاملات التشغيلية |
| **5. Cross-Cutting Policy / Append-Only** | `security`, `audit` | سياسات RBAC/SoD/Tenant-Scoping + سجل `append-only` | خدمات أفقية تُستدعى عبر عقود خفيفة من بوابة الـ API أو الطبقات التطبيقية |

---

## 2. خريطة الوحدات واتجاه الاعتماديات (Dependency Direction)

### 2.1 القاعدة الذهبية لاتجاه الاعتماديات

1. **الاعتماد المتزامن (Synchronous Calls):** يتجه دائمًا من الوحدات اللاحقة في دورة O2C نحو الوحدات الأساسية السابقة، وعبر **Public API** فقط (واجهات Go وDTOs في جذر الوحدة).
2. **التواصل العكسي (Reverse Updates):** يُمنع منعًا باتًا استدعاء وحدة سابقة لوحدة لاحقة مباشرة (مثل `orders` يستدعي `invoicing`). أي تحديث عكسي (مثل تحديث `Invoicing Status` أو `Fulfillment Status` في `orders`) يتم عبر **Domain Events** غير متزامنة.
3. **اتجاه التبعية نحو المحاسبة:** الوحدات التجارية (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`) **لا تستورد** وحدة `integration`؛ بل تنشر أحداث مجالها، وتستمع `integration` لتلك الأحداث (Inversion of Control).

### 2.2 مخطط الاعتماديات البرمجية المباشرة (Compile-Time Dependency Graph - DAG)

يمثل هذا المخطط **الاستيراد المباشر لحزم Go فقط** (`go list`). لاحظ أن `integration` و`sales_reporting` لا تُستوردان من أي وحدة تجارية، وأن الاتصال العكسي لا يظهر هنا لأنه يتم عبر الأحداث:

```mermaid
flowchart LR
    security["security (Cross-cutting)"]
    audit["audit (Cross-cutting)"]
    customers["customers (Supporting)"]
    catalog["catalog (Supporting)"]
    pricing["pricing (DDD Core)"]
    credit["credit (Policy)"]
    quotations["quotations (Core)"]
    orders["orders (DDD Core)"]
    fulfillment["fulfillment (DDD Core)"]
    invoicing["invoicing (DDD Core)"]
    payments["payments (DDD Core)"]
    returns["returns (DDD Core)"]

    customers --> security
    customers --> audit
    catalog --> security
    catalog --> audit

    pricing --> catalog
    pricing --> customers
    pricing --> security

    credit --> customers
    credit --> security

    quotations --> customers
    quotations --> catalog
    quotations --> pricing
    quotations --> security
    quotations --> audit

    orders --> customers
    orders --> catalog
    orders --> pricing
    orders --> credit
    orders --> quotations
    orders --> security
    orders --> audit

    fulfillment --> orders
    fulfillment --> security
    fulfillment --> audit

    invoicing --> orders
    invoicing --> fulfillment
    invoicing --> pricing
    invoicing --> customers
    invoicing --> security
    invoicing --> audit

    payments --> customers
    payments --> invoicing
    payments --> security
    payments --> audit

    returns --> orders
    returns --> fulfillment
    returns --> invoicing
    returns --> security
    returns --> audit
```

### 2.3 مخطط تدفق الأحداث والبيانات غير المتزامن (Event & Data Flow)

يمثل هذا المخطط **الاشتراك في الأحداث وتدفق البيانات العكسي** عبر `EventBus` / `Outbox` دون أي استيراد برمجي عكسي:

```mermaid
flowchart LR
    orders["orders"]
    fulfillment["fulfillment"]
    invoicing["invoicing"]
    payments["payments"]
    returns["returns"]
    credit["credit"]
    integration["integration (ACL + Outbox)"]
    reporting["sales_reporting (Read Model)"]
    accountant["accountant_integration (External)"]

    fulfillment -. "DeliveryRecorded / OrderFulfillmentCompleted" .-> orders
    invoicing -. "InvoiceCommercialPosted / CreditNoteIssued" .-> orders
    payments -. "PaymentRecorded" .-> orders
    returns -. "ReturnApproved" .-> invoicing

    orders -. "OrderConfirmed" .-> integration
    fulfillment -. "DeliveryCompleted" .-> integration
    invoicing -. "InvoiceCommercialPosted / CreditNoteIssued / DebitNoteIssued" .-> integration
    payments -. "AdvanceReceived" .-> integration

    integration -- "POST /v1/inbound/sales/events" --> accountant
    accountant -- "Status / Exposure Sync" --> integration
    integration -. "CreditExposureSynced" .-> credit

    orders -. "Domain Events" .-> reporting
    fulfillment -. "Domain Events" .-> reporting
    invoicing -. "Domain Events" .-> reporting
    payments -. "Domain Events" .-> reporting
    returns -. "Domain Events" .-> reporting
```

---

## 3. التحليل التفصيلي للوحدات والضوابط التسعة

> **تذكير بالضوابط التسعة المشتركة آليًا على مستوى المشروع:**  
>
> - **Encapsulation:** كل تفاصيل التنفيذ داخل `internal/modules/<module>/internal/...` (يفرضه مترجم Go).  
> - **Architecture Tests:** حزمة `tests/architecture/boundaries_test.go` تفحص `go list -json` أو `go/packages` في CI لمنع أي استيراد مخالف لمصفوفة الاعتماديات أو استيراد `pgx`/`net/http` داخل `domain/`.  
> - **Data Ownership:** يُمنع أي استعلام SQL عابر لجداول وحدة أخرى أو `JOIN` بين جداول وحدتين.

---

> **مبدأ المصدر الواحد للحقيقة (Single Source of Truth):** لمنع التضارب والازدواجية، تم نقل التفاصيل الكاملة لكل وحدة (قواعد العمل `BR-*`، الثوابت، والضوابط التسعة) إلى ملفها المستقل في الفهرس أدناه، وتبقى هذه الوثيقة مرجعًا للخريطة الكلية والاعتماديات فقط.

## 4. فهرس الملفات المستقلة للوحدات (14 ملفًا تفصيليًا)

تم تفصيل الدراسة الاستراتيجية (Bounded Contexts, Ubiquitous Language, Context Mapping) والتصميم التكتيكي والضوابط التسعة لكل وحدة في ملف مستقل:

| # | الوحدة | التصنيف الاستراتيجي | الملف المستقل |
| :--- | :--- | :--- | :--- |
| 1 | `customers` | Supporting | [01-customers.md](./01-customers.md) |
| 2 | `catalog` | Supporting | [02-catalog.md](./02-catalog.md) |
| 3 | `pricing` | Core / Rule-Heavy | [03-pricing.md](./03-pricing.md) |
| 4 | `quotations` | Core / Pre-Order | [04-quotations.md](./04-quotations.md) |
| 5 | `credit` | Supporting / Policy | [05-credit.md](./05-credit.md) |
| 6 | `orders` | Core Domain | [06-orders.md](./06-orders.md) |
| 7 | `fulfillment` | Core Domain | [07-fulfillment.md](./07-fulfillment.md) |
| 8 | `invoicing` | Core Financial Commercial | [08-invoicing.md](./08-invoicing.md) |
| 9 | `payments` | Core Financial Commercial | [09-payments.md](./09-payments.md) |
| 10 | `returns` | Core Domain | [10-returns.md](./10-returns.md) |
| 11 | `integration` | ACL + Outbox | [11-integration.md](./11-integration.md) |
| 12 | `sales_reporting` | CQRS-lite / Read Model | [12-sales-reporting.md](./12-sales-reporting.md) |
| 13 | `audit` | Cross-Cutting Compliance | [13-audit.md](./13-audit.md) |
| 14 | `security` | Cross-Cutting Security | [14-security.md](./14-security.md) |

---

## 5. خلاصة التنفيذ في Go

1. **البدء بـ `Hexagonal + Tactical DDD`** للوحدات السبع الأساسية ذات التعقيد الحقيقي (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, `credit`).
2. **الاحتفاظ ببساطة `Pragmatic Layered`** في `customers` و`catalog`.
3. **حماية الحدود آليًا** من اليوم الأول عبر `internal/modules/<name>/internal/` وملف `tests/architecture/boundaries_test.go` في خط الـ CI.
