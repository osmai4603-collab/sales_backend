# Navigation Model and User Journeys

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-NAVIGATION`
- Version / status: `0.1.0` / `Draft` (Phase 5)
- Last reviewed: `2026-12-11`
- Sources and versions:
  - [`docs/ux/03-information-architecture.md`](03-information-architecture.md) (`v0.1.0`)
  - [`docs/ux/02-platform-strategy.md`](02-platform-strategy.md) (`v0.1.0`)
  - [`docs/ui-requirements/03-needs-and-workflows.md`](../ui-requirements/03-needs-and-workflows.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ui-requirements/04-ia-and-screens.md`](../ui-requirements/04-ia-and-screens.md) (`v1.0.0`, commit `8b59712`)

## 1. Navigation goals and principles

- **Primary tasks served:** Fast switching between O2C stages, clear visibility of active `TenantID` + `CompanyID` scope, safe handling of unsaved financial forms, and transparent distinction between `Ready`, `Conditional`, and `Blocked` actions.
- **Navigation principles:** Persistent collapsible sidebar on desktop (`>= 1024px`), top utility bar for Tenant/Company context, locale switcher (`ar`/`en`), theme toggle (`Light`/`Dark`), and user role/session status.
- **Platform scope:** Desktop-primary Responsive Web (`Primary`), Tablet/Small-viewport adaptive web (`Secondary`).

## 2. Navigation patterns by platform

| Platform/form factor | Primary pattern | Secondary/contextual pattern | Utility navigation | Responsive changes | Rationale/status |
| --- | --- | --- | --- | --- | --- |
| **Desktop Web (`>= 1024px`)** | Persistent logical-start sidebar (`240px`–`260px`, collapsible to icon rail) grouped by 4 IA areas | In-page tabs (e.g., `SCR-010` report tabs, `SCR-006` order details/approvals) & action drawers | Top bar: `Tenant/Company` badge, Locale (`العربية`/`English`), Theme (`Light`/`Dark`), User/Session menu | Collapses to icon rail on `1024px`–`1279px` when needed | `Recommendation` — optimal for high-frequency O2C switching |
| **Tablet / Narrow Web (`< 1024px`)** | Drawer navigation triggered from top bar menu button | Stacked sections or scrollable tabs | Same utility bar; secondary items collapse into user menu | Sidebar becomes off-canvas drawer (`RTL`/`LTR` aware) | `Recommendation` — preserves full destination access |

## 3. Route inventory

| Route ID | Destination/screen ID | Entry points | Exit destinations | Back behavior | Direct entry/deep link | Access condition | Unsaved work/session behavior | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-NAV-001` | `SCR-001` (Session & Scope Guard) | Any protected route on `401`/`403` | Redirects back to intended route after OIDC/IdP re-auth | Browser back blocked to stale protected state | Evaluates JWT before rendering child route | Valid JWT (`tenant_id`, `company_id`, `user_id`) | Memory-only during session + modal re-auth (`UX-DEC-004`, `UX-DEC-005`) | `Ready` (`DEC-001`, `DEC-002` Approved) |
| `UX-NAV-002` | `SCR-010` (Operations & Reports) | Sidebar `UX-IA-002`, default landing page | `SCR-003`, `SCR-006` | Standard browser history | Deep-linkable with `?tab=&from=&to=` | `sales.read` | Read-only (no unsaved work) | `Ready` |
| `UX-NAV-003` | `SCR-002` (Customers) | Sidebar `UX-IA-004` | `SCR-006`, `SCR-005` | Prompts if form dirty | `/customers` or `/customers/:id` (UUID lookup) | `sales.read` / `sales.create` / `sales.modify` | Dirty-form leave guard | `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`) |
| `UX-NAV-004` | `SCR-003` (Product Catalog) | Sidebar `UX-IA-005` | `SCR-004` | Prompts if create drawer dirty | `/products` or `/products/:id` | `sales.read`; create: `sales.modify` | Dirty-form guard on create | `Ready` (Read; `GAP-003`) / `Conditional` (Create: `GAP-002`, `GAP-004`) |
| `UX-NAV-005` | `SCR-004` (Pricing Simulator) | Sidebar `UX-IA-006`, `UX-SCR-003` | `SCR-005`, `SCR-006` | Standard browser history | `/pricing-simulator` | `sales.read` / `pricing.read` | Optional reset confirmation | `Ready` (`GAP-004`) |
| `UX-NAV-006` | `SCR-005` (Quotations) | Sidebar `UX-IA-008` | `SCR-002` | Prompts if draft dirty | `/quotations` (UUID lookup/create) | `sales.create` / `sales.modify` | Dirty-form leave guard | `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`, `GAP-014`) |
| `UX-NAV-007` | `SCR-006` (Sales Orders) | Sidebar `UX-IA-009` | `SCR-007`, `SCR-008` | Prompts if draft dirty | `/orders` (UUID lookup/create) | `sales.create` / `sales.approve` / `sales.modify` | Dirty-form guard + `version` check | `Conditional` (`GAP-001`, `GAP-005`, `GAP-007`, `GAP-010`, `GAP-011`) |
| `UX-NAV-008` | `SCR-007` (Deliveries) | Sidebar `UX-IA-010`, `SCR-006` | `SCR-006`, `SCR-008` | Prompts if delivery lines dirty | `/deliveries/new?order_id=` | `sales.modify` | Dirty-form guard + irreversible warning | `Conditional` (`GAP-001`, `GAP-005`) |
| `UX-NAV-009` | `SCR-008` (Invoices & Notes) | Sidebar `UX-IA-012`, `SCR-006` | `SCR-009`, `SCR-011` | Prompts if draft dirty | `/invoices` | `sales.create` / `sales.approve` / `sales.modify` | Dirty-form guard + SoD check | `Conditional` (`GAP-001`, `GAP-005`) |
| `UX-NAV-010` | `SCR-009` (Payments & Refunds) | Sidebar `UX-IA-013`, `SCR-008` | `SCR-008` | Prompts if payment form dirty | `/payments` | `sales.modify` (`GAP-015` affects `Cashier`) | Dirty-form guard + `idempotency_key` lock | `Partially Blocked` (`GAP-001`, `GAP-009`, `GAP-015`) |
| `UX-NAV-011` | `SCR-011` (Sales Returns) | Sidebar `UX-IA-014`, `SCR-008` | `SCR-008` (Credit Note) | Prompts if return form dirty | `/returns` | `sales.create` / `sales.approve` / `sales.modify` | Dirty-form guard | `Partially Blocked` (`GAP-001`, `GAP-005`, `GAP-008`) |

## 4. Critical user journeys

### `UX-JNY-001` — Catalog Browse & Pricing Simulation (`REL-001` Ready Path)

- **User group / goal IDs:** `UX-USR-001`, `UX-USR-002`, `UX-USR-003` / `UX-GOAL-002`, `UX-GOAL-003`.
- **Related requirement IDs:** `WF-002`, `WF-003`, `UIR-006`, `UIR-008`.
- **Priority/criticality:** Must / `High`.
- **Preconditions and permissions:** Valid JWT with `sales.read` (`SCR-001`).
- **Trigger / entry point:** Sidebar `UX-IA-005` (`SCR-003`) -> `UX-IA-006` (`SCR-004`).
- **Main path:** `UX-NAV-001` -> `UX-NAV-004` (browse/filter `SellableItem[]`, inspect `SKU`/`TaxCode`) -> `UX-NAV-005` (enter lines, quantities, discounts, currency) -> Submit `POST /api/v1/pricing/quotes` -> View `PricingBreakdown` & `RequiresDiscountApproval` badge.
- **Alternate paths:** Direct entry to `UX-NAV-005` without browsing catalog first.
- **Validation and decision points:** Negative/zero quantity or invalid currency -> `422` inline field error; `RequiresDiscountApproval == true` -> amber warning badge explaining manager approval will be needed on order creation.
- **Failure and recovery paths:** `401` -> `UX-NAV-001` re-auth; `5xx` -> error banner with `correlation_id` (`NFR-002`) preserving entered pricing lines.
- **Completion signal and user feedback:** Exact `CurrencyPlaces`-formatted breakdown displayed.
- **Accessibility and locale considerations:** Arabic (`ar`, `RTL`) initial; tabular numerals; Bidi isolation for `SKU` and currency codes.
- **Validation case IDs:** `UX-VAL-001`, `UX-VAL-007`.
- **Status / evidence:** `Ready` (backend verified) / `Unvalidated` (`VAL-002`, `VAL-003`).

### `UX-JNY-002` — Operational & Aging Reports Monitoring (`REL-001` Ready Path)

- **User group / goal IDs:** `UX-USR-001`..`UX-USR-005` / `UX-GOAL-010`.
- **Related requirement IDs:** `WF-010`, `UIR-025`..`027`, `NFR-005`.
- **Priority/criticality:** Must / `High`.
- **Preconditions and permissions:** Valid JWT with `sales.read`.
- **Trigger / entry point:** Default landing `UX-NAV-002` (`SCR-010`).
- **Main path:** `UX-NAV-001` -> `UX-NAV-002` -> Select report tab (`Sales Summary` / `Fulfillment Backlog` / `Commercial Aging`) -> Apply tab-specific parameters (`Sales Summary`: `from`..`to` `YYYY-MM-DD`, Gregorian; `Fulfillment Backlog`: no query params per `routes.go:499`; `Commercial Aging`: `page`, `page_size <= 200` per `routes.go:514`) -> Review figures & async projection freshness notice -> Manual refresh button.
- **Validation and decision points:** `from > to` blocked client-side before request; `page_size > 200` capped/validated.
- **Failure and recovery paths:** Empty projection -> clear empty state; `5xx` -> retryable banner with `correlation_id`.
- **Completion signal and user feedback:** Timestamp of last manual fetch + async projection disclaimer (`NFR-005`).
- **Validation case IDs:** `UX-VAL-001`, `UX-VAL-006`.
- **Status / evidence:** `Ready` / `Unvalidated` (`VAL-010`).

### `UX-JNY-003` — Sales Order Creation, SoD Approval, Confirmation, or Cancellation (`REL-002` Conditional Path)

- **User group / goal IDs:** `UX-USR-001`, `UX-USR-002` / `UX-GOAL-005`.
- **Related requirement IDs:** `WF-005`, `UIR-011`..`015`, `NFR-004`, `STA-005`..`008`.
- **Priority/criticality:** Must / `Critical`.
- **Preconditions and permissions:** `sales.create` (`ACT-001`/`ACT-002`), `sales.approve` + SoD (`ACT-002`), `sales.modify` (`ACT-002`). **Condition:** `GAP-001` (no order list/detail `GET`), `GAP-005` (no HTTP `Idempotency-Key`), `GAP-007` (`201` vs `202`), `GAP-010` (`ApproveOrder` ignored fields).
- **Main path:** `UX-NAV-007` (`SCR-006`) -> Enter Customer UUID, `invoicing_policy` (`ORDERED`/`DELIVERED`), lines -> Submit (`CreateOrder`) -> Check `order_status` (`Draft` or `Pending` — do not rely on HTTP `202` `GAP-007`) -> If `Pending`, a *different* user (`auth.UserID != requested_by`) opens order and triggers `ApproveOrder` -> `ConfirmOrder` (locks snapshot, increments `version`).
- **Alternate paths:** `CancelOrder` before any execution (`FulfillmentStatus == Not Started`, `InvoicingStatus == Not Invoiced`, `PaymentStatus == Unpaid`) with explicit irreversible confirmation modal.
- **Failure and recovery paths:**
  - `409 credit_blocked` -> explain credit block; cannot confirm.
  - `403 segregation_of_duties` -> explain SoD rule (`requested_by == current_user`).
  - `409 conflict` (stale `version`) -> prompt user to reload order state.
  - Timeout / `503` / `504` -> **block automatic retry** (`NFR-004`) and instruct user to verify whether order was created before retrying.
- **Validation case IDs:** `UX-VAL-002`, `UX-VAL-003`, `UX-VAL-004`.
- **Status / evidence:** `Conditional` (`GAP-001`, `GAP-005`, `GAP-007`, `GAP-010`).

### `UX-JNY-004` — Delivery Recording (`REL-002` Conditional Path)

- **User group / goal IDs:** `UX-USR-002` / `UX-GOAL-006`.
- **Related requirement IDs:** `WF-006`, `UIR-016`, `STA-009`, `NFR-004`.
- **Priority/criticality:** Must / `High`.
- **Preconditions and permissions:** Valid JWT with `sales.modify` (`ACT-002`); target order must be `Confirmed` with remaining undelivered quantity.
- **Trigger / entry point:** `UX-NAV-007` (`SCR-006`) or Sidebar `UX-IA-010` -> `UX-NAV-008` (`SCR-007`).
- **Main path:** `UX-NAV-008` -> Enter/select `Confirmed` order UUID -> Enter delivered quantities `<= remaining` -> Confirm irreversibility modal (`ErrDeliveryImmutable`) -> Submit `RecordDelivery`.
- **Alternate paths:** Partial delivery (leaves `Order.FulfillmentStatus = Partial`) vs. full delivery (`Completed`).
- **Validation and decision points:** Quantity `<= 0` or `> remaining` rejected; order not `Confirmed` rejected.
- **Failure and recovery paths:** Over-delivery `422`/`409` -> highlight exceeding line preserving entered values; Timeout / `503` / `504` -> block auto-retry (`NFR-004`) and prompt verification.
- **Cancel / interruption / resume behavior:** Dirty-form leave guard warns before discarding unsaved line quantities.
- **Completion signal and user feedback:** Delivery number & `Recorded` immutable badge displayed.
- **Data or unsaved-work implications:** In-memory draft only until `DEC-002` is resolved.
- **Accessibility and locale considerations:** Arabic (`ar`, `RTL`) / English (`en`, `LTR`); `tabular-nums` for quantities; modal focus trap.
- **Usability risks:** No order list/picker (`GAP-001`) forces manual `order_id` / `order_line_id` entry; irreversible submission risk.
- **Validation case IDs:** `UX-VAL-002`, `UX-VAL-004`.
- **Status / evidence:** `Conditional` (`GAP-001`, `GAP-005`).

### `UX-JNY-005` — Invoicing, SoD Posting, & Adjustment Notes (`REL-002` Conditional Path)

- **User group / goal IDs:** `UX-USR-001`, `UX-USR-002` / `UX-GOAL-007`.
- **Related requirement IDs:** `WF-007`, `UIR-017`..`020`, `STA-010`..`012`.
- **Priority/criticality:** Must / `Critical`.
- **Preconditions and permissions:** `sales.create` (`ACT-001`/`ACT-002`) for draft; `sales.approve` + SoD (`CreatedBy != auth.UserID`) for posting; `sales.modify` for credit/debit notes.
- **Trigger / entry point:** Sidebar `UX-IA-012` (`UX-NAV-009`) or `UX-NAV-007` (`SCR-006`).
- **Main path:** `UX-NAV-009` (`SCR-008`) -> `CreateInvoice` (`DRAFT`, `AccountingStatus: PENDING`) -> Different user (`CreatedBy != auth.UserID`) triggers `ApproveAndPostInvoice` -> Confirm immutability -> Invoice transitions to `COMMERCIAL_POSTED` with async `AccountingStatus` badge (`PENDING` -> `POSTED`/`RECONCILIATION_REQUIRED`).
- **Alternate paths:** Issue `CreditNote` (capped at invoice total) or `DebitNote` on posted invoice (`OPR-020`, `OPR-021`).
- **Validation and decision points:** Invoice policy (`ORDERED` vs `DELIVERED`) enforced by backend; `CreditNote` amount `<= invoice total`.
- **Failure and recovery paths:** `403 segregation_of_duties` -> disable/explain; Timeout -> block auto-retry (`NFR-004`); `409` -> show state conflict.
- **Cancel / interruption / resume behavior:** Dirty-form guard on unsaved draft/note lines.
- **Completion signal and user feedback:** `COMMERCIAL_POSTED` badge + explicit async `AccountingStatus` indicator.
- **Data or unsaved-work implications:** In-memory only until `DEC-002` is resolved.
- **Accessibility and locale considerations:** Dual-locale (`ar`/`en`), Bidi isolation for `invoice_number` and `CurrencyPlaces` (`NFR-003`).
- **Usability risks:** Users confusing `COMMERCIAL_POSTED` with completed accounting sync (`UX-TRM-003`); `GAP-001` missing list.
- **Validation case IDs:** `UX-VAL-003`, `UX-VAL-004`, `UX-VAL-007`.
- **Status / evidence:** `Conditional` (`GAP-001`, `GAP-005`).

### `UX-JNY-006` — Payments, Allocation (Blocked), & Refunds (`REL-003` Partially Blocked Path)

- **User group / goal IDs:** `UX-USR-002`, (`UX-USR-004` blocked `GAP-015`) / `UX-GOAL-008`.
- **Related requirement IDs:** `WF-008`, `UIR-021`..`024`, `STA-013`.
- **Priority/criticality:** Must / `Critical`.
- **Preconditions and permissions:** `sales.modify` (`ACT-002`); `ACT-004` (`Cashier`) currently has `sales.read` only (`GAP-015`).
- **Trigger / entry point:** Sidebar `UX-IA-013` (`UX-NAV-010`) or `UX-NAV-009` (`SCR-008`).
- **Main path:** `UX-NAV-010` (`SCR-009`) -> Record Payment (`PAYMENT`) or Advance (`ADVANCE`) with client-generated `idempotency_key` -> (`AllocatePayment` **Blocked** by `GAP-009`).
- **Alternate paths:** Issue `Refund` within refundable balance (`OPR-025`).
- **Validation and decision points:** Amount `> 0`; `Refund <= refundable balance`; `AllocatePayment` disabled with `GAP-009` notice.
- **Failure and recovery paths:** `Cashier` (`ACT-004`) receives `403` (`GAP-015`); duplicate `idempotency_key` safely returns stored payment; Timeout on `Refund` -> block auto-retry (`NFR-004`).
- **Cancel / interruption / resume behavior:** Dirty-form guard on unsaved payment/refund entry.
- **Completion signal and user feedback:** Payment/Refund UUID and `CurrencyPlaces`-formatted amount displayed.
- **Data or unsaved-work implications:** Generate fresh `idempotency_key` per new payment attempt; preserve key only for exact retry of same payload.
- **Accessibility and locale considerations:** Monetary `dir="ltr"` isolation, `tabular-nums`, `ar`/`en` error messages.
- **Usability risks:** `AllocatePayment` blocked (`GAP-009`); `Cashier` RBAC mismatch (`GAP-015`).
- **Validation case IDs:** `UX-VAL-004`, `UX-VAL-005`, `UX-VAL-007`.
- **Status / evidence:** `Partially Blocked` (`GAP-001`, `GAP-009`, `GAP-015`).

### `UX-JNY-007` — Sales Returns Lifecycle (`REL-003` Partially Blocked Path)

- **User group / goal IDs:** `UX-USR-001`, `UX-USR-002` / `UX-GOAL-009`.
- **Related requirement IDs:** `WF-009`, `UIR-028`..`032`, `STA-014`..`018`.
- **Priority/criticality:** Should / `High`.
- **Preconditions and permissions:** `sales.create` (`ACT-001`/`ACT-002`) to request; `sales.approve` (`ACT-002`) to approve; `sales.modify` (`ACT-002`) to inspect/complete.
- **Trigger / entry point:** Sidebar `UX-IA-014` (`UX-NAV-011`) or `UX-NAV-009` (`SCR-008`).
- **Main path:** `UX-NAV-011` (`SCR-011`) -> `RequestReturn` (`Requested`) -> `ApproveReturn` (`Approved`) -> `InspectReturn` (`Inspected`) -> `CompleteReturn` (`Completed`, auto-generates `CreditNote`).
- **Alternate paths:** `RejectReturn` (`UIR-032`) is **Blocked** due to RBAC contradiction (`GAP-008`: `sales.modify` vs `sales.approve`).
- **Validation and decision points:** Return quantity `<= returnable quantity` on linked invoice/delivery; non-empty reason.
- **Failure and recovery paths:** `409` invalid state transition -> reload state; Timeout -> block auto-retry (`NFR-004`).
- **Cancel / interruption / resume behavior:** Dirty-form guard on return request form.
- **Completion signal and user feedback:** `Completed` status badge + explicit notice that `CreditNote` was auto-issued.
- **Data or unsaved-work implications:** In-memory only until `DEC-002` resolved.
- **Accessibility and locale considerations:** Stepper/status badge with text+icon (`WCAG 1.4.1`), `ar`/`en` support.
- **Usability risks:** `RejectReturn` unavailable (`GAP-008`); no return list `GET` (`GAP-001`).
- **Validation case IDs:** `UX-VAL-003`, `UX-VAL-004`.
- **Status / evidence:** `Partially Blocked` (`GAP-001`, `GAP-005`, `GAP-008`).

### `UX-JNY-008` — Customer Onboarding, UUID Lookup & Status Management (`WF-001` Conditional Path)

- **User group / goal IDs:** `UX-USR-001`, `UX-USR-002` / `UX-GOAL-001`.
- **Related requirement IDs:** `WF-001`, `NEED-001`, `UIR-003`..`005`, `STA-001`, `STA-002`.
- **Priority/criticality:** Must / `High`.
- **Preconditions and permissions:** `sales.read` (lookup), `sales.create` (create), `sales.modify` (`ACT-002` status change).
- **Trigger / entry point:** Sidebar `UX-IA-004` -> `UX-NAV-003` (`SCR-002`).
- **Main path:** `UX-NAV-003` -> Enter customer UUID (`OPR-005`) OR open Create Customer form -> Enter `CustomerCode`, `Name`, `DefaultCurrency` (3-char ISO), `PaymentTermsDays >= 0`, `Addresses[]` (mark `IsBillingDefault` for credit eligibility) -> Submit (`OPR-004`) -> View customer profile.
- **Alternate paths:** `ACT-002` changes status (`Active` -> `Suspended` / `Blocked` via `OPR-006`) after explicit confirmation modal warning that new sales will be blocked.
- **Validation and decision points:** Invalid 3-char currency or `PaymentTermsDays < 0` -> `422`; missing `IsBillingDefault` -> warning badge (not eligible for credit orders).
- **Failure and recovery paths:** `404` on unknown UUID; `422` preserves input; Timeout -> block auto-retry (`NFR-004`).
- **Cancel / interruption / resume behavior:** Dirty-form leave guard on unsaved customer form.
- **Completion signal and user feedback:** Customer profile card displayed with `Status` badge & credit-address eligibility indicator.
- **Data or unsaved-work implications:** In-memory only until `DEC-002` resolved.
- **Accessibility and locale considerations:** Bidi isolation for `CustomerCode` and UUIDs; `ar`/`en` labels.
- **Usability risks:** Missing `GET /customers` list/search (`GAP-001`), `PascalCase` JSON (`GAP-004`), no HTTP `Idempotency-Key` (`GAP-005`).
- **Validation case IDs:** `UX-VAL-002`, `UX-VAL-004`.
- **Status / evidence:** `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`).

### `UX-JNY-009` — Quotation Creation & Confirmation (`WF-004` Conditional Path)

- **User group / goal IDs:** `UX-USR-001`, `UX-USR-002` / `UX-GOAL-004`.
- **Related requirement IDs:** `WF-004`, `NEED-004`, `UIR-009`, `UIR-010`, `STA-003`, `STA-004`.
- **Priority/criticality:** Could / `Medium`.
- **Preconditions and permissions:** `sales.create` (create), `sales.modify` (`ACT-002` confirm).
- **Trigger / entry point:** Sidebar `UX-IA-008` -> `UX-NAV-006` (`SCR-005`).
- **Main path:** `UX-NAV-006` -> Select/enter Customer UUID, `IssueDate`, `ValidUntil >= IssueDate`, >= 1 line -> Submit `CreateQuotation` (`Draft`) -> `ACT-002` triggers `ConfirmQuotation` (`Confirmed`).
- **Alternate paths:** `Send`, `Cancel`, and `Convert to Order` are **unavailable** in HTTP (`GAP-014`).
- **Validation and decision points:** `ValidUntil < IssueDate` or 0 lines -> `422`; `now > ValidUntil` on confirm -> transitions to `Expired` (`409 ErrQuotationExpired`).
- **Failure and recovery paths:** `409 ErrQuotationExpired` -> show expired badge and disable confirm; Timeout -> block auto-retry (`NFR-004`).
- **Cancel / interruption / resume behavior:** Dirty-form leave guard on draft quotation.
- **Completion signal and user feedback:** `QuotationNumber` and `Confirmed` badge displayed; clear notice that conversion to order is manual until `GAP-014` is resolved.
- **Data or unsaved-work implications:** In-memory only until `DEC-002` resolved.
- **Accessibility and locale considerations:** Gregorian `YYYY-MM-DD` dates (`UX-DEC-007`), `NFR-003` decimals, `ar`/`en`.
- **Usability risks:** Truncated quotation lifecycle (`GAP-014`), missing list `GET` (`GAP-001`).
- **Validation case IDs:** `UX-VAL-002`.
- **Status / evidence:** `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`, `GAP-014`).

## 5. Navigation edge cases

- **Direct entry and deep links:** Always pass through `SCR-001` JWT & scope guard before rendering protected views.
- **Refresh/re-entry:** Preserve query parameters (e.g., report date range); warn on browser unload if a financial form has unsaved edits.
- **Browser/system back behavior:** Standard history navigation on read views; dirty-form confirmation before navigating back out of unsaved forms; block back-navigation into stale authenticated state after `401` logout.
- **Unsaved changes:** Prompt before route change on dirty forms; memory-only state preserved during `401` re-auth modal (`UX-DEC-005` Approved; no persistent browser storage).
- **Session expiry / authentication change:** On `401`, halt requests and trigger External OIDC/IdP modal re-auth or redirect (`UX-DEC-004` Approved) + silent token refresh.
- **Permission changes:** Backend `403` is authoritative (`NFR-001`); show `correlation_id` (`NFR-002`).
- **Empty/unavailable destinations:** Show explicit empty-state guidance on `SCR-003`/`SCR-010`; exclude `GAP-012`/`GAP-013` destinations from navigation and show clear blocker notices on `GAP-008`/`GAP-009` actions.
- **Search/no-results:** On `SCR-003` client-side filter or `SCR-002` UUID lookup (`404`), preserve query and offer one-click clear/reset.
- **Offline/interrupted connection:** Display offline/connection-lost banner; block automatic retries on financial mutations (`NFR-004`).

## 6. Consistency checks

- **Label consistency:** All sidebar labels match `03-information-architecture.md` in both `ar` and `en`.
- **Orphaned screens/routes:** None; `SCR-001`..`SCR-011` all map to `UX-NAV-001`..`UX-NAV-011`.
- **Permission contradictions:** `GAP-008` (`RejectReturn`) and `GAP-015` (`Cashier`) are explicitly isolated and flagged.

## 7. Open decisions

| Decision ID | Question | Options/trade-off | Recommendation | Owner/status |
| --- | --- | --- | --- | --- |
| `DEC-001` | External OIDC / IdP login & refresh flow | OIDC redirect or modal re-auth + silent token refresh | External OIDC / IdP (`UX-DEC-004`) | User / Security (`Approved`) |
| `DEC-002` | Local draft persistence on `401` | Memory-only vs local storage | Memory-only during session (`UX-DEC-005`) | User / Security / UX (`Approved`) |
