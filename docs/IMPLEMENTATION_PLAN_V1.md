# الخطة التنفيذية الشاملة لبناء `sales_backend` (Go Modular Monolith)

> **المراجع الحاكمة لهذه الخطة:**  
>
> - [README.md](./README.md) (فهرس مصدر الحقيقة)  
> - [SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md](./SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md)  
> - [MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](./MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md)  
> - [MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md](./analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md)

---

## 1. نظرة عامة على مراحل التنفيذ (Execution Roadmap)

تُنفَّذ الخطة على **7 مراحل متسلسلة الاعتماديات** (`Phase 0` – `Phase 6`)، بحيث تنتهي كل مرحلة بمخرجات قابلة للتشغيل والاختبار الآلي (**Vertical Slices**).  
وفقًا لمبدأ **المصدر الواحد للحقيقة (SSOT)**، يضم هذا الملف الخارطة الكلية ومعايير الإنجاز العامة، بينما حُفظت الخطط التنفيذية التفصيلية للمراحل في `docs/archive/plans/`.

> **تنبيه حالة:** هذا الملف خارطة نطاق ومعايير، وليس تقريرًا عن الحالة الحالية للمراحل. أرشفة الخطط التفصيلية لا تعني اكتمالها؛ راجع [سجل الأرشيف](./archive/README.md) لمعرفة معايير الإغلاق غير المستوفاة وطريقة إعادة التحقق.

```mermaid
flowchart LR
    P0["P0: حسم عقود التكامل"] --> P1["P1: هيكل Go + اختبارات المعمارية"]
    P1 --> P2["P2: القاعدة الأفقية (security + audit)"]
    P2 --> P3["P3: البيانات المرجعية والتسعير"]
    P3 --> P4["P4: دورة O2C الأساسية"]
    P4 --> P5["P5: التكامل المحاسبي والتقارير"]
    P5 --> P6["P6: اختبارات القبول والجاهزية الإنتاجية"]
```

---

## 2. سجل الخطط التفصيلية المؤرشفة للمراحل السبع (`docs/archive/plans/`)

| المرحلة | الأولوية | النطاق الرئيسي | ملف الخطة التفصيلية (SSOT) |
| :--- | :--- | :--- | :--- |
| **المرحلة 0** | `P0` | حسم أحداث التحصيل، نطاق `ordering_key`، عقد مزامنة الائتمان، OpenAPI، وبوابة ADR/Traceability | [الخطة](./archive/plans/phase-0-contract-alignment.md) |
| **المرحلة 1** | `P0` | تهيئة `go.mod`، `UnitOfWork`، `cmd/{api,worker,admin}`، الوحدات الـ 14، و`boundaries_test.go` | [الخطة](./archive/plans/phase-1-foundation-and-guardrails.md) |
| **المرحلة 2** | `P0` | هجرة `0001` وبناء `security` (RBAC, SoD, Tenant Scope) و`audit` (Append-only + Redaction) | [الخطة](./archive/plans/phase-2-security-and-audit.md) |
| **المرحلة 3** | `P0` | هجرات `0002`–`0006` وبناء `customers`, `catalog`, `pricing` (`decimal`), `credit`, `quotations` | [الخطة](./archive/plans/phase-3-master-data-and-pricing.md) |
| **المرحلة 4** | `P0` | هجرات `0007`–`0011` وبناء `orders` ← `fulfillment` ← `invoicing` ← `payments` ← `returns` | [الخطة](./archive/plans/phase-4-core-o2c-cycle.md) |
| **المرحلة 5** | `P0` | هجرات `0012`–`0013` وبناء `integration` (ACL, Outbox, Poller, Reconciler, Credit Sync) و`sales_reporting` | [الخطة](./archive/plans/phase-5-integration-and-reporting.md) |
| **المرحلة 6** | `P1` | بيئة الـ Sandbox، اختبارات القبول الـ 12، المراقبة، CI/CD، وأدلة التشغيل في `docs/operations/` | [الخطة](./archive/plans/phase-6-acceptance-and-readiness.md) |

---

## 3. تعريف الإنجاز العام (Global Definition of Done)

لا يُعد أي مكون مكتملًا إلا بتحقق الشروط الخمسة التالية:

1. اجتياز اختبارات قواعد العمل (`BR-*`) والتزامن والكسور العشرية (`shopspring/decimal`).
2. اجتياز `tests/architecture/boundaries_test.go` و`go test -race ./...` دون أي استثناءات.
3. توثيق مسارات API الجديدة وأكواد الأخطاء في `OpenAPI v1.0`.
4. تسجيل العمليات الحساسة في `audit_logs` وتطبيق `RBAC/SoD`.
5. اجتياز اختبارات التكامل والقبول ضد `accountant_integration` للوحدات المرتبطة بالترحيل.
6. توفّر أدلة تشغيلية على الهجرات وسلوك المعاملات والتزامن في قاعدة البيانات المستهدفة؛ لا تُعد اختبارات الوحدات أو `go test -race` وحدها دليلًا على صحة PostgreSQL، ويُسجل أي تحقق غير منفذ كمانع اعتماد لا كنجاح ضمني.
