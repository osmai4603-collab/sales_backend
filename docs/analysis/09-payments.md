# التحليل الاستراتيجي والتكتيكي لوحدة `payments`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/payments`  
> **التصنيف الاستراتيجي:** Core Financial Commercial Subdomain  
> **المعمارية الداخلية:** Hexagonal Architecture + Tactical DDD

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
تدير وحدة `payments` التحصيل الأولي من العملاء، الدفعات المقدمة، تخصيص المبالغ على الفواتير المفتوحة، ورد المبالغ (`refunds`).
- **داخل الحدود:** تسجيل واقعة القبض (`payments`)، الدفعات المقدمة (`customer_advance`)، توزيع الدفعة على فاتورة أو أكثر (`payment_allocations`)، ورد المبالغ.
- **خارج الحدود (Out of Scope):** تسوية كشوف الحساب البنكية الرسمية أو إقفال حساب الذمم المدينة في الأستاذ العام (تتم محاسبيًا في المحرك المحاسبي).

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `payments` |
| :--- | :--- |
| **Customer Payment** | تحصيل مبلغ من عميل مقابل فاتورة أو أكثر |
| **Customer Advance** | دفعة مقدمة مستلمة من عميل قبل إصدار الفاتورة (`sales.advance.received`) |
| **Payment Allocation** | ربط جزء أو كل مبلغ الدفعة بفاتورة تجارية محددة |
| **Refund** | رد مبلغ نقدي/بنكي للعميل مقابل إشعار دائن أو رصيد زائد |

### 1.3 خريطة السياق (Context Mapping)
- **مع `customers` و`invoicing`:** مستهلكة للتحقق من العميل والرصيد المفتوح على الفاتورة.
- **مع `integration`:** تنشر `AdvanceReceived` (مطابق لـ `sales.advance.received`)؛ وتنشر `CustomerPaymentRecorded` و`SalesRefundIssued` (تتطلب إضافتهما في `accountant_integration/internal/sectors/sales.go`).

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal Architecture + Tactical DDD**:
- `payments/internal/domain/`: `Payment` Aggregate Root، `PaymentAllocation` Entity، `AllocationPolicy`.
- `payments/internal/application/`: `RecordPayment`, `RecordAdvance`, `AllocatePayment`, `RecordRefund`.
- `payments/internal/adapters/postgres/`: حفظ الدفعات والتخصيصات مع مفتاح منع التكرار (`idempotency_key`).

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **منع مضاعفة التحصيل:** كل عملية قبض تحمل `idempotency_key` فريدًا؛ تكرار الطلب لا ينشئ تحصيلًا ثانيًا.
2. **قيمة موجبة:** كل دفعة أو دفعة مقدمة (`sales.advance.received`) يجب أن يكون إجماليها موجبًا (`> 0`).

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-PAY-01** | لا يُسمح بتخصيص دفعة على فاتورة ليست حالتها `Posted` أو لا تخص نفس العميل والعملة والشركة | رفض التخصيص (`ErrInvalidAllocationTarget`) |
| **BR-PAY-02** | لا يجوز أن يتجاوز مجموع التخصيصات على فاتورة صافي الرصيد المفتوح عليها إلا إذا كانت سياسة الشركة تسمح بترحيل الفائض كدفعة مقدمة | رفض التجاوز أو تحويله إلى `Advance` حسب السياسة |
| **BR-PAY-03** | يجب ألا يتجاوز مجموع تخصيصات الدفعة الواحدة المبلغ الإجمالي المستلم فيها | رفض التخصيص (`ErrExceedsPaymentAmount`) |
| **BR-PAY-04** | الدفعة المقدمة (`sales.advance.received`) تُحفظ دون ربط إلزامي بفاتورة وقت الاستلام، وتُخصم لاحقًا عند صدور الفواتير | السماح بالتخصيص اللاحق مع حفظ التتبع |
| **BR-PAY-05** | لا يُسمح برد مبلغ (`Refund`) يتجاوز الرصيد القابل للاسترداد (من إشعار دائن معتمد أو دفعة مقدمة غير مخصصة) | رفض الرد (`ErrExceedsRefundableBalance`) |
| **BR-PAY-06** | تسجيل التحصيل في `payments` لا يعني إغلاق الحساب المحاسبي الرسمي؛ يبقى الترحيل عبر `integration` | تحديث `PaymentStatus` تجاريًا فقط |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `payments` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/payments/doc.go` |
| **2. Encapsulation** | `internal/modules/payments/internal/{domain,application,adapters}` |
| **3. Public APIs** | `RecordPayment`, `RecordAdvance`, `AllocatePayment`, `RecordRefund`, `GetPaymentStatus` |
| **4. Dependency Rules** | تعتمد على `customers`, `invoicing`, `security`, `audit` |
| **5. Acyclic Dependencies** | لا تعتمد على `orders`, `fulfillment`, `returns`, `integration` |
| **6. Data Ownership** | `payments`, `payment_allocations`, `refunds` |
| **7. Integration Contracts** | `AdvanceReceived` (`sales.advance.received`) + (فجوة: تسجيل `customer_payment` و`sales_refund` في `accountant_integration`) |
| **8. Module Testing** | اختبارات التخصيص الجزئي، التخصيص المتزامن، ومنع تكرار التحصيل |
| **9. Architecture Tests** | منع استيراد `integration`, `orders`, `returns` |
