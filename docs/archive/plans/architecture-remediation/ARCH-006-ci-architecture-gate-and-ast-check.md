# الخطة التنفيذية لمعالجة `ARCH-006` — إصلاح `boundaries_test.go` وتفعيل بوابة الحوكمة المعمارية في CI

> **المرجع التحليلي للمشكلة:** [ARCH-006 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-006--فشل-بوابة-الحوكمة-المعمارية-في-ci-وقصور-أداة-الفحص-الثابت)  
> **مراجع تحليلية إضافية:** [ضوابط Modular Monolith (§4)](../../../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md#4-كيف-تنفذ-اختبارات-المعمارية-آليا-architecture-tests)  
> **الأولوية:** `P1` | **الخطورة:** `Medium` | **مؤشر المخاطرة:** `15 / 25` | **الجهد المقدر:** `S`  
> **الاعتماديات المسبقة:** تنفيذ [ARCH-001](./ARCH-001-table-ownership-and-sql-boundaries.md)، [ARCH-002](./ARCH-002-integration-sink-isolation.md)، و[ARCH-003](./ARCH-003-dual-implementations-and-root-purity.md) قبل فرض البوابة أو بالتوازي مع إصلاح الأداة.

---

## 1. توصيف المشكلة والهدف التنفيذي

1. يفشل `go test ./tests/architecture/...` حاليًا على الفرع `main` (`9000b0c`) رغم وجوده في `.github/workflows/phase5.yml:44` و`phase6.yml:39`.
2. يحتوي `tests/architecture/boundaries_test.go` على قصورين في الدقة:
   - `sqlTableReferencePattern` (`boundaries_test.go:153`) يعطي إيجابية كاذبة (False Positive) على أسماء CTEs المحلية مثل `LEFT JOIN payments` في `sales_reporting/doc.go:146`.
   - `isDomainPackage` (`boundaries_test.go:141-151`) يعامل جذر الوحدة (`internal/modules/<mod>`) كحزمة Domain، و`tableOwners` لا يتضمن جدول `sales_reporting_outbox` المضاف في `migrations/0015_sales_reporting_outbox.sql`.

---

## 2. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: تحسين دقة `TestTableOwnershipContainment`

1. في `tests/architecture/boundaries_test.go:155-196`:
   - إضافة `"sales_reporting_outbox": "sales_reporting"` إلى خريطة `tableOwners`.
   - إضافة فحص أي جداول مضافة في `migrations/*.sql` غير مسجلة في `tableOwners` (تحقق آلي من اكتمال الخريطة).
2. معالجة الإيجابيات الكاذبة للـ CTEs في `TestTableOwnershipContainment`:
   - قبل مطابقة `sqlTableReferencePattern` على النص النصي (SQL String Literal)، استخراج أسماء CTEs المعرفة بـ `WITH <name> AS (` أو `, <name> AS (` داخل نفس النص واستبعادها من المطابقة ضد `tableOwners`.
   - بذلك لا يُسجَّل `LEFT JOIN payments` داخل `WITH ... payments AS (...)` كمخالفة على `sales_reporting`.

### الخطوة 2: تدقيق `isDomainPackage` في `TestModuleBoundaries`

1. في `tests/architecture/boundaries_test.go:141-151`:
   - فصل الفحص إلى مستويين واضحين:
     - **حزم النطاق الصارمة (`*/internal/domain`)**: يُمنع استيراد `pgx`, `database/sql`, `net/http`, `os`, وأي حزم بنية تحتية.
     - **جذور الوحدات (`internal/modules/<mod>`)**: يُمنع استيراد `pgxpool` أو `net/http` (لضمان إغلاق `ARCH-003`)، مع السماح باستيراد عقود `internal/platform/db` و`internal/platform/eventbus` إن كانت تستخدم لبناء الخدمات عبر `NewPostgres*` (أو حصر البناء في `adapters` حسب اختيار الفريق).

### الخطوة 3: إلزامية البوابة في CI

1. التأكد من أن `.github/workflows/phase5.yml` و`phase6.yml` يشغلان:
   - `go test -v ./tests/architecture/...`
   - تفعيل Branch Protection Rule على `main` تشترط نجاح `release-gate` و`postgres-and-contract` قبل أي دمج.

---

## 3. معايير التحقق والقبول

1. `go test -v ./tests/architecture/...` ينجح بنسبة 100% (`PASS`).
2. اختبار متعمد لإضافة `SELECT * FROM customers` داخل `orders` يُفشل `TestTableOwnershipContainment` فورًا.
3. وجود جميع جداول `migrations/0001..0016` في `tableOwners`.
