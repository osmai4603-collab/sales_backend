# 2. System, Backend Capability, and Discovery Coverage

## 2.1 System and Capability Map

يمثل `sales_backend` نظام Modular Monolith بلغة Go يطبق دورة `Order-to-Cash` مع عزل الوحدات (`internal/modules/*`) وتكامل محاسبي غير متزامن عبر Transactional Outbox (`cmd/worker`).

| Capability ID | Business capability | Purpose/outcome | Relevant modules/boundaries | Supported operations | Dependencies | User need/workflow | Evidence | Confidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `CAP-001` | Customer Management | إنشاء عميل وتحديث حالته وعرض ملفه للتحقق من أهليته للبيع الآجل | `customers` | `OPR-004`, `OPR-005`, `OPR-006` (`UpdateCustomer` غير مكشوف) | PostgreSQL | `NEED-001`, `WF-001` | `EVD-002`, `EVD-005` | High (Verified) |
| `CAP-002` | Product Catalog | تسجيل منتجات/خدمات قابلة للبيع وعرضها | `catalog` | `OPR-007`, `OPR-008`, `OPR-009` (`DeactivateProduct` غير مكشوف) | PostgreSQL | `NEED-002`, `WF-002` | `EVD-002`, `EVD-006` | High (Verified) |
| `CAP-003` | Pricing Calculation | احتساب تسعير تفصيلي للسطور والخصومات والضرائب وفحص حد خصم الدور | `pricing`, `catalog` | `OPR-010` | `catalog` | `NEED-003`, `WF-003` | `EVD-002`, `EVD-007` | High (Verified) |
| `CAP-004` | Quotations | إنشاء وتأكيد عروض الأسعار قبل التحويل لأمر بيع | `quotations` | `OPR-011`, `OPR-012` (`Send/Cancel/Convert` غير مكشوفة) | `customers`, `catalog` | `NEED-004`, `WF-004` | `EVD-002`, `EVD-008` | High (Verified) |
| `CAP-005` | Sales Orders & Approvals | إنشاء أوامر البيع، تقييم الائتمان وحد الخصم، الاعتماد (SoD)، التأكيد، والإلغاء | `orders`, `customers`, `catalog`, `pricing`, `credit`, `security`, `audit` | `OPR-013`, `OPR-014`, `OPR-015`, `OPR-016` | `credit`, `pricing`, `audit` | `NEED-005`, `WF-005` | `EVD-002`, `EVD-009`, `EVD-010` | High (Verified) |
| `CAP-006` | Fulfillment / Delivery | تسجيل تسليمات جزئية أو كلية لأمر مؤكد دون تجاوز الكمية المطلوبة | `fulfillment`, `orders`, `audit` | `OPR-017` | `orders` | `NEED-006`, `WF-006` | `EVD-002`, `EVD-011` | High (Verified) |
| `CAP-007` | Invoicing & Notes | إنشاء الفواتير وفق سياسة `ORDERED`/`DELIVERED`، اعتمادها وترحيلها (SoD)، وإصدار إشعارات دائن/مدين | `invoicing`, `orders`, `customers`, `security`, `audit`, `integration` | `OPR-018`, `OPR-019`, `OPR-020`, `OPR-021` | `orders`, `integration` | `NEED-007`, `WF-007` | `EVD-002`, `EVD-012` | High (Verified) |
| `CAP-008` | Payments & Refunds | تسجيل المدفوعات والدفعات المقدمة، تخصيصها على الفواتير المفتوحة، وتسجيل الاسترداد | `payments`, `customers`, `invoicing`, `audit`, `integration` | `OPR-022`, `OPR-023`, `OPR-024`, `OPR-025` | `invoicing`, `integration` | `NEED-008`, `WF-008` | `EVD-002`, `EVD-013` | High (Verified) |
| `CAP-009` | Sales Returns | طلب إرجاع بضاعة، الاعتماد، الفحص، الإكمال (يولد إشعار دائن تلقائياً)، أو الرفض | `returns`, `invoicing`, `fulfillment`, `orders`, `audit` | `OPR-026`, `OPR-027`, `OPR-028`, `OPR-029`, `OPR-030` | `invoicing`, `orders` | `NEED-009`, `WF-009` | `EVD-002`, `EVD-014` | High (Verified) |
| `CAP-010` | Sales Reporting | استعلامات ملخص المبيعات، متأخرات التسليم/الفوترة، وأعمار الديون التجارية | `sales_reporting`, `security` | `OPR-031`, `OPR-032`, `OPR-033`, `OPR-035` | `eventbus` projections | `NEED-010`, `WF-010` | `EVD-002`, `EVD-015` | High (Verified) |
| `CAP-011` | Accounting Integration & Credit Sync | نشر أحداث Outbox، استطلاع حالة المحاسبة، ومزامنة التعرض الائتماني | `integration`, `credit`, `customers`, `cmd/worker`, `cmd/admin` | `OPR-001`, `OPR-034`, `OPR-036`, `OPR-037` | External Accounting Service | Internal / System-to-system | `EVD-016`, `EVD-017` | High (Verified) |
| `CAP-012` | Security, RBAC, Audit & Health | مصادقة JWT، صلاحيات RBAC من Postgres، فصل المهام SoD، وسجل تدقيق غير قابل للتعديل | `security`, `audit`, `platform/server` | `OPR-002`, `OPR-003` (لا توجد HTTP APIs لإدارة الأدوار أو قراءة التدقيق) | PostgreSQL | Cross-cutting | `EVD-003`, `EVD-004` | High (Verified) |

---

## 2.2 Backend Discovery Coverage Matrix

| Coverage ID | Dimension/item | Scope disposition | Inspection status | Sources/paths inspected | Behavior traced | Related IDs | Limitations/impact |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `COV-001` | Runtime: `cmd/api` HTTP server & routes | In scope | Complete | `cmd/api/main.go`, `internal/transport/httpapi/routes.go`, `internal/transport/httpapi/errors.go`, `internal/platform/server/server.go` | تم تتبع جميع المسارات (33 عملية/مسار)، middleware JWT، Correlation ID، وتحويل الأخطاء | `OPR-001`..`OPR-033`, `EVD-001`..`EVD-003` | لم يُشغَّل الخادم فعلياً (Read-only) |
| `COV-002` | Runtime: `cmd/worker` & `cmd/admin` | In scope | Complete | `cmd/worker/main.go`, `cmd/worker/credit_sync.go`, `cmd/admin/main.go` | تم تتبع Outbox publisher، status poller، credit sync، وCLI admin (`reconcile`, `dlq-replay`) | `OPR-034`..`OPR-037`, `GAP-013` | لا توجد واجهات HTTP لعمليات `cmd/admin` |
| `COV-003` | Module: `customers` & `catalog` | In scope | Complete | `internal/modules/customers/*`, `internal/modules/catalog/*`, `migrations/0002..0003` | تتبع واجهات Facade/Service، التحقق من المدخلات، حالات العميل، والعنوان الافتراضي | `CAP-001`, `CAP-002`, `DOM-001`, `DOM-002` | `UpdateCustomer` و`DeactivateProduct` غير مكشوفين في HTTP |
| `COV-004` | Module: `pricing` & `quotations` | In scope | Complete | `internal/modules/pricing/*`, `internal/modules/quotations/*`, `migrations/0004,0006` | تتبع حسابات التسعير، تقريب العملات، حد خصم الدور، ودورة حياة عرض السعر | `CAP-003`, `CAP-004`, `DOM-003`, `DOM-004` | `Send/Cancel/Convert` لعروض الأسعار غير مكشوفة في HTTP |
| `COV-005` | Module: `orders` & `credit` | In scope | Complete | `internal/modules/orders/*`, `internal/modules/credit/*`, `migrations/0005,0007` | تتبع إنشاء الأمر، تقييم الائتمان، طلبات الاعتماد، SoD، التأكيد، والإلغاء | `CAP-005`, `DOM-005`, `DOM-006` | `credit` بدون HTTP APIs؛ `GetOrderSnapshot` غير مكشوف |
| `COV-006` | Module: `fulfillment`, `invoicing`, `payments`, `returns` | In scope | Complete | `internal/modules/{fulfillment,invoicing,payments,returns}/*`, `migrations/0008..0011,0014` | تتبع التسليم، سياسات الفوترة، SoD، التخصيص، الاسترداد، والمرتجعات | `CAP-006`..`CAP-009`, `DOM-007`..`DOM-010` | لا توجد مسارات `GET` للقوائم/التفاصيل في `routes.go` |
| `COV-007` | Module: `sales_reporting` & `integration` | In scope | Complete | `internal/modules/sales_reporting/*`, `internal/modules/integration/*`, `migrations/0012..0013,0015` | تتبع تقارير الإسقاطات الثلاثة، ترقيم `commercial-aging`، ومقاييس Outbox | `CAP-010`, `CAP-011`, `OPR-031`..`OPR-035` | تعتمد التقارير على إسقاطات غير متزامنة (Eventual consistency) |
| `COV-008` | Authorization: `security` & `audit` | In scope | Complete | `internal/modules/security/*`, `internal/transport/httpapi/middleware/security.go`, `migrations/0001_security_and_audit.sql` | تتبع JWT HS256، DB-backed RBAC (TTL 30s)، SoD، وappend-only audit tables | `ACT-001`..`ACT-007`, `EVD-003`, `EVD-004` | لا توجد مسارات HTTP لإدارة المستخدمين/الأدوار أو قراءة التدقيق |
| `COV-009` | Contracts & Docs: [`docs/openapi/v1`](../openapi/v1) | In scope | Complete | [`openapi.yaml`](../openapi/v1/openapi.yaml), [`errors-contract.md`](../openapi/v1/errors-contract.md), [`PHASE6_RELEASE_READINESS.md`](../reports/PHASE6_RELEASE_READINESS.md) | مقارنة OpenAPI مع `routes.go` وكشف التناقضات (headers, 202 vs 201, reject RBAC) | `GAP-005`..`GAP-008`, `EVD-001` | OpenAPI يفتقر إلى schemas الطلب/الاستجابة لمعظم المسارات |
| `COV-010` | Verification: [`tests`](../../tests) & Sandbox | In scope | Partial | [`phase6-acceptance-evidence.md`](../evidences/phase6-acceptance-evidence.md), [`PHASE6_RELEASE_READINESS.md`](../reports/PHASE6_RELEASE_READINESS.md) | فحص وجود مصفوفة القبول والاختبارات المعمارية | `EVD-018` | لم تُشغّل اختبارات PostgreSQL/Docker Sandbox في هذه الجلسة |

**Scope disposition counts (by discovery dimension):**

| Dimension | In scope | Out of scope | Not relevant to UI | Unknown scope |
| --- | ---: | ---: | ---: | ---: |
| Runtime & Entry Points | 2 | 0 | 0 | 0 |
| Business Modules | 5 | 0 | 0 | 0 |
| Authorization & Security | 1 | 0 | 0 | 0 |
| Contracts & Docs | 1 | 0 | 0 | 0 |
| Verification Sources | 1 | 0 | 0 | 0 |

**Inspection status counts for in-scope items:**

| Dimension | Complete | Partial | Not inspected | Blocked | Not found after bounded search |
| --- | ---: | ---: | ---: | ---: | ---: |
| Discovery Items (`COV-001`..`COV-010`) | 9 | 1 | 0 | 0 | 0 |
| Discovered Operations (`OPR-001`..`OPR-038`) | 38 | 0 | 0 | 0 | 0 |

> **Denominator rule:** إجمالي عناصر التغطية = 10 (`9/10` Complete، `1/10` Partial وهو `COV-010` بسبب عدم تشغيل بيئة Sandbox). إجمالي العمليات المكتشفة = 38 (`OPR-001`..`OPR-038`).

---

## 2.3 Operation Inventory and Disposition

| OPR ID | Operation/interface | Consumer/disposition | Capability/workflow | Inspection status | CTR ID(s)/readiness | Evidence | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `OPR-001` | `GET /metrics` | System-to-system | `CAP-011` | Complete | `Not applicable` | `EVD-002` | مقاييس Prometheus، محمية بصلاحية `integration.read` |
| `OPR-002` | `GET /healthz` | System-to-system | `CAP-012` | Complete | `Not applicable` | `EVD-001` | فحص Liveness للبنية التحتية |
| `OPR-003` | `GET /readyz` | System-to-system | `CAP-012` | Complete | `Not applicable` | `EVD-001` | فحص Readiness وقاعدة البيانات |
| `OPR-004` | `POST /api/v1/customers` | UI-relevant | `CAP-001` / `WF-001` | Complete | `CTR-001` (Conditional) | `EVD-002`, `EVD-005` | إنشاء عميل؛ يتأثر بتناقض PascalCase و`Idempotency-Key` |
| `OPR-005` | `GET /api/v1/customers/{id}` | UI-relevant | `CAP-001` / `WF-001` | Complete | `CTR-002` (Ready) | `EVD-002`, `EVD-005` | عرض ملف عميل محدد بـ UUID |
| `OPR-006` | `PATCH /api/v1/customers/{id}/status` | UI-relevant | `CAP-001` / `WF-001` | Complete | `CTR-003` (Conditional) | `EVD-002`, `EVD-005` | تغيير حالة العميل (`Active`/`Suspended`/`Blocked`) |
| `OPR-007` | `POST /api/v1/products` | UI-relevant | `CAP-002` / `WF-002` | Complete | `CTR-004` (Conditional) | `EVD-002`, `EVD-006` | إنشاء منتج؛ يتأثر بـ PascalCase وعدم وجود قائمة UOM endpoint |
| `OPR-008` | `GET /api/v1/products/{id}` | UI-relevant | `CAP-002` / `WF-002` | Complete | `CTR-005` (Ready) | `EVD-002`, `EVD-006` | عرض منتج محدد |
| `OPR-009` | `GET /api/v1/products` | UI-relevant | `CAP-002` / `WF-002` | Complete | `CTR-006` (Ready) | `EVD-002`, `EVD-006` | قائمة المنتجات القابلة للبيع (بدون Pagination) |
| `OPR-010` | `POST /api/v1/pricing/quotes` | UI-relevant | `CAP-003` / `WF-003` | Complete | `CTR-007` (Ready) | `EVD-002`, `EVD-007` | احتساب تسعير وتحديد الحاجة لاعتماد الخصم |
| `OPR-011` | `POST /api/v1/quotations` | UI-relevant | `CAP-004` / `WF-004` | Complete | `CTR-008` (Conditional) | `EVD-002`, `EVD-008` | إنشاء عرض سعر؛ لا يوجد GET لعرضه لاحقاً |
| `OPR-012` | `POST /api/v1/quotations/{id}/confirm` | UI-relevant | `CAP-004` / `WF-004` | Complete | `CTR-009` (Conditional) | `EVD-002`, `EVD-008` | تأكيد عرض السعر |
| `OPR-013` | `POST /api/v1/orders` | UI-relevant | `CAP-005` / `WF-005` | Complete | `CTR-010` (Conditional) | `EVD-002`, `EVD-009` | إنشاء أمر بيع؛ تناقض `201` مقابل `202` في OpenAPI |
| `OPR-014` | `POST /api/v1/orders/{id}/confirm` | UI-relevant | `CAP-005` / `WF-005` | Complete | `CTR-011` (Conditional) | `EVD-002`, `EVD-009` | تأكيد أمر بيع |
| `OPR-015` | `POST /api/v1/orders/{id}/approve` | UI-relevant | `CAP-005` / `WF-005` | Complete | `CTR-012` (Conditional) | `EVD-002`, `EVD-009` | اعتماد خصم/ائتمان للأمر مع فحص SoD |
| `OPR-016` | `POST /api/v1/orders/{id}/cancel` | UI-relevant | `CAP-005` / `WF-005` | Complete | `CTR-013` (Conditional) | `EVD-002`, `EVD-009` | إلغاء أمر قبل بدء التنفيذ |
| `OPR-017` | `POST /api/v1/orders/{id}/deliveries` | UI-relevant | `CAP-006` / `WF-006` | Complete | `CTR-014` (Conditional) | `EVD-002`, `EVD-011` | تسجيل تسليم جزئي/كلي |
| `OPR-018` | `POST /api/v1/invoices` | UI-relevant | `CAP-007` / `WF-007` | Complete | `CTR-015` (Conditional) | `EVD-002`, `EVD-012` | إنشاء مسودة فاتورة |
| `OPR-019` | `POST /api/v1/invoices/{id}/approve` | UI-relevant | `CAP-007` / `WF-007` | Complete | `CTR-016` (Conditional) | `EVD-002`, `EVD-012` | اعتماد وترحيل الفاتورة (SoD) |
| `OPR-020` | `POST /api/v1/credit-notes` | UI-relevant | `CAP-007` / `WF-007` | Complete | `CTR-017` (Conditional) | `EVD-002`, `EVD-012` | إصدار إشعار دائن |
| `OPR-021` | `POST /api/v1/debit-notes` | UI-relevant | `CAP-007` / `WF-007` | Complete | `CTR-018` (Conditional) | `EVD-002`, `EVD-012` | إصدار إشعار مدين |
| `OPR-022` | `POST /api/v1/payments` | UI-relevant | `CAP-008` / `WF-008` | Complete | `CTR-019` (Conditional) | `EVD-002`, `EVD-013` | تسجيل دفعة (مع `idempotency_key` في الجسم) |
| `OPR-023` | `POST /api/v1/payments/{id}/allocate` | UI-relevant | `CAP-008` / `WF-008` | Complete | `CTR-020` (Blocked) | `EVD-002`, `EVD-013` | تخصيص دفعة لفاتورة؛ حقل `Amount` PascalCase ومعاملات ميتة |
| `OPR-024` | `POST /api/v1/advances` | UI-relevant | `CAP-008` / `WF-008` | Complete | `CTR-021` (Conditional) | `EVD-002`, `EVD-013` | تسجيل دفعة مقدمة (`ADVANCE`) |
| `OPR-025` | `POST /api/v1/refunds` | UI-relevant | `CAP-008` / `WF-008` | Complete | `CTR-022` (Conditional) | `EVD-002`, `EVD-013` | تسجيل استرداد مالي |
| `OPR-026` | `POST /api/v1/returns` | UI-relevant | `CAP-009` / `WF-009` | Complete | `CTR-023` (Conditional) | `EVD-002`, `EVD-014` | طلب إرجاع مبيعات |
| `OPR-027` | `POST /api/v1/returns/{id}/approve` | UI-relevant | `CAP-009` / `WF-009` | Complete | `CTR-024` (Conditional) | `EVD-002`, `EVD-014` | اعتماد طلب الإرجاع |
| `OPR-028` | `POST /api/v1/returns/{id}/inspect` | UI-relevant | `CAP-009` / `WF-009` | Complete | `CTR-025` (Conditional) | `EVD-002`, `EVD-014` | فحص المرتجع |
| `OPR-029` | `POST /api/v1/returns/{id}/complete` | UI-relevant | `CAP-009` / `WF-009` | Complete | `CTR-026` (Conditional) | `EVD-002`, `EVD-014` | إكمال المرتجع وإصدار إشعار دائن تلقائي |
| `OPR-030` | `POST /api/v1/returns/{id}/reject` | UI-relevant | `CAP-009` / `WF-009` | Complete | `CTR-027` (Blocked) | `EVD-002`, `EVD-001` | رفض المرتجع؛ تضارب صلاحية `sales.modify` مقابل `sales.approve` |
| `OPR-031` | `GET /api/v1/reports/sales-summary` | UI-relevant | `CAP-010` / `WF-010` | Complete | `CTR-028` (Ready) | `EVD-002`, `EVD-015` | ملخص المبيعات حسب الفترة |
| `OPR-032` | `GET /api/v1/reports/fulfillment-backlog` | UI-relevant | `CAP-010` / `WF-010` | Complete | `CTR-029` (Ready) | `EVD-002`, `EVD-015` | متأخرات التسليم والفوترة |
| `OPR-033` | `GET /api/v1/reports/commercial-aging` | UI-relevant | `CAP-010` / `WF-010` | Complete | `CTR-030` (Ready) | `EVD-002`, `EVD-015` | أعمار الديون التجارية (مرقّمة `page`/`page_size`) |
| `OPR-034` | `integration.RunWorker` (Outbox/Status) | System-to-system | `CAP-011` | Complete | `Not applicable` | `EVD-016` | ناشر Outbox غير متزامن لخدمة المحاسبة |
| `OPR-035` | `sales_reporting.RunProjectionWorker` | Internal orchestration | `CAP-010` | Complete | `Not applicable` | `EVD-015` | تحديث إسقاطات التقارير في الخلفية |
| `OPR-036` | `cmd/worker` `creditSyncLoop` | System-to-system | `CAP-011` | Complete | `Not applicable` | `EVD-017` | مزامنة التعرض الائتماني من المحاسبة كل دقيقة |
| `OPR-037` | `cmd/admin` (`migrate`, `reconcile`, `dlq-replay`) | Not user-facing by policy (CLI only) | `CAP-011` | Complete | `Not applicable` | `EVD-016` | أوامر CLI تشغيلية؛ لا توجد واجهة HTTP لها |
| `OPR-038` | Unexposed Domain/Facade Methods (`UpdateCustomer`, `DeactivateProduct`, `GetOrderSnapshot`, `GetInvoiceSummary`, `GetReturnSummary`, `Quotation.Send/Cancel/Convert`) | Internal orchestration / Unexposed | `CAP-001`..`CAP-009` | Complete | `Not applicable` (`GAP-001`, `GAP-014`) | `EVD-005`..`EVD-014` | دوال موجودة بالخدمات لكن غير مربوطة بمسارات HTTP |
