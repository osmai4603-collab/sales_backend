# الخطة التنفيذية لمعالجة `ARCH-010` — مواءمة التوثيق المعماري مع التنفيذ الفعلي وإغلاق فجوة الحوكمة

> **المرجع التحليلي للمشكلة:** [ARCH-010 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-010--انحراف-حاد-بين-التوثيق-المعماري-والتنفيذ-الفعلي-documentation-to-code-drift)  
> **مراجع تحليلية إضافية:** [حوكمة Modular Monolith](../../../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md) | [جدول حالة الوحدات](../../../analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status)  
> **الأولوية:** `P1` | **الخطورة:** `High` | **مؤشر المخاطرة:** `20 / 25` | **الجهد المقدر:** `M`  
> **الاعتماديات المسبقة:** لا يُغلق `ARCH-010` نهائيًا إلا بعد إتمام [ARCH-001](./ARCH-001-table-ownership-and-sql-boundaries.md)، [ARCH-002](./ARCH-002-integration-sink-isolation.md)، [ARCH-003](./ARCH-003-dual-implementations-and-root-purity.md)، و[ARCH-006](./ARCH-006-ci-architecture-gate-and-ast-check.md).

> [!NOTE]
> **حالة التنفيذ الحالية:** تمت مواءمة جدول حالة الوحدات، تنبيهات الحوكمة، فهرس التوثيق، ومصفوفة التتبع.
> الخلايا التي لا تثبت كودًا تنفيذيًا لا تُعلَّم `Verified`.
> تم التحقق في worktree عبر `go vet ./...` و`go test -v ./tests/architecture/...` و`go build ./cmd/...` و`go test -race ./...`.

---

## 1. توصيف المشكلة والهدف التنفيذي

تصف وثائق `docs/` (بما فيها `MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md` و`MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md` و`01`–`14`) بنية معزولة بـ 14 وحدة مكتملة الحزم وبوابة `boundaries_test.go` خضراء، بينما الواقع التنفيذي يعاني من حزم داخلية فارغة واستعلامات SQL عابرة وفشل `boundaries_test.go`.  
**الهدف:** إزالة التناقض بين الوثائق والكود عبر تحديث حالة التنفيذ الفعلية بشكل آلي/موثق، وتصفية أي ادعاءات غير محققة حتى تتحقق في الكود.

---

## 2. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: تحديث جدول `Implementation Status` في `MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md`

1. مراجعة الجدول في القسم `1.0` (`docs/analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md:21-36`):
   - ربط عمود "الحالة الفعلية الراهنة" و"الفجوة الأساسية" مباشرة بمعرفات `ARCH-001` – `ARCH-008`.
   - تحديث حالة `orders`, `fulfillment`, `invoicing`, `payments`, `returns` من "مكتمل نسبيًا" إلى توصيف دقيق يوضح أنها تخرق حاليًا `TestTableOwnershipContainment` (و`TestModuleBoundaries` في `fulfillment`/`invoicing`) حتى إغلاق `ARCH-001` و`ARCH-002`.

### الخطوة 2: مراجعة ملفات الوحدات الـ 14 (`docs/analysis/01-customers.md` – `14-security.md`)

1. التأكد من وجود شريط التنبيه (`[!IMPORTANT]`) في كل الملفات الـ 14 (وليس فقط `06` و`11`).
2. مطابقة أقسام "البنية الداخلية في Go" مع ما تم تنفيذه فعليًا بعد إغلاق `ARCH-003` و`ARCH-007` (مثل نقل `pricing` و`quotations` و`customers` و`catalog` و`sales_reporting` إلى الحزم الداخلية أو تعديل التوثيق إن تقرر الإبقاء على بنية أبسط).

### الخطوة 3: تحديث `docs/reports/BR_TRACEABILITY_MATRIX.md` و`docs/README.md`

1. إضافة رابط `ARCHITECTURE_AUDIT_REPORT.md` و`docs/archive/plans/architecture-remediation/README.md` إلى `docs/README.md`.
2. مراجعة مصفوفة تتبع قواعد العمل (`BR-*`) للتأكد من عدم تعليم أي قاعدة كـ `Verified` إذا كانت تعتمد على مسار `no-op` أو مسار `in-memory` فقط.

### الخطوة 4: إزالة تنبيهات الانحراف بعد الإغلاق الكامل

- فقط بعد نجاح `go test ./tests/architecture/...` و`go test -race ./...` وتطابق البنية، تُحدَّث تنبيهات `ARCH-010` في `GOVERNANCE.md` و`MODULE_ANALYSIS.md` لتصبح `Verified / Closed` مع رقم الـ Commit الدال على الإغلاق.

---

## 3. معايير التحقق والقبول

1. كل روابط الوثائق في `docs/` صالحة ولا تشير إلى ملفات غير موجودة.
2. جدول `Implementation Status` يعكس الحالة الفعلية للكود بدقة 100%.
3. تطابق مخطط الاعتماديات (DAG) المرسوم في `MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md` مع مخرجات `go list -json` الفعلي.
