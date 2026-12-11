# Information Architecture

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-IA`
- Version / status: `0.1.0` / `Draft` (Phase 4)
- Last reviewed: `2026-12-11`
- Sources and versions:
  - [`docs/ui-requirements/04-ia-and-screens.md`](../ui-requirements/04-ia-and-screens.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ui-requirements/02-domain-and-actors.md`](../ui-requirements/02-domain-and-actors.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ux/01-user-experience.md`](01-user-experience.md) (`v0.1.0`)
  - [`docs/ux/02-platform-strategy.md`](02-platform-strategy.md) (`v0.1.0`)

## 1. IA principles

- **User-goal organizing principles:** Group destinations around the four operational Order-to-Cash stages (`Operations & Reports`, `Master Data & Pricing`, `Sales Execution`, `Billing, Collections & Returns`) rather than backend Go module packages (`customers`, `catalog`, `pricing`, `quotations`, `orders`, `credit`, `fulfillment`, `invoicing`, `payments`, `returns`, `sales_reporting`).
- **Naming principles:** Use clear Arabic (`ar`, initial) and English (`en`) domain terminology consistent with [`GLOSSARY_AND_FINANCIAL_INVARIANTS.md`](../architecture/GLOSSARY_AND_FINANCIAL_INVARIANTS.md). Avoid internal technical terms (e.g., "Projection", "Outbox", "ACL") in primary navigation labels.
- **Grouping rules:** Keep navigation shallow (max 2 levels). Separate `Sales Orders` (`SCR-006`) from `Invoicing` (`SCR-008`) and `Payments` (`SCR-009`) because of distinct lifecycles, Segregation of Duties (`SoD`), and accounting boundaries.
- **Access/permission constraints:** Navigation visibility follows JWT RBAC (`sales.read`, `sales.create`, `sales.modify`, `sales.approve`) within `tenant_id` + `company_id`. Unsupported capabilities (`GAP-012` audit logs, `GAP-013` admin/DLQ) are excluded from navigation rather than shown as broken links.

## 2. Sitemap / hierarchy

```text
Sales Workspace (Tenant + Company scoped via JWT — SCR-001)
├── UX-IA-001 العمليات والتقارير / Operations & Reports
│   └── UX-IA-002 لوحة العمليات والتقارير / Sales Operations & Aging Reports (SCR-010) [Ready]
├── UX-IA-003 البيانات الأساسية والتسعير / Master Data & Pricing
│   ├── UX-IA-004 العملاء / Customers (SCR-002) [Conditional: GAP-001, GAP-005]
│   ├── UX-IA-005 كتالوج المنتجات / Product Catalog (SCR-003) [Ready: Read / Conditional: Create GAP-002]
│   └── UX-IA-006 حاسبة التسعير / Pricing Simulator (SCR-004) [Ready]
├── UX-IA-007 تنفيذ المبيعات / Sales Execution
│   ├── UX-IA-008 عروض الأسعار / Quotations (SCR-005) [Conditional: GAP-001, GAP-014]
│   ├── UX-IA-009 أوامر البيع والاعتمادات / Sales Orders & Approvals (SCR-006) [Conditional: GAP-001, GAP-005, GAP-007, GAP-010]
│   └── UX-IA-010 تسجيل التسليم / Delivery Recording (SCR-007) [Conditional: GAP-001, GAP-005]
└── UX-IA-011 الفوترة والتحصيل والمرتجعات / Billing, Collections & Returns
    ├── UX-IA-012 الفواتير وإشعارات التسوية / Invoicing & Adjustment Notes (SCR-008) [Conditional: GAP-001, GAP-005]
    ├── UX-IA-013 المدفوعات والاسترداد / Payments & Refunds (SCR-009) [Conditional / Blocked on Allocate: GAP-009, Cashier: GAP-015]
    └── UX-IA-014 مرتجعات المبيعات / Sales Returns (SCR-011) [Conditional / Blocked on Reject: GAP-008]
```

## 3. Node inventory

| IA ID | Label (Arabic) | Label (English) | Parent ID | Purpose/content | User groups | Visibility/access rule | Destination/route ID | Source requirement IDs | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-IA-001` | العمليات والتقارير | Operations & Reports | Root | Group for operational monitoring & aging reports | `UX-USR-001`..`005` | Visible if `sales.read` | Group header | `WF-010`, `CAP-010` | `Ready` |
| `UX-IA-002` | لوحة العمليات والتقارير | Sales Operations & Aging Reports | `UX-IA-001` | Sales summary, fulfillment backlog, commercial aging | `UX-USR-001`..`005` | `sales.read` | `UX-NAV-002` (`SCR-010`) | `UIR-025`..`027` | `Ready` |
| `UX-IA-003` | البيانات الأساسية والتسعير | Master Data & Pricing | Root | Group for customers, catalog, and pricing | `UX-USR-001`..`005` | Visible if `sales.read` or `pricing.read` | Group header | `WF-001`..`003` | `Ready` (partial) |
| `UX-IA-004` | العملاء | Customers | `UX-IA-003` | Customer UUID lookup, onboarding, status change | `UX-USR-001`, `002`, `005` | `sales.read` / `sales.create` / `sales.modify` | `UX-NAV-003` (`SCR-002`) | `UIR-003`..`005` | `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`) |
| `UX-IA-005` | كتالوج المنتجات | Product Catalog | `UX-IA-003` | Sellable items list, detail view, product creation | `UX-USR-001`..`005` | `sales.read`; create requires `sales.modify` | `UX-NAV-004` (`SCR-003`) | `UIR-006`, `007` | `Ready` (Read; `GAP-003` perf) / `Conditional` (Create: `GAP-002`, `GAP-004`) |
| `UX-IA-006` | حاسبة التسعير | Pricing Simulator | `UX-IA-003` | Real-time line pricing, tax, and discount approval check | `UX-USR-001`..`003` | `sales.read` / `pricing.read` | `UX-NAV-005` (`SCR-004`) | `UIR-008` | `Ready` (`GAP-004` PascalCase) |
| `UX-IA-007` | تنفيذ المبيعات | Sales Execution | Root | Group for quotations, orders, and deliveries | `UX-USR-001`, `002` | Visible if `sales.create` or `sales.modify` or `sales.approve` | Group header | `WF-004`..`006` | `Conditional` |
| `UX-IA-008` | عروض الأسعار | Quotations | `UX-IA-007` | Create and confirm quotations | `UX-USR-001`, `002` | `sales.create` / `sales.modify` | `UX-NAV-006` (`SCR-005`) | `UIR-009`, `010` | `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`, `GAP-014`) |
| `UX-IA-009` | أوامر البيع والاعتمادات | Sales Orders & Approvals | `UX-IA-007` | Create, approve (SoD), confirm, cancel orders | `UX-USR-001`, `002` | `sales.create` / `sales.approve` / `sales.modify` | `UX-NAV-007` (`SCR-006`) | `UIR-011`..`015` | `Conditional` (`GAP-001`, `GAP-005`, `GAP-007`, `GAP-010`, `GAP-011`) |
| `UX-IA-010` | تسجيل التسليم | Delivery Recording | `UX-IA-007` | Record partial/full delivery for confirmed order | `UX-USR-002` | `sales.modify` | `UX-NAV-008` (`SCR-007`) | `UIR-016` | `Conditional` (`GAP-001`, `GAP-005`) |
| `UX-IA-011` | الفوترة والتحصيل والمرتجعات | Billing, Collections & Returns | Root | Group for invoicing, payments, and returns | `UX-USR-001`, `002`, (`004` pending `GAP-015`) | Visible if `sales.create` or `sales.modify` or `sales.approve` | Group header | `WF-007`..`009` | `Conditional` / `Partially Blocked` |
| `UX-IA-012` | الفواتير وإشعارات التسوية | Invoicing & Adjustment Notes | `UX-IA-011` | Draft invoice, approve/post (SoD), credit/debit notes | `UX-USR-001`, `002` | `sales.create` / `sales.approve` / `sales.modify` | `UX-NAV-009` (`SCR-008`) | `UIR-017`..`020` | `Conditional` (`GAP-001`, `GAP-005`) |
| `UX-IA-013` | المدفوعات والاسترداد | Payments & Refunds | `UX-IA-011` | Record payment/advance, refund; allocate (`Blocked`) | `UX-USR-002`, (`UX-USR-004` blocked `GAP-015`) | `sales.modify` | `UX-NAV-010` (`SCR-009`) | `UIR-021`..`024` | `Partially Blocked` (`GAP-001`, `GAP-009`, `GAP-015`) |
| `UX-IA-014` | مرتجعات المبيعات | Sales Returns | `UX-IA-011` | Request, approve, inspect, complete return; reject (`Blocked`) | `UX-USR-001`, `002` | `sales.create` / `sales.approve` / `sales.modify` | `UX-NAV-011` (`SCR-011`) | `UIR-028`..`032` | `Partially Blocked` (`GAP-001`, `GAP-005`, `GAP-008`) |

## 4. Taxonomy and content relationships

| Concept/content type | Definition | Related concepts | Naming rule | Search/filter need | Source of truth |
| --- | --- | --- | --- | --- | --- |
| Customer (`DOM-001`) | Tenant/company commercial account | Quotations, Orders, Invoices, Payments | Arabic/English name + `CustomerCode` | Client-side blocked by missing `GET /customers` (`GAP-001`); UUID lookup only | `customers` module |
| Product (`DOM-002`) | `GOODS` or `SERVICE` sellable item | Pricing, Quotation/Order/Invoice lines | `Name` + `SKU` | Client-side search/filter on `GET /products` (`GAP-003` unpaginated) | `catalog` module |
| Sales Order (`DOM-006`) | Core commercial commitment with 4 status dimensions | Customer, Quotation, Delivery, Invoice | `order_number` + UUID | Blocked by `GAP-001` | `orders` module |
| Sales Invoice & Notes (`DOM-008`) | Commercial invoice (`DRAFT`/`COMMERCIAL_POSTED`) + async accounting status | Order, PaymentAllocation, Credit/Debit Notes | `invoice_number` + UUID | Blocked by `GAP-001` | `invoicing` module |
| Payment & Refund (`DOM-009`) | Cash receipt (`PAYMENT`/`ADVANCE`) or refund | Customer, Invoice | Payment UUID + `idempotency_key` | Blocked by `GAP-001` | `payments` module |
| Sales Return (`DOM-010`) | Return lifecycle (`Requested` -> `Approved` -> `Inspected` -> `Completed`) | Invoice/Delivery, auto `CreditNote` | `return_number` + UUID | Blocked by `GAP-001` | `returns` module |

## 5. Labels and terminology

| Term ID | Arabic label | English label | Meaning | Avoid/confusable terms | Approval/status |
| --- | --- | --- | --- | --- | --- |
| `UX-TRM-001` | أمر بيع | Sales Order | Commercial order (`DOM-006`) | "طلب" alone (confusable with Return Request) | `Recommendation` |
| `UX-TRM-002` | عرض سعر | Quotation | Time-bound price offer (`DOM-004`) | "تسعيرة" (confusable with Pricing Simulator) | `Recommendation` |
| `UX-TRM-003` | مُرحّل تجاريًا | Commercially Posted | Invoice posted in sales (`COMMERCIAL_POSTED`), pending/synced to accounting | "مُرحّل محاسبيًا" (that is `AccountingStatus = POSTED`) | `Recommendation` (aligned with `STA-011`, `STA-012`) |
| `UX-TRM-004` | إشعار دائن / إشعار مدين | Credit Note / Debit Note | Post-invoice financial adjustments | "خصم" (discount is pre-invoice) | `Recommendation` (aligned with `DOM-008`) |
| `UX-TRM-005` | فصل المهام (SoD) | Segregation of Duties | Approver cannot be creator/requester | "عدم صلاحية" (generic 403) | `Recommendation` (aligned with `EVD-003`) |

## 6. Findability and structural review

- **Most common destinations:** `UX-IA-002` (Operations & Reports), `UX-IA-005` (Product Catalog), `UX-IA-009` (Sales Orders), `UX-IA-012` (Invoicing).
- **Deep or high-friction paths:** Because `GAP-001` removes list/search endpoints for Customers, Quotations, Orders, Deliveries, Invoices, Payments, and Returns, users must currently enter by known UUID. Once `GAP-001` is resolved, each workspace will open with a searchable list table and slide-over/detail route.
- **Items that are not navigation destinations and why:**
  - `SCR-001` (Session & Scope Guard) is a global shell/guard wrapper, not a sidebar destination.
  - `Audit Logs` (`GAP-012`), `Customer Credit Exposure` (`GAP-011`), and `Admin/DLQ/Reconcile` (`GAP-013`) have no HTTP endpoints and are excluded from navigation.
  - `OPR-001..003` (`/healthz`, `/readyz`, `/metrics`) are operational/infra endpoints, not user navigation items.

## 7. Open questions and validation

| ID | Question/risk | Impact | Validation or decision needed | Owner/status |
|---|---|---|---|---|
| `UX-Q-006` | When `GAP-001` is implemented, should `Delivery Recording` (`SCR-007`) be a standalone destination or an embedded tab inside `Sales Order` (`SCR-006`)? | Reduces context switching for managers | Validate with `UX-USR-002` workflow (`DEC-007`) | UX / Product (`Pending`) |
