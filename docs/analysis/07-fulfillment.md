# التحليل الاستراتيجي والتكتيكي لوحدة `fulfillment`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/fulfillment`  
> **التصنيف الاستراتيجي:** Core Domain  
> **المعمارية الداخلية:** Hexagonal Architecture + Tactical DDD

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)

تمثل وحدة `fulfillment` تنفيذ وتسليم البضائع أو الخدمات المطلوبة في أمر البيع، سواء دفعة واحدة أو على دفعات جزئية.

- **داخل الحدود:** تسجيل مستندات التسليم (`deliveries`, `delivery_lines`)، حساب الكميات المسلمة والمتبقية لكل سطر طلب، وتحديد الكميات المؤهلة للفوترة عندما تكون السياسة `Invoice what is delivered`.
- **خارج الحدود (Out of Scope):** إدارة المستودعات والمواقع المخزنية التفصيلية (تُربط لاحقًا في المرحلة 5)، وإصدار الفواتير المالية (ملكية `invoicing`).

### 1.2 اللغة المشتركة (Ubiquitous Language)

| المصطلح | المعنى الدقيق داخل سياق `fulfillment` |
| :--- | :--- |
| **Delivery** | حدث تنفيذ فعلي لتسليم كمية محددة من سطور أمر بيع مؤكد |
| **Partial Delivery** | تسليم جزء من الكمية المطلوبة (مثل 40 من 50) مع إبقاء الباقي مفتوحًا |
| **Deliverable Quantity** | الكمية المتبقية القابلة للتسليم: `OrderedQty - Sum(DeliveredQty)` |

### 1.3 خريطة السياق (Context Mapping)

- **مع `orders`:** علاقة **Customer-Supplier**؛ تقرأ `fulfillment` سطور الطلب المؤكد من `OrderReadContract`.
- **مع `invoicing` و`returns`:** توفر واجهة استعلام للكميات المسلمة (`GetDeliverableQuantities` / `GetDeliveredByOrder`).
- **مع `integration`:** تنشر `DeliveryCompleted` (عند اكتمال مستند تسليم محدد) لتستمع له `integration` وترسله كـ `sales.delivery.completed`.
- **مع `orders` (التحديث العكسي):** تنشر `DeliveryRecorded` (عند أي تسليم جزئي أو كلي) و`OrderFulfillmentCompleted` (عند اكتمال تسليم جميع سطور أمر البيع) لتحديث `FulfillmentStatus` في `orders`.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal Architecture + Tactical DDD**:

- `fulfillment/internal/domain/`: `Delivery` Aggregate Root، `DeliveryLine` Entity، وقاعدة منع التسليم الزائد.
- `fulfillment/internal/application/`: `RecordDelivery`, `GetDeliveredSummary`.
- `fulfillment/internal/adapters/postgres/`: استخدام أقفال صفوف أو عزل مناسب عند تسجيل تسليمين متزامنين لنفس الطلب.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)

1. **عدم تجاوز المطلوب:** لكل سطر طلب، يجب أن يتحقق دائمًا `sum(delivered_quantity) <= ordered_quantity`.
2. **أثر التزامن:** يجب حماية حساب الكمية المتبقية بأقفال معاملات (`SELECT ... FOR UPDATE`) لمنع تسليم نفس الكمية مرتين بالتوازي.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)

| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-FUL-01** | لا يُسمح بتسجيل تسليم لأمر بيع ليست حالته `Confirmed` (مثل `Draft`, `Pending`, `Cancelled`, `Closed`) | رفض التسليم (`ErrOrderNotConfirmed`) |
| **BR-FUL-02** | يجب أن تكون كمية التسليم لكل سطر أكبر من الصفر (`> 0`) وألا تتجاوز الكمية المتبقية للتسليم | رفض التسليم (`ErrOverDeliveryNotAllowed`) |
| **BR-FUL-03** | يُسمح بالتسليم الجزئي على دفعات متعددة؛ كل دفعة تنشر `DeliveryRecorded` لتحديث `FulfillmentStatus` إلى `Partial`، وعند اكتمال مستند التسليم يُنشر `DeliveryCompleted` للمحاسبة، وعند اكتمال جميع سطور الطلب يُنشر `OrderFulfillmentCompleted` | فصل دلالة اكتمال المستند عن اكتمال الطلب |
| **BR-FUL-04** | الأصناف من نوع `SERVICE` تتبع سياسة تسليم الخدمة (إنجاز/تأكيد تنفيذ) ولا تُمنع لعدم وجود شحنة مادية | تطبيق مسار التسليم المناسب لنوع الصنف |
| **BR-FUL-05** | لا يُسمح بتعديل أو حذف سجل تسليم مؤكد بعد إصدار فاتورة مرتبطة به؛ أي تراجع يتم عبر عملية مرتجع في `returns` | منع الحذف/التعديل المباشر |

---

## 4. الضوابط التسعة (Modular Monolith Controls)

| الضابط | التطبيق في `fulfillment` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/fulfillment/doc.go` |
| **2. Encapsulation** | `internal/modules/fulfillment/internal/{domain,application,adapters}` |
| **3. Public APIs** | `RecordDelivery`, `GetDeliveredSummaryByOrder`, `GetDeliverySnapshot` |
| **4. Dependency Rules** | تعتمد على `orders`, `security`, `audit` |
| **5. Acyclic Dependencies** | لا تعتمد على `invoicing`, `returns`, `integration` |
| **6. Data Ownership** | `deliveries`, `delivery_lines` |
| **7. Integration Contracts** | `DeliveryRecorded` & `OrderFulfillmentCompleted` (داخلي لـ `orders`)؛ `DeliveryCompleted` ← `sales.delivery.completed` في `accountant_integration` |
| **8. Module Testing** | اختبارات التسليم الجزئي (40 من 50 ثم 10) + اختبارات التزامن |
| **9. Architecture Tests** | منع استيراد `invoicing`, `payments`, `integration` |
