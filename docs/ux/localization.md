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

### 5.1 Critical UI Copy & Error Message Glossary (`ar` / `en`)

| Message Key / Trigger | Arabic (`ar`, Initial/Fallback) | English (`en`) | Placeholder / Bidi Rules |
|---|---|---|---|
| `err.401.session_expired` | انتهت صلاحية الجلسة. تم حفظ بياناتك مؤقتًا؛ يُرجى إعادة المصادقة للمتابعة. | Your session has expired. Your unsaved input is held in memory; please re-authenticate to continue. | Trigger OIDC/IdP modal (`UX-DEC-004`, `UX-DEC-005`). |
| `err.403.forbidden` | ليس لديك صلاحية لتنفيذ هذا الإجراء. رمز التتبع: `<bdi dir="ltr">{correlation_id}</bdi>` | You do not have permission to perform this action. Correlation ID: `{correlation_id}` | Include copy button (`NFR-002`). |
| `err.403.sod_blocked` | لا يمكن اعتماد هذا المستند لأنك منشئه/طالبه (قاعدة فصل المهام). | You cannot approve this document because you created or requested it (Segregation of Duties). | Show on disabled `Approve` button (`UX-PRIN-003`). |
| `err.409.credit_blocked` | تعذر المتابعة: العميل محظور ائتمانيًا أو تجاوز الحد الائتماني المسموح. | Cannot proceed: customer is credit-blocked or exceeds the allowed credit limit. | Link to order/customer context (`SCR-006`). |
| `err.409.version_conflict` | تم تعديل هذا السجل من مستخدم آخر. يُرجى تحديث البيانات والمحاولة مرة أخرى. | This record was updated by another user. Please reload the latest data and try again. | Offer one-click Reload (`SCR-006`). |
| `err.409.quotation_expired` | انتهت صلاحية عرض السعر ولا يمكن تأكيده. | This quotation has expired and can no longer be confirmed. | Disable `Confirm` (`SCR-005`). |
| `err.timeout.no_auto_retry` (`NFR-004`) | انتهت مهلة الاتصال قبل تأكيد النتيجة. لمنع التكرار المالي، لم تتم إعادة الإرسال تلقائيًا؛ تحقق من حالة السجل أولًا. | Connection timed out before confirmation. To prevent duplicate financial records, no automatic retry was sent; please verify record status first. | Mandatory on `SCR-002`, `006`..`009`, `011`. |
| `info.reports.async_projection` (`NFR-005`) | تعتمد أرقام التقارير على إسقاطات شبه آنية وقد تتأخر لحظيًا عن آخر عملية. | Report figures are sourced from near-real-time projections and may lag briefly behind the latest transaction. | Show with manual Refresh button (`SCR-010`). |
| `info.blocker.allocate_gap009` | تخصيص الدفعات على الفواتير معطّل مؤقتًا لحين تحديث عقد الخادم (`GAP-009`). | Payment allocation to invoices is temporarily unavailable pending backend contract update (`GAP-009`). | `SCR-009` (`UX-CMP-008`). |
| `info.blocker.reject_gap008` | رفض المرتجع معطّل مؤقتًا لحين توحيد صلاحيات الخادم (`GAP-008`). | Return rejection is temporarily unavailable pending backend permission alignment (`GAP-008`). | `SCR-011` (`UX-CMP-008`). |

### 5.2 `REL-001` Screen Copy & Labels Glossary (`UX-SCR-001`, `003`, `004`, `010`)

Ready-to-implement bilingual UI labels for all `REL-001` (`Ready`) screens:

| Screen | Key | Arabic (`ar`, Initial/Fallback) | English (`en`) | Usage / Bidi Note |
|---|---|---|---|---|
| `UX-SCR-001` | `shell.skip_to_content` | التخطي إلى المحتوى الرئيسي | Skip to main content | Keyboard landmark (`WCAG 2.4.1`) |
| `UX-SCR-001` | `shell.scope_badge` | المستأجر: `<bdi dir="ltr">{tenant_id}</bdi>` · الشركة: `<bdi dir="ltr">{company_id}</bdi>` | Tenant: `{tenant_id}` · Company: `{company_id}` | Top utility bar (`UIR-001`) |
| `UX-SCR-001` | `shell.nav.reports` | التقارير والعمليات | Reports & Operations | Default landing (`UX-IA-002`) |
| `UX-SCR-001` | `shell.nav.catalog` | كتالوج المنتجات | Product Catalog | `UX-IA-005` |
| `UX-SCR-001` | `shell.nav.pricing` | محاكي التسعير | Pricing Simulator | `UX-IA-006` |
| `UX-SCR-001` | `shell.action.reauth` | إعادة المصادقة | Re-authenticate | OIDC/IdP modal CTA (`UX-DEC-004`) |
| `UX-SCR-001` | `shell.action.copy_correlation` | نسخ رمز التتبع | Copy Correlation ID | `UX-CMP-006` (`NFR-002`) |
| `UX-SCR-003` | `catalog.title` | كتالوج المنتجات | Product Catalog | Page heading |
| `UX-SCR-003` | `catalog.search_placeholder` | ابحث بالرمز (SKU) أو اسم المنتج... | Search by SKU or product name... | Client-side search (`GAP-003`) |
| `UX-SCR-003` | `catalog.col.sku` | رمز المنتج (`SKU`) | SKU | Cell `dir="ltr"` |
| `UX-SCR-003` | `catalog.col.name` | اسم المنتج | Product Name | Primary column |
| `UX-SCR-003` | `catalog.col.item_type` | نوع الصنف | Item Type | Filterable column |
| `UX-SCR-003` | `catalog.col.tax_code` | رمز الضريبة | Tax Code | Cell `dir="ltr"` |
| `UX-SCR-003` | `catalog.col.sellable` | قابل للبيع | Sellable | Boolean badge (`نعم` / `لا`, `Yes` / `No`) |
| `UX-SCR-003` | `catalog.action.open_simulator` | فتح في محاكي التسعير | Open in Pricing Simulator | Secondary row action (`UX-NAV-005`) |
| `UX-SCR-003` | `catalog.empty.no_results` | لا توجد منتجات مطابقة للتصفية الحالية. | No products match the current filters. | Pair with `إعادة ضبط الفلاتر` / `Reset Filters` |
| `UX-SCR-004` | `pricing.title` | محاكي التسعير | Pricing Simulator | Page heading |
| `UX-SCR-004` | `pricing.action.calculate` | احتساب السعر | Calculate Quote | Primary CTA |
| `UX-SCR-004` | `pricing.action.add_line` | إضافة سطر | Add Line | Line grid action |
| `UX-SCR-004` | `pricing.summary.subtotal` | المجموع الفرعي | Subtotal | `tabular-nums` `dir="ltr"` |
| `UX-SCR-004` | `pricing.summary.line_discount` | خصم السطور | Line Discount Total | `tabular-nums` `dir="ltr"` |
| `UX-SCR-004` | `pricing.summary.doc_discount` | خصم المستند | Document Discount Total | `tabular-nums` `dir="ltr"` |
| `UX-SCR-004` | `pricing.summary.tax_total` | إجمالي الضريبة | Tax Total | `tabular-nums` `dir="ltr"` |
| `UX-SCR-004` | `pricing.summary.total` | الإجمالي النهائي | Total | Sticky summary (`NFR-003`) |
| `UX-SCR-004` | `pricing.badge.approval_required` | يتطلب اعتماد المدير للخصم | Requires Discount Approval | Warning icon + text (`WCAG 1.4.1`) |
| `UX-SCR-010` | `reports.title` | تقارير العمليات وأعمار الديون | Sales Operations & Aging Reports | Page heading |
| `UX-SCR-010` | `reports.tab.sales_summary` | ملخص المبيعات | Sales Summary | Params: `from`, `to` (`YYYY-MM-DD`) |
| `UX-SCR-010` | `reports.tab.backlog` | متأخرات التسليم | Fulfillment Backlog | No query params (`routes.go:499`) |
| `UX-SCR-010` | `reports.tab.aging` | أعمار الديون التجارية | Commercial Aging | Params: `page`, `page_size <= 200` |
| `UX-SCR-010` | `reports.action.refresh` | تحديث يدوي | Manual Refresh | Paired with `NFR-005` banner |
| `UX-SCR-010` | `reports.err.date_range` | تاريخ البداية يجب أن يكون قبل أو مساويًا لتاريخ النهاية. | Start date (`from`) must be on or before end date (`to`). | `from > to` validation |

## 6. Locale QA matrix

| Case ID | Screen/component | Arabic/RTL check | English/LTR check | Long/mixed text | Formats | Assistive technology | Theme/platform | Expected result | Status |
|---|---|---|---|---|---|---|---|---|---|
| `UX-VAL-008` | `UX-SCR-001`..`011` | `dir="rtl"`, mirrored sidebar/chevrons | `dir="ltr"`, standard layout | Arabic + UUID/SKU/`correlation_id` in `<bdi>` | `YYYY-MM-DD`, `Asia/Aden`, `CurrencyPlaces` | Screen reader announces `lang="ar"`/`"en"` | Light & Dark / Desktop & Adaptive | Zero clipping, zero Bidi corruption | `Planned` |

## 7. Risks and pending decisions

| ID | Question/risk | Impact | Required decision/evidence | Owner/status |
|---|---|---|---|---|
| `UX-RISK-013` | Formal translation reviewer & glossary sign-off unassigned | Inconsistent Arabic/English domain terms across screens | Assign translation owner and approve `UX-TRM-001..005` | Product (`Pending`) |
