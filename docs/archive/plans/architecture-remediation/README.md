# خارطة التنفيذ المعمارية الشاملة لمعالجة نتائج التدقيق (`ARCH-001` – `ARCH-010`)

> **المرجع التحليلي الرئيسي:** [تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md)  
> **الحالة:** خطة معالجة مرحلية مستقلة لكل مشكلة معمارية  
> **النطاق:** `sales_backend` (`cmd/`, `internal/`, `configs/`, `tests/`, `docs/`)

---

## 1. الغرض من الخطة

تحتوي هذه المجلدات على **9 خطط تنفيذية مستقلة ومفصلة**، تقابل كل خطة منها نتيجة معمارية موثقة في [تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#7-النتائج-التفصيلية-findings)، بحيث يمكن تنفيذها ومتابعتها والتحقق منها بشكل مستقل مع احترام الاعتماديات المتسلسلة بينها.

---

## 2. فهرس الخطط التنفيذية المستقلة

| المعرف | الأولوية | الخطورة | العنوان | المرجع في ملف التحليل | ملف الخطة التنفيذية |
| :--- | :---: | :---: | :--- | :--- | :--- |
| **ARCH-002** | `P0` | `High` | فك ارتباط `fulfillment` و`invoicing` عن `integration` (عزل المصب) | [ARCH-002](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-002--خرق-اتجاه-الاعتماديات-وعزل-المصب-استيراد-fulfillment-وinvoicing-لوحدة-integration) | [ARCH-002-integration-sink-isolation.md](./ARCH-002-integration-sink-isolation.md) |
| **ARCH-003** | `P0` | `High` | إنهاء ازدواجية التنفيذ وتنقية جذور الوحدات من البنية التحتية | [ARCH-003](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-003--ازدواجية-التنفيذ-in-memory-vs-postgres-وانتهاك-نقاء-النطاق-في-الحزم-الجذرية) | [ARCH-003-dual-implementations-and-root-purity.md](./ARCH-003-dual-implementations-and-root-purity.md) |
| **ARCH-001** | `P0` | `Critical` | استعادة حدود ملكية الجداول وإلغاء SQL و`JOIN` العابر للوحدات | [ARCH-001](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-001--انهيار-حدود-ملكية-البيانات-عبر-استعلامات-sql-وjoin-عابرة-للوحدات) | [ARCH-001-table-ownership-and-sql-boundaries.md](./ARCH-001-table-ownership-and-sql-boundaries.md) |
| **ARCH-006** | `P1` | `Medium` | إصلاح `boundaries_test.go` وتفعيل بوابة CI المعمارية | [ARCH-006](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-006--فشل-بوابة-الحوكمة-المعمارية-في-ci-وقصور-أداة-الفحص-الثابت) | [ARCH-006-ci-architecture-gate-and-ast-check.md](./ARCH-006-ci-architecture-gate-and-ast-check.md) |
| **ARCH-004** | `P1` | `High` | حوكمة `security`: RBAC من قاعدة البيانات وأولوية الأدوار وJWT و`WEBHOOK_SECRET` | [ARCH-004](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-004--قصور-معماري-في-security-rbac-ثابت-في-الذاكرة-وتضارب-أولوية-الأدوار-وإهمال-webhook_secret) | [ARCH-004-security-rbac-jwt-webhook.md](./ARCH-004-security-rbac-jwt-webhook.md) |
| **ARCH-005** | `P1` | `Medium` | إغلاق `cmd/worker` المتدرج، تأمين `/metrics`، وتغطية أحداث التحصيل في `acl` | [ARCH-005](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-005--فجوات-دورة-حياة-التشغيل-وتغطية-الأحداث-المحاسبية-worker-httpapi-acl) | [ARCH-005-runtime-lifecycle-and-accounting-events.md](./ARCH-005-runtime-lifecycle-and-accounting-events.md) |
| **ARCH-007** | `P2` | `Medium` | تنظيف حدود `httpapi` و`integration/reconciler` وملفات `doc.go` وتوقيع `RecordDelivery` | [ARCH-007](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-007--تشوه-حدود-الطبقات-في-httpapi-وintegrationreconciler-وملفات-docgo-تنفيذية) | [ARCH-007-httpapi-reconciler-and-doc-files.md](./ARCH-007-httpapi-reconciler-and-doc-files.md) |
| **ARCH-008** | `P2` | `Informational` | توحيد ترجمة أخطاء المجال في `httpapi` إلى أكواد HTTP دلالية | [ARCH-008](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-008--اعتماد-httpapi-على-توثيق-أخطاء-عام-دون-فصل-أخطاء-المجال-في-كل-وحدة) | [ARCH-008-domain-error-mapping.md](./ARCH-008-domain-error-mapping.md) |
| **ARCH-010** | `P1` | `High` | مواءمة التوثيق المعماري مع التنفيذ الفعلي وإغلاق فجوة الحوكمة | [ARCH-010](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-010--انحراف-حاد-بين-التوثيق-المعماري-والتنفيذ-الفعلي-documentation-to-code-drift) | [ARCH-010-documentation-to-code-alignment.md](./ARCH-010-documentation-to-code-alignment.md) |

---

## 3. تسلسل التنفيذ والاعتماديات (Execution Sequence)

```mermaid
flowchart LR
    A2["ARCH-002: عزل integration"] --> A1["ARCH-001: ملكية الجداول وSQL"]
    A3["ARCH-003: نقاء الجذور وإزالة الازدواجية"] --> A1
    A7["ARCH-007: تنظيف doc.go وreconciler و...any"] --> A1
    A1 --> A6["ARCH-006: بوابة CI وboundaries_test"]
    A4["ARCH-004: RBAC/JWT/Webhook"] --> A6
    A5["ARCH-005: Worker/Metrics/ACL Events"] --> A6
    A8["ARCH-008: ترجمة أخطاء المجال"] --> A10["ARCH-010: مواءمة التوثيق والاعتماد"]
    A6 --> A10
```

---

## 4. بوابة التحقق النهائية على مستوى المستودع (Global Verification Gate)

لا تُغلق خارطة المعالجة إلا بنجاح الأوامر التالية جميعها دون استثناء:

1. `go vet ./...`
2. `go test -v ./tests/architecture/...` (نجاح `TestModuleBoundaries` و`TestTableOwnershipContainment` بنسبة 100%)
3. `go test -race ./...`
4. `go build ./cmd/...`
