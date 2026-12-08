# التحليل الاستراتيجي والتكتيكي لوحدة `pricing`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/pricing`  
> **التصنيف الاستراتيجي:** Core / Rule-Heavy Subdomain  
> **المعمارية الداخلية:** Hexagonal Architecture + Selective DDD (Domain Services & Value Objects)

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
تمثل وحدة `pricing` محرك التسعير التجاري الذي يحدد السعر الصحيح والخصم والضريبة التجارية لأي سلة بنود قبل تثبيتها في العرض أو الطلب أو الفاتورة.
- **داخل الحدود:** قوائم الأسعار (`price_lists`) حسب العميل/العملة/الفترة الزمنية، قواعد الخصم، حساب السطور (`unit_price`, `discount`, `tax`, `net_amount`)، وسياسات التقريب العشري.
- **خارج الحدود (Out of Scope):** تثبيت الأسعار التاريخية للمستندات (يُحفظ كـ Snapshot في `quotations`, `orders`, `invoicing`)، وإقرار المعالجة الضريبية المحاسبية النهائية (تُترك للنظام المحاسبي عبر `tax_code`).

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `pricing` |
| :--- | :--- |
| **Price List** | قائمة أسعار محددة بعملة وفترة صلاحية وفئة عملاء |
| **Pricing Snapshot** | نتيجة حساب غير قابلة للتغيير (Immutable) تُسلَّم للمستند الطالب لتثبيتها |
| **Discount Rule** | قاعدة خصم آلية أو سقف خصم يدوي مسموح به حسب الدور |
| **Rounding Policy** | قاعدة التقريب العشري المعتمدة للعملة لمنع فروق الهللات/الكسور |

### 1.3 خريطة السياق (Context Mapping)
- **مع `catalog` و`customers`:** مستهلكة لبيانات الصنف وفئة العميل عبر الواجهات العامة.
- **مع `quotations`, `orders`, `invoicing`:** مزودة (`Supplier`) لحسابات التسعير؛ تضمن أن كل المستندات تحسب بنفس المحرك دون تكرار.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal Architecture + DDD Domain Services**:
- `pricing/internal/domain/`:
  - **Value Objects:** `Money`, `DecimalRate`, `LineQuote`, `PricingBreakdown`.
  - **Domain Service:** `PricingCalculator` (منطق نقي 100% يعتمد فقط على `shopspring/decimal`).
- `pricing/internal/application/`: حالات الاستخدام (`QuoteLines`, `ValidateManualDiscount`) وPort لـ `PriceListRepository`.
- `pricing/internal/adapters/postgres/`: جلب قوائم الأسعار وقواعد الخصم الفعالة.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **حظر `float`:** جميع الحسابات المالية تستخدم `shopspring/decimal` بدقة ثابتة.
2. **توازن الإجمالي:** يجب أن يتحقق دائمًا `subtotal - discount + tax == total` بعد التقريب.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-PRC-01** | ترتيب احتساب التسعير: السعر الأساسي من قائمة الأسعار الفعالة ← خصم السطر ← خصم المستند ← الضريبة على الوعاء الصافي | توحيد الحساب ومنع اختلاف الإجماليات |
| **BR-PRC-02** | لا يُسمح بسعر وحدة سالب أو خصم يتجاوز `100%` من قيمة السطر أو الإجمالي | رفض الطلب (`ErrInvalidPricingAmount`) |
| **BR-PRC-03** | إذا تطابقت أكثر من قائمة أسعار لنفس العميل والعملة والتاريخ، تُطبّق القائمة ذات الأولوية الأعلى أو المخصصة للعميل | تطبيق قاعدة حسم الأولوية الموثقة |
| **BR-PRC-04** | إذا تجاوز الخصم اليدوي السقف المصرح به لدور المستخدم، لا يُمنح الخصم تلقائيًا بل تُعاد إشارة `RequiresDiscountApproval = true` | إيقاف الاعتماد التلقائي وتحويل الطلب للموافقة |
| **BR-PRC-05** | تُطبّق سياسة التقريب المعتمدة للعملة على مستوى السطر والمجموع بحيث لا ينتج فرق تقريب غير مفسر | ضبط كسور التقريب قبل إرجاع `PricingBreakdown` |
| **BR-PRC-06** | تعديل أي قائمة أسعار أو قاعدة خصم لا يسري بأثر رجعي على أي عرض أو طلب أو فاتورة معتمدة | حفظ الأسعار كـ Snapshot في المستندات |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `pricing` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/pricing/doc.go` |
| **2. Encapsulation** | `internal/modules/pricing/internal/{domain,application,adapters}` |
| **3. Public APIs** | `PricingEngine`: `QuoteLines(ctx, PricingRequest) (PricingBreakdown, error)`, `ValidateManualDiscount(...)` |
| **4. Dependency Rules** | تعتمد فقط على `catalog`, `customers`, `security` |
| **5. Acyclic Dependencies** | لا تعتمد على `quotations`, `orders`, `invoicing` |
| **6. Data Ownership** | `price_lists`, `price_list_items`, `discount_rules` |
| **7. Integration Contracts** | عقود `PricingBreakdown` متوافقة هيكليًا مع حقول `Totals` و`Lines` في `accountant_integration` |
| **8. Module Testing** | اختبارات وحدة حتمية للعملات والتقريب والخصومات المركبة وتطابق الإجماليات |
| **9. Architecture Tests** | التأكد من خلو `pricing/internal/domain` من `pgx` و`net/http` |
