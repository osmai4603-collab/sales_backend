# sales_backend

خدمة Go من نوع Modular Monolith تدعم دورة `Order-to-Cash` والتكامل المحاسبي. تعتمد المكونات الداخلية وحدود الوحدة المعمارية، وتخزن البيانات في PostgreSQL وتستخدم صفًا خارجيًا للصرف غير المتزامن.

## المتطلبات

- Go 1.26 أو أحدث
- PostgreSQL 16
- Docker وDocker Compose
- `make` و`curl`

## المكونات التنفيذية

| الأمر | الغرض |
| --- | --- |
| `cmd/api` | واجهة HTTP، المصادقة، صلاحيات RBAC، ومسارات المبيعات |
| `cmd/worker` | ناشر التكامل، إعادة المحاكاة، تقرير المبيعات، ومزامنة الائتمان |
| `cmd/admin` | هجرة قاعدة البيانات وإعادة تشغيل reconciliation وDLQ |
| `cmd/migrate` | تطبيق هجرات SQL من `migrations/` |
| `cmd/accountant-mock` | خادم محاسبي تجريبي للتكامل والاختبار |

## البدء السريع

انسخ إعدادات البيئة وعدّل الأسرار وروابط قاعدة البيانات:

```bash
cp configs/.env.example .env
docker compose -f docker-compose.phase6.yml up --build -d
make sandbox-migrate
make sandbox-health
```

أوامر Sandbox المتاحة:

| الأمر | الاستخدام |
| --- | --- |
| `make sandbox-up` | تشغيل البيئة في الخلفية |
| `make sandbox-migrate` | تطبيق جميع الهجرات |
| `make sandbox-health` | فحص liveness وreadiness و`/metrics` |
| `make sandbox-reconcile` | إعادة جدولة أحداث reconciliation المطلوبة |
| `make sandbox-dlq-replay` | إعادة تشغيل أحداث DLQ |
| `make sandbox-status` | عرض حالة الحاويات |
| `make sandbox-logs` | متابعة السجلات |
| `make sandbox-down` | إيقاف البيئة وإزالة الحاويات |

## التحقق والاختبارات

```bash
make vet
make test
make build
make phase6
```

تنفذ بوابة المرحلة 6 فحص `go vet` واختبارات السباق والاختبارات المعمارية. تحقق PostgreSQL ودليل Docker منفصلان عن اختبارات الوحدة ولا يعدان ناجحين إلا عند توفر بيئة Sandbox والتسجيل في أدلة التشغيل.

## التوثيق

خريطة مصدر الحقيقة ومؤشرات المراجعة:

- [خريطة التوثيق](docs/README.md)
- [مرجع التهيئة](docs/operations/configuration-reference.md)
- [معمارية المنصة والتشغيل](docs/architecture/PLATFORM_AND_RUNTIME_ARCHITECTURE.md)
- [المراقبة وSLOs](docs/operations/observability-and-slos.md)
- [عقد OpenAPI](docs/openapi/v1/openapi.yaml)
- [عقد أخطاء API](docs/openapi/v1/errors-contract.md)
