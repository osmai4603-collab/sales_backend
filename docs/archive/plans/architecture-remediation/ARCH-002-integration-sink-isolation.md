# الخطة التنفيذية لمعالجة `ARCH-002` — فك ارتباط `fulfillment` و`invoicing` عن وحدة `integration` (عزل المصب)

> **المرجع التحليلي للمشكلة:** [ARCH-002 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-002--خرق-اتجاه-الاعتماديات-وعزل-المصب-استيراد-fulfillment-وinvoicing-لوحدة-integration)  
> **مراجع تحليلية إضافية:** [تحليل وحدة integration](../../../analysis/11-integration.md) | [خريطة تدفق الأحداث](../../../analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#23-مخطط-تدفق-الأحداث-والبيانات-غير-المتزامن-event--data-flow)  
> **الأولوية:** `P0` | **الخطورة:** `High` | **مؤشر المخاطرة:** `16 / 25` | **الجهد المقدر:** `M`

---

## 1. توصيف المشكلة والهدف التنفيذي

تستورد محولات Postgres في وحدتي `fulfillment` و`invoicing` حزمة `internal/modules/integration` مباشرة لاستدعاء `BuildDeliveryWirePayload` و`BuildInvoiceWirePayload`. هذا يكسر قاعدة عزل المصب (**Sink Isolation**) واتجاه الاعتماديات (`DAG`) في `TestModuleBoundaries` (`boundaries_test.go:112,116`).  
**الهدف:** إزالة أي استيراد لـ `integration` من `fulfillment` و`invoicing`، ونقل بناء/تجميع حمولة السلك المحاسبية إلى داخل `integration` نفسها عبر مستمعات `EventBus`.

---

## 2. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: تعريف حمولة الأحداث التجارية الغنية (`Rich Domain Event Payloads`)

1. في `internal/modules/fulfillment/internal/adapters/postgres/service.go`:
   - حذف السطر 10 (`accountingintegration "github.com/osmai4603-collab/sales_backend/internal/modules/integration"`).
   - عند نشر حدث `DeliveryCompleted` (حول السطر 132)، تنشر الوحدة حمولة تجارية خاصة بها تحتوي على:
     `delivery_id`, `delivery_number`, `order_id`, `tenant_id`, `company_id`, و`lines` (معرف السطر، `order_line_id`, `quantity`).
2. في `internal/modules/invoicing/internal/adapters/postgres/service.go`:
   - حذف السطر 10 (`accountingintegration ...`).
   - عند نشر حدث `InvoiceCommercialPosted` (حول السطر 297)، تنشر الوحدة حمولة تجارية تحتوي على:
     `invoice_id`, `invoice_number`, `order_id`, `customer_id`, `currency`, `subtotal`, `discount`, `tax`, `total`, و`lines` (`line_id`, `product_id`, `order_line_id`, `quantity`, `unit_price`, `net_amount`, `discount`, `tax`).

### الخطوة 2: نقل تجميع حمولة السلك إلى `integration`

1. في `internal/modules/integration/` (إنشاء ملف مخصص مثل `internal/acl/wire_builder.go` أو `outbox_subscriber.go` بدل `doc.go`):
   - داخل `RegisterOutboxSubscriber(registrar eventbus.HandlerRegistrar, ...)` (`integration/doc.go:111-130`):
   - عندما يستقبل المشترك حدث `DeliveryCompleted` أو `InvoiceCommercialPosted` (داخل نفس `tx db.Tx` للمعاملة):
     - إما أن يقرأ الحقول المفقودة (`customer_ref`, `item_ref`, `unit`, `tax_code`) عبر واجهات `Public API` للوحدات (`customers`, `catalog`, `orders`) المحقونة في `RegisterOutboxSubscriber` (لضمان التوافق مع `ARCH-001` وعزل الجداول)،
     - أو أن تتضمن الأحداث التجارية نفسها اللقطات المثبتة وقت الإنشاء (`customer_ref`, `item_ref`, `unit_code`, `tax_code`) المخزنة أصلًا في سطور الفاتورة/التسليم، فيقوم `acl.MapEvent` بترجمتها مباشرة دون أي استعلام SQL إضافي!
   - **الخيار الموصى به:** تخزين/تمرير اللقطات المرجعية في الحدث التجاري أو حقن `Read` ports في `integration` فقط في `cmd/api/main.go` (لأن `integration` يجوز له الاشتراك في `EventBus` ولا يجوز لأي وحدة تجارية استيراده).

### الخطوة 3: تحديث `cmd/api/main.go` وحذف الدوال المكشوفة من `integration`

1. حذف الدالتين `BuildDeliveryWirePayload` و`BuildInvoiceWirePayload` من الواجهة العامة لـ `integration` (`internal/modules/integration/doc.go:132-273`) بعد نقل منطقهما إلى `integration/internal/acl/` أو `integration/internal/outbox/`.
2. تحديث استدعاء `integration.RegisterOutboxSubscriber(...)` في `cmd/api/main.go:68` إذا أُضيفت تبعيات قراءة.

---

## 3. معايير التحقق والقبول

1. `grep -rn "internal/modules/integration" internal/modules/fulfillment internal/modules/invoicing` يعيد نتيجة فارغة (`exit 1`).
2. اختفاء أخطاء `DAG violation` و`sink isolation violation` الأربعة عند تشغيل `go test -v ./tests/architecture/...`.
3. مرور اختبارات التكامل الخاصة بإنشاء `integration_outbox` لحدثي `DeliveryCompleted` و`InvoiceCommercialPosted`.
