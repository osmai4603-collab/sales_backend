# Platform, Form-Factor, and Operating-System Strategy

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-PLATFORM`
- Version / status: `0.1.0` / `Draft` (Phase 3)
- Last reviewed: `2026-12-11`
- Sources and versions:
  - User decision (`UX-Q-001`: `desktop, web`)
  - [`docs/ui-requirements/06-nfr-priorities-and-gaps.md`](../ui-requirements/06-nfr-priorities-and-gaps.md) (`v1.0.0`, commit `8b59712`)
  - [`docs/ux/decision-log.md`](decision-log.md) (`UX-DEC-006`, `UX-DEC-008`, `UX-DEC-009`, `UX-DEC-011`)

## 1. Platform decision summary

- **Primary surface:** **Responsive Web Application (Desktop-primary)** (`UX-DEC-011`).
- **Secondary surfaces:** **Responsive Web (Tablet / Small-viewport adaptive)** — recommended for read-only reports (`SCR-010`), catalog lookup (`SCR-003`), and manager approvals (`SCR-006`/`SCR-008`/`SCR-011`), with degraded/reflowed layouts rather than dedicated mobile workflows.
- **Optional surfaces:** None identified.
- **Explicitly excluded surfaces (`Out of scope` for MVP):** Native Desktop applications (Windows/macOS/Linux binaries), Native Mobile applications (iOS/Android), and specialized Kiosk/POS hardware terminals.
- **Decision status:** `Approved` for Primary surface (`UX-DEC-011`) and OS/browser support policy (`UX-DEC-013`); `Recommendation` for Secondary adaptive web.
- **Decision rationale:** Order-to-Cash workflows (`SCR-002`..`SCR-011`) involve multi-line financial forms, dense comparison tables, decimal verification (`NFR-003`), and multi-dimension order status tracking (`order_status`, `fulfillment_status`, `invoicing_status`, `payment_status`) that require desktop viewport space, keyboard efficiency, and pointer precision. Web delivery avoids per-OS binary distribution while supporting JWT-based multi-tenant access (`XCON-001`).

## 2. Support matrix

| Surface | OS / OS version policy | Browser / version policy | Form factor / viewport | Input modes | Required capabilities | Connectivity | Support level | Status / evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Web (Desktop-primary)** | **Windows 10/11, macOS 13+, modern Linux** (`UX-DEC-013`) | **Evergreen desktop browsers** (latest 2 major versions of Chrome, Edge, Firefox, Safari) (`UX-DEC-013`) | Desktop / Laptop (`>= 1024px` wide; optimal `>= 1280px`) | Keyboard (primary/full navigation), Pointer/Mouse (primary), Assistive tech (screen reader) | HTTPS, TLS, Clipboard (for `correlation_id` / UUID copy), `Intl` / timezone (`Asia/Aden`) | **Online required** (`Assumption`, `DEC-006`) | `Primary` | `Approved` (`UX-DEC-011`, `UX-DEC-013`) |
| **Web (Tablet / Small Viewport)** | Same modern OSes / tablet OSes | Latest 2 major versions of evergreen browsers | Tablet / Narrow window (`600px`–`1023px`, and `< 600px` emergency reflow) | Touch + On-screen/external keyboard + Pointer | Same as above; no native device hardware required | **Online required** (`Assumption`, `DEC-006`) | `Secondary` | `Recommendation` (adaptive fallback for reports & approvals) |
| **Native Desktop / Mobile / Kiosk** | N/A | N/A | N/A | N/A | N/A | N/A | `Out of scope` | `Approved` exclusion (`UX-DEC-011`) |

## 3. User and task fit

| Candidate surface | User/task fit | Mobility/session pattern | Device capabilities | Accessibility fit | Operational/deployment fit | Cost/maintenance evidence | Decision and rationale |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **Responsive Web (Desktop)** | High fit for dense O2C tables, multi-line orders/invoices, pricing simulator, and aging reports (`ACT-001`..`ACT-005`). | Office/back-office seated sessions; multi-tab/multi-record comparison (`Assumption`). | Standard browser capabilities + clipboard; no camera/GPS/offline DB needed. | Strong fit for recommended `WCAG 2.2 AA` keyboard navigation, semantic HTML/ARIA, zoom/reflow (`UX-DEC-006`). | Zero client install; centralized updates align with single `sales_backend` API. | Lowest cross-OS maintenance cost for MVP. | **`Primary`** — matches user decision (`UX-Q-001`) and task density. |
| **Responsive Web (Tablet/Narrow)** | Moderate fit for reports (`SCR-010`) and approvals; low fit for multi-line order/invoice creation. | Occasional manager review away from desk (`Assumption`). | Touch + browser. | Requires `>= 24x24px` / `44x44px` touch targets and horizontal table scroll/card reflow. | Same deployment as desktop web. | Incremental CSS/layout cost only. | **`Secondary`** — preserve core readability without designing mobile-first. |
| **Native Mobile / Desktop / POS** | Unjustified without offline, barcode/printer peripherals, or field-sales evidence. | No field-mobility evidence in repo. | Not required by `sales_backend` contracts. | N/A | High separate build/release overhead. | High cost, zero evidence. | **`Out of scope`** — revisit only if field/POS requirements emerge. |

## 4. Input and device requirements

- **Keyboard and shortcuts:** Full keyboard operability (`Tab`, `Shift+Tab`, `Enter`, `Space`, `Escape`, arrow keys within menus/tables) is **recommended** to meet the `WCAG 2.2 AA` target (`UX-DEC-006`, pending formal sign-off). Rapid line-item entry in `SCR-004`/`SCR-005`/`SCR-006`/`SCR-008` should support keyboard row navigation without trapping focus.
- **Pointer/mouse:** Primary interaction mode on desktop; hover states must never be the sole carrier of information (tooltips/actions must be keyboard-accessible).
- **Touch/stylus:** Supported on secondary tablet/narrow viewports and touch-enabled laptops; interactive targets must meet `WCAG 2.2 AA` target size rules.
- **Assistive input:** Semantic landmarks, accessible names in both Arabic (`ar`) and English (`en`), logical focus order matching `RTL`/`LTR` reading direction, and `aria-live` announcements for async errors/status updates.
- **Printing/scanning/peripherals:** Standard browser print/export is `Optional` (not required by backend contracts); no barcode scanner or receipt printer integration is evidenced.
- **Camera/location/biometrics/notifications/background tasks:** Not required (`sales_backend` has no WebSocket/SSE `XCON-009` and no media endpoints).
- **Offline/intermittent connectivity:** **Unsupported** (`Assumption` per `DEC-006` / `XCON-008`). On network loss or timeout, the UI must halt mutating retries (`NFR-004`), preserve unsaved form state in memory (local storage pending `DEC-002`), and prompt the user to verify state once reconnected.

## 5. Support policy

- **Minimum viewport/usable area:**
  - Primary desktop target: `>= 1280px` width (full multi-column workspace), supported down to `1024px` without horizontal page overflow.
  - Reflow / accessibility target: Content must remain usable without loss of information or two-dimensional page scrolling down to `320px` CSS width (`WCAG 1.4.10 Reflow`), with horizontal scrolling permitted only inside dense data tables.
- **OS version support policy:** **Windows 10/11, macOS 13+, and modern Linux** (`UX-DEC-013` Approved).
- **Browser support policy:** **Latest 2 major versions of Chrome, Edge, Firefox, and Safari** with full CSS Logical Properties, `Intl`, and Arabic/Bidi rendering (`UX-DEC-013` Approved).
- **Upgrade/deprecation policy:** Rolling support tracking the latest 2 major releases of each approved evergreen browser.
- **Unsupported device/surface behavior:** On narrow viewports (`< 768px`), display an adaptive layout for read/approval tasks; do not block access, but warn if complex multi-line editing is cramped.
- **Support and ownership:** Product & Engineering (`Pending` formal owner assignment).

## 6. Risks, assumptions, and exclusions

| ID | Item | Type/status | Impact | Mitigation / decision owner |
| --- | --- | --- | --- | --- |
| `UX-RISK-010` | OS and browser version matrix (`UX-DEC-013`) | `Closed` (`Approved`) | Resolved by `UX-EVD-014` (`Windows 10/11`, `macOS 13+`, modern Linux; Chrome/Edge/Firefox/Safari latest 2 major) | User / IT |
| `UX-RISK-011` | Offline execution assumed unsupported (`UX-DEC-009` / `DEC-006`) | `Assumption` | If field sales/cashiers need offline mode, web-only architecture would need revision | Confirm `DEC-006` with Product Owner |
| `UX-RISK-012` | `GET /api/v1/products` has no pagination (`GAP-003`) | `Risk` (`Medium`) | Large catalogs could slow browser rendering on low-end desktops | Design client-side virtualized/filtered table + request backend pagination (`GAP-003`) |

## 7. Revisit triggers

Reopen this platform decision if any of the following occur:

1. Product introduces offline-first field sales or physical POS terminal/receipt-printer requirements (`DEC-006`).
2. User research reveals primary usage by warehouse staff on handheld scanners/tablets (`SCR-007`).
3. IT/Security mandates a specific browser or OS version policy.
