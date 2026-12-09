# معمارية المنصة والتشغيل

يوثق هذا الملف آليات التنفيذ المشتركة الفعلية في `internal/platform` ومسارات التشغيل في `cmd/`.

## وحدة العمل والمعاملات

يوفر `internal/platform/db/db.go` واجهة `UnitOfWork` وبناء `pgx` pool بحد أقصى 20 اتصالًا وحد أدنى 2. ينفذ `WithinTx` دالة `pgx.BeginFunc` ويجعل Commit أو Rollback ذرًا على حدود المعاملة.

## ناقل الأحداث وOutbox

تستدعي وحدات المجال `eventbus.OutboxEventBus.PublishWithinTx` أثناء المعاملة. يسجل التنفيذ handlers داخل المعاملة وينشئ payload وTenant/Company؛ ثم ينقلها integration worker عبر `integration_outbox` بشكل غير متزامن. لا يعنى الناقل بتسليم HTTP مباشر بين وحدات fulfillment وinvoicing ووحدة integration.

## الهجرات

تقرأ أمرهلة `internal/platform/migrate` ملفات SQL المرقمة، وتتحقق من اسم الملف، وتطبع SHA-256، وتأخذ PostgreSQL advisory lock ثنائي المفتاح، وتسجل الإصدارات في `schema_migrations`. أي تغيير checksum لنسخة مطبقة يُرفض ويجب إنشاء migration جديدة.

## الدقة المالية

تستخدم الحسابات المالية مكتبة `shopspring/decimal`. يجب نقل الأسعار والمبالغ كسلاسل JSON، لا كأرقام IEEE-754، واستخدام round والتجميع والتحقق من الأرقام السالبة من `internal/platform/money/money.go`.

## عامل الخلفية

تشغل `cmd/worker` ثلاث حلقات رئيسية:

1. `accountingintegration.RunWorker`: تسليم integration outbox وإدارة المحاولات.
2. `sales_reporting.RunProjectionWorker`: تحديث إسقاطات التقارير.
3. `creditSyncLoop`: مزامنة بيانات الائتمان مع خادم المحاسبة.

خادم health اختياري يعمل على `WORKER_HEALTH_ADDR` ويطبق readiness ضد قاعدة البيانات، بينما تتحكم `WORKER_SHUTDOWN_TIMEOUT` بمهلة الإيقاف.

## أدوات الإدارة

تدعم `cmd/admin` الأوامر التالية:

- `migrate`: تطبيق الهجرات.
- `reconcile`: جدولة أحداث المحاسبة التي تحتاج إلى reconciliation.
- `dlq-replay`: إعادة تشغيل عناصر قائمة الرسائل الميتة.
