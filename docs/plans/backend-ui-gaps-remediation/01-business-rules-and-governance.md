# قواعد العمل والحوكمة المعمارية الإلزامية

- **المرجع:** [`docs/MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md`](../../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md)، [`docs/reports/BR_TRACEABILITY_MATRIX.md`](../../reports/BR_TRACEABILITY_MATRIX.md)، [`docs/openapi/v1/errors-contract.md`](../../openapi/v1/errors-contract.md).

---

## 1. ضوابط Modular Monolith وDDD الإلزامية (غير قابلة للتجاوز)

1. **التغليف (`Encapsulation`):** تبقى تفاصيل الكيانات والمستودعات داخل `internal/modules/<module>/internal/`. يُمنع استيراد `internal/` من أي وحدة أخرى أو من `internal/transport/httpapi`.
2. **الواجهات العامة (`Public APIs`):** يتعامل `httpapi/routes.go` فقط مع الواجهات العامة المكشوفة في جذر كل وحدة (`internal/modules/<module>`).
3. **ملكية البيانات (`Data Ownership`):** يُمنع منعًا باتًا أي استعلام SQL أو `JOIN` عابر للوحدات:
   - لا يجوز لوحدة `payments` قراءة جداول `invoicing` أو `customers` مباشرة عبر SQL؛ يجب استخدام `Public API` للوحدة المالكة (`P1-03`).
   - لا يجوز لوحدة `orders` أو `invoicing` قراءة جداول وحدة أخرى مباشرة في مسارات `GET` الجديدة (`P3-02..04`).
4. **الهجرات الآمنة (`Migrations`):**
   - يُمنع تعديل ملفات الهجرة السابقة المطبقة (مثل `migrations/0001_security_and_audit.sql`)؛ أي تعديل على RBAC (`P1-02`) أو إضافة جدول `Idempotency-Key` (`P2-01`) يتم عبر ملف هجرة جديد بترتيب تسلسلي (`0017_*.sql`, `0018_*.sql`).
   - إذا تضمنت الهجرة أي مفتاح أجنبي عابر للوحدات، يجب تسجيله في `acceptedCrossModuleForeignKeys` ضمن `tests/architecture/boundaries_test.go`.
5. **الاختبارات المعمارية (`Architecture Tests`):** كل مهمة يجب أن تحافظ على نجاح `make phase6` (الذي يشمل `go vet`، اختبارات السباق `-race`، و`tests/architecture`).

---

## 2. قواعد العمل الإلزامية حسب الفجوة والمهمة

| الفجوة / المهمة | قواعد العمل (`BR-*`) الواجب الالتزام بها | القيود التشغيلية والأمنية |
| --- | --- | --- |
| **`GAP-008` (`P1-01` — رفض المرتجع)** | `BR-RET-03` (انتقال `Requested`/`Approved`/`Inspected` -> `Rejected` فقط؛ منع رفض `Completed` أو `Rejected`)، `BR-SEC-01` (عزل `tenant_id`/`company_id` وRBAC)، `BR-AUD-01`, `BR-AUD-02` (تسجيل التدقيق وحالة ما قبل/ما بعد في نفس المعاملة). | توحيد الصلاحية المطلوبة في `routes.go` و`openapi.yaml` (`sales.approve` أو `sales.modify` بقرار صريح). |
| **`GAP-015` (`P1-02` — صلاحيات `Cashier`)** | `BR-SEC-01` (RBAC + عزل النطاق)، `BR-SEC-02` (استمرار فرض SoD على مستوى `UserID`). | عدم منح `Cashier` صلاحيات اعتماد (`sales.approve`) أو تعديل غير مبررة؛ منح أقل صلاحية لازمة لتسجيل الدفعات/المقدمات فقط إذا أُقرّ ذلك. |
| **`GAP-009` (`P1-03` — تخصيص الدفعة)** | `BR-PAY-01` (التخصيص فقط لفاتورة `COMMERCIAL_POSTED` لنفس `CustomerID` و`CompanyID` و`Currency`)، `BR-PAY-02` (عدم تجاوز الرصيد المفتوح للفاتورة)، `BR-PAY-03` (عدم تجاوز إجمالي مبلغ الدفعة)، `BR-AUD-01`. | **قاعدة أمنية:** لا يجوز قبول `customer_id` أو `company_id` أو `currency` أو `commercial_status` أو `open_balance` كحقائق موثوقة من جسم الطلب؛ يجب قراءتها من مخزن `payments` و`invoicing` عبر `Public API`. |
| **`GAP-002` (`P1-04` — وحدات القياس UOM)** | `BR-CAT-02` (صحة وحدة القياس ومعامل التحويل > 0)، `BR-SEC-01` (تقييد `GET /api/v1/uoms` بنطاق `tenant_id` و`company_id` وصلاحية `sales.read`). | عدم كشف وحدات قياس تابعة لـ `tenant` أو `company` آخر. |
| **`GAP-005` (`P2-01..03` — `Idempotency-Key`)** | `BR-AUD-01`, `BR-PAY-01..06`, `BR-ORD-01..07`, `BR-INV-01..07`, `BR-RET-01..05`. | مفتاح عدم التكرار مقيد بـ `(tenant_id, company_id, method, route_pattern, idempotency_key)`. نفس المفتاح مع جسم طلب مختلف يجب أن يُرفض (`409 conflict` أو `422` حسب `errors-contract.md`) ولا يُنفذ مرتين. لا تُحفظ أسرار أو رموز JWT في جدول `idempotency` (`BR-AUD-03`). |
| **`GAP-001` (`P3-01..04` — واجهات `GET`)** | `BR-SEC-01` (كل استعلام قائمة أو تفاصيل يجب أن يُفلتر حتميًا بـ `tenant_id` و`company_id` من JWT)، `BR-AUD-03` (عدم تسريب بيانات حساسة أو تفاصيل SQL في الأخطاء `XCON-003`)، `BR-REP-03` (الحفاظ على دقة المبالغ العشرية `Decimal string`). | فرض حدود الترقيم (`page >= 1`, `1 <= page_size <= 200`) لمنع استنزاف الذاكرة/DB؛ إرجاع `404` عند طلب سجل يخص `tenant`/`company` آخر. |
