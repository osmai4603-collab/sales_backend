# التحليل الاستراتيجي والتكتيكي لوحدة `returns`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/returns`  
> **التصنيف الاستراتيجي:** Core Domain  
> **المعمارية الداخلية:** Hexagonal Architecture + Tactical DDD

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
تدير وحدة `returns` دورة مرتجعات المبيعات كعملية تجارية مستقلة تمر بالطلب والاعتماد والفحص قبل أن ينتج عنها أثر مالي.
- **داخل الحدود:** طلب المرتجع (`sales_returns`, `sales_return_lines`)، التحقق من الأهلية والكمية القابلة للإرجاع، اعتماد المرتجع، وتسجيل نتيجة الفحص.
- **خارج الحدود (Out of Scope):** إصدار الإشعار الدائن نفسه (تفوّض فيه `invoicing` بعد اعتماد المرتجع) أو رد النقد (ملكية `payments`).

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `returns` |
| :--- | :--- |
| **Return Request** | طلب مبدئي من العميل لإرجاع كمية محددة من فاتورة أو تسليم سابق (بلا أثر مالي) |
| **Returnable Quantity** | الحد الأقصى القابل للإرجاع: `Delivered/InvoicedQty - Sum(PreviouslyReturnedQty)` |
| **Inspected Return** | مرتجع تم فحصه واعتماده وأصبح مؤهلًا لإطلاق إشعار دائن |

### 1.3 خريطة السياق (Context Mapping)
- **مع `orders`, `fulfillment`, `invoicing`:** مستهلكة للتحقق من الكميات المسلمة والمفوترة والمرجع الأصلي.
- **مع `invoicing` (تحديث لاحق):** عند اعتماد المرتجع واكتمال فحصه، تنشر `returns` حدث `ReturnApproved` لتنشئ `invoicing` إشعارًا دائنًا (`CreditNote`)؛ وبذلك تبقى الاعتمادية في اتجاه واحد فقط.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal Architecture + Tactical DDD**:
- `returns/internal/domain/`: `SalesReturn` Aggregate Root + State Machine (`Requested` ← `Approved` ← `Inspected` ← `Completed` / `Rejected`).
- `returns/internal/application/`: `RequestReturn`, `ApproveReturn`, `InspectAndCompleteReturn`.
- `returns/internal/adapters/postgres/`: حفظ طلبات المرتجعات وسطورها.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **منع تجاوز القابل للإرجاع:** لكل سطر، `sum(returned_quantity) <= deliverable_or_invoiced_quantity`.
2. **لا أثر مالي تلقائي عند الطلب:** `Return Request` لا ينتج عنه إشعار دائن أو قيد عكسي قبل الاعتماد والفحص.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-RET-01** | كل طلب مرتجع يجب أن يرتبط بمرجع فاتورة أصلية أو مستند تسليم مؤكد وبسبب إرجاع موثق | رفض الطلب (`ErrMissingReturnReference`) |
| **BR-RET-02** | لا يُسمح بإرجاع كمية أكبر من الكمية المسلمة/المفوترة مطروحًا منها المرتجعات السابقة لنفس السطر | رفض الطلب (`ErrExceedsReturnableQuantity`) |
| **BR-RET-03** | دورة الحالة إلزامية: `Requested` ← `Approved` ← `Inspected` ← `Completed` (أو `Rejected`) | منع القفز من `Requested` إلى `Completed` |
| **BR-RET-04** | فقط عند الوصول لحالة `Inspected` والموافقة على الأثر التجاري، يُنشر حدث `ReturnApproved` لإصدار `CreditNote` في `invoicing` | منع الإشعار الدائن المبكر |
| **BR-RET-05** | يجب أن تستخدم سطور المرتجع نفس الأسعار والضرائب المثبتة في المستند الأصلي عند احتساب قيمة الاسترجاع | ضمان تطابق الإشعار الدائن مع الفاتورة الأصلية |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `returns` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/returns/doc.go` |
| **2. Encapsulation** | `internal/modules/returns/internal/{domain,application,adapters}` |
| **3. Public APIs** | `RequestReturn`, `ApproveReturn`, `CompleteReturn`, `GetReturnSummary` |
| **4. Dependency Rules** | تعتمد على `orders`, `fulfillment`, `invoicing`, `security`, `audit` |
| **5. Acyclic Dependencies** | لا تعتمد على `payments` أو `integration`؛ وتبلغ `invoicing` عبر حدث فقط |
| **6. Data Ownership** | `sales_returns`, `sales_return_lines` |
| **7. Integration Contracts** | تنشر `ReturnApproved` (يُترجم لاحقًا عبر `invoicing` إلى `sales.credit_note.issued`) |
| **8. Module Testing** | اختبارات سقف الإرجاع ومنع المرتجع المكرر واشتراط الفحص قبل الإشعار الدائن |
| **9. Architecture Tests** | منع استيراد `integration` و`payments` |
