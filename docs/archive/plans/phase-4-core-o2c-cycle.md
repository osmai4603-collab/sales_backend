# المرحلة 4: دورة المبيعات الأساسية — Core O2C Cycle (`Phase 4`)

> **المرجع الرئيسي:** [IMPLEMENTATION_PLAN_V1.md](../../IMPLEMENTATION_PLAN_V1.md)  
> **الوحدات المستهدفة:** [06-orders.md](../../analysis/06-orders.md), [07-fulfillment.md](../../analysis/07-fulfillment.md), [08-invoicing.md](../../analysis/08-invoicing.md), [09-payments.md](../../analysis/09-payments.md), [10-returns.md](../../analysis/10-returns.md)  
> **خطة الإكمال المستقلة للفجوات المتبقية:** [phase-4-completion-plan.md](./phase-4-completion-plan.md)
> **شروط الدخول:** اكتمال المرحلة 3.

---

## الخطوة 4.1: هجرات قاعدة البيانات (`migrations/0007` – `0014`)

1. `0007_orders.sql`:
   - `sales_orders` (تحوي `order_status`, `fulfillment_status`, `invoicing_status`, `payment_status`, `invoicing_policy IN ('ORDERED','DELIVERED')`, `version INT NOT NULL DEFAULT 1`, `totals...`).
   - `sales_order_lines` (`ordered_quantity NUMERIC(18,4) CHECK (ordered_quantity > 0)`, `delivered_quantity`, `invoiced_quantity`, `unit_price`, `tax_code`, `net_amount`).
   - `order_approvals` (`approval_type IN ('DISCOUNT','CREDIT')`, `status`, `requested_by`, `decided_by`).
2. `0008_fulfillment.sql`:
   - `deliveries` (`order_id`, `delivery_number`, `status`, `delivered_at`), `delivery_lines` (`order_line_id`, `quantity NUMERIC(18,4) CHECK (quantity > 0)`).
3. `0009_invoicing.sql`:
   - `sales_invoices` (`commercial_status`, `accounting_status`, `order_id`, `invoice_number`, `currency`, `totals...`), `sales_invoice_lines`.
   - `credit_notes` (`original_invoice_id NOT NULL`, `commercial_status`, `accounting_status`, `totals...`), `debit_notes`.
4. `0010_payments.sql`:
   - `payments` (`customer_id`, `payment_type IN ('PAYMENT','ADVANCE')`, `amount NUMERIC(18,4) CHECK (amount > 0)`, `idempotency_key`), `payment_allocations` (`payment_id`, `invoice_id`, `allocated_amount`), `refunds`.
   - قيد Unique على `(tenant_id, company_id, idempotency_key)`.
5. `0011_returns.sql`:
   - `sales_returns` (`original_invoice_id`, `delivery_id`, `status`, `reason`), `sales_return_lines`.
6. `0014_invoicing_adjustment_lines.sql`:
   - `credit_note_lines` و`debit_note_lines` وحقول `discount_total` اللازمة لحفظ تفاصيل الإشعارات الدائنة والمدينة.

---

## الخطوة 4.2: تنفيذ وحدة `orders`

1. **طبقة `domain/`:**
   - `SalesOrder` Aggregate Root: فرض `BR-ORD-01..07`، تجميد Snapshot السطور عند `Confirmed`، بوابات الموافقة (`Pending` ← `Confirmed`)، ومنع الإلغاء بعد بدء التنفيذ.
2. **طبقة `application/` و`adapters/postgres/`:**
   - استخدام Optimistic Concurrency Control (`WHERE id = $1 AND version = $2`) لمنع التعارض عند الاعتماد المتزامن.
   - مستمعات أحداث داخلية لتحديث الأبعاد الفرعية (`DeliveryRecorded` / `OrderFulfillmentCompleted`, `InvoiceCommercialPosted`, `PaymentRecorded`).
   - تسجيل انتقالات الحالة في `audit` ونشر `OrderConfirmed` عبر `UnitOfWork`.
3. **مسارات HTTP:** `POST /api/v1/orders`, `POST /api/v1/orders/{id}/confirm`, `POST /api/v1/orders/{id}/approve`, `POST /api/v1/orders/{id}/cancel`.

---

## الخطوة 4.3: تنفيذ وحدة `fulfillment`

1. **طبقة `domain/`:** `Delivery` Aggregate، التحقق من `OrderStatus == Confirmed`، و`quantity > 0`، و`delivered + new <= ordered` (`BR-FUL-01..05`).
2. **التحكم في التزامن:** قفل صفوف تتبع الكميات بـ `SELECT ... FOR UPDATE` داخل `UnitOfWork` لمنع التسليم الزائد عند تزامن طلبين.
3. **الأحداث المفصولة:**
   - نشر `DeliveryRecorded` (لتحديث `orders.FulfillmentStatus = Partial`).
   - نشر `DeliveryCompleted` (لتستمع له `integration` وترسل `sales.delivery.completed`).
   - نشر `OrderFulfillmentCompleted` عند اكتمال جميع سطور الطلب.
4. **مسارات HTTP:** `POST /api/v1/orders/{id}/deliveries`.

---

## الخطوة 4.4: تنفيذ وحدة `invoicing`

1. **طبقة `domain/`:**
   - `SalesInvoice`, `CreditNote`, `DebitNote` Aggregates.
   - `InvoicingEligibilityPolicy`: تطبيق `Ordered` vs `Delivered` (`BR-INV-02`, `BR-INV-03`).
   - فرض توازن `subtotal - discount + tax == total` (`shopspring/decimal`).
   - فرض Immutability بعد `commercial_status = COMMERCIAL_POSTED` (`BR-INV-01..07`).
2. **فصل المهام و`UnitOfWork`:**
   - فحص `security.CheckSegregationOfDuties` لمنع منشئ الفاتورة من اعتمادها.
   - حفظ الفاتورة + تسجيل `audit` + نشر `InvoiceCommercialPosted` داخل نفس المعاملة.
3. **مسارات HTTP:** `POST /api/v1/invoices`, `POST /api/v1/invoices/{id}/approve`, `POST /api/v1/credit-notes`, `POST /api/v1/debit-notes`.

---

## الخطوة 4.5: تنفيذ وحدة `payments`

1. **طبقة `domain/`:** `Payment`, `PaymentAllocation`, `Refund` مع فرض `BR-PAY-01..06`.
2. **منع التكرار والتخصيص المتزامن:**
   - قيد `idempotency_key` فريد لمنع مضاعفة التحصيل.
   - قفل صف الفاتورة أثناء التخصيص (`SELECT ... FOR UPDATE`) لمنع تجاوز الرصيد المفتوح.
   - نشر `AdvanceReceived` عند استلام دفعة مقدمة (`sales.advance.received`).
3. **مسارات HTTP:** `POST /api/v1/payments`, `POST /api/v1/payments/{id}/allocate`, `POST /api/v1/advances`, `POST /api/v1/refunds`.

---

## الخطوة 4.6: تنفيذ وحدة `returns`

1. **طبقة `domain/`:** `SalesReturn` Aggregate + State Machine إلزامية (`Requested` ← `Approved` ← `Inspected` ← `Completed` / `Rejected`) (`BR-RET-01..05`).
2. **الأثر التجاري:** عند الوصول إلى `Inspected` والموافقة، يُنشر `ReturnApproved` لتنشئ `invoicing` إشعارًا دائنًا (`CreditNote`) مرتبطًا بـ `original_invoice_id`.
3. **مسارات HTTP:** `POST /api/v1/returns`, `POST /api/v1/returns/{id}/approve`, `POST /api/v1/returns/{id}/inspect`.

---

## معايير الخروج (Exit Criteria)

- [x] وجود مصفوفة تربط كل قاعدة `BR-ORD-*`, `BR-FUL-*`, `BR-INV-*`, `BR-PAY-*`, `BR-RET-*` باختبار محدد ونتيجته؛ لا تكفي اختبارات الوحدات أو وجود الملفات.
- [x] تطبيق جميع هجرات `0001`–`0014` (وأي هجرات لاحقة لازمة) على PostgreSQL نظيف، والتحقق من المخطط والقيود الناتجة.
- [x] اختبارات PostgreSQL تكاملية تثبت إغلاق `pgx.Rows` قبل الاستعلامات اللاحقة في مسارات O2C المختبرة، وتثبت عمل العمليات ضمن `UnitOfWork`.
- [x] اختبار أهلية يكرر `order_line_id` في الفاتورة ومرجع سطر المصدر في المرتجع، ويثبت أن مجموع الكميات بعد احتساب السابق لا يتجاوز الرصيد المسموح.
- [x] اختبار تنافسي عبر PostgreSQL لاعتمادين متعارضين، وتسليمين متزامنين، وتخصيصين متزامنين؛ يجب ألا يتجاوز أي مجموع الكمية أو الرصيد التجاري.
- [x] اختبار PostgreSQL بقائمتي سعر مؤهلتين يثبت اختيار سعر العميل عبر مسار إنشاء الطلب الفعلي.
- [x] اختبار فاتورة بقيمة `100` وتخصيصين بقيمتي `40` و`60` يثبت أن الحالة تصبح `Paid` دون تكرار إجمالي الفاتورة.
- [x] اختبار إعادة استخدام `idempotency_key` يثبت عدم إنشاء تحصيل مكرر، والتحقق من قيد التفرد على PostgreSQL.
- [x] اجتياز `tests/architecture/boundaries_test.go` و`go test ./...` و`go test -race -count=1 ./...` في بيئة تحتوي PostgreSQL مهيأً عبر `DATABASE_URL`.
- [x] حفظ سجل الأدلة الحالي أدناه، بما فيه إصدار PostgreSQL، نتيجة تطبيق الهجرات، أوامر الاختبار، والقيود المتبقية.

## مصفوفة تتبع قواعد العمل والأدلة الحالية

نتائج الاختبارات المذكورة أدناه من آخر تشغيل ناجح لـ `go test ./...` و`go test -race -count=1 ./...` على PostgreSQL. تعني «جزئي» أن الاختبار يثبت جزءًا من القاعدة فقط؛ ولا يُعد ذلك استيفاءً لمعيار الخروج.

| القاعدة | الاختبار/الدليل | النتيجة |
|---|---|---|
| BR-ORD-01 | `TestOrderRequiresAtLeastOneValidLine` | ناجح |
| BR-ORD-02 | `TestPostgresConfirmedOrderKeepsPricingSnapshot` يثبت بقاء السعر والخصم والضريبة وسياسة الفوترة بعد تغيير قائمة السعر، ويثبت إنشاء فاتورة لاحقة من Snapshot الأمر | ناجح |
| BR-ORD-03 | `TestPostgresDiscountAndCreditOverLimitCreatePendingApprovals` يثبت إنشاء موافقات DISCOUNT/CREDIT ورفض التأكيد والسعي الذاتي للموافقة، ويثبت موافقة Sales Manager المستقل | ناجح |
| BR-ORD-04 | `TestOrderApprovalSoD` | ناجح |
| BR-ORD-05 | سطح خدمة/HTTP لا يعرّض أمر تعديل الطلبات أو سطورها بعد التأكيد؛ يتحقق منه `TestPostgresConfirmedOrderRejectsMutation` | ناجح |
| BR-ORD-06 | `TestOrderConfirmationAndCancellation` | ناجح |
| BR-ORD-07 | `TestOrderClosesOnlyAfterAllCommercialDimensionsComplete` | ناجح |
| BR-FUL-01 | `TestDeliveryOverageAndStatus` يرفض التسليم لطلب Draft | ناجح |
| BR-FUL-02 | `TestDeliveryOverageAndStatus`, `TestPartialDeliveryIsAllowedWithinRemainingQuantity`, `TestPostgresConcurrentDeliveriesRespectOrderedQuantity` | ناجح |
| BR-FUL-03 | `TestPostgresConcurrentDeliveriesRespectOrderedQuantity` يثبت `DeliveryRecorded` و`DeliveryCompleted` للتسليم الجزئي، و`OrderFulfillmentCompleted` عند اكتمال الطلب | ناجح |
| BR-FUL-04 | `TestPostgresConcurrentDeliveriesRespectOrderedQuantity` ينشئ صنفًا من نوع `SERVICE` ويسجّل تسليمه | ناجح |
| BR-FUL-05 | `TestPostgresInvoicedDeliveryCannotBeChangedOrDeleted` يثبت غياب أوامر التعديل والحذف من واجهة Fulfillment، ويحتفظ المرتجع بالتسليم الأصلي عبر `TestPostgresReturnWorkflowClosesRowsBetweenStatements` | ناجح |
| BR-INV-01 | `TestInvoiceRequiresPositiveLinesAndOrderedEligibilitySubtractsPriorInvoices` | ناجح |
| BR-INV-02 | `TestInvoiceTotalsAndDeliveredEligibility` | ناجح |
| BR-INV-03 | `TestEligibilityAggregatesRepeatedOrderLineReferences`, `TestInvoiceRequiresPositiveLinesAndOrderedEligibilitySubtractsPriorInvoices` | ناجح |
| BR-INV-04 | `TestPostgresCreateAndPostInvoiceClosesRowsBetweenStatements` يرفض فاتورة أصلية مفقودة وعميلًا غير مطابق | ناجح |
| BR-INV-05 | `TestPostgresCreateAndPostInvoiceClosesRowsBetweenStatements` يرفض مجموع إشعارات دائنة يتجاوز إجمالي الفاتورة | ناجح |
| BR-INV-06 | `TestPostgresCreateAndPostInvoiceClosesRowsBetweenStatements` يغير Mapping بعد الترحيل ويتحقق أن Snapshot الفاتورة وحمولة Outbox تظلّان دون تغيير عند إعادة القراءة | ناجح |
| BR-INV-07 | `TestPostgresCreateAndPostInvoiceClosesRowsBetweenStatements` يثبت رفض اعتماد منشئ الفاتورة | ناجح |
| BR-PAY-01 | `TestPaymentAllocationAndRefundLimits` يرفض الحالة والعميل والشركة والعملة غير المطابقة | ناجح |
| BR-PAY-02 | `TestPaymentIdempotencyAmountAndAllocation`, `TestPostgresConcurrentAllocationsRespectInvoiceBalance` | ناجح |
| BR-PAY-03 | `TestPaymentAllocationAndRefundLimits` | ناجح |
| BR-PAY-04 | `TestPostgresConcurrentAllocationsRespectInvoiceBalance` يحفظ دفعة `ADVANCE` دون فاتورة ويتحقق من `AdvanceReceived` في outbox | ناجح |
| BR-PAY-05 | `TestPaymentAllocationAndRefundLimits` | ناجح |
| BR-PAY-06 | `TestPostgresConcurrentAllocationsRespectInvoiceBalance` يتحقق أن تسجيل التحصيل لا يغيّر حالة الترحيل المحاسبي للفاتورة | ناجح |
| BR-RET-01 | `TestReturnRequiresSourceReferenceAndCompletesThroughInspection` يرفض غياب المرجع والسبب | ناجح |
| BR-RET-02 | `TestReturnStateMachineAndQuantity`, `TestReturnAggregatesRepeatedInvoiceLineReferences` | ناجح |
| BR-RET-03 | اختبارات حالة المجال، و`TestPostgresReturnWorkflowClosesRowsBetweenStatements` | ناجح |
| BR-RET-04 | `TestPostgresReturnWorkflowClosesRowsBetweenStatements` يثبت عدم إصدار الإشعار عند الموافقة وإصداره عند الفحص | ناجح |
| BR-RET-05 | `TestPostgresReturnWorkflowClosesRowsBetweenStatements` يثبت إجمالي الإشعار `49.5` من السعر والخصم والضريبة الأصلية | ناجح |

### سجل التحقق الحالي

- PostgreSQL `18.6`؛ طُبقت الهجرات `0001`–`0014` على قاعدة تحقق نظيفة، وتأكد وجود جداول O2C الأساسية وجداول تفاصيل الإشعارات.
- نجح `go test ./...` و`go test -race -count=1 ./...` مع `DATABASE_URL` لقاعدة التحقق.
- اختبارات PostgreSQL شملت التزامن في الاعتماد والتسليم وتخصيص الرصيد، وإعادة مفتاح idempotency، وإنشاء/ترحيل الفاتورة، ومسار المرتجع.
- `TestPostgresOrderResolvesCustomerPriceListBeforeGlobal` ينشئ قائمتي أسعار فعليتين ويثبت أن مسار إنشاء الطلب يختار سعر العميل حتى مع أولوية رقمية أعلى للقائمة العامة.
- أغلقت اختبارات E الفجوات: `TestPostgresConfirmedOrderKeepsPricingSnapshot`، `TestPostgresDiscountAndCreditOverLimitCreatePendingApprovals`، `TestPostgresConfirmedOrderRejectsMutation`، `TestPostgresInvoicedDeliveryCannotBeChangedOrDeleted`، وامتداد `TestPostgresCreateAndPostInvoiceClosesRowsBetweenStatements` لثبات Mapping وOutbox.
- قاعدة التحقق: `phase4_verify`؛ PostgreSQL 18.6؛ الهجرات المطبقة: `0001`–`0014`؛ أوامر التحقق:
  - `DATABASE_URL='postgres:///phase4_verify' go test ./...`
  - `DATABASE_URL='postgres:///phase4_verify' go test -race -count=1 ./...`
