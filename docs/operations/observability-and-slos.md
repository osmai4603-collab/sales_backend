# المراقبة وإشارات الأداء

## Correlation IDs

تضيف `CorrelationMiddleware` ترويسة `X-Correlation-ID` لكل طلب. إن لم يرسل العميل قيمة، تُنشأ UUID جديد ويُنشر في الاستجابة والسجلات المنظمة.

السجل الرئيسي هو JSON داخل رسالة سجل، ويشمل الحدث والوقت والطريقة والمسار وحالة HTTP ومدة التنفيذ؛ ويضيف Tenant/Company/Event عند توفر مستخرج النطاق.

## Health وReadiness

| المسار | السلوك |
| --- | --- |
| `/healthz` | liveness؛ يعيد 200 دون فحص قاعدة البيانات |
| `/readyz` | readiness؛ يفحص قاعدة البيانات ويعيد 503 عند عدم جاهزية الخدمة أو أثناء drain |
| `/metrics` | مقاييس Prometheus لمنفذ API |

عند إشارة إيقاف، تنقل الخادم الحالة إلى draining، تنتظر `SERVER_DRAIN_DELAY`، ثم تطبق مهلة `SERVER_SHUTDOWN_TIMEOUT`.

## المقاييس

- `sales_outbox_pending_count`
- `sales_outbox_dlq_count`
- `sales_outbox_lag_seconds`
- `sales_accounting_reconciliation_required_count`
- `sales_api_requests_total`
- `sales_api_error_count`

## عتبات تنبيه مبدئية

| المؤشر | التنبيه المقترح |
| --- | --- |
| `sales_outbox_pending_count` | تصاعد مستمر لمدة 15 دقيقة |
| `sales_outbox_dlq_count` | أي قيمة أكبر من الصفر لفترة 5 دقائق |
| `sales_outbox_lag_seconds` | أكبر من 300 ثانية لمدة 10 دقائق |
| `sales_accounting_reconciliation_required_count` | أي قيمة غير صفرية |
| نسبة أخطاء HTTP | أكبر من 5% خلال 5 دقائق |

هذه عتبات بداية لا تمثل قياسًا إنتاجيًا مثبتًا؛ يجب معايرتها من بيانات المستخدم الحقيقي قبل اعتمادها كSLO ملزم.

## الإغلاق الآمن والتشغيل

1. عند استقبال SIGTERM أو SIGINT، يتوقف الخادم عن قبول عمل جديد وينتقل إلى `draining`.
2. ينتظر الخادم تأخير `SERVER_DRAIN_DELAY` ثم مهلة `SERVER_SHUTDOWN_TIMEOUT`.
3. يوقف العامل حلقات outbox والإسقاطات ومزامنة الائتمان بعد المهلة المضبوطة بـ`WORKER_SHUTDOWN_TIMEOUT`.
4. يتحول `/readyz` إلى غير جاهز أثناء drain أو فشل فحص قاعدة البيانات؛ يبقى `/healthz` فحص liveness فقط.

لا تعتبر إعادة تشغيل العامل خسارة للرسائل؛ يقرأ Outbox الحالة والهوية ولا يعيد إرسال تكرارًا مجهولًا عند حالة المصالحة.
