# التحليل الاستراتيجي والتكتيكي لوحدة `audit`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **المسار المقترح في Go:** `internal/modules/audit`  
> **التصنيف الاستراتيجي:** Generic / Cross-Cutting Compliance Subdomain  
> **المعمارية الداخلية:** Append-Only Cross-Cutting Service

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
توفر وحدة `audit` سجل تدقيق غير قابل للتعديل أو الحذف (`Immutable Audit Trail`) لتتبع جميع القرارات والتغييرات الحساسة في دورة المبيعات.
- **داخل الحدود:** تسجيل من أنشأ، من اعتمد، من عدّل السعر/الخصم، انتقالات حالات المستندات (`document_state_transitions`)، وأحداث الرفض أو إعادة الإرسال التكاملية.
- **خارج الحدود (Out of Scope):** منطق الأعمال أو تطبيق الصلاحيات (ملكية `security`).

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `audit` |
| :--- | :--- |
| **Audit Entry** | سجل غير قابل للتغيير يوثق الفاعل، الإجراء، المستند، القيم قبل/بعد، و`correlation_id` |
| **State Transition Log** | توثيق انتقال حالة مستند من حالة سابقة إلى لاحقة مع السبب |

### 1.3 خريطة السياق (Context Mapping)
- **مع جميع الوحدات التشغيلية:** خدمة أفقية (`Shared Cross-Cutting Service`) تُستدعى بواجهة خفيفة `AuditRecorder` (ويفضل تمريرها داخل نفس المعاملة في العمليات المالية الحساسة).

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Simple Append-Only Store**:
- `audit/` (الجذر العام): `AuditRecorder` و`AuditEntry`.
- `audit/internal/postgres/`: إدراج فقط (`INSERT ONLY`) في `audit_logs` و`document_state_transitions`.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **عدم القابلية للتعديل أو الحذف:** لا توجد أي دوال `Update` أو `Delete` على سجلات التدقيق.
2. **إلزامية التتبع:** كل سجل يحمل `tenant_id`, `company_id`, `actor_id`, `correlation_id`, `occurred_at`.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-AUD-01** | كل عملية إنشاء أو اعتماد أو تعديل سعر أو إلغاء أو إرسال للمحاسبة يجب أن تُنتج سجل تدقيق داخل نفس المعاملة | فشل العملية إذا تعذر تسجيل التدقيق في العمليات الحرجة |
| **BR-AUD-02** | تسجيل القيم السابقة واللاحقة (`before/after`) عند تغيير الأسعار أو الخصومات أو حالة العميل | رفض السجل الناقص للعمليات التعديلية |
| **BR-AUD-03** | تُحجب البيانات الحساسة (كلمات المرور، مفاتيح التكامل، التوكنات) قبل كتابة `audit_logs` | تنقيح الحمولة (Redaction) إلزاميًا |
| **BR-AUD-04** | صلاحيات الوصول إلى `audit_logs` مقصورة على القراءة لدور `Sales Auditor` و`System Administrator` | رفض أي محاولة تعديل أو حذف على مستوى التطبيق وقاعدة البيانات |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `audit` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/audit/doc.go` |
| **2. Encapsulation** | `internal/modules/audit/internal/postgres` |
| **3. Public APIs** | `Record(ctx, AuditEntry)`, `RecordStateTransition(ctx, TransitionEntry)`, `QueryAuditTrail(...)` |
| **4. Dependency Rules** | لا تعتمد على أي وحدة تجارية |
| **5. Acyclic Dependencies** | Leaf Cross-cutting Module |
| **6. Data Ownership** | `audit_logs`, `document_state_transitions` |
| **7. Integration Contracts** | واجهة Go قياسية داخلية |
| **8. Module Testing** | اختبارات اكتمال الحقول ومنع تسريب الأسرار |
| **9. Architecture Tests** | منع استيراد أي وحدة تجارية |
