# مصفوفة تتبع قواعد العمل (BR Traceability Matrix)

> الحالة الحالية: المصفوفة توثق التتبع الدلالي فقط.
> حالة `موثقة` تعني اكتمال التوثيق، وليست `Verified` تنفيذية ولا تجيز اعتبار مسار no-op أو in-memory دليلًا على جاهزية قاعدة العمل.

| ID | المصدر | سيناريو/اختبار القبول | الحالة |
| :--- | :--- | :--- | :--- |
| BR-CUST-01 | [01-customers.md](../analysis/01-customers.md) | customer identity, customer_ref, currency activation | موثقة؛ تنفيذ متوقع في P3 |
| BR-CUST-02 | [01-customers.md](../analysis/01-customers.md) | suspended customer cannot create a new sale | موثقة؛ تنفيذ متوقع في P3 |
| BR-CUST-03 | [01-customers.md](../analysis/01-customers.md) | blocked customer and open-order review | موثقة؛ تنفيذ متوقع في P3 |
| BR-CUST-04 | [01-customers.md](../analysis/01-customers.md) | immutable customer_ref/currency and audit route | موثقة؛ تنفيذ متوقع في P3 |
| BR-CUST-05 | [01-customers.md](../analysis/01-customers.md) | billing address required for deferred sale | موثقة؛ تنفيذ متوقع في P3 |
| BR-CUST-06 | [01-customers.md](../analysis/01-customers.md) | payment_terms_days >= 0 | موثقة؛ تنفيذ متوقع في P3 |
| BR-CAT-01 | [02-catalog.md](../analysis/02-catalog.md) | non-sellable or archived item rejected | موثقة؛ تنفيذ متوقع في P3 |
| BR-CAT-02 | [02-catalog.md](../analysis/02-catalog.md) | valid item UoM conversion > 0 | موثقة؛ تنفيذ متوقع في P3 |
| BR-CAT-03 | [02-catalog.md](../analysis/02-catalog.md) | GOODS/SERVICE fulfillment routing | موثقة؛ تنفيذ متوقع في P3/P4 |
| BR-CAT-04 | [02-catalog.md](../analysis/02-catalog.md) | used item_ref cannot be changed/deleted | موثقة؛ تنفيذ متوقع في P3 |
| BR-CAT-05 | [02-catalog.md](../analysis/02-catalog.md) | taxable item requires valid tax_code | موثقة؛ تنفيذ متوقع في P3 |
| BR-PRC-01 | [03-pricing.md](../analysis/03-pricing.md) | base, line discount, document discount, tax, total sequence | موثقة؛ تنفيذ متوقع في P3 |
| BR-PRC-02 | [03-pricing.md](../analysis/03-pricing.md) | no negative price and no discount above 100 percent | موثقة؛ تنفيذ متوقع في P3 |
| BR-PRC-03 | [03-pricing.md](../analysis/03-pricing.md) | overlapping price lists resolve by priority/customization | موثقة؛ تنفيذ متوقع في P3 |
| BR-PRC-04 | [03-pricing.md](../analysis/03-pricing.md) | manual discount above role limit requires approval | موثقة؛ تنفيذ متوقع في P3 |
| BR-PRC-05 | [03-pricing.md](../analysis/03-pricing.md) | currency rounding at line and document totals | موثقة؛ تنفيذ متوقع في P3 |
| BR-PRC-06 | [03-pricing.md](../analysis/03-pricing.md) | price-rule changes do not alter approved snapshots | موثقة؛ تنفيذ متوقع في P3 |
| BR-QUO-01 | [04-quotations.md](../analysis/04-quotations.md) | valid_until >= issue_date | موثقة؛ تنفيذ متوقع في P3 |
| BR-QUO-02 | [04-quotations.md](../analysis/04-quotations.md) | expired quotation cannot confirm or convert | موثقة؛ تنفيذ متوقع في P3 |
| BR-QUO-03 | [04-quotations.md](../analysis/04-quotations.md) | confirmed quotation lines/prices cannot change | موثقة؛ تنفيذ متوقع في P3 |
| BR-QUO-04 | [04-quotations.md](../analysis/04-quotations.md) | converted quotation cannot convert twice | موثقة؛ تنفيذ متوقع في P3 |
| BR-QUO-05 | [04-quotations.md](../analysis/04-quotations.md) | suspended/blocked customer or un-sellable item rejected | موثقة؛ تنفيذ متوقع في P3 |
| BR-CRD-01 | [05-credit.md](../analysis/05-credit.md) | current + pending + new exposure calculation | موثقة؛ تنفيذ متوقع في P3 |
| BR-CRD-02 | [05-credit.md](../analysis/05-credit.md) | exposure above credit_limit requires approval | موثقة؛ تنفيذ متوقع في P3 |
| BR-CRD-03 | [05-credit.md](../analysis/05-credit.md) | overdue above grace_days blocks or escalates | موثقة؛ تنفيذ متوقع في P3 |
| BR-CRD-04 | [05-credit.md](../analysis/05-credit.md) | prepaid/cash is not blocked by credit limit | موثقة؛ تنفيذ متوقع في P3 |
| BR-CRD-05 | [05-credit.md](../analysis/05-credit.md) | stale exposure requires approval | موثقة؛ تنفيذ متوقع في P3/P5 |
| BR-ORD-01 | [06-orders.md](../analysis/06-orders.md) | order requires positive lines and non-negative price | موثقة؛ تنفيذ متوقع في P4 |
| BR-ORD-02 | [06-orders.md](../analysis/06-orders.md) | Confirmed order snapshots prices and billing policy | موثقة؛ تنفيذ متوقع في P4 |
| BR-ORD-03 | [06-orders.md](../analysis/06-orders.md) | discount/credit exception moves order to Pending | موثقة؛ تنفيذ متوقع في P4 |
| BR-ORD-04 | [06-orders.md](../analysis/06-orders.md) | creator cannot approve own exception (SoD) | موثقة؛ تنفيذ متوقع في P2/P4 |
| BR-ORD-05 | [06-orders.md](../analysis/06-orders.md) | confirmed order lines/prices are immutable | موثقة؛ تنفيذ متوقع في P4 |
| BR-ORD-06 | [06-orders.md](../analysis/06-orders.md) | cancellation prohibited after execution starts | موثقة؛ تنفيذ متوقع في P4 |
| BR-ORD-07 | [06-orders.md](../analysis/06-orders.md) | order closes only after fulfillment, invoicing and settlement | موثقة؛ تنفيذ متوقع في P4 |
| BR-FUL-01 | [07-fulfillment.md](../analysis/07-fulfillment.md) | delivery only from Confirmed order | موثقة؛ تنفيذ متوقع في P4 |
| BR-FUL-02 | [07-fulfillment.md](../analysis/07-fulfillment.md) | positive delivery quantity cannot exceed remainder | موثقة؛ تنفيذ متوقع في P4 |
| BR-FUL-03 | [07-fulfillment.md](../analysis/07-fulfillment.md) | partial and complete delivery state transitions | موثقة؛ تنفيذ متوقع في P4 |
| BR-FUL-04 | [07-fulfillment.md](../analysis/07-fulfillment.md) | SERVICE fulfillment follows service completion policy | موثقة؛ تنفيذ متوقع في P4 |
| BR-FUL-05 | [07-fulfillment.md](../analysis/07-fulfillment.md) | confirmed delivery cannot change after linked invoice | موثقة؛ تنفيذ متوقع في P4 |
| BR-INV-01 | [08-invoicing.md](../analysis/08-invoicing.md) | invoice requires positive lines | موثقة؛ تنفيذ متوقع في P4 |
| BR-INV-02 | [08-invoicing.md](../analysis/08-invoicing.md) | Delivered policy cannot invoice more than delivered minus invoiced | موثقة؛ تنفيذ متوقع في P4/P6 |
| BR-INV-03 | [08-invoicing.md](../analysis/08-invoicing.md) | Ordered policy cannot invoice more than ordered minus invoiced | موثقة؛ تنفيذ متوقع في P4 |
| BR-INV-04 | [08-invoicing.md](../analysis/08-invoicing.md) | credit note requires valid original invoice and customer/company match | موثقة؛ تنفيذ متوقع في P4 |
| BR-INV-05 | [08-invoicing.md](../analysis/08-invoicing.md) | credit notes cannot exceed original net invoice | موثقة؛ تنفيذ متوقع في P4 |
| BR-INV-06 | [08-invoicing.md](../analysis/08-invoicing.md) | accounting mapping changes do not rewrite posted invoice snapshot | موثقة؛ تنفيذ متوقع في P4/P5 |
| BR-INV-07 | [08-invoicing.md](../analysis/08-invoicing.md) | invoice creator cannot post own invoice where SoD applies | موثقة؛ تنفيذ متوقع في P2/P4 |
| BR-PAY-01 | [09-payments.md](../analysis/09-payments.md) | allocation only to posted same-customer/currency/company invoice | موثقة؛ تنفيذ متوقع في P4 |
| BR-PAY-02 | [09-payments.md](../analysis/09-payments.md) | allocation cannot exceed open invoice unless advance policy applies | موثقة؛ تنفيذ متوقع في P4 |
| BR-PAY-03 | [09-payments.md](../analysis/09-payments.md) | payment allocations cannot exceed payment amount | موثقة؛ تنفيذ متوقع في P4 |
| BR-PAY-04 | [09-payments.md](../analysis/09-payments.md) | advance received without immediate invoice and allocated later | موثقة؛ تنفيذ متوقع في P4 |
| BR-PAY-05 | [09-payments.md](../analysis/09-payments.md) | refund cannot exceed refundable credit or unallocated advance | موثقة؛ تنفيذ متوقع في P4 |
| BR-PAY-06 | [09-payments.md](../analysis/09-payments.md) | payment commercial registration does not imply accounting posting | موثقة؛ تنفيذ متوقع في P4/P5 |
| BR-RET-01 | [10-returns.md](../analysis/10-returns.md) | return has invoice/delivery reference and documented reason | موثقة؛ تنفيذ متوقع في P4 |
| BR-RET-02 | [10-returns.md](../analysis/10-returns.md) | return quantity cannot exceed deliverable/invoiced less prior returns | موثقة؛ تنفيذ متوقع في P4 |
| BR-RET-03 | [10-returns.md](../analysis/10-returns.md) | Requested to Approved to Inspected to Completed or Rejected | موثقة؛ تنفيذ متوقع في P4 |
| BR-RET-04 | [10-returns.md](../analysis/10-returns.md) | credit note publication only after inspection/approval | موثقة؛ تنفيذ متوقع في P4 |
| BR-RET-05 | [10-returns.md](../analysis/10-returns.md) | return lines use original prices and taxes | موثقة؛ تنفيذ متوقع في P4 |
| BR-INT-01 | [11-integration.md](../analysis/11-integration.md) | supplier_ref prohibited in every sales payload | موثقة؛ تنفيذ متوقع في P5 |
| BR-INT-02 | [11-integration.md](../analysis/11-integration.md) | valid UUID and non-zero timestamps before outbox | موثقة؛ تنفيذ متوقع في P5 |
| BR-INT-03 | [11-integration.md](../analysis/11-integration.md) | isolated tenant/company/sales ordering_key | موثقة؛ تنفيذ متوقع في P5 |
| BR-INT-04 | [11-integration.md](../analysis/11-integration.md) | transient errors retry with backoff then DLQ | موثقة؛ تنفيذ متوقع في P5 |
| BR-INT-05 | [11-integration.md](../analysis/11-integration.md) | semantic rejects stop retry and raise admin alert | موثقة؛ تنفيذ متوقع في P5 |
| BR-INT-06 | [11-integration.md](../analysis/11-integration.md) | reconciliation status queries event before blind resend | موثقة؛ تنفيذ متوقع في P5 |
| BR-REP-01 | [12-sales-reporting.md](../analysis/12-sales-reporting.md) | every report query is tenant/company scoped and authorized | موثقة؛ تنفيذ متوقع في P5 |
| BR-REP-02 | [12-sales-reporting.md](../analysis/12-sales-reporting.md) | projection replay ignores previously processed event_id | موثقة؛ تنفيذ متوقع في P5 |
| BR-REP-03 | [12-sales-reporting.md](../analysis/12-sales-reporting.md) | report aggregates use decimal/NUMERIC and rounding policy | موثقة؛ تنفيذ متوقع في P5 |
| BR-REP-04 | [12-sales-reporting.md](../analysis/12-sales-reporting.md) | commercial aging is operational and not a GL report | موثقة؛ تنفيذ متوقع في P5 |
| BR-AUD-01 | [13-audit.md](../analysis/13-audit.md) | critical create/approve/change/cancel/send writes audit in same transaction | موثقة؛ تنفيذ متوقع في P2 |
| BR-AUD-02 | [13-audit.md](../analysis/13-audit.md) | modifications retain before/after state | موثقة؛ تنفيذ متوقع في P2 |
| BR-AUD-03 | [13-audit.md](../analysis/13-audit.md) | passwords, tokens and secrets are redacted | موثقة؛ تنفيذ متوقع في P2 |
| BR-AUD-04 | [13-audit.md](../analysis/13-audit.md) | audit logs are read-only except authorized auditor/admin roles | موثقة؛ تنفيذ متوقع في P2 |
| BR-SEC-01 | [14-security.md](../analysis/14-security.md) | tenant/company scope and RBAC enforced before action | موثقة؛ تنفيذ متوقع في P2 |
| BR-SEC-02 | [14-security.md](../analysis/14-security.md) | SoD prevents creator from approving own invoice/discount | موثقة؛ تنفيذ متوقع في P2 |
| BR-SEC-03 | [14-security.md](../analysis/14-security.md) | Sales Auditor is read-only | موثقة؛ تنفيذ متوقع في P2 |
| BR-SEC-04 | [14-security.md](../analysis/14-security.md) | Integration Operator cannot mutate commercial master data | موثقة؛ تنفيذ متوقع في P2 |
| BR-SEC-05 | [14-security.md](../analysis/14-security.md) | HMAC and token validation for internal/webhook calls | موثقة؛ تنفيذ متوقع في P2 |

## فهرس أدلة الاختبار المطلوبة

| دليل الاختبار | الموقع المتوقع | نوعه |
| :--- | :--- | :--- |
| وحدات المجال | `internal/<module>/domain/*_test.go` | unit |
| حدود المعمارية | `tests/architecture/boundaries_test.go` | architecture |
| عقود REST | `tests/contract/openapi/*_test.go` | contract |
| التكامل المحاسبي | `tests/integration/accountant/*_test.go` | integration |
| سباقات Go | `go test -race ./...` | concurrency |
