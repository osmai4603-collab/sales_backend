# عقد أخطاء API الموحد

تُكتب أخطاء HTTP ككائن JSON بواسطة HTTP transport:

```json
{
  "code": "conflict",
  "message": "request conflicts with the current resource state",
  "correlation_id": "uuid"
}
```

| الدلالة | HTTP | المعنى |
| --- | ---: | --- |
| `bad_request` | 400 | JSON أو معرّف مسار غير صالح |
| `unauthorized` | 401 | المصادقة مفقودة أو فشلت |
| `forbidden` | 403 | الصلاحية غير موجودة |
| `invalid_scope` | 403 | Tenant أو Company خارج النطاق المصرح |
| `segregation_of_duties` | 403 | التكوين أو المستخدم يخالف فصل الواجبات |
| `not_found` | 404 | المورد أو الصف غير موجود |
| `request_timeout` | 408 | انتهت مهلة الطلب |
| `conflict` | 409 | انتقال حالة أو تعارض حالة عمل |
| `credit_blocked` | 409 | عميل الائتمان محظور |
| `customer_not_eligible` | 409 | العميل غير مؤهل للعملية |
| `unprocessable_entity` | 422 | إدخال صحيح بنيويًا لكنه مرفوض بقواعد المجال |
| `internal_error` | 500 | خطأ داخلي أو قاعدة بيانات؛ لا تُكشف تفاصيل driver |
| `service_unavailable` | 503 | اعتماد خارجي أو قاعدة بيانات غير متاحة |
| `gateway_timeout` | 504 | انتهاء مهلة اعتماد خارجي |

يُنشئ middleware معرفًا في `X-Correlation-ID` إن لم يرسله العميل، ويُرجعه في الاستجابة وكحقل `correlation_id` للأخطاء المعيارية.
