# Sales Backend Architecture & Integration Specification v1.0

> **الحالة:** مسودة معمارية مرتبطة بالعقود الفعلية في `accountant_integration`  
> **اللغة المستهدفة:** Go (متوافقة مع حزمة `accountant_integration`، باستخدام `pgx/v5` و`shopspring/decimal`)  
> **قاعدة البيانات:** PostgreSQL مستقلة (Database per Sector)

---

## 1. الملخص التنفيذي والمبدأ المعماري

يُبنى نظام المبيعات (`sales_backend`) بوصفه **قطاعًا خارجيًا مستقلًا (External Sector)** يتكامل مع `accountant_integration` عبر واجهة تكامل موثقة، وليس كإضافة داخلية في المشروع المحاسبي.

### المبادئ الحاكمة

1. **مصدر الحقيقة التجاري:** `sales_backend` هو مصدر الحقيقة للعملاء التجاريين، الأسعار، العروض، أوامر البيع، التسليم، الفواتير التجارية، المرتجعات، والتحصيل الأولي.
2. **مصدر الحقيقة المحاسبي:** المحرك المحاسبي (`accountant_engine` عبر `accountant_integration`) هو مصدر الحقيقة لدليل الحسابات، القيود، الأستاذ العام، والأرصدة الرسمية.
3. **العزل الكامل للبيانات:** لا يكتب `sales_backend` في جداول `accountant_integration`، ولا توجد Foreign Keys بين قاعدتي البيانات.
4. **عدم ربط توفر البيع بتوفر المحاسبة:** تُحفظ المستندات التجارية وتُعتمد محليًا مع تسجيل الحدث في **Transactional Outbox** داخل نفس المعاملة، ويُرسل الحدث عبر عامل خلفي (`cmd/worker`).
5. **فصل الاعتراف بالإيراد عن الفوترة (IFRS 15):** يرسل `sales_backend` الوقائع التجارية وتواريخها (`occurred_at`, `effective_at`) والمستندات المرتبطة، بينما يتولى `accountant_integration` قواعد الاشتقاق المحاسبي (`derivation` / `rules`) وتوجيه القيود.

---

## 2. المعمارية الداخلية لـ `sales_backend` (Go Modular Monolith)

يُبنى النظام بنمط **Modular Monolith** مع تطبيق انتقائي ومدروس لـ **DDD** (راجع وثيقة الحوكمة التفصيلية: [MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](./MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md))، مع فصل تنفيذي مشابه لـ `accountant_integration`:

- `cmd/api`: خادم HTTP للواجهات التجارية والإدارية.
- `cmd/worker`: عامل خلفي لمعالجة `integration_outbox` واستطلاع حالات الترحيل (`status_poller`) والمصالحة.
- `cmd/admin`: أوامر الصيانة والترحيل والمصالحة اليدوية.

### الوحدات المنطقية (`internal/`)

| الوحدة | المسؤولية |
| :--- | :--- |
| `customers` | بيانات العملاء، العناوين، جهات الاتصال، والشروط التجارية |
| `catalog` | المنتجات والخدمات ووحدات القياس |
| `pricing` | قوائم الأسعار، قواعد الخصم، والضرائب التجارية |
| `quotations` | عروض الأسعار وتحويلها إلى أوامر بيع |
| `orders` | أوامر البيع وسلسلة الاعتمادات |
| `fulfillment` | التسليم الجزئي والكلي وربطه بسياسات الفوترة |
| `invoicing` | الفواتير التجارية، الإشعارات الدائنة، والإشعارات المدينة |
| `payments` | التحصيل الأولي، الدفعات المقدمة، وتخصيص الدفعات |
| `returns` | طلبات المرتجعات واعتمادها وربطها بالإشعارات الدائنة |
| `credit` | تطبيق سياسات حدود الائتمان (بالاعتماد على مراجع موثوقة دون امتلاك الرصيد الرسمي) |
| `integration` | محول التكامل (`Sales Integration Adapter`)، Outbox، إعادة المحاولة، وتتبع المراجع المحاسبية |
| `audit` | سجل تدقيق غير قابل للتعديل (`append-only`) للعمليات الحساسة |
| `security` | المصادقة، RBAC، وفصل المهام (`SoD`) وعزل `tenant_id` / `company_id` |

---

## 3. دورة حياة العمليات (State Machines)

### 3.1 أبعاد حالة أمر البيع (Order Lifecycle Dimensions)

بدل دمج كل الحالات في حقل واحد، يُفصل أمر البيع إلى أربعة أبعاد مستقلة:

| البعد | الحالات |
| :--- | :--- |
| **Order Status** | `Draft`, `Pending`, `Confirmed`, `Cancelled`, `Closed` |
| **Fulfillment Status** | `Not Started`, `Partial`, `Complete` |
| **Invoicing Status** | `Not Invoiced`, `Partial`, `Complete` |
| **Payment Status** | `Unpaid`, `Partial`, `Paid`, `Overpaid` |

وتُدعم سياسات الفوترة القياسية (مستلهمة من Odoo / O2C):

- **Invoice what is ordered:** الفوترة مسموحة بمجرد اعتماد الكمية.
- **Invoice what is delivered:** الفوترة محصورة بالكمية المسلمة فعليًا فقط.

### 3.2 دورة حياة الفاتورة التجارية وحالاتها المحاسبية

- **الحالة التجارية للفاتورة:** `Draft` ← `Approved` ← `Posted` / `Cancelled` / `Credited`
- **قاعدة عدم التعديل:** أي فاتورة أُرسلت إلى `accountant_integration` لا تُحذف ولا تُعدّل مباشرة؛ التصحيح يتم عبر إشعار دائن (`sales.credit_note.issued`) أو إشعار مدين (`sales.debit_note.issued`).

---

## 4. التكامل الفعلي مع `accountant_integration`

تمت مطابقة هذا القسم مع الكود الفعلي في `accountant_integration` (`internal/sectors/sales.go`, `internal/ingestion/service.go`, `internal/normalization/financial.go`, `internal/contracts/`).

### 4.1 نقاط الاتصال المعتمدة (HTTP Endpoints)

- **إرسال الأحداث:** `POST /v1/inbound/{connector}/events` (حيث `{connector}` هو `sales`)
- **الاستعلام عن حالة الحدث:** `GET /v1/inbound/{connector}/events/{event_id}`

### 4.2 الأحداث المسجلة حاليًا لقطاع `sales` في `accountant_integration`

وفق `internal/sectors/sales.go`، المعرف الفعلي للنظام المصدر هو `SourceSystem: "sales"`، والأحداث المدعومة حاليًا هي:

| `event_type` | `document_type` | `UFISOutcome` | السياسة والشروط |
| :--- | :--- | :--- | :--- |
| `sales.order.confirmed` | `sales_order` | `NO_FINANCIAL_IMPACT` | يتطلب: `lines`, `document`, `customer`؛ يمنع: `supplier` |
| `sales.delivery.completed` | `sales_delivery` | `MULTIPLE_DERIVATIONS` | `ATOMIC`؛ يتطلب: `lines`, `document`, `customer`؛ يمنع: `supplier` |
| `sales.invoice.posted` | `sales_invoice` | `MULTIPLE_DERIVATIONS` | `ATOMIC`؛ يتطلب: `lines`, `document`, `customer`؛ يمنع: `supplier` |
| `sales.credit_note.issued` | `sales_credit_note` | `MULTIPLE_DERIVATIONS` | `ATOMIC`, `ReversalPolicy: REVERSE`؛ يتطلب: `lines`, `document`, `customer` |
| `sales.debit_note.issued` | `sales_debit_note` | `MULTIPLE_DERIVATIONS` | `ATOMIC`؛ يتطلب: `lines`, `document`, `customer`؛ يمنع: `supplier` |
| `sales.advance.received` | `sales_advance` | `MULTIPLE_DERIVATIONS` | `ATOMIC`؛ لا يتطلب `lines`؛ يتطلب: `document`, `customer`, `positive_total` |

> [!IMPORTANT]
> **حالة التنفيذ الحالية:** يعترف ACL حاليًا بأحداث التحصيل `CustomerPaymentRecorded` ورده `SalesRefundIssued`/`RefundIssued` ويترجمها إلى `sales.payment.received` و`sales.refund.issued`. لم يسبق وجود هذين الحدثين كأحداث رسمية في هذا الجزء من المواصفة، لذا يتطلب توافق بيئة المحاسبة الاحتفاظ بالمناظر المكافئة.
>
> يبقى `sales.adjustment.posted` غير منفذ في ACL ولا يجوز إرسال نوع داخلي مكافئ له حتى تُضيف ترجمة صريحة وتعتمدها الوثيقة والعقد الخارجي.

### 4.3 عقد الإدخال على السلك (`inboundWireEvent`)

وفق `internal/ingestion/service.go`:

```json
{
  "event_type": "sales.invoice.posted",
  "schema_version": "1.0",
  "tenant_id": "tenant_01",
  "company_id": "11111111-1111-1111-1111-111111111111",
  "ledger_id": "ledger_main",
  "source_event_id": "evt_sales_inv_10025_v1",
  "idempotency_key": "sales:tenant_01:11111111-1111-1111-1111-111111111111:sales_invoice:inv_10025:v1",
  "ordering_key": "tenant_01:11111111-1111-1111-1111-111111111111:sales:inv_10025",
  "occurred_at": "2026-12-07T14:30:00Z",
  "effective_at": "2026-12-07T14:30:00Z",
  "payload": {
    "currency": "YER",
    "customer_ref": "cust_100",
    "document_id": "SI-2026-00125",
    "order_id": "SO-2026-00088",
    "lines": [
      {
        "line_id": "line_1",
        "item_ref": "prod_200",
        "description": "Item A",
        "quantity": "2",
        "unit": "PCS",
        "unit_price": "15000",
        "net_amount": "30000"
      }
    ],
    "taxes": [
      {
        "tax_code": "VAT_STANDARD",
        "rate": "0",
        "amount": "0"
      }
    ],
    "discounts": [],
    "totals": {
      "subtotal": "30000",
      "discount": "0",
      "tax": "0",
      "total": "30000"
    }
  }
}
```

#### ضوابط الحقول الحرجة

1. `company_id`: يجب أن يكون **UUID صالحًا** (يُرفض الطلب بدونه).
2. الأرقام المالية (`quantity`, `unit_price`, `net_amount`, `rate`, `amount`, `subtotal`, `discount`, `tax`, `total`): تُرسل كنصوص عشرية دقيقة متوافقة مع `shopspring/decimal`؛ **يُمنع استخدام `float`**.
3. `supplier_ref`: **محظور** في جميع أحداث `sales` (`ProhibitSupplier: true`).
4. `original_invoice_id`: يُمرر في حالة `sales.credit_note.issued` لربط الإشعار الدائن بالفاتورة الأصلية.
5. `idempotency_key`: يمكن إرساله في الجسم أو الترويسة، وفي حال وجودهما معًا يجب أن يتطابقا.

### 4.4 تنبيه حرج: نطاق `ordering_key`

في الكود الحالي لـ `accountant_integration` (`internal/persistence/postgres/ingestion/lifecycle_store.go`):

- فحص ترتيب الأحداث يعتمد على `WHERE prior.ordering_key = q.ordering_key` **دون تقييده بـ `tenant_id` أو `company_id` أو `source_system`**.
- **الإجراء الإلزامي:**
  1. في `sales_backend`: توليد `ordering_key` مركبًا ومعزولًا دائمًا بالصيغة:  
     `{tenant_id}:{company_id}:sales:{aggregate_id}` (مع الالتزام بالحد الأقصى للطول في `ingestion`).
  2. في `accountant_integration`: جدولة تعديل استعلام `lifecycle_store.go` ليقيّد `ordering_key` بحدود `tenant_id`, `company_id`, و`source_system`.

### 4.5 حالات الترحيل المتوقعة (`EventStatus`)

وفق `internal/contracts/envelope.go`، يجب أن يدعم جدول `accounting_references` في `sales_backend` جميع الحالات الفعلية الصادرة عن `accountant_integration`:

| الحالة في `accountant_integration` | المعنى في `sales_backend` | الإجراء |
| :--- | :--- | :--- |
| `RECEIVED` / `ACCEPTED` / `QUEUED` / `PROCESSING` / `SUBMITTED` | قيد المعالجة في التكامل | استمرار المتابعة (Polling / Webhook)؛ لا يُعد مرحلًا |
| `POSTED` | ترحيل محاسبي مؤكد في المحرك | تثبيت مرجع الترحيل ومنع أي تعديل مباشر |
| `NO_FINANCIAL_IMPACT` | حدث تشغيلي بلا قيد مالي (مثل `sales.order.confirmed`) | إغلاق دورة الحدث بنجاح |
| `PARTIALLY_POSTED` | ترحيل جزئي لمجموعة اشتقاقات | إبقاء الحالة غير نهائية ومتابعة الاستكمال |
| `RETRY_WAIT` | فشل مؤقت قيد إعادة المحاولة | الانتظار والمتابعة |
| `REJECTED` / `ENGINE_REJECTED` | رفض من التحقق أو المحرك | إظهار سبب الرفض للمعالجة الإدارية (`Mapping` / بيانات) |
| `RECONCILIATION_REQUIRED` / `TERMINAL_FAILED` | حالة حرجة أو مجهولة النتيجة | إيقاف إعادة الإرسال الأعمى وتفعيل مسار المصالحة |

---

## 5. تصميم قاعدة البيانات في `sales_backend` (PostgreSQL)

### المجموعات الأساسية

- **Customers:** `customers`, `customer_addresses`, `customer_contacts`
- **Catalog & Pricing:** `products`, `product_categories`, `units_of_measure`, `price_lists`, `price_list_items`, `discount_rules`
- **Sales Cycle:** `quotations`, `quotation_lines`, `sales_orders`, `sales_order_lines`, `order_approvals`
- **Fulfillment & Returns:** `deliveries`, `delivery_lines`, `sales_returns`, `sales_return_lines`
- **Financial Documents:** `sales_invoices`, `sales_invoice_lines`, `credit_notes`, `debit_notes`, `payments`, `payment_allocations`, `refunds`
- **Integration & Audit:** `integration_outbox`, `integration_attempts`, `accounting_references`, `audit_logs`, `document_state_transitions`

### جداول التكامل الأساسية

- `integration_outbox`: يخزن `event_id`, `source_event_id`, `event_type`, `schema_version`, `tenant_id`, `company_id`, `idempotency_key`, `ordering_key`, `payload` (`jsonb`), `status`, `attempt_count`, `next_attempt_at`, `created_at`, `published_at`.
- `accounting_references`: يخزن `source_document_type`, `source_document_id`, `accountant_event_id`, `accounting_status`, `posting_reference`, `last_sync_at`, `last_error_code`, `last_error_message`.

---

## 6. خارطة التنفيذ والاختبارات

> **مصدر الحقيقة لتسلسل التنفيذ (SSOT):** يُعتمد [IMPLEMENTATION_PLAN_V1.md](./IMPLEMENTATION_PLAN_V1.md) بوصفه المرجع الرسمي الوحيد لتسلسل مراحل التنفيذ (`P0` – `P6`) ومعايير الإنجاز، ولا تُكرر جداول المراحل هنا منعًا للتضارب.

### اختبارات القبول الحرجة (Acceptance Scenarios)

1. اعتماد فاتورة أثناء توقف `accountant_integration` ← تُحفظ الفاتورة ويبقى الحدث في `integration_outbox` ويُرحل عند عودة الخدمة.
2. إعادة إرسال نفس الحدث ← يُقبل دون تكرار القيد بفضل `idempotency_key` الموحد.
3. محاولة إرسال `supplier_ref` في حدث مبيعات ← يُرفض قبل الإرسال أو في بوابة التطبيع.
4. عدم تطابق مجموع السطور والضرائب والخصومات مع `totals.total` ← يُرفض المستند.
5. فوترة 50 وحدة بينما المسلم 40 في سياسة `Invoice what is delivered` ← يُرفض الطلب.
6. تعديل فاتورة حالتها `commercial_status = COMMERCIAL_POSTED` (أو `accounting_status = POSTED`) ← يُمنع التعديل المباشر ويُفرض مسار `sales.credit_note.issued`.
