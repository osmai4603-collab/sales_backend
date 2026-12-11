# المرحلتان `P3` و`P4` — واجهات القوائم والتفاصيل (`GAP-001`) والتكامل النهائي

---

## المرحلة `P3` — توفير واجهات `GET` للقوائم والتفاصيل (`GAP-001`)

- **هدف المرحلة:** تمكين الواجهة من استعراض والبحث واختيار السجلات في جميع مراحل `Order-to-Cash` دون إدخال UUID يدويًا، مع الالتزام الصارم بملكية البيانات (`Data Ownership`) وعزل `tenant_id`/`company_id` (`BR-SEC-01`).

### `P3-01` — توحيد عقد الترقيم والبحث القياسي (`Pagination & Filtering`)

1. **المشكلة التي تحلها:** غياب معيار موحد لمعاملات `GET` للقوائم واستجاباتها (`page`, `page_size`, `total`, `items`).
2. **الهدف الذي تحققه:** تعريف مساعد HTTP مشترك لتحليل معاملات الترقيم (`page >= 1`, `1 <= page_size <= 200`, افتراضي `20`) وبنية استجابة موحدة.
3. **نطاق المهمة:** يشمل `internal/transport/httpapi/` فقط؛ لا يمس `sales_reporting` الحالي للتوافق الخلفي.
4. **خطوات التنفيذ:**
   1. إنشاء helper مشترك لتحليل `page`, `page_size`, `q` (نص بحث اختياري)، `status` (تصفية اختيارية).
   2. رفض القيم غير الصالحة (`page < 1` أو `page_size > 200`) بـ `400 bad_request`.
5. **الاعتماديات:** `P2` (اكتمال جميع مهامها واعتماد المرحلة).
6. **معايير القبول:**
   - [ ] اختبارات وحدة للـ helper تغطي القيم الافتراضية والحدود (`page_size = 200`, `201 -> 400`).

#### `P3-02` — واجهات `GET` للعملاء وعروض الأسعار (`customers`, `quotations`)

1. **المشكلة التي تحلها:** لا توجد قائمة عملاء (`GET /api/v1/customers`) ولا قائمة/تفاصيل لعروض الأسعار (`GET /api/v1/quotations`, `GET /api/v1/quotations/{id}`).
2. **الهدف الذي تحققه:** إتاحة استعراض والبحث في العملاء وعروض الأسعار ضمن نطاق `tenant_id`/`company_id` (`BR-CUST-01..06`, `BR-QUO-01..05`, `BR-SEC-01`).
3. **نطاق المهمة:** يشمل `internal/modules/customers/**`، `internal/modules/quotations/**`، وتسجيل المسارات في `routes.go` بصلاحية `sales.read`.
4. **خطوات التنفيذ:**
   1. إضافة `ListCustomers` في `Public API` لـ `customers` ومستودع PostgreSQL مع تصفية `tenant_id`, `company_id`, `status`, و`q` (الاسم/الكود).
   2. إضافة `ListQuotations` و`GetQuotation` في `Public API` لـ `quotations` ومستودع PostgreSQL مع تصفية `tenant_id`, `company_id`, `customer_id`, `status`.
   3. تسجيل المسارات في `routes.go` وإرجاع `404` عند عدم العثور أو اختلاف النطاق.
5. **الاعتماديات:** `P3-01`.
6. **معايير القبول:**
   - [ ] نجاح `GET /api/v1/customers` و`GET /api/v1/quotations` و`GET /api/v1/quotations/{id}` مع الترقيم وعزل النطاق.
   - [ ] اجتياز `make vet && make test && make phase6`.

- **ملاحظة التوازي:** تتوازى مع `P3-03` و`P3-04` على مستوى `internal/modules/*` وتندمج تتابعيًا في `routes.go`.

#### `P3-03` — واجهات `GET` لأوامر البيع والتسليمات (`orders`, `fulfillment`)

1. **المشكلة التي تحلها:** لا توجد قوائم أو تفاصيل HTTP لأوامر البيع (`orders`) أو التسليمات (`deliveries`) رغم وجود `GetOrderSnapshot` داخليًا.
2. **الهدف الذي تحققه:** كشف `GET /api/v1/orders`, `GET /api/v1/orders/{id}`, `GET /api/v1/deliveries`, `GET /api/v1/deliveries/{id}` (`BR-ORD-01..07`, `BR-FUL-01..05`, `BR-SEC-01`).
3. **نطاق المهمة:** يشمل `internal/modules/orders/**`، `internal/modules/fulfillment/**`، و`routes.go` بصلاحية `sales.read`؛ دون أي `JOIN` عابر للوحدات.
4. **خطوات التنفيذ:**
   1. كشف `ListOrders` و`GetOrder` في `orders` (بما يشمل السطور والاعتمادات `approvals[]` و`requested_by` اللازمة لفحص SoD في الواجهة).
   2. كشف `ListDeliveries` (مع تصفية اختيارية `order_id`) و`GetDelivery` في `fulfillment`.
   3. تسجيل المسارات في `routes.go` مع اختبارات الترقيم وعزل `tenant_id`/`company_id`.
5. **الاعتماديات:** `P3-01`.
6. **معايير القبول:**
   - [ ] إرجاع الأبعاد الأربعة لحالة الأمر والاعتمادات والسطور عبر `GET /api/v1/orders/{id}`.
   - [ ] اجتياز `tests/architecture/boundaries_test.go` و`make test`.

- **ملاحظة التوازي:** تتوازى مع `P3-02` و`P3-04` على مستوى الوحدات.

#### `P3-04` — واجهات `GET` للفواتير والمدفوعات والمرتجعات (`invoicing`, `payments`, `returns`)

1. **المشكلة التي تحلها:** لا توجد مسارات `GET` لقوائم وتفاصيل الفواتير، المدفوعات، والمرتجعات.
2. **الهدف الذي تحققه:** كشف `GET /api/v1/invoices{,/{id}}`, `GET /api/v1/payments{,/{id}}`, `GET /api/v1/returns{,/{id}}` (`BR-INV-01..07`, `BR-PAY-01..06`, `BR-RET-01..05`, `BR-SEC-01`).
3. **نطاق المهمة:** يشمل `invoicing`, `payments`, `returns` و`routes.go` بصلاحية `sales.read`؛ كل وحدة تقرأ جداولها فقط.
4. **خطوات التنفيذ:**
   1. إضافة `ListInvoices`/`GetInvoice` (شاملة `CommercialStatus`, `AccountingStatus`, `CreatedBy`, والإشعارات/السطور).
   2. إضافة `ListPayments`/`GetPayment` (شاملة `allocations[]` والرصيد المتاح للاسترداد/التخصيص).
   3. إضافة `ListReturns`/`GetReturn` (شاملة حالة المرتجع والسطور ورابط الإشعار الدائن عند الإكمال).
5. **الاعتماديات:** `P3-01`.
6. **معايير القبول:**
   - [ ] جميع المسارات الـ6 تعمل بالترقيم وعزل النطاق (`BR-SEC-01`).
   - [ ] اجتياز `make vet && make test && make phase6`.

- **ملاحظة التوازي:** تتوازى مع `P3-02` و`P3-03` على مستوى الوحدات.

---

## المرحلة `P4` — التحقق التكاملي وتحديث العقود والوثائق

- **هدف المرحلة:** إثبات تكامل النظام كاملًا بعد إغلاق `GAP-001`, `GAP-002`, `GAP-005`, `GAP-008`, `GAP-009`, `GAP-015`، وتحديث عقود OpenAPI ووثائق UX.

### `P4-01` — تحديث `openapi.yaml` واجتياز بوابة التحقق الشاملة

1. **المشكلة التي تحلها:** الحاجة لمطابقة العقد الرسمي `openapi.yaml` مع كافة المسارات والنماذج الجديدة والتحقق من عدم وجود انحدار.
2. **الهدف الذي تحققه:** عقد `openapi.yaml` محدث بالكامل واجتياز `make vet && make test && make build && make phase6`.
3. **نطاق المهمة:** يشمل `docs/openapi/v1/openapi.yaml` واختبارات الانحدار والمعمارية.
4. **خطوات التنفيذ:**
   1. توثيق مسارات `GET` الجديدة و`GET /api/v1/uoms` وعقد `AllocatePayment` النظيف وصلاحيات `RejectReturn`/`Cashier` وسلوك `Idempotency-Key` في `openapi.yaml`.
   2. تشغيل `make vet`، `make test`، `make build`، و`make phase6` وتوثيق النتائج الفعلية.
5. **الاعتماديات:** `P3` (اكتمال جميع مهامها واعتماد المرحلة).
6. **معايير القبول:**
   - [ ] خروج `0` لجميع أوامر `make vet`, `make test`, `make build`, `make phase6`.
   - [ ] عدم وجود أي مسار أو صلاحية متعارضة بين `routes.go` و`openapi.yaml`.

#### `P4-02` — تحديث جاهزية `docs/ui-requirements/` و`docs/ux/`

1. **المشكلة التي تحلها:** وثائق `docs/ux/` و`docs/ui-requirements/` لا تزال تعلم `REL-002` و`REL-003` بأنها `Not ready` / `Blocked` بسبب الفجوات التي أُغلقت.
2. **الهدف الذي تحققه:** تحديث حالة الجاهزية ومصفوفة التتبع وسجل المخاطر في `docs/ux/` بعد التحقق الفعلي من إغلاق الفجوات.
3. **نطاق المهمة:** يشمل `docs/ux/00-overview.md`, `03-information-architecture.md`, `04-navigation-and-flows.md`, `05-screen-specifications.md`, `decision-log.md`, `traceability.md`.
4. **خطوات التنفيذ:**
   1. إغلاق `UX-RISK-001`..`006` و`UX-CONF-001`, `004`, `005`, `006` بناءً على أدلة `ARD-P1..P4`.
   2. ترقية شاشات `UX-SCR-002`, `003` (Create), `006`..`009`, `011` وإعادة تقييم الجاهزية الكلية لـ `REL-002` و`REL-003`.
5. **الاعتماديات:** `P4-01`.
6. **معايير القبول:**
   - [ ] تطابق حالة كل شاشة ورحلة في `docs/ux/` مع أدلة التنفيذ الفعلية.
