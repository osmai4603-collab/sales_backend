# User Experience and Task Model

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-USER-EXPERIENCE`
- Version / status: `0.1.0` / `Draft` (Phases 1–2)
- Last reviewed: `2026-12-11`
- Sources and versions:
  - [`docs/ui-requirements/02-domain-and-actors.md`](../ui-requirements/02-domain-and-actors.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ui-requirements/03-needs-and-workflows.md`](../ui-requirements/03-needs-and-workflows.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ui-requirements/06-nfr-priorities-and-gaps.md`](../ui-requirements/06-nfr-priorities-and-gaps.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ux/evidence-register.md`](evidence-register.md) (`v0.1.0`) & [`docs/ux/decision-log.md`](decision-log.md) (`v0.1.0`)

> **Evidence limitation:** No direct user research, interviews, analytics, or personas exist in the repository (`UX-DEC-003`). All user groups below are evidence-based RBAC/domain profiles derived from `ACT-001..007`, and all needs/workflows (`VAL-001..010`, `WF-001..010`) remain **Unvalidated** by stakeholders (`DEC-007`).

## 1. User groups

| User group ID | Group / role | Evidence/status | Main goals | Permissions/access context | Expertise | Usage frequency | Environment/device | Constraints/access needs |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-USR-001` | Sales Representative (`ACT-001`) | `Verified` (RBAC) / `Unvalidated` (UX profile) | Onboard customers, check catalog & pricing, create quotations, sales orders, draft invoices, and return requests; monitor sales reports. | `sales.read`, `sales.create`; scoped to `tenant_id` + `company_id` via JWT (`EVD-003`, `EVD-004`, `0001_security_and_audit.sql:81`). | `Assumption`: Moderate domain familiarity; high daily operational repetition. | `Assumption`: Daily, multi-hour sessions. | Desktop web (`UX-DEC-011`). | Needs fast keyboard-friendly entry, clear pricing/discount warnings, and `ar` (initial) / `en` support. |
| `UX-USR-002` | Sales Manager (`ACT-002`) | `Verified` (RBAC) / `Unvalidated` (UX profile) | All `ACT-001` tasks plus customer status changes, product creation, quotation confirmation, order/invoice/return approvals (with SoD), deliveries, payments, refunds, and credit/debit notes. | `sales.read`, `sales.create`, `sales.modify`, `sales.approve`, `pricing.read`, `discount.approve` (`0001_security_and_audit.sql:82`; subject to SoD: `auth.UserID != created_by/requested_by`). | `Assumption`: High domain & policy expertise. | `Assumption`: Daily (approvals, exception handling, oversight). | Desktop web (`UX-DEC-011`); occasional tablet/small viewport review (`Secondary`). | Must clearly see SoD blocks, approval reasons (`DISCOUNT`/`CREDIT`), and irreversible action warnings. |
| `UX-USR-003` | Sales Accountant (`ACT-003`) | `Verified` (RBAC) / `Unvalidated` (UX profile) | Review pricing breakdowns, sales summaries, fulfillment/invoicing backlogs, and commercial aging reports. | `sales.read`, `pricing.read` only (`EVD-004`, `0001_security_and_audit.sql:83`). | `Assumption`: High financial precision sensitivity. | `Assumption`: Daily/periodic reconciliation & reporting. | Desktop web (`UX-DEC-011`). | Requires exact decimal precision (`CurrencyPlaces`: 3/0/2 per `NFR-003`), tabular alignment, and async projection freshness clarity (`NFR-005`). |
| `UX-USR-004` | Cashier (`ACT-004`) | `Verified` (RBAC) / `Conditional` (`GAP-015`) | Intended to record customer payments/advances; currently restricted in RBAC (`0001_security_and_audit.sql:84`) to `sales.read` only (`GAP-015`). | `sales.read` only (`GAP-015`: lacks `sales.modify` required by `POST /api/v1/payments`). | `Assumption`: Transactional, speed- and accuracy-oriented. | `Assumption`: High frequency if RBAC is fixed. | Desktop web (`UX-DEC-011`). | Blocked from payment mutations until `GAP-015` is resolved; needs clear permission-restriction messaging. |
| `UX-USR-005` | Sales Auditor (`ACT-005`) | `Verified` (RBAC) / `Blocked` (`GAP-012`) | Read sales, customer, pricing, and audit logs (`audit.read`). | `sales.read`, `pricing.read`, `customer.read`, `audit.read` (`EVD-004`). | `Assumption`: High compliance/audit expertise. | `Assumption`: Periodic audit reviews. | Desktop web (`UX-DEC-011`). | Can view catalog/reports today; dedicated audit log UI is `Blocked` because no HTTP endpoint exists for `audit.read` (`GAP-012`). |
| `UX-USR-006` | Integration Operator (`ACT-006`) | `Verified` (RBAC) / `Out of scope` for MVP UI (`GAP-013`) | Retry DLQ events and trigger accounting reconciliation (`integration.retry`, `integration.reconcile`). | `integration.retry`, `integration.reconcile` (CLI/DB only; lacks `sales.read`). | High technical/operational expertise. | Periodic / incident-driven. | CLI (`cmd/admin`) — no HTTP endpoints (`GAP-013`). | No UI surface in MVP; managed via `cmd/admin` CLI runbooks. |
| `UX-USR-007` | System Administrator (`ACT-007`) | `Verified` (RBAC) / `Out of scope` for MVP UI (`GAP-013`) | Manage users/roles (`system.admin`) and override RBAC checks (except SoD). | `system.admin` (bypasses RBAC, but SoD still enforced on `UserID`). | High technical/admin expertise. | Periodic / setup & incident-driven. | CLI/DB — no user/role HTTP endpoints (`GAP-013`). | No admin UI surface in MVP; if using sales UI, SoD rules still apply. |

## 2. Goals and jobs-to-be-done

| Goal ID | User group ID | Goal/task | Trigger/context | Desired outcome | Frequency/importance | Evidence/source | Confidence |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-GOAL-001` | `UX-USR-001`, `UX-USR-002` | Onboard & verify customer eligibility (`NEED-001` / `WF-001`) | New customer or credit-sale check | Customer created/found with valid currency, payment terms, and default billing address. | High / Must (`VAL-001` Unvalidated) | `EVD-005`, `UX-EVD-005` | `Medium` (backend-inferred) |
| `UX-GOAL-002` | `UX-USR-001`..`UX-USR-005` | Browse sellable catalog & add items (`NEED-002` / `WF-002`) | Preparing quote/order or maintaining catalog | Accurate item selection and valid item creation (`GOODS`/`SERVICE` + `TaxCode`). | High / Must (`VAL-002` Unvalidated) | `EVD-006`, `UX-EVD-005` | `Medium` |
| `UX-GOAL-003` | `UX-USR-001`..`UX-USR-003` | Simulate line/document pricing & discount rules (`NEED-003` / `WF-003`) | Pre-quote or customer negotiation | Exact breakdown (`Subtotal`, discounts, tax, `Total`) and early warning if `RequiresDiscountApproval`. | Medium / Should (`VAL-003` Unvalidated) | `EVD-007`, `UX-EVD-005` | `Medium` |
| `UX-GOAL-004` | `UX-USR-001`, `UX-USR-002` | Create & confirm quotation before expiry (`NEED-004` / `WF-004`) | Formal customer price offer | Valid quotation created and confirmed before `ValidUntil`. | Low-Medium / Could (`VAL-004` Unvalidated) | `EVD-008`, `UX-EVD-005` | `Medium` |
| `UX-GOAL-005` | `UX-USR-001`, `UX-USR-002` | Create, approve (SoD), confirm, or cancel sales order (`NEED-005` / `WF-005`) | Customer places order | Order confirmed with locked snapshot or safely cancelled before execution. | High / Must (`VAL-005` Unvalidated) | `EVD-009`, `EVD-010`, `UX-EVD-005` | `Medium` |
| `UX-GOAL-006` | `UX-USR-002` | Record partial or full delivery (`NEED-006` / `WF-006`) | Goods dispatched for a `Confirmed` order | Immutable delivery recorded without exceeding remaining order quantities. | High / Must (`VAL-006` Unvalidated) | `EVD-011`, `UX-EVD-005` | `Medium` |
| `UX-GOAL-007` | `UX-USR-001`, `UX-USR-002` | Create, approve/post (SoD), & adjust invoices (`NEED-007` / `WF-007`) | Order/delivery ready for billing | Draft invoice posted (`COMMERCIAL_POSTED`), accounting sync status visible, or credit/debit note issued. | High / Must (`VAL-007` Unvalidated) | `EVD-012`, `UX-EVD-005` | `Medium` |
| `UX-GOAL-008` | `UX-USR-002`, (`UX-USR-004` pending `GAP-015`) | Record payments/advances, allocate, & refund (`NEED-008` / `WF-008`) | Customer pays or requests refund | Idempotent payment/advance/refund recorded; allocation blocked until `GAP-009` fixed. | High / Must (`VAL-008` Unvalidated) | `EVD-013`, `UX-EVD-005` | `Medium` |
| `UX-GOAL-009` | `UX-USR-001`, `UX-USR-002` | Manage sales returns lifecycle (`NEED-009` / `WF-009`) | Customer returns goods | Return requested, approved, inspected, and completed (auto-generating `CreditNote`); reject blocked (`GAP-008`). | Medium / Should (`VAL-009` Unvalidated) | `EVD-014`, `UX-EVD-005` | `Medium` |
| `UX-GOAL-010` | `UX-USR-001`..`UX-USR-005` | Monitor sales, backlog, & commercial aging (`NEED-010` / `WF-010`) | Daily/periodic operational review | Accurate operational visibility with explicit async projection freshness indicator. | High / Must (`VAL-010` Unvalidated) | `EVD-015`, `UX-EVD-005` | `Medium` |

## 3. Critical task characteristics

| Task ID | Task | Criticality | Frequency | Data sensitivity | Error cost | Time pressure | Collaboration/dependency |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-TSK-001` | Create/Confirm/Cancel Sales Order (`UX-GOAL-005`) | `Critical` | High (`Assumption`) | High (customer, pricing, credit) | **Very High** (no HTTP `Idempotency-Key` `GAP-005`; `Cancel` irreversible `STA-008`) | Moderate | Requires `ACT-002` SoD approval (`UX-USR-001` != `UX-USR-002`). |
| `UX-TSK-002` | Approve & Post Invoice (`UX-GOAL-007`) | `Critical` | High (`Assumption`) | High (financial/tax/accounting) | **Very High** (`ErrInvoiceImmutable` `STA-011`; triggers async accounting Outbox) | Moderate | Strict SoD (`CreatedBy != auth.UserID`). |
| `UX-TSK-003` | Record Payment / Refund (`UX-GOAL-008`) | `Critical` | High (`Assumption`) | High (cashflow/AR) | **Very High** (duplicate payment/refund risk; `NFR-003` decimal precision) | Moderate-High | Blocked for `Cashier` (`GAP-015`); `Allocate` blocked (`GAP-009`). |
| `UX-TSK-004` | Record Delivery (`UX-GOAL-006`) | `High` | High (`Assumption`) | Medium-High | **High** (`ErrDeliveryImmutable` `STA-009`; blocks over-delivery) | Moderate | Depends on `Confirmed` order. |
| `UX-TSK-005` | Complete Return (`UX-GOAL-009`) | `High` | Medium (`Assumption`) | High (auto-issues `CreditNote`) | **High** (financial credit impact; `Reject` blocked `GAP-008`) | Low-Moderate | Multi-step (`ACT-001` request -> `ACT-002` approve/inspect/complete). |
| `UX-TSK-006` | Operational & Aging Reports (`UX-GOAL-010`) | `Medium-High` | Daily (`Assumption`) | High (financial reporting) | Medium (misreading stale async projections if not labeled `NFR-005`) | Low | Depends on `sales_reporting` outbox projections. |

## 4. User needs and experience implications

| Need ID | Need / friction | Evidence | Affected group/task | UX implication | Priority | Validation method |
| --- | --- | --- | --- | --- | --- | --- |
| `NEED-001` | Customer registration & credit eligibility check (`IsBillingDefault`), blocked by missing `GET /customers` (`GAP-001`) | `EVD-005`, `GAP-001` (`VAL-001` Unvalidated) | `UX-USR-001`, `UX-USR-002` / `UX-GOAL-001` | Provide UUID lookup + explicit `GAP-001` list-unavailable notice; warn if no default billing address. | `Must` | `UX-VAL-002` |
| `NEED-002` | Browse sellable products & add items, blocked on `BaseUOMID` lookup (`GAP-002`) & unpaginated list (`GAP-003`) | `EVD-006`, `GAP-002`, `GAP-003` (`VAL-002` Unvalidated) | `UX-USR-001`..`005` / `UX-GOAL-002` | Client-side search/virtualization on `GET /products`; mark product creation conditional on `GAP-002`. | `Must` | `UX-VAL-001`, `UX-VAL-006` |
| `NEED-003` | Simulate line/document pricing & discount approval threshold (`RequiresDiscountApproval`) | `EVD-007`, `NFR-003` (`VAL-003` Unvalidated) | `UX-USR-001`..`003` / `UX-GOAL-003` | Show currency-accurate decimal breakdown (`3`/`0`/`2` places) and amber badge when manager approval is triggered. | `Should` | `UX-VAL-001`, `UX-VAL-007` |
| `NEED-004` | Create & confirm quotation before `ValidUntil`; `Send`/`Cancel`/`Convert` unavailable (`GAP-014`) | `EVD-008`, `GAP-014` (`VAL-004` Unvalidated) | `UX-USR-001`, `UX-USR-002` / `UX-GOAL-004` | Show `Draft`/`Confirmed`/`Expired` clearly; omit/mark `Send`/`Cancel`/`Convert` unavailable (`GAP-014`). | `Could` | `UX-VAL-002` |
| `NEED-005` | Create, approve (SoD), confirm, or cancel sales order without list `GET` (`GAP-001`) or HTTP idempotency (`GAP-005`) | `EVD-009`, `EVD-010`, `GAP-001`, `GAP-005`, `NFR-004` (`VAL-005` Unvalidated) | `UX-USR-001`, `UX-USR-002` / `UX-TSK-001` | Lock submit in-flight (`NFR-004`), explain SoD blocks (`UX-PRIN-003`), rely on `order_status == "Pending"` (`GAP-007`). | `Must` | `UX-VAL-002`, `UX-VAL-003`, `UX-VAL-004` |
| `NEED-006` | Record immutable partial/full delivery for confirmed order | `EVD-011`, `STA-009`, `GAP-001`, `GAP-005` (`VAL-006` Unvalidated) | `UX-USR-002` / `UX-TSK-004` | Show remaining vs. ordered qty; require confirmation modal noting immutability. | `Must` | `UX-VAL-004` |
| `NEED-007` | Create draft invoice, approve/post (SoD), issue credit/debit notes; async accounting status (`STA-012`) | `EVD-012`, `STA-011`, `STA-012` (`VAL-007` Unvalidated) | `UX-USR-001`, `UX-USR-002` / `UX-TSK-002` | Separate `CommercialStatus` from `AccountingStatus`; explain SoD (`CreatedBy != auth.UserID`). | `Must` | `UX-VAL-003`, `UX-VAL-004` |
| `NEED-008` | Record payments/advances & refunds; `Allocate` blocked (`GAP-009`); `Cashier` blocked (`GAP-015`) | `EVD-013`, `GAP-009`, `GAP-015` (`VAL-008` Unvalidated) | `UX-USR-002`, `UX-USR-004` / `UX-TSK-003` | Disable `Allocate` (`GAP-009`) and warn on `Cashier` RBAC (`GAP-015`); use client `idempotency_key`. | `Must` | `UX-VAL-004`, `UX-VAL-005` |
| `NEED-009` | Request, approve, inspect, complete returns (auto `CreditNote`); `Reject` blocked (`GAP-008`) | `EVD-014`, `GAP-008` (`VAL-009` Unvalidated) | `UX-USR-001`, `UX-USR-002` / `UX-TSK-005` | Disable `RejectReturn` (`GAP-008`); inform user that `Complete` auto-issues `CreditNote`. | `Should` | `UX-VAL-003`, `UX-VAL-004` |
| `NEED-010` | Monitor sales summary, fulfillment backlog, & commercial aging from async projections (`NFR-005`) | `EVD-015`, `NFR-005` (`VAL-010` Unvalidated) | `UX-USR-001`..`005` / `UX-TSK-006` | Display persistent async freshness notice + manual refresh; display `correlation_id` on `403`/`5xx` (`NFR-002`). | `Must` | `UX-VAL-001`, `UX-VAL-005` |

## 5. Experience principles

| Principle ID | Principle | Observable design implication | Trade-off / anti-pattern |
| --- | --- | --- | --- |
| `UX-PRIN-001` | **Financial Safety Over Raw Speed** | Require explicit confirmation dialogs for irreversible/high-risk actions (`CancelOrder`, `RecordDelivery`, `ApproveAndPostInvoice`, `CompleteReturn`, `Suspend/Block Customer`) and block auto-retry on network uncertainty (`NFR-004`). | Trade-off: Adds one confirmation step to high-risk mutations; Anti-pattern: Single-click destructive/immutable submission. |
| `UX-PRIN-002` | **Honest Capability & State Transparency** | Clearly distinguish `Ready`, `Conditional`, and `Blocked` actions (`GAP-001..015`), show async accounting/projection status (`NFR-005`, `STA-012`), and display `order_status` + `fulfillment`/`invoicing`/`payment` dimensions separately. | Trade-off: Exposes system boundaries to users; Anti-pattern: Faking unsupported flows or hiding async lag. |
| `UX-PRIN-003` | **Explainable Access & SoD Boundaries** | When an action is blocked by RBAC or SoD (`CreatedBy == UserID`), show the disabled state with an explicit reason instead of silent omission. | Trade-off: Slightly more visual metadata on action bars; Anti-pattern: Silent button disappearance causing user confusion. |
| `UX-PRIN-004` | **Precision-First Data Density** | Use structured tables, tabular monospace/numeral alignment, currency-aware decimals (`NFR-003`), and progressive disclosure for line items and approval histories. | Trade-off: Desktop-primary density over airy consumer cards; Anti-pattern: Truncated financial figures or floating-point rounding. |
| `UX-PRIN-005` | **Arabic-First, Dual-Locale Equality** | Design natively for Arabic (`RTL`, initial & fallback) and English (`LTR`) with proper bidirectional (`Bidi`) isolation for UUIDs, SKUs, numbers, and error codes. | Trade-off: Requires strict logical CSS/layout discipline; Anti-pattern: Translating English layouts without RTL/Bidi verification. |
| `UX-PRIN-006` | **Traceable Error Recovery** | Preserve form input on validation (`422`) or conflict (`409`) errors, highlight exact fields, and surface `correlation_id` on `403`/`5xx` (`NFR-002`). | Trade-off: Requires client state preservation; Anti-pattern: Clearing forms on error or showing generic "Something went wrong". |

## 6. Success indicators

| Metric ID | Desired outcome | Metric / qualitative signal | Measurement method | Baseline | Target | Source/owner | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-MET-001` | Task completion on ready workflows (`REL-001`) | Completion rate for catalog lookup, pricing simulation, and report filtering | Moderated usability test (`UX-VAL-001`) + production analytics | `Pending` | `Pending` | Product / UX (`DEC-005`, `DEC-007`) | `Pending` |
| `UX-MET-002` | Prevention of duplicate financial submissions | Zero duplicate orders/invoices/payments caused by UI retry on timeout | Automated/manual error-recovery test (`UX-VAL-004`) + support logs | `Pending` | `Pending` | Engineering / QA | `Pending` |
| `UX-MET-003` | Clarity of SoD & permission blocks | Users correctly identify why approval is blocked without support escalation | Qualitative usability walkthrough (`UX-VAL-003`) | `Pending` | `Pending` | UX / Product | `Pending` |
| `UX-MET-004` | Bilingual RTL/LTR usability | Zero layout overlap, clipping, or Bidi corruption in `ar` and `en` | Locale QA audit (`UX-VAL-008`) | `Pending` | `Pending` | UX / QA | `Pending` |

## 7. Risks and unknowns

| ID | Unknown/risk | Evidence gap | Impact if wrong | Priority | Resolution/validation |
| --- | --- | --- | --- | --- | --- |
| `UX-RISK-009` | All `NEED-001..010` and `WF-001..010` are `Unvalidated` (`VAL-001..010`) | Zero user interviews, observation, or product sign-off | Screen hierarchy or workflow grouping may not match real sales/finance operations | `High` | Stakeholder review (`DEC-007`) + `validation-plan.md` |
| `UX-RISK-006` | `Cashier` (`ACT-004`) lacks `sales.modify` (`GAP-015`) | RBAC migration conflicts with typical cashier duties | Cashiers unable to record payments in UI | `High` | Security/Product RBAC decision (`GAP-015`) |

## 8. Decisions required

| Decision ID | Question | Options/trade-off | Recommended option | Owner | Status |
| --- | --- | --- | --- | --- | --- |
| `DEC-007` | Stakeholder validation of `NEED-001..010` and `WF-001..010` | Validate before build vs build `REL-001` and validate iteratively | Validate `REL-001` immediately; validate `REL-002`/`REL-003` alongside `GAP-001..015` closure | Product Owner | `Pending` |
| `DEC-005` | UI response-time and data-volume targets (`XCON-006`) | Define SLAs for catalog/reports vs leave undefined | Define target latency & pagination limits (`GAP-003`) | Product / Engineering | `Pending` |
