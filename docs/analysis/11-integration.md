# التحليل الاستراتيجي والتكتيكي لوحدة `integration`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

## حالة تنفيذ مواءمة العقد

الترجمة المنفذة حاليًا في `acl.go` تشمل `AdvanceReceived`، `CustomerPaymentRecorded`، `SalesRefundIssued`/`RefundIssued`، `CreditNoteIssued`، و`DebitNoteIssued` بالإضافة إلى أوامر التسليم والفواتير. لا يترجم ACL حاليًا حدثًا باسم `sales.adjustment.posted`؛ وبقاء هذا الاسم في مستندات قديمة لا يثبت وجوده في الكود.

> **المسار المقترح في Go:** `internal/modules/integration`  
> **التصنيف الاستراتيجي:** Integration / Anti-Corruption Layer (ACL) Subdomain  
> **المعمارية الداخلية:** Hexagonal Architecture + ACL + Transactional Outbox

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
تمثل وحدة `integration` الجدار العازل (Anti-Corruption Layer) بين قطاع المبيعات (`sales_backend`) والقطاع المحاسبي (`accountant_integration`)، وتضمن موثوقية التسليم ومنع التكرار والمصالحة دون تسريب عقود المحاسبة إلى داخل منطق المبيعات.
- **داخل الحدود:** ترجمة أحداث المبيعات إلى `inboundWireEvent` و`financialPayload`، حفظ الأحداث في `integration_outbox` داخل نفس معاملة المجال، الإرسال عبر `cmd/worker` مع Retry/Backoff/DLQ، استطلاع حالات الترحيل، وإدارة `accounting_references` والمصالحة.
- **خارج الحدود (Out of Scope):** اتخاذ قرارات تجارية (كاعتماد فاتورة أو احتساب خصم) أو إنشاء قيود محاسبية داخلية.

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `integration` |
| :--- | :--- |
| **Transactional Outbox** | سجل أحداث يُحفظ في نفس معاملة قاعدة البيانات مع المستند التجاري لضمان عدم فقدان الحدث |
| **ACL Mapper** | المحول الذي يترجم `InvoiceCommercialPosted` الداخلي إلى `sales.invoice.posted` بصيغة `accountant_integration` |
| **Ordering Key** | مفتاح ترتيب معزول بالصيغة `{tenant_id}:{company_id}:sales:{aggregate_id}` |
| **Accounting Reference** | السجل المحلي الذي يتتبع `accountant_event_id` وحالة `EventStatus` (`POSTED`, `PARTIALLY_POSTED`, `RECONCILIATION_REQUIRED`, إلخ) |

### 1.3 خريطة السياق (Context Mapping)
- **مع الوحدات التجارية (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`):** علاقة **Customer / Downstream Subscriber**؛ تستمع `integration` لأحداثها.
- **مع `accountant_integration`:** علاقة **Anti-Corruption Layer (ACL) + Conformist to Published Wire Contract** (`POST /v1/inbound/sales/events` و`GET /v1/inbound/sales/events/{event_id}`).

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal + ACL + Outbox**:
- `integration/internal/acl/`: محولات نقية تحوّل أحداث المبيعات إلى JSON متوافق مع `accountant_integration/internal/ingestion/service.go` و`normalization/financial.go`.
- `integration/internal/outbox/`: إدارة `integration_outbox` و`integration_attempts` مع `FOR UPDATE SKIP LOCKED`.
- `integration/internal/client/`: عميل HTTP موثوق للتواصل مع `accountant_integration`.
- `integration/internal/reconciler/`: معالجة الحالات المجهولة (`RECONCILIATION_REQUIRED`, `PARTIALLY_POSTED`, انقطاع الرد بعد الترحيل).

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **ثلاث طبقات لمنع التكرار:** `source_event_id` فريد + `idempotency_key` مركب للمستند وإصداره + التحقق قبل إعادة الإرسال في الحالات المجهولة.
2. **الحفظ الذري (Transactional Outbox):** لا يُسجل حدث التكامل إلا ضمن نفس معاملة قاعدة البيانات التي تحفظ المستند التجاري.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-INT-01** | منع إرسال `supplier_ref` في أي حمولة صادرة من `sales` لتوافق قاعدة `ProhibitSupplier: true` | رفض البناء في ACL قبل الإدخال في Outbox |
| **BR-INT-02** | التحقق من أن `company_id` بصيغة `UUID` صالحة وأن `occurred_at` و`effective_at` غير صفريين | رفض الحدث محليًا قبل الإرسال |
| **BR-INT-03** | عزل `ordering_key` دائمًا بالصيغة `{tenant_id}:{company_id}:sales:{aggregate_id}` | منع تداخل الطوابير بين الشركات والقطاعات |
| **BR-INT-04** | في حالة الأخطاء القابلة لإعادة المحاولة (`Timeout`, `503`, `Network Failure`)، تُطبق إعادة المحاولة مع Backoff، ثم نقل الحدث إلى DLQ بعد استنفاد المحاولات | جدولة إعادة المحاولة تلقائيًا |
| **BR-INT-05** | في حالة الأخطاء الدلالية (`REJECTED`, `ENGINE_REJECTED`, `Invalid Mapping`)، تتوقف إعادة المحاولة التلقائية ويُفتح تنبيه معالجة | إيقاف Retry وإظهار سبب الرفض |
| **BR-INT-06** | في حالة `RECONCILIATION_REQUIRED` أو انقطاع الرد بعد الإرسال، يُمنع إعادة الإرسال الأعمى ويجب الاستعلام عبر `GET /v1/inbound/sales/events/{event_id}` أولًا | تفعيل مسار المصالحة بدل التكرار |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `integration` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/integration/doc.go` |
| **2. Encapsulation** | `internal/modules/integration/internal/{acl,outbox,client,reconciler}` |
| **3. Public APIs** | `EnqueueWithinTx`, `GetAccountingReference`, `TriggerReconciliation` |
| **4. Dependency Rules** | تستمع لأحداث الوحدات التجارية فقط؛ لا تستورد تفاصيلها الداخلية |
| **5. Acyclic Dependencies** | Sink Module؛ **يُمنع منعًا باتًا** أن تستوردها أي وحدة تجارية |
| **6. Data Ownership** | `integration_outbox`, `integration_attempts`, `accounting_references` |
| **7. Integration Contracts** | العقد الفعلي لـ `accountant_integration` (`sales` connector v1.0) |
| **8. Module Testing** | اختبارات Contract Tests + محاكاة انقطاع المحاسبة + ضياع الرد + تكرار الحدث |
| **9. Architecture Tests** | التحقق من أن أي وحدة تجارية لا تستورد `integration` |
