# الخطة التنفيذية لمعالجة `ARCH-008` — توحيد ترجمة أخطاء المجال في `httpapi` إلى أكواد HTTP دلالية

> **المرجع التحليلي للمشكلة:** [ARCH-008 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-008--اعتماد-httpapi-على-توثيق-أخطاء-عام-دون-فصل-أخطاء-المجال-في-كل-وحدة)  
> **مراجع تحليلية إضافية:** [عقد OpenAPI v1](../../../openapi/v1/openapi.yaml)  
> **الأولوية:** `P2` | **الخطورة:** `Informational` | **مؤشر المخاطرة:** `Not scored` | **الجهد المقدر:** `S`

---

## 1. توصيف المشكلة والهدف التنفيذي

يعتمد `internal/transport/httpapi/errors.go:49-91` على `fallbackStatus` الممرر من معالج المسار لترجمة أخطاء المجال إلى استجابة JSON عامة (`"unprocessable_entity"`, `"conflict"`)، مما يُضيع المعنى الدلالي لأخطاء مثل `ErrSegregationOfDuties` (التي ينبغي أن تعيد `403 Forbidden`) أو `ErrCreditBlocked` أو `ErrCustomerNotFound` (`404`) أو `ErrInvalidOrderTransition` (`409`).  
**الهدف:** إنشاء طبقة ترجمة أخطاء دلالية واضحة تحفظ عزل الوحدات وتطابق أكواد الأخطاء الموثقة في `docs/openapi/v1/openapi.yaml`.

---

## 2. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: تعريف تصنيف أخطاء قياسي على مستوى التطبيق أو الواجهات

- تجنب جعل `httpapi/errors.go` يستورد أخطاء كل وحدة بشكل متشعب، أو اعتماد `errors.Is` على أخطاء موحدة/واجهة `DomainError` اختيارية:
  - تعريف أخطاء/فئات حارسة (Sentinel/Typed Errors) أو واجهة `CodedError interface { ErrorCode() string; HTTPStatusHint() int }` في `internal/platform/errors` (أو التحقق في `mapError` من أخطاء `security.ErrUnauthorized`, `security.ErrForbidden`, `security.ErrSegregationOfDuties`, `security.ErrInvalidScope` وأخطاء المجال الرئيسية).

### الخطوة 2: تحديث `mapError` في `internal/transport/httpapi/errors.go`

1. ربط:
   - `security.ErrUnauthorized` ◄ `401` (`unauthorized`)
   - `security.ErrForbidden`, `security.ErrInvalidScope`, `ErrSegregationOfDuties` ◄ `403` (`forbidden` / `segregation_of_duties`)
   - `Err*NotFound` ◄ `404` (`not_found`)
   - `ErrInvalid*Transition`, `ErrOrderAlreadyInExecution`, `ErrInvoiceImmutable`, `ErrCreditBlocked` ◄ `409` أو `422` حسب `docs/openapi/v1/openapi.yaml`
   - أخطاء التحقق من المدخلات (`ErrValidation`, `ErrEmptyOrInvalidOrder`) ◄ `400` / `422`
2. ضمان عدم تسريب تفاصيل `pgx`/`sql` الداخلية في رسالة الخطأ للمستخدم (الإبقاء على السلوك الآمن الحالي في السطر 52-54).

### الخطوة 3: تحديث الاختبارات في `internal/transport/httpapi/errors_test.go`

- إضافة حالات اختبار لكل فئة خطأ مجال والتأكد من مطابقة `status` و`code` مع `openapi.yaml`.

---

## 3. معايير التحقق والقبول

1. نجاح `go test -v ./internal/transport/httpapi/...`.
2. تطابق أكواد الأخطاء المرجعة مع `docs/openapi/v1/openapi.yaml`.
