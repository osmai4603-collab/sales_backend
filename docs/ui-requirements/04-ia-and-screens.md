# 6. Information Architecture (IA)

صُممت معمارية المعلومات حول **مهام المستخدم ودورة Order-to-Cash** وليس حول بنية حزم Backend، مع فصل واضح بين المساحات المتاحة الآن والمساحات المشروطة/المحظورة:

```text
Sales Workspace (Tenant + Company scoped via JWT)
├── 1. Operational Dashboard & Reports (WF-010) [Ready]
│   └── SCR-010: Sales Operations & Aging Reports
├── 2. Master Data & Pricing (WF-001, WF-002, WF-003)
│   ├── SCR-002: Customer Lookup & Onboarding (WF-001) [Conditional]
│   ├── SCR-003: Product Catalog & Creation (WF-002) [Ready for Read / Conditional for Create]
│   └── SCR-004: Pricing Simulator (WF-003) [Ready]
├── 3. Sales Execution (WF-004, WF-005, WF-006)
│   ├── SCR-005: Quotation Workspace (WF-004) [Conditional]
│   ├── SCR-006: Sales Order & Approval Workspace (WF-005) [Conditional]
│   └── SCR-007: Delivery Recording (WF-006) [Conditional]
└── 4. Billing, Collections & Returns (WF-007, WF-008, WF-009)
    ├── SCR-008: Invoicing & Adjustment Notes (WF-007) [Conditional]
    ├── SCR-009: Payments, Allocation & Refunds (WF-008) [Blocked on Allocate / Conditional on Record]
    └── SCR-011: Sales Returns Lifecycle (WF-009) [Blocked on Reject / Conditional on Others]
```

> **ملاحظة فصل الشاشات:** تم دمج العرض والتصفية في `SCR-010` لأن التقارير الثلاثة تشترك في نفس الصلاحية (`sales.read`) وسياق المتابعة. بينما فُصلت `SCR-006` (الأوامر) عن `SCR-008` (الفوترة) و`SCR-009` (المدفوعات) لاختلاف دورة الحياة، قواعد SoD، والتوقيت المحاسبي. كما استُبعدت شاشات قوائم العملاء/الأوامر/الفواتير كشاشات منفصلة حالياً لعدم وجود `GET` list endpoints (`GAP-001`).

---

# 7. Screen Catalogue

| Screen ID | Screen name | User task | Primary actor | Entry point | Main data/actions | Key states | Workflow | Priority/release | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `SCR-001` | Session & Scope Guard (Shell) | التحقق من صلاحية JWT وعرض نطاق Tenant/Company والتعامل مع انتهاء الجلسة | All (`ACT-001`..`ACT-007`) | أي مسار محمي | JWT claims (`user_id`, `tenant_id`, `company_id`, `roles`) | Authenticated, 401 Expired, 403 Invalid Scope | Cross-cutting | Must / `REL-001` | `EVD-003` |
| `SCR-002` | Customer Lookup & Onboarding | إنشاء عميل، البحث بـ UUID، وتغيير حالته | `ACT-001`, `ACT-002` | قائمة العملاء / إدخال UUID | `CustomerProfile`, Create, Change Status | Loading, Empty, Found, Not Found, Validation Error | `WF-001` | Must / `REL-002` (Conditional) | `EVD-005` |
| `SCR-003` | Product Catalog & Creation | استعراض الأصناف القابلة للبيع وإضافة صنف | `ACT-001`..`ACT-005`, `ACT-002` | قائمة الكتالوج | `SellableItem[]`, Product Detail, Create Product | Loading, Empty, Populated, Validation Error | `WF-002` | Must / `REL-001` (Read), `REL-002` (Create) | `EVD-006` |
| `SCR-004` | Pricing Simulator | محاكاة تسعير السطور والخصومات والضرائب | `ACT-001`, `ACT-002`, `ACT-003` | حاسبة التسعير | `PricingRequest`, `PricingBreakdown`, `RequiresDiscountApproval` | Idle, Calculating, Result, Validation Error | `WF-003` | Should / `REL-001` | `EVD-007` |
| `SCR-005` | Quotation Workspace | إنشاء عرض سعر وتأكيده | `ACT-001`, `ACT-002` | عروض الأسعار | `Quotation`, Create, Confirm | Draft, Confirmed, Expired Conflict | `WF-004` | Could / `REL-002` | `EVD-008` |
| `SCR-006` | Sales Order & Approval Workspace | إنشاء أمر بيع، اعتماده (SoD)، تأكيده، أو إلغاؤه | `ACT-001`, `ACT-002` | أوامر البيع | `SalesOrder`, Create, Approve, Confirm, Cancel | Draft, Pending, Confirmed, Cancelled, Credit Blocked, SoD Error | `WF-005` | Must / `REL-002` | `EVD-009`, `EVD-010` |
| `SCR-007` | Delivery Recording | تسجيل تسليم جزئي/كلي لأمر مؤكد | `ACT-002` | سياق أمر مؤكد | `Delivery`, Record Delivery | Form, Over-delivery Error, Recorded (Immutable) | `WF-006` | Must / `REL-002` | `EVD-011` |
| `SCR-008` | Invoicing & Adjustment Notes | إنشاء فاتورة، اعتمادها (SoD)، وإصدار إشعار دائن/مدين | `ACT-001`, `ACT-002` | الفواتير | `SalesInvoice`, `CreditNote`, `DebitNote`, Approve | Draft, Posted (Immutable), Accounting Pending, SoD Error | `WF-007` | Must / `REL-002` | `EVD-012` |
| `SCR-009` | Payments, Allocation & Refunds | تسجيل دفعة/مقدمة، تخصيصها على فاتورة، واسترداد الرصيد | `ACT-002` | المدفوعات | `Payment`, `Refund`, Record, Allocate (Blocked) | Recorded, Allocation Blocked (`GAP-009`), Exceeds Balance | `WF-008` | Must / `REL-003` | `EVD-013` |
| `SCR-010` | Sales Operations & Aging Reports | عرض ملخص المبيعات والمتأخرات وأعمار الديون | `ACT-001`..`ACT-005` | التقارير | `SalesSummary`, `FulfillmentBacklog`, `CommercialAging[]` | Loading, Empty, Populated, Date Validation Error | `WF-010` | Must / `REL-001` | `EVD-015` |
| `SCR-011` | Sales Returns Lifecycle | طلب إرجاع وتنفيذ الاعتماد/الفحص/الإكمال/الرفض | `ACT-001`, `ACT-002` | المرتجعات | `SalesReturn`, Request, Approve, Inspect, Complete, Reject (Blocked) | Requested, Approved, Inspected, Completed, Reject Blocked (`GAP-008`) | `WF-009` | Should / `REL-003` | `EVD-014` |

---

# 8. Screen Specifications

> **قاعدة التوحيد:** تعتمد جميع الشاشات على السجل الموحد للمتطلبات (`UIR-###`) ومعايير القبول (`AC-###`) في [07-registers-and-validation.md](07-registers-and-validation.md) وعلى قاموس الحقول (`FLD-###`) في [05-contracts-and-boundaries.md](05-contracts-and-boundaries.md).

### `SCR-001` — Session & Scope Guard (Shell)

- **Purpose:** ضمان وجود جلسة JWT صالحة وعرض سياق `TenantID`/`CompanyID` وإدارة انتهاء الجلسة أو فقدان الصلاحية.
- **Primary actor:** `ACT-001`..`ACT-007`.
- **Related workflows / UIRs:** Cross-cutting (`UIR-001`, `UIR-002`).
- **Navigation and safety:** عند استلام `401 unauthorized` من أي عملية، توقف الواجهة الإرسال وتوجه المستخدم لإعادة المصادقة مع حفظ المسودة محلياً فقط إذا صرحت السياسة (`DEC-002`). عند `403 forbidden` أو `invalid_scope`، تُعرض رسالة واضحة دون كشف تفاصيل داخلية.
- **Acceptance criteria:** `AC-001`, `AC-002`.

### `SCR-002` — Customer Lookup & Onboarding

- **Purpose:** إنشاء عميل جديد، استرجاع ملف عميل بالمعرّف، وتغيير حالته التجارية.
- **Primary actor:** `ACT-001` (عرض/إنشاء)، `ACT-002` (تغيير الحالة).
- **Related workflows / UIRs:** `WF-001` (`UIR-003`, `UIR-004`, `UIR-005`).
- **Information displayed:** `CustomerCode` (`FLD-001`), `CustomerRef` (`FLD-002`), `Name` (`FLD-003`), `DefaultCurrency` (`FLD-004`), `PaymentTermsDays` (`FLD-005`), `Status` (`FLD-006`), `Addresses[]` (`FLD-007`).
- **Available actions:**
  - `Create Customer`: مسموح لـ `sales.create` (`OPR-004` / `CTR-001` Conditional).
  - `Lookup by UUID`: مسموح لـ `sales.read` (`OPR-005` / `CTR-002` Ready).
  - `Change Status`: مسموح لـ `sales.modify` (`OPR-006` / `CTR-003` Conditional)؛ يتطلب تأكيداً قبل التحويل إلى `Suspended` أو `Blocked`.
- **Interaction states:** Loading، Not Found (`404`)، Validation (`422` عند عملة ليست 3 أحرف أو `PaymentTermsDays < 0`)، تحذير عدم وجود عنوان فوترة افتراضي (`IsBillingDefault`).
- **Navigation and safety:** تحذير عند مغادرة النموذج مع تغييرات غير محفوظة؛ منع النقر المزدوج أثناء الإرسال لعدم تفعيل `Idempotency-Key` في HTTP (`GAP-005`).
- **Acceptance criteria:** `AC-003`, `AC-004`, `AC-005`.

### `SCR-003` — Product Catalog & Creation

- **Purpose:** عرض قائمة الأصناف القابلة للبيع وتفاصيل الصنف وإضافة أصناف جديدة.
- **Primary actor:** `ACT-001`..`ACT-005` (قراءة)، `ACT-002` (إنشاء).
- **Related workflows / UIRs:** `WF-002` (`UIR-006`, `UIR-007`).
- **Information displayed:** `ID`, `SKU`, `ItemRef`, `Name`, `ItemType` (`GOODS`/`SERVICE`), `BaseUOMID`, `TaxCode`, `IsSellable` (`FLD-008`..`FLD-014`).
- **Available actions:**
  - `List Sellable Products`: `sales.read` (`OPR-009` / `CTR-006` Ready).
  - `View Product Detail`: `sales.read` (`OPR-008` / `CTR-005` Ready).
  - `Create Product`: `sales.modify` (`OPR-007` / `CTR-004` Conditional على توفر `BaseUOMID`).
- **Interaction states:** Loading، Empty (لا توجد منتجات قابلة للبيع)، Error `422` (`InvalidUnitOfMeasure` / `InvalidTaxCode`).
- **Acceptance criteria:** `AC-006`, `AC-007`.

### `SCR-004` — Pricing Simulator

- **Purpose:** احتساب تسعير فوري للسطور والخصومات والضرائب وعرض تنبيه اعتماد الخصم.
- **Primary actor:** `ACT-001`, `ACT-002`, `ACT-003`.
- **Related workflows / UIRs:** `WF-003` (`UIR-008`).
- **Information displayed:** نتائج `PricingBreakdown`: `Subtotal`, `LineDiscountTotal`, `DocumentDiscountTotal`, `TaxTotal`, `Total`, `RequiresDiscountApproval`, وتفصيل كل سطر (`FLD-015`..`FLD-022`).
- **Available actions:** `Calculate Quote`: `sales.read` (`OPR-010` / `CTR-007` Ready).
- **Interaction states:** Idle، Calculating، Result (مع شارة تنبيه واضحة إذا كان `RequiresDiscountApproval == true`)، Validation `422` (`ErrInvalidPricingAmount`).
- **Acceptance criteria:** `AC-008`, `AC-009`.

### `SCR-005` — Quotation Workspace

- **Purpose:** إنشاء عرض سعر وتأكيده قبل انتهاء الصلاحية.
- **Primary actor:** `ACT-001` (إنشاء)، `ACT-002` (تأكيد).
- **Related workflows / UIRs:** `WF-004` (`UIR-009`, `UIR-010`).
- **Available actions:** `Create Quotation` (`OPR-011` / `CTR-008` Conditional)، `Confirm Quotation` (`OPR-012` / `CTR-009` Conditional). إجراءات `Send`/`Cancel`/`Convert` غير معروضة لغياب المسارات (`GAP-014`).
- **Interaction states:** `409 conflict` عند انتهاء `ValidUntil` (`ErrQuotationExpired`)؛ `422` عند غياب السطور.
- **Acceptance criteria:** `AC-010`, `AC-011`.

### `SCR-006` — Sales Order & Approval Workspace

- **Purpose:** إنشاء أمر بيع، معالجة اعتمادات `DISCOUNT`/`CREDIT` مع فرض SoD، تأكيد الأمر، أو إلغاؤه.
- **Primary actor:** `ACT-001` (إنشاء)، `ACT-002` (اعتماد/تأكيد/إلغاء).
- **Related workflows / UIRs:** `WF-005` (`UIR-011`..`UIR-015`).
- **Information displayed:** `id`, `order_number`, `order_status` (`Draft`/`Pending`/`Confirmed`/`Closed`/`Cancelled`), `fulfillment_status`, `invoicing_status`, `payment_status`, `invoicing_policy` (`ORDERED`/`DELIVERED`), `version`, `subtotal`, `discount_total`, `tax_total`, `total`, `lines[]`, `approvals[]` (`FLD-023`..`FLD-035`).
- **Available actions:**
  - `Create Order` (`sales.create`, `OPR-013` / `CTR-010` Conditional).
  - `Approve Order` (`sales.approve`, `OPR-015` / `CTR-012` Conditional): متاح فقط عندما `order_status == Pending` والمستخدم الحالي `!= requested_by`.
  - `Confirm Order` (`sales.modify`, `OPR-014` / `CTR-011` Conditional): متاح في `Draft` أو `Pending` (بعد اعتماد كل الموافقات).
  - `Cancel Order` (`sales.modify`, `OPR-016` / `CTR-013` Conditional): يتطلب تأكيداً صريحاً لأن الإلغاء نهائي؛ متاح فقط قبل بدء التنفيذ.
- **Interaction states:** `409 credit_blocked`، `403 segregation_of_duties`، `409 conflict` (تعارض تزامن `version` أو انتقال غير صالح).
- **Acceptance criteria:** `AC-012`..`AC-016`.

### `SCR-007` — Delivery Recording

- **Purpose:** تسجيل تسليم فعلي (جزئي أو كلي) لأمر بيع مؤكد.
- **Primary actor:** `ACT-002`.
- **Related workflows / UIRs:** `WF-006` (`UIR-016`).
- **Available actions:** `Record Delivery` (`sales.modify`, `OPR-017` / `CTR-014` Conditional). يتطلب تأكيداً لأن التسليم غير قابل للتعديل بعد الحفظ (`ErrDeliveryImmutable`).
- **Interaction states:** `409 conflict` (الأمر غير مؤكد)، `422` (تجاوز الكمية المتبقية).
- **Acceptance criteria:** `AC-017`.

### `SCR-008` — Invoicing & Adjustment Notes

- **Purpose:** إنشاء مسودة فاتورة، اعتمادها وترحيلها (SoD)، وإصدار إشعارات دائن/مدين.
- **Primary actor:** `ACT-001` (إنشاء فاتورة)، `ACT-002` (اعتماد الفاتورة وإصدار الإشعارات).
- **Related workflows / UIRs:** `WF-007` (`UIR-017`..`UIR-020`).
- **Information displayed:** `id`, `invoice_number`, `commercial_status` (`DRAFT`/`COMMERCIAL_POSTED`), `accounting_status` (`PENDING`/`POSTED`/`PARTIALLY_POSTED`/`RECONCILIATION_REQUIRED`), `total`, `created_by`, `posted_by` (`FLD-036`..`FLD-042`).
- **Available actions:** `Create Invoice` (`OPR-018`), `Approve & Post Invoice` (`OPR-019` — يتطلب `user_id != created_by` وتأكيداً لأنه غير قابل للتعديل)، `Issue Credit Note` (`OPR-020`), `Issue Debit Note` (`OPR-021`).
- **Navigation and safety:** توضيح أن `accounting_status` قد يظل `PENDING` بعد الاعتماد التجاري لأنه يُحدَّث غير متزامن عبر `cmd/worker`.
- **Acceptance criteria:** `AC-018`..`AC-020`.

### `SCR-009` — Payments, Allocation & Refunds

- **Purpose:** تسجيل الدفعات والدفعات المقدمة، تخصيصها على الفواتير، وتسجيل الاسترداد.
- **Primary actor:** `ACT-002` (`GAP-015`: `Cashier` محروم حالياً).
- **Related workflows / UIRs:** `WF-008` (`UIR-021`..`UIR-024`).
- **Available actions:** `Record Payment` (`OPR-022` Conditional)، `Record Advance` (`OPR-024` Conditional)، `Record Refund` (`OPR-025` Conditional)، `Allocate Payment` (`OPR-023` / `CTR-020` **Blocked** بسبب `GAP-009` — يجب تعطيل ميزة التخصيص في الواجهة حتى إصلاح العقد).
- **Acceptance criteria:** `AC-021`, `AC-022`.

### `SCR-010` — Sales Operations & Aging Reports

- **Purpose:** متابعة ملخص المبيعات، متأخرات التسليم والفوترة، وأعمار الديون التجارية.
- **Primary actor:** `ACT-001`..`ACT-005`.
- **Related workflows / UIRs:** `WF-010` (`UIR-025`..`UIR-027`).
- **Information displayed:** `SalesSummary` (`amount`, `quantity`, `from_date`, `to_date`)، `FulfillmentBacklog` (`pending_deliveries`, `pending_invoices`)، `CommercialAging[]` (`invoice_id`, `open_amount`, `as_of`, `age_days`) (`FLD-043`..`FLD-049`).
- **Available actions:** تصفية بالتاريخ (`from`, `to` بصيغة `YYYY-MM-DD`)، وترقيم الصفحات (`page`, `page_size` بحد أقصى 200).
- **Data freshness:** عرض إشعار بأن البيانات تعتمد على إسقاطات محدثة غير متزامن (`sales_report_projections`) مع زر تحديث يدوي.
- **Acceptance criteria:** `AC-023`..`AC-025`.

### `SCR-011` — Sales Returns Lifecycle

- **Purpose:** تقديم طلب إرجاع وإدارة مراحل اعتماده وفحصه وإكماله.
- **Primary actor:** `ACT-001` (طلب)، `ACT-002` (اعتماد، فحص، إكمال).
- **Related workflows / UIRs:** `WF-009` (`UIR-028`..`UIR-031`).
- **Available actions:** `Request Return` (`OPR-026`), `Approve Return` (`OPR-027`), `Inspect Return` (`OPR-028`), `Complete Return` (`OPR-029` — ينشئ إشعار دائن تلقائياً). زر `Reject Return` (`OPR-030` / `CTR-027`) **Blocked** حتى حسم تضارب الصلاحية `GAP-008`.
- **Acceptance criteria:** `AC-026`, `AC-027`.
