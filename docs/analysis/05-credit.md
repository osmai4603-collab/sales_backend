# التحليل الاستراتيجي والتكتيكي لوحدة `credit`

> [!IMPORTANT]
> وثيقة تصميم مستهدف. لا تفسّر أقسامها على أنها إثبات اكتمال التنفيذ؛ راجع [ARCH-010 وحالة الوحدات](MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

## حالة مزامنة التعرض المنفذة

تشغل حلقة `creditSyncLoop` كل دقيقة وتستعلم نقطة الخروج `/v1/outbound/customers/{customer_ref}/exposure` من المحاسبة. تعمل المعالجة بخمس منافذ داخل دفعات من 100 عميل وتحدّث لقطة PostgreSQL.

تمنع المزامنة التراجع عبر `as_of` و`source_sequence`. إذا تعذر الاستعلام أو أصبحت اللقطة قديمة، يبقى قرار الائتمان محفوظًا كسلوك مشروط بالسياسة ولا يُعتبر تعريض المحاسبة معرفة محلية نهائية.

> **المسار المقترح في Go:** `internal/modules/credit`  
> **التصنيف الاستراتيجي:** Supporting / Policy Subdomain  
> **المعمارية الداخلية:** Hexagonal Architecture + Lightweight DDD (Policy Domain Service)

---

## 1. الدراسة الاستراتيجية (Strategic DDD)

### 1.1 الغرض الاستراتيجي والحدود (Bounded Context)

تمثل وحدة `credit` بوابة تطبيق سياسات الائتمان التجاري عند اعتماد أوامر البيع.

- **داخل الحدود:** تعريف سقوف الائتمان التجارية للعملاء، تقييم الطلب الجديد مقابل السقف المتاح (`EvaluateOrderCredit`)، وإصدار قرار (`Approved`, `RequiresManagerApproval`, `Blocked`).
- **خارج الحدود (Out of Scope):** حساب الرصيد المحاسبي الرسمي للعميل أو قيود الذمم المدينة؛ هذه ملكية حصرية للمحرك المحاسبي، وتحتفظ `credit` فقط بـ **Snapshot موثوق** للمديونية المكشوفة (`credit_exposure_snapshots`).

### 1.2 اللغة المشتركة (Ubiquitous Language)

| المصطلح | المعنى الدقيق داخل سياق `credit` |
| :--- | :--- |
| **Credit Limit** | الحد الأقصى للمديونية المسموح بها للعميل في السياسة التجارية |
| **Credit Exposure Snapshot** | لقطة موثوقة للمديونية الحالية (مغذّاة من المحاسبة/الفواتير المفتوحة) |
| **Credit Decision** | نتيجة تقييم الطلب: مقبول تلقائيًا، يتطلب موافقة مدير، أو مرفوض |

### 1.3 خريطة السياق (Context Mapping) وعقد مزامنة الائتمان

- **مع `customers`:** قراءة الحالة الأساسية للعميل.
- **مع `orders`:** تزود `orders` بقرار الائتمان قبل الانتقال من `Draft` إلى `Confirmed`.
- **مع `integration` (التدفق العكسي من المحاسبة):**
  > **ملاحظة فحص الكود الفعلي:** لا يوفّر `accountant_integration` حاليًا نقطة نهاية (`Endpoint`) للاستعلام عن أرصدة العملاء أو تعرضهم الائتماني؛ لذا يجب حسم هذا العقد في **المرحلة 0.4** قبل التنفيذ.

  تستقبل `credit` تحديثات المديونية الرسمية عبر حدث داخلي `CreditExposureSynced` تنشره وحدة `integration` وفق المواصفات التالية:
  1. **آلية الجلب المقترحة:** استطلاع مجدول عبر `cmd/worker` لنقطة نهاية مخصصة في المحاسبة (مثل `GET /v1/outbound/customers/{customer_ref}/exposure` أو Batch Sync) مع Retry/Exponential Backoff عند الأخطاء المؤقتة.
  2. **شكل الاستجابة المستهدفة:** `(tenant_id, company_id, customer_ref, currency, open_ar_balance, overdue_amount, oldest_overdue_days, as_of, source_sequence)`.
  3. **حماية الأحداث المتأخرة (Monotonic Guard):** لا يُقبل تحديث `credit_exposure_snapshot` إلا إذا كان `new.as_of > current.as_of` (أو `new.source_sequence > current.source_sequence`) لمنع الكتابة فوق حالة أحدث ببيانات أقدم.
  4. **حداثة اللقطة (`stale_threshold`):** يحمل كل سجل `synced_at` و`expires_at`؛ عند تجاوز `stale_threshold` أو انقطاع المحاسبة، يستمر البيع النقدي/المدفوع مقدمًا (`BR-CRD-04`)، بينما تنتقل طلبات البيع الآجل إلى `RequiresManagerApproval` مع تحذير `ExposureSnapshotStale`.

---

## 2. المعمارية الداخلية والتصميم (Micro Architecture)

تعتمد **Hexagonal Architecture + Policy Domain Service**:

- `credit/internal/domain/`: `CreditPolicy`, `CreditDecision`, `CreditLimit`.
- `credit/internal/application/`: `EvaluateOrderCredit`, `UpdateCreditLimit`, `SyncExposureSnapshot`.
- `credit/internal/adapters/postgres/`: تخزين `credit_limits` و`credit_exposure_snapshots`.

---

## 3. قواعد المجال والسلوك وقواعد العمل (Domain & Business Rules)

### 3.1 الثوابت الأساسية (Invariants)

1. **عدم امتلاك الرصيد الرسمي:** لا تعدّل `credit` أي قيود محاسبية ولا تدعي أنها مصدر الحقيقة للمديونية.
2. **سقف موجب:** سقف الائتمان (`credit_limit`) لا يمكن أن يكون سالبًا (`>= 0`).

### 3.2 قواعد العمل التفصيلية حسب المجال (Business Rules)

| الرمز | قاعدة العمل | السلوك المطلوب عند الخرق |
| :--- | :--- | :--- |
| **BR-CRD-01** | في البيع الآجل، يُحسب التعرض الكلي: `current_exposure + pending_orders_exposure + new_order_total` | مقارنة المجموع مع `credit_limit` |
| **BR-CRD-02** | إذا تجاوز التعرض الكلي `credit_limit`، يُمنع التأكيد التلقائي للطلب ويُصدر قرار `RequiresManagerApproval` (أو `Blocked` حسب سياسة الشركة) | تحويل الطلب في `orders` إلى `Pending` |
| **BR-CRD-03** | إذا كان لدى العميل فواتير متأخرة السداد تتجاوز فترة السماح (`grace_days`)، يُوقف البيع الآجل التلقائي حتى لو لم يكتمل السقف | إصدار قرار `Blocked` أو `RequiresManagerApproval` |
| **BR-CRD-04** | الطلبات المدفوعة مسبقًا بالكامل (`Cash / Advance`) لا تُحجب بسبب سقف الائتمان الآجل | السماح بالتمرير مع توثيق نوع السداد |
| **BR-CRD-05** | إذا كانت لقطة المديونية (`credit_exposure_snapshot`) قديمة وتجاوزت العمر المسموح (`stale_threshold`)، تُطبّق سياسة تحفظية | طلب موافقة إدارية وعدم الاعتماد الأعمى |

---

## 4. الضوابط التسعة (Modular Monolith Controls)

| الضابط | التطبيق في `credit` |
| :--- | :--- |
| **1. Ownership** | `internal/modules/credit/doc.go` |
| **2. Encapsulation** | `internal/modules/credit/internal/{domain,application,adapters}` |
| **3. Public APIs** | `CreditEvaluator`: `EvaluateOrderCredit`, `SetCreditLimit` |
| **4. Dependency Rules** | تعتمد فقط على `customers`, `security` |
| **5. Acyclic Dependencies** | لا تعتمد على `orders`, `invoicing`, `payments` |
| **6. Data Ownership** | `credit_limits`, `credit_exposure_snapshots` |
| **7. Integration Contracts** | تستمع لتحديثات التعثر/الأرصدة القادمة من `integration` |
| **8. Module Testing** | اختبارات حدود السقف الائتماني والقرارات الثلاثة |
| **9. Architecture Tests** | منع استيراد `orders` و`invoicing` |
