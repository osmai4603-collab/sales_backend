# 12. Cross-Cutting and Non-Functional Requirements

## 12.1 Applicability Screening

| Screening ID | Area | Applies? | Scope | Source/standard/decision | Status | Evidence/owner |
| --- | --- | --- | --- | --- | --- | --- |
| `XCON-001` | Security & Identity (JWT, RBAC, SoD) | **Yes** | جميع الشاشات والعمليات | `middleware/security.go`, `security.go`, `0001_security_and_audit.sql` | **Confirmed** | `EVD-003`, `EVD-004` |
| `XCON-002` | Session & Identity Lifecycle | **Yes** | `SCR-001` وكل العمليات | JWT `exp`/`iat` + DB RBAC cache TTL 30s (`cmd/api/main.go:51`) | **Conditional** (`DEC-001`) | `EVD-003`, `EVD-019` |
| `XCON-003` | Privacy & Error Redaction | **Yes** | كل استجابات الأخطاء والتقارير | `errors.go` (لا يكشف Postgres/SQL) | **Confirmed** | `EVD-001` |
| `XCON-004` | Accessibility (WCAG) | **Unknown** | كل الشاشات | لا يوجد معيار معتمد في المستودع (`DEC-003`) | **Unvalidated** | Unassigned (Product/UX) |
| `XCON-005` | Localization, Currency & Timezone | **Yes** | العملات (`CurrencyPlaces`)، التواريخ (`YYYY-MM-DD`)، واللغة | `pricing.go:54`, `routes.go:488`; اللغة والتقويم/المنطقة الزمنية غير محسومة (`DEC-004`) | **Conditional** | `EVD-007` |
| `XCON-006` | Performance & Volume | **Unknown** | `GET /products` (بدون pagination) و`commercial-aging` (max 200) | لا توجد أهداف زمن استجابة UI معتمدة (`DEC-005`) | **Unvalidated** | `EVD-002`, `EVD-015` |
| `XCON-007` | Client Data Lifecycle & Freshness | **Yes** | التقارير (`sales_report_projections`) والأوامر (`version`) | إسقاطات غير متزامنة + optimistic locking على الأوامر | **Confirmed** | `EVD-009`, `EVD-015` |
| `XCON-008` | Offline Behavior & Synchronization | **No** (Assumed) | العمليات المالية والتجارية | نظام متصل عبر JWT وقاعدة بيانات مركزية؛ لا توجد آلية مزامنة Offline (`DEC-006`) | **Unvalidated** | Unassigned (Product) |
| `XCON-009` | Real-time & Live Updates | **No** | عدم وجود WebSocket/SSE/Subscriptions | لا توجد قنوات بث فوري في `cmd/api`؛ التحديث عبر إعادة الاستعلام | **Confirmed** | `EVD-002` |
| `XCON-010` | Auditability & Correlation | **Yes** | `X-Correlation-ID` + `audit_logs` | `observability.go`, `0001_security_and_audit.sql` | **Confirmed** | `EVD-001`, `EVD-004` |

## 12.2 Cross-Cutting Requirements (`NFR-001`..`NFR-005`)

| Requirement ID | Area | Requirement | Applies to | Source/decision | Measure/acceptance | Priority/release | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `NFR-001` | Security & Scope | يجب أن ترسل الواجهة رمز `Authorization: Bearer <JWT>` صالحاً وأن تعامل أي رفض `401`/`403` كحاجز أمني إلزامي دون الاعتماد على إخفاء الأزرار كبديل للحماية. | All `SCR` | `EVD-003` | اختبار `401` و`403` و`invalid_scope` (`AC-001`, `AC-002`) | Must / `REL-001` | Confirmed |
| `NFR-002` | Correlation & Diagnostics | يجب أن تعرض الواجهة `correlation_id` للمستخدم عند حدوث أخطاء الخادم (`500`/`503`/`504`) أو الرفض الأمني لتسهيل التتبع مع الدعم الفني. | All `SCR` | `EVD-001` | التحقق من ظهور `correlation_id` في رسالة الخطأ (`AC-002`) | Must / `REL-001` | Confirmed |
| `NFR-003` | Money & Precision | يجب أن ترسل الواجهة وتعرض المبالغ المالية كنصوص عشرية دقيقة (`Decimal string`) دون استخدام أرقام JSON العائمة، مع احترام دقة العملة (`CurrencyPlaces`: 3، 0، أو 2). | `SCR-004`..`SCR-010` | `EVD-001`, `EVD-007` | اختبار دقة 3 خانات لـ BHD/KWD و0 لـ JPY (`AC-008`) | Must / `REL-001` | Confirmed |
| `NFR-004` | Concurrency & Safe Retry | عند فشل طلب إنشاء/تعديل مالي بـ Timeout أو `503`/`504` في ظل غياب `Idempotency-Key` في HTTP (`GAP-005`)، يجب على الواجهة منع إعادة الإرسال التلقائي وتنبيه المستخدم للتحقق أولاً. | `SCR-002`, `SCR-006`..`SCR-009`, `SCR-011` | `EVD-002`, `GAP-005` | اختبار عدم تكرار الإرسال التلقائي عند Timeout (`AC-013`) | Must / `REL-002` | Confirmed |
| `NFR-005` | Data Freshness | يجب أن تعرض شاشة التقارير (`SCR-010`) توضيحاً بأن الأرقام ناتجة عن إسقاطات شبه آنية وتوفر آلية تحديث يدوي. | `SCR-010` | `EVD-015` | وجود مؤشر التحديث اليدوي وبيان مصدر الإسقاط (`AC-023`) | Should / `REL-001` | Confirmed |

---

# 14. Gaps, Risks, Assumptions, and Decisions

## 14.1 Gaps and Risks (`GAP-001`..`GAP-015`)

| ID | Type | Affected IDs | Description | Evidence/conflict | Impact | Severity | Blocks delivery? | Owner | Needed decision/action | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `GAP-001` | Backend Capability | `WF-001`, `WF-005`..`WF-009`, `SCR-002`, `SCR-005`..`SCR-009`, `SCR-011` | غياب مسارات `GET` للقوائم والتفاصيل لكل من العملاء، عروض الأسعار، الأوامر، التسليمات، الفواتير، المدفوعات، والمرتجعات (رغم وجود دوال مثل `GetOrderSnapshot` في الخدمات). | `routes.go` (`EVD-002`) | لا يمكن بناء شاشات القوائم أو البحث أو استعراض السجلات بدون حفظ UUID يدوياً | **Critical** | **Yes** (يحظر بناء رحلة O2C كاملة) | Backend | إضافة مسارات `GET` للقوائم والتفاصيل مع Pagination | Open |
| `GAP-002` | Backend Capability | `OPR-007`, `CTR-004`, `SCR-003` | إنشاء منتج يتطلب `BaseUOMID` موجود في جدول `units_of_measure`، ولا يوجد endpoint لجلب وحدات القياس. | `catalog_service.go:45`, `routes.go` | المستخدم لا يستطيع اختيار وحدة قياس عند إنشاء منتج | **High** | **Yes** (لإنشاء منتج) | Backend | إضافة `GET /api/v1/uoms` أو تضمينها في الكتالوج | Open |
| `GAP-003` | Contract | `OPR-009`, `CTR-006`, `SCR-003` | `GET /api/v1/products` يرجع كل المنتجات القابلة للبيع دفعة واحدة بدون Pagination أو Filter. | `routes.go:155`, `catalog_service.go:94` | خطر تدهور الأداء مع نمو الكتالوج | **Medium** | No (Conditional) | Backend | إضافة `page`/`page_size` أو `cursor`/`limit` | Open |
| `GAP-004` | Contract | `OPR-004`..`OPR-012`, `CTR-001`..`CTR-009` | غياب `json` struct tags في `customers`, `catalog`, `pricing`, `quotations` يجعل JSON بـ `PascalCase` بينما بقية الوحدات `snake_case`. | `customer.go`, `catalog.go`, `pricing.go`, `quotation.go` | إرباك Frontend وارتفاع احتمالية أخطاء الربط | **Medium** | No (Conditional) | Backend | توحيد `json` tags إلى `snake_case` أو تثبيتها في OpenAPI | Open |
| `GAP-005` | Contract / Safety | `OPR-004`, `OPR-011`, `OPR-013`, `OPR-017`, `OPR-018`, `OPR-025`, `OPR-026` | `openapi.yaml` يفرض ترويسة `Idempotency-Key` في الطلبات، لكن `routes.go` لا يقرأها أو ينفذها على طبقة HTTP (باستثناء `idempotency_key` داخل جسم `payments`). | `openapi.yaml:32`, `routes.go` | خطر تكرار إنشاء أوامر/فواتير/عملاء عند إعادة المحاولة | **Critical** | **Yes** (للإطلاق الآمن للعمليات المالية) | Backend | تنفيذ middleware/handler لـ `Idempotency-Key` | Open |
| `GAP-006` | Contract Contradiction | `openapi.yaml` vs `middleware/security.go` | `openapi.yaml` يطلب `X-Tenant-ID` و`X-Company-ID` كـ headers، بينما الخادم يقرأهما حصراً من JWT claims. | `openapi.yaml:13-25`, `middleware/security.go:102` | توثيق مضلل لمطوري Frontend | **Medium** | No | Backend | إزالة الترويسات من OpenAPI أو التحقق من تطابقها مع JWT | Open |
| `GAP-007` | Contract Contradiction | `OPR-013`, `CTR-010`, `SCR-006` | `openapi.yaml` يوثق `202` عندما يتطلب الأمر اعتماداً، بينما `routes.go:216` يرجع دائماً `201 Created`. | `openapi.yaml:323`, `routes.go:216` | قد تعتمد الواجهة على `202` فتفشل؛ يجب الاعتماد على `order_status == "Pending"` | **Medium** | No (Conditional) | Backend / Docs | توحيد التوثيق والكود (`201` أو `202`) | Open |
| `GAP-008` | Authorization Contradiction | `OPR-030`, `CTR-027`, `SCR-011` | رفض المرتجع (`POST /api/v1/returns/{id}/reject`) محمي بـ `sales.modify` في `routes.go:468` لكنه موثق كـ `sales.approve` في `openapi.yaml:510`. | `routes.go:468`, `openapi.yaml:510` | خلل في مصفوفة الصلاحيات وإمكانية رفض المرتجعات بصلاحية تعديل | **High** | **Yes** (`OPR-030` Blocked) | Backend / Security | حسم الصلاحية المطلوبة ومطابقة الكود مع OpenAPI | Open |
| `GAP-009` | Contract Defect | `OPR-023`, `CTR-020`, `SCR-009` | `POST /api/v1/payments/{id}/allocate` يحتوي حقولاً مختلطة (`allocation`, `customer_id`, `Currency`, `CommercialStatus`, `OpenBalance`, `Amount` بدون tags) ويتجاهل 5 منها في الخادم. | `routes.go:372-383`, `payments/service.go:153` | عقد غير صالح للاستهلاك المباشر من الواجهة | **High** | **Yes** (`OPR-023` Blocked) | Backend | تنظيف DTO ليقبل فقط `invoice_id` و`amount` (و`allocation_id`) | Open |
| `GAP-010` | Contract Defect | `OPR-015`, `CTR-012`, `SCR-006` | `POST /api/v1/orders/{id}/approve` يطلب `decided_by` في JSON لكنه يتجاهله ويستخدم `auth.UserID`، كما يقبل `requested_by` من العميل. | `routes.go:237-246`, `orders/service.go:445` | تباين بين ما ترسله الواجهة وما ينفذه الخادم | **Medium** | No (Conditional) | Backend | إزالة `decided_by` و`requested_by` من الطلب وقراءة `requested_by` من DB | Open |
| `GAP-011` | Backend Capability | `CAP-005`, `DOM-005` | وحدة `credit` لا تملك أي HTTP endpoints لعرض حد الائتمان أو التعرض الحالي للعميل قبل إنشاء الأمر. | `routes.go`, `credit/credit.go` | المستخدم لا يرى سبب الحظر الائتماني أو الرصيد المتاح قبل الإرسال | **Medium** | No | Product / Backend | إضافة `GET /api/v1/customers/{id}/credit` إذا تطلب العمل | Open |
| `GAP-012` | Backend Capability | `ACT-005`, `CAP-012` | صلاحية `audit.read` موجودة في RBAC لكن لا يوجد أي HTTP endpoint لقراءة `audit_logs` أو `document_state_transitions`. | `0001_security_and_audit.sql`, `routes.go` | دور `Sales Auditor` لا يملك واجهة تدقيق | **Medium** | **Yes** (لشاشة التدقيق) | Product / Backend | إضافة `GET /api/v1/audit-logs` إن كانت مطلوبة للواجهة | Open |
| `GAP-013` | Backend Capability | `ACT-006`, `ACT-007`, `CAP-011` | لا توجد HTTP endpoints لإدارة المستخدمين/الأدوار (`system.admin`) أو تشغيل `reconcile`/`dlq-replay` (`integration.retry`/`reconcile`). | `cmd/admin/main.go`, `routes.go` | تبقى هذه المهام عبر CLI/DB فقط | **Low** | No (CLI exists) | Product / Ops | تحديد هل تدار عبر CLI أم تحتاج شاشات Admin | Open |
| `GAP-014` | Backend Capability | `OPR-011`, `OPR-012`, `WF-004` | دوال `Quotation.Send`, `Cancel`, `Convert` موجودة في النطاق لكن غير مكشوفة في `routes.go`. | `quotations/domain/quotation.go`, `routes.go` | دورة عرض السعر مقطوعة عند التأكيد ولا يمكن تحويله لأمر | **Medium** | **Yes** (لتحويل العرض لأمر) | Backend | كشف مسارات `send`/`cancel`/`convert` عند الحاجة | Open |
| `GAP-015` | Authorization Policy | `ACT-004` (`Cashier`), `WF-008` | دور `Cashier` يملك `sales.read` فقط في `0001_security_and_audit.sql` بينما تسجيل المدفوعات يتطلب `sales.modify`. | `0001_security_and_audit.sql:84`, `routes.go:353` | الكاشير الفعلي قد يُمنع من تسجيل الدفعات في الواجهة | **High** | **Yes** (لاستخدام الكاشير) | Security / Product | مراجعة صلاحيات `Cashier` في RBAC | Open |

## 14.2 Assumptions and Open Decisions

| ID | Category | Description / Question | Affected IDs | Owner | Target / Expiry | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `DEC-001` | Session Lifecycle | كيف تحصل الواجهة على JWT وتجدده (Identity Provider / Login endpoint غير موجود في `sales_backend`)؟ وماذا يحدث للمسودات عند انتهاء الجلسة؟ | `SCR-001`, `XCON-002` | Product / Security | قبل MVP | Open |
| `DEC-002` | Client Data Policy | هل يُسمح بحفظ المسودات غير المرسلة محلياً في المتصفح/الجهاز عند انتهاء الجلسة؟ | `SCR-001`, `SCR-006` | Security / UX | قبل `REL-002` | Open |
| `DEC-003` | Accessibility | ما هو معيار الإتاحة المستهدف (مثلاً WCAG 2.1 AA) والمنصات المدعومة؟ | `XCON-004` | Product / UX | قبل MVP | Open |
| `DEC-004` | Localization | ما هي اللغات المدعومة (العربية RTL / الإنجليزية LTR) والمنطقة الزمنية لعرض التواريخ؟ | `XCON-005` | Product / UX | قبل MVP | Open |
| `DEC-005` | Performance | ما هي أهداف زمن الاستجابة المقبولة للواجهة وحدود حجم البيانات؟ | `XCON-006` | Product / Eng | قبل MVP | Open |
| `DEC-006` | Offline | هل العمل دون اتصال (Offline) غير مطلوب صراحةً؟ | `XCON-008` | Product | قبل `REL-002` | Open (Assumed Unsupported) |
| `DEC-007` | Product Validation | اعتماد احتياجات المستخدمين ومسارات العمل (`VAL-001`..`VAL-010`) من أصحاب الأعمال. | `NEED-001`..`NEED-010`, `WF-001`..`WF-010` | Product Owner | قبل التنفيذ | Open |

---

# 15. Prioritized Requirements and Release Plan

> **حالة خط الأساس (Release Baseline):** **Provisional** (مقترح من المحلل بناءً على الجاهزية الفعلية وتبعيات الأعمال؛ بانتظار اعتماد Product Owner).

| Release ID | Release Name | Scope & Rationale |
| --- | --- | --- |
| `REL-001` | Release 1 — Read-Only Operations, Catalog & Pricing | يضم المتطلبات الجاهزة فعلياً (`Ready`): الحShell الأمني، استعراض الكتالوج، حاسبة التسعير، والتقارير التشغيلية الثلاثة. |
| `REL-002` | Release 2 — Core Sales Execution (Customers, Quotes, Orders, Fulfillment, Invoicing) | مشروط بإغلاق `GAP-001`, `GAP-002`, `GAP-005`, `GAP-007`, `GAP-010`. |
| `REL-003` | Release 3 — Payments, Refunds & Sales Returns | مشروط بإغلاق `GAP-008`, `GAP-009`, `GAP-015` بالإضافة إلى `GAP-001`. |
| `REL-004` | Unassigned / Future — Credit View, Audit Log UI, Admin Ops UI | يتطلب قراراً وتطوير مسارات جديدة (`GAP-011`..`GAP-014`). |

*(تفصيل الأولويات لكل متطلب ذري `UIR-001`..`UIR-032` موثق في السجل المركزي الموحد في [07-registers-and-validation.md](07-registers-and-validation.md).)*
