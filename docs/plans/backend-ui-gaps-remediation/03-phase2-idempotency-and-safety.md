# المرحلة `P2` — فرض عدم التكرار على طبقة HTTP (`GAP-005`: `Idempotency-Key`)

- **هدف المرحلة:** إغلاق الفجوة الحرجة `GAP-005` بضمان عدم تكرار العمليات المالية والإنشائية عند إعادة المحاولة الشبكية على طبقة HTTP، مع الالتزام بـ `NFR-004`, `BR-SEC-01`, `BR-AUD-01`, `BR-AUD-03`.

---

## `P2-01` — تصميم وهجرة جدول مفاتيح عدم التكرار على طبقة HTTP

1. **المشكلة التي تحلها:** `openapi.yaml` يطلب ترويسة `Idempotency-Key`، لكن `routes.go` لا يقرأها أو يخزنها، مما يعرّض عمليات إنشاء الأوامر والفواتير والتسليمات والعملاء والمرتجعات للتكرار.
2. **الهدف الذي تحققه:** إنشاء بنية تخزين ذرية وآمنة لمفاتيح `Idempotency-Key` في PostgreSQL مقيدة بنطاق المستأجر والشركة والعملية.
3. **نطاق المهمة:** يشمل إنشاء هجرة جديدة `migrations/0018_http_idempotency_keys.sql` ومستودع/منفذ تخزين في `internal/transport/httpapi` أو `internal/platform`؛ لا يشمل تعديل جداول الوحدات التجارية.
4. **خطوات التنفيذ:**
   1. تصميم جدول `http_idempotency_keys` بالأعمدة: `tenant_id`, `company_id`, `method`, `route_pattern`, `idempotency_key`, `request_hash` (SHA-256 لجسم الطلب)، `status_code`, `response_body`, `created_at`, `expires_at`، مع قيد تفرد `UNIQUE (tenant_id, company_id, method, route_pattern, idempotency_key)`.
   2. التأكد من عدم تخزين أي ترويسات سرية أو رموز JWT (`BR-AUD-03`).
   3. التحقق من الهجرة عبر `make sandbox-migrate` (أو اختبار الهجرة المتاح) و`tests/architecture`.
5. **الاعتماديات:** `P1` (اكتمال جميع مهامها واعتماد المرحلة).
6. **معايير القبول:**
   - [ ] هجرة جديدة صالحة بدون تعديل هجرات سابقة.
   - [ ] قيد تفرد يضمن العزل الكامل بين `tenant_id` و`company_id` (`BR-SEC-01`).
   - [ ] اجتياز `make vet && make test && make phase6`.

---

### `P2-02` — تنفيذ وتطبيق `Idempotency-Key` Middleware على المسارات الحرجة

1. **المشكلة التي تحلها:** غياب طبقة HTTP تقرأ `Idempotency-Key` وتمنع إعادة تنفيذ الطلبات المتكررة أو تكتشف تعارض الحمولة لنفس المفتاح.
2. **الهدف الذي تحققه:** تنفيذ middleware/wrapper موحد وتطبيقه على مسارات الكتابة المالية والإنشائية: `POST /api/v1/customers`, `POST /api/v1/quotations`, `POST /api/v1/orders`, `POST /api/v1/orders/{id}/deliveries`, `POST /api/v1/invoices`, `POST /api/v1/payments/{id}/refunds`, `POST /api/v1/returns` (مع الحفاظ على `idempotency_key` في جسم `payments`/`advances` للتوافق الخلفي).
3. **نطاق المهمة:** يشمل `internal/transport/httpapi/middleware/**` وتسجيل المسارات في `routes.go`؛ لا يشمل تغيير منطق الدومين الداخلي للوحدات.
4. **خطوات التنفيذ:**
   1. قراءة `Idempotency-Key`؛ عند غيابها على المسارات الملزمة بها، إرجاع `400 bad_request` وفق `errors-contract.md`.
   2. حساب `request_hash` للجسم؛ إذا وُجد سجل سابق بنفس المفتاح و`request_hash` مختلف، إرجاع `409 conflict` (`idempotency_key_reused` / `conflict`).
   3. إذا وُجد سجل مكتمل بنفس `request_hash`، إرجاع `status_code` و`response_body` المخزنين دون إعادة استدعاء الخدمة.
   4. عند تنفيذ طلب جديد، حفظ النتيجة ذريًا (أو قفل الصف أثناء التنفيذ لمنع السباق المتزامن).
5. **الاعتماديات:** `P2-01`.
6. **معايير القبول:**
   - [ ] إعادة إرسال نفس الطلب بنفس `Idempotency-Key` ترجع نفس الاستجابة دون إنشاء سجل مكرر.
   - [ ] إرسال جسم مختلف بنفس `Idempotency-Key` يرجع `409 conflict`.
   - [ ] غياب `Idempotency-Key` يرجع `400` واضحًا.
   - [ ] اجتياز اختبارات السباق (`go test -race ./...`).

---

#### `P2-03` — اختبارات تكامل وتحديث توثيق `GAP-005`

1. **المشكلة التي تحلها:** الحاجة لإثبات عمل عدم التكرار تحت الطلبات المتزامنة وتحديث `openapi.yaml`.
2. **الهدف الذي تحققه:** التحقق الآلي من سلامة التزامن وتطابق التوثيق مع التنفيذ.
3. **نطاق المهمة:** يشمل اختبارات التكامل/السباق في `internal/transport/httpapi` و`tests/` ومراجعة `docs/openapi/v1/openapi.yaml`.
4. **خطوات التنفيذ:**
   1. كتابة اختبارات تحاكي طلبين متزامنين بنفس `Idempotency-Key` والتحقق من تنفيذ الخدمة مرة واحدة فقط.
   2. التحقق من عزل المفاتيح بين شركتين/مستأجرين مختلفين.
   3. مطابقة `openapi.yaml` مع سلوك `400`/`409` الجديد.
5. **الاعتماديات:** `P2-02`.
6. **معايير القبول:**
   - [ ] نجاح اختبارات التزامن (`-race`) لجميع المسارات المشمولة.
   - [ ] اجتياز `make vet && make test && make phase6`.
