# المرحلة 3: البيانات المرجعية ومحرك التسعير والائتمان والعروض (`Phase 3`)

> **المرجع الرئيسي:** [IMPLEMENTATION_PLAN_V1.md](../../IMPLEMENTATION_PLAN_V1.md)  
> **الوحدات المستهدفة:** [01-customers.md](../../analysis/01-customers.md), [02-catalog.md](../../analysis/02-catalog.md), [03-pricing.md](../../analysis/03-pricing.md), [05-credit.md](../../analysis/05-credit.md), [04-quotations.md](../../analysis/04-quotations.md)  
> **شروط الدخول:** اكتمال المرحلة 2.

---

## الخطوة 3.1: هجرات قاعدة البيانات (`migrations/0002` – `0006`)

1. `0002_customers.sql`:
   - `customers` (`id, tenant_id, company_id, customer_code, customer_ref, name, default_currency, payment_terms_days, status, created_at, updated_at`) مع قيود Unique على `(tenant_id, company_id, customer_code)` و`(tenant_id, company_id, customer_ref)` و`CHECK (payment_terms_days >= 0)`.
   - `customer_addresses` (مع `is_billing_default`), `customer_contacts`.
2. `0003_catalog.sql`:
   - `product_categories`, `units_of_measure` (`conversion_factor NUMERIC(18,6) CHECK (conversion_factor > 0)`), `products` (`sku`, `item_ref`, `item_type IN ('GOODS','SERVICE')`, `base_uom_id`, `tax_code`, `is_sellable`).
3. `0004_pricing.sql`:
   - `price_lists` (`currency`, `priority`, `valid_from`, `valid_to`), `price_list_items` (`unit_price NUMERIC(18,4) CHECK (unit_price >= 0)`), `discount_rules` (`max_role_discount_pct`).
4. `0005_credit.sql`:
   - `credit_limits` (`credit_limit NUMERIC(18,4) CHECK (credit_limit >= 0)`, `grace_days`), `credit_exposure_snapshots` (`open_ar_balance`, `overdue_amount`, `oldest_overdue_days`, `as_of`, `source_sequence`, `synced_at`, `expires_at`).
5. `0006_quotations.sql`:
   - `quotations` (`status`, `issue_date`, `valid_until`, `currency`, `totals...`), `quotation_lines`.

---

## الخطوة 3.2: تنفيذ `customers` و`catalog` (Pragmatic Layered)

1. **`customers`:**
   - تنفيذ `CreateCustomer`, `UpdateCustomer`, `ChangeCustomerStatus`, `GetCustomerProfile`, `EnsureCustomerActive`.
   - تطبيق `BR-CUST-01..06` (منع `Suspended`/`Blocked` في الطلبات الجديدة، اشتراط عنوان فوترة للبيع الآجل، تسجيل تغيير `customer_ref` في `audit`).
   - ربط مسارات HTTP: `POST /api/v1/customers`, `GET /api/v1/customers/{id}`, `PATCH /api/v1/customers/{id}/status`.
2. **`catalog`:**
   - تنفيذ `CreateProduct`, `DeactivateProduct`, `GetSellableItems`, `ValidateItemUnit`.
   - تطبيق `BR-CAT-01..05` (منع بيع المعطل، صحة UoM، تصنيف `GOODS`/`SERVICE`، منع تغيير `item_ref` بعد الاستخدام).
   - ربط مسارات HTTP: `POST /api/v1/products`, `GET /api/v1/products/{id}`.

---

## الخطوة 3.3: تنفيذ `pricing` (Hexagonal + Domain Service)

1. **طبقة `domain/` (نقية 100%):**
   - Value Objects: `Money`, `PricingRequest`, `LineQuote`, `PricingBreakdown`.
   - `PricingCalculator`: حساب `base_price` ← `line_discount` ← `document_discount` ← `tax` ← `total` باستخدام `shopspring/decimal` فقط (`BR-PRC-01..06`).
   - إرجاع `RequiresDiscountApproval = true` عند تجاوز سقف الدور (`BR-PRC-04`).
2. **طبقة `application/` و`adapters/postgres/`:**
   - جلب قوائم الأسعار النشطة وحسم الأولوية (`BR-PRC-03`).
3. **اختبارات حتمية:** اختبار كسور التقريب للعملات، الخصومات المركبة، ورفض الأسعار السالبة أو الخصم `> 100%`.

---

## الخطوة 3.4: تنفيذ `credit` (Hexagonal + Policy Service)

1. **طبقة `domain/`:**
   - `CreditPolicy.Evaluate(limit, snapshot, newOrderTotal, isPrepaid, now)`:
     - `Prepaid / Cash` ← `Approved` (`BR-CRD-04`).
     - `snapshot` غائبة أو `now > expires_at` ← `RequiresManagerApproval` مع `ExposureSnapshotStale` (`BR-CRD-05`).
     - `overdue > 0 && oldest_overdue_days > grace_days` ← `Blocked` أو `RequiresManagerApproval` (`BR-CRD-03`).
     - `exposure + newOrderTotal > credit_limit` ← `RequiresManagerApproval` (`BR-CRD-02`).
2. **طبقة `application/`:**
   - تنفيذ `SyncExposureSnapshot` مع حماية `as_of` / `source_sequence` ضد التحديثات المتأخرة.

---

## الخطوة 3.5: تنفيذ `quotations` (Hexagonal + Lightweight DDD)

1. **طبقة `domain/`:** `Quotation` Aggregate + State Machine (`Draft` ← `Sent` ← `Confirmed` / `Expired` / `Cancelled` / `Converted`).
2. **قواعد العمل:** `BR-QUO-01..05` (انتهاء الصلاحية عبر `Clock`، ثبات الأسعار بعد `Confirmed`، منع التحويل المكرر).
3. **مسارات HTTP:** `POST /api/v1/quotations`, `POST /api/v1/quotations/{id}/confirm`.

---

## معايير الخروج (Exit Criteria)

- [ ] اجتياز جميع اختبارات قواعد العمل: `BR-CUST-01..06`, `BR-CAT-01..05`, `BR-PRC-01..06`, `BR-CRD-01..05`, `BR-QUO-01..05`.
- [ ] اجتياز `boundaries_test.go` (خلو `pricing/internal/domain`, `credit/internal/domain`, `quotations/internal/domain` من `pgx` و`http`).
- [ ] `go test -race ./...` يمر بنجاح.
