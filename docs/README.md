# فهرس التوثيق الهندسي لمشروع `sales_backend`

هذا الملف هو **نقطة الدخول الرئيسية ومصدر الحقيقة لتوجيه الوثائق (Single Source of Truth Map)** في مشروع `sales_backend`.

---

## 1. خريطة الوثائق المعتمدة (Source of Truth)

| المجال | الوثيقة المالكة (SSOT) | النطاق |
| :--- | :--- | :--- |
| **المعمارية العامة وعقد التكامل** | [SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md](./SALES_BACKEND_ARCHITECTURE_AND_INTEGRATION_SPEC_V1.md) | المبادئ المعمارية، دورة O2C، والعقد الفعلي مع `accountant_integration` |
| **حوكمة Modular Monolith وDDD** | [MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md](./MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md) | الضوابط التسعة، قواعد العزل في Go، ومعايير الاختبار المعماري الآلي |
| **خريطة الوحدات والاعتماديات** | [analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md](./analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md) | تصنيف الوحدات الـ 14، مخطط الاعتماديات (DAG)، ومخطط تدفق الأحداث |
| **مواصفات الوحدات التفصيلية** | [analysis/01-customers.md](./analysis/01-customers.md) – [analysis/14-security.md](./analysis/14-security.md) | حدود السياق، اللغة المشتركة، قواعد العمل (`BR-*`)، والضوابط التسعة لكل وحدة |
| **الخطة التنفيذية الرئيسية** | [IMPLEMENTATION_PLAN_V1.md](./IMPLEMENTATION_PLAN_V1.md) | الخارطة الكلية (`P0`–`P6`) ومعايير الإنجاز العامة |
| **سياسة وفهرس الأرشيف** | [archive/README.md](./archive/README.md) | سجل كل الخطط المنقولة، وحالتها كما وردت، وقواعد إعادة التحقق والاستئناف |
| **أرشيف الخطط التنفيذية** | [المرحلة 0](./archive/plans/phase-0-contract-alignment.md) – [المرحلة 6](./archive/plans/phase-6-acceptance-and-readiness.md) | نسخ تاريخية؛ الأرشفة لا تعني اكتمال المرحلة |
| **قرارات المعمارية Phase 0** | [architecture/ADR/README.md](./architecture/ADR/README.md) | ADR-001 حتى ADR-005 لعقود التكامل والحالة والقواعد |
| **عقد API الرسمي المسودة** | [openapi/v1/openapi.yaml](./openapi/v1/openapi.yaml) | مسارات REST والترويسات والقاموس الموحد ولقطة التعرض الائتماني |
| **مصفوفة تتبع قواعد العمل** | [reports/BR_TRACEABILITY_MATRIX.md](./reports/BR_TRACEABILITY_MATRIX.md) | ربط 76 قاعدة BR بالمصدر وسيناريو القبول والحالة التنفيذية |
| **مراجع DDD والمعمارية** | [references/README.md](./references/README.md) | فهرس المراجع المعمارية والتنظيمية ومصادرها |
| **تقرير التدقيق المعماري** | [analysis/ARCHITECTURE_AUDIT_REPORT.md](./analysis/ARCHITECTURE_AUDIT_REPORT.md) | سجل التدقيق المستقل، نقاط الانحراف، وإعادة التحقق الحالية |
| **خطط المعالجة المعمارية** | [archive/plans/architecture-remediation/README.md](./archive/plans/architecture-remediation/README.md) | خارطة `ARCH-001` – `ARCH-010` والاعتماديات وبوابة الإغلاق |
| **مرجع التهيئة وتشغيل البيئة** | [operations/configuration-reference.md](./operations/configuration-reference.md) | متغيرات البيئة وقيمها واستعمالها لكل عملية |
| **معمارية المنصة والتشغيل** | [architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md](./architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md) | Outbox والمعاملات والهجرات والمال والعامل والأدوات الإدارية |
| **المراقبة وSLOs** | [operations/observability-and-slos.md](./operations/observability-and-slos.md) | Health وreadiness وcorrelation والسجلات والمقاييس والتنبيهات |
| **عقد أخطاء OpenAPI** | [openapi/v1/errors-contract.md](./openapi/v1/errors-contract.md) | بنية الأخطاء والأكواد الدلالية وحالات HTTP |
| **تدفق O2C وتنسيق الأحداث** | [architecture/O2C_WORKFLOW_AND_EVENT_CHOREOGRAPHY.md](./architecture/O2C_WORKFLOW_AND_EVENT_CHOREOGRAPHY.md) | رحلة المبيعات المتكاملة والـOutbox والمشتركين والارتدادات العكسية |
| **القاموس وثوابت الدقة المالية** | [architecture/GLOSSARY_AND_FINANCIAL_INVARIANTS.md](./architecture/GLOSSARY_AND_FINANCIAL_INVARIANTS.md) | توحيد المصطلحات وقواعد المبالغ العشرية |

## أدلة التشغيل والتقارير

| النوع | الوثائق |
| --- | --- |
| التشغيل والنشر | [deployment-runbook.md](./operations/deployment-runbook.md)، [backup-recovery-runbook.md](./operations/backup-recovery-runbook.md) |
| التشغيل التشخيصي | [dlq-replay-runbook.md](./operations/dlq-replay-runbook.md)، [reconciliation-runbook.md](./operations/reconciliation-runbook.md) |
| التهيئة والمراقبة | [configuration-reference.md](./operations/configuration-reference.md)، [observability-and-slos.md](./operations/observability-and-slos.md) |
| الجاهزية والأدلة | [PHASE6_RELEASE_READINESS.md](./reports/PHASE6_RELEASE_READINESS.md)، [phase6-acceptance-evidence.md](./evidences/phase6-acceptance-evidence.md) |
| التدقيق المعماري | [ARCHITECTURE_AUDIT_REPORT_V2.md](./analysis/ARCHITECTURE_AUDIT_REPORT_V2.md)، [ARCHITECTURE_AUDIT_REPORT.md](./analysis/ARCHITECTURE_AUDIT_REPORT.md) |

---

## 2. قاعدة منع الازدواجية (Single Source of Truth Rule)

1. **تفاصيل كل وحدة** (قواعد العمل `BR-*`، الثوابت، والضوابط التسعة) تُعدّل **فقط** في ملف الوحدة المستقل داخل `docs/analysis/XX-<module>.md`.
2. **الوثيقة الشاملة** (`MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md`) تحتفظ بالملخص التنفيذي ومخططات الاعتماديات وتدفق الأحداث فقط دون تكرار نصوص الوحدات.
3. **المجلدات التشغيلية المخططة للمراحل القادمة:**
   - `docs/archive/plans/`: خطط التنفيذ المؤرشفة، بما فيها الخطط ذات معايير خروج غير مكتملة.
   - `docs/operations/`: أدلة النشر، المراقبة، النسخ الاحتياطي، والاسترداد (المرحلة 6).
   - `docs/reports/` و`docs/evidences/`: تقارير اختبارات المعمارية، اختبارات القبول، وأدلة التشغيل.
