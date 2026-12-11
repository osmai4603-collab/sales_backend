# المرحلة `P1` — حسم تعارضات الصلاحيات وإصلاح العقود المعيبة

- **هدف المرحلة:** إزالة الموانع الفورية ذات الأولوية العالية (`GAP-008`, `GAP-015`, `GAP-009`, `GAP-002`) وضمان تطابق العقود مع قواعد العمل.

---

#### `P1-01` — حسم وتوحيد صلاحية رفض المرتجع (`GAP-008`)

1. **المشكلة التي تحلها:** المسار `POST /api/v1/returns/{id}/reject` يفرض `sales.modify` في [`routes.go`](../../../internal/transport/httpapi/routes.go#L468) بينما يوثق [`openapi.yaml`](../../openapi/v1/openapi.yaml#L510) صلاحية `sales.approve`، مما يحظر زر/إجراء `RejectReturn` في الواجهة (`UIR-032`).
2. **الهدف الذي تحققه:** توحيد الصلاحية المطلوبة لرفض المرتجع بين `routes.go` و`openapi.yaml` مع الالتزام بـ `BR-RET-03`, `BR-SEC-01`, `BR-AUD-01`.
3. **نطاق المهمة:** يشمل الحصول على قرار الأمن/المنتج، وتحديث `routes.go` و`openapi.yaml` واختبارات RBAC للمرتجعات؛ لا يشمل تغيير آلة حالات المرتجع (`STA-014..018`).
4. **خطوات التنفيذ:**
   1. استلام قرار صريح من Security/Product باعتماد `sales.approve` (الموصى به لتناظره مع `ApproveReturn`) أو `sales.modify`.
   2. تحديث تسجيل المسار في `internal/transport/httpapi/routes.go:468` (إذا تقرر `sales.approve`) أو تحديث `x-rbac` في `docs/openapi/v1/openapi.yaml:510`.
   3. إضافة/تحديث اختبار HTTP + RBAC يثبت السماح للمخول والرفض (`403`) لغير المخول.
5. **الاعتماديات:** لا شيء (يتطلب قرار Security/Product قبل التعديل).
6. **معايير القبول:**
   - [ ] تطابق الصلاحية بين `routes.go:468` و`openapi.yaml:510`.
   - [ ] نجاح اختبار `403` عند غياب الصلاحية و`200` عند توفرها ضمن `tenant_id`/`company_id` الصحيحين.
   - [ ] اجتياز `make vet && make test`.

- **ملاحظة التوازي:** تتشارك مع `P1-03` و`P1-04` في `routes.go` و`openapi.yaml`؛ يُنفذ دمج هذه الملفات تتابعيًا عبر منسق التنفيذ.

---

#### `P1-02` — مراجعة ومعالجة صلاحيات `Cashier` (`GAP-015`)

1. **المشكلة التي تحلها:** دور `Cashier` يملك `sales.read` فقط في [`0001_security_and_audit.sql`](../../../migrations/0001_security_and_audit.sql#L84)، بينما يتطلب تسجيل المدفوعات والمقدمات `sales.modify` في `routes.go:353,390`، مما يمنع الكاشير الفعلي من التحصيل.
2. **الهدف الذي تحققه:** تمكين `Cashier` من تسجيل الدفعات/المقدمات (وفق قرار الأمن/المنتج) دون كسر مبدأ أقل صلاحية (`BR-SEC-01`, `BR-SEC-02`).
3. **نطاق المهمة:** يشمل إنشاء هجرة SQL جديدة (`migrations/0017_cashier_permissions.sql`) وتحديث `routes.go` و`openapi.yaml` إن تقرر فصل صلاحية مثل `payment.record`، أو ربط `sales.modify`؛ لا يشمل تعديل `0001_security_and_audit.sql`.
4. **خطوات التنفيذ:**
   1. استلام قرار Security/Product: (أ) منح `Cashier` صلاحية مخصصة `sales.payment.record` / `payment.create` وفصلها في `routes.go` عن تعديل الأوامر/العملاء، أو (ب) منحه `sales.modify`.
   2. إنشاء هجرة جديدة `migrations/0017_*.sql` لتحديث `seed_standard_security_roles` وتطبيقها على الأدوار القائمة بأمان (`ON CONFLICT DO NOTHING`).
   3. تحديث اختبارات RBAC في `internal/modules/security` للتحقق من صلاحيات `Cashier` ومنع صلاحيات `sales.approve`.
5. **الاعتماديات:** لا شيء (يتطلب قرار Security/Product قبل التعديل).
6. **معايير القبول:**
   - [ ] عدم تعديل `0001_security_and_audit.sql`؛ التغيير في هجرة جديدة متوافقة مع `make sandbox-migrate`.
   - [ ] نجاح `Cashier` في تسجيل دفعة/مقدمة (`POST /api/v1/payments`, `POST /api/v1/advances`) وبقاؤه ممنوعًا من `sales.approve`.
   - [ ] اجتياز `make vet && make test`.

---

#### `P1-03` — إصلاح عقد `AllocatePayment` (`GAP-009`)

1. **المشكلة التي تحلها:** المسار `POST /api/v1/payments/{id}/allocate` في [`routes.go`](../../../internal/transport/httpapi/routes.go#L366-L389) يعرف DTO مختلطًا (`PascalCase` و`snake_case`) ويطلب `customer_id`, `company_id`, `Currency`, `CommercialStatus`, `OpenBalance` من العميل ويتجاهل معظمها في الخادم، مما يحظر `UIR-022`.
2. **الهدف الذي تحققه:** تنظيف العقد ليقبل مدخلات دنيا آمنة (`invoice_id`, `amount`, و`allocation_id` اختياري) مع استرجاع بيانات الفاتورة والدفعة من الوحدات المالكة (`BR-PAY-01`, `BR-PAY-02`, `BR-PAY-03`, `BR-AUD-01`).
3. **نطاق المهمة:** يشمل `internal/modules/payments/**` و`routes.go:366-389` و`openapi.yaml`؛ يُحظر أي استعلام SQL مباشر من `payments` على جداول `invoicing` (تُستخدم `Public API` لوحدة `invoicing`).
4. **خطوات التنفيذ:**
   1. تعريف struct طلب نظيف بوسوم `snake_case` (`invoice_id`, `amount`, `allocation_id` اختياري).
   2. داخل خدمة `payments`، جلب تفاصيل الفاتورة عبر `Public API` الخاصة بـ `invoicing` للتحقق من `CustomerID`, `CompanyID`, `Currency`, `CommercialStatus == COMMERCIAL_POSTED`, و`OpenBalance` (`BR-PAY-01`, `BR-PAY-02`).
   3. التحقق من أن إجمالي التخصيصات لا يتجاوز مبلغ الدفعة (`BR-PAY-03`).
   4. كتابة اختبارات وحدة وتكامل للنجاح، وتجاوز الرصيد (`409`/`422`)، واختلاف العملة/العميل، والفاتورة غير المرحلة.
5. **الاعتماديات:** لا شيء.
6. **معايير القبول:**
   - [ ] قبول `invoice_id` و`amount` فقط بوسوم `snake_case` واضحة وتجاهل/رفض الحقول المزيفة.
   - [ ] التحقق الفعلي من `BR-PAY-01..03` عبر `Public API` دون SQL عابر للوحدات.
   - [ ] اجتياز `make vet && make test && make phase6`.

- **ملاحظة التوازي:** تتشارك مع `P1-01` و`P1-04` في `routes.go` و`openapi.yaml`.

---

#### `P1-04` — إضافة نقطة نهاية `GET /api/v1/uoms` (`GAP-002`)

1. **المشكلة التي تحلها:** إنشاء منتج يتطلب `BaseUOMID` موجودًا في `units_of_measure`، ولا يوجد HTTP endpoint لجلب وحدات القياس، مما يعطل إنشاء المنتجات (`UIR-007`).
2. **الهدف الذي تحققه:** كشف `GET /api/v1/uoms` مقيدًا بنطاق `tenant_id`/`company_id` وصلاحية `sales.read` (`BR-CAT-02`, `BR-SEC-01`).
3. **نطاق المهمة:** يشمل `internal/modules/catalog/**`، `routes.go`، و`openapi.yaml`؛ لا يشمل إنشاء/تعديل UOMs عبر HTTP.
4. **خطوات التنفيذ:**
   1. إضافة `ListUOMs(ctx)` في واجهة `catalog` العامة ومستودع PostgreSQL الخاص بها (مع تصفية `tenant_id`, `company_id`).
   2. تسجيل `GET /api/v1/uoms` بصلاحية `sales.read` في `routes.go` وتوثيقه في `openapi.yaml`.
   3. إضافة اختبارات وحدة وتكامل تتحقق من عزل النطاق (`BR-SEC-01`) وإرجاع الوحدات المتاحة.
5. **الاعتماديات:** لا شيء.
6. **معايير القبول:**
   - [ ] `GET /api/v1/uoms` يرجع `200` بقائمة وحدات القياس بصيغة JSON متسقة ضمن نطاق `tenant_id`/`company_id`.
   - [ ] اجتياز `make vet && make test && make phase6`.

- **ملاحظة التوازي:** تتشارك مع `P1-01` و`P1-03` في `routes.go` و`openapi.yaml`.

---

## سجل بوابات التنفيذ الأولي للمرحلة `P1`

| Gate | الحالة | وقت الفحص | المنفذ | الأمر/الإجراء | رمز الخروج | مرجع الدليل | القيود/الخطوة التالية |
| --- | --- | --- | --- | --- | --- | --- | --- |
| G0 Context | NOT_RUN | — | — | — | — | — | تثبيت قرارات `P1-01` و`P1-02` |
| G1 Repository | NOT_RUN | — | — | — | — | — | حماية `.agent/` و`docs/ux/` |
| G2 Ownership | NOT_RUN | — | — | — | — | — | تنسيق `routes.go` و`openapi.yaml` |
| G3 Risk | NOT_RUN | — | — | — | — | — | فحص RBAC والمدفوعات |
| G4 Change | NOT_RUN | — | — | — | — | — | — |
| G5 Verification | NOT_RUN | — | — | — | — | — | `make vet && make test && make phase6` |
| G6 Independent Review | NOT_RUN | — | — | — | — | — | — |
| G7 Integration | NOT_RUN | — | — | — | — | — | — |
| G8 Handoff | NOT_RUN | — | — | — | — | — | إصدار `ARD-P1-01..04` |
