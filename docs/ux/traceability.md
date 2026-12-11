# UX Traceability Matrix

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-TRACEABILITY`
- Version / status: `0.2.0` / `Draft` (Phase 13 — Full Template Coverage)
- Last reviewed: `2026-12-11`
- Sources and versions:
  - [`docs/ui-requirements/07-registers-and-validation.md`](../ui-requirements/07-registers-and-validation.md) (`UIR-001`..`032`, `CAP-001`..`012`, `v1.0.0`)
  - [`docs/ux/01-user-experience.md`](01-user-experience.md) .. [`docs/ux/validation-plan.md`](validation-plan.md) (`v0.2.0`)

## 1. Traceability chain

| Upstream IDs | UIR IDs | UX Goal | UX Journey | IA Node | Route ID | Screen ID | Key Components | Validation IDs | Coverage/status/notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `XCON-001..003`, `NFR-001..002` | `UIR-001`, `UIR-002` | All | All | Shell | `UX-NAV-001` | `UX-SCR-001` (`SCR-001`) | `UX-CMP-001`, `UX-CMP-006` | `UX-VAL-005`, `UX-VAL-009` | `Ready` (`DEC-001`, `DEC-002` Approved) |
| `CAP-001`, `NEED-001`, `WF-001` | `UIR-003`..`005` | `UX-GOAL-001` | `UX-JNY-008` | `UX-IA-004` | `UX-NAV-003` | `UX-SCR-002` (`SCR-002`) | `UX-CMP-002`, `UX-CMP-007`, `UX-CMP-008` | `UX-VAL-002`, `UX-VAL-004` | `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`) |
| `CAP-002`, `NEED-002`, `WF-002` | `UIR-006`, `UIR-007` | `UX-GOAL-002` | `UX-JNY-001` | `UX-IA-005` | `UX-NAV-004` | `UX-SCR-003` (`SCR-003`) | `UX-CMP-003`, `UX-CMP-008` | `UX-VAL-001`, `UX-VAL-006` | `Ready` (Read; `GAP-003`) / `Conditional` (Create: `GAP-002`, `GAP-004`) |
| `CAP-003`, `NEED-003`, `WF-003` | `UIR-008` | `UX-GOAL-003` | `UX-JNY-001` | `UX-IA-006` | `UX-NAV-005` | `UX-SCR-004` (`SCR-004`) | `UX-CMP-003`, `UX-CMP-004`, `UX-CMP-005` | `UX-VAL-001`, `UX-VAL-007` | `Ready` (`GAP-004` PascalCase) |
| `CAP-004`, `NEED-004`, `WF-004` | `UIR-009`, `UIR-010` | `UX-GOAL-004` | `UX-JNY-009` | `UX-IA-008` | `UX-NAV-006` | `UX-SCR-005` (`SCR-005`) | `UX-CMP-004`, `UX-CMP-005`, `UX-CMP-008` | `UX-VAL-002` | `Conditional` (`GAP-001`, `GAP-004`, `GAP-005`, `GAP-014`) |
| `CAP-005`, `NEED-005`, `WF-005` | `UIR-011`..`015` | `UX-GOAL-005` | `UX-JNY-003` | `UX-IA-009` | `UX-NAV-007` | `UX-SCR-006` (`SCR-006`) | `UX-CMP-003`, `UX-CMP-004`, `UX-CMP-005`, `UX-CMP-007`, `UX-CMP-008` | `UX-VAL-002`, `UX-VAL-003`, `UX-VAL-004` | `Conditional` (`GAP-001`, `GAP-005`, `GAP-007`, `GAP-010`, `GAP-011`) |
| `CAP-006`, `NEED-006`, `WF-006` | `UIR-016` | `UX-GOAL-006` | `UX-JNY-004` | `UX-IA-010` | `UX-NAV-008` | `UX-SCR-007` (`SCR-007`) | `UX-CMP-003`, `UX-CMP-007`, `UX-CMP-008` | `UX-VAL-002`, `UX-VAL-004` | `Conditional` (`GAP-001`, `GAP-005`) |
| `CAP-007`, `NEED-007`, `WF-007` | `UIR-017`..`020` | `UX-GOAL-007` | `UX-JNY-005` | `UX-IA-012` | `UX-NAV-009` | `UX-SCR-008` (`SCR-008`) | `UX-CMP-004`, `UX-CMP-005`, `UX-CMP-007`, `UX-CMP-008` | `UX-VAL-003`, `UX-VAL-004`, `UX-VAL-007` | `Conditional` (`GAP-001`, `GAP-005`) |
| `CAP-008`, `NEED-008`, `WF-008` | `UIR-021`..`024` | `UX-GOAL-008` | `UX-JNY-006` | `UX-IA-013` | `UX-NAV-010` | `UX-SCR-009` (`SCR-009`) | `UX-CMP-004`, `UX-CMP-005`, `UX-CMP-008` | `UX-VAL-004`, `UX-VAL-005`, `UX-VAL-007` | `Partially Blocked` (`GAP-001`, `GAP-009`, `GAP-015`) |
| `CAP-009`, `NEED-009`, `WF-009` | `UIR-028`..`032` | `UX-GOAL-009` | `UX-JNY-007` | `UX-IA-014` | `UX-NAV-011` | `UX-SCR-011` (`SCR-011`) | `UX-CMP-005`, `UX-CMP-007`, `UX-CMP-008` | `UX-VAL-003`, `UX-VAL-004` | `Partially Blocked` (`GAP-001`, `GAP-005`, `GAP-008`) |
| `CAP-010`, `NEED-010`, `WF-010` | `UIR-025`..`027` | `UX-GOAL-010` | `UX-JNY-002` | `UX-IA-002` | `UX-NAV-002` | `UX-SCR-010` (`SCR-010`) | `UX-CMP-003`, `UX-CMP-008` | `UX-VAL-001`, `UX-VAL-006`, `UX-VAL-008` | `Ready` |

## 2. Coverage exceptions

| Item ID | Exception type | Explanation | Risk | Resolution/approval | Status |
| --- | --- | --- | --- | --- | --- |
| `CAP-011` (`ACT-006`, `ACT-007`) | `N/A` (Out of scope) | Admin & DLQ/Reconcile ops are CLI-only (`cmd/admin`, `GAP-013`). | `Low` | Excluded from MVP UI | `Approved` |
| `CAP-012` (`ACT-005` `audit.read`) | `Unsupported` | No HTTP endpoint exists for `audit_logs` (`GAP-012`). | `Medium` | Pending Product/Backend `REL-004` | `Open` |
| `UIR-022` (`AllocatePayment`) | `Supported` | Clean DTO (`invoice_id`, `amount`, `allocation_id`) and invoice/public-reader validation (`GAP-009`). | `High` | Updated in `UX-SCR-009` | `Closed` |
| `UIR-032` (`RejectReturn`) | `Supported` | RBAC aligned to `sales.approve` in routes and OpenAPI (`GAP-008`). | `High` | Updated in `UX-SCR-011` | `Closed` |

## 3. Orphan review

- **Requirements with no journey/screen:** `CAP-011` (CLI), `CAP-012` (`GAP-012` no HTTP endpoint).
- **Screens with no source need:** None (`UX-SCR-001`..`011` all map to `UIR-001`..`032`).
- **Routes with no valid destination:** None.
- **Components with no consuming screens:** None (`UX-CMP-001`..`008` all consumed).
- **Critical journeys without validation:** None (`UX-JNY-001`..`009` all map to `UX-VAL-001`..`007`).

## 4. Change impact map

| Changed source/decision ID | Affected user groups/goals | Journeys | IA/routes | Screens | Components/tokens | Locales/themes/platforms | Validation cases | Required updates |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Closure of `GAP-001` (Add `GET` lists) | `UX-USR-001`..`005` / `UX-GOAL-001`, `004`..`009` | `UX-JNY-003`..`009` | `UX-NAV-003`, `006`..`011` | `UX-SCR-002`, `005`..`009`, `011` | `UX-CMP-003`, remove `GAP-001` `UX-CMP-008` | Desktop & Adaptive | `UX-VAL-002`, `006` | Add list/search/filter specs to affected screens |
| Closure of `GAP-005` (HTTP `Idempotency-Key`) | `UX-USR-001`, `002` | `UX-JNY-003`..`008` | `UX-NAV-003`, `006`..`011` | `UX-SCR-002`, `005`..`009`, `011` | `UX-CMP-002` | All | `UX-VAL-004` | Relax timeout retry block once idempotency verified |
| Closure of `DEC-001` (IdP / JWT flow) | All `UX-USR` | All `UX-JNY` | `UX-NAV-001` | `UX-SCR-001` | `UX-CMP-001` | All | `UX-VAL-005` | `Closed` (`UX-DEC-004`: External OIDC/IdP + modal re-auth) |
| Closure of `DEC-007` (`VAL-001..010` sign-off) | `UX-USR-001`..`005` | `UX-JNY-001`..`009` | All `UX-IA` | `UX-SCR-002`..`011` | — | `ar` + `en` | `UX-VAL-002` | Promote `Unvalidated` needs to `Approved` or revise |

## 5. Coverage summary

- **Source requirements reviewed:** `CAP-001..012`, `NEED-001..010`, `WF-001..010`, `UIR-001..032`.
- **Mapped to UX artifacts:** `CAP-001..010` / `UIR-001..032` (30 `Ready`/`Conditional`, 2 `Blocked`).
- **Intentionally no UI impact:** `CAP-011` (`GAP-013` CLI-only).
- **Unsupported/blocked:** `CAP-012` (`GAP-012`), `UIR-022` (`GAP-009`), `UIR-032` (`GAP-008`).
- **Critical traceability gaps:** `VAL-001..010` unvalidated (`DEC-007`); `FLD-001..049` only partially defined upstream (`UX-CONF-007`).
