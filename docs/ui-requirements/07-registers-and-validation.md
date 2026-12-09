# 16. Canonical Registers, Traceability, Quality Gates & Validation

## 0.1 Master ID Index (Summary by Namespace)

| Namespace | ID Range | Canonical Location | Count |
| --- | --- | --- | --- |
| `COV` | `COV-001`..`COV-010` | [01-discovery-and-capabilities.md](01-discovery-and-capabilities.md) | 10 |
| `CAP` | `CAP-001`..`CAP-012` | [01-discovery-and-capabilities.md](01-discovery-and-capabilities.md) | 12 |
| `OPR` | `OPR-001`..`OPR-038` | [01-discovery-and-capabilities.md](01-discovery-and-capabilities.md) | 38 |
| `DOM` | `DOM-001`..`DOM-011` | [02-domain-and-actors.md](02-domain-and-actors.md) | 11 |
| `STA` | `STA-001`..`STA-018` | [02-domain-and-actors.md](02-domain-and-actors.md) | 18 |
| `ACT` | `ACT-001`..`ACT-007` | [02-domain-and-actors.md](02-domain-and-actors.md) | 7 |
| `NEED` / `VAL` | `NEED-001`..`NEED-010` / `VAL-001`..`VAL-010` | [03-needs-and-workflows.md](03-needs-and-workflows.md) | 10 / 10 |
| `WF` | `WF-001`..`WF-010` | [03-needs-and-workflows.md](03-needs-and-workflows.md) | 10 |
| `SCR` | `SCR-001`..`SCR-011` | [04-ia-and-screens.md](04-ia-and-screens.md) | 11 |
| `CTR` | `CTR-001`..`CTR-030` | [05-contracts-and-boundaries.md](05-contracts-and-boundaries.md) | 30 |
| `FLD` | `FLD-001`..`FLD-049` | [05-contracts-and-boundaries.md](05-contracts-and-boundaries.md) | 49 |
| `BND` | `BND-001`..`BND-010` | [05-contracts-and-boundaries.md](05-contracts-and-boundaries.md) | 10 |
| `ERR` | `ERR-001`..`ERR-008` | [05-contracts-and-boundaries.md](05-contracts-and-boundaries.md) | 8 |
| `XCON` / `NFR` | `XCON-001`..`XCON-010` / `NFR-001`..`NFR-005` | [06-nfr-priorities-and-gaps.md](06-nfr-priorities-and-gaps.md) | 10 / 5 |
| `GAP` / `DEC` | `GAP-001`..`GAP-015` / `DEC-001`..`DEC-007` | [06-nfr-priorities-and-gaps.md](06-nfr-priorities-and-gaps.md) | 15 / 7 |
| `REL` | `REL-001`..`REL-004` | [06-nfr-priorities-and-gaps.md](06-nfr-priorities-and-gaps.md) | 4 |
| `UIR` / `EVD` / `AC` | `UIR-001`..`UIR-032` / `EVD-001`..`EVD-019` / `AC-001`..`AC-027` | هذا الملف (الأقسام 0.2، 0.3، 0.4 أدناه) | 32 / 19 / 27 |

---

## 0.2 Canonical UI Requirements Register (`UIR-001`..`UIR-032`)

| UIR ID | Atomic requirement statement | Actor/scope/condition | Classification | NEED/VAL/WF | SCR/action | OPR/CTR/rule/GAP/DEC | EVD/DEC | AC IDs | MoSCoW | Release | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `UIR-001` | عند غياب أو انتهاء رمز JWT (`401`)، توقف الواجهة الطلبات وتوجه المستخدم لإعادة المصادقة. | All actors / any protected route | Security/Session | Cross-cutting | `SCR-001` | `ERR-001`, `DEC-001` | `EVD-003` | `AC-001` | Must | `REL-001` | **Ready** |
| `UIR-002` | عند رفض الصلاحية (`403`) أو خطأ الخادم (`5xx`)، تعرض الواجهة رسالة واضحة تتضمن `correlation_id` دون كشف تفاصيل تقنية. | All actors / error response | Security/Diagnostics | Cross-cutting | `SCR-001` | `ERR-002`, `ERR-008`, `NFR-002` | `EVD-001` | `AC-002` | Must | `REL-001` | **Ready** |
| `UIR-003` | عندما يملك `ACT-001`/`ACT-002` صلاحية `sales.create`، تتيح الواجهة إنشاء عميل مع التحقق من العملة (3 أحرف) وأيام الاستحقاق (`>=0`) ومنع الإرسال المكرر يدوياً. | `ACT-001`, `ACT-002` / `sales.create` | Functional | `NEED-001`/`VAL-001`/`WF-001` | `SCR-002` / Create | `OPR-004`/`CTR-001`, `GAP-004`, `GAP-005` | `EVD-005` | `AC-003` | Must | `REL-002` | **Conditional** |
| `UIR-004` | عندما يملك المستخدم `sales.read`، تتيح الواجهة عرض ملف عميل محدد بـ UUID مع إظهار أهليته للبيع الآجل (وجود `IsBillingDefault`). | `ACT-001`..`ACT-005` / `sales.read` | Functional | `NEED-001`/`VAL-001`/`WF-001` | `SCR-002` / Lookup | `OPR-005`/`CTR-002` | `EVD-005` | `AC-004` | Must | `REL-001` | **Ready** |
| `UIR-005` | عندما يملك `ACT-002` صلاحية `sales.modify`، تتيح الواجهة تغيير حالة العميل (`Active`/`Suspended`/`Blocked`) مع تأكيد قبل التعليق/الحظر. | `ACT-002` / `sales.modify` | Functional | `NEED-001`/`VAL-001`/`WF-001` | `SCR-002` / Change Status | `OPR-006`/`CTR-003`, `STA-001`, `STA-002` | `EVD-005` | `AC-005` | Should | `REL-002` | **Conditional** |
| `UIR-006` | عندما يملك المستخدم `sales.read`، تعرض الواجهة قائمة المنتجات القابلة للبيع وتفاصيل الصنف المختار. | `ACT-001`..`ACT-005` / `sales.read` | Functional | `NEED-002`/`VAL-002`/`WF-002` | `SCR-003` / List & Detail | `OPR-008`, `OPR-009` / `CTR-005`, `CTR-006` | `EVD-006` | `AC-006` | Must | `REL-001` | **Ready** |
| `UIR-007` | عندما يملك `ACT-002` صلاحية `sales.modify`، تتيح الواجهة إضافة منتج (`GOODS`/`SERVICE`) مع فرض `TaxCode` إذا كان `IsSellable=true`. | `ACT-002` / `sales.modify` | Functional | `NEED-002`/`VAL-002`/`WF-002` | `SCR-003` / Create | `OPR-007`/`CTR-004`, `GAP-002` | `EVD-006` | `AC-007` | Should | `REL-002` | **Conditional** |
| `UIR-008` | عندما يملك المستخدم `sales.read`، تتيح الواجهة احتساب تسعير السطور بدقة العملة وإبراز `RequiresDiscountApproval` عند تجاوز حد الدور. | `ACT-001`..`ACT-003` / `sales.read` | Functional | `NEED-003`/`VAL-003`/`WF-003` | `SCR-004` / Calculate | `OPR-010`/`CTR-007`, `NFR-003` | `EVD-007` | `AC-008`, `AC-009` | Should | `REL-001` | **Ready** |
| `UIR-009` | عندما يملك المستخدم `sales.create`، تتيح الواجهة إنشاء عرض سعر بسطر واحد على الأقل وتاريخ صلاحية `ValidUntil >= IssueDate`. | `ACT-001`, `ACT-002` / `sales.create` | Functional | `NEED-004`/`VAL-004`/`WF-004` | `SCR-005` / Create | `OPR-011`/`CTR-008`, `GAP-001`, `GAP-014` | `EVD-008` | `AC-010` | Could | `REL-002` | **Conditional** |
| `UIR-010` | عندما يملك `ACT-002` صلاحية `sales.modify`، تتيح الواجهة تأكيد عرض سعر غير منتهي الصلاحية ومعالجة `409` عند انتهائه. | `ACT-002` / `sales.modify` | Functional | `NEED-004`/`VAL-004`/`WF-004` | `SCR-005` / Confirm | `OPR-012`/`CTR-009`, `STA-003` | `EVD-008` | `AC-011` | Could | `REL-002` | **Conditional** |
| `UIR-011` | عندما يملك المستخدم `sales.create`، تتيح الواجهة إنشاء أمر بيع، ومعالجة حالة `Pending` (بسبب خصم/ائتمان) أو رفض `credit_blocked` (`409`). | `ACT-001`, `ACT-002` / `sales.create` | Functional | `NEED-005`/`VAL-005`/`WF-005` | `SCR-006` / Create | `OPR-013`/`CTR-010`, `GAP-005`, `GAP-007` | `EVD-009`, `EVD-010` | `AC-012`, `AC-013` | Must | `REL-002` | **Conditional** |
| `UIR-012` | عندما يكون الأمر `Pending` والمستخدم يملك `sales.approve` وليس منشئ الطلب (SoD)، تتيح الواجهة اعتماد `DISCOUNT` أو `CREDIT`. | `ACT-002` / `sales.approve` + SoD | Functional | `NEED-005`/`VAL-005`/`WF-005` | `SCR-006` / Approve | `OPR-015`/`CTR-012`, `STA-006`, `GAP-010` | `EVD-009` | `AC-014` | Must | `REL-002` | **Conditional** |
| `UIR-013` | عندما يكون الأمر `Draft` أو `Pending` (وكل اعتماداتها `Approved`)، تتيح الواجهة تأكيد الأمر وقفل لقطته. | `ACT-002` / `sales.modify` | Functional | `NEED-005`/`VAL-005`/`WF-005` | `SCR-006` / Confirm | `OPR-014`/`CTR-011`, `STA-007` | `EVD-009` | `AC-015` | Must | `REL-002` | **Conditional** |
| `UIR-014` | عندما لم يبدأ تنفيذ الأمر (تسليم/فوترة/دفع)، تتيح الواجهة إلغاء الأمر بعد تأكيد صريح من المستخدم. | `ACT-002` / `sales.modify` | Functional | `NEED-005`/`VAL-005`/`WF-005` | `SCR-006` / Cancel | `OPR-016`/`CTR-013`, `STA-008` | `EVD-009` | `AC-016` | Must | `REL-002` | **Conditional** |
| `UIR-015` | يجب أن تعرض شاشة الأوامر تحذيراً أو تعطل الإجراءات غير الصالحة وفق حالة الأمر الحالية وحالة التنفيذ، وتتعامل مع تعارض `version`. | `ACT-001`, `ACT-002` | State/Safety | `NEED-005`/`VAL-005`/`WF-005` | `SCR-006` | `ERR-006`, `GAP-001` | `EVD-009` | `AC-015` | Must | `REL-002` | **Conditional** |
| `UIR-016` | عندما يكون الأمر `Confirmed`، تتيح الواجهة تسجيل تسليم جزئي/كلي مع تأكيد عدم إمكانية التعديل ومنع تجاوز الكمية المتبقية. | `ACT-002` / `sales.modify` | Functional | `NEED-006`/`VAL-006`/`WF-006` | `SCR-007` / Record | `OPR-017`/`CTR-014`, `STA-009` | `EVD-011` | `AC-017` | Must | `REL-002` | **Conditional** |
| `UIR-017` | عندما يملك المستخدم `sales.create`، تتيح الواجهة إنشاء مسودة فاتورة وفق سياسة `ORDERED`/`DELIVERED`. | `ACT-001`, `ACT-002` / `sales.create` | Functional | `NEED-007`/`VAL-007`/`WF-007` | `SCR-008` / Create | `OPR-018`/`CTR-015`, `STA-010`, `GAP-005` | `EVD-012` | `AC-018` | Must | `REL-002` | **Conditional** |
| `UIR-018` | عندما تكون الفاتورة `DRAFT` والمستخدم يملك `sales.approve` وليس منشئها (SoD)، تتيح الواجهة اعتمادها وترحيلها مع بيان أن الترحيل المحاسبي غير متزامن. | `ACT-002` / `sales.approve` + SoD | Functional | `NEED-007`/`VAL-007`/`WF-007` | `SCR-008` / Approve | `OPR-019`/`CTR-016`, `STA-011`, `STA-012` | `EVD-012`, `EVD-016` | `AC-019` | Must | `REL-002` | **Conditional** |
| `UIR-019` | عندما يملك `ACT-002` صلاحية `sales.modify`، تتيح الواجهة إصدار إشعار دائن على فاتورة مرحلة دون تجاوز إجمالي الفاتورة. | `ACT-002` / `sales.modify` | Functional | `NEED-007`/`VAL-007`/`WF-007` | `SCR-008` / Credit Note | `OPR-020`/`CTR-017` | `EVD-012` | `AC-020` | Should | `REL-002` | **Conditional** |
| `UIR-020` | عندما يملك `ACT-002` صلاحية `sales.modify`، تتيح الواجهة إصدار إشعار مدين على فاتورة موجودة. | `ACT-002` / `sales.modify` | Functional | `NEED-007`/`VAL-007`/`WF-007` | `SCR-008` / Debit Note | `OPR-021`/`CTR-018` | `EVD-012` | `AC-020` | Should | `REL-002` | **Conditional** |
| `UIR-021` | عندما يملك المستخدم `sales.modify`، تتيح الواجهة تسجيل دفعة موجبة مع توليد `idempotency_key` فريد لكل محاولة جديدة. | `ACT-002` / `sales.modify` | Functional | `NEED-008`/`VAL-008`/`WF-008` | `SCR-009` / Record Payment | `OPR-022`/`CTR-019`, `STA-013`, `GAP-015` | `EVD-013` | `AC-021` | Must | `REL-003` | **Conditional** |
| `UIR-022` | تخصيص دفعة على فاتورة مرحلة (`POST /api/v1/payments/{id}/allocate`). | `ACT-002` / `sales.modify` | Functional | `NEED-008`/`VAL-008`/`WF-008` | `SCR-009` / Allocate | `OPR-023`/`CTR-020`, `GAP-009` | `EVD-013` | `AC-022` | Must | `REL-003` | **Blocked** |
| `UIR-023` | عندما يملك المستخدم `sales.modify`، تتيح الواجهة تسجيل دفعة مقدمة (`ADVANCE`) مع `idempotency_key`. | `ACT-002` / `sales.modify` | Functional | `NEED-008`/`VAL-008`/`WF-008` | `SCR-009` / Advance | `OPR-024`/`CTR-021`, `GAP-015` | `EVD-013` | `AC-021` | Should | `REL-003` | **Conditional** |
| `UIR-024` | عندما يملك المستخدم `sales.modify`، تتيح الواجهة تسجيل استرداد ضمن الرصيد القابل للاسترداد. | `ACT-002` / `sales.modify` | Functional | `NEED-008`/`VAL-008`/`WF-008` | `SCR-009` / Refund | `OPR-025`/`CTR-022` | `EVD-013` | `AC-022` | Should | `REL-003` | **Conditional** |
| `UIR-025` | عندما يملك المستخدم `sales.read`، تعرض الواجهة ملخص المبيعات لفترة `from`..`to` بصيغة `YYYY-MM-DD` مع التحقق من `from <= to`. | `ACT-001`..`ACT-005` / `sales.read` | Functional | `NEED-010`/`VAL-010`/`WF-010` | `SCR-010` / Sales Summary | `OPR-031`/`CTR-028`, `NFR-005` | `EVD-015` | `AC-023` | Must | `REL-001` | **Ready** |
| `UIR-026` | عندما يملك المستخدم `sales.read`، تعرض الواجهة متأخرات التسليم والفوترة مع توضيح طبيعة الإسقاط غير المتزامن. | `ACT-001`..`ACT-005` / `sales.read` | Functional | `NEED-010`/`VAL-010`/`WF-010` | `SCR-010` / Backlog | `OPR-032`/`CTR-029`, `NFR-005` | `EVD-015` | `AC-024` | Must | `REL-001` | **Ready** |
| `UIR-027` | عندما يملك المستخدم `sales.read`، تعرض الواجهة تقرير أعمار الديون التجارية مرقماً (`page`, `page_size <= 200`). | `ACT-001`..`ACT-005` / `sales.read` | Functional | `NEED-010`/`VAL-010`/`WF-010` | `SCR-010` / Aging | `OPR-033`/`CTR-030`, `NFR-003` | `EVD-015` | `AC-025` | Must | `REL-001` | **Ready** |
| `UIR-028` | عندما يملك المستخدم `sales.create`، تتيح الواجهة تقديم طلب إرجاع مرتبط بفاتورة أو تسليم مع سبب وكمية ضمن المتاح. | `ACT-001`, `ACT-002` / `sales.create` | Functional | `NEED-009`/`VAL-009`/`WF-009` | `SCR-011` / Request | `OPR-026`/`CTR-023`, `STA-014` | `EVD-014` | `AC-026` | Should | `REL-003` | **Conditional** |
| `UIR-029` | عندما يملك `ACT-002` صلاحية `sales.approve`، تتيح الواجهة اعتماد طلب إرجاع في حالة `Requested`. | `ACT-002` / `sales.approve` | Functional | `NEED-009`/`VAL-009`/`WF-009` | `SCR-011` / Approve | `OPR-027`/`CTR-024`, `STA-015` | `EVD-014` | `AC-026` | Should | `REL-003` | **Conditional** |
| `UIR-030` | عندما يملك `ACT-002` صلاحية `sales.modify`، تتيح الواجهة تسجيل فحص طلب إرجاع في حالة `Approved`. | `ACT-002` / `sales.modify` | Functional | `NEED-009`/`VAL-009`/`WF-009` | `SCR-011` / Inspect | `OPR-028`/`CTR-025`, `STA-016` | `EVD-014` | `AC-026` | Should | `REL-003` | **Conditional** |
| `UIR-031` | عندما يملك `ACT-002` صلاحية `sales.modify`، تتيح الواجهة إكمال طلب إرجاع `Inspected` مع إعلام المستخدم بصدور إشعار دائن تلقائياً. | `ACT-002` / `sales.modify` | Functional | `NEED-009`/`VAL-009`/`WF-009` | `SCR-011` / Complete | `OPR-029`/`CTR-026`, `STA-017` | `EVD-014` | `AC-027` | Should | `REL-003` | **Conditional** |
| `UIR-032` | رفض طلب إرجاع (`POST /api/v1/returns/{id}/reject`). | `ACT-002` / Contradicted RBAC | Functional | `NEED-009`/`VAL-009`/`WF-009` | `SCR-011` / Reject | `OPR-030`/`CTR-027`, `GAP-008` | `EVD-001`, `EVD-002` | `AC-027` | Should | `REL-003` | **Blocked** |

---

## 0.3 Canonical Evidence Register (`EVD-001`..`EVD-019`)

| EVD ID | Source type | Exact location/symbol/section | Source revision | Observed fact | Scope/related IDs | Limitations | Confidence | Validation role |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `EVD-001` | Contract & Error Spec | [`openapi.yaml`](../openapi/v1/openapi.yaml), [`errors-contract.md`](../openapi/v1/errors-contract.md), [`errors.go`](../../internal/transport/httpapi/errors.go) | `8b59712` | توثيق 14 كود خطأ موحد، OpenAPI paths، الترويسات المطلوبة، و`x-rbac` | `OPR-004`..`OPR-033`, `GAP-005`..`GAP-008` | OpenAPI يفتقر لـ schemas الطلب/الاستجابة ويتناقض في بعض المواضع مع الكود | High | Backend/Contract |
| `EVD-002` | HTTP Router | [`routes.go`](../../internal/transport/httpapi/routes.go):43-553 | `8b59712` | تسجيل 31 مسار API/Metrics + ربط الصلاحيات + فك ترميز JSON وحالات HTTP | `OPR-001`..`OPR-033`, `GAP-001`, `GAP-009` | لا يقرأ `Idempotency-Key` أو `X-Tenant-ID` | High | Implementation |
| `EVD-003` | Security & Middleware | [`security.go`](../../internal/transport/httpapi/middleware/security.go), [`security.go`](../../internal/modules/security/security.go), [`sod.go`](../../internal/modules/security/internal/sod/sod.go) | `8b59712` | مصادقة JWT HS256، استخراج `tenant_id`/`company_id`/`user_id`، Union RBAC، وSoD | `ACT-001`..`ACT-007`, `SCR-001` | يفترض وجود مزود هوية خارجي يصدر JWT | High | Implementation |
| `EVD-004` | DB Migration (RBAC/Audit) | [`0001_security_and_audit.sql`](../../migrations/0001_security_and_audit.sql) | `8b59712` | تعريف 13 صلاحية، 7 أدوار قياسية، وجداول `audit_logs` و`document_state_transitions` (append-only) | `ACT-001`..`ACT-007`, `GAP-012`, `GAP-015` | `Cashier` يملك `sales.read` فقط | High | Schema/Policy |
| `EVD-005` | Module (`customers`) | [`customer.go`](../../internal/modules/customers/internal/contracts/customer.go), [`customer_facade.go`](../../internal/modules/customers/internal/adapters/postgres/customer_facade.go) | `8b59712` | حالات العميل، تحقق العملة والأيام، شرط العنوان الافتراضي للبيع الآجل، PascalCase JSON | `CAP-001`, `DOM-001`, `WF-001` | `UpdateCustomer` غير مكشوف في HTTP | High | Implementation |
| `EVD-006` | Module (`catalog`) | [`catalog.go`](../../internal/modules/catalog/internal/contracts/catalog.go), [`catalog_service.go`](../../internal/modules/catalog/internal/adapters/postgres/catalog_service.go) | `8b59712` | `GOODS`/`SERVICE`، شرط `TaxCode` عند `IsSellable=true`، التحقق من `BaseUOMID` في DB | `CAP-002`, `DOM-002`, `WF-002` | لا يوجد endpoint لجلب UOMs | High | Implementation |
| `EVD-007` | Module (`pricing`) | [`pricing.go`](../../internal/modules/pricing/internal/domain/pricing.go) | `8b59712` | حساب الخصومات والضرائب، `CurrencyPlaces` (3/0/2)، وعلم `RequiresDiscountApproval` | `CAP-003`, `DOM-003`, `WF-003` | PascalCase JSON | High | Implementation |
| `EVD-008` | Module (`quotations`) | [`quotation.go`](../../internal/modules/quotations/internal/domain/quotation.go) | `8b59712` | حالات العرض (`Draft`..`Converted`)، انتهاء الصلاحية، وشرط السطر الواحد | `CAP-004`, `DOM-004`, `WF-004`, `GAP-014` | فقط Create وConfirm مكشوفة في HTTP | High | Implementation |
| `EVD-009` | Module (`orders`) | [`order.go`](../../internal/modules/orders/internal/domain/order.go), [`service.go`](../../internal/modules/orders/internal/adapters/postgres/service.go) | `8b59712` | حالات الأمر، تقييم الائتمان، موافقات `DISCOUNT`/`CREDIT`، SoD، قفل اللقطة، وإلغاء ما قبل التنفيذ | `CAP-005`, `DOM-006`, `WF-005`, `GAP-010` | `ApproveOrder` يترك الأمر `Pending` | High | Implementation |
| `EVD-010` | Module (`credit`) | [`credit.go`](../../internal/modules/credit/internal/domain/credit.go) | `8b59712` | منطق `CreditPolicy.Evaluate` (`Approved`/`RequiresManagerApproval`/`Blocked`) | `DOM-005`, `WF-005`, `GAP-011` | لا توجد HTTP APIs لوحدة الائتمان | High | Implementation |
| `EVD-011` | Module (`fulfillment`) | [`delivery.go`](../../internal/modules/fulfillment/internal/domain/delivery.go) | `8b59712` | تسجيل التسليم الجزئي/الكلي لأمر مؤكد فقط، ومنع التجاوز والتعديل | `CAP-006`, `DOM-007`, `WF-006` | لا توجد GET endpoints | High | Implementation |
| `EVD-012` | Module (`invoicing`) | [`invoice.go`](../../internal/modules/invoicing/internal/domain/invoice.go), [`service.go`](../../internal/modules/invoicing/internal/adapters/postgres/service.go) | `8b59712` | سياسة `ORDERED`/`DELIVERED`، SoD عند الترحيل، ثبات الفاتورة، وإشعارات دائن/مدين | `CAP-007`, `DOM-008`, `WF-007` | الترحيل المحاسبي يتم لاحقاً عبر Worker | High | Implementation |
| `EVD-013` | Module (`payments`) | [`payment.go`](../../internal/modules/payments/internal/domain/payment.go), [`service.go`](../../internal/modules/payments/internal/adapters/postgres/service.go) | `8b59712` | `PAYMENT`/`ADVANCE` مع `idempotency_key`، تخصيص على `COMMERCIAL_POSTED`، واسترداد الرصيد | `CAP-008`, `DOM-009`, `WF-008`, `GAP-009` | عقد `allocate` في `routes.go` مختلط الحقول | High | Implementation |
| `EVD-014` | Module (`returns`) | [`return.go`](../../internal/modules/returns/internal/domain/return.go) | `8b59712` | دورة حياة المرتجع (`Requested`→`Approved`→`Inspected`→`Completed`/`Rejected`) وتوليد CreditNote | `CAP-009`, `DOM-010`, `WF-009` | تضارب صلاحية `reject` (`GAP-008`) | High | Implementation |
| `EVD-015` | Module (`sales_reporting`) | [`reports.go`](../../internal/modules/sales_reporting/internal/queries/reports.go) | `8b59712` | استعلامات `SalesSummary`, `FulfillmentBacklog`, `CommercialAging` (pageSize max 200) | `CAP-010`, `DOM-011`, `WF-010` | يقرأ من `sales_report_projections` (Eventual) | High | Implementation |
| `EVD-016` | Worker & Admin | [`main.go` (worker)](../../cmd/worker/main.go), [`main.go` (admin)](../../cmd/admin/main.go), [`worker.go`](../../internal/modules/integration/internal/reconciler/worker.go) | `8b59712` | نشر Outbox، استطلاع المحاسبة، وأوامر CLI لإعادة التشغيل والمصالحة | `CAP-011`, `OPR-034`, `OPR-037`, `GAP-013` | عمليات غير متاحة عبر HTTP | High | Implementation |
| `EVD-017` | Credit Sync Worker | [`credit_sync.go`](../../cmd/worker/credit_sync.go) | `8b59712` | مزامنة دورية كل دقيقة لتعرض العملاء النشطين مع خدمة المحاسبة | `CAP-011`, `OPR-036` | يعتمد على خدمة المحاسبة الخارجية | High | Implementation |
| `EVD-018` | Release Readiness Docs | [`PHASE6_RELEASE_READINESS.md`](../reports/PHASE6_RELEASE_READINESS.md), [`phase6-acceptance-evidence.md`](../evidences/phase6-acceptance-evidence.md) | `8b59712` | بنود بوابة المرحلة 6 ما زالت غير مؤشرة `[ ]` بانتظار أدلة Sandbox | `COV-010` | لم تُشغّل اختبارات Sandbox في هذه الجلسة | High | Verification Doc |
| `EVD-019` | API Wiring | `cmd/api/main.go:51` | `8b59712` | تخزين صلاحيات RBAC مؤقتاً في الذاكرة بـ TTL = 30 ثانية | `XCON-002` | تغير الصلاحيات في DB قد يستغرق حتى 30 ثانية لينعكس | High | Implementation |

---

## 0.4 Canonical Acceptance Criteria Register (`AC-001`..`AC-027`)

| AC ID | Related UIR IDs | Given | When | Then (observable result) | Scenario class | Evidence basis | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `AC-001` | `UIR-001` | مستخدم لديه جلسة منتهية أو بدون JWT | يحاول استدعاء أي مسار محمي ويستقبل `401` | توقف الواجهة الإرسال وتعرض شاشة إعادة المصادقة | Auth / Negative | `EVD-003` | Ready |
| `AC-002` | `UIR-002` | مستخدم يستقبل `403` أو `500`/`503`/`504` | يعرض النظام رسالة الخطأ | تظهر رسالة مفهومة مع `correlation_id` دون عرض رسائل SQL أو stack trace | Error / Security | `EVD-001` | Ready |
| `AC-003` | `UIR-003` | `ACT-001` يفتح نموذج إنشاء عميل | يدخل عملة من حرفين أو `PaymentTermsDays < 0` أو يرسل بيانات صحيحة | ترفض الواجهة/الخادم المدخلات غير الصالحة (`422`)؛ وعند النجاح تعرض ملف العميل المنشأ | Validation / Positive | `EVD-005` | Conditional |
| `AC-004` | `UIR-004` | `ACT-001` يدخل UUID عميل | يستعلم عن العميل | تعرض الواجهة الملف والحالة؛ وتظهر تنبيهاً إذا لم يكن لديه عنوان `IsBillingDefault=true` | Positive / Boundary | `EVD-005` | Ready |
| `AC-005` | `UIR-005` | `ACT-002` يستعرض عميلاً نشطاً | يختار تغيير الحالة إلى `Blocked` | تطلب الواجهة تأكيداً قبل الإرسال ثم تحدث الحالة المعروضة | State / Confirmation | `EVD-005` | Conditional |
| `AC-006` | `UIR-006` | مستخدم يملك `sales.read` | يفتح كتالوج المنتجات ويختار منتجاً | تعرض الواجهة المنتجات القابلة للبيع (`IsSellable=true`) أو حالة Empty عند خلوها | Positive / Empty | `EVD-006` | Ready |
| `AC-007` | `UIR-007` | `ACT-002` ينشئ منتجاً | يحدد `IsSellable=true` مع ترك `TaxCode` فارغاً | تمنع الواجهة/الخادم الحفظ (`422`) وتوضح إلزامية رمز الضريبة | Validation | `EVD-006` | Conditional |
| `AC-008` | `UIR-008` | `ACT-001` يحسب تسعيراً بعملة `BHD` أو `JPY` | يرسل السطور لحاسبة التسعير | تُعرض المبالغ مقربة لـ 3 خانات لـ `BHD` و0 لـ `JPY` كنصوص عشرية دقيقة | Boundary / Money | `EVD-007` | Ready |
| `AC-009` | `UIR-008` | `ACT-001` يدخل نسبة خصم تتجاوز `MaxRoleDiscountPct` | يستلم نتيجة التسعير | تبرز الواجهة مؤشر `RequiresDiscountApproval = true` | Business Rule | `EVD-007` | Ready |
| `AC-010` | `UIR-009` | `ACT-001` ينشئ عرض سعر | يرسل العرض بدون سطور أو بـ `ValidUntil < IssueDate` | يرفض الخادم الطلب (`422`) وتوضح الواجهة سبب الرفض | Validation | `EVD-008` | Conditional |
| `AC-011` | `UIR-010` | `ACT-002` يؤكد عرض سعر منتهي الصلاحية | يستدعي تأكيد العرض | يستقبل `409 conflict` وتعرض الواجهة أن العرض منتهي الصلاحية | Conflict / State | `EVD-008` | Conditional |
| `AC-012` | `UIR-011` | `ACT-001` ينشئ أمر بيع لعميل محظور ائتمانياً | يرسل الأمر | يستقبل `409 credit_blocked` وتعرض الواجهة حظر الائتمان | Business Rule / Conflict | `EVD-009`, `EVD-010` | Conditional |
| `AC-013` | `UIR-011` | `ACT-001` ينشئ أمر بيع يتطلب اعتماداً أو ينقطع الاتصال (`504`) | يستلم `order_status="Pending"` أو Timeout | تعرض الواجهة حالة `Pending`؛ وعند Timeout تمنع إعادة الإرسال التلقائي | State / Retry Safety | `EVD-009`, `GAP-005` | Conditional |
| `AC-014` | `UIR-012` | أمر بحالة `Pending` ومنشئ الطلب هو نفس المستخدم الحالي | يحاول المستخدم اعتماد الطلب | تعطل الواجهة زر الاعتماد وتمنع الخادم بـ `403 segregation_of_duties` | Permission / SoD | `EVD-009` | Conditional |
| `AC-015` | `UIR-013`, `UIR-015` | أمر بحالة `Pending` لم تُعتمد موافقاته بعد | يحاول `ACT-002` تأكيد الأمر | يرفض الخادم بـ `409 conflict` وتوضح الواجهة بقاء اعتمادات معلقة | State / Conflict | `EVD-009` | Conditional |
| `AC-016` | `UIR-014` | أمر لم يبدأ تسليمه أو فوترته أو دفعه | يؤكد `ACT-002` إلغاء الأمر | تطلب الواجهة تأكيداً نهائياً ثم تتحول الحالة إلى `Cancelled` | Destructive / State | `EVD-009` | Conditional |
| `AC-017` | `UIR-016` | أمر مؤكد بكمية متبقية `5` | يدخل `ACT-002` كمية تسليم `6` | يرفض الخادم (`422`/`409`) وتوضح الواجهة عدم جواز التسليم الزائد | Validation / Boundary | `EVD-011` | Conditional |
| `AC-018` | `UIR-017` | أمر بسياسة `DELIVERED` لم يُسلم بالكامل | يطلب `ACT-001` فوترة كمية أكبر من المسلمة | يرفض الخادم (`422`) وتوضح الواجهة قيد سياسة التسليم | Business Rule | `EVD-012` | Conditional |
| `AC-019` | `UIR-018` | فاتورة `DRAFT` أنشأها مستخدم آخر | يعتمدها `ACT-002` | تتحول إلى `COMMERCIAL_POSTED` مع إظهار أن `accounting_status` قيد الترحيل غير المتزامن | Positive / Async | `EVD-012`, `EVD-016` | Conditional |
| `AC-020` | `UIR-019`, `UIR-020` | فاتورة مرحلة بقيمة `100` | يصدر `ACT-002` إشعار دائن بقيمة `120` | يرفض الخادم (`422`) وتوضح الواجهة تجاوز قيمة الفاتورة الأصلية | Validation | `EVD-012` | Conditional |
| `AC-021` | `UIR-021`, `UIR-023` | `ACT-002` يسجل دفعة أو دفعة مقدمة | يرسل الطلب مع `idempotency_key` | ينجح التسجيل؛ وإعادة إرسال نفس المفتاح لا تنشئ دفعة مكررة | Positive / Idempotency | `EVD-013` | Conditional |
| `AC-022` | `UIR-022`, `UIR-024` | ميزة تخصيص الدفعات (`OPR-023`) محظورة بعقد غير متسق | يفتح المستخدم شاشة المدفوعات | تبقى ميزة التخصيص معطلة بوضوح حتى حل `GAP-009`؛ والاسترداد يتحقق من الرصيد المتاح | Blocked / Boundary | `EVD-013`, `GAP-009` | Blocked (`OPR-023`) |
| `AC-023` | `UIR-025` | مستخدم يملك `sales.read` | يطلب ملخص المبيعات بتاريخ `from > to` أو صيغة خاطئة | تعرض الواجهة/الخادم خطأ `400 bad_request`؛ وعند صحة التواريخ تعرض الملخص | Validation / Positive | `EVD-015` | Ready |
| `AC-024` | `UIR-026` | مستخدم يملك `sales.read` | يفتح متأخرات التسليم والفوترة | تعرض الواجهة الأرقام مع بيان أنها من إسقاطات شبه آنية وزر تحديث | Positive / Freshness | `EVD-015` | Ready |
| `AC-025` | `UIR-027` | مستخدم يملك `sales.read` | يتصفح أعمار الديون بـ `page=1&page_size=50` | تعرض الواجهة السجلات المرقمة وتدعم الانتقال بين الصفحات | Positive / Pagination | `EVD-015` | Ready |
| `AC-026` | `UIR-028`..`UIR-030` | فاتورة/تسليم مؤهل للإرجاع | يمر الإرجاع بـ Request → Approve → Inspect | تنتقل الحالات بالترتيب وتُرفض أي قفزة غير قانونية بـ `409` | State Machine | `EVD-014` | Conditional |
| `AC-027` | `UIR-031`, `UIR-032` | إرجاع بحالة `Inspected` | يكمل `ACT-002` الإرجاع؛ أو يحاول الرفض | عند الإكمال تتحول الحالة إلى `Completed`؛ وزر الرفض يظل معطلاً حتى حسم `GAP-008` | Positive / Blocked | `EVD-014`, `GAP-008` | Conditional / Blocked |

---

## 13. Bidirectional Traceability Matrix & Reconciliation

| Need/Validation | Capability | Workflow | Screen | UI Requirement | OPR / CTR | Evidence | Acceptance | Priority / Release |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Cross-cutting | `CAP-012` | Cross-cutting | `SCR-001` | `UIR-001`, `UIR-002` | `ERR-001`, `ERR-002`, `NFR-001`, `NFR-002` | `EVD-001`, `EVD-003` | `AC-001`, `AC-002` | Must / `REL-001` |
| `NEED-001` (`VAL-001`) | `CAP-001` | `WF-001` | `SCR-002` | `UIR-003`..`UIR-005` | `OPR-004`..`006` / `CTR-001`..`003` | `EVD-005` | `AC-003`..`AC-005` | Must/Should / `REL-001`, `REL-002` |
| `NEED-002` (`VAL-002`) | `CAP-002` | `WF-002` | `SCR-003` | `UIR-006`, `UIR-007` | `OPR-007`..`009` / `CTR-004`..`006` | `EVD-006` | `AC-006`, `AC-007` | Must/Should / `REL-001`, `REL-002` |
| `NEED-003` (`VAL-003`) | `CAP-003` | `WF-003` | `SCR-004` | `UIR-008` | `OPR-010` / `CTR-007` | `EVD-007` | `AC-008`, `AC-009` | Should / `REL-001` |
| `NEED-004` (`VAL-004`) | `CAP-004` | `WF-004` | `SCR-005` | `UIR-009`, `UIR-010` | `OPR-011`, `012` / `CTR-008`, `009` | `EVD-008` | `AC-010`, `AC-011` | Could / `REL-002` |
| `NEED-005` (`VAL-005`) | `CAP-005` | `WF-005` | `SCR-006` | `UIR-011`..`UIR-015` | `OPR-013`..`016` / `CTR-010`..`013` | `EVD-009`, `EVD-010` | `AC-012`..`AC-016` | Must / `REL-002` |
| `NEED-006` (`VAL-006`) | `CAP-006` | `WF-006` | `SCR-007` | `UIR-016` | `OPR-017` / `CTR-014` | `EVD-011` | `AC-017` | Must / `REL-002` |
| `NEED-007` (`VAL-007`) | `CAP-007` | `WF-007` | `SCR-008` | `UIR-017`..`UIR-020` | `OPR-018`..`021` / `CTR-015`..`018` | `EVD-012`, `EVD-016` | `AC-018`..`AC-020` | Must/Should / `REL-002` |
| `NEED-008` (`VAL-008`) | `CAP-008` | `WF-008` | `SCR-009` | `UIR-021`..`UIR-024` | `OPR-022`..`025` / `CTR-019`..`022` | `EVD-013` | `AC-021`, `AC-022` | Must/Should / `REL-003` |
| `NEED-009` (`VAL-009`) | `CAP-009` | `WF-009` | `SCR-011` | `UIR-028`..`UIR-032` | `OPR-026`..`030` / `CTR-023`..`027` | `EVD-014` | `AC-026`, `AC-027` | Should / `REL-003` |
| `NEED-010` (`VAL-010`) | `CAP-010` | `WF-010` | `SCR-010` | `UIR-025`..`UIR-027` | `OPR-031`..`033` / `CTR-028`..`030` | `EVD-015` | `AC-023`..`AC-025` | Must / `REL-001` |

### Bidirectional Reconciliation Summary

- **Unmapped UI-relevant operations:** None (جميع `OPR-004`..`OPR-033` مربوطة؛ و`OPR-001`..`OPR-003`, `OPR-034`..`OPR-038` مصنفة صراحة كـ System-to-system / Internal / Not user-facing).
- **Requirements without needs/workflows or policy:** None.
- **Screens without workflows/rationale:** None (`SCR-001` مربوط بـ Cross-cutting Security/Session).
- **Acceptance criteria without requirements:** None (`AC-001`..`AC-027` مربوطة كلها).
- **Dangling / duplicate / orphan IDs:** None.
- **Reconciliation result:** **Pass (with Unvalidated product needs & documented backend gaps)**.

---

## 16. Acceptance and Handoff Readiness

### Quality Gate Results (`references/05-quality-gates.md`)

| Gate | Status | Evidence | Open items |
| --- | --- | --- | --- |
| Gate 1 — Scope & user clarity | **Conditional** | `README.md`, `03-needs-and-workflows.md` | احتياجات المستخدمين `VAL-001`..`VAL-010` بانتظار اعتماد Product (`DEC-007`) |
| Gate 2 — Backend discovery coverage | **Pass** | `01-discovery-and-capabilities.md` (`COV-001`..`COV-010`) | `COV-010` Partial (Sandbox لم يُشغّل) |
| Gate 3 — Capability & domain accuracy | **Pass** | `02-domain-and-actors.md` | موثق بالأدلة |
| Gate 4 — Authorization & data protection | **Conditional** | `02-domain-and-actors.md` | حسم `GAP-008` و`GAP-015` و`DEC-001` |
| Gate 5 — Frontend contract readiness | **Conditional** | `05-contracts-and-boundaries.md` | `CTR-020` و`CTR-027` Blocked؛ بقية الكتابة Conditional |
| Gate 6 — Integration boundary suitability | **Conditional** | `05-contracts-and-boundaries.md` (`BND-001`..`BND-010`) | `BND-008` (allocate) و`BND-009` (reject) Not suitable |
| Gate 7 — Workflow & screen completeness | **Pass** | `03-needs-and-workflows.md`, `04-ia-and-screens.md` | مكتمل للعمليات المكشوفة |
| Gate 8 — Error, state & recovery | **Pass** | `05-contracts-and-boundaries.md` (`ERR-001`..`ERR-008`) | موثق بالكامل |
| Gate 9 — Traceability & testability | **Pass** | هذا الملف (0.2–0.4 وSection 13) | مكتمل |
| Gate 10 — Prioritization & release | **Conditional** | `06-nfr-priorities-and-gaps.md` | خط الأساس Provisional بانتظار اعتماد Product |
| Gate 11 — Cross-cutting applicability | **Conditional** | `06-nfr-priorities-and-gaps.md` | `DEC-001`..`DEC-006` |
| Gate 12 — Delivery & decision readiness | **Pass** | `README.md`, `06-nfr-priorities-and-gaps.md` | الفجوات والملاك موثقون |
| Gate 13 — Existing UI & user validation | **Not applicable** | لا توجد واجهة Frontend أو أبحاث مستخدمين في المستودع | — |
| Gate 14 — Change impact & scale | **Not applicable** | أول خط أساس (Baseline = None) | — |
| Gate 15 — Traceability validator integrity | **Pass (Manual)** | القسم 19 أدناه | تم التحقق يدوياً |

### Final Readiness Decision

**Ready with conditions** للنطاق القابل للبناء فوراً (`REL-001`: الكتالوج، حاسبة التسعير، التقارير الثلاثة، وعرض عميل بـ UUID)، و**Not ready** لرحلة `Order-to-Cash` التفاعلية الكاملة حتى إغلاق `GAP-001` (مسارات GET للقوائم والتفاصيل) و`GAP-005` (`Idempotency-Key` في HTTP) و`GAP-008`/`GAP-009`.

---

## 19. Requirements Pack Validation Report

| Field | Result |
| --- | --- |
| Pack version/source baseline | `1.0.0` / Git commit `8b59712` |
| Validation date | `2026-12-09` |
| Method | **Manual protocol** (`references/13-requirements-pack-validator.md` Section 6) |
| Scope | Whole pack (`docs/ui-requirements/*`) |
| Structural/reference checks | **Pass** — جميع المعرفات فريدة في نطاقها (`COV`, `CAP`, `OPR`, `DOM`, `STA`, `ACT`, `NEED`, `VAL`, `WF`, `SCR`, `CTR`, `FLD`, `BND`, `ERR`, `XCON`, `NFR`, `GAP`, `DEC`, `REL`, `UIR`, `EVD`, `AC`) ولا توجد مراجع معلقة |
| Requirement/evidence/acceptance checks | **Pass** — كل `UIR` (`UIR-001`..`UIR-032`) مرتبط بـ `NEED`/`WF` أو سياسة أمنية، وبـ `SCR`، وبـ `OPR`/`CTR`، وبـ `EVD`، وبـ `AC`، وبـ `MoSCoW`/`REL` |
| Contract/workflow/readiness checks | **Pass** — نموذج `OPR → CTR → FLD` مطبق بدقة؛ العقود المحظورة (`CTR-020`, `CTR-027`) معزولة ومفسرة |
| Counts | 10 `COV`, 12 `CAP`, 38 `OPR`, 30 `CTR`, 49 `FLD`, 11 `SCR`, 32 `UIR`, 19 `EVD`, 27 `AC`, 15 `GAP`, 7 `DEC`; Duplicate IDs: 0; Dangling refs: 0; Orphans: 0 |
| Limitations | لم يُشغّل أداة تحقق آلية خارجية؛ لم تُشغّل اختبارات Sandbox الفعلية (`COV-010`) |
| Overall result | **Conditional** (سليم هيكلياً ومرجعياً؛ مشروط بقرارات Product وإصلاحات Backend الموثقة) |
