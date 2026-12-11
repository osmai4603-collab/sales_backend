# الخطة التنفيذية — معالجة فجوات Backend الحرجة لدعم واجهة المستخدم (`backend_ui_gaps_remediation`)

- **نوع الخطة:** `backend_ui_gaps_remediation`
- **الغرض:** معالجة الفجوات الخلفية الحرجة والعالية (`GAP-001`, `GAP-005`, `GAP-002`, `GAP-008`, `GAP-009`, `GAP-015`) لتمكين إطلاق رحلة `Order-to-Cash` الكاملة (`REL-002` و`REL-003`) عبر واجهة الويب دون المساس بقواعد العمل أو ضوابط Modular Monolith.
- **المرجع:**
  - [`docs/ui-requirements/06-nfr-priorities-and-gaps.md`](../../ui-requirements/06-nfr-priorities-and-gaps.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ux/00-overview.md`](../../ux/00-overview.md) (`v0.3.0`) و[`docs/ux/decision-log.md`](../../ux/decision-log.md) (`v0.3.0`)
  - [`docs/MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md`](../../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md)
  - [`docs/reports/BR_TRACEABILITY_MATRIX.md`](../../reports/BR_TRACEABILITY_MATRIX.md)
- **تاريخ الإنشاء:** `2026-12-11`
- **آخر تحديث:** `2026-12-11`

## هيكل ملفات الخطة

1. [`00-master-plan.md`](00-master-plan.md) — المراحل، حالة المهام، الاعتماديات، التوازي، الملكية، بوابات السلامة، واعتماد المراحل.
2. [`01-business-rules-and-governance.md`](01-business-rules-and-governance.md) — قواعد العمل الإلزامية (`BR-*`) وضوابط Modular Monolith التسعة.
3. [`02-phase1-contracts-and-rbac.md`](02-phase1-contracts-and-rbac.md) — تفاصيل مهام المرحلة `P1` (`GAP-008`, `GAP-015`, `GAP-009`, `GAP-002`).
4. [`03-phase2-idempotency-and-safety.md`](03-phase2-idempotency-and-safety.md) — تفاصيل مهام المرحلة `P2` (`GAP-005`: HTTP `Idempotency-Key`).
5. [`04-phase3-4-read-apis-and-integration.md`](04-phase3-4-read-apis-and-integration.md) — تفاصيل مهام `P3` (`GAP-001`: واجهات `GET` للقوائم والتفاصيل) و`P4` (التكامل الشامل وتحديث العقود والوثائق).

---

## 0. بوابات السلامة وفحص ما قبل التنفيذ (`execution-safety` Preflight)

- **الفرع والمستودع (`git status --short --branch`):** `main...origin/main [ahead 7]` (آخر commit: `fc1bf91`).
- **تغييرات سابقة يجب حمايتها (`Preserved Pre-existing Changes`):**
  - تعديلات المستخدم/الفريق في `.agent/skills/ux-experience-design-planner/*`
  - حزمة التصميم UX الجديدة في `docs/ux/*`
  - **قاعدة إلزامية:** يُحظر تعديل أو مسح أو التراجع عن هذه الملفات أثناء تنفيذ مهام Backend إلا ضمن `P4-02` بعد إتمام المهام البرمجية.
- **أوامر خط الأساس الإلزامية (`make`):** `make vet`، `make test`، `make build`، `make phase6` (اختبارات الوحدة والمعمارية والسباق). يجب تشغيلها قبل البدء بأي تعديل فعلي وتسجيل نتائجها.
- **قالب التسليم:** كل مهمة تُسلم مع سجل بوابات `G0`–`G8` (`execution-gates.md`) وحزمة تسليم متوافقة مع `handoff-contract.yaml` وتقرير ARD في `docs/ard/ARD-<task-id>.md`.

---

## 1. المراحل

| المرحلة | الهدف | المهام | الاعتماديات |
| --- | --- | --- | --- |
| `P1` | حسم تعارضات الصلاحيات وإصلاح العقود المعيبة (`GAP-008`, `GAP-015`, `GAP-009`, `GAP-002`) | `P1-01`, `P1-02`, `P1-03`, `P1-04` | لا شيء (تتطلب موافقات الأمن/المنتج على `P1-01` و`P1-02`) |
| `P2` | فرض عدم التكرار على طبقة HTTP (`GAP-005`: `Idempotency-Key`) للعمليات المالية والإنشائية | `P2-01`, `P2-02`, `P2-03` | `P1` (اكتمال جميع مهامها واعتماد المرحلة) |
| `P3` | توفير واجهات `GET` للقوائم والتفاصيل مع الترقيم وعزل النطاق (`GAP-001`) | `P3-01`, `P3-02`, `P3-03`, `P3-04` | `P2` (اكتمال جميع مهامها واعتماد المرحلة) |
| `P4` | التحقق التكاملي والمعماري، تحديث `openapi.yaml`، وتحديث جاهزية `docs/ux/` و`docs/ui-requirements/` | `P4-01`, `P4-02` | `P3` (اكتمال جميع مهامها واعتماد المرحلة) |

---

## 2. حالة المهام

| المهمة | المرحلة | الحالة | الاعتماديات | سبب الحجب/الإجراء المطلوب | ملف ARD |
| --- | --- | --- | --- | --- | --- |
| `P1-01` | `P1` | منفذة ومتحققة | لا شيء | القرار المعتمد: `sales.approve` للرفض | `docs/ard/ARD-P4-01.md` |
| `P1-02` | `P1` | منفذة ومتحققة | لا شيء | القرار المعتمد: `sales.payment.record` للكاشير | `docs/ard/ARD-P4-01.md` |
| `P1-03` | `P1` | منفذة ومتحققة | لا شيء | العقد النظيف في routes ومحرّك الخدمة | `docs/ard/ARD-P4-01.md` |
| `P1-04` | `P1` | منفذة ومتحققة | لا شيء | `GET /api/v1/uoms` متاح ومحدود النطاق | `docs/ard/ARD-P4-01.md` |
| `P2-01` | `P2` | منفذة ومتحققة | `P1` | جدول والهجرة 0018 | `docs/ard/ARD-P4-01.md` |
| `P2-02` | `P2` | منفذة ومتحققة | `P2-01` | Middleware HTTP وReplay protection | `docs/ard/ARD-P4-01.md` |
| `P2-03` | `P2` | منفذة ومتحققة | `P2-02` | اختبارات وتوثيق 400/409 | `docs/ard/ARD-P4-01.md` |
| `P3-01` | `P3` | منفذة ومتحققة | `P2` | مساعد pagination موحد | `docs/ard/ARD-P4-01.md` |
| `P3-02` | `P3` | منفذة ومتحققة | `P3-01` | قوائم العملاء وعروض الأسعار | `docs/ard/ARD-P4-01.md` |
| `P3-03` | `P3` | منفذة ومتحققة | `P3-01` | قوائم الأوامر والتسليمات | `docs/ard/ARD-P4-01.md` |
| `P3-04` | `P3` | منفذة ومتحققة | `P3-01` | قوائم الفواتير والمدفوعات والمرتجعات | `docs/ard/ARD-P4-01.md` |
| `P4-01` | `P4` | منفذة ومتحققة | `P3` | contract test وvet/test/build/phase6 أخضر | `docs/ard/ARD-P4-01.md` |
| `P4-02` | `P4` | منفذة بحزم تسليمية | `P4-01` | تحديث جاهزية UX دون اعتماد مستقل للمستخدم/UX | `docs/ard/ARD-P4-02.md` |

---

## 3. الاعتماديات والتوازي

### 3.1 خريطة الاعتماديات

| المهمة | تعتمد على |
| --- | --- |
| `P1-01`, `P1-02`, `P1-03`, `P1-04` | لا شيء |
| `P2-01` | `P1` (اكتمال جميع مهامها واعتماد المرحلة) |
| `P2-02` | `P2-01` |
| `P2-03` | `P2-02` |
| `P3-01` | `P2` (اكتمال جميع مهامها واعتماد المرحلة) |
| `P3-02`, `P3-03`, `P3-04` | `P3-01` |
| `P4-01` | `P3` (اكتمال جميع مهامها واعتماد المرحلة) |
| `P4-02` | `P4-01` |

### 3.2 مجموعات التنفيذ المتوازي المرشحة

| المجموعة | المهام | اعتمادياتها | التداخل والقيود | حالة السماح بالتوازي |
| --- | --- | --- | --- | --- |
| `G-P1` | `P1-01`, `P1-02`, `P1-03`, `P1-04` | لا توجد اعتماديات بينها | تتشارك `P1-01`, `P1-03`, `P1-04` في ملف `internal/transport/httpapi/routes.go` و`docs/openapi/v1/openapi.yaml` | **مسموح على مستوى الوحدات (`internal/modules/*` و`migrations/*`)، وتتابعي عند تسجيل `routes.go` و`openapi.yaml` عبر مسؤول الدمج** |
| `G-P3` | `P3-02`, `P3-03`, `P3-04` | تعتمد جميعها على `P3-01` | مستقلة تمامًا على مستوى `internal/modules/*`، وتلتقي في `routes.go` و`openapi.yaml` | **مسموح على مستوى الوحدات، وتتابعي عند دمج `routes.go` و`openapi.yaml`** |

### 3.3 ملكية الملفات والتنسيق والدمج

| المهمة | الملفات/الحزم التي تملك حق تعديلها | الملفات المشتركة المحظور تعديلها دون تنسيق | مسؤول التنسيق/الدمج |
| --- | --- | --- | --- |
| `P1-01` | `internal/modules/returns/**` | `internal/transport/httpapi/routes.go`, `docs/openapi/v1/openapi.yaml` | منسق التنفيذ |
| `P1-02` | `migrations/<new>_cashier_rbac.sql`, اختبارات الأمن في `internal/modules/security/**` | `migrations/0001_security_and_audit.sql` (ممنوع تعديل هجرة مطبقة؛ تُضاف هجرة جديدة) | منسق التنفيذ |
| `P1-03` | `internal/modules/payments/**` | `internal/transport/httpapi/routes.go`, `docs/openapi/v1/openapi.yaml` | منسق التنفيذ |
| `P1-04` | `internal/modules/catalog/**` | `internal/transport/httpapi/routes.go`, `docs/openapi/v1/openapi.yaml` | منسق التنفيذ |
| `P2-01..03` | `migrations/<new>_http_idempotency.sql`, `internal/transport/httpapi/middleware/**` | `internal/transport/httpapi/routes.go`, `docs/openapi/v1/openapi.yaml` | منسق التنفيذ |
| `P3-01` | `internal/transport/httpapi/pagination.go` (أو ما يعادله) | `internal/transport/httpapi/routes.go` | منسق التنفيذ |
| `P3-02` | `internal/modules/customers/**`, `internal/modules/quotations/**` | `internal/transport/httpapi/routes.go`, `docs/openapi/v1/openapi.yaml` | منسق التنفيذ |
| `P3-03` | `internal/modules/orders/**`, `internal/modules/fulfillment/**` | `internal/transport/httpapi/routes.go`, `docs/openapi/v1/openapi.yaml` | منسق التنفيذ |
| `P3-04` | `internal/modules/invoicing/**`, `internal/modules/payments/**`, `internal/modules/returns/**` | `internal/transport/httpapi/routes.go`, `docs/openapi/v1/openapi.yaml` | منسق التنفيذ |
| `P4-01` | `docs/openapi/v1/openapi.yaml`, `tests/**` | — | منسق التنفيذ |
| `P4-02` | `docs/ui-requirements/*`, `docs/ux/*` | — | منسق التنفيذ |

---

## 4. اعتماد المراحل وإدارة التغييرات

### 4.1 معايير اعتماد المرحلة

| المرحلة | معايير الاعتماد الإلزامية | الدليل المطلوب |
| --- | --- | --- |
| `P1` | إغلاق `P1-01..04` + تقارير ARD + `make vet && make test && make phase6` | مخرجات الأوامر + تقارير `docs/ard/ARD-P1-*.md` |
| `P2` | إغلاق `P2-01..03` + اختبارات تكرار الطلب وتعارض payload + `make vet && make test && make phase6` | نتائج الاختبارات + `docs/ard/ARD-P2-*.md` |
| `P3` | إغلاق `P3-01..04` + اختبارات عزل `tenant_id`/`company_id` والترقيم + اجتياز `tests/architecture/boundaries_test.go` | نتائج `make phase6` + `docs/ard/ARD-P3-*.md` |
| `P4` | تطابق `openapi.yaml` مع `routes.go` + اجتياز `make vet && make test && make build && make phase6` + تحديث `docs/ux/` | سجل البناء والاختبارات + `docs/ard/ARD-P4-*.md` |

### 4.2 سجل اعتماد المراحل

| المرحلة | الحالة | تاريخ التحقق | الأدلة والنتائج | النواقص/المخاطر |
| --- | --- | --- | --- | --- |
| `P1` | منفذة ومتحققة محليًا | 2026-12-11 | make vet/test/phase6 أخضر؛ migrations تحتاج تطبيق Sandbox | Sandbox migration binary blocker؛ مستقل عن code gates |
| `P2` | منفذة ومتحققة محليًا | 2026-12-11 | make vet/test/build/phase6 أخضر | Sandbox migration غير مطبق بسبب missing ./migrate binary |
| `P3` | منفذة ومتحققة محليًا | 2026-12-11 | make vet/test/build/phase6 أخضر | يحتاج review live DB integration |
| `P4` | منفذة بوثائق ومختبرات contract | 2026-12-11 | contract test وphase6 أخضر؛ ARD/handoff/gates | مراجعة بشرية مستقلة واعتماد merge مطلوبان |

### 4.3 سجل تغييرات الخطة

| المعرّف | التاريخ | التغيير وسببه | الأثر على النطاق/الاعتماديات/التوازي/المخاطر | الموافقة | الحالة |
| --- | --- | --- | --- | --- | --- |
| — | — | لا توجد تغييرات بعد إنشاء الخطة (`2026-12-11`). | — | — | — |
