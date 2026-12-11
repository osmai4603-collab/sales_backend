# Design System and Visual Direction

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-DESIGN`
- Version / status: `0.1.0` / `Draft` (Phases 6, 8, 9)
- Owner/approver: `Pending` (Product / UX)
- Last reviewed: `2026-12-11`
- Sources and versions:
  - [`docs/ux/01-user-experience.md`](01-user-experience.md) (`v0.1.0`)
  - [`docs/ux/02-platform-strategy.md`](02-platform-strategy.md) (`v0.1.0`)
  - [`docs/ux/05-screen-specifications.md`](05-screen-specifications.md) (`v0.1.0`)
  - [`.agent/skills/ux-experience-design-planner/references/visual-direction-framework.md`](../../.agent/skills/ux-experience-design-planner/references/visual-direction-framework.md)

## 1. Design intent and visual direction

- **Existing interface assessment (Phase 6):** No existing frontend UI, design files, or brand guidelines exist in the repository (`UX-DEC-003`, `CUI = Not applicable`).
- **Brand inputs and constraints:** None supplied; all visual tokens below are `Recommendation` proposals awaiting brand sign-off.
- **Visual direction decision matrix:**

| Criterion | Importance | Candidate A: Operational / Enterprise (Selected) | Candidate B: Analytical / Data-Centric (Secondary for `SCR-010`) | Candidate C: Consumer / Guided (Rejected) |
| --- | --- | --- | --- | --- |
| User/task fit (`ACT-001`..`005`) | `Critical` | `Strong fit` (frequent forms, approvals, tables) | `Partial fit` (reports only) | `Weak fit` (too slow for repeat tasks) |
| Information density fit | `Critical` | `Strong fit` (compact/standard tables, multi-line grids) | `Strong fit` (KPIs + tables) | `Weak fit` (excessive whitespace) |
| Trust & risk communication | `Critical` | `Strong fit` (clear status badges, SoD & confirmation cues) | `Partial fit` | `Weak fit` |
| Arabic/English & RTL/LTR | `High` | `Strong fit` (logical layout, clean grid) | `Strong fit` | `Partial fit` |
| Maintainability | `High` | `Strong fit` (small, token-driven component set) | `Medium` | `Medium` |

- **Selected visual direction:** **Restrained Operational / Enterprise** with an **Analytical** mode for `SCR-010` (`Recommendation`).
  - **Observable traits:** High-legibility neutral surfaces, restrained accent color reserved for primary actions and focus rings, explicit semantic status colors paired with icons/text, crisp 1px borders to separate dense financial regions, and tabular numerals.
  - **Intentionally avoids:** Decorative gradients, glassmorphism, promotional banners, low-contrast pastel text, and hiding critical state behind hover-only interactions.

## 2. Foundations and semantic tokens

### 2.1 Color tokens (Light & Dark — Independent First-Class Modes)

> **Contrast status:** Values below are `Recommendation` proposals. Mathematical WCAG 2.2 relative-luminance contrast (`UX-VAL-011`) was **verified** on `2026-12-11` (`UX-EVD-015`). During verification, `color.border.default` (`1.45:1` / `1.42:1`) was restricted to decorative dividers, and `color.border.control` (`#858E98` Light `3.32:1`, `#6E7681` Dark `3.77:1`) was added for interactive controls (`WCAG 1.4.11 >= 3:1`). Browser visual QA (`UX-VAL-010`) remains post-build.

| Token ID/name | Semantic purpose | Light value | Dark value | Contrast target/check (Verified) | Usage / prohibited use | Status/source |
| --- | --- | --- | --- | --- | --- | --- |
| `color.bg.canvas` | App background | `#F6F8FA` | `#0D1117` | Base layer | Page background only | `Recommendation` |
| `color.bg.surface` | Primary card/table/form surface | `#FFFFFF` | `#161B22` | Base for text tokens | Cards, drawers, tables | `Recommendation` |
| `color.bg.subtle` | Table headers, zebra rows, disabled bg | `#EEF2F6` | `#1F2630` | `14.04:1` (L) / `14.00:1` (D) with `text.primary` | Never for primary buttons | `Recommendation` |
| `color.border.default` | Decorative dividers, table gridlines | `#D0D7DE` | `#30363D` | `1.45:1` (L) / `1.42:1` (D) — decorative only | **Prohibited** as sole border on interactive inputs | `Recommendation` |
| `color.border.control` | Interactive input, select, checkbox, & button borders | `#858E98` | `#6E7681` | **`3.32:1` (L) / `3.77:1` (D)** (`>= 3:1` **PASS**) | Mandatory on all interactive form controls (`WCAG 1.4.11`) | `Recommendation` (`UX-VAL-011`) |
| `color.text.primary` | Headings, body, financial figures | `#1F2328` | `#F0F6FC` | **`15.80:1` (L) / `15.89:1` (D)** (`>= 4.5:1` **PASS**) | Primary readable content | `Recommendation` |
| `color.text.secondary` | Labels, metadata, timestamps | `#57606A` | `#9198A1` | **`6.39:1` (L) / `5.94:1` (D)** (`>= 4.5:1` **PASS**) | Supporting text | `Recommendation` |
| `color.action.primary` | Primary CTA (`Confirm`, `Submit`, `Save`) | `#0969DA` (with `#FFFFFF`) | `#4493F8` (with `#0D1117`) | **`5.19:1` (L) / `6.11:1` (D)** (`>= 4.5:1` **PASS**) | One primary action per region | `Recommendation` |
| `color.focus.ring` | Keyboard focus indicator | `#0550AE` | `#79C0FF` | **`7.59:1` (L) / `8.89:1` (D)** (`>= 3:1` **PASS**) | Focus-visible outlines only | `Recommendation` |
| `color.status.success.bg` / `.fg` | `Confirmed`, `POSTED`, `Completed`, `Ready` | `#DAFBE1` / `#116329` | `#122B1A` / `#56D364` | **`6.64:1` (L) / `7.86:1` (D)** (`>= 4.5:1` **PASS**) | Always pair with icon/text | `Recommendation` |
| `color.status.warning.bg` / `.fg` | `Pending`, `Conditional`, `RequiresDiscountApproval`, `DRAFT` | `#FFF8C5` / `#7D4E00` | `#2B210B` / `#E3B341` | **`6.58:1` (L) / `8.14:1` (D)** (`>= 4.5:1` **PASS**) | Always pair with icon/text | `Recommendation` |
| `color.status.danger.bg` / `.fg` | `Blocked`, `Cancelled`, `403 SoD`, `409 credit_blocked`, destructive | `#FFEBE9` / `#A40E26` | `#331418` / `#FF7B72` | **`6.86:1` (L) / `6.64:1` (D)** (`>= 4.5:1` **PASS**) | Always pair with icon/text | `Recommendation` |
| `color.status.info.bg` / `.fg` | Async projection notice (`NFR-005`), `Requested` | `#DDF4FF` / `#0550AE` | `#12263A` / `#79C0FF` | **`6.68:1` (L) / `7.92:1` (D)** (`>= 4.5:1` **PASS**) | Informational banners | `Recommendation` |

### 2.2 Typography

| Role | Purpose | Arabic font/fallback | Latin font/fallback | Weight | Size/line-height rule | Notes/status |
| --- | --- | --- | --- | --- | --- | --- |
| `type.display` | Page titles (`SCR-001`..`011`) | System Arabic / `IBM Plex Sans Arabic` / `Noto Sans Arabic` | System Sans / `Inter` / `IBM Plex Sans` | `600` | `24px` / `1.35` | `Recommendation` (verify licensing) |
| `type.heading` | Section/panel headers | Same | Same | `600` | `18px` / `1.4` | Clear Arabic diacritic clearance |
| `type.body` | Form inputs, table cells, prose | Same | Same | `400` | `14px` / `1.5` (Arabic needs `>= 1.5`) | Readable baseline |
| `type.label` | Field labels, buttons, badges | Same | Same | `500` | `13px` / `1.4` | Concise |
| `type.caption` | Helper text, `correlation_id`, timestamps | Same | Same | `400` | `12px` / `1.4` | Minimum size for readable metadata |
| `type.numeric` | Financial amounts, UUIDs, SKUs | — | Monospace / `font-variant-numeric: tabular-nums` | `500` | `14px` / `1.4` (`dir="ltr"`) | Mandatory for `NFR-003` alignment |

### 2.3 Spacing, sizing, and layout

- **Spacing scale:** 4px base (`4`, `8`, `12`, `16`, `24`, `32`, `48`).
- **Density modes:** `Standard` (default forms & workspaces) and `Compact` (optional toggle for high-volume tables in `SCR-003`, `SCR-006`, `SCR-010`).
- **Grid & widths:** Fluid workspace up to `1440px` max-width; 12-column CSS Grid on desktop (`>= 1024px`).

### 2.4 Shape, elevation, borders, and layering

- **Border radius:** `6px` for cards/inputs/buttons; `9999px` for status pills.
- **Light vs. Dark elevation:** Light mode uses crisp `1px solid color.border.default` + subtle shadow for modals/drawers; Dark mode relies on lighter surface stepping (`#0D1117` -> `#161B22` -> `#21262D`) and `1px` borders rather than heavy drop shadows.

### 2.5 Iconography, imagery, and illustration

- **Directional icons (mirror in RTL):** Back/forward arrows, sidebar collapse chevrons, pagination next/prev, breadcrumbs.
- **Non-directional icons (do NOT mirror):** Checkmarks, warning/error triangles, lock (SoD), currency/calculator, calendar, search magnifier.

## 3. Component inventory

| Component ID | Component | Purpose | Variants/sizes | States | Density behavior | Responsive behavior | Accessibility/localization notes | Source screens/status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `UX-CMP-001` | App Shell & Sidebar | Global navigation & scope bar | Expanded (`250px`), Rail (`64px`), Drawer | Open, Collapsed, Active item | Fixed utility height (`56px`) | Drawer `< 1024px` | `nav` landmark, logical `inline-start` | All (`SCR-001`) |
| `UX-CMP-002` | Action Button | Primary, Secondary, Destructive | `sm`, `md` | Default, Hover, Focus-visible, Active, Disabled (with reason), Loading | Compact padding in tables | Full-width in narrow modals | `>= 24x24px` (`44x44px` touch); loading `aria-busy` | All |
| `UX-CMP-003` | Financial Data Table | Catalog, lines, reports | Standard, Compact | Loading (skeleton), Empty, Populated, Error | Compact row height `36px` | Horizontal scroll container on `< 1024px` | `<th scope="col">`, `tabular-nums`, `dir="ltr"` amounts | `SCR-003`, `004`, `006`, `008`, `010` |
| `UX-CMP-004` | Monetary Input | Decimal string input (`NFR-003`) | Currency-bound (`3`/`0`/`2` places) | Default, Focus, Invalid (`422`), Read-only | Standard | Full-width in stacked forms | Strips/rejects float rounding; `dir="ltr"` | `SCR-004`..`009` |
| `UX-CMP-005` | Status & Readiness Badge | `Draft`, `Pending`, `Confirmed`, `Blocked`, `SoD` | Neutral, Info, Success, Warning, Danger | Static | Compact pill | Wraps cleanly | Never color-only (icon + text) | `SCR-002`, `005`..`011` |
| `UX-CMP-006` | Error & Correlation Banner | `403`, `409`, `5xx` diagnostics (`NFR-002`) | Inline, Page-level | Visible, Copied (`correlation_id`) | Standard | Stacks copy button below `< 600px` | `role="alert"` / `aria-live="assertive"` | All |
| `UX-CMP-007` | Destructive/Immutable Confirm Modal | `CancelOrder`, `RecordDelivery`, `ApproveAndPostInvoice`, `Suspend/Block` | Danger, Warning | Open, Submitting, Error | Standard | Full-screen sheet `< 600px` | Focus trap, `Escape` closes, explicit action verb | `SCR-002`, `006`, `007`, `008` |
| `UX-CMP-008` | Blocker / Gap Notice | Explains `GAP-001..015` & `SoD` blocks | Info, Warning, Blocked | Static | Standard | Full-width | Clear non-jargon user explanation | `SCR-002`, `005`..`011` |

## 4. Interaction state conventions

- **Focus-visible:** `2px solid color.focus.ring` with `2px` offset on all interactive controls (`WCAG 2.2` Focus Not Obscured).
- **Disabled/unavailable:** Visually muted + `aria-disabled="true"` where an explanation tooltip/text is attached (mandatory for SoD and `GAP-008`/`GAP-009` blocks).
- **Loading:** Disable mutating submit buttons immediately (`NFR-004`) and show inline spinner + `aria-busy="true"`.

## 5. Light and dark theme behavior

- **Supported modes:** Light (default initial `Recommendation`) and Dark (`First-class`).
- **User override & persistence:** Manual toggle in `SCR-001` top utility bar; persists per user/browser preference; respects `prefers-color-scheme` when no manual override is set.
- **No-flash requirement:** Apply theme class/attribute before first paint.

## 6. Motion principles

- **Policy:** Functional micro-transitions only (`150ms`–`200ms` ease-out for drawers/modals). Zero decorative animations.
- **Reduced motion:** Honor `prefers-reduced-motion: reduce` by replacing slide/fade transitions with instant state changes.

## 7. Data visualization (`SCR-010`)

- **Rules:** Pair any summary chart with an accessible HTML data table (`SCR-010`). Use distinct patterns/labels alongside color for aging buckets; respect `RTL` reading order for axes/legends (time series still progress left-to-right or clearly labeled).

## 8. Content and writing style

- **Voice:** Clear, direct, operational Arabic/English; avoid blame or raw HTTP/SQL jargon.
- **Error pattern:** `[What happened] + [Why / Rule] + [What to do next] + [Copyable correlation_id on 403/5xx]`.

## 9. Responsive and density rules

| Space/context | Layout changes | Navigation changes | Density changes | Component changes | Constraints |
| --- | --- | --- | --- | --- | --- |
| `>= 1280px` (Desktop Wide) | Multi-column workspace (e.g., 2-col form + sticky summary in `SCR-004`) | Expanded sidebar | `Standard` or `Compact` | Full data tables | Optimal target |
| `1024px`–`1279px` (Desktop Compact) | Single-column main + collapsible summary | Rail or collapsible sidebar | `Compact` recommended | Horizontal scroll inside tables if needed | No page-level horizontal scroll |
| `< 1024px` (Tablet / Narrow) | Stacked vertical sections | Off-canvas drawer | `Standard` (larger touch targets `>= 44px`) | Tables scroll horizontally or stack key fields | Complex multi-line entry shows cramped-viewport notice |

## 10. Design governance

- **Single source of truth (`Recommendation`):** `docs/ux/design.md` owns semantic token names and component contracts (owner/approver: `Pending` Product / UX); changes require updating `decision-log.md` (`UX-DEC-014`) and checking impacted screens in `traceability.md`.

## 11. Validation and unresolved items

| ID | Rule/token/component | Check required | Method | Status/evidence | Owner |
| --- | --- | --- | --- | --- | --- |
| `UX-VAL-011` | All Light/Dark token pairs | Contrast ratio `>= 4.5:1` / `>= 3:1` | Mathematical WCAG 2.2 luminance check (`UX-EVD-015`) | `Passed` (spec math verified; `color.border.control` added) | UX / QA |
| `UX-VAL-012` | Arabic/Latin font rendering & `tabular-nums` | Glyph & alignment check in `ar` and `en` | Browser visual QA | `Pending` | UX / Frontend |
