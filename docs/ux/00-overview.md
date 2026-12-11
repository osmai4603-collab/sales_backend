# UX/UI Experience Blueprint — Overview

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-OVERVIEW`
- Version: `0.4.0`
- Status: `Draft` (`REL-001` Ready for Design/Frontend Handoff)
- Owner / approver: `Pending` (Product / UX)
- Last reviewed: `2026-12-11`
- Output directory: [`docs/ux/`](.)
- Sources and versions:
  - [`README.md`](../../README.md) (repo `fc1bf91`)
  - [`docs/ui-requirements/*`](../ui-requirements/README.md) (`v1.0.0`, `2026-12-09`, commit `8b59712`, `Draft for Review`)
  - [`docs/architecture/O2C_WORKFLOW_AND_EVENT_CHOREOGRAPHY.md`](../architecture/O2C_WORKFLOW_AND_EVENT_CHOREOGRAPHY.md)
  - [`.agent/skills/ux-experience-design-planner/SKILL.md`](../../.agent/skills/ux-experience-design-planner/SKILL.md) (`v1.1.0`)

## 1. Executive decision

- **Overall readiness:**
  - **`REL-001` Scope (`UX-SCR-001`, `UX-SCR-003` Read, `UX-SCR-004`, `UX-SCR-010`):** **`Ready`** for design/frontend implementation handoff (`Validation planned, not executed`), with `DEC-001` (`UX-DEC-004`), `DEC-002` (`UX-DEC-005`), `UX-DEC-013`, `WCAG 2.2 AA` (`UX-DEC-006`), and `REL-001` workflows (`UX-DEC-010`) approved (`UX-EVD-014`), and client-side virtualization/filtering mitigating `GAP-003`.
  - **Full Order-to-Cash (`REL-002`..`REL-003`):** **`Ready with conditions`** after closing the P1-P3 gaps (`GAP-001`, `GAP-002`, `GAP-005`, `GAP-008`, `GAP-009`, `GAP-015`) with executable code, migration, contract, and test evidence. Remaining scope outside P1-P4 remains conditional and must be tracked separately (`GAP-007`, `GAP-010`, `GAP-011`..`GAP-014`). All UX management decisions (`DEC-001`..`DEC-007`) remain **Approved** (`UX-EVD-015`).
- **Readiness rationale:** `REL-001` has zero open blocking decisions or backend defects. `REL-002`..`REL-003` are `Ready with conditions` after `P1`–`P4` closure (`ARD-P4-01`, `ARD-P4-02`); remaining non-blocking gaps outside `P1`–`P4` (`GAP-007`, `GAP-010`..`014`) remain tracked.
- **Intended handoff audience:** Product, UX/UI Designers, Frontend Engineering, Backend Engineering, QA, and Security.
- **What this blueprint enables:** Immediate design/build of `REL-001` (Catalog Read, Pricing Simulator, Operations & Aging Reports) and complete, gap-aware UX architecture for `REL-002`..`REL-003`.
- **What it does not cover:** Frontend framework/code selection, high-fidelity visual mockups, or `audit.read` (`GAP-012`) / Admin CLI (`GAP-013`) UIs.

## 2. Product and scope

- **Product purpose:** Order-to-Cash (O2C) commercial operations across customers, catalog, pricing, quotations, sales orders & approvals, deliveries, invoicing & credit/debit notes, payments/refunds, returns, and operational reporting.
- **In-scope user groups:** `ACT-001`..`ACT-005` (`UX-USR-001`..`005`). `ACT-006` & `ACT-007` are CLI/Ops out-of-scope for MVP UI (`GAP-013`).
- **Out-of-scope surfaces:** Native mobile/desktop apps, POS/Kiosk terminals, and offline mode (`UX-DEC-009` assumed unsupported).

## 3. Evidence and discovery status

- **Requirements Pack available?** Yes — [`docs/ui-requirements/`](../ui-requirements/README.md) (`v1.0.0`, commit `8b59712`, `Draft for Review` — adopted provisionally via `UX-DEC-001`).
- **Existing interface reviewed?** `Not applicable` — no Frontend UI exists in the repository (`UX-DEC-003`).
- **User research available?** No — all `NEED-001..010` and `WF-001..010` are `Unvalidated` (`VAL-001..010`).
- **Detailed register:** See [`evidence-register.md`](evidence-register.md) (`UX-EVD-001`..`013`, `UX-CONF-001`..`007`).

## 4. Experience summary

- **Experience principles:** Financial Safety Over Raw Speed (`UX-PRIN-001`), Honest Capability & State Transparency (`UX-PRIN-002`), Explainable Access & SoD Boundaries (`UX-PRIN-003`), Precision-First Data Density (`UX-PRIN-004`), Arabic-First Dual-Locale Equality (`UX-PRIN-005`), Traceable Error Recovery (`UX-PRIN-006`).
- **Critical user journeys:** `UX-JNY-001`..`UX-JNY-009` covering full O2C (`WF-001`..`010`).
- **Key UX risks:** `UX-RISK-001` (`GAP-001` no list `GET`), `UX-RISK-002` (`GAP-005` no HTTP idempotency), `UX-RISK-009` (`VAL-001..010` unvalidated).
- **Success indicators:** `UX-MET-001`..`004` (`Pending` numerical baselines/targets).

## 5. Platform and localization baseline

- **Primary platform/surface:** Responsive Web — Desktop-primary (`UX-DEC-011`).
- **Secondary surface:** Responsive Web — Tablet / Narrow viewport adaptive (`Recommendation`).
- **OS & browser version policy:** Evergreen desktop browsers (latest 2 major versions of Chrome, Edge, Firefox, Safari) on Windows 10/11, macOS 13+, and modern Linux (`UX-DEC-013` Approved).
- **Required locales:** Arabic (`ar`, `RTL`) and English (`en`, `LTR`) — both first-class (`UX-DEC-007`).
- **Initial & fallback locale:** Arabic (`ar`) initial; Arabic (`ar`) fallback (`UX-DEC-007`).
- **Region & calendar:** Yemen (`Asia/Aden`, `UTC+03:00`), Gregorian calendar (`UX-DEC-007`).

## 6. Themes and design direction

- **Visual direction:** Restrained Operational / Enterprise (`Recommendation`, `UX-DEC-014`, `design.md` §1).
- **Light & Dark themes:** First-class semantic token mappings defined independently (`design.md` §2.1); contrast verification `Pending` implementation (`UX-VAL-011`).

## 7. Key decisions and blockers

| ID | Decision/blocker | Status | Impact | Owner/approval | Linked artifacts |
| --- | --- | --- | --- | --- | --- |
| `UX-DEC-001` | Provisional adoption of `docs/ui-requirements/` (`Draft for Review`) | `Assumption` | Unblocks planning; requires `VAL-001..010` sign-off | Product / UX | `decision-log.md`, `evidence-register.md` |
| `UX-DEC-004` (`DEC-001`) | External OIDC / IdP login & refresh + modal re-auth | `Approved` | Unblocks `UX-SCR-001` session handling for `REL-001` | User / Security | `04-navigation-and-flows.md`, `05-screen-specifications.md` |
| `UX-DEC-005` (`DEC-002`) | Memory-only unsaved state during `401` modal re-auth | `Approved` | Protects financial data without local persistence | User / Security / UX | `04-navigation-and-flows.md`, `05-screen-specifications.md` |
| `UX-DEC-013` | Evergreen desktop browsers & OS support matrix | `Approved` | Unblocks `REL-001` QA & build baseline | User / IT | `02-platform-strategy.md` |
| `UX-RISK-001` (`GAP-001`) | Missing `GET` list/detail endpoints | `Closed` (`Critical`) | Implemented for customers, quotations, orders, deliveries, invoices, payments, and returns | Backend | `05-screen-specifications.md`, `traceability.md`, P4 contract test |
| `UX-RISK-002` (`GAP-005`) | Missing HTTP `Idempotency-Key` enforcement | `Closed` (`Critical`) | Middleware and migration implemented for critical POST routes | Backend | `04-navigation-and-flows.md`, `validation-plan.md`, P2 tests |

## 8. Quality gates (`G1`–`G11`)

| Gate | Status | Evidence / Blocker |
| --- | --- | --- |
| `G1` — Requirement & source alignment | `Partial` | Upstream IDs preserved; `UX-CONF-001..007` (including `FLD` 18/49 discrepancy) recorded; `VAL-001..010` unvalidated. |
| `G2` — User/task coverage | `Partial` | All `ACT-001..005` & `WF-001..010` (`UX-JNY-001`..`009`) approved (`UX-DEC-010`), and `Cashier` RBAC (`GAP-015`) is closed; formal usability validation (`VAL-001..010`) remains `Planned`. |
| `G3` — IA & navigation integrity | `Pass` | `03-information-architecture.md` & `04-navigation-and-flows.md` cover all routes, edge cases, and `401`/`403` recovery. |
| `G4` — Platform & OS decision quality | `Pass` | Primary `desktop, web` (`UX-DEC-011`) and OS/browser version matrix (`UX-DEC-013`) approved. |
| `G5` — Screen & interaction readiness | `Partial` | All 11 screens expanded per 10-section template plus §6 post-`GAP-001` list/dialog specs (`05-screen-specifications.md`); `GAP-001`, `002`, `005`, `008`, `009`, `015` closed (`ARD-P4-02`), with remaining conditions `GAP-004`, `007`, `010`, `014`. |
| `G6` — Visual system & theme completeness | `Partial` | Semantic tokens, Light/Dark modes, and components defined; **math contrast verified (`UX-VAL-011` Passed)** after adding `color.border.control`; browser visual QA (`UX-VAL-010`, `012`) pending build. |
| `G7` — Responsive & adaptive integrity | `Pass` | Space/input-driven rules defined (`>= 1280px`, `1024–1279px`, `< 1024px`, `320px` reflow). |
| `G8` — Localization readiness | `Pass` | `ar` (initial/fallback, RTL) & `en` (LTR), `Asia/Aden`, Gregorian, Bidi rules, and `NFR-003` decimals specified (`localization.md`). |
| `G9` — Accessibility readiness | `Partial` | `WCAG 2.2 AA` target & verification methods defined (`accessibility.md`); formal sign-off & testing `Pending`. |
| `G10` — Validation readiness | `Partial` | `UX-VAL-001..012` defined (`validation-plan.md`); **Validation planned, not executed**. |
| `G11` — Handoff, traceability & governance | `Partial` | Traceability, exceptions, orphan review, and change-impact map complete (`traceability.md`), but `VAL-001..010` & `FLD` dictionary remain incomplete upstream. |

## 9. Deliverable inventory

| Deliverable | File/path | Status | Notes |
| --- | --- | --- | --- |
| Overview | [`00-overview.md`](00-overview.md) | `Draft` | This document |
| User Experience | [`01-user-experience.md`](01-user-experience.md) | `Draft` | Phases 1–2 |
| Platform Strategy | [`02-platform-strategy.md`](02-platform-strategy.md) | `Draft` | Phase 3 |
| Information Architecture | [`03-information-architecture.md`](03-information-architecture.md) | `Draft` | Phase 4 |
| Navigation & Flows | [`04-navigation-and-flows.md`](04-navigation-and-flows.md) | `Draft` | Phase 5 (`UX-JNY-001`..`009`) |
| Screen Specifications | [`05-screen-specifications.md`](05-screen-specifications.md) | `Draft` | Phase 7 (10-section specs for `UX-SCR-001`..`011`) |
| Design System & Themes | [`design.md`](design.md) | `Draft` | Phases 6, 8, 9 |
| Localization | [`localization.md`](localization.md) | `Draft` | Phase 10 |
| Accessibility | [`accessibility.md`](accessibility.md) | `Draft` | Phase 11 |
| Validation Plan | [`validation-plan.md`](validation-plan.md) | `Draft` | Phase 12 (`Validation planned, not executed`) |
| Decision Log | [`decision-log.md`](decision-log.md) | `Draft` | Phase 0 + continuous |
| Traceability | [`traceability.md`](traceability.md) | `Draft` | Phase 13 |
| Evidence Register (Supporting) | [`evidence-register.md`](evidence-register.md) | `Draft` | Phase 0 + continuous |
| Existing UI Assessment | — | `Not applicable` | No frontend exists (`CUI = Not applicable`) |

## 10. Conditions for handoff & prioritized next actions

1. **`REL-001` Ready for Implementation:** Proceed with `UX-SCR-001`, `UX-SCR-003` (Read), `UX-SCR-004`, and `UX-SCR-010`, executing `UX-VAL-001`, `005`..`012` post-build (`Validation planned, not executed`).
2. **P1-P3 gaps `GAP-001`, `GAP-002`, `GAP-005`, `GAP-008`, `GAP-009`, and `GAP-015` are closed in code and verified by the P4 contract gate.**
3. **Resolve High blockers `GAP-002` (UOMs), `GAP-008` (`RejectReturn` RBAC), `GAP-009` (`AllocatePayment` DTO), and `GAP-015` (`Cashier` RBAC)** before `REL-002`/`REL-003`.
4. **Execute `P4-02` after Backend `P1`–`P4` completes:** Update `REL-002`/`003` screen specs (`GAP-001`, `GAP-002`, `GAP-005`, `GAP-008`, `GAP-009`, `GAP-015`) and run `UX-VAL-001`..`010`, `012` post-build.
