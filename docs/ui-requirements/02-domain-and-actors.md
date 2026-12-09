# 3. Domain Concepts and Lifecycle

## 3.1 Domain Concepts (`DOM-001`..`DOM-011`)

| Domain ID | Business concept | Meaning | Key attributes | Relationships | Source of truth | Evidence |
| --- | --- | --- | --- | --- | --- | --- |
| `DOM-001` | Customer (`CustomerProfile`) | عميل مسجل ضمن نطاق Tenant/Company وله شروط دفع وعملة افتراضية وعناوين | `ID`, `CustomerCode`, `CustomerRef`, `Name`, `DefaultCurrency` (3 أحرف), `PaymentTermsDays` (>=0), `Status`, `Addresses[]` | يرتبط بعروض الأسعار، الأوامر، الفواتير، المدفوعات، والائتمان | `customers` module | `EVD-005` |
| `DOM-002` | Product (`SellableItem`) | صنف مخزني (`GOODS`) أو خدمة (`SERVICE`) قابل للبيع | `ID`, `SKU`, `ItemRef`, `Name`, `ItemType`, `BaseUOMID`, `TaxCode`, `IsSellable` | يُستخدم في سطور عروض الأسعار والأوامر والفواتير | `catalog` module | `EVD-006` |
| `DOM-003` | Pricing Breakdown (`PricingBreakdown`) | نتيجة احتساب التسعير والخصومات والضرائب وعلم الحاجة لاعتماد الخصم | `Currency`, `Subtotal`, `LineDiscountTotal`, `DocumentDiscountTotal`, `TaxTotal`, `Total`, `RequiresDiscountApproval`, `Lines[]` | يُحتسب عند التسعير وعند إنشاء الأمر | `pricing` module | `EVD-007` |
| `DOM-004` | Quotation (`Quotation`) | عرض سعر صلاحيته محددة بتاريخ `ValidUntil` | `ID`, `CustomerID`, `QuotationNumber`, `Status`, `IssueDate`, `ValidUntil`, `Currency`, `Total`, `Lines[]`, `ConvertedOrderID` | ينتمي لعميل؛ يتحول إلى `SalesOrder` | `quotations` module | `EVD-008` |
| `DOM-005` | Credit Evaluation (`CreditLimit` / `ExposureSnapshot`) | تقييم الجدارة الائتمانية للعميل مقارنة بالحد والرصيد المفتوح والمتأخرات | `Amount`, `GraceDays`, `OpenARBalance`, `OverdueAmount`, `OldestOverdueDays`, `ExpiresAt`, `Decision` | يُستعلم عنه داخلياً عند إنشاء/تأكيد الأمر؛ يُحدَّث من المحاسبة | `credit` module + Accounting | `EVD-010`, `EVD-017` |
| `DOM-006` | Sales Order (`SalesOrder`) | أمر بيع يحتوي على سطور، سياسة فوترة (`ORDERED`/`DELIVERED`)، وموافقات معلقة | `id`, `order_number`, `order_status`, `fulfillment_status`, `invoicing_status`, `payment_status`, `invoicing_policy`, `version`, `snapshot_locked`, `approvals[]` | ينتمي لعميل؛ يولد تسليمات وفواتير | `orders` module | `EVD-009` |
| `DOM-007` | Delivery (`Delivery`) | إثبات تسليم كميات فعلية لسطور أمر بيع مؤكد | `id`, `order_id`, `delivery_number`, `status` (`Recorded`), `lines[]` | يتبع `SalesOrder` مؤكد؛ غير قابل للتعديل بعد تسجيله | `fulfillment` module | `EVD-011` |
| `DOM-008` | Sales Invoice & Notes (`SalesInvoice`, `CreditNote`, `DebitNote`) | مستند فوترة تجاري يمر بالاعتماد والترحيل للمحاسبة وإشعارات التسوية | `id`, `order_id`, `invoice_number`, `commercial_status`, `accounting_status`, `total`, `created_by`, `posted_by` | يتبع `SalesOrder`؛ يتلقى `PaymentAllocation` و`CreditNote`/`DebitNote` | `invoicing` module | `EVD-012` |
| `DOM-009` | Payment & Refund (`Payment`, `PaymentAllocation`, `Refund`) | تحصيل مالي (`PAYMENT`/`ADVANCE`) وتخصيصه على فواتير مرحلة أو استرداده | `id`, `payment_type`, `amount`, `currency`, `idempotency_key`, `allocations[]` | يتبع عميل؛ يخصص لفاتورة `COMMERCIAL_POSTED` | `payments` module | `EVD-013` |
| `DOM-010` | Sales Return (`SalesReturn`) | طلب إرجاع مبيعات مرتبط بفاتورة أو تسليم | `id`, `original_invoice_id`, `delivery_id`, `return_number`, `status`, `reason`, `lines[]` | يولد عند إكماله `CreditNote` تلقائياً | `returns` module | `EVD-014` |
| `DOM-011` | Sales Report Projections | جداول إسقاط مقروءة لملخص المبيعات والمتأخرات وأعمار الديون | `SalesSummary`, `FulfillmentBacklog`, `CommercialAging` | تُغذى غير متزامن من أحداث `eventbus` | `sales_reporting` module | `EVD-015` |

---

## 3.2 Lifecycle Transitions (`STA-001`..`STA-020`)

| State ID | Current state | Trigger | Preconditions | Next state | Actor/permission | Side effects | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `STA-001` | Customer: `Active` | `ChangeCustomerStatus(Suspended)` | العميل موجود في نطاق Tenant/Company | `Suspended` | `sales.modify` | يمنع المبيعات الجديدة (`ErrCustomerSuspended`) | `EVD-005` |
| `STA-002` | Customer: `Active`/`Suspended` | `ChangeCustomerStatus(Blocked)` | العميل موجود في نطاق Tenant/Company | `Blocked` | `sales.modify` | يمنع المبيعات الجديدة (`ErrCustomerBlocked`) | `EVD-005` |
| `STA-003` | Quotation: `Draft`/`Sent` | `ConfirmQuotation` | `now <= ValidUntil`، ووجود سطر واحد على الأقل | `Confirmed` | `sales.modify` | إذا انتهى `ValidUntil` يتحول إلى `Expired` ويرفض التأكيد | `EVD-008` |
| `STA-004` | Quotation: `Draft` | `Send` / `Cancel` / `Convert` | غير مكشوفة عبر HTTP (`OPR-038`) | `Sent` / `Cancelled` / `Converted` | غير مكشوفة | محظورة في الواجهة لغياب المسارات (`GAP-014`) | `EVD-008` |
| `STA-005` | Order: (New) | `CreateOrder` | عميل `Active` + عنوان فوترة افتراضي + عملة مطابقة + منتجات قابلة للبيع | `Draft` (أو `Pending` إذا وجد اعتماد خصم/ائتمان) | `sales.create` | يحفظ سطور الطلب، يقيّم الائتمان، ويسجل Audit | `EVD-009` |
| `STA-006` | Order: `Pending` | `ApproveOrder` | وجود اعتماد `Pending` + `requested_by != auth.UserID` (SoD) | `Pending` (تبقى حالة الأمر `Pending` حتى استدعاء `ConfirmOrder`) | `sales.approve` | يحدث سجل `order_approvals` إلى `Approved` ويسجل Audit | `EVD-009` |
| `STA-007` | Order: `Draft`/`Pending` | `ConfirmOrder` | إذا كان `Pending`: جميع الاعتمادات يجب أن تكون `Approved`؛ `version` متطابق | `Confirmed` | `sales.modify` | يقفل لقطة الأمر (`SnapshotLocked = true`)، يزيد `version`، ويصدر حدثاً | `EVD-009` |
| `STA-008` | Order: `Draft`/`Pending`/`Confirmed` | `CancelOrder` | `FulfillmentStatus == Not Started` و`InvoicingStatus == Not Invoiced` و`PaymentStatus == Unpaid` | `Cancelled` | `sales.modify` | **لا رجعة فيه**؛ يمنع الإلغاء بعد بدء التنفيذ (`ErrOrderAlreadyInExecution`) | `EVD-009` |
| `STA-009` | Order: `Confirmed` | `RecordDelivery` | `OrderStatus == Confirmed`؛ الكمية المسلمة `<= (ordered - delivered)` | `Delivery: Recorded`؛ `Order.FulfillmentStatus`: `Partial` أو `Completed` | `sales.modify` | التسليم **غير قابل للتعديل** (`ErrDeliveryImmutable`) | `EVD-011` |
| `STA-010` | Invoice: (New) | `CreateInvoice` | سطور موجبة، إجماليات متوازنة، وكمية ضمن سياسة `ORDERED`/`DELIVERED` | `CommercialStatus: DRAFT`, `AccountingStatus: PENDING` | `sales.create` | يسجل مسودة الفاتورة | `EVD-012` |
| `STA-011` | Invoice: `DRAFT` | `ApproveAndPostInvoice` | `CreatedBy != auth.UserID` (SoD) | `CommercialStatus: COMMERCIAL_POSTED` | `sales.approve` | **غير قابل للتعديل** (`ErrInvoiceImmutable`)؛ يولد حدث Outbox للمحاسبة | `EVD-012` |
| `STA-012` | Invoice: `COMMERCIAL_POSTED` | Outbox Worker Sync | استجابة خدمة المحاسبة الخارجية | `AccountingStatus`: `POSTED` / `PARTIALLY_POSTED` / `RECONCILIATION_REQUIRED` | System (`cmd/worker`) | تحديث غير متزامن؛ فشل الترحيل يتطلب Reconciliation | `EVD-012`, `EVD-016` |
| `STA-013` | Payment: (New) | `RecordPayment` / `RecordAdvance` | مبلغ `> 0`، `idempotency_key` غير فارغ | Recorded (`PAYMENT` أو `ADVANCE`) | `sales.modify` | إعادة نفس `idempotency_key` ترجع الدفعة المخزنة | `EVD-013` |
| `STA-014` | Return: (New) | `RequestReturn` | وجود `original_invoice_id` أو `delivery_id` + سبب + كمية `<=` القابل للإرجاع | `Requested` | `sales.create` | يسجل طلب الإرجاع | `EVD-014` |
| `STA-015` | Return: `Requested` | `ApproveReturn` | الحالة الحالية `Requested` | `Approved` | `sales.approve` | انتقال حالة وتسجيل Audit | `EVD-014` |
| `STA-016` | Return: `Approved` | `InspectReturn` | الحالة الحالية `Approved` | `Inspected` | `sales.modify` | انتقال حالة وتسجيل Audit | `EVD-014` |
| `STA-017` | Return: `Inspected` | `CompleteReturn` | الحالة الحالية `Inspected` | `Completed` | `sales.modify` | يطلق حدثاً ينشئ `CreditNote` تلقائياً (`RegisterReturnApprovalHandler`) | `EVD-014` |
| `STA-018` | Return: `Requested`/`Approved`/`Inspected` | `RejectReturn` | ليست `Completed` أو `Rejected` | `Rejected` | `sales.modify` في `routes.go` (**تضارب:** `sales.approve` في `openapi.yaml`) | **حالة نهائية**؛ محظورة حتى حسم `GAP-008` | `EVD-001`, `EVD-002` |

---

## 4. Actors and Permissions

| Actor ID | Actor/role | Business responsibility | Resource scope | Evidence | Confidence |
| --- | --- | --- | --- | --- | --- |
| `ACT-001` | `Sales Representative` | إنشاء العملاء وعروض الأسعار والأوامر والفواتير وطلبات الإرجاع وقراءة البيانات | `tenant_id` + `company_id` (من JWT) | `EVD-003`, `EVD-004` | High (Verified) |
| `ACT-002` | `Sales Manager` | صلاحيات المندوب + تعديل المستندات + اعتماد الأوامر والفواتير والمرتجعات والخصومات الاستثنائية | `tenant_id` + `company_id` (مع قيد SoD) | `EVD-003`, `EVD-004` | High (Verified) |
| `ACT-003` | `Sales Accountant` | قراءة بيانات المبيعات والتسعير والتقارير (`sales.read`, `pricing.read`) | `tenant_id` + `company_id` | `EVD-003`, `EVD-004` | High (Verified) |
| `ACT-004` | `Cashier` | قراءة بيانات المبيعات (`sales.read`) فقط في RBAC القياسي | `tenant_id` + `company_id` | `EVD-003`, `EVD-004` | High (Verified) |
| `ACT-005` | `Sales Auditor` | قراءة المبيعات والتسعير والعملاء والتدقيق (`audit.read`) | `tenant_id` + `company_id` | `EVD-003`, `EVD-004` | High (Verified) |
| `ACT-006` | `Integration Operator` | إعادة محاولة ومصالحة التكامل (`integration.retry`, `integration.reconcile`) | `tenant_id` + `company_id` | `EVD-003`, `EVD-004` | High (Verified) |
| `ACT-007` | `System Administrator` | كافة الصلاحيات (`system.admin` يتجاوز فحص الصلاحيات في `Authorize`) | `tenant_id` + `company_id` | `EVD-003`, `EVD-004` | High (Verified) |

### Permission Matrix (Verified against `routes.go` & `security.go`)

> **ملاحظة حاسمة:** يظهر في مصفوفة RBAC (`0001_security_and_audit.sql`) أن `Cashier` يملك `sales.read` فقط (وليس `sales.modify` لتسجيل المدفوعات)، بينما `POST /api/v1/payments` يتطلب `sales.modify`! كما أن `Sales Auditor` يملك `audit.read` ولا توجد أي نقطة نهاية HTTP للتدقيق (`GAP-012`).

| Actor | Resource/action | View (`sales.read`) | Create (`sales.create`) | Modify (`sales.modify`) | Approve (`sales.approve`) | Integration (`integration.*`) | Conditions/evidence |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `ACT-001` (`Sales Representative`) | Sales Cycle & Customers/Catalog | `Allowed` | `Allowed` | `Denied` | `Denied` | `Denied` | مقيد بنطاق `tenant_id` و`company_id` (`EVD-003`) |
| `ACT-002` (`Sales Manager`) | Sales Cycle, Approvals & Catalog | `Allowed` | `Allowed` | `Allowed` | `Conditional` (SoD) | `Denied` | **SoD:** يُمنع اعتماد فاتورة أنشأها نفس المستخدم أو خصم طلبه نفس المستخدم (`EVD-003`, `EVD-009`, `EVD-012`) |
| `ACT-003` (`Sales Accountant`) | Sales & Reports | `Allowed` | `Denied` | `Denied` | `Denied` | `Denied` | قراءة فقط حسب RBAC الفعلي (`EVD-004`) |
| `ACT-004` (`Cashier`) | Sales Read Only | `Allowed` | `Denied` | `Denied` | `Denied` | `Denied` | **فجوة محتملة (`GAP-015`):** لا يملك `sales.modify` لتسجيل الدفعات (`EVD-004`) |
| `ACT-005` (`Sales Auditor`) | Sales, Customer, Audit | `Allowed` | `Denied` | `Denied` | `Denied` | `Denied` | يملك `audit.read` و`customer.read` بدون HTTP endpoints لها (`EVD-004`) |
| `ACT-006` (`Integration Operator`) | Integration Ops | `Denied` | `Denied` | `Denied` | `Denied` | `Allowed` (CLI/DB only) | لا يملك `sales.read` ولا `integration.read` لـ `/metrics` (`EVD-002`, `EVD-004`) |
| `ACT-007` (`System Administrator`) | All Resources | `Allowed` | `Allowed` | `Allowed` | `Conditional` (SoD) | `Allowed` | `system.admin` يمرر RBAC، لكن SoD لا يزال يُفحص على مستوى `UserID` (`EVD-003`) |
