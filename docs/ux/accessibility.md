# Accessibility and Inclusive Experience Specification

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-ACCESSIBILITY`
- Version / status: `0.2.0` / `Draft` (Phase 11 — Full Template Coverage)
- Last reviewed: `2026-12-11`
- Sources and versions:
  - User delegation (`UX-Q-003` -> `UX-DEC-006`)
  - [`docs/ux/02-platform-strategy.md`](02-platform-strategy.md) (`v0.2.0`)
  - [`docs/ux/design.md`](design.md) (`v0.2.0`)

## 1. Target and scope

- **Accessibility standard/guideline and version:** **WCAG 2.2** (`Approved` per `UX-DEC-006`).
- **Conformance target:** **Level AA**.
- **Platforms and locales in scope:** Desktop-primary Responsive Web & Adaptive secondary web; Arabic (`ar`, `RTL`) and English (`en`, `LTR`); Light & Dark themes.
- **User needs/evidence:** No direct accessibility user research exists (`UX-DEC-003`); requirements derived from dense financial/O2C task characteristics (`UX-TSK-001`..`006`).
- **Explicit exclusions:** Native mobile/desktop apps (`Out of scope` `UX-DEC-011`).
- **Status:** `Approved` (`UX-DEC-006`). **No compliance claim is made**; implementation and testing are pending.

## 2. Accessibility requirements

| Requirement ID | Area | Expected behavior | Applicable screens/components | Design requirement | Verification method | Status/evidence |
| --- | --- | --- | --- | --- | --- | --- |
| `UX-A11Y-001` | Contrast (`1.4.3`, `1.4.11`) | Readable text & UI borders in Light and Dark | All `UX-SCR`, `design.md` tokens | `>= 4.5:1` normal text; `>= 3:1` large text & input/focus borders | Automated contrast check + manual visual review | `Planned` (`UX-VAL-009`, `011`) |
| `UX-A11Y-002` | Non-color cues (`1.4.1`) | Statuses never conveyed by color alone | `UX-CMP-005`, `UX-SCR-004`..`011` | Pair status color with explicit text label + icon | Specification & manual review | `Planned` (`UX-VAL-009`) |
| `UX-A11Y-003` | Keyboard & Focus (`2.1.1`, `2.4.7`, `2.4.11`) | Full keyboard operation & unobscured focus ring | All `UX-SCR`, `UX-CMP-001`, `002`, `007` | `2px` `color.focus.ring`; sticky summaries must not cover focused inputs | Keyboard walkthrough (`UX-VAL-009`) | `Planned` |
| `UX-A11Y-004` | Target size (`2.5.8`) | Reliable click/tap targets | `UX-CMP-002`, `UX-CMP-001` | `>= 24x24px` desktop; `>= 44x44px` on adaptive touch | Manual layout inspection | `Planned` |
| `UX-A11Y-005` | Zoom & Reflow (`1.4.4`, `1.4.10`) | Usable at `200%` zoom and `320px` width | All `UX-SCR` | No horizontal page scroll; tables scroll inside own container | Manual viewport & zoom check (`UX-VAL-006`, `009`) | `Planned` |
| `UX-A11Y-006` | Semantics & Live Regions (`1.3.1`, `4.1.2`, `4.1.3`) | Screen readers announce structure, errors, and SoD blocks | `UX-CMP-003`, `006`, `007`, `008` | Landmarks, `<th scope="col">`, `aria-disabled="true"` + `aria-describedby`, `role="alert"` | NVDA/VoiceOver (`ar` + `en`) | `Planned` (`UX-VAL-009`) |
| `UX-A11Y-007` | Error prevention (`3.3.4`, `3.3.7`) | Prevent irreversible mistakes & preserve input on error | `UX-CMP-007`, `UX-SCR-002`, `006`, `007`, `008` | Explicit confirmation modals; preserve form data on `422`/`409` | E2E & manual check (`UX-VAL-004`) | `Planned` |
| `UX-A11Y-008` | Reduced motion (`2.3.3`) | No disorienting motion | `design.md` §6 | Honor `prefers-reduced-motion: reduce` | Manual OS setting test | `Planned` |

## 3. Component-level rules

| Component ID | Accessible name/role | Keyboard behavior | Focus behavior | State announcement | Error/help association | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `UX-CMP-001` (Shell/Sidebar) | `<nav aria-label="...">` | `Tab` through links; `Escape` closes mobile drawer | Focus moves into drawer on open, returns to toggle on close | `aria-current="page"` | — | Skip-to-content link first |
| `UX-CMP-002` (Action Button) | `<button>` with `ar`/`en` label | `Enter`/`Space` triggers | `2px` focus ring | `aria-busy="true"` on loading; `aria-disabled="true"` for SoD/blocked | `aria-describedby` points to SoD/GAP reason | Never use `<div>` as button |
| `UX-CMP-003` (Data Table) | `<table>` with `<caption>` & `<th scope="col">` | Arrow/Tab navigation in editable grids | Focusable row actions | `aria-sort` on sortable columns | Empty/error row spans full width | `dir="ltr"` on monetary cells |
| `UX-CMP-006` (Error Banner) | `role="alert"` | `Tab` to copy `correlation_id` / dismiss | Does not steal focus unless `401` modal | `aria-live="assertive"` | Displays `correlation_id` (`NFR-002`) | — |
| `UX-CMP-007` (Confirm Modal) | `role="dialog" aria-modal="true"` | `Escape` cancels; `Tab` trapped inside | Focus moves to safe action or title; restores on close | Submitting disables confirm CTA | Explicit irreversible warning text | — |

## 4. Screen-level review

| Screen ID | Reading order | Keyboard path | Focus entry/exit | Screen-reader notes | Contrast/resize | Locale/theme risks | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-SCR-001`..`005` | Logical `RTL`/`LTR` top-to-bottom, start-to-end | Skip link -> Nav -> Toolbar -> Form/Table | Drawer/modal focus trap & restore | `lang="ar"`/`"en"` on `<html>`; `<bdi>` for UUID/SKU | `200%` zoom & `320px` reflow | Arabic line-height `>= 1.5` | `Designed, not tested` |
| `UX-SCR-006`..`011` | Status header -> Lines/Tabs -> Actions | Tab through lines -> Approvals -> Primary CTA | Sticky action bar must not obscure focused row | `aria-describedby` on SoD/`GAP-008`/`GAP-009` blocks | Table horizontal scroll container | Dark mode badge contrast | `Designed, not tested` |

## 5. Verification plan

| Check ID | Method | Scenario/tool or protocol | Expected result | Owner | Execution status | Evidence/result |
|---|---|---|---|---|---|---|
| `UX-VAL-009` | Automated + Manual + Screen Reader | Axe/Lighthouse + Keyboard-only + NVDA/VoiceOver (`ar` + `en`) + `200%` zoom | Zero `WCAG 2.2 AA` Critical/High violations | QA / UX | `Not run` | Pending build |

## 6. Findings and remediation

| Finding ID | Observation/evidence | Severity | Affected IDs | Recommendation | Closure criteria | Status |
|---|---|---|---|---|---|---|
| `UX-A11Y-F01` | Contrast ratios of proposed Light/Dark tokens (`design.md` §2.1) are unmeasured | `Medium` | `design.md`, all `UX-SCR` | Measure all token pairs during UI implementation | All text `>= 4.5:1`, UI `>= 3:1` | `Open` |

## 7. Limitations and claims

- **Designed but not tested:** All requirements in this document (`UX-A11Y-001`..`008`).
- **Tested with evidence:** None (no frontend code exists).
- **Compliance statement:** **No WCAG conformance is claimed.** Specification only; verification requires a built UI (`UX-VAL-009`).
