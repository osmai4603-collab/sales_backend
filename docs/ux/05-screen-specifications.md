# Screen Catalogue and Specification Index

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-SCREENS`
- Version / status: `0.2.0` / `Draft` (Phase 7 — Expanded per `templates/screen-specification.md`)
- Last reviewed: `2026-12-11`
- Detailed screen specs stored in: this file (Section 5)
- Sources and versions:
  - [`docs/ui-requirements/04-ia-and-screens.md`](../ui-requirements/04-ia-and-screens.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ui-requirements/05-contracts-and-boundaries.md`](../ui-requirements/05-contracts-and-boundaries.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ui-requirements/07-registers-and-validation.md`](../ui-requirements/07-registers-and-validation.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ux/03-information-architecture.md`](03-information-architecture.md) & [`docs/ux/04-navigation-and-flows.md`](04-navigation-and-flows.md) (`v0.2.0`)

## 1. Screen coverage summary

- **Total in-scope screens:** 11 (`UX-SCR-001`..`UX-SCR-011`, preserving upstream `SCR-001`..`SCR-011`).
- **Readiness breakdown:**
  - `Ready` (backend-verified & decisions closed): `UX-SCR-001` (Session & Scope Guard), `UX-SCR-003` (Catalog Read-only; `GAP-003` client-side mitigation), `UX-SCR-004` (Pricing Simulator, `GAP-004` PascalCase note), `UX-SCR-010` (Reports).
  - `Ready with conditions`: `UX-SCR-002`, `UX-SCR-005`..`UX-SCR-009`, `UX-SCR-011` for the P1-P3 capabilities closed by evidence. Remaining conditions are outside the P1-P3 scope (`GAP-007`, `GAP-010`, `GAP-014`) where applicable.
  - `Partially conditional`: `UX-SCR-006` and quotation/administrative surfaces retain remaining `GAP-007`, `GAP-010`, `GAP-011`..`GAP-014` risks until separately resolved.
- **Platform coverage:** Desktop-primary Responsive Web (`>= 1024px`); adaptive secondary (`< 1024px`).
- **Locale/theme coverage:** Arabic (`ar`, `RTL`, initial & fallback) and English (`en`, `LTR`); Light and Dark themes (first-class).

## 2. Screen catalogue

| Screen ID | Upstream ID | Screen name | User task/outcome | User group/permission | Platform/form factor | Entry route | Exit route(s) | Requirement IDs | Journey IDs | Specification status | Validation IDs |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-SCR-001` | `SCR-001` | Session & Scope Guard (Shell) | Verify JWT, display `TenantID`/`CompanyID`, handle `401`/`403` | `ACT-001`..`005` (`ACT-006`/`007` CLI-only `GAP-013`) | Desktop Web (Primary) + Adaptive | `UX-NAV-001` | Intended route | `UIR-001`, `UIR-002`, `NFR-001`, `NFR-002` | All | `Ready` (`DEC-001`, `DEC-002` Approved) | `UX-VAL-005`, `UX-VAL-009` |
| `UX-SCR-002` | `SCR-002` | Customer Lookup & Onboarding | Lookup by UUID, create customer, change status | `ACT-001`, `002` (`sales.read`/`create`/`modify`) | Desktop Web (Primary) | `UX-NAV-003` | `UX-NAV-006`, `UX-NAV-007` | `UIR-003`..`005` | `UX-JNY-008` | `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`) | `UX-VAL-002`, `UX-VAL-004` |
| `UX-SCR-003` | `SCR-003` | Product Catalog & Creation | Browse/inspect sellable items, create product | `ACT-001`..`005` (read), `ACT-002` (create) | Desktop Web (Primary) + Adaptive | `UX-NAV-004` | `UX-NAV-005` | `UIR-006`, `UIR-007` | `UX-JNY-001` | `Ready` (Read; `GAP-003`) / `Conditional` (Create: `GAP-002`, `GAP-004`) | `UX-VAL-001`, `UX-VAL-006` |
| `UX-SCR-004` | `SCR-004` | Pricing Simulator | Simulate line/doc pricing, discounts, taxes, approval flag | `ACT-001`..`003` (`sales.read` / `pricing.read`) | Desktop Web (Primary) | `UX-NAV-005` | `UX-NAV-006`, `UX-NAV-007` | `UIR-008`, `NFR-003` | `UX-JNY-001` | `Ready` (`GAP-004`) | `UX-VAL-001`, `UX-VAL-007` |
| `UX-SCR-005` | `SCR-005` | Quotation Workspace | Create & confirm quotation before `ValidUntil` | `ACT-001`, `002` (`sales.create`/`modify`) | Desktop Web (Primary) | `UX-NAV-006` | `UX-NAV-003` | `UIR-009`, `UIR-010` | `UX-JNY-009` | `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`, `GAP-014`) | `UX-VAL-002` |
| `UX-SCR-006` | `SCR-006` | Sales Order & Approval Workspace | Create, approve (SoD), confirm, cancel sales order | `ACT-001`, `002` (`sales.create`/`approve`/`modify`) | Desktop Web (Primary) + Adaptive (Approvals) | `UX-NAV-007` | `UX-NAV-008`, `UX-NAV-009` | `UIR-011`..`015`, `NFR-004` | `UX-JNY-003` | `Conditional` (`GAP-001`, `GAP-005`, `GAP-007`, `GAP-010`, `GAP-011`) | `UX-VAL-002`, `UX-VAL-003`, `UX-VAL-004` |
| `UX-SCR-007` | `SCR-007` | Delivery Recording | Record partial/full immutable delivery for confirmed order | `ACT-002` (`sales.modify`) | Desktop Web (Primary) | `UX-NAV-008` | `UX-NAV-007`, `UX-NAV-009` | `UIR-016`, `NFR-004` | `UX-JNY-004` | `Conditional` (`GAP-001`, `GAP-005`) | `UX-VAL-004` |
| `UX-SCR-008` | `SCR-008` | Invoicing & Adjustment Notes | Create draft invoice, approve/post (SoD), credit/debit notes | `ACT-001`, `002` (`sales.create`/`approve`/`modify`) | Desktop Web (Primary) | `UX-NAV-009` | `UX-NAV-010`, `UX-NAV-011` | `UIR-017`..`020`, `NFR-004` | `UX-JNY-005` | `Conditional` (`GAP-001`, `GAP-005`) | `UX-VAL-003`, `UX-VAL-004` |
| `UX-SCR-009` | `SCR-009` | Payments, Allocation & Refunds | Record payment/advance, refund; allocate (`Blocked`) | `ACT-002`, (`ACT-004` blocked `GAP-015`) | Desktop Web (Primary) | `UX-NAV-010` | `UX-NAV-009` | `UIR-021`..`024`, `NFR-003` | `UX-JNY-006` | `Partially Blocked` (`GAP-001`, `GAP-009`, `GAP-015`) | `UX-VAL-004`, `UX-VAL-005` |
| `UX-SCR-010` | `SCR-010` | Sales Operations & Aging Reports | View sales summary, backlog, commercial aging | `ACT-001`..`005` (`sales.read`) | Desktop Web (Primary) + Adaptive | `UX-NAV-002` | `UX-NAV-004`, `UX-NAV-007` | `UIR-025`..`027`, `NFR-005` | `UX-JNY-002` | `Ready` | `UX-VAL-001`, `UX-VAL-006`, `UX-VAL-008` |
| `UX-SCR-011` | `SCR-011` | Sales Returns Lifecycle | Request, approve, inspect, complete return; reject (`Blocked`) | `ACT-001`, `002` (`sales.create`/`approve`/`modify`) | Desktop Web (Primary) | `UX-NAV-011` | `UX-NAV-009` | `UIR-028`..`032` | `UX-JNY-007` | `Partially Blocked` (`GAP-001`, `GAP-005`, `GAP-008`) | `UX-VAL-003`, `UX-VAL-004` |

## 3. Screen relationships and state strategy

- **In-screen states:** `Loading`, `Empty`, `No Results`, `Populated`, `Validation Error` (`422`), `Conflict` (`409`), `Permission / SoD Blocked` (`403`), `Timeout / 5xx` (`NFR-002`, `NFR-004`), `Offline`.
- **Shared shell:** `UX-SCR-001` wraps `UX-SCR-002`..`011` with persistent top utility bar (`TenantID`/`CompanyID`, Locale `ar`/`en`, Theme `Light`/`Dark`, User/Session) and collapsible start-side navigation.
- **Cross-screen rules:** Monetary inputs/displays enforce `CurrencyPlaces` (`3`/`0`/`2`, `NFR-003`) with `tabular-nums` and `dir="ltr"` isolation; dates use Gregorian `YYYY-MM-DD` in `Asia/Aden` (`UX-DEC-007`).

## 4. Screen coverage review

- **Capabilities without UI screens (justified):**
  - `GAP-012` (`audit.read` for `ACT-005`): No HTTP endpoint exists.
  - `GAP-013` (`system.admin`, `integration.retry`, `integration.reconcile` for `ACT-006`/`ACT-007`): Managed via `cmd/admin` CLI; no HTTP endpoints.
  - `GAP-011` (`credit` exposure lookup): No HTTP endpoint; credit blocks surface only on `CreateOrder` (`409 credit_blocked`).

---

## 5. Detailed specifications

### `UX-SCR-001` (`SCR-001`) — Session & Scope Guard (Shell)

- **Document control:** `UX-SCR-001` | `Draft` | `ACT-001`..`005` (`ACT-006`/`007` CLI-only) | Desktop Web (Primary) + Adaptive | `UIR-001`, `UIR-002`, `NFR-001`, `NFR-002` | Route `UX-NAV-001`.

1. **Purpose & outcome:** Ensure valid JWT session, display active `TenantID` & `CompanyID`, and intercept `401`/`403`/`5xx` globally. Non-goal: user/role management (`GAP-013`).
2. **Content & hierarchy:** (1) Primary: Child route canvas; (2) Supporting: Top utility bar (`TenantID`/`CompanyID` badge, Locale switcher, Theme toggle, User menu); (3) Secondary: Collapsible sidebar (`UX-IA-001`..`014`); (4) Critical: Global `401`/`403`/`5xx` alert banner.
3. **Layout regions & density:** Fixed `56px` top bar, `250px` start-side sidebar (collapses to `64px` rail on `1024px–1279px`, drawer `< 1024px`), fluid main canvas (`max-width: 1440px`).
4. **Components & behavior:**

| Component ID | Role | Variant | Trigger | Preconditions | Result | Feedback/validation | Failure/recovery |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-CMP-001` | App Shell & Sidebar | Expanded/Rail/Drawer | Click nav item / toggle | Valid JWT | Navigates to `UX-NAV-*` | Active route highlight | Dirty-form guard blocks accidental leave |
| `UX-CMP-006` | Error & Correlation Banner | Page-level Alert | Any `403`/`5xx` response | Response includes `correlation_id` | Displays message + copy button | `Copied` toast | Non-technical text (`XCON-003`) |

1. **Actions:** Primary: Re-authenticate via External OIDC/IdP modal or redirect on `401` (`UX-DEC-004` Approved); Secondary: Switch locale (`ar`/`en`), toggle theme (`Light`/`Dark`), copy `correlation_id`; Disabled: Unsupported `GAP-012`/`013` items excluded.
2. **Screen states:**

| State | Trigger | Behavior | Available actions | Recovery | Applicable? |
| --- | --- | --- | --- | --- | --- |
| Authenticated | Valid JWT | Renders shell + child route | Nav, Locale, Theme | — | Yes |
| `401` Expired | Missing/expired JWT | Halts requests; preserves form in memory (`UX-DEC-005`) | OIDC/IdP modal re-auth (`UX-DEC-004`) | Resume in-memory state after re-auth | Yes |
| `403` / `5xx` | RBAC/SoD or server error | Shows `UX-CMP-006` with `correlation_id` | Copy ID, Dismiss, Retry (safe reads) | Contact support with ID | Yes |

1. **Navigation:** Entry: Any protected route; Exit: Intended route; Back: Block back into stale state after `401`; Unsaved work: Memory-only during session, no persistent local storage (`UX-DEC-005` Approved).
2. **Responsive & platform:** `>= 1280px` expanded sidebar; `1024–1279px` rail; `< 1024px` off-canvas drawer; `320px` reflow supported.
3. **Localization & accessibility:** `dir="rtl"` (`ar` initial/fallback) / `dir="ltr"` (`en`); skip-to-content link; `nav` landmark; `aria-live="assertive"` for `401`/`5xx`.
4. **Validation & traceability:** `AC-001`, `AC-002`; `UX-VAL-005`, `UX-VAL-009`; `DEC-001` & `DEC-002` Closed (`Approved`).

---

### `UX-SCR-002` (`SCR-002`) — Customer Lookup & Onboarding (`Conditional`: `GAP-001`, `GAP-004`, `GAP-005`)

- **Document control:** `UX-SCR-002` | `Draft` | `ACT-001` (`sales.read`/`create`), `ACT-002` (`sales.modify`) | Desktop Web | `UIR-003`..`005` | `UX-JNY-008` | `UX-NAV-003`.

1. **Purpose & outcome:** Look up customer by UUID (`Ready`), create new customer (`Conditional`), and change status (`Active`/`Suspended`/`Blocked`).
2. **Content & hierarchy:** (1) Primary: Customer profile card (`CustomerCode`, `Name`, `DefaultCurrency`, `PaymentTermsDays`, `Status`, `Addresses[]`); (2) Supporting: UUID lookup bar; (3) Secondary: Create Customer drawer; (4) Critical: `GAP-001` list-unavailable notice & missing `IsBillingDefault` credit warning.
3. **Layout regions & density:** Header with UUID search + `Create Customer` CTA; 2-column profile summary + addresses list (`Standard` density).
4. **Components & behavior:**

| Component ID | Role | Variant | Trigger | Preconditions | Result | Feedback/validation | Failure/recovery |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-CMP-008` | Blocker Notice | Warning | Page load | `GAP-001` open | Explains UUID-only lookup | Static | Disappears when `GAP-001` closes |
| `UX-CMP-002` | Create / Save CTA | Primary | Submit form | `sales.create` | Calls `POST /api/v1/customers` | Locks button (`NFR-004`); `422` inline | Timeout: block auto-retry |
| `UX-CMP-007` | Status Confirm Modal | Danger | Change to `Suspended`/`Blocked` | `sales.modify` | Calls `PATCH .../status` | Warns new sales blocked | Cancel preserves `Active` |

1. **Actions:** Primary: `Create Customer`; Secondary: `Lookup by UUID`, `Change Status`; Destructive: `Suspend`/`Block` (modal required); Disabled: `Create`/`Change Status` if lacking permission.
2. **Screen states:**

| State | Trigger | Behavior | Available actions | Recovery | Applicable? |
| --- | --- | --- | --- | --- | --- |
| Initial / Empty | No UUID entered | Shows UUID prompt + `GAP-001` notice | Lookup, Create | — | Yes |
| Loading | Lookup or submit | Skeleton / locked button (`aria-busy`) | None | — | Yes |
| Found / Populated | `200` on `GET` | Profile + `IsBillingDefault` check | Change Status, New Order | — | Yes |
| Not Found (`404`) | Unknown UUID | Inline not-found message preserving UUID | Edit UUID, Clear | Retry | Yes |
| Validation (`422`) | Bad currency/terms | Inline field errors preserving input | Fix & resubmit | — | Yes |

1. **Navigation:** Entry: `UX-IA-004`; Exit: `UX-NAV-006`, `UX-NAV-007`; Dirty-form leave guard on create drawer.
2. **Responsive & platform:** `>= 1024px` 2-col profile; `< 1024px` stacked cards.
3. **Localization & accessibility:** `dir="ltr"` `<bdi>` for UUIDs & `CustomerCode`; `ar`/`en` labels; focus trap in `UX-CMP-007`.
4. **Validation & traceability:** `AC-003`..`005`; `UX-VAL-002`, `UX-VAL-004`; Risks: `GAP-001`, `GAP-004` (`PascalCase`), `GAP-005`.

---

### `UX-SCR-003` (`SCR-003`) — Product Catalog & Creation (`Ready` Read / `Conditional` Create: `GAP-002`, `GAP-004`)

- **Document control:** `UX-SCR-003` | `Draft` | `ACT-001`..`005` (read), `ACT-002` (`sales.modify` create) | Desktop Web + Adaptive | `UIR-006`, `UIR-007` | `UX-JNY-001` | `UX-NAV-004`.

1. **Purpose & outcome:** Browse/filter sellable products (`GET /api/v1/products`), inspect detail, and create items (`Conditional`).
2. **Content & hierarchy:** (1) Primary: Catalog table (`SKU`, `Name`, `ItemType`, `TaxCode`, `IsSellable`); (2) Supporting: Client-side search & `ItemType` filter; (3) Secondary: Detail side panel (`ItemRef`, `BaseUOMID`); (4) Critical: `GAP-002` UOM notice on Create.
3. **Layout regions & density:** Filter toolbar + `Compact`/`Standard` toggleable table + slide-over detail/create drawer.
4. **Components & behavior:**

| Component ID | Role | Variant | Trigger | Preconditions | Result | Feedback/validation | Failure/recovery |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-CMP-003` | Catalog Table | Compact/Standard | Page load / filter | `sales.read` | Client-side virtualized list (`GAP-003`) | Row select opens detail | Empty/No-results state |
| `UX-CMP-002` | Create Product | Primary | Submit drawer | `sales.modify` | `POST /api/v1/products` | Requires `TaxCode` if `IsSellable` | `422` `InvalidUnitOfMeasure` |

1. **Actions:** Primary: `Create Product` (`ACT-002`); Secondary: `Filter`, `Inspect Detail`, `Open in Pricing Simulator`; Disabled: Create disabled for read-only roles.
2. **Screen states:** `Loading`, `Empty` (no sellable items), `No Results` (filter mismatch with Reset CTA), `Populated`, `Validation Error (422)` (`BaseUOMID`/`TaxCode`), `Error (5xx)`.
3. **Navigation:** Entry: `UX-IA-005`; Exit: `UX-NAV-005` (`Pricing Simulator`); Dirty-form guard on create drawer.
4. **Responsive & platform:** `>= 1024px` table + side panel; `< 1024px` horizontal table scroll + full-width drawer.
5. **Localization & accessibility:** `<th scope="col">`, `dir="ltr"` for `SKU`/`BaseUOMID`, `ar`/`en` labels.
6. **Validation & traceability:** `AC-006`, `AC-007`; `UX-VAL-001`, `UX-VAL-006`; Risks: `GAP-002`, `GAP-003` (unpaginated), `GAP-004` (`PascalCase`).

---

### `UX-SCR-004` (`SCR-004`) — Pricing Simulator (`Ready`, `GAP-004` PascalCase note)

- **Document control:** `UX-SCR-004` | `Draft` | `ACT-001`..`003` (`sales.read` / `pricing.read`) | Desktop Web | `UIR-008`, `NFR-003` | `UX-JNY-001` | `UX-NAV-005`.

1. **Purpose & outcome:** Simulate line/document pricing, discounts, taxes, and surface `RequiresDiscountApproval` before creating quotes/orders.
2. **Content & hierarchy:** (1) Primary: Sticky breakdown summary (`Subtotal`, `LineDiscountTotal`, `DocumentDiscountTotal`, `TaxTotal`, `Total`); (2) Supporting: Editable line grid; (3) Critical: Amber `RequiresDiscountApproval` warning badge.
3. **Layout regions & density:** 2-column layout (`>= 1280px`: 8-col line grid + 4-col sticky summary); `Standard` density.
4. **Components & behavior:**

| Component ID | Role | Variant | Trigger | Preconditions | Result | Feedback/validation | Failure/recovery |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-CMP-004` | Monetary Input | `CurrencyPlaces` | Edit price/discount | Valid currency | Exact decimal string | Rejects invalid precision | Inline error |
| `UX-CMP-002` | Calculate Quote | Primary | Click Calculate | `>= 1` valid line | `POST /api/v1/pricing/quotes` | Updates breakdown | `422 ErrInvalidPricingAmount` |
| `UX-CMP-005` | Approval Badge | Warning | `RequiresDiscountApproval == true` | Result received | Shows manager approval warning | Icon + text (`WCAG 1.4.1`) | — |

1. **Actions:** Primary: `Calculate Quote`; Secondary: `Add/Remove Line`, `Reset`; Reversible: Resettable anytime (no persistence).
2. **Screen states:** `Idle`, `Calculating`, `Result` (with/without approval warning), `Validation Error (422)`, `Error (5xx)`.
3. **Navigation:** Entry: `UX-IA-006`, `UX-SCR-003`; Exit: `UX-NAV-006` (`Quotations`), `UX-NAV-007` (`Orders`).
4. **Responsive & platform:** `< 1280px` summary stacks below line grid (`WCAG 2.4.11` focus not obscured).
5. **Localization & accessibility:** `tabular-nums` + `dir="ltr"` on amounts (`NFR-003`); keyboard grid navigation.
6. **Validation & traceability:** `AC-008`, `AC-009`; `UX-VAL-001`, `UX-VAL-007`; Note: `GAP-004` (`PascalCase` response fields).

---

### `UX-SCR-005` (`SCR-005`) — Quotation Workspace (`Conditional`: `GAP-001`, `GAP-004`, `GAP-005`, `GAP-014`)

- **Document control:** `UX-SCR-005` | `Draft` | `ACT-001` (`sales.create`), `ACT-002` (`sales.modify`) | Desktop Web | `UIR-009`, `UIR-010` | `UX-JNY-009` | `UX-NAV-006`.

1. **Purpose & outcome:** Create quotation (`>= 1` line, `ValidUntil >= IssueDate`) and confirm before expiry.
2. **Content & hierarchy:** (1) Primary: Quotation header (`QuotationNumber`, `Status`, `IssueDate`, `ValidUntil`, `Total`) & lines; (2) Critical: `GAP-014` notice (`Send`/`Cancel`/`Convert` unavailable).
3. **Layout regions & density:** Header bar + `UX-CMP-008` notice + 2-col form/lines + sticky total (`Standard` density).
4. **Components & behavior:** `UX-CMP-004` (monetary), `UX-CMP-005` (`Draft`/`Confirmed`/`Expired`), `UX-CMP-008` (`GAP-001`/`GAP-014` notice), `UX-CMP-002` (`Create`, `Confirm`).
5. **Actions:** Primary: `Create Quotation` (`ACT-001`/`002`), `Confirm Quotation` (`ACT-002`); Disabled/Omitted: `Send`, `Cancel`, `Convert to Order` (`GAP-014`).
6. **Screen states:** `Draft`, `Loading`, `Confirmed`, `Expired Conflict (409 ErrQuotationExpired)`, `Validation Error (422)`, `Error (5xx)`.
7. **Navigation:** Entry: `UX-IA-008`; Exit: `UX-NAV-003`; Dirty-form leave guard.
8. **Responsive & platform:** `>= 1024px` 2-col; `< 1024px` stacked.
9. **Localization & accessibility:** Gregorian `YYYY-MM-DD`, `NFR-003` decimals, `ar`/`en` labels.
10. **Validation & traceability:** `AC-010`, `AC-011`; `UX-VAL-002`; Risks: `GAP-001`, `GAP-004`, `GAP-005`, `GAP-014`.

---

### `UX-SCR-006` (`SCR-006`) — Sales Order & Approval Workspace (`Conditional`: `GAP-001`, `GAP-005`, `GAP-007`, `GAP-010`, `GAP-011`)

- **Document control:** `UX-SCR-006` | `Draft` | `ACT-001` (`sales.create`), `ACT-002` (`sales.approve`/`modify`) | Desktop Web + Adaptive (Approvals) | `UIR-011`..`015`, `NFR-004` | `UX-JNY-003` | `UX-NAV-007`.

1. **Purpose & outcome:** Create sales order, review `DISCOUNT`/`CREDIT` approvals (SoD), confirm (locks snapshot), or cancel.
2. **Content & hierarchy:** (1) Primary: 4 status dimensions (`order_status`, `fulfillment_status`, `invoicing_status`, `payment_status`), `invoicing_policy`, `version`, `total`; (2) Supporting: `lines[]`, `approvals[]`; (3) Critical: SoD block explanation, `409 credit_blocked` banner, `GAP-001` UUID notice.
3. **Layout regions & density:** Status header strip + `Compact`/`Standard` lines table + Approvals panel + Sticky action/summary bar.
4. **Components & behavior:**

| Component ID | Role | Variant | Trigger | Preconditions | Result | Feedback/validation | Failure/recovery |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-CMP-002` | Create / Confirm | Primary | Click action | `sales.create` / `sales.modify` | Calls `CreateOrder` / `ConfirmOrder` | Checks `order_status == "Pending"` (`GAP-007`) | Timeout: block auto-retry (`NFR-004`) |
| `UX-CMP-002` | Approve Order | Secondary | Click Approve | `Pending` & `UserID != requested_by` | Calls `ApproveOrder` | Disabled with SoD reason if same user | `403 segregation_of_duties` |
| `UX-CMP-007` | Cancel Confirm Modal | Danger | Click Cancel Order | `Not Started`/`Not Invoiced`/`Unpaid` | Calls `CancelOrder` | Warns cancellation is irreversible (`STA-008`) | `409` if execution started |

1. **Actions:** Primary: `Create Order` / `Confirm Order`; Secondary: `Approve Order` (`DISCOUNT`/`CREDIT`); Destructive: `Cancel Order` (modal); Disabled: `Approve` when SoD fails, `Cancel` once execution begins.
2. **Screen states:** `Draft`, `Pending` (approvals list), `Confirmed` (`SnapshotLocked`), `Cancelled` (terminal), `409 credit_blocked`, `403 SoD`, `409 version conflict` (reload prompt), `Timeout (NFR-004)`.
3. **Navigation:** Entry: `UX-IA-009`; Exit: `UX-NAV-008` (`Deliveries`), `UX-NAV-009` (`Invoices`); Dirty-form guard.
4. **Responsive & platform:** `< 1024px` stacks approvals & summary for manager mobile/tablet review.
5. **Localization & accessibility:** Text+icon badges (`WCAG 1.4.1`), `dir="ltr"` for `order_number`/amounts, `ar`/`en`.
6. **Validation & traceability:** `AC-012`..`016`; `UX-VAL-002`..`004`; Risks: `GAP-001`, `GAP-005`, `GAP-007`, `GAP-010`, `GAP-011`.

---

### `UX-SCR-007` (`SCR-007`) — Delivery Recording (`Conditional`: `GAP-001`, `GAP-005`)

- **Document control:** `UX-SCR-007` | `Draft` | `ACT-002` (`sales.modify`) | Desktop Web | `UIR-016`, `NFR-004` | `UX-JNY-004` | `UX-NAV-008`.

1. **Purpose & outcome:** Record immutable partial or full delivery for a `Confirmed` order.
2. **Content & hierarchy:** (1) Primary: Order reference (`order_id`) & line quantities (Ordered, Already Delivered, Remaining, Deliver Now); (2) Critical: Immutability warning (`STA-009`).
3. **Layout regions & density:** Order lookup/context header + `Compact` lines grid + `UX-CMP-007` submit confirmation.
4. **Components & behavior:** `UX-CMP-003` (delivery lines), `UX-CMP-007` (immutable delivery modal), `UX-CMP-008` (`GAP-001` notice).
5. **Actions:** Primary: `Record Delivery` (`sales.modify`); Disabled: If order is not `Confirmed` or `Deliver Now > Remaining`.
6. **Screen states:** `Form`, `Over-delivery Validation (422/409)`, `Recorded (Immutable)`, `Timeout (NFR-004)`.
7. **Navigation:** Entry: `UX-IA-010`, `UX-SCR-006`; Exit: `UX-NAV-007`, `UX-NAV-009`; Dirty-form guard.
8. **Responsive & platform:** `< 1024px` horizontal table scroll.
9. **Localization & accessibility:** `tabular-nums`, `ar`/`en`, modal focus trap.
10. **Validation & traceability:** `AC-017`; `UX-VAL-004`; Risks: `GAP-001`, `GAP-005`.

---

### `UX-SCR-008` (`SCR-008`) — Invoicing & Adjustment Notes (`Conditional`: `GAP-001`, `GAP-005`)

- **Document control:** `UX-SCR-008` | `Draft` | `ACT-001` (`sales.create`), `ACT-002` (`sales.approve`/`modify`) | Desktop Web | `UIR-017`..`020`, `NFR-004` | `UX-JNY-005` | `UX-NAV-009`.

1. **Purpose & outcome:** Create draft invoice (`ORDERED`/`DELIVERED`), approve/post with SoD, monitor async `AccountingStatus`, and issue `CreditNote`/`DebitNote`.
2. **Content & hierarchy:** (1) Primary: `CommercialStatus` (`DRAFT`/`COMMERCIAL_POSTED`) + `AccountingStatus` (`PENDING`/`POSTED`/`PARTIALLY_POSTED`/`RECONCILIATION_REQUIRED`) + `total`; (2) Supporting: Lines & Adjustment Notes tab; (3) Critical: SoD check (`CreatedBy != auth.UserID`).
3. **Layout regions & density:** Status header + tabs (`Invoice` / `Credit & Debit Notes`) + sticky totals.
4. **Components & behavior:** `UX-CMP-005` (dual status badges), `UX-CMP-007` (immutable post modal), `UX-CMP-004` (note amounts).
5. **Actions:** Primary: `Create Draft` (`sales.create`), `Approve & Post` (`sales.approve` + SoD); Secondary: `Issue Credit Note` (capped at invoice total), `Issue Debit Note`; Disabled: `Approve & Post` if `CreatedBy == current_user`.
6. **Screen states:** `Draft`, `Posted (Immutable)`, `Accounting Pending/Reconciliation`, `403 SoD`, `Validation (422)`, `Timeout (NFR-004)`.
7. **Navigation:** Entry: `UX-IA-012`, `UX-SCR-006`; Exit: `UX-NAV-010`, `UX-NAV-011`.
8. **Responsive & platform:** `< 1024px` stacked tabs & horizontal table scroll.
9. **Localization & accessibility:** Separate `UX-TRM-003` labels (`مُرحّل تجاريًا` vs accounting), `NFR-003` decimals.
10. **Validation & traceability:** `AC-018`..`020`; `UX-VAL-003`, `UX-VAL-004`; Risks: `GAP-001`, `GAP-005`.

---

### `UX-SCR-009` (`SCR-009`) — Payments, Allocation & Refunds (`Partially Blocked`: `GAP-001`, `GAP-009`, `GAP-015`)

- **Document control:** `UX-SCR-009` | `Draft` | `ACT-002` (`sales.modify`), (`ACT-004` blocked `GAP-015`) | Desktop Web | `UIR-021`..`024`, `NFR-003` | `UX-JNY-006` | `UX-NAV-010`.

1. **Purpose & outcome:** Record positive `PAYMENT` or `ADVANCE` (client `idempotency_key`), issue `Refund` within refundable balance; `AllocatePayment` is **Blocked**.
2. **Content & hierarchy:** (1) Primary: Payment/Refund form (`amount`, `currency`, `payment_type`); (2) Critical: `GAP-009` `AllocatePayment` blocker banner & `GAP-015` `Cashier` RBAC notice.
3. **Layout regions & density:** Tabs (`Record Payment/Advance` | `Allocate [Blocked]` | `Refund`) + `UX-CMP-008` blocker banners (`Standard` density).
4. **Components & behavior:** `UX-CMP-004` (`amount > 0`), `UX-CMP-008` (`GAP-009`/`GAP-015` blockers), `UX-CMP-002` (auto-generates `idempotency_key`).
5. **Actions:** Primary: `Record Payment` / `Record Advance`; Secondary: `Issue Refund`; **Blocked:** `Allocate Payment` (`GAP-009`); Disabled: All mutations if `Cashier` lacks `sales.modify` (`GAP-015`).
6. **Screen states:** `Ready (Record/Refund)`, `Allocation Blocked (GAP-009)`, `403 Cashier Blocked (GAP-015)`, `Exceeds Refundable Balance (422/409)`, `Recorded`, `Timeout (NFR-004)`.
7. **Navigation:** Entry: `UX-IA-013`, `UX-SCR-008`; Exit: `UX-NAV-009`.
8. **Responsive & platform:** `< 1024px` stacked form.
9. **Localization & accessibility:** `NFR-003` decimal strings, `dir="ltr"` amounts, `ar`/`en`.
10. **Validation & traceability:** `AC-021`, `AC-022`; `UX-VAL-004`, `UX-VAL-005`; Risks: `GAP-001`, `GAP-009`, `GAP-015`.

---

### `UX-SCR-010` (`SCR-010`) — Sales Operations & Aging Reports (`Ready`)

- **Document control:** `UX-SCR-010` | `Draft` | `ACT-001`..`005` (`sales.read`) | Desktop Web + Adaptive | `UIR-025`..`027`, `NFR-005` | `UX-JNY-002` | `UX-NAV-002`.

1. **Purpose & outcome:** Monitor `Sales Summary`, `Fulfillment Backlog`, and `Commercial Aging` from async projections.
2. **Content & hierarchy:** (1) Primary: KPI strip + report table; (2) Supporting: Tab bar & tab-specific filters (`Sales Summary`: `from`..`to` `YYYY-MM-DD`; `Fulfillment Backlog`: no query params `routes.go:499`; `Commercial Aging`: `page`, `page_size <= 200` `routes.go:514`); (3) Critical: Persistent `NFR-005` async projection freshness banner.
3. **Layout regions & density:** 3-tab bar + filter/refresh bar + `NFR-005` info banner + `Compact` data table.
4. **Components & behavior:** `UX-CMP-003` (sortable/paginated aging table), `UX-CMP-008` (`NFR-005` freshness notice), `UX-CMP-002` (`Manual Refresh`).
5. **Actions:** Primary: `Apply Filters` / `Manual Refresh`; Secondary: Switch report tabs, paginate `Commercial Aging` (`<= 200`).
6. **Screen states:** `Loading`, `Empty` (no records in range), `Populated`, `Date Validation Error (from > to)`, `Error (5xx with correlation_id)`.
7. **Navigation:** Entry: `UX-IA-002` (default landing); Exit: `UX-NAV-004`, `UX-NAV-007`; Deep-linkable query params.
8. **Responsive & platform:** `>= 1024px` full KPIs + table; `< 1024px` stacked KPIs + horizontal table scroll.
9. **Localization & accessibility:** Gregorian `YYYY-MM-DD` (`Asia/Aden`), `NFR-003` `tabular-nums`, accessible HTML table alternative for any chart (`design.md` §7).
10. **Validation & traceability:** `AC-023`..`025`; `UX-VAL-001`, `UX-VAL-006`, `UX-VAL-008`.

---

### `UX-SCR-011` (`SCR-011`) — Sales Returns Lifecycle (`Partially Blocked`: `GAP-001`, `GAP-005`, `GAP-008`)

- **Document control:** `UX-SCR-011` | `Draft` | `ACT-001` (`sales.create`), `ACT-002` (`sales.approve`/`modify`) | Desktop Web | `UIR-028`..`032` | `UX-JNY-007` | `UX-NAV-011`.

1. **Purpose & outcome:** Request return (linked to invoice/delivery), approve, inspect, and complete (`Completed` auto-issues `CreditNote`); `RejectReturn` is **Blocked**.
2. **Content & hierarchy:** (1) Primary: Return lifecycle stepper (`Requested` -> `Approved` -> `Inspected` -> `Completed`) & lines; (2) Critical: `GAP-008` `RejectReturn` blocker notice & auto-`CreditNote` confirmation on `Complete`.
3. **Layout regions & density:** Lifecycle stepper header + `UX-CMP-008` blocker notice + return form/lines (`Standard` density).
4. **Components & behavior:** `UX-CMP-005` (lifecycle badges), `UX-CMP-007` (complete return modal noting auto `CreditNote`), `UX-CMP-008` (`GAP-008` blocker).
5. **Actions:** Primary: `Request`, `Approve`, `Inspect`, `Complete`; **Blocked:** `Reject Return` (`GAP-008` `sales.modify` vs `sales.approve`).
6. **Screen states:** `Requested`, `Approved`, `Inspected`, `Completed` (auto `CreditNote`), `Reject Blocked (GAP-008)`, `Conflict (409)`, `Timeout (NFR-004)`.
7. **Navigation:** Entry: `UX-IA-014`, `UX-SCR-008`; Exit: `UX-NAV-009` (`CreditNote`); Dirty-form guard.
8. **Responsive & platform:** `< 1024px` vertical stepper.
9. **Localization & accessibility:** Icon+text stepper (`WCAG 1.4.1`), `ar`/`en`.
10. **Validation & traceability:** `AC-026`, `AC-027`; `UX-VAL-003`, `UX-VAL-004`; Risks: `GAP-001`, `GAP-005`, `GAP-008`.

---

## 6. Post-`GAP-001` List, Filter, & Unblocked Dialog Specifications (`Ready` — Verified `P1`/`P3`)

> [!NOTE]
> Backend remediation (`P1`, `P3-01`..`P3-04`, and `P4-01`) is **verified complete** via [`docs/ard/ARD-P4-01.md`](../ard/ARD-P4-01.md) and [`docs/ard/ARD-P4-02.md`](../ard/ARD-P4-02.md). `GAP-001`, `GAP-002`, `GAP-005`, `GAP-008`, `GAP-009`, and `GAP-015` are **Closed**. Remaining unrelated gaps (`GAP-007`, `GAP-010`, `GAP-011`..`GAP-014`) remain tracked as conditions.

### 6.1 Standard Pagination & Search Contract (`UX-CMP-003` — `P3-01`)

Applies uniformly to all post-`GAP-001` list views (`UX-SCR-002`, `005`..`009`, `011`):

- **Query parameters:** `page` (integer `>= 1`, default `1`), `page_size` (integer `1..200`, default `20` per `UX-DEC-008`), `q` (optional search string, debounced `300ms`), `status` (optional enum filter), plus screen-specific foreign-key filters below.
- **Response envelope:** `{ items: [...], page, page_size, total }`.
- **Empty vs. No-Results states:**
  - `Empty` (`total == 0` with no active filters/search): show domain empty state + primary Create CTA (if user has `sales.create`/`sales.modify`).
  - `No Results` (`total == 0` with active `q` or filter): show "No matching records" + one-click **Reset Filters** CTA.
- **Validation guard:** Client prevents `page < 1` or `page_size > 200`; if server returns `400 bad_request`, reset to `page=1, page_size=20` and surface inline warning.

### 6.2 Post-`GAP-001` List, Column, & Filter Matrix

| Screen ID | Target Endpoint (`P3`) | Table Columns (`UX-CMP-003`, RTL/LTR ordered) | Filters & Search (`q` / params) | Default Sort | Primary Row Action | Current Status |
| --- | --- | --- | --- | --- | --- | --- |
| `UX-SCR-002` | `GET /api/v1/customers` | `CustomerCode` (`ltr`), `Name`, `DefaultCurrency`, `PaymentTermsDays`, `Status` (badge), `CreatedAt` (`YYYY-MM-DD`) | `q` (Name / `CustomerCode`), `status` (`Active`/`Suspended`/`Blocked`) | `Name` asc / `CreatedAt` desc | Open profile / Start Order | `Ready` (`GAP-001` Closed) |
| `UX-SCR-005` | `GET /api/v1/quotations` | `QuotationNumber` (`ltr`), `Customer` (`customer_id`), `IssueDate`, `ValidUntil`, `Total` (`tabular-nums`), `Status` (badge) | `q` (`QuotationNumber`), `customer_id`, `status` (`Draft`/`Confirmed`/`Expired`) | `IssueDate` desc | Open detail / Confirm | `Ready with conditions` (`GAP-014`) |
| `UX-SCR-006` | `GET /api/v1/orders` | `OrderNumber` (`ltr`), `Customer`, `OrderStatus`, `FulfillmentStatus`, `InvoicingStatus`, `PaymentStatus`, `Total` (`tabular-nums`), `CreatedAt` | `q` (`OrderNumber`), `customer_id`, `status` (`order_status` / approval pending) | `CreatedAt` desc | Open workspace / Approve | `Ready with conditions` (`GAP-007`, `010`, `011`) |
| `UX-SCR-007` | `GET /api/v1/deliveries` | `DeliveryNumber` (`ltr`), `OrderID` (`ltr`), `DeliveredAt` (`YYYY-MM-DD`), `LineCount`, `Status` | `q` (`DeliveryNumber`), `order_id` | `DeliveredAt` desc | Inspect immutable delivery | `Ready` (`GAP-001` Closed) |
| `UX-SCR-008` | `GET /api/v1/invoices` | `InvoiceNumber` (`ltr`), `OrderID` (`ltr`), `CommercialStatus` (badge), `AccountingStatus` (badge), `Total` (`tabular-nums`), `IssuedAt` | `q` (`InvoiceNumber`), `order_id`, `status` (`DRAFT`/`COMMERCIAL_POSTED`) | `IssuedAt` desc | Open invoice / Post / Issue Note | `Ready` (`GAP-001` Closed) |
| `UX-SCR-009` | `GET /api/v1/payments` | `PaymentRef` (`ltr`), `Customer`, `PaymentType` (`PAYMENT`/`ADVANCE`), `Amount` (`tabular-nums`), `UnallocatedBalance` (`tabular-nums`), `ReceivedAt` | `q` (`PaymentRef`), `customer_id`, `status` / type | `ReceivedAt` desc | Allocate / Refund | `Ready` (`GAP-001`/`009`/`015` Closed) |
| `UX-SCR-011` | `GET /api/v1/returns` | `ReturnNumber` (`ltr`), `InvoiceID` (`ltr`), `Status` (`Requested`/`Approved`/`Inspected`/`Completed`/`Rejected`), `CreditNoteID` (`ltr`), `CreatedAt` | `q` (`ReturnNumber`), `invoice_id`, `status` | `CreatedAt` desc | Open lifecycle stepper | `Ready` (`GAP-001`/`008` Closed) |

### 6.3 Unblocked Dialog Specifications (`GAP-009` & `GAP-008` Closed)

1. **`UX-SCR-009` — `AllocatePayment` Dialog / Tab (`Ready` — `GAP-009` Closed):**
   - **Preconditions:** Payment selected with `UnallocatedBalance > 0`; user holds `sales.modify` (`ACT-002` / `ACT-004` after `GAP-015`); clean `AllocatePayment` contract verified in `openapi.yaml`.
   - **Content:** Payment header (`Amount`, `Currency`, `UnallocatedBalance` in `UX-CMP-004` `tabular-nums`) + selectable customer open invoices table (`InvoiceNumber`, `CommercialStatus == COMMERCIAL_POSTED`, `OpenBalance`, `AllocateAmount` input).
   - **Validation & Safety:** Enforce `sum(AllocateAmount) <= UnallocatedBalance`, each `AllocateAmount > 0` and `<= invoice.OpenBalance`, currency match, and `CurrencyPlaces` precision (`NFR-003`). Generate client `idempotency_key` (`NFR-004`, no auto-retry on timeout).
   - **States:** `Idle`, `Validating` (client sum check), `Submitting` (`aria-busy`), `Allocated` (refreshes balances), `409 Conflict` (stale balance reload), `422 Validation Error`.

2. **`UX-SCR-011` — `RejectReturn` Confirmation Modal (`UX-CMP-007` — `Ready` — `GAP-008` Closed):**
   - **Preconditions:** Return status is `Requested` or `Approved` (not `Completed`/`Rejected`); user holds unified permission (`sales.approve` per `P1-02` alignment); `GAP-008` closed.
   - **Content:** Irreversible action warning (`Danger` variant), `ReturnNumber` (`dir="ltr"`), optional/required rejection reason textarea (`max 500 chars` with live character counter).
   - **Actions:** `Confirm Reject` (`Danger`, triggers `POST /api/v1/returns/{id}/reject` with `idempotency_key`) and `Cancel` (restores focus to trigger button).
   - **States:** `Confirming`, `Submitting` (locks button), `Rejected` (terminal badge; disables `Approve`/`Inspect`/`Complete`), `403 Forbidden`, `409 Conflict` (status already transitioned).
