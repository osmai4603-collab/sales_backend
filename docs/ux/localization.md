# Localization and Internationalization Specification

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-LOCALIZATION`
- Version / status: `0.2.0` / `Draft` (Phase 10 — Full Template Coverage)
- Last reviewed: `2026-12-11`
- Sources and versions:
  - User decision (`UX-Q-002` / `DEC-004` -> `UX-DEC-007`)
  - [`docs/ui-requirements/06-nfr-priorities-and-gaps.md`](../ui-requirements/06-nfr-priorities-and-gaps.md) (`XCON-005`, `NFR-003`)
  - [`docs/ux/design.md`](design.md) & [`docs/ux/03-information-architecture.md`](03-information-architecture.md) (`v0.2.0`)

## 1. Locale policy

- **Required baseline locales:** Arabic and English (both first-class).
- **Locale identifiers:** `ar` (Arabic, RTL) and `en` (English, LTR).
- **Initial application locale:** `ar` (Arabic) (`UX-DEC-007` Approved).
- **Fallback locale:** `ar` (Arabic) (`UX-DEC-007` Approved).
- **User language selection:** Explicit locale switcher (`العربية` / `English`) in `UX-SCR-001` top utility bar.
- **Persistence and synchronization behavior:** Persist selected locale in browser storage per user session (`Recommendation`); never infer initial locale from IP, geolocation, or browser headers.
- **Locale policy status/owner:** `Approved` (`UX-DEC-007`) — User / Product.

## 2. Directionality and layout behavior

| Screen/component | Arabic direction | English direction | Mirrored elements | Non-mirrored exceptions | Validation notes |
| --- | --- | --- | --- | --- | --- |
| `UX-SCR-001` (`UX-CMP-001` Shell & Sidebar) | `RTL` (`dir="rtl"`) | `LTR` (`dir="ltr"`) | Sidebar position (`inline-start`), collapse chevrons, utility bar order | User avatar, search magnifier, theme icon | Logical CSS properties only |
| `UX-SCR-003`, `006`, `010` (`UX-CMP-003` Tables) | `RTL` column order | `LTR` column order | Column reading order, sort arrows, pagination chevrons | Numeric/monetary cell alignment (`dir="ltr"` `tabular-nums`) | Check horizontal scroll direction in RTL |
| `UX-SCR-004`..`009` (`UX-CMP-004` Monetary Input) | `RTL` label + `LTR` input | `LTR` label + `LTR` input | Label placement (`inline-start`) | Digits, decimal separator, minus sign, ISO currency code | Wrap numbers in `<bdi>` / `dir="ltr"` |
| `UX-SCR-011` (Return Stepper) | `RTL` step progression | `LTR` step progression | Step connectors & directional arrows | Checkmarks, warning triangles, lock icons | Verify step labels wrap cleanly |

## 3. Text and typography resilience

- **Text expansion/wrapping:** Allow `+30%`–`+40%` width headroom on buttons, tabs, and badges between `ar` and `en`; forbid fixed-width pills that clip translated labels.
- **Truncation policy:** Never truncate financial totals, `order_status`, or SoD error explanations; use multi-line wrapping or expandable tooltips only for long UUIDs/notes.
- **Minimum container behavior:** Buttons and badges expand with content up to container max-width.
- **Line height and Arabic shaping:** Body `line-height >= 1.5` (`design.md` §2.2) to prevent Arabic ascender/descender clipping.
- **Mixed-script handling:** Isolate embedded English/technical tokens inside Arabic prose using `<bdi>`.
- **Embedded identifiers/codes/URLs/phone numbers:** UUIDs, `SKU`, `CustomerCode`, `QuotationNumber`, `order_number`, `invoice_number`, `correlation_id`, and phone numbers always render `dir="ltr"`.
- **Font fallback and glyph coverage:** System Arabic / `IBM Plex Sans Arabic` / `Noto Sans Arabic` + System Sans / `Inter` (`Recommendation`, licensing check `Pending`).

## 4. Locale-dependent formats

| Data type | Arabic locale rule | English locale rule | Market/user setting dependency | Source/decision status |
| --- | --- | --- | --- | --- |
| **Calendar** | Gregorian (`التقويم الميلادي`) | Gregorian | Explicit decision (`UX-DEC-007`) | `Approved` |
| **Date format** | `YYYY-MM-DD` (Gregorian) | `YYYY-MM-DD` (Gregorian) | Matches backend `CTR-*` contracts | `Approved` |
| **Timezone** | `Asia/Aden` (`UTC+03:00`) | `Asia/Aden` (`UTC+03:00`) | Yemen region policy (`UX-DEC-007`); fixed display timezone (no user toggle required) | `Approved` |
| **Numbers & currency** | Western Arabic digits (`0-9`), `tabular-nums`, `CurrencyPlaces` (`3`/`0`/`2`) | Western Arabic digits (`0-9`), `tabular-nums`, `CurrencyPlaces` (`3`/`0`/`2`) | Backend `NFR-003` precision | `Recommendation` (digits) / `Verified` (`CurrencyPlaces`) |
| **Pluralization** | Arabic CLDR 6-form plural rules | English 2-form (`one`/`other`) | Standard `Intl.PluralRules` | `Recommendation` |

## 5. Terminology and translation governance

| Term ID | Arabic term | English term | Definition/context | Avoid/ambiguous alternatives | Owner/status |
| --- | --- | --- | --- | --- | --- |
| `UX-TRM-001` | أمر بيع | Sales Order | Commercial order (`DOM-006`) | "طلب" alone | Product / UX (`Recommendation`) |
| `UX-TRM-002` | عرض سعر | Quotation | Time-bound price offer (`DOM-004`) | "تسعيرة" | Product / UX (`Recommendation`) |
| `UX-TRM-003` | مُرحّل تجاريًا | Commercially Posted | `COMMERCIAL_POSTED` before accounting sync | "مُرحّل محاسبيًا" | Product / UX (`Recommendation`) |
| `UX-TRM-004` | إشعار دائن / إشعار مدين | Credit Note / Debit Note | Post-invoice adjustments | "خصم" | Product / UX (`Recommendation`) |
| `UX-TRM-005` | فصل المهام (SoD) | Segregation of Duties | Approver != creator/requester | "عدم صلاحية" | Product / UX (`Recommendation`) |

- **Translation owner & review:** `Pending` assignment (Product + Domain reviewer).
- **Untranslated-content policy:** Fall back to `ar` (`UX-DEC-007`); never expose raw i18n keys (e.g., `orders.status.pending`) in UI.

## 6. Locale QA matrix

| Case ID | Screen/component | Arabic/RTL check | English/LTR check | Long/mixed text | Formats | Assistive technology | Theme/platform | Expected result | Status |
|---|---|---|---|---|---|---|---|---|---|
| `UX-VAL-008` | `UX-SCR-001`..`011` | `dir="rtl"`, mirrored sidebar/chevrons | `dir="ltr"`, standard layout | Arabic + UUID/SKU/`correlation_id` in `<bdi>` | `YYYY-MM-DD`, `Asia/Aden`, `CurrencyPlaces` | Screen reader announces `lang="ar"`/`"en"` | Light & Dark / Desktop & Adaptive | Zero clipping, zero Bidi corruption | `Planned` |

## 7. Risks and pending decisions

| ID | Question/risk | Impact | Required decision/evidence | Owner/status |
|---|---|---|---|---|
| `UX-RISK-013` | Formal translation reviewer & glossary sign-off unassigned | Inconsistent Arabic/English domain terms across screens | Assign translation owner and approve `UX-TRM-001..005` | Product (`Pending`) |
