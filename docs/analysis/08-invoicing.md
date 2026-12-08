# التحليل الاستراتيجي والتكتيكي لوحدة `invoicing`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/invoicing`  
> **التصنيف الاستراتيجي:** Core Financial Commercial Subdomain  
> **المعمارية الداخلية:** Hexagonal Architecture + Full Tactical DDD

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)

تمثل وحدة `invoicing` السجل التجاري للفواتير والإشعارات الدائنة والمدينة، وهي النقطة التي تتحول فيها الواقعة التجارية إلى مستند مالي جاهز للترحيل المحاسبي.

- **داخل الحدود:** إنشاء الفاتورة التجارية، اعتمادها (`Approved` ← `Posted`)، تطبيق سياسة الفوترة (`Ordered` vs `Delivered`)، إصدار `CreditNote` و`DebitNote`، وحفظ التوازن الحسابي للسطور والضرائب والخصومات.
- **خارج الحدود (Out of Scope):** إنشاء القيود المحاسبية في الأستاذ العام (ملكية المحرك المحاسبي)، وتحصيل النقد (ملكية `payments`).

### 1.2 اللغة المشتركة (Ubiquitous Language)

| المصطلح | المعنى الدقيق داخل سياق `invoicing` |
| :--- | :--- |
| **Sales Invoice** | مستند مطالبة مالي تجاري غير قابل للتعديل بعد اعتماده وإرساله للمحاسبة |
| **Invoiceable Quantity** | الكمية المسموح بفوترتها: (الكمية المطلوبة أو المسلمة حسب السياسة) مطروحًا منها المفوتر سابقًا |
| **Credit Note** | مستند تصحيح/تخفيض مرتبط بفاتورة أصلية (`original_invoice_id`) |
| **Debit Note** | مستند زيادة مطالبة مالية تجاري |
| **Invoice Adjustment Line** | كمية من سطر فاتورة أصلي تُستخدم لتفصيل الإشعار الدائن/المدين والتحقق من إجماليه |
| `COMMERCIAL_POSTED` | قيمة ضمن `commercial_status` تعني اعتماد الفاتورة تجاريًا وجاهزيتها للنشر إلى `integration` — منفصلة تمامًا عن `accounting_status` (`PENDING`, `POSTED`, `PARTIALLY_POSTED`, `RECONCILIATION_REQUIRED`) |

### 1.3 خريطة السياق (Context Mapping)

- **مع `orders` و`fulfillment` و`pricing` و`customers`:** مستهلكة للتحقق من الكميات المسموح بفوترتها والأسعار المثبتة.
- **مع `payments` و`returns`:** مزودة لملخص الفاتورة والرصيد القابل للتحصيل أو الارتجاع.
- **مع `integration`:** تنشر `InvoiceCommercialPosted`, `CreditNoteIssued`, `DebitNoteIssued` في نفس معاملة الحفظ لتُدرج في Outbox عبر `UnitOfWork`.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal Architecture + Full Tactical DDD**:

- `invoicing/internal/domain/`:
  - **Aggregates:** `SalesInvoice`, `CreditNote`, `DebitNote`.
  - **Domain Service:** `InvoicingEligibilityPolicy` (حساب `InvoiceableQuantity` حسب سياسة الطلب).
  - **Value Objects:** `InvoiceTotals`, `InvoiceLine`, `DocumentNumber`.
- `invoicing/internal/application/`: `CreateInvoice`, `ApproveAndPostInvoice`, `IssueCreditNote`, `IssueDebitNote`.
- `invoicing/internal/adapters/postgres/`: حفظ المستند + إطلاق الحدث داخل نفس المعاملة ليلتقطه `integration`.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)

1. **عدم القابلية للتعديل (Immutability):** الفاتورة التي وصلت حالة `commercial_status = COMMERCIAL_POSTED` لا تُعدل ولا تُحذف؛ التصحيح يتم حصريًا عبر `CreditNote` أو `DebitNote`، بينما يُتتبع الترحيل المحاسبي في حقل مستقل `accounting_status`.
2. **توازن الحسابات:** لا تُعتمد فاتورة أو إشعار إلا إذا تطابق `subtotal - discount + tax == total` باستخدام `shopspring/decimal`.
3. **تفصيل الإشعار:** يجب أن يحتوي الإشعار الدائن/المدين على سطر واحد على الأقل مرتبط بسطر فاتورة أصلي، وأن تتطابق كمياته وإجمالياته مع بيانات المصدر.

تقبل واجهتا إنشاء الإشعار حقل `lines` بصيغة `[{ "invoice_line_id": "...", "quantity": "..." }]`. تُستخرج الأصناف والوحدات والأسعار والضرائب من الفاتورة الأصلية داخل المعاملة؛ ويجب أن يساوي `total` المرسل مجموع البنود المحسوب. تحفظ البنود في `credit_note_lines` أو `debit_note_lines`.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)

| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-INV-01** | لا تُصدر فاتورة بيع عادية دون سطر واحد على الأقل، وبكميات موجبة (`> 0`) | رفض الفاتورة (`ErrInvalidInvoiceLines`) |
| **BR-INV-02** | في سياسة `Invoice what is delivered`، يُمنع إصدار فاتورة بكمية تتجاوز `(المُسلّم فعليًا - المُفوتر سابقًا)` (مثال: تسليم 40 من 50 يمنع فوترة 50) | رفض الفاتورة (`ErrExceedsDeliveredQuantity`) |
| **BR-INV-03** | في سياسة `Invoice what is ordered`، يُمنع إصدار فاتورة بكمية تتجاوز `(المطلوب في الطلب - المُفوتر سابقًا)` | رفض الفاتورة (`ErrExceedsOrderedQuantity`) |
| **BR-INV-04** | لا يُسمح بإصدار `CreditNote` دون مرجع فاتورة أصلية (`original_invoice_id`) صالحة ومرتبطة بنفس العميل والشركة | رفض الإشعار الدائن (`ErrMissingOriginalInvoice`) |
| **BR-INV-05** | لا يجوز أن يتجاوز مجموع مبالغ الإشعارات الدائنة الصادرة على فاتورة صافي قيمة الفاتورة الأصلية | رفض الإشعار الدائن (`ErrCreditExceedsInvoice`) |
| **BR-INV-06** | تغيير قواعد الربط (`Mapping`) في المحاسبة بعد اعتماد الفاتورة لا يغيّر أثر الفاتورة السابقة بصمت | تثبيت Snapshot المستند عند `Posted` |
| **BR-INV-07** | لا يستطيع منشئ الفاتورة اعتمادها وترحيلها بنفسه إذا كانت سياسة `SoD` مفعلة | رفض الاعتماد (`ErrSegregationOfDuties`) |
| **BR-INV-08** | يجب أن ترتبط أسطر الإشعار الدائن/المدين بأسطر الفاتورة الأصلية، وأن يطابق مجموعها قيمة الإشعار؛ ولا تتجاوز الكمية الدائنة الكمية المفوترة | رفض الطلب (`ErrInvalidNoteLines` أو `ErrCreditExceedsInvoice`) |

---

## 4. الضوابط التسعة (Modular Monolith Controls)

| الضابط | التطبيق في `invoicing` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/invoicing/doc.go` |
| **2. Encapsulation** | `internal/modules/invoicing/internal/{domain,application,adapters}` |
| **3. Public APIs** | `CreateInvoice`, `ApproveAndPostInvoice`, `IssueCreditNote`, `IssueDebitNote`, `GetInvoiceSummary` |
| **4. Dependency Rules** | تعتمد على `orders`, `fulfillment`, `pricing`, `customers`, `security`, `audit` |
| **5. Acyclic Dependencies** | لا تعتمد على `payments`, `returns`, `integration` |
| **6. Data Ownership** | `sales_invoices`, `sales_invoice_lines`, `credit_notes`, `credit_note_lines`, `debit_notes`, `debit_note_lines` |
| **7. Integration Contracts** | `InvoiceCommercialPosted` (`sales.invoice.posted`), `CreditNoteIssued` (`sales.credit_note.issued`), `DebitNoteIssued` (`sales.debit_note.issued`) |
| **8. Module Testing** | اختبارات الفوترة الجزئية، رفض تجاوز المسلم، منع تعديل الفاتورة المرحلة، وتوازن الإجماليات |
| **9. Architecture Tests** | عزل `domain/` ومنع استيراد `integration` أو `payments` أو `returns` |
