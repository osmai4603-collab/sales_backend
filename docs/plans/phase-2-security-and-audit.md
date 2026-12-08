# المرحلة 2: القاعدة الأفقية (`security` + `audit`) وتجهيز قاعدة البيانات (`Phase 2`)

> **المرجع الرئيسي:** [IMPLEMENTATION_PLAN_V1.md](../IMPLEMENTATION_PLAN_V1.md)  
> **الوحدات المستهدفة:** [14-security.md](../analysis/14-security.md) و[13-audit.md](../analysis/13-audit.md)  
> **شروط الدخول:** اكتمال المرحلة 1 واجتياز `boundaries_test.go`.

---

## الخطوة 2.1: هجرة قاعدة البيانات الأولية (`migrations/0001_security_and_audit.sql`)

1. **جداول `security`:**
   - `roles (id, tenant_id, company_id, code, name, created_at)` مع قيد Unique على `(tenant_id, company_id, code)`.
   - `permissions (id, code, description)` للأدوار القياسية السبعة (`Sales Representative`, `Sales Manager`, `Sales Accountant`, `Cashier`, `Sales Auditor`, `Integration Operator`, `System Administrator`).
   - `role_permissions (role_id, permission_id)`.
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
   - `rbac`: فحص الصلاحيات حسب الدور والنطاق (`Sales Auditor` قراءة فقط `BR-SEC-03`؛ `Integration Operator` عمليات تكامل فقط `BR-SEC-04`).
   - `sod`: تطبيق `BR-SEC-02` لمنع نفس المستخدم من الجمع بين الإنشاء والاعتماد النهائي للفاتورة أو الخصم الاستثنائي.
   - `webhook`: التحقق من توقيع `HMAC` للطلبات الواردة (`BR-SEC-05`).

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

---

## الخطوة 2.4: الاختبارات ومعايير الخروج

1. اختبارات وحدة لـ `rbac`, `sod`, و`RedactSensitiveFields`.
2. اختبارات تكامل ضد PostgreSQL للتحقق من فشل `UPDATE`/`DELETE` على `audit_logs` وحفظ السجل ضمن `UnitOfWork`.
3. **معايير الخروج:**
   - [ ] اجتياز اختبارات `BR-SEC-01..05` و`BR-AUD-01..04`.
   - [ ] `go test -race ./internal/modules/security/... ./internal/modules/audit/... ./tests/architecture/...` يمر بنجاح.
