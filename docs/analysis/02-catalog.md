# التحليل الاستراتيجي والتكتيكي لوحدة `catalog`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/catalog`  
> **التصنيف الاستراتيجي:** Supporting Subdomain  
> **المعمارية الداخلية:** Pragmatic Layered

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
تمثل وحدة `catalog` تعريف المنتجات والخدمات القابلة للبيع، ووحدات قياسها، وتصنيفها الضريبي التجاري.
- **داخل الحدود:** تعريف الصنف (`item_ref`, `sku`, `name`, `item_type`: سلعة/خدمة)، التصنيفات، وحدات القياس (`units_of_measure`) ومعاملات التحويل، ورمز الضريبة الافتراضي (`tax_code`).
- **خارج الحدود (Out of Scope):** تسعير الصنف في القوائم المختلفة (ملكية `pricing`)، وكميات المخزون المتوفرة فعليًا أو تكلفتها المحاسبية (ملكية المخزون/المحاسبة).

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `catalog` |
| :--- | :--- |
| **Catalog Item** | منتج مادي أو خدمة معرفة تجاريًا وقابلة للإدراج في سطور العروض والطلبات والفواتير |
| **Item Ref** | المعرف الثابت للصنف الذي يُمرر إلى `accountant_integration` في حقل `item_ref` |
| **Unit of Measure (UoM)** | وحدة القياس الأساسية أو التجارية للصنف (مثل `PCS`, `BOX`, `KG`) |
| **Sellable** | حالة الصنف التي تسمح ببيعه (`Active` وغير مؤرشف) |

### 1.3 خريطة السياق (Context Mapping)
- **مع `pricing`, `quotations`, `orders`:** علاقة **Open Host Service (OHS)** عبر `CatalogQuery` لجلب بيانات الأصناف والتحقق من قابليتها للبيع ووحدات قياسها.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Pragmatic Layered Architecture**:
- `catalog/` (الجذر العام): `CatalogService`، DTOs (`SellableItem`, `UnitConversion`).
- `catalog/internal/service/`: التحقق من وحدات القياس وحالة التوفر.
- `catalog/internal/postgres/`: مستودع `pgx/v5`.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **تفرد الصنف:** لا يُسمح بتكرار `sku` أو `item_ref` داخل نفس `(tenant_id, company_id)`.
2. **وحدة القياس الأساسية:** كل صنف يمتلك وحدة قياس أساسية واحدة لا تتغير بعد بدء التداول عليه.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-CAT-01** | لا يُسمح بإدراج صنف حالته `is_sellable = false` أو مؤرشف في عرض سعر أو أمر بيع جديد | رفض السطر (`ErrItemNotSellable`) |
| **BR-CAT-02** | يجب أن تكون وحدة القياس المستخدمة في البيع معرفة للصنف وبمعامل تحويل موجب (`> 0`) إلى الوحدة الأساسية | رفض السطر (`ErrInvalidUnitOfMeasure`) |
| **BR-CAT-03** | يُميز الصنف بين `GOODS` (سلعة مادية تتطلب تسليمًا فعليًا) و`SERVICE` (خدمة يمكن تسليمها/فوترتها حسب العقد) | توجيه قواعد التسليم والفوترة بناءً على نوع الصنف |
| **BR-CAT-04** | لا يُسمح بحذف صنف أو تغيير `item_ref` الخاص به إذا استُخدم في أي طلب أو فاتورة معتمدة | منع الحذف واستبداله بالإلغاء/التعطيل (`Deactivate`) |
| **BR-CAT-05** | كل صنف خاضع للضريبة يجب أن يحمل `tax_code` صالحًا ومطابقًا لرموز الضرائب المعتمدة | رفض تفعيل الصنف للبيع |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `catalog` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/catalog/doc.go` |
| **2. Encapsulation** | `internal/modules/catalog/internal/{service,postgres}` |
| **3. Public APIs** | `GetSellableItems`, `ValidateItemUnit`, `CreateProduct`, `DeactivateProduct` |
| **4. Dependency Rules** | تعتمد فقط على `security`, `audit` |
| **5. Acyclic Dependencies** | Leaf Module؛ لا تعتمد على `pricing` أو `orders` |
| **6. Data Ownership** | `products`, `product_categories`, `units_of_measure` |
| **7. Integration Contracts** | أحداث داخلية: `ProductCreated`, `ProductDeactivated` |
| **8. Module Testing** | اختبارات التحقق من وحدات القياس ومنع بيع الأصناف المعطلة |
| **9. Architecture Tests** | منع استيراد أي وحدة تجارية أو تكاملية |
