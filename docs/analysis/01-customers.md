# التحليل الاستراتيجي والتكتيكي لوحدة `customers`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/customers`  
> **التصنيف الاستراتيجي:** Supporting Subdomain  
> **المعمارية الداخلية:** Pragmatic Layered (بدون Tactical DDD ثقيل)

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)

تمثل وحدة `customers` السجل التجاري المرجعي للعملاء داخل قطاع المبيعات.  

- **داخل الحدود:** هوية العميل التجارية، العناوين، جهات الاتصال، شروط التعامل التجاري (فئة السعر الافتراضية، شروط السداد، الحالة التشغيلية: `Active`, `Suspended`, `Blocked`)، ومرجع الربط المحاسبي (`customer_ref`).
- **خارج الحدود (Out of Scope):** الأرصدة المحاسبية الرسمية، كشف حساب العميل في الأستاذ العام (ملكية المحاسبة)، وتقييم الأهلية الائتمانية اللحظية للطلب (ملكية `credit`).

### 1.2 اللغة المشتركة (Ubiquitous Language)

| المصطلح | المعنى الدقيق داخل سياق `customers` |
| :--- | :--- |
| **Customer** | كيان تجاري (شخص أو شركة) مصرح له بالتعامل في قطاع المبيعات ضمن `tenant_id` و`company_id` |
| **Customer Ref** | المعرف الخارجي الثابت الذي يُرسل إلى `accountant_integration` في حقل `customer_ref` |
| **Commercial Terms** | الشروط الافتراضية للعميل (العملة، قائمة الأسعار، أيام الاستحقاق) |
| **Account Status** | الحالة التشغيلية للعميل (`Active` يسمح بالبيع، `Suspended` يوقف الطلبات الجديدة، `Blocked` يمنع أي تعامل) |

### 1.3 خريطة السياق (Context Mapping)

- **مع `orders`, `quotations`, `invoicing`, `payments`, `pricing`, `credit`:** علاقة **Published Language / Open Host Service (OHS)**؛ تقدم `customers` واجهة استعلام عامة (`CustomerFacade`) تستهلكها الوحدات الأخرى.
- **مع `accountant_integration`:** لا تتواصل مباشرة؛ توفر `customer_ref` الذي تستهلكه `invoicing` و`payments` وتمرره `integration` في `financialPayload`.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد الوحدة **Pragmatic Layered Architecture** لأنها إدارة بيانات مرجعية بدون دورات حياة معقدة:

- `customers/` (الجذر العام): `CustomerFacade`، DTOs (`CustomerProfile`, `CustomerTerms`)، وأخطاء عامة (`ErrCustomerNotFound`, `ErrCustomerInactive`).
- `customers/internal/service/`: منطق التحقق من الصلاحية وتفرد الأكواد ومنع تعديل المرجع المحاسبي بعد الربط.
- `customers/internal/postgres/`: مستودع `pgx/v5` لجداول العملاء.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)

1. **تفرد العميل:** لا يُسمح بتكرار `customer_code` أو `customer_ref` داخل نفس `(tenant_id, company_id)`.
2. **عزل المستأجرين:** كل استعلام أو تعديل يجب أن يُقيّد بـ `(tenant_id, company_id)`.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)

| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-CUST-01** | يجب أن يمتلك كل عميل نشط رمزًا تعريفيًا (`customer_code`) ومرجعًا محاسبيًا (`customer_ref`) وعملة افتراضية صالحة | رفض الإنشاء أو التفعيل (`ValidationError`) |
| **BR-CUST-02** | العميل الذي حالته `Suspended` يُمنع من إنشاء عروض أسعار أو أوامر بيع جديدة، مع السماح باستكمال تسليم/فوترة/تحصيل الطلبات المعتمدة سابقًا | رفض إنشاء الطلب الجديد (`ErrCustomerSuspended`) |
| **BR-CUST-03** | العميل الذي حالته `Blocked` يُمنع من أي عملية بيع جديدة، وتُوسم طلباته المفتوحة للمراجعة الإدارية | رفض العملية وتسجيل تنبيه في `audit` |
| **BR-CUST-04** | لا يُسمح بتغيير `customer_ref` أو العملة الافتراضية للعميل بصمت بعد صدور فواتير مرحلة باسمه | منع التعديل المباشر وإلزام مسار إداري موثق في `audit` |
| **BR-CUST-05** | يجب وجود عنوان فوترة واحد على الأقل عند تفعيل العميل للبيع الآجل | منع التفعيل أو البيع الآجل حتى استكمال العنوان |
| **BR-CUST-06** | شروط السداد الافتراضية (`payment_terms_days`) يجب أن تكون `>= 0` (حيث `0` تعني الدفع الفوري/النقدي) | رفض القيم السالبة |

---

## 4. الضوابط التسعة (Modular Monolith Controls)

| الضابط | التطبيق في `customers` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/customers/doc.go` |
| **2. Encapsulation** | `internal/modules/customers/internal/{service,postgres}` |
| **3. Public APIs** | `CreateCustomer`, `UpdateCustomer`, `ChangeCustomerStatus`, `GetCustomerProfile`, `EnsureCustomerActive` |
| **4. Dependency Rules** | تعتمد فقط على `security`, `audit` |
| **5. Acyclic Dependencies** | Leaf Module؛ لا تعتمد على أي وحدة تجارية |
| **6. Data Ownership** | `customers`, `customer_addresses`, `customer_contacts` |
| **7. Integration Contracts** | أحداث داخلية: `CustomerCreated`, `CustomerStatusChanged` |
| **8. Module Testing** | اختبارات تفرد الأكواد، عزل المستأجرين، ورفض العميل الموقوف |
| **9. Architecture Tests** | منع استيراد أي وحدة تجارية (`orders`, `invoicing`, `pricing`, إلخ) |
