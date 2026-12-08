# الخطة التنفيذية لمعالجة `ARCH-001` — استعادة حدود ملكية البيانات وإلغاء استعلامات SQL العابرة للوحدات

> **المرجع التحليلي للمشكلة:** [ARCH-001 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-001--انهيار-حدود-ملكية-البيانات-عبر-استعلامات-sql-وjoin-عابرة-للوحدات)  
> **مراجع تحليلية إضافية:** [ضوابط Modular Monolith (§3, §4)](../../../MODULAR_MONOLITH_AND_DDD_GOVERNANCE.md) | [خريطة الاعتماديات](../../../analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md)  
> **الأولوية:** `P0` | **الخطورة:** `Critical` | **مؤشر المخاطرة:** `20 / 25` | **الجهد المقدر:** `XL`  
> **الاعتماديات المسبقة:** يُفضّل تنفيذ [ARCH-002](./ARCH-002-integration-sink-isolation.md) و[ARCH-007](./ARCH-007-httpapi-reconciler-and-doc-files.md) أولًا لتقليص تداخل `integration/doc.go`.

---

## 1. توصيف المشكلة والهدف التنفيذي

تفشل حزمة `TestTableOwnershipContainment` بـ **48 مخالفة حقيقية** بسبب قيام محولات Postgres في `orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, و`integration` بتنفيذ استعلامات `SELECT` و`JOIN` مباشرة على جداول مملوكة لوحدات أخرى.  
**الهدف:** حصر استعلامات SQL في كل وحدة ضمن جداولها المملوكة فقط، واستبدال القراءات العابرة بعقود قراءة عامة (`Public API` Read Contracts) تقبل `db.Tx` عند الحاجة للذرية داخل المعاملة نفسها، أو بنماذج قراءة محلية/أحداث غنية.

---

## 2. آلية الربط المسموحة داخل المعاملة (`Transactional Read Contract Pattern`)

لتجنب كسر الذرية (`Transaction Atomicity`) أو إحداث `Deadlock` عند قراءة بيانات وحدة أخرى داخل معاملة كتابة:

1. تُعرِّف الوحدة المالكة للجدول **واجهة قراءة عامة** في جذر الوحدة (مثل `OrderReader`, `CustomerReader`, `CatalogReader`, `PricingReader`, `CreditReader`, `FulfillmentReader`, `InvoicingReader`, `ReturnsReader`).
2. تقبل دوال القراءة `tx db.Tx` (من `internal/platform/db`) مع `tenantID, companyID`، وتُرجع `DTO` معرَّفًا في جذر الوحدة المالكة.
3. تُنفّذ استعلامات SQL الفعلية داخل `internal/modules/<owner>/internal/adapters/postgres/` (وليس في الوحدة المستهلكة).
4. يُحقن الـ Reader في خدمة الوحدة المستهلكة عبر `cmd/api/main.go`.

---

## 3. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: تجهيز عقود القراءة في الوحدات المرجعية (`customers`, `catalog`, `pricing`, `credit`)

1. **`customers`** (`internal/modules/customers/`):
   - إضافة دالة/واجهة `CustomerReader` في جذر الوحدة: `GetCustomerRef(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID) (string, error)` و`GetActiveCustomerForOrder(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID) (CustomerOrderSnapshot, error)` (تتحقق من `status = 'Active'` ووجود عنوان فوتره افتراضي).
   - نقل استعلام SQL من `orders`, `invoicing`, `payments`, `integration` إلى `customers/internal/postgres/`.
2. **`catalog`** (`internal/modules/catalog/`):
   - إضافة `CatalogReader` في الجذر: `ResolveProductUnits(ctx context.Context, tx db.Tx, tenantID, companyID uuid.UUID, productIDs []uuid.UUID) (map[uuid.UUID]ProductSnapshot, error)` (تعيد `item_ref`, `name`, `base_uom_id`, `uom_code`, `tax_code`, `is_sellable`).
3. **`pricing`** (`internal/modules/pricing/`):
   - إزالة `JOIN products` و`JOIN units_of_measure` من `internal/modules/pricing/pricing.go:54-63`.
   - استدعاء `CatalogReader` لجلب `base_uom_id` ثم الاستعلام محليًا على `price_lists`, `price_list_items`, `discount_rules` فقط.
   - إضافة `PricingReader` في الجذر ليستخدمه `orders` بدل استعلام `price_lists`/`discount_rules` مباشرة.
4. **`credit`** (`internal/modules/credit/`):
   - إضافة `CreditReader` في الجذر (`GetCustomerCreditState(ctx, tx, tenantID, companyID, customerID, currency)`) لقراءة `credit_limits` و`credit_exposure_snapshots` داخل `credit/internal/adapters/postgres/`.

### الخطوة 2: إزالة SQL العابر من `orders`

- **الملف المتأثر:** `internal/modules/orders/internal/adapters/postgres/service.go`
- **المخالفات المرصودة:** قراءة `customers`, `products`, `units_of_measure`, `price_lists`, `price_list_items`, `discount_rules`, `credit_limits`, `credit_exposure_snapshots`.
- **التعديل:**
  1. حقن `CustomerReader`, `CatalogReader`, `PricingReader`, `CreditReader` في `postgresOrderService` (`NewService`).
  2. استبدال كل استعلام مباشر على الجداول الثمانية باستدعاء الواجهة المقابلة مع تمرير `tx`.
  3. إضافة `OrderReader` في `internal/modules/orders/orders.go` (`GetOrderSnapshotTx(ctx, tx, tenantID, companyID, orderID)`) ليعيد رأس الطلب وسطورة (`sales_orders`, `sales_order_lines`) للوحدات اللاحقة.

### الخطوة 3: إزالة SQL العابر من `fulfillment`

- **الملف المتأثر:** `internal/modules/fulfillment/internal/adapters/postgres/service.go`
- **المخالفات المرصودة:** قراءة `sales_orders` و`sales_order_lines`.
- **التعديل:**
  1. حقن `orders.OrderReader` في `postgresFulfillmentService`.
  2. استبدال استعلامات `sales_orders` و`sales_order_lines` بالتحقق عبر `orderReader.GetOrderSnapshotTx(...)`.
  3. إضافة `DeliveryReader` في `internal/modules/fulfillment/fulfillment.go` (`GetDeliverySnapshotTx`) لاستخدامه من `invoicing` و`returns`.

### الخطوة 4: إزالة SQL العابر من `invoicing`

- **الملفات المتأثرة:**
  - `internal/modules/invoicing/internal/adapters/postgres/service.go` (مخالفات: `sales_orders`, `sales_order_lines`, `customers`, `products`, `units_of_measure`).
  - `internal/modules/invoicing/internal/adapters/postgres/return_handler.go:17-52` (مخالفات: `sales_returns`, `sales_return_lines`, `customers`).
- **التعديل:**
  1. حقن `orders.OrderReader`, `customers.CustomerReader`, `catalog.CatalogReader` في `invoicing` `postgresInvoicingService`.
  2. في `return_handler.go`: بدل الاستعلام من `sales_returns` و`sales_return_lines`، يجب على وحدة `returns` تضمين قائمة السطور المعتمدة (`return_number`, `original_invoice_id`, `lines: [{product_id, quantity, unit_price, ...}]`) داخل حمولة حدث `ReturnApproved` عند نشره، وبذلك يقرأ `return_handler` الحدث مباشرة ولا يستعلم عن جداول `returns`، ويقرأ `customer_ref` عبر `customers.CustomerReader`.
  3. إضافة `InvoiceReader` في `internal/modules/invoicing/invoicing.go` لاستخدامه من `payments` و`returns`.

### الخطوة 5: إزالة SQL العابر من `payments` و`returns`

- **`payments`** (`internal/modules/payments/internal/adapters/postgres/service.go`):
  - المخالفات: `customers`, `sales_invoices`, `credit_notes`.
  - التعديل: حقن `customers.CustomerReader` و`invoicing.InvoiceReader` لقراءة حالة الفاتورة/الإشعار الدائن والرصيد المفتوح والتحقق من العميل.
- **`returns`** (`internal/modules/returns/internal/adapters/postgres/service.go`):
  - المخالفات: `sales_invoice_lines`, `sales_invoices`, `delivery_lines`, `deliveries`, `sales_order_lines`.
  - التعديل: حقن `invoicing.InvoiceReader`, `fulfillment.DeliveryReader`, `orders.OrderReader` لجلب الكميات القابلة للإرجاع والأسعار.

### الخطوة 6: تحديث تركيب التبعيات في `cmd/api/main.go`

- تمرير جميع الـ Readers الجديدة إلى منشئي الخدمات (`NewPostgres*Service`) مع الحفاظ على اتجاه الاعتماديات المسموح في `boundaries_test.go` (`allowedDependencies`).

---

## 4. مخاطر التغيير والتحقق (Risks & Verification)

- **مخاطر التوافق:** تمرير `tx db.Tx` يحافظ على نفس سياق القفل (`FOR UPDATE` في جداول المالك عند اللزوم) دون كسر معاملات Postgres.
- **مخاطر الترتيب:** يجب التأكد من أن `orders` لا يعتمد على `fulfillment` أو `invoicing` (الاتجاه دائمًا للأعلى نحو المالك السابق في DAG).
- تُعرّف عقود القراءة العامة في واجهة الوحدة، وتُحفظ أنواع العقود المشتركة في حزمة داخلية عند الحاجة لتجنب دورة استيراد بين واجهة الوحدة ومحولها.
- **معايير القبول والتحقق:**
  1. `go vet ./...` ينجح دون أخطاء.
  2. `go test -v ./tests/architecture/...` ينجح في `TestTableOwnershipContainment` بلا مخالفات، ويتحقق `TestReaderImplementationsAreInPostgresAdapters` من موضع تطبيقات القراء.
  3. `go test -race ./...` واختبارات التكامل في `tests/integration/...` تنجح بالكامل.
