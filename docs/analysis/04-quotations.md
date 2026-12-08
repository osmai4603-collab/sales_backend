# التحليل الاستراتيجي والتكتيكي لوحدة `quotations`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/quotations`  
> **التصنيف الاستراتيجي:** Core / Commercial Pre-Order Subdomain  
> **المعمارية الداخلية:** Hexagonal Architecture + Lightweight DDD

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
تدير وحدة `quotations` مرحلة ما قبل الالتزام التعاقدي: إنشاء عروض الأسعار للعملاء، متابعة صلاحيتها الزمنية، اعتمادها أو رفضها، وتوفير لقطة العرض المعتمدة لتحويلها إلى أمر بيع.
- **داخل الحدود:** دورة حياة عرض السعر (`Draft` ← `Sent` ← `Confirmed` / `Expired` / `Cancelled`)، سطور العرض، وتاريخ انتهاء الصلاحية (`valid_until`).
- **خارج الحدود (Out of Scope):** حجز الالتزام التجاري النهائي، التسليم، الفوترة، أو أي أثر محاسبي.

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `quotations` |
| :--- | :--- |
| **Quotation** | عرض تجاري غير ملزم محاسبيًا ومقيد بفترة صلاحية محددة |
| **Validity Period** | الفترة التي يظل فيها السعر المعروض قابلًا للقبول |
| **Conversion Snapshot** | نسخة مجمدة من العرض تُقرأ بواسطة `orders` لإنشاء أمر بيع |

### 1.3 خريطة السياق (Context Mapping)
- **مع `customers`, `catalog`, `pricing`:** مستهلكة للتحقق من العميل والأصناف وحساب الأسعار.
- **مع `orders`:** علاقة **Customer-Supplier** حيث تقرأ `orders` من `quotations` (وليس العكس) عند تحويل العرض إلى أمر بيع.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal Architecture + Lightweight DDD**:
- `quotations/internal/domain/`: `Quotation` Aggregate Root و`QuotationLine` وState Machine لحالات العرض.
- `quotations/internal/application/`: `CreateQuotation`, `SendQuotation`, `ConfirmQuotation`, `ExpireQuotation`, `GetQuotationSnapshot`.
- `quotations/internal/adapters/`: `postgres` و`http`.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **حد أدنى للسطور:** لا يُعتمد عرض دون سطر واحد على الأقل بكمية موجبة.
2. **لا أثر محاسبي:** لا تُرسل عروض الأسعار إلى `accountant_integration`.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-QUO-01** | يجب أن يحمل كل عرض سعر تاريخ انتهاء صلاحية (`valid_until >= issue_date`) | رفض الإنشاء (`ErrInvalidValidityDate`) |
| **BR-QUO-02** | إذا انتهت صلاحية العرض (`now > valid_until`)، يُمنع اعتماده أو تحويله إلى أمر بيع ويتحول إلى `Expired` | رفض الاعتماد/التحويل (`ErrQuotationExpired`) |
| **BR-QUO-03** | بعد الوصول لحالة `Confirmed`، يُمنع تعديل السطور أو الأسعار أو الخصومات | رفض التعديل وإلزام إنشاء نسخة عرض جديدة |
| **BR-QUO-04** | العرض المحوّل إلى أمر بيع (`Converted`) لا يُسمح بتحويله مرة ثانية لنفس الصفقة إلا عبر استنساخ صريح | منع التكرار (`ErrQuotationAlreadyConverted`) |
| **BR-QUO-05** | لا يُنشأ عرض سعر لعميل حالته `Suspended` أو `Blocked` أو لصنف غير قابل للبيع | رفض العملية |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `quotations` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/quotations/doc.go` |
| **2. Encapsulation** | `internal/modules/quotations/internal/{domain,application,adapters}` |
| **3. Public APIs** | `CreateQuotation`, `ConfirmQuotation`, `CancelQuotation`, `GetQuotationSnapshot` |
| **4. Dependency Rules** | تعتمد على `customers`, `catalog`, `pricing`, `security`, `audit` |
| **5. Acyclic Dependencies** | لا تعتمد على `orders` أو أي وحدة لاحقة |
| **6. Data Ownership** | `quotations`, `quotation_lines` |
| **7. Integration Contracts** | أحداث داخلية فقط: `QuotationConfirmed`, `QuotationExpired` |
| **8. Module Testing** | اختبارات انتقال الحالات وانتهاء الصلاحية |
| **9. Architecture Tests** | منع استيراد `orders`, `invoicing`, `integration` |
