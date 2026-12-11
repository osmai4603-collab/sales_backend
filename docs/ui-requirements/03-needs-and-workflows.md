# 5. User Needs and Workflows

## 5.1 User Need and Validation Register

> **تنبيه منهجي:** لا يحتوي المستودع على مقابلات مستخدمين أو أبحاث UX أو قرارات منتج معتمدة. لذلك فإن جميع الاحتياجات التالية مستنتجة من قدرات النظام (`Inferred`) وحالة التحقق منها **Unvalidated** حتى يؤكدها Product Owner وأصحاب الأعمال.

| Need ID | User group | Need/outcome | Validation ID/status | Validation basis | Scope/limitations | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `NEED-001` | `ACT-001`, `ACT-002` | تسجيل عميل جديد والتحقق من حالته وأهليته للبيع الآجل (وجود عنوان فوترة افتراضي) | `VAL-001` / **Unvalidated** | مستنتج من `CAP-001` و`EVD-005` | لا توجد قائمة عملاء `GET /api/v1/customers` | Unassigned (Product) |
| `NEED-002` | `ACT-001`, `ACT-002`, `ACT-003` | تصفح المنتجات القابلة للبيع وإضافة أصناف جديدة | `VAL-002` / **Unvalidated** | مستنتج من `CAP-002` و`EVD-006` | لا يوجد endpoint لجلب وحدات القياس `BaseUOMID` | Unassigned (Product) |
| `NEED-003` | `ACT-001`, `ACT-002`, `ACT-003` | احتساب إجماليات السطور والخصومات والضرائب ومعرفة ما إذا كان الخصم يتطلب اعتماد مدير | `VAL-003` / **Unvalidated** | مستنتج من `CAP-003` و`EVD-007` | مدعوم بالكامل عبر `OPR-010` | Unassigned (Product) |
| `NEED-004` | `ACT-001`, `ACT-002` | إنشاء عرض سعر وتأكيده قبل انتهاء صلاحيته | `VAL-004` / **Unvalidated** | مستنتج من `CAP-004` و`EVD-008` | إرسال/إلغاء/تحويل عرض السعر غير مكشوفة | Unassigned (Product) |
| `NEED-005` | `ACT-001`, `ACT-002` | إنشاء أمر بيع، متابعة اعتمادات الخصم/الائتمان، تأكيد الأمر أو إلغاؤه | `VAL-005` / **Unvalidated** | مستنتج من `CAP-005` و`EVD-009` | لا توجد شاشة قائمة/تفاصيل أوامر بدون `GET` | Unassigned (Product) |
| `NEED-006` | `ACT-002` | تسجيل تسليم بضاعة (جزئي أو كلي) لأمر مؤكد | `VAL-006` / **Unvalidated** | مستنتج من `CAP-006` و`EVD-011` | يتطلب معرفة `order_id` و`order_line_id` | Unassigned (Product) |
| `NEED-007` | `ACT-001`, `ACT-002` | إنشاء فاتورة، اعتمادها وترحيلها (مع احترام SoD)، وإصدار إشعارات دائن/مدين | `VAL-007` / **Unvalidated** | مستنتج من `CAP-007` و`EVD-012` | لا توجد شاشة قائمة/تفاصيل فواتير | Unassigned (Product) |
| `NEED-008` | `ACT-002` (و`ACT-004` مستقبلاً) | تسجيل دفعة أو دفعة مقدمة وتخصيصها على فواتير مرحلة أو تسجيل استرداد | `VAL-008` / **Unvalidated** | مستنتج من `CAP-008` و`EVD-013` | `AllocatePayment` محظور بعقد غير متسق (`GAP-009`) | Unassigned (Product) |
| `NEED-009` | `ACT-001`, `ACT-002` | تقديم طلب إرجاع ومراجعته (اعتماد، فحص، إكمال، أو رفض) | `VAL-009` / **Unvalidated** | مستنتج من `CAP-009` و`EVD-014` | `RejectReturn` محظور لتضارب RBAC (`GAP-008`) | Unassigned (Product) |
| `NEED-010` | `ACT-001`..`ACT-005` | متابعة ملخص المبيعات، متأخرات التسليم/الفوترة، وأعمار الديون التجارية | `VAL-010` / **Unvalidated** | مستنتج من `CAP-010` و`EVD-015` | يعتمد على إسقاطات غير متزامنة | Unassigned (Product) |

---

## 5.2 User Workflows (`WF-001`..`WF-010`)

### `WF-001` — إدارة العميل والتحقق من أهليته للبيع

- **User outcome:** تسجيل عميل جديد، عرض ملفه، أو تعليق/حظر/تفعيل حالته.
- **Primary actor:** `ACT-001` (إنشاء/قراءة)، `ACT-002` (تغيير الحالة).
- **Validation status:** **Unvalidated** (`VAL-001`).
- **Preconditions:** جلسة JWT صالحة بنطاق `tenant_id` و`company_id`.
- **Entry point:** إدخال معرّف العميل (UUID) أو فتح نموذج إنشاء عميل.
- **Main path:** (1) يدخل المستخدم بيانات العميل (`CustomerCode`, `CustomerRef`, `Name`, `DefaultCurrency`, `PaymentTermsDays`, و`Address` اختياري مع `IsBillingDefault`). (2) يرسل الطلب إلى `OPR-004`. (3) يعرض النظام ملف العميل الناتج (`OPR-005`). (4) يمكن للمدير تغيير الحالة عبر `OPR-006`.
- **Alternative paths:** إنشاء عميل بدون عنوان افتراضي ينجح لكنه يمنع البيع الآجل لاحقاً (`ValidateDeferredActivation`).
- **Business rules:** `DefaultCurrency` من 3 أحرف؛ `PaymentTermsDays >= 0`؛ حالات العميل `Active`/`Suspended`/`Blocked`.
- **State changes:** `Active` ↔ `Suspended` / `Blocked` (`STA-001`, `STA-002`).
- **Timing:** Immediate.
- **Failure and recovery:** `422` (`unprocessable_entity`) عند نقص الحقول؛ `404` عند عدم وجود العميل. لا يوجد `Idempotency-Key` في HTTP (`GAP-005`).
- **Backend mapping:** `OPR-004` (`CTR-001`), `OPR-005` (`CTR-002`), `OPR-006` (`CTR-003`).
- **Evidence:** `EVD-002`, `EVD-005`.
- **Acceptance criteria:** `AC-001`, `AC-002`, `AC-003`.
- **Priority/release:** Must / `REL-002` (مشروط بـ `GAP-001`, `GAP-005`, `GAP-010`).

### `WF-002` — استعراض وإدارة كتالوج المنتجات

- **User outcome:** استعراض المنتجات القابلة للبيع، عرض تفاصيل منتج، أو إضافة منتج جديد.
- **Primary actor:** `ACT-001`..`ACT-005` (قراءة)، `ACT-002` (إنشاء).
- **Validation status:** **Unvalidated** (`VAL-002`).
- **Preconditions:** جلسة JWT صالحة؛ لإنشاء منتج يلزم `BaseUOMID` صالح في `units_of_measure`.
- **Entry point:** قائمة الكتالوج (`SCR-003`).
- **Main path:** (1) تجلب الواجهة القائمة من `OPR-009`. (2) يختار المستخدم منتجاً لعرض تفاصيله عبر `OPR-008`. (3) عند الإنشاء (`OPR-007`) يدخل `SKU`, `ItemRef`, `Name`, `ItemType` (`GOODS`/`SERVICE`), `BaseUOMID`, `TaxCode`, `IsSellable`.
- **Alternative paths:** إخفاء زر "إضافة منتج" عن الأدوار التي لا تملك `sales.modify`.
- **Business rules:** إذا كان `IsSellable == true` يجب توفير `TaxCode`.
- **State changes:** إنشاء سجل منتج جديد (تعطيل المنتج غير متاح عبر HTTP).
- **Timing:** Immediate.
- **Failure and recovery:** `422` عند `UOM` غير موجود أو `TaxCode` مفقود؛ `404` لمنتج غير موجود.
- **Backend mapping:** `OPR-007` (`CTR-004`), `OPR-008` (`CTR-005`), `OPR-009` (`CTR-006`).
- **Evidence:** `EVD-002`, `EVD-006`.
- **Acceptance criteria:** `AC-004`, `AC-005`.
- **Priority/release:** Must (`OPR-008`, `OPR-009` في `REL-001`) / Should (`OPR-007` في `REL-002`).

### `WF-003` — محاكاة التسعير وفحص حد الخصم

- **User outcome:** احتساب الإجمالي والخصومات والضرائب لسطور مقترحة قبل إنشاء عرض سعر أو أمر.
- **Primary actor:** `ACT-001`, `ACT-002`, `ACT-003`.
- **Validation status:** **Unvalidated** (`VAL-003`).
- **Preconditions:** صلاحية `sales.read`.
- **Entry point:** شاشة حاسبة التسعير (`SCR-004`).
- **Main path:** (1) يحدد المستخدم العملة، السطور (`ProductID`, `Quantity`, `UnitPrice`, `LineDiscountPct`, `TaxRate`)، ونسبة خصم المستند. (2) يرسل إلى `OPR-010`. (3) تعرض الواجهة التفصيل لكل سطر والإجماليات ومؤشر `RequiresDiscountApproval`.
- **Business rules:** تقريب العملات (`CurrencyPlaces`: 3 أرقام لـ BHD/IQD/JOD/KWD/LYD/OMR/TND، 0 لـ JPY/KRW/VND، 2 لغيرها)؛ كمية > 0؛ خصم بين 0 و100.
- **Timing:** Immediate (حساب بدون حفظ).
- **Backend mapping:** `OPR-010` (`CTR-007`).
- **Evidence:** `EVD-002`, `EVD-007`.
- **Acceptance criteria:** `AC-006`, `AC-007`.
- **Priority/release:** Should / `REL-001`.

### `WF-004` — إنشاء وتأكيد عرض السعر

- **User outcome:** إنشاء عرض سعر لعميل وتأكيده قبل انتهاء صلاحيته.
- **Primary actor:** `ACT-001` (إنشاء)، `ACT-002` (تأكيد).
- **Validation status:** **Unvalidated** (`VAL-004`).
- **Preconditions:** وجود سطر واحد على الأقل؛ `ValidUntil >= IssueDate`.
- **Entry point:** نموذج عرض السعر (`SCR-005`).
- **Main path:** (1) إنشاء عرض السعر عبر `OPR-011`. (2) تأكيده عبر `OPR-012` باستخدام المعرّف العائد.
- **Business rules:** انتهاء `ValidUntil` يحول العرض إلى `Expired` ويرفض التأكيد (`409 conflict`). عمليات `Send`/`Cancel`/`Convert` غير مدعومة عبر HTTP (`GAP-014`).
- **Timing:** Immediate.
- **Backend mapping:** `OPR-011` (`CTR-008`), `OPR-012` (`CTR-009`).
- **Evidence:** `EVD-002`, `EVD-008`.
- **Acceptance criteria:** `AC-008`, `AC-009`.
- **Priority/release:** Could / `REL-002`.

### `WF-005` — دورة أمر البيع (إنشاء، اعتماد SoD، تأكيد، إلغاء)

- **User outcome:** إنشاء أمر بيع، معالجة اعتمادات الائتمان أو الخصم الاستثنائي، تأكيد الأمر للتنفيذ، أو إلغاؤه قبل التنفيذ.
- **Primary actor:** `ACT-001` (إنشاء)، `ACT-002` (اعتماد/تأكيد/إلغاء).
- **Validation status:** **Unvalidated** (`VAL-005`).
- **Preconditions:** عميل `Active` لديه عنوان فوترة افتراضي؛ منتجات `IsSellable`؛ تقييم الائتمان غير محظور (`Blocked`).
- **Entry point:** شاشة إنشاء/إدارة الأمر (`SCR-006`).
- **Main path:** (1) إنشاء الأمر (`OPR-013`). (2) إذا نتج عن الإنشاء `order_status == "Pending"` (بسبب خصم يتجاوز حد الدور أو حاجة لاعتماد ائتمان)، يقوم `ACT-002` (بشرط `user_id != requested_by`) باعتماد كل نوع معلق عبر `OPR-015`. (3) بعد اكتمال الاعتمادات أو إذا كان الأمر `Draft`، يستدعي `ACT-002` عملية التأكيد (`OPR-014`). (4) يمكن إلغاء الأمر قبل بدء التسليم/الفوترة/الدفع عبر `OPR-016`.
- **Business rules:**
  - يحسب الخادم `unit_price`, `tax_rate`, `tax_code`, والإجماليات، وقد يرفض الطلب إذا كان العميل `credit_blocked` (`409`).
  - `ApproveOrder` لا يحول الحالة إلى `Confirmed` تلقائياً، بل يبقيها `Pending` حتى يُستدعى `ConfirmOrder`.
  - `CancelOrder` يفشل (`409`) إذا بدأ التسليم أو الفوترة أو الدفع.
- **Timing:** Immediate (مع فحص ائتماني يعتمد على حداثة `ExposureSnapshot` المزامَن في الخلفية).
- **Backend mapping:** `OPR-013`..`OPR-016` (`CTR-010`..`CTR-013`).
- **Evidence:** `EVD-002`, `EVD-009`, `EVD-010`.
- **Acceptance criteria:** `AC-010`, `AC-011`, `AC-012`, `AC-013`.
- **Priority/release:** Must / `REL-002` (مشروط بـ `GAP-001`, `GAP-005`, `GAP-007`).

### `WF-006` — تسجيل التسليم (Fulfillment)

- **User outcome:** تسجيل تسليم فعلي (جزئي أو كلي) لبضائع أمر بيع مؤكد.
- **Primary actor:** `ACT-002`.
- **Validation status:** **Unvalidated** (`VAL-006`).
- **Preconditions:** أمر بحالة `Confirmed`؛ وجود كمية متبقية للتسليم.
- **Entry point:** شاشة تسجيل التسليم (`SCR-007`).
- **Main path:** إدخال `order_id`, `delivery_number`, والسطور (`order_line_id`, `quantity`) ثم الإرسال عبر `OPR-017`.
- **Business rules:** يمنع التسليم الزائد (`422`)؛ التسليم المسجل غير قابل للتعديل.
- **Timing:** Immediate (يحدث حالة الأمر ويصدر حدث إسقاط).
- **Backend mapping:** `OPR-017` (`CTR-014`).
- **Evidence:** `EVD-002`, `EVD-011`.
- **Acceptance criteria:** `AC-014`.
- **Priority/release:** Must / `REL-002` (مشروط بـ `GAP-001`).

### `WF-007` — الفوترة وإشعارات التسوية (Invoicing & Notes)

- **User outcome:** إصدار مسودة فاتورة، اعتمادها وترحيلها للمحاسبة (SoD)، أو إصدار إشعار دائن/مدين.
- **Primary actor:** `ACT-001` (إنشاء فاتورة)، `ACT-002` (اعتماد الفاتورة وإصدار الإشعارات).
- **Validation status:** **Unvalidated** (`VAL-007`).
- **Preconditions:** أمر مؤكد؛ الالتزام بسياسة `ORDERED` أو `DELIVERED`.
- **Entry point:** شاشة الفوترة (`SCR-008`).
- **Main path:** (1) إنشاء فاتورة (`OPR-018`) بحالة `DRAFT`. (2) اعتمادها من مستخدم آخر غير منشئها (`OPR-019`) لتصبح `COMMERCIAL_POSTED`. (3) عند الحاجة لتسوية بعد الترحيل، إصدار إشعار دائن (`OPR-020`) أو مدين (`OPR-021`).
- **Timing:** **Asynchronous / Externally dependent** للترحيل المحاسبي: يصبح `commercial_status = COMMERCIAL_POSTED` فوراً، بينما `accounting_status` يتحدث لاحقاً عبر `cmd/worker` (`PENDING` → `POSTED` / `RECONCILIATION_REQUIRED`).
- **Backend mapping:** `OPR-018`..`OPR-021` (`CTR-015`..`CTR-018`).
- **Evidence:** `EVD-002`, `EVD-012`, `EVD-016`.
- **Acceptance criteria:** `AC-015`, `AC-016`, `AC-017`.
- **Priority/release:** Must / `REL-002` (مشروط بـ `GAP-001`, `GAP-005`).

### `WF-008` — التحصيل والتخصيص والاسترداد (Payments & Refunds)

- **User outcome:** تسجيل دفعة أو دفعة مقدمة، تخصيصها على فاتورة مرحلة، أو رد مبلغ متاح.
- **Primary actor:** `ACT-002` (ملاحظة: `ACT-004` Cashier محروم في RBAC الحالي `GAP-015`).
- **Validation status:** **Unvalidated** (`VAL-008`).
- **Main path:** (1) تسجيل دفعة (`OPR-022`) أو دفعة مقدمة (`OPR-024`) مع `idempotency_key`. (2) تخصيص الدفعة على فاتورة (`OPR-023` — **محظور حالياً بسبب `GAP-009`**). (3) استرداد الرصيد غير المخصص (`OPR-025`).
- **Timing:** Immediate للعمليات المحلية + Asynchronous للمحاسبة.
- **Backend mapping:** `OPR-022`..`OPR-025` (`CTR-019`..`CTR-022`).
- **Evidence:** `EVD-002`, `EVD-013`.
- **Acceptance criteria:** `AC-018`, `AC-019`.
- **Priority/release:** Must / `REL-003` (محظور جزئياً بـ `GAP-009`, `GAP-015`).

### `WF-009` — إدارة المرتجعات (Sales Returns)

- **User outcome:** طلب إرجاع مبيعات وتمريره عبر الاعتماد والفحص والإكمال أو الرفض.
- **Primary actor:** `ACT-001` (طلب)، `ACT-002` (اعتماد، فحص، إكمال، رفض).
- **Validation status:** **Unvalidated** (`VAL-009`).
- **Main path:** (1) طلب إرجاع (`OPR-026`) مرتبط بفاتورة أو تسليم. (2) اعتماد (`OPR-027`). (3) فحص (`OPR-028`). (4) إكمال (`OPR-029`) الذي يولد إشعار دائن تلقائياً. (5) بديل: الرفض (`OPR-030` — **محظور لتضارب RBAC `GAP-008`**).
- **Timing:** Immediate للانتقال + Event-driven لإصدار الإشعار الدائن.
- **Backend mapping:** `OPR-026`..`OPR-030` (`CTR-023`..`CTR-027`).
- **Evidence:** `EVD-002`, `EVD-014`.
- **Acceptance criteria:** `AC-020`, `AC-021`.
- **Priority/release:** Should / `REL-003` (مشروط بـ `GAP-001`, `GAP-008`).

### `WF-010` — التقارير التشغيلية والمالية

- **User outcome:** عرض ملخص المبيعات لفترة محددة، متأخرات التسليم والفوترة، وأعمار الديون التجارية.
- **Primary actor:** `ACT-001`..`ACT-005`.
- **Validation status:** **Unvalidated** (`VAL-010`).
- **Main path:** (1) اختيار نطاق تاريخ `from`/`to` (`YYYY-MM-DD`) لعرض ملخص المبيعات (`OPR-031`). (2) استعراض متأخرات التسليم/الفوترة (`OPR-032`). (3) استعراض أعمار الديون مرقّمة بـ `page`/`page_size` (`OPR-033`).
- **Timing:** Immediate (يقرأ من جداول إسقاطات محدثة غير متزامن — قد يتأخر عن اللحظة الآنية).
- **Backend mapping:** `OPR-031`..`OPR-033` (`CTR-028`..`CTR-030`).
- **Evidence:** `EVD-002`, `EVD-015`.
- **Acceptance criteria:** `AC-022`, `AC-023`, `AC-024`.
- **Priority/release:** Must / `REL-001` (Ready).
