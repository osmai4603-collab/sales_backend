# UI Requirements Pack — `sales_backend` (Order-to-Cash)

## 0. Document Control

| Field | Value |
| --- | --- |
| Project | `sales_backend` — Order-to-Cash Modular Monolith |
| Scope | كامل المشروع ([`cmd/api`](../../cmd/api), [`cmd/worker`](../../cmd/worker), [`cmd/admin`](../../cmd/admin), [`internal/modules`](../../internal/modules), [`internal/transport/httpapi`](../../internal/transport/httpapi), [`migrations`](../../migrations), [`docs/openapi/v1`](../openapi/v1)) |
| Source revision/environment | Git commit `8b59712` (بيئة التحليل المحلية، وضع القراءة فقط) |
| Version/date | `1.0.0` — `2026-12-09` |
| Baseline pack | None (أول حزمة متطلبات UI للمستودع) |
| Target source revision | `8b59712` |
| Canonical location | [docs/ui-requirements](.) |
| Reviewers/approvals | Unassigned (بانتظار مراجعة Product وUX وFrontend وBackend وQA وSecurity) |
| Analysis mode | Read-only default (فحص الكود، العقود، الهجرات، والاختبارات بدون تعديل Backend أو الاتصال ببيئة إنتاجية) |
| Prepared by | Backend-to-UI Requirements Analyst |
| Sources examined | [`README.md`](../../README.md), [`go.mod`](../../go.mod), [`configs/config.go`](../../configs/config.go), [`cmd`](../../cmd), [`internal/transport/httpapi`](../../internal/transport/httpapi), [`internal/platform/server/server.go`](../../internal/platform/server/server.go), [`internal/modules`](../../internal/modules), [`migrations`](../../migrations), [`docs/openapi/v1/openapi.yaml`](../openapi/v1/openapi.yaml), [`docs/openapi/v1/errors-contract.md`](../openapi/v1/errors-contract.md), [`docs/reports/PHASE6_RELEASE_READINESS.md`](../reports/PHASE6_RELEASE_READINESS.md) |
| Analysis coverage | Complete for stated HTTP/module discovery scope; runtime execution/DB sandbox tests not executed in this read-only session |
| Exclusions | لم يتم فحص واجهة Frontend حالية (لا توجد واجهة Frontend في المستودع)؛ لم يتم تشغيل بيئة Docker/PostgreSQL Sandbox |
| Release baseline | Provisional / Unapproved (لا يوجد إقرار منتج أو خارطة إطلاق معتمدة بعد) |
| Review status | Draft for Review |

### هيكل حزمة المتطلبات (Pack Navigation)

1. [README.md](README.md) — التحكم بالوثيقة والملخص التنفيذي.
2. [01-discovery-and-capabilities.md](01-discovery-and-capabilities.md) — خريطة قدرات Backend، مصفوفة تغطية الاكتشاف (`COV`)، وفهرس العمليات (`OPR`).
3. [02-domain-and-actors.md](02-domain-and-actors.md) — مفاهيم الأعمال (`DOM`)، دورة الحياة والانتقالات (`STA`)، والأدوار والصلاحيات (`ACT`).
4. [03-needs-and-workflows.md](03-needs-and-workflows.md) — سجل احتياجات المستخدمين والتحقق (`NEED`, `VAL`) ومسارات العمل (`WF`).
5. [04-ia-and-screens.md](04-ia-and-screens.md) — معمارية المعلومات (IA)، فهرس الشاشات (`SCR`)، ومواصفات الشاشات والتفاعلات.
6. [05-contracts-and-boundaries.md](05-contracts-and-boundaries.md) — فهرس عقود Backend وجاهزيتها (`CTR`)، قاموس الحقول (`FLD`)، حدود التكامل (`BND`)، وحالات الواجهة والأخطاء (`ERR`).
7. [06-nfr-priorities-and-gaps.md](06-nfr-priorities-and-gaps.md) — المتطلبات المشتركة وغير الوظيفية (`XCON`, `NFR`)، الفجوات والمخاطر والقرارات (`GAP`, `DEC`)، والأولويات وتخطيط الإصدارات (`PRI`, `REL`).
8. [07-registers-and-validation.md](07-registers-and-validation.md) — السجلات المركزية الموحدة (`Master ID Index`, `UIR`, `EVD`, `AC`)، التتبع ثنائي الاتجاه، بوابات الجودة، وتقرير المدقق (`Validator Report`).

---

## 1. الملخص التنفيذي (Executive Summary)

- **الغرض التجاري (Business purpose):** تمكين فرق المبيعات والمالية والمستودعات والتدقيق من إدارة دورة `Order-to-Cash` (العملاء، الكتالوج، التسعير، عروض الأسعار، أوامر البيع والاعتماد الائتماني/الخصومات، التسليم، الفوترة وإشعارات الخصم/الائتمان، التحصيل والاسترداد، المرتجعات، والتقارير التشغيلية) فوق خدمة `sales_backend`.
- **النطاق والحدود:** يشمل التحليل كامل وحدات `sales_backend` الـ 14 وواجهات HTTP المكشوفة في `internal/transport/httpapi/routes.go` وعمليات الخلفية في `cmd/worker` و`cmd/admin`. لا توجد واجهة مستخدم حالية (Frontend) في المستودع (`CUI` = Not applicable).
- **المستخدمون المستهدفون (`ACT-001`..`ACT-007`):**
  - **مثبت في الكود وRBAC:** `Sales Representative`، `Sales Manager`، `Sales Accountant`، `Cashier`، `Sales Auditor`، `Integration Operator`، `System Administrator`.
  - **غير مؤكد (Unvalidated):** تفاصيل احتياجات المستخدمين الفعلية، رحلات العمل المعتمدة من أصحاب الأعمال، وأهداف الأداء/الإتاحة/التوطين.
- **حالة التحقق من مسارات العمل:** جميع مسارات العمل (`WF-001`..`WF-009`) مصنفة **Unvalidated** من جهة أصحاب المصلحة لأن المستودع لا يحتوي على أبحاث مستخدمين أو قرارات منتج معتمدة، رغم أن السلوك الخلفي مثبت بالكود (`Verified`).
- **ما يمكن بناؤه الآن (Buildable now — Ready):**
  - استعراض الكتالوج القابل للبيع (`GET /api/v1/products`, `GET /api/v1/products/{id}`).
  - عرض ملف عميل معروف المعرّف (`GET /api/v1/customers/{id}`).
  - حاسبة التسعير الفورية (`POST /api/v1/pricing/quotes`).
  - التقارير التشغيلية الثلاثة (`GET /api/v1/reports/sales-summary`, `GET /api/v1/reports/fulfillment-backlog`, `GET /api/v1/reports/commercial-aging`).
- **المشروط (Conditional):**
  - إنشاء العملاء وتغيير حالتهم (`POST /api/v1/customers`, `PATCH /api/v1/customers/{id}/status`)، إنشاء المنتجات (`POST /api/v1/products`)، إنشاء وتأكيد عروض الأسعار (`POST /api/v1/quotations`, `POST /api/v1/quotations/{id}/confirm`)، إنشاء/تأكيد/اعتماد/إلغاء الأوامر، التسليم، الفوترة وإشعارات الخصم/الائتمان، المدفوعات والاسترداد، والمرتجعات — **جميعها مشروطة أو محظورة جزئياً** بسبب:
    1. غياب نقاط نهاية `GET` للقوائم والتفاصيل (`GAP-001`..`GAP-004`) مما يمنع بناء شاشات القوائم والبحث واختيار السجلات بدون إدخال UUID يدوياً.
    2. تناقض `Idempotency-Key` و`X-Tenant-ID`/`X-Company-ID` بين `openapi.yaml` والتنفيذ الفعلي (`GAP-005`, `GAP-006`).
    3. تضارب حالة HTTP عند إنشاء أمر يتطلب اعتماداً (`201` في الكود مقابل `202` في `openapi.yaml`, `GAP-007`).
    4. تضارب صلاحية رفض المرتجع (`sales.modify` في `routes.go` مقابل `sales.approve` في `openapi.yaml`, `GAP-008`).
    5. حقول JSON غير متسقة (PascalCase مقابل snake_case) ومعاملات ميتة في `POST /api/v1/payments/{id}/allocate` (`GAP-009`, `GAP-010`).
- **المحظور (Blocked):**
  - شاشات إدارة القوائم والبحث (العملاء، عروض الأسعار، الأوامر، التسليمات، الفواتير، المدفوعات، المرتجعات) بدون `GET` endpoints (`GAP-001`).
  - شاشات إدارة الائتمان، تدقيق السجلات (`audit.read`)، إدارة المستخدمين والأدوار (`system.admin`)، وإعادة تشغيل DLQ/Reconciliation عبر الواجهة (`integration.retry`, `integration.reconcile`) لعدم وجود HTTP endpoints لها (`GAP-011`..`GAP-013`).
  - إرسال/إلغاء/تحويل عروض الأسعار (`Quotation.Send/Cancel/Convert`) لعدم وجود مسارات HTTP لها (`GAP-014`).
- **الجاهزية الكلية (Overall readiness):** **Ready with conditions** لنطاق العرض والتقارير وحاسبة التسعير ورحلة O2C المغطاة بـ P1-P3. أُغلقت الفجوات `GAP-001`, `GAP-002`, `GAP-005`, `GAP-008`, `GAP-009`, و`GAP-015` بأدلة تنفيذ واختبارات؛ تبقى `GAP-007`, `GAP-010`..`GAP-014` خارج نطاق الإغلاق الحالي.
