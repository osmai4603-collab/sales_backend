# التحليل الاستراتيجي والتكتيكي لوحدة `security`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

## السلوك المنفذ والمثبت

- المصادقة تستخدم JWT HS256 مع استخراج Tenant/Company وصلاحيات من قاعدة البيانات.
- يثبت `NewCachedPermissionResolver` cache صلاحيات مع عزل النطاق ويستخدمه middleware التفويض.
- يفرض HTTP وسياسة الوحدة على مستوى المسارات والعمليات الحساسة؛ وتبقى قواعد SoD مطبقة في تطبيقات الوحدة والـHTTP حسب المنفذ.
- لا يوجد مسار webhook منتهي حاليًا رغم وجود إعداد `WEBHOOK_SECRET`؛ لا ينبغي توثيق قدرة webhooks كميزة جاهزة ما لم يُسجل المسار فعليًا.
> **المسار المقترح في Go:** `internal/modules/security`  
> **التصنيف الاستراتيجي:** Generic / Cross-Cutting Security Subdomain  
> **المعمارية الداخلية:** Policy & Auth Middleware / Service

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)

تحمي وحدة `security` جميع واجهات `sales_backend` وعملياته من خلال المصادقة، فرض الصلاحيات الدقيقة (RBAC)، فصل المهام (SoD)، وعزل بيانات المستأجرين والشركات والفروع.

- **داخل الحدود:** التحقق من الهوية، مصفوفة الأدوار (`Sales Representative`, `Sales Manager`, `Sales Accountant`, `Cashier`, `Sales Auditor`, `Integration Operator`, `System Administrator`)، قواعد فصل المهام (`SoD`)، والتحقق من `tenant_id` و`company_id`.
- **خارج الحدود (Out of Scope):** قواعد العمل التجارية الخاصة بالتسعير أو الفوترة (تطلب تلك الوحدات قرار التفويض من `security` فقط).

### 1.2 اللغة المشتركة (Ubiquitous Language)

| المصطلح | المعنى الدقيق داخل سياق `security` |
| :--- | :--- |
| **Tenant / Company Scope** | النطاق الإلزامي الذي يُقيّد كل عملية وصول للبيانات |
| **Segregation of Duties (SoD)** | منع نفس الشخص من الجمع بين أدوار متعارضة (مثل إنشاء الفاتورة واعتمادها وترحيلها) |
| **AuthContext** | سياق الأمان الموثق الممرر عبر `context.Context` |

### 1.3 خريطة السياق (Context Mapping)

- **مع جميع الوحدات:** خدمة أفقية (`Cross-Cutting`) تستهلكها بوابة HTTP والوحدات التطبيقية للتحقق من الصلاحية والنطاق.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Policy Service + HTTP Middleware**:

- `security/` (الجذر العام): `Authorizer`, `AuthContext`, `Role`, `Permission`.
- `security/internal/{rbac,sod,auth}`: تقييم السياسات وقواعد SoD.

تُربط كل مسارات `/api/v1` في `cmd/api` بوسيط تفويض وصلاحية صريحة قبل تنفيذ المعالج؛ وتُرفض الصلاحيات غير المعروفة أو غير الممنوحة. وتُكرر وحدات العمليات الحساسة فحص التفويض داخل طبقة التطبيق، خصوصًا عند اعتماد وترحيل الفواتير، حتى لا يعتمد فرض الصلاحية على HTTP وحده.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)

1. **إلزامية النطاق:** يُرفض أي طلب لا يحمل `tenant_id` و`company_id` صالحين وموثقين.
2. **أمن الأسرار:** لا تُسجل التوكنات أو مفاتيح التكامل في السجلات.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)

| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-SEC-01** | يُفرض التحقق من الصلاحية (RBAC) على مستوى الشركة والفرع قبل تنفيذ أي أمر تجاري أو مالي | رفض الطلب (`403 Forbidden`) |
| **BR-SEC-02** | تطبيق فصل المهام (`Segregation of Duties`): لا يجوز لمنشئ الفاتورة أو طلب الخصم الاستثنائي أن يكون هو نفسه المعتمد النهائي له | رفض الاعتماد (`ErrSegregationOfDuties`) |
| **BR-SEC-03** | دور `Sales Auditor` يملك صلاحية قراءة شاملة مع منع تام لأي عملية إنشاء أو تعديل أو اعتماد | رفض أي عملية كتابة |
| **BR-SEC-04** | دور `Integration Operator` يدير إعادة المحاولة والمصالحة ولا يملك صلاحية إنشاء فواتير أو تعديل أسعار | فصل العمليات التشغيلية عن التجارية |
| **BR-SEC-05** | التحقق من التوقيع الرقمي (`HMAC/Signature`) وصلاحية التوكن في أي Webhook أو استدعاء داخلي من وإلى `accountant_integration` | رفض الطلب غير الموثق (`401 Unauthorized`) |

---

### قاعدة أولوية الأدوار

صلاحيات الأدوار التجمعية تُطبَّق وفق قاعدة الاتحاد (`Union RBAC`): يحصل المستخدم على اتحاد صلاحيات جميع الأدوار المعيَّنة له ضمن نطاق المستأجر والشركة. لا توجد أولوية تُلغي صلاحيات دور آخر. دور `Sales Auditor` محدود بالقراءة فقط من خلال سجل `role_permissions` الخاص به. دور `System Administrator` يملك صلاحية شاملة `system.admin` أو `*` ولا يُقيَّد بتسلسل الأدوار.

---

## 4. الضوابط التسعة (Modular Monolith Controls)

| الضابط | التطبيق في `security` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/security/doc.go` |
| **2. Encapsulation** | `internal/modules/security/internal/{rbac,sod,auth}` |
| **3. Public APIs** | `Authorize`, `CheckSegregationOfDuties`, `ExtractScope` |
| **4. Dependency Rules** | لا تعتمد على أي وحدة تجارية |
| **5. Acyclic Dependencies** | Leaf Cross-cutting Module |
| **6. Data Ownership** | `roles`, `permissions`, `user_role_assignments` |
| **7. Integration Contracts** | `AuthContext` عبر `context.Context` |
| **8. Module Testing** | اختبارات تجاوز الصلاحيات، خرق SoD، وعزل المستأجرين |
| **9. Architecture Tests** | منع استيراد أي وحدة تجارية |
