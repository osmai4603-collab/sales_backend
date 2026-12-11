# 9. Backend/UI Contract Catalogue

## 9.1 Contract Mapping Summary (`CTR-001`..`CTR-030`)

| CTR ID | OPR ID | UI requirement/action | Boundary ID | Contract status | Boundary suitability | Auth scope | Timing/retry/idempotency | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `CTR-001` | `OPR-004` | `UIR-003` (Create Customer) | `BND-001` | **Conditional** | Suitable with conditions | JWT + `sales.create` + Tenant/Company | Immediate / **No HTTP idempotency** (`GAP-005`) | `EVD-002`, `EVD-005` |
| `CTR-002` | `OPR-005` | `UIR-004` (Get Customer) | `BND-001` | **Ready** | Suitable | JWT + `sales.read` + Tenant/Company | Immediate / Safe retry (GET) | `EVD-002`, `EVD-005` |
| `CTR-003` | `OPR-006` | `UIR-005` (Change Customer Status) | `BND-001` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / PascalCase enum | `EVD-002`, `EVD-005` |
| `CTR-004` | `OPR-007` | `UIR-007` (Create Product) | `BND-002` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / **No UOM lookup** (`GAP-002`) | `EVD-002`, `EVD-006` |
| `CTR-005` | `OPR-008` | `UIR-006` (Get Product) | `BND-002` | **Ready** | Suitable | JWT + `sales.read` + Tenant/Company | Immediate / Safe retry (GET) | `EVD-002`, `EVD-006` |
| `CTR-006` | `OPR-009` | `UIR-006` (List Products) | `BND-002` | **Ready** | Suitable with conditions | JWT + `sales.read` + Tenant/Company | Immediate / No pagination (`GAP-003`) | `EVD-002`, `EVD-006` |
| `CTR-007` | `OPR-010` | `UIR-008` (Pricing Quote) | `BND-003` | **Ready** | Suitable | JWT + `sales.read` | Immediate / Stateless calculation | `EVD-002`, `EVD-007` |
| `CTR-008` | `OPR-011` | `UIR-009` (Create Quotation) | `BND-004` | **Conditional** | Suitable with conditions | JWT + `sales.create` + Tenant/Company | Immediate / No GET endpoint (`GAP-001`) | `EVD-002`, `EVD-008` |
| `CTR-009` | `OPR-012` | `UIR-010` (Confirm Quotation) | `BND-004` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / `409` on expired | `EVD-002`, `EVD-008` |
| `CTR-010` | `OPR-013` | `UIR-011` (Create Order) | `BND-005` | **Conditional** | Suitable with conditions | JWT + `sales.create` + Tenant/Company | Immediate / `201` vs `202` (`GAP-007`), `GAP-005` | `EVD-002`, `EVD-009` |
| `CTR-011` | `OPR-014` | `UIR-013` (Confirm Order) | `BND-005` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / Optimistic `version` lock | `EVD-002`, `EVD-009` |
| `CTR-012` | `OPR-015` | `UIR-012` (Approve Order) | `BND-005` | **Conditional** | Suitable with conditions | JWT + `sales.approve` + SoD | Immediate / Dead `decided_by` (`GAP-010`) | `EVD-002`, `EVD-009` |
| `CTR-013` | `OPR-016` | `UIR-014` (Cancel Order) | `BND-005` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / Irreversible | `EVD-002`, `EVD-009` |
| `CTR-014` | `OPR-017` | `UIR-016` (Record Delivery) | `BND-006` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / No GET orders/deliveries (`GAP-001`) | `EVD-002`, `EVD-011` |
| `CTR-015` | `OPR-018` | `UIR-017` (Create Invoice) | `BND-007` | **Conditional** | Suitable with conditions | JWT + `sales.create` + Tenant/Company | Immediate / No HTTP idempotency (`GAP-005`) | `EVD-002`, `EVD-012` |
| `CTR-016` | `OPR-019` | `UIR-018` (Approve Invoice) | `BND-007` | **Conditional** | Suitable with conditions | JWT + `sales.approve` + SoD | Commercial Immediate + **Accounting Async** | `EVD-002`, `EVD-012` |
| `CTR-017` | `OPR-020` | `UIR-019` (Issue Credit Note) | `BND-007` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate + Accounting Async / Unused `original` | `EVD-002`, `EVD-012` |
| `CTR-018` | `OPR-021` | `UIR-020` (Issue Debit Note) | `BND-007` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate + Accounting Async | `EVD-002`, `EVD-012` |
| `CTR-019` | `OPR-022` | `UIR-021` (Record Payment) | `BND-008` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / Body `idempotency_key` | `EVD-002`, `EVD-013` |
| `CTR-020` | `OPR-023` | `UIR-022` (Allocate Payment) | `BND-008` | **Blocked** | **Not suitable** | JWT + `sales.modify` + Tenant/Company | **Mixed casing & dead fields (`GAP-009`)** | `EVD-002`, `EVD-013` |
| `CTR-021` | `OPR-024` | `UIR-023` (Record Advance) | `BND-008` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / Body `idempotency_key` | `EVD-002`, `EVD-013` |
| `CTR-022` | `OPR-025` | `UIR-024` (Record Refund) | `BND-008` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate / No HTTP idempotency | `EVD-002`, `EVD-013` |
| `CTR-023` | `OPR-026` | `UIR-028` (Request Return) | `BND-009` | **Conditional** | Suitable with conditions | JWT + `sales.create` + Tenant/Company | Immediate / No GET returns (`GAP-001`) | `EVD-002`, `EVD-014` |
| `CTR-024` | `OPR-027` | `UIR-029` (Approve Return) | `BND-009` | **Conditional** | Suitable with conditions | JWT + `sales.approve` + Tenant/Company | Immediate | `EVD-002`, `EVD-014` |
| `CTR-025` | `OPR-028` | `UIR-030` (Inspect Return) | `BND-009` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate | `EVD-002`, `EVD-014` |
| `CTR-026` | `OPR-029` | `UIR-031` (Complete Return) | `BND-009` | **Conditional** | Suitable with conditions | JWT + `sales.modify` + Tenant/Company | Immediate + Event-driven Credit Note | `EVD-002`, `EVD-014` |
| `CTR-027` | `OPR-030` | `UIR-032` (Reject Return) | `BND-009` | **Blocked** | **Not suitable** | **Contradicted:** `sales.modify` vs `sales.approve` | **RBAC Contradiction (`GAP-008`)** | `EVD-001`, `EVD-002` |
| `CTR-028` | `OPR-031` | `UIR-025` (Sales Summary) | `BND-010` | **Ready** | Suitable | JWT + `sales.read` + Tenant/Company | Immediate (Eventual projection) | `EVD-002`, `EVD-015` |
| `CTR-029` | `OPR-032` | `UIR-026` (Fulfillment Backlog) | `BND-010` | **Ready** | Suitable | JWT + `sales.read` + Tenant/Company | Immediate (Eventual projection) | `EVD-002`, `EVD-015` |
| `CTR-030` | `OPR-033` | `UIR-027` (Commercial Aging) | `BND-010` | **Ready** | Suitable | JWT + `sales.read` + Tenant/Company | Immediate (Paginated `page`/`page_size`) | `EVD-002`, `EVD-015` |

---

## 9.2 Operation Contract Detail (Highlights & Critical Contracts)

- **المصادقة والنطاق المشترك (`CTR-001`..`CTR-030`):** تعتمد جميع العقود على `Authorization: Bearer <JWT>` (HS256) يحتوي على `user_id`, `tenant_id`, `company_id`, `roles`, `exp`, `iat`. يتم تجاهل أي `TenantID`/`CompanyID` في جسم الطلب أو في ترويسات `X-Tenant-ID`/`X-Company-ID` لأن الخادم يفرض نطاق JWT (`GAP-006`).
- **الأخطاء الموحدة:** ترجع جميع الأخطاء بصيغة `{ "code": "...", "message": "...", "correlation_id": "..." }` وفق [`errors-contract.md`](../openapi/v1/errors-contract.md) و[`errors.go`](../../internal/transport/httpapi/errors.go).
- **حالة `CTR-020` (`POST /api/v1/payments/{id}/allocate` — Blocked):** يطلب `routes.go` حقولاً مختلطة (`allocation`, `customer_id`, `company_id`, و`Currency`, `CommercialStatus`, `OpenBalance`, `Amount` بدون `json` tags)، بينما يتجاهل المحوّل 5 حقول منها ويقرأ الفاتورة من قاعدة البيانات مباشرة (`GAP-009`).
- **حالة `CTR-027` (`POST /api/v1/returns/{id}/reject` — Blocked):** يفرض `routes.go` صلاحية `sales.modify` بينما يوثق `openapi.yaml` صلاحية `sales.approve` (`GAP-008`).

---

## 9.3 Field Dictionary (`FLD-001`..`FLD-049`)

| FLD ID | OPR/CTR/direction | Technical name | Business meaning | Type/semantics | Requiredness | Null/default | Format/constraints | Allowed values | Validation/mutability/visibility | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `FLD-001` | `OPR-004`/`CTR-001` Req/Res | `CustomerCode` | رمز العميل | String | Required | Non-empty | PascalCase JSON | أي نص غير فارغ | Server-validated; Editable on create | `EVD-005` |
| `FLD-002` | `OPR-004`/`CTR-001` Req/Res | `CustomerRef` | مرجع العميل المحاسبي | String | Required | Non-empty | PascalCase JSON | أي نص غير فارغ | Server-validated; Editable on create | `EVD-005` |
| `FLD-003` | `OPR-004`/`CTR-001` Req/Res | `Name` | اسم العميل | String | Required | Non-empty | PascalCase JSON | أي نص غير فارغ | Server-validated; Editable on create | `EVD-005` |
| `FLD-004` | `OPR-004`/`CTR-001` Req/Res | `DefaultCurrency` | العملة الافتراضية | Currency (ISO 4217) | Required | Non-empty | طول 3 أحرف بالضبط | `^[A-Z]{3}$` | Server-validated; Editable on create | `EVD-005` |
| `FLD-005` | `OPR-004`/`CTR-001` Req/Res | `PaymentTermsDays` | أيام استحقاق الدفع | Integer | Required | `0` | `>= 0` | عدد صحيح غير سالب | Server-validated; Editable on create | `EVD-005` |
| `FLD-006` | `OPR-005,006`/`CTR-002,003` Res/Req | `Status` / `status` | حالة العميل | Enum | System-gen / Req on PATCH | `Active` | `Status` in `GET`, `status` in `PATCH` | `Active`, `Suspended`, `Blocked` | Server-enforced | `EVD-005` |
| `FLD-007` | `OPR-004`/`CTR-001` Req/Res | `Address` / `IsBillingDefault` | عنوان العميل وكونه افتراضياً للفوترة | Object / Bool | Optional (Required for credit sales) | `null` | `AddressType` default `Other` | Bool | Required `true` for deferred orders | `EVD-005` |
| `FLD-008` | `OPR-007`/`CTR-004` Req/Res | `SKU` | رمز الصنف | String | Required | Non-empty | PascalCase JSON | غير فارغ | Server-validated | `EVD-006` |
| `FLD-009` | `OPR-007`/`CTR-004` Req/Res | `ItemRef` | مرجع الصنف المحاسبي | String | Required | Non-empty | PascalCase JSON | غير فارغ | Server-validated | `EVD-006` |
| `FLD-010` | `OPR-007`/`CTR-004` Req/Res | `Name` | اسم المنتج | String | Required | Non-empty | PascalCase JSON | غير فارغ | Server-validated | `EVD-006` |
| `FLD-011` | `OPR-007`/`CTR-004` Req/Res | `ItemType` | نوع الصنف | Enum | Required | None | PascalCase JSON | `GOODS`, `SERVICE` | Server-validated | `EVD-006` |
| `FLD-012` | `OPR-007`/`CTR-004` Req/Res | `BaseUOMID` | معرّف وحدة القياس الأساسية | UUID | Required | Non-nil | UUID موجود في `units_of_measure` | UUID | Server-validated | `EVD-006` |
| `FLD-013` | `OPR-007`/`CTR-004` Req/Res | `TaxCode` | رمز الضريبة | String | Conditional | Empty if not sellable | مطلوب إذا `IsSellable == true` | غير فارغ عند البيع | Server-validated | `EVD-006` |
| `FLD-014` | `OPR-007`/`CTR-004` Req/Res | `IsSellable` | قابل للبيع؟ | Boolean | Required | `false` | Boolean | `true`, `false` | Server-validated | `EVD-006` |
| `FLD-015`..`FLD-022` | `OPR-010`/`CTR-007` Req/Res | `Currency`, `Lines[]`, `DocumentDiscountPct`, `MaxRoleDiscountPct`, `Subtotal`, `TaxTotal`, `Total`, `RequiresDiscountApproval` | مدخلات ومخرجات حاسبة التسعير | Decimal strings & Bool | Required (Req) / Calculated (Res) | `0` | Decimal exact strings | `Quantity > 0`, `Discount` 0..100 | Read-only output; `CurrencyPlaces` rounding | `EVD-007` |
| `FLD-023`..`FLD-035` | `OPR-013..016`/`CTR-010..013` Req/Res | `id`, `customer_id`, `order_number`, `currency`, `invoicing_policy`, `order_status`, `fulfillment_status`, `invoicing_status`, `payment_status`, `version`, `lines[]`, `approvals[]`, `total` | حقول أمر البيع وسطوره واعتماداته | UUID, String, Enum, Int, Decimal | Mixed | `version=1` | `snake_case` JSON | `ORDERED`/`DELIVERED`; `Draft`/`Pending`/`Confirmed`/`Closed`/`Cancelled` | Server calculates totals/prices; `SnapshotLocked` on Confirm | `EVD-009` |
| `FLD-036`..`FLD-042` | `OPR-018..021`/`CTR-015..018` Req/Res | `id`, `order_id`, `invoice_number`, `commercial_status`, `accounting_status`, `total`, `created_by`, `posted_by` | حقول الفاتورة وحالتها التجارية والمحاسبية | UUID, String, Enum, Decimal | Mixed | `DRAFT`/`PENDING` | `snake_case` JSON | `DRAFT`/`COMMERCIAL_POSTED`; `PENDING`/`POSTED`/`PARTIALLY_POSTED`/`RECONCILIATION_REQUIRED` | Immutable after `COMMERCIAL_POSTED` | `EVD-012` |
| `FLD-043`..`FLD-049` | `OPR-031..033`/`CTR-028..030` Qry/Res | `from`, `to`, `page`, `page_size`, `amount`, `pending_deliveries`, `open_amount`, `age_days` | معاملات ومخرجات التقارير التشغيلية | Date (`YYYY-MM-DD`), Int, Decimal string | `from`/`to` Req; `page`/`page_size` Opt | `page=1`, `page_size=50` (max 200) | `snake_case` JSON | Dates `from <= to` | Read-only projections | `EVD-015` |

---

# 10. Integration Boundary Assessment

| Boundary ID | Intended UI use | OPR/CTR IDs | Exposure/stability | Authorization/data scope | Task fit/error/recovery | Suitability | Conditions/risks | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `BND-001` | إدارة العملاء | `OPR-004`..`006` / `CTR-001`..`003` | HTTP REST `/api/v1/customers` | JWT + RBAC + Tenant/Company | لا توجد قائمة عملاء ولا `Idempotency-Key` | **Suitable with conditions** | إضافة `GET /api/v1/customers` وتوحيد JSON casing | `EVD-002`, `EVD-005` |
| `BND-002` | استعراض وإنشاء المنتجات | `OPR-007`..`009` / `CTR-004`..`006` | HTTP REST `/api/v1/products` | JWT + RBAC + Tenant/Company | القراءة مناسبة؛ الإنشاء يفتقر لقائمة UOM | **Suitable with conditions** | إضافة UOM lookup وPagination لـ `GET /products` | `EVD-002`, `EVD-006` |
| `BND-003` | حاسبة التسعير | `OPR-010` / `CTR-007` | HTTP REST `/api/v1/pricing/quotes` | JWT + `sales.read` | مناسب تماماً (Stateless) | **Suitable** | توحيد `json` tags في OpenAPI | `EVD-002`, `EVD-007` |
| `BND-004` | عروض الأسعار | `OPR-011`..`012` / `CTR-008`..`009` | HTTP REST `/api/v1/quotations` | JWT + RBAC + Tenant/Company | ناقص: لا يوجد GET ولا Send/Cancel/Convert | **Suitable with conditions** | يقتصر على الإنشاء والتأكيد الفوري | `EVD-002`, `EVD-008` |
| `BND-005` | أوامر البيع والاعتماد | `OPR-013`..`016` / `CTR-010`..`013` | HTTP REST `/api/v1/orders` | JWT + RBAC + SoD + Tenant/Company | لا يوجد GET؛ تضارب `201`/`202`؛ معامل `decided_by` ميت | **Suitable with conditions** | حسم `GAP-001`, `GAP-007`, `GAP-010` | `EVD-002`, `EVD-009` |
| `BND-006` | تسجيل التسليم | `OPR-017` / `CTR-014` | HTTP REST `/api/v1/orders/{id}/deliveries` | JWT + `sales.modify` + Tenant/Company | لا يوجد GET للأوامر أو التسليمات | **Suitable with conditions** | يتطلب معرفة `order_id` و`order_line_id` | `EVD-002`, `EVD-011` |
| `BND-007` | الفواتير والإشعارات | `OPR-018`..`021` / `CTR-015`..`018` | HTTP REST `/api/v1/invoices`, notes | JWT + RBAC + SoD + Tenant/Company | لا يوجد GET فواتير؛ الترحيل المحاسبي غير متزامن | **Suitable with conditions** | يتطلب آلية استعلام عن `accounting_status` | `EVD-002`, `EVD-012` |
| `BND-008` | المدفوعات والتخصيص والاسترداد | `OPR-022`..`025` / `CTR-019`..`022` | HTTP REST `/api/v1/payments` | JWT + `sales.modify` + Tenant/Company | `allocate` يحتوي حقولاً ميتة وتسمية مختلطة | **Not suitable** (للتخصيص `CTR-020`) / **Suitable with conditions** (للبقية) | إصلاح عقد `POST /api/v1/payments/{id}/allocate` (`GAP-009`) | `EVD-002`, `EVD-013` |
| `BND-009` | المرتجعات | `OPR-026`..`030` / `CTR-023`..`027` | HTTP REST `/api/v1/returns` | JWT + RBAC + Tenant/Company | تضارب صلاحية `reject` (`GAP-008`)؛ لا يوجد GET | **Not suitable** (للرفض `CTR-027`) / **Suitable with conditions** (للبقية) | حسم صلاحية `reject` في `routes.go`/`openapi.yaml` | `EVD-001`, `EVD-002`, `EVD-014` |
| `BND-010` | التقارير التشغيلية | `OPR-031`..`033` / `CTR-028`..`030` | HTTP REST `/api/v1/reports/*` | JWT + `sales.read` + Tenant/Company | مناسب تماماً؛ يعكس إسقاطات غير متزامنة | **Suitable** | توضيح طبيعة البيانات شبه الآنية للمستخدم | `EVD-002`, `EVD-015` |

---

# 11. UI State and Error Catalogue

| ID | State/error | Trigger | User-facing meaning | Required UI response | Recovery path | Retry safe? | Related screens/contracts | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `ERR-001` | `401 unauthorized` | غياب أو انتهاء أو بطلان JWT | انتهت الجلسة أو يلزم تسجيل الدخول | إيقاف الإجراءات وعرض شاشة إعادة المصادقة | تسجيل الدخول مجدداً | No (until re-auth) | `SCR-001`, All `CTR` | `EVD-001`, `EVD-003` |
| `ERR-002` | `403 forbidden` / `invalid_scope` | نقص الصلاحية أو غياب `tenant_id`/`company_id` | لا تملك صلاحية تنفيذ هذا الإجراء أو النطاق غير صالح | عرض رسالة منع واضحة مع `correlation_id` | التواصل مع مدير النظام أو تبديل الحساب | No | All `SCR` | `EVD-001`, `EVD-003` |
| `ERR-003` | `403 segregation_of_duties` | محاولة منشئ الفاتورة أو طالب الخصم اعتماد طلبه | يمنع النظام اعتماد المستند من نفس منشئه (فصل المهام) | عرض سبب المنع بوضوح واقتراح إحالته لمعتمد آخر | إحالة الطلب لمدير مبيعات آخر | No | `SCR-006`, `SCR-008` / `CTR-012`, `CTR-016` | `EVD-001`, `EVD-009`, `EVD-012` |
| `ERR-004` | `409 credit_blocked` | تجاوز المتأخرات لفترة السماح الائتمانية | العميل محظور ائتمانياً ولا يمكن إنشاء/تأكيد الأمر | منع الإرسال وعرض حالة الحظر الائتماني | مراجعة قسم الائتمان/التحصيل | No | `SCR-006` / `CTR-010` | `EVD-001`, `EVD-010` |
| `ERR-005` | `409 customer_not_eligible` | العميل `Suspended` أو `Blocked` أو غير نشط | حالة العميل لا تسمح بهذه العملية | عرض حالة العميل الحالية ومنع المتابعة | تحديث حالة العميل (`SCR-002`) إن كان مصرحاً | No | `SCR-006` / `CTR-010` | `EVD-001`, `EVD-005` |
| `ERR-006` | `409 conflict` | انتقال حالة غير صالح أو تعارض `version` أو انتهاء عرض السعر | تغيرت حالة السجل أو لا يسمح وضعه الحالي بهذا الإجراء | تنبيه المستخدم وتوجيهه لتحديث السجل | إعادة تحميل السجل (عند توفر GET) | Conditional (only after refresh) | `SCR-005`, `SCR-006`, `SCR-008`, `SCR-011` | `EVD-001` |
| `ERR-007` | `422 unprocessable_entity` | مخالفة قاعدة مجال (كمية زائدة، إجمالي غير متوازن، عملة غير صالحة) | البيانات مرفوضة لعدم استيفاء قواعد العمل | إبراز الخطأ وتوجيه المستخدم لتصحيح المدخلات | تعديل الحقول وإعادة الإرسال | Yes (after fix) | All Write `SCR` | `EVD-001` |
| `ERR-008` | `500/503/504` / Timeout | خطأ داخلي أو تعذر قاعدة البيانات أو انتهاء المهلة | حدث خطأ غير متوقع أو تعذر الاتصال؛ قد تكون النتيجة غير مؤكدة | عرض `correlation_id` وتنبيه بعدم إعادة إرسال الأوامر المالية قبل التحقق | التحقق من حالة السجل قبل أي إعادة محاولة | **No** للعمليات المالية بدون `Idempotency-Key` | All `SCR` | `EVD-001` |
