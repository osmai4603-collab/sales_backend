# المرحلة 6: اختبارات القبول والجاهزية الإنتاجية (`Phase 6`)

> **المرجع الرئيسي:** [IMPLEMENTATION_PLAN_V1.md](../../IMPLEMENTATION_PLAN_V1.md)  
> **الهدف:** إثبات جاهزية النظام للإنتاج عبر اختبارات القبول الشاملة (E2E Sandbox)، المراقبة، الأمن، وأدلة التشغيل.  
> **شروط الدخول:** اكتمال المرحلة 5.

---

## الخطوة 6.1: بيئة اختبارات التكامل الشاملة (`tests/integration/`)

1. إعداد بيئة Docker Compose / Sandbox تضم:
   - `sales_backend` (`api` + `worker`) مع قاعدة PostgreSQL مستقلة.
   - نسخة اختبارية من `accountant_integration` مع محرك محاسبي اختباري.
   - Proxy/Fault Injector لمحاكاة انقطاع الشبكة وضياع الردود والأحداث المتأخرة.

---

## الخطوة 6.2: تنفيذ مصفوفة اختبارات القبول الحرجة (12 سيناريو)

| # | السيناريو | النتيجة المطلوبة للنجاح |
| :--- | :--- | :--- |
| 1 | اعتماد فاتورة أثناء توقف `accountant_integration` | حفظ الفاتورة محليًا (`COMMERCIAL_POSTED`) وبقاء الحدث في `integration_outbox` وترحيله عند عودة الخدمة |
| 2 | إرسال نفس الفاتورة مرتين | قيد محاسبي واحد فقط بفضل `idempotency_key` ثلاثي الطبقات |
| 3 | نجاح الترحيل وضياع رد HTTP | اكتشاف حالة `POSTED` عبر `Status Poller` / `Reconciler` دون ترحيل مكرر |
| 4 | إرسال إشعار دائن بلا فاتورة أصلية | رفض العملية قبل الإرسال |
| 5 | تسليم 40 من 50 | السماح بفوترة 40 وحدة في سياسة `Delivered` |
| 6 | محاولة فوترة 50 رغم تسليم 40 | رفض الطلب (`ErrExceedsDeliveredQuantity`) |
| 7 | محاولة تعديل فاتورة حالتها `COMMERCIAL_POSTED` | رفض التعديل المباشر وإلزام `CreditNote` |
| 8 | اختلاف مجموع السطور والضرائب عن الإجمالي | رفض المستند |
| 9 | وصول حدث ائتمان قديم بعد حدث أحدث | رفض التحديث المتأخر عبر `Monotonic Guard` (`as_of`/`source_sequence`) |
| 10 | تكرار طلب تحصيل بنفس `idempotency_key` | منع مضاعفة التحصيل |
| 11 | إعادة تشغيل `cmd/worker` أثناء المعالجة | استكمال العمل من `integration_outbox` دون فقد أو تكرار |
| 12 | تجاوز الصلاحيات أو خرق `SoD` | رفض الطلب (`403`) وتسجيل المحاولة |

---

## الخطوة 6.3: المراقبة والأمن التشغيلي (Observability & Hardening)

1. **السجلات المهيكلة (Structured JSON Logs):** تمرير `correlation_id`, `tenant_id`, `company_id`, `event_id` عبر جميع الطبقات دون طباعة أي أسرار.
2. **المقاييس (`Prometheus / /metrics`):**
   - `sales_outbox_pending_count`, `sales_outbox_dlq_count`, `sales_outbox_lag_seconds`.
   - `sales_accounting_reconciliation_required_count`.
   - زمن استجابة الـ API ومعدلات الأخطاء.
3. **خط CI/CD:**
   - تشغيل `go vet ./...`
   - تشغيل `go test -race ./...`
   - تشغيل `go test ./tests/architecture/...`
   - تشغيل اختبارات التكامل والهجرات.

---

## الخطوة 6.4: توثيق التشغيل والاسترداد (`docs/operations/` و`docs/evidences/`)

1. كتابة أدلة التشغيل (`Runbooks`) في `docs/operations/`:
   - دليل النشر (`api` + `worker` + `migrations`).
   - دليل التعامل مع أحداث `DLQ` وإعادة التشغيل (`cmd/admin replay`).
   - دليل معالجة `RECONCILIATION_REQUIRED`.
   - دليل النسخ الاحتياطي والاسترداد لقاعدة بيانات المبيعات.
2. حفظ تقارير نتائج اختبارات القبول والمعمارية في `docs/reports/` و`docs/evidences/`.

---

## معايير الخروج النهائية (Release Definition of Done)

- [ ] نجاح جميع سيناريوهات القبول الـ 12 في `tests/integration/`.
- [ ] نجاح `go test -race ./...` و`tests/architecture/boundaries_test.go`.
- [ ] اكتمال وثائق `docs/operations/` وتقارير الأدلة في `docs/evidences/`.
