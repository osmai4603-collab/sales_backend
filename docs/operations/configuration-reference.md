# مرجع التهيئة ومتغيرات البيئة

يمرر docker compose متغيرات البيئة إلى أوامر API والـ worker والمهاجر وخادم المحاسبة التجريبي. القيم الافتراضية أدناه هي القيم الفعلية في المحمل أو في تعريف Compose، وليس افتراضات للتشغيل الإنتاجي.

| المتغير | إلزامي؟ | الافتراضي | المستهلك | الدلالة |
| --- | --- | --- | --- | --- |
| `DATABASE_URL` | نعم | لا يوجد | API، worker، migrate/admin | سلسلة pgx لاتصال PostgreSQL |
| `HTTP_ADDR` | اختياري | `:8080` | API | عنوان خادم HTTP |
| `JWT_SECRET` | نعم | لا يوجد | API | سر توقيع والتحقق من JWT بتوقيع HS256 |
| `JWT_ISSUER` | اختياري | فارغ | API | قيمة `iss` المطلوبة؛ عند وجودها تُفحص المطابقة |
| `JWT_AUDIENCE` | اختياري | فارغ | API | قيمة `aud` المطلوبة؛ عند وجودها تُفحص المطابقة |
| `WEBHOOK_SECRET` | اختياري حاليًا | فارغ | تكامل مستقبلي | سر التوقيع؛ لا يوجد webhook مرتبط حاليًا |
| `SERVER_DRAIN_DELAY` | اختياري | `5s` | API/worker | انتظار قبل إغلاق HTTP عند الإشارات |
| `SERVER_SHUTDOWN_TIMEOUT` | اختياري | `30s` | API/worker | مهلة إغلاق خادم HTTP |
| `SERVER_READ_HEADER_TIMEOUT` | اختياري | `5s` | API | مهلة قراءة رؤوس الطلب |
| `SERVER_READ_TIMEOUT` | اختياري | `30s` | API | مهلة قراءة الطلب |
| `SERVER_WRITE_TIMEOUT` | اختياري | `30s` | API | مهلة كتابة الاستجابة |
| `SERVER_IDLE_TIMEOUT` | اختياري | `60s` | API | مهلة اتصالات HTTP الخاملة |
| `ACCOUNTANT_INTEGRATION_URL` | نعم للـ worker | لا يوجد | worker | عنوان واجهة integration المحاسبية |
| `INTEGRATION_MAX_ATTEMPTS` | اختياري | `8` | worker | عدد محاولات نشر outbox؛ يجب أن يكون عددًا موجبًا |
| `WORKER_HEALTH_ADDR` | اختياري | فارغ | worker | عنوان خادم health/ready الخاص بالـ worker |
| `WORKER_SHUTDOWN_TIMEOUT` | اختياري | `30s` | worker | مهلة إيقاف الحلقات الداخلية |
| `MOCK_ACCOUNTANT_ADDR` | اختياري | `:8081` | accountant-mock | عنوان خادم المحاسبة التجريبي |

## المصادقة والتفويض

- التشفير الوحيد المقبول حاليًا هو `HS256`.
- يجب إعطاء `JWT_SECRET` قيمة سرية طويلة عشوائية خارج المستودع في كل بيئة.
- إن كانت `JWT_ISSUER` أو `JWT_AUDIENCE` مضبوطة، يمرر JWT middleware التحقق منها. إذا كانت فارغة فالمطابقة ليست مطلوبة.
- لا ينشئ التطبيق مستخدمًا أو أسرارًا افتراضية؛ يمنع تشغيل API من دون `DATABASE_URL` و`JWT_SECRET`.

## إعداد بيئة Sandbox

المثال المعتمد موجود في [`.env.example`](../../configs/.env.example). لا تضع أسرارًا حقيقية في هذا الملف أو في docker compose. الإعدادات حساسة للسياق؛ راجع خريطة التوثيق في [docs/README.md](../README.md).
