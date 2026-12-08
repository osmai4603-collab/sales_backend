# التحليل الاستراتيجي والتكتيكي لوحدة `orders`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/orders`  
> **التصنيف الاستراتيجي:** Core Domain (قلب دورة المبيعات التجارية)  
> **المعمارية الداخلية:** Hexagonal Architecture + Full Tactical DDD

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
تمثل وحدة `orders` قلب الالتزام التجاري بين المنشأة والعميل، وتدير دورة حياة أمر البيع منذ إنشائه حتى اعتماده وإغلاقه.
- **داخل الحدود:** إنشاء أمر البيع (مباشرة أو من عرض سعر)، تثبيت الأسعار وشروط الفوترة (`Ordered` vs `Delivered`)، مسار الموافقات (`order_approvals`)، وتتبع الأبعاد الأربعة لحالة الطلب.
- **خارج الحدود (Out of Scope):** تنفيذ التسليم الفعلي (ملكية `fulfillment`)، إصدار الفواتير التجارية (ملكية `invoicing`)، تسجيل التحصيلات (ملكية `payments`)، والاعتراف المحاسبي بالإيراد (ملكية `accountant_integration`).

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `orders` |
| :--- | :--- |
| **Sales Order** | التزام تجاري معتمد يحدد الأصناف، الكميات، الأسعار المثبتة، وسياسة الفوترة |
| **Invoicing Policy** | قاعدة العمل المطبقة على الطلب: `Invoice what is ordered` أو `Invoice what is delivered` |
| **Order Dimensions** | فصل الحالة إلى 4 أبعاد مستقلة: `OrderStatus`, `FulfillmentStatus`, `InvoicingStatus`, `PaymentStatus` |
| **Approval Gate** | نقطة توقف (`Pending`) عند تجاوز صلاحيات الخصم أو سقف الائتمان |

### 1.3 خريطة السياق (Context Mapping)
- **مع `customers`, `catalog`, `pricing`, `credit`, `quotations`:** مستهلكة عبر الواجهات العامة لتجميع بيانات الطلب وتقييم الائتمان والخصومات.
- **مع `fulfillment` و`invoicing`:** علاقة **Upstream (OHS)**؛ تقرأ تلك الوحدات لقطة الطلب المعتمدة، بينما تتحدث حالة `FulfillmentStatus` و`InvoicingStatus` داخل `orders` عبر الاستماع لأحداثهما دون استيراد متبادل.
- **مع `integration`:** تنشر `OrderConfirmed` لتستمع له `integration` وترسله كـ `sales.order.confirmed` (`NO_FINANCIAL_IMPACT`).

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal Architecture + Full Tactical DDD**:
- `orders/internal/domain/`:
  - **Aggregate Root:** `SalesOrder` (يحمي ثوابت السطور، الأسعار المثبتة، والانتقالات).
  - **Entities:** `OrderLine`, `OrderApproval`.
  - **Value Objects:** `OrderStatus`, `FulfillmentStatus`, `InvoicingStatus`, `PaymentStatus`, `InvoicingPolicy`.
  - **Domain Events:** `OrderCreated`, `OrderPendingApproval`, `OrderConfirmed`, `OrderCancelled`, `OrderClosed`.
- `orders/internal/application/`: `CreateOrder`, `SubmitForApproval`, `ApproveOrder`, `ConfirmOrder`, `CancelOrder`, وEvent Listeners لتحديث الأبعاد الفرعية.
- `orders/internal/adapters/`: `postgres` (مع Optimistic Locking via `version`) و`http`.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **آلة الحالات التجارية (`OrderStatus`):** `Draft` ← `Pending` (عند الحاجة لموافقة) ← `Confirmed` ← `Closed` (أو `Cancelled` قبل التنفيذ).
2. **حماية التزامن:** تحديث الطلب يعتمد على `version` (Optimistic Concurrency Control) لمنع التعارض عند الاعتماد المتزامن.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-ORD-01** | لا يُعتمد أمر بيع دون سطر واحد على الأقل وبكميات موجبة (`> 0`) وبسعر غير سالب | رفض التأكيد (`ErrEmptyOrInvalidOrder`) |
| **BR-ORD-02** | عند الانتقال إلى `Confirmed`، تُثبّت الأسعار والخصومات والضرائب وسياسة الفوترة (`Ordered` أو `Delivered`) ولا تتأثر بأي تغيير لاحق في قوائم الأسعار | تجميد Snapshot للسطور |
| **BR-ORD-03** | إذا أشار محرك `pricing` إلى تجاوز سقف الخصم أو أشار `credit` إلى تجاوز سقف الائتمان، يُمنع التأكيد المباشر ويتحول الطلب إلى `Pending` بانتظار `Sales Manager` | إيقاف التأكيد التلقائي وتسجيل طلب موافقة |
| **BR-ORD-04** | لا يُسمح لمندوب المبيعات (`Sales Representative`) بالموافقة على طلب تجاوز صلاحيته بنفسه (فصل المهام `SoD`) | رفض الموافقة (`ErrSegregationOfDuties`) |
| **BR-ORD-05** | يُمنع تعديل سطور الطلب أو أسعاره بعد `Confirmed`؛ أي تغيير يتطلب إلغاء الطلب (إن لم يبدأ تنفيذه) أو إجراء تعديل موثق | رفض التعديل المباشر |
| **BR-ORD-06** | يُمنع إلغاء أمر البيع إذا كانت `FulfillmentStatus != Not Started` أو `InvoicingStatus != Not Invoiced` أو `PaymentStatus != Unpaid` | رفض الإلغاء (`ErrOrderAlreadyInExecution`) |
| **BR-ORD-07** | لا يُغلق الطلب (`Closed`) تلقائيًا إلا عند اكتمال التسليم والفوترة والتحصيل (أو تسوية الرصيد وإلغاء المتبقي صراحةً) | إبقاء الطلب مفتوحًا حتى اكتمال الأبعاد |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `orders` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/orders/doc.go` |
| **2. Encapsulation** | `internal/modules/orders/internal/{domain,application,adapters}` |
| **3. Public APIs** | `OrderService` (Commands) + `OrderReadContract` (لـ `fulfillment` و`invoicing`) |
| **4. Dependency Rules** | تعتمد على `customers`, `catalog`, `pricing`, `credit`, `quotations`, `security`, `audit` |
| **5. Acyclic Dependencies** | لا تعتمد على `fulfillment`, `invoicing`, `payments`, `returns`, `integration` |
| **6. Data Ownership** | `sales_orders`, `sales_order_lines`, `order_approvals` |
| **7. Integration Contracts** | تنشر `OrderConfirmed` ← يطابق `sales.order.confirmed` في `accountant_integration` |
| **8. Module Testing** | اختبارات State Machine، الموافقات، وتزامن الاعتماد المتوازي |
| **9. Architecture Tests** | منع استيراد `pgx`/`http` في `domain/` ومنع استيراد الوحدات اللاحقة |
