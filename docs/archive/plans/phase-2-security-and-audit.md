# المرحلة 2: القاعدة الأفقية (`security` + `audit`) وتجهيز قاعدة البيانات (`Phase 2`)

> **المرجع الرئيسي:** [IMPLEMENTATION_PLAN_V1.md](../../IMPLEMENTATION_PLAN_V1.md)  
> **الوحدات المستهدفة:** [14-security.md](../../analysis/14-security.md) و[13-audit.md](../../analysis/13-audit.md)  
> **شروط الدخول:** اكتمال المرحلة 1 واجتياز `boundaries_test.go`.

---

## الخطوة 2.1: هجرة قاعدة البيانات الأولية (`migrations/0001_security_and_audit.sql`)

1. **جداول `security`:**
   - `roles (id, tenant_id, company_id, code, name, created_at)` مع قيد Unique على `(tenant_id, company_id, code)`.
   - إدخال الأدوار القياسية السبعة (`Sales Representative`, `Sales Manager`, `Sales Accountant`, `Cashier`, `Sales Auditor`, `Integration Operator`, `System Administrator`) كسجلات في `roles`.
   - `permissions (id, code, description)` لتعريف الصلاحيات المميزة التي تحتاجها الوحدات والأدوار.
   - `role_permissions (role_id, permission_id)` لتحديد مصفوفة الربط الصريحة بين كل دور قياسي وصلاحياته.
   - يجب أن تكون مصفوفة الربط قابلة لإعادة الإنتاج داخل `Migration`، وأن تكون مفاتيح الأدوار ثابتة داخل نطاق المستأجر والشركة.
   - `user_role_assignments (id, tenant_id, company_id, branch_id, user_id, role_id, created_at)`.
2. **جداول `audit`:**
   - `audit_logs (id, tenant_id, company_id, actor_id, action, aggregate_type, aggregate_id, before_state jsonb, after_state jsonb, correlation_id, causation_id, occurred_at)`.
   - `document_state_transitions (id, tenant_id, company_id, aggregate_type, aggregate_id, from_status, to_status, actor_id, reason, correlation_id, occurred_at)`.
   - فهارس على `(tenant_id, company_id, aggregate_type, aggregate_id)` و`(correlation_id)`.
   - قيود/صلاحيات DB تمنع `UPDATE` و`DELETE` على `audit_logs` و`document_state_transitions` لمستخدم التطبيق.

---

## الخطوة 2.2: تنفيذ وحدة `security`

1. **الواجهة العامة (`internal/modules/security/`):**
   - تعريف `AuthContext` (`UserID`, `TenantID`, `CompanyID` كـ `uuid.UUID`, `BranchID`, `Roles`, `CorrelationID`).
   - تعريف `Authorizer` (`Authorize`, `CheckSegregationOfDuties`, `ExtractScope`).
2. **المنطق الداخلي (`internal/modules/security/internal/`):**
   - `auth`: HTTP Middleware لاستخراج والتحقق من التوكن وتعبئة `AuthContext`؛ رفض أي طلب بدون `TenantID` أو `CompanyID` صالحين (`BR-SEC-01` في النطاق).
   - تسجيل Middleware صراحةً في HTTP Server أو Router وربطه بكل المجموعات والمسارات المحمية، مع إبقاء مسارات الصحة العامة خارج نطاق المصادقة.
   - `rbac`: فحص الصلاحيات حسب الدور والنطاق (`Sales Auditor` قراءة فقط `BR-SEC-03`؛ `Integration Operator` عمليات تكامل فقط `BR-SEC-04`).
   - `sod`: تطبيق `BR-SEC-02` لمنع نفس المستخدم من الجمع بين الإنشاء والاعتماد النهائي للفاتورة أو الخصم الاستثنائي.
   - `webhook`: التحقق من توقيع `HMAC` للطلبات الواردة (`BR-SEC-05`).
     - استخدام HMAC-SHA256.
     - قبول التوقيع بصيغة `sha256=<hex>` فقط ما لم يتم توثيق صيغة مقابلة صراحةً.
     - قراءة مفتاح التوقيع من إعدادات البيئة أو مدير الأسرار، دون تضمين المفتاح في المصدر أو السجلات.
     - فك التوقيع والتحقق منه بمقارنة ثابتة الزمن عبر `hmac.Equal`.
     - رفض التوقيع المفقود، ذي الصيغة غير الصحيحة، أو غير المطابق برمز `401 Unauthorized`.
     - منع إعادة التشغيل (`Replay`) عبر التحقق من الطابع الزمني الموثق داخل الطلب وتطبيق نافذة قبول زمنية قصيرة مع رفض الطلبات المتأخرة أو السابقة.

---

## الخطوة 2.3: تنفيذ وحدة `audit`

1. **الواجهة العامة (`internal/modules/audit/`):**
   - تعريف `AuditRecorder`:
     - `Record(ctx context.Context, tx db.Tx, entry AuditEntry) error`
     - `RecordStateTransition(ctx context.Context, tx db.Tx, entry TransitionEntry) error`
     - `QueryAuditTrail(ctx context.Context, filter AuditFilter) ([]AuditEntry, error)`
2. **المنطق الداخلي (`internal/modules/audit/internal/postgres/`):**
   - `INSERT ONLY` داخل المعاملة الممررة `tx` (`BR-AUD-01`).
   - دالة `RedactSensitiveFields` لتنقيح أي حقول سرية (`password`, `token`, `secret`, `api_key`) قبل الحفظ (`BR-AUD-03`).
   - التحقق من وجود `before_state` و`after_state` في عمليات تعديل الأسعار أو الخصومات أو حالة العميل (`BR-AUD-02`).
   - يجب أن ترفض واجهة `QueryAuditTrail` أي مستخدم ليس له دور `Sales Auditor` أو `System Administrator`، حتى لو كان الاستعلام محدودًا بنطاق المستأجر والشركة.
   - يجب منع أي دوال تطبيقية للتعديل أو الحذف؛ الدخل الوحيد للسجلات هو الإدراج في المعاملة، والاستعلام هو القراءة فقط.

---

## الخطوة 2.4: الاختبارات ومعايير الخروج

1. اختبارات وحدة لـ `rbac`, `sod`, و`RedactSensitiveFields`.
2. اختبارات تكامل ضد PostgreSQL للتحقق من فشل `UPDATE`/`DELETE` على `audit_logs` وحفظ السجل ضمن `UnitOfWork`.
3. اختبارات صلاحيات لـ `QueryAuditTrail` تتحقق من رفض جميع الأدوار ما عدا `Sales Auditor` و`System Administrator`.
4. اختبار HMAC يغطي التوقيع الصحيح، المفقود، غير الصحيح، ورفض الطلبات القديمة أو المعادة عند توفير طابع زمني.
5. يجب تطبيق جميع migrations الموجودة على قاعدة PostgreSQL فارغة قبل نجاح الاختبارات التكاملية.
6. يجب التحقق بعد التطبيق من وجود الجداول والأدوار القياسية والربط القياسي بين الأدوار والأذونات، والفهارس على نطاق التجميع و`correlation_id`.
7. يجب التحقق من صلاحيات دور مستخدم التطبيق لمنع `UPDATE` و`DELETE` على جدولي التدقيق مع السماح بالـ`INSERT` والـ`SELECT` المطلوبين.
8. لا يُعد تطبيق Migration أو اختبار PostgreSQL ناجحًا إذا تم تجاوز فشل الترحيل أو غياب قاعدة فعلية مع وضع `Skip`.
9. تُسجّل كل مسارات `API` عبر Middleware تفويض يحمل صلاحية صريحة، وتُختبر استجابة `403 Forbidden` للأدوار المقيدة قبل تنفيذ معالج المسار؛ كما تتحقق الخدمات الحساسة من صلاحية الاعتماد داخل طبقة التطبيق.
10. **معايير الخروج:**
   - [x] اجتياز اختبارات `BR-SEC-01..05` و`BR-AUD-01..04`.
   - [x] `go test -race ./internal/modules/security/... ./internal/modules/audit/... ./tests/architecture/...` يمر بنجاح.
   - [x] اكتمل التوثيق ونجح تطبيق Migration والتحقق التكاملية فعليًا ضد قاعدة PostgreSQL متاحة.
