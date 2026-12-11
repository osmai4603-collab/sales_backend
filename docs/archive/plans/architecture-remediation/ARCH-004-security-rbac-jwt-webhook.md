# الخطة التنفيذية لمعالجة `ARCH-004` — حوكمة `security`: RBAC من قاعدة البيانات، أولوية الأدوار، JWT، و`WEBHOOK_SECRET`

> **المرجع التحليلي للمشكلة:** [ARCH-004 في تقرير التدقيق المعماري المستقل](../../../analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-004--قصور-معماري-في-security-rbac-ثابت-في-الذاكرة-وتضارب-أولوية-الأدوار-وإهمال-webhook_secret)  
> **مراجع تحليلية إضافية:** [تحليل وحدة security](../../../analysis/14-security.md) | [خطة المرحلة 2](../phase-2-security-and-audit.md)  
> **الأولوية:** `P1` | **الخطورة:** `High` | **مؤشر المخاطرة:** `16 / 25` | **الجهد المقدر:** `M`

---

## 1. توصيف المشكلة والهدف التنفيذي

1. `internal/modules/security/security.go:218-240` يعتمد خريطة `rolePermissions` ثابتة في الذاكرة ويتجاهل جداول `roles`, `permissions`, `role_permissions`, `user_role_assignments` في `migrations/0001_security_and_audit.sql`.
2. منطق `Authorize` (`security.go:70-89`) يفحص `Sales Auditor` و`Integration Operator` قبل `System Administrator`، مما يسبب رفضًا خاطئًا عند تعدد الأدوار.
3. `JWTClaimsMiddleware` (`security.go:122-155`) لا يفرض `jwt.WithExpirationRequired()` ولا يتحقق من `iss`/`aud`.
4. `configs/config.go:43-45` يُلزم بتمرير `WEBHOOK_SECRET` دون أي استخدام فعلي له في `cmd/api` أو `httpapi`.

---

## 2. خطة التنفيذ التفصيلية خطوة بخطوة

### الخطوة 1: تفعيل مخزن الصلاحيات من PostgreSQL مع ذاكرة تخزين مؤقتة (`DB-Backed RBAC`)

1. إنشاء محول تخزين داخل `internal/modules/security/internal/postgres/rbac_store.go`:
   - دالة `LoadUserPermissions(ctx context.Context, tenantID, companyID, userID uuid.UUID) (roles []string, permissions map[string]bool, err error)` تستعلم من `user_role_assignments` ← `roles` ← `role_permissions` ← `permissions` ضمن نطاق `(tenant_id, company_id)`.
2. إنشاء واجهة `PermissionResolver` في `security`:
   - في الإنتاج (`cmd/api/main.go`): تمرير `PostgresPermissionResolver` مع `TTL Cache` قصير (مثل `30s`) أو استعلام مباشر مفهرس.
   - في اختبارات الوحدة السريعة: توفير `StaticPermissionResolver` صريح للاختبارات فقط.

### الخطوة 2: إصلاح أولوية الأدوار ومنطق `Authorize`

1. في `internal/modules/security/security.go:65-90`:
   - إزالة التفريع المسبق العشوائي (`if hasRole(..., "Sales Auditor")`).
   - تجميع صلاحيات جميع الأدوار التي يحملها المستخدم (`union` من `roles`).
   - معالجة `System Administrator` بصلاحية شاملة فقط إذا لم يكن مقيدًا بقيد `Read-Only`، أو توثيق قاعدة الأولوية بوضوح في `14-security.md` (مثل: `Deny` صريح يتغلب على `Allow`، أم `Union` لصلاحيات الأدوار).
   - إذا كان `Sales Auditor` دورًا للقراءة فقط، يجب ألا يُمنح لمستخدم مع دور كتابي، أو يُعرَّف في جدول `role_permissions` بصلاحيات القراءة فقط دون كسر `Union` القياسي لـ RBAC.

### الخطوة 3: تشديد التحقق من JWT (`JWTClaimsMiddleware`)

1. في `internal/modules/security/security.go:129-135`:
   - إضافة `jwt.WithExpirationRequired()`, `jwt.WithIssuedAt()`, واختياريًا `jwt.WithIssuer(...)` / `jwt.WithAudience(...)` القابلة للضبط عبر `configs/config.go`.
   - التحقق من `user_id` و`tenant_id` و`company_id` مع رفض أي توكن منتهي الصلاحية بـ `401 Unauthorized`.

### الخطوة 4: حسم مصير `WEBHOOK_SECRET`

- **الخيار أ (إن كان مسار Webhook مطلوبًا في V1):** تسجيل مسار `POST /api/v1/integration/webhooks/accountant` في `httpapi/routes.go` وحمايته عبر `security.VerifyWebhookSignature(body, sig, []byte(cfg.WebhookSecret))` وتمرير `cfg.WebhookSecret` من `cmd/api/main.go`.
- **الخيار ب (إن كان مؤجلًا لمرحلة لاحقة):** إزالة شرط `if cfg.WebhookSecret == ""` الإلزامي من `configs/config.go:43-45` وجعله اختياريًا حتى يُربط مسار الـ Webhook، وتحديث `configs/.env.example` و`docker-compose.phase6.yml`.

---

## 3. معايير التحقق والقبول

1. اختبار تكامل يثبت قراءة الصلاحيات من جداول `0001_security_and_audit.sql` وفرضها في `AuthorizationMiddleware`.
2. اختبار وحدة يثبت رفض JWT بدون `exp` أو منتهي الصلاحية بـ `401`.
3. اختبار يثبت أن المستخدم الحامل لأكثر من دور يحصل على مجموع صلاحياته المتوقع وفق القاعدة الموثقة.
4. عدم وجود متغيرات بيئة إلزامية ميتة في `configs/config.go`.
