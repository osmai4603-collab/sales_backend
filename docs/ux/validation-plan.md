# UX/UI Validation and Usability Assurance Plan

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-VALIDATION`
- Version / status: `0.2.0` / `Draft` (**Validation planned, not executed**)
- Last reviewed: `2026-12-11`
- Plan owner: `Pending` (QA / UX)
- Sources and versions:
  - [`docs/ui-requirements/07-registers-and-validation.md`](../ui-requirements/07-registers-and-validation.md) (`AC-001`..`AC-027`, `v1.0.0`)
  - [`docs/ux/04-navigation-and-flows.md`](04-navigation-and-flows.md) (`v0.2.0`)
  - [`docs/ux/accessibility.md`](accessibility.md) & [`docs/ux/localization.md`](localization.md) (`v0.2.0`)

> **Execution status:** **Validation planned, not executed.** No frontend prototype or user testing has been run. Upstream needs `VAL-001..010` remain `Unvalidated` (`DEC-007`).

## 1. Validation objectives and scope

- **Objectives:** Verify stakeholder workflow alignment (`VAL-001..010`), `REL-001` usability, SoD & `NFR-004` financial safety, `NFR-003` decimal precision, `ar`/`en` RTL/LTR behavior, Light/Dark themes, and `WCAG 2.2 AA` accessibility.
- **In-scope:** `UX-JNY-001`..`009`, `UX-SCR-001`..`011`, Desktop Web (`Primary`) + Adaptive (`Secondary`), `ar` + `en`, `Light` + `Dark`.
- **Out-of-scope:** Native apps, offline mode (`DEC-006`), and `GAP-012`/`GAP-013` excluded admin/audit UIs.
- **Planned vs executed status:** 12 cases planned (`UX-VAL-001`..`012`), **0 executed**.

## 2. Severity model

- `Critical` — blocks a core task or creates serious safety, privacy, data-integrity, accessibility, or business risk.
- `High` — materially harms task completion, comprehension, navigation, or access.
- `Medium` — causes avoidable friction without blocking the primary task.
- `Low` — limited-impact refinement.

## 3. Validation case catalogue

| Case ID | Objective | Journey/screen/component IDs | Platform/form factor | Locale/direction | Theme | Method | Priority | Owner | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-VAL-001` | Validate `REL-001` ready journeys | `UX-JNY-001`, `002` / `UX-SCR-003`, `004`, `010` | Desktop Web | `ar` (RTL) + `en` (LTR) | Light + Dark | Moderated test | `High` | UX / Product | `Not run` |
| `UX-VAL-002` | Validate `VAL-001..010` business workflows (`DEC-007`) | `UX-JNY-001`..`009` / `UX-SCR-002`..`011` | Desktop Web | `ar` | Light | Stakeholder walkthrough | `Critical` | Product Owner | `Not run` |
| `UX-VAL-003` | Verify SoD & RBAC clarity | `UX-JNY-003`, `005`, `007` / `UX-SCR-006`, `008`, `011` | Desktop Web | `ar` + `en` | Light | Manual + E2E | `Critical` | QA / UX | `Not run` |
| `UX-VAL-004` | Verify `NFR-004` non-idempotent retry protection | `UX-JNY-003`..`008` / `UX-SCR-002`, `006`..`009`, `011` | Desktop Web | `ar` + `en` | Light | Automated E2E + fault injection | `Critical` | Eng / QA | `Not run` |
| `UX-VAL-005` | Verify `401` session expiry & `correlation_id` (`NFR-002`) | `UX-SCR-001`, `UX-CMP-006` | Desktop Web | `ar` + `en` | Light + Dark | Automated E2E | `Critical` | Eng / QA | `Not run` |
| `UX-VAL-006` | Verify responsive & adaptive reflow (`UX-DEC-011`) | `UX-SCR-003`, `006`, `010` | Desktop + Adaptive (`320px`–`1440px`) | `ar` + `en` | Light | Manual visual QA | `High` | UX / QA | `Not run` |
| `UX-VAL-007` | Verify `NFR-003` decimals & `Asia/Aden` dates | `UX-SCR-004`..`010` / `UX-CMP-004` | Desktop Web | `ar` + `en` | Light | Automated unit/E2E | `Critical` | Eng / QA | `Not run` |
| `UX-VAL-008` | Verify `ar` (RTL) & `en` (LTR) + Bidi isolation | `UX-SCR-001`..`011` | Desktop + Adaptive | `ar` + `en` | Light + Dark | Locale QA audit | `High` | UX / QA | `Not run` |
| `UX-VAL-009` | Verify `WCAG 2.2 AA` accessibility (`UX-DEC-006`) | `UX-SCR-001`..`011` | Desktop Web | `ar` + `en` | Light + Dark | Automated + Manual + SR | `High` | UX / QA | `Not run` |
| `UX-VAL-010` | Verify Light & Dark theme parity | `UX-SCR-001`..`011` / `design.md` | Desktop Web | `ar` | Light + Dark | Manual visual QA | `Medium` | UX / QA | `Not run` |
| `UX-VAL-011` | Verify Light/Dark token contrast ratios | `design.md` §2.1 | Desktop Web | `ar` + `en` | Light + Dark | Mathematical WCAG 2.2 luminance check | `High` | UX / QA | `Passed` (`UX-EVD-015`) |
| `UX-VAL-012` | Verify Arabic/Latin font rendering & `tabular-nums` | `design.md` §2.2 | Desktop Web | `ar` + `en` | Light + Dark | Manual visual QA | `Medium` | UX / Frontend | `Not run` |

## 4. Detailed validation cases (Key Critical/High cases)

### `UX-VAL-001` — `REL-001` Ready Journeys Usability Test

- **Objective:** Confirm users can browse catalog, simulate pricing, and filter reports without assistance.
- **User group/task:** `UX-USR-001`..`003` / `UX-JNY-001`, `UX-JNY-002`.
- **Linked requirement IDs:** `UIR-006`, `UIR-008`, `UIR-025`..`027`, `AC-006`, `AC-008`, `AC-023`..`025`.
- **Preconditions:** Seeded catalog & projection data; valid `sales.read` JWT.
- **Scenario:** Filter `SCR-003` -> simulate discounted quote in `SCR-004` -> filter `SCR-010` `Sales Summary` (`from <= to`) and paginate `Commercial Aging` (`<= 200`).
- **Expected result & success criteria:** All 3 tasks completed; users notice `RequiresDiscountApproval` badge and `NFR-005` async projection notice.
- **Method / Status:** Moderated test / `Not run`.

### `UX-VAL-002` — Stakeholder Workflow Sign-off (`DEC-007`)

- **Objective:** Validate `VAL-001..010` and `WF-001..010` with business/product owners.
- **Linked requirement IDs:** `NEED-001`..`010`, `WF-001`..`010`, `DEC-007`.
- **Expected result:** Written approval or prioritized change list for `UX-JNY-001`..`009`.
- **Method / Status:** Stakeholder walkthrough / `Not run`.

### `UX-VAL-003` — SoD & RBAC Clarity

- **Objective:** Verify SoD-blocked approvals (`SCR-006`, `SCR-008`) show clear disabled explanations and backend `403` is enforced.
- **Expected result:** Same-user approval disabled with explanation; forced API call returns `403 segregation_of_duties`.
- **Method / Status:** Manual + E2E / `Not run`.

### `UX-VAL-004` — Non-Idempotent Timeout Protection (`NFR-004`)

- **Objective:** Ensure no duplicate submission occurs on timeout/`503`/`504` across `SCR-002`, `006`..`009`, `011`.
- **Expected result:** Button locks in-flight; zero automatic retries; user prompted to verify before resubmitting.
- **Method / Status:** Automated E2E + fault injection / `Not run`.

## 5. Coverage matrix

| Area | Required coverage | Planned cases | Executed cases | Gaps/limitations |
| --- | --- | --- | --- | --- |
| Critical journeys (`UX-JNY-001`..`009`) | All 9 journeys | `UX-VAL-001`..`004` | `0` | Blocked flows (`GAP-008`/`009`) testable only after backend fix |
| Error, session, & `NFR-004` recovery | `401`, `403`, `409`, `5xx`, timeout | `UX-VAL-003`..`005` | `0` | Depends on `DEC-001` IdP integration |
| Responsive, themes, `ar`/`en`, A11y | `320px`–`1440px`, Light/Dark, RTL/LTR, `WCAG 2.2 AA` | `UX-VAL-006`..`012` | `0` | Requires built frontend |

## 6. Exit criteria

- **Required cases that must pass:** `UX-VAL-001`, `002`, `004`, `005`, `007` before `REL-001` production; all `UX-VAL-001`..`012` before full `REL-002`/`REL-003` release.
- **Blockers preventing handoff:** Unresolved `Critical` findings, `GAP-001`/`GAP-005` for `REL-002`, `DEC-001` for session auth.

## 7. Results summary

| `UX-VAL-011` | `Passed` (spec math verified) | `color.border.control` added | `Medium` | `UX-EVD-015` | Post-build browser QA (`UX-VAL-010`) |
> **Note:** `UX-VAL-001`..`010`, `012` remain `Validation planned, not executed` until frontend build exists.
