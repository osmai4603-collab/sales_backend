# التحليل الاستراتيجي والتكتيكي لوحدة `sales_reporting`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

## حالة الإسقاط المنفذة

يعتمد العامل إسقاطات أحداث المجال عبر `sales_reporting_outbox` و`0015_sales_reporting_outbox.sql`. تعالج مسجلة `RegisterProjectionHandlers` أحداث المبيعات الداخلية وتستخدم مفتاح الحدث لمنع تكرار الإسقاط.

تظل بيانات الإسقاطات تقارير تشغيلية؛ لا تُعد مرجعًا محاسبيًا ولا تستبدل دفتر الأستاذ أو الأرصدة المفتوحة في `accountant_integration`.

> **المسار المقترح في Go:** `internal/modules/sales_reporting`  
> **التصنيف الاستراتيجي:** Supporting / Read-Only Analytics Subdomain  
> **المعمارية الداخلية:** CQRS-lite / Event-Driven Read Models

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)
توفر وحدة `sales_reporting` تقارير وتحليلات المبيعات التشغيلية والتجارية دون التأثير على أداء المعاملات أو اختراق حدود جداول الوحدات الأخرى.
- **داخل الحدود:** بناء إسقاطات قراءة (`Read Models`) لحجم المبيعات، الطلبات المعلقة، حالة التسليم والفوترة، وأعمار الفواتير التجارية.
- **خارج الحدود (Out of Scope):** التقارير المالية الرسمية (قائمة الدخل، الميزانية، ميزان المراجعة) التي تظل ملكية حصرية للمحرك المحاسبي.

### 1.2 اللغة المشتركة (Ubiquitous Language)
| المصطلح | المعنى الدقيق داخل سياق `sales_reporting` |
| :--- | :--- |
| **Read Projection** | جدول قراءة مخصص يُحدَّث استجابةً لأحداث المجال |
| **Commercial Aging** | تحليل أولي للفواتير التجارية المفتوحة قبل التسوية المحاسبية النهائية |

### 1.3 خريطة السياق (Context Mapping)
- **مع الوحدات التجارية (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`):** مستمعة فقط (`Downstream Event Subscriber`) تبني جداولها الخاصة من الأحداث ولا تعمل `JOIN` على جداول تلك الوحدات.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **CQRS-lite**:
- `sales_reporting/internal/projections/`: معالجات أحداث تحدّث جداول التقارير الخاصة بالوحدة.
- `sales_reporting/internal/queries/`: استعلامات قراءة سريعة ومفهرسة مع Pagination وFiltering.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)
1. **قراءة فقط (Read-Only):** لا تعدل الوحدة أي مستند تجاري ولا تنشئ أحداثًا مالية.
2. **استقلالية البيانات:** لا توجد استعلامات SQL عابرة لجداول `orders` أو `invoicing`؛ تقرأ فقط من `sales_report_projections`.

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)
| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-REP-01** | كل استعلام تقريري يجب أن يُقيّد بـ `(tenant_id, company_id)` وصلاحيات المستخدم | رفض أي استعلام بلا نطاق شركة/مستأجر |
| **BR-REP-02** | يجب أن تكون معالجات الإسقاط (`Projections`) قابلة لإعادة التكرار (`Idempotent`) عبر تتبع `event_id` لتفادي مضاعفة الأرقام عند إعادة تشغيل الأحداث | تجاهل الحدث المعالج سابقًا |
| **BR-REP-03** | جميع التجميعات المالية في التقارير تستخدم `NUMERIC / decimal` وتُطابق سياسة التقريب المعتمدة | منع أخطاء الفاصلة العائمة |
| **BR-REP-04** | تقارير أعمار الفواتير التجارية (`Commercial Aging`) تُوسم بوضوح بأنها تشغيلية وليست بديلًا عن تقارير الأستاذ العام | توثيق مصدر البيانات في واجهة التقرير |

---

## 4. الضوابط التسعة (Modular Monolith Controls)
| الضابط | التطبيق في `sales_reporting` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/sales_reporting/doc.go` |
| **2. Encapsulation** | `internal/modules/sales_reporting/internal/{projections,queries}` |
| **3. Public APIs** | `ReportingQueries`: `GetSalesSummary`, `GetFulfillmentBacklog`, `GetCommercialAging` |
| **4. Dependency Rules** | تعتمد على `security` وعقود الأحداث فقط |
| **5. Acyclic Dependencies** | Sink Module؛ لا تستوردها أي وحدة أخرى |
| **6. Data Ownership** | `sales_report_projections` |
| **7. Integration Contracts** | مستهلكة لأحداث المبيعات الداخلية فقط |
| **8. Module Testing** | اختبارات دقة التجميع العشري (`decimal`) وعزل الشركات |
| **9. Architecture Tests** | منع استيرادها من الوحدات التشغيلية ومنع استعلامها لجداول وحدات أخرى |
