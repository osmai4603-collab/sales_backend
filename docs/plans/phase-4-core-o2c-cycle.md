# المرحلة 4: دورة المبيعات الأساسية — Core O2C Cycle (`Phase 4`)

> **المرجع الرئيسي:** [IMPLEMENTATION_PLAN_V1.md](../IMPLEMENTATION_PLAN_V1.md)  
> **الوحدات المستهدفة:** [06-orders.md](../analysis/06-orders.md), [07-fulfillment.md](../analysis/07-fulfillment.md), [08-invoicing.md](../analysis/08-invoicing.md), [09-payments.md](../analysis/09-payments.md), [10-returns.md](../analysis/10-returns.md)  
> **شروط الدخول:** اكتمال المرحلة 3.

---

## الخطوة 4.1: هجرات قاعدة البيانات (`migrations/0007` – `0011`)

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

- [ ] اجتياز جميع اختبارات `BR-ORD-*`, `BR-FUL-*`, `BR-INV-*`, `BR-PAY-*`, `BR-RET-*`.
- [ ] اجتياز اختبارات التزامن (اعتمادان متزامنان، تسليمان متزامنان، تخصيصان متزامنان).
- [ ] اجتياز `boundaries_test.go` و`go test -race ./...`.
