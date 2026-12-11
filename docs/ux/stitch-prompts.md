# Google Stitch Prompt Pack & Flutter/Dart Handoff (`REL-001`)

## Document control

- Product/project: `sales_backend` — Order-to-Cash Modular Monolith
- Artifact ID: `UX-DOC-STITCH-PROMPTS`
- Version / status: `0.1.0` / `Draft` (Ready for `REL-001` UI generation)
- Last reviewed: `2026-12-11`
- Sources:
  - [`docs/ux/00-overview.md`](00-overview.md) (`REL-001` = `Ready`: `UX-SCR-001`, `003` Read, `004`, `010`)
  - [`docs/ux/05-screen-specifications.md`](05-screen-specifications.md)
  - [`docs/ux/design.md`](design.md) (`UX-DEC-014`, `UX-VAL-011` Verified Light/Dark tokens)
  - [`docs/ux/localization.md`](localization.md) (§5.2 `REL-001` bilingual copy)

> [!NOTE]
> Use **Step 1 (Design System Seed)** first in Google Stitch so all generated screens share identical colors, typography, RTL layout, and enterprise restraint, then paste **Prompts 2–6** one by one before exporting to **Flutter / Dart**.

---

## 1. Design System Seed Prompt (Paste First in Google Stitch)

```text
Design an enterprise Order-to-Cash web application UI in Arabic (RTL, right-to-left) as the default language, with clean, restrained operational aesthetics (high-legibility neutral surfaces, crisp 1px borders, no decorative gradients, no glassmorphism).

Use this exact verified color system (WCAG 2.2 AA):
Light Mode (default preview):
- App canvas background: #F6F8FA
- Card / table / drawer surface: #FFFFFF
- Table header / subtle zebra surface: #EEF2F6
- Decorative divider / table gridline: #D0D7DE (1px)
- Interactive input / button / select border: #858E98 (1px, >= 3:1 contrast)
- Primary text & financial numbers: #1F2328
- Secondary labels & metadata: #57606A
- Primary CTA button: #0969DA with #FFFFFF text
- Focus ring: #0550AE
- Status badges (always icon + text, pill radius 9999px):
  - Success: bg #DAFBE1, text #116329
  - Warning: bg #FFF8C5, text #7D4E00
  - Danger: bg #FFEBE9, text #A40E26
  - Info: bg #DDF4FF, text #0550AE

Dark Mode (independent first-class theme):
- App canvas background: #0D1117
- Card / table / drawer surface: #161B22
- Subtle surface: #1F2630
- Decorative divider: #30363D
- Interactive control border: #6E7681
- Primary text: #F0F6FC, Secondary text: #9198A1
- Primary CTA button: #4493F8 with #0D1117 text
- Status badges: Success (#122B1A / #56D364), Warning (#2B210B / #E3B341), Danger (#331418 / #FF7B72), Info (#12263A / #79C0FF)

Typography & Layout Rules:
- Font: IBM Plex Sans Arabic (body 14px, line-height 1.5, titles 24px semibold, section headers 18px semibold, labels 13px medium).
- All monetary figures, quantities, SKUs, UUIDs, correlation IDs, and Gregorian dates (YYYY-MM-DD) use tabular monospace numerals and LTR alignment even inside RTL layout.
- Spacing scale: 4px base (8, 12, 16, 24px), 6px border radius on cards/inputs/buttons, max workspace width 1440px.
- Target desktop web (1440x900) and responsive tablet/narrow viewports.
```

---

## 2. Screen Prompts (`REL-001` — Copy-Ready)

### Prompt 1 — `UX-SCR-001` App Shell + `UX-SCR-010` Sales Summary Tab (Default Landing)

```text
Create the main desktop screen (1440x900, Arabic RTL) combining the global App Shell and the default Reports & Operations screen:

1. Global App Shell:
- Fixed top utility bar (56px height, #FFFFFF surface, 1px #D0D7DE bottom border):
  - Right (start in RTL): App title "نظام المبيعات والتدفق النقدي" + scope badge "المستأجر: tenant-01 · الشركة: comp-ye-01" (IDs in LTR).
  - Left (end in RTL): Language switcher pill ("العربية | English"), Light/Dark theme toggle icon button, and user menu avatar ("مدير المبيعات").
- Collapsible right-side navigation sidebar (250px width):
  - Active item: "التقارير والعمليات" (Reports & Operations)
  - Active item: "كتالوج المنتجات" (Product Catalog)
  - Active item: "محاكي التسعير" (Pricing Simulator)
  - Secondary section header "العمليات التجارية" with active items: العملاء، عروض الأسعار، أوامر البيع، التسليمات، الفواتير، المدفوعات، المرتجعات.

2. Main Content Canvas (max-width 1440px, padding 24px):
- Page header: "تقارير العمليات وأعمار الديون" with secondary button "تحديث يدوي" (Refresh icon + text).
- Persistent Info Banner (#DDF4FF bg, #0550AE text, info icon): "تعتمد أرقام التقارير على إسقاطات شبه آنية وقد تتأخر لحظيًا عن آخر عملية."
- 3-Tab bar:
  - Active tab: "ملخص المبيعات"
  - Inactive tabs: "متأخرات التسليم", "أعمار الديون التجارية"
- Filter bar: Date range inputs (Gregorian YYYY-MM-DD, LTR) labeled "من تاريخ" (2026-12-01) and "إلى تاريخ" (2026-12-11) with #858E98 borders + Primary CTA button "تطبيق التصفية" (#0969DA).
- 4 KPI summary cards in a single row: إجمالي المبيعات، عدد الأوامر المؤكدة، إجمالي الفواتير، إجمالي التحصيلات (all numbers in LTR tabular-nums with currency code YER/SAR).
- Compact financial data table below showing daily/period breakdown with right-aligned Arabic headers and LTR numeric cells.
```

### Prompt 2 — `UX-SCR-010` Commercial Aging Tab (Paginated Table View)

```text
Design the "أعمار الديون التجارية" (Commercial Aging) tab state of the Reports & Operations screen inside the same Arabic RTL App Shell (1440x900):
- Keep the top utility bar, sidebar ("التقارير والعمليات" active), page title, "تحديث يدوي" button, and the NFR-005 info banner.
- Active tab: "أعمار الديون التجارية".
- No date range filter; instead show a compact table toolbar with page size selector ("عرض: 20 سجل" — max 200) and total count metadata ("إجمالي السجلات: 142").
- Compact data table (36px row height, #EEF2F6 header, #D0D7DE gridlines) with columns (RTL order):
  1. رمز العميل (LTR, e.g. CUST-1042)
  2. اسم العميل
  3. الرصيد المفتوح (tabular-nums LTR)
  4. 0–30 يوم (tabular-nums LTR)
  5. 31–60 يوم (tabular-nums LTR)
  6. 61–90 يوم (tabular-nums LTR)
  7. +90 يوم (highlighted with Danger/Warning badge if > 0)
- Bottom pagination bar with mirrored RTL prev/next chevrons, page indicator "صفحة 1 من 8", and page-size dropdown (20, 50, 100, 200).
```

### Prompt 3 — `UX-SCR-003` Product Catalog (Read Mode + Detail Side Panel)

```text
Design the "كتالوج المنتجات" (Product Catalog) screen inside the same Arabic RTL App Shell (1440x900):
- Sidebar active item: "كتالوج المنتجات".
- Page header: "كتالوج المنتجات" on the start side, and a disabled/info-badged secondary button or subtle notice noting product creation is pending UOM reference endpoint (GAP-002).
- Filter toolbar:
  - Search input (#858E98 border) with placeholder "ابحث بالرمز (SKU) أو اسم المنتج..."
  - Dropdown filter "نوع الصنف" (الكل / منتج مخزني / خدمة)
  - Density toggle ("مضغوط" / "قياسي")
- Split workspace (8-col table + 4-col detail side panel on desktop >= 1024px):
  - Left/Start 8-col Catalog Table (virtualized list appearance, compact 36px rows):
    Columns: رمز المنتج SKU (LTR), اسم المنتج, نوع الصنف, رمز الضريبة (LTR), قابل للبيع (Success pill "نعم" / Neutral pill "لا"). Show one row selected.
  - End 4-col Detail Side Panel (#FFFFFF card, 1px #D0D7DE border):
    - Title: Selected product name + SKU in LTR monospace.
    - Metadata rows: معرف الصنف (ItemRef UUID in LTR), وحدة القياس الأساسية (BaseUOMID in LTR), رمز الضريبة, الحالة الضريبية.
    - Primary CTA button at bottom of panel: "فتح في محاكي التسعير" (#0969DA).
- Also show a small inset state note or variant for empty/no-results: "لا توجد منتجات مطابقة للتصفية الحالية." + "إعادة ضبط الفلاتر".
```

### Prompt 4 — `UX-SCR-004` Pricing Simulator (Editable Grid + Sticky Summary + Approval Warning)

```text
Design the "محاكي التسعير" (Pricing Simulator) screen inside the same Arabic RTL App Shell (1440x900):
- Sidebar active item: "محاكي التسعير".
- Page header: "محاكي التسعير" + secondary button "إعادة ضبط" (Reset).
- 2-column desktop layout (8-col editable line grid + 4-col sticky summary card):
  - Main 8-col region:
    - Customer/Currency context bar: العملة (e.g. YER / SAR), خصم المستند (%) with #858E98 border.
    - Editable Pricing Lines Grid:
      Columns: الصنف (SKU + Name), الكمية (LTR), سعر الوحدة (LTR tabular-nums), خصم السطر (LTR), الضريبة (LTR), إجمالي السطر (LTR bold), زر حذف.
      Include 3 realistic rows and a secondary button below the grid: "+ إضافة سطر" (Add Line).
    - Action bar below grid: Primary CTA "احتساب السعر" (#0969DA).
  - Sticky 4-col Summary Card (#FFFFFF, 1px #D0D7DE border):
    - Header: "ملخص التسعير"
    - Prominent Warning Badge at top of card (#FFF8C5 bg, #7D4E00 text, warning triangle icon): "يتطلب اعتماد المدير للخصم"
    - Key-value breakdown rows (Arabic label on start, LTR tabular-nums on end):
      - المجموع الفرعي: 125,000.000 YER
      - خصم السطور: -5,000.000 YER
      - خصم المستند: -2,500.000 YER
      - إجمالي الضريبة: 5,875.000 YER
      - Divider (1px #D0D7DE)
      - الإجمالي النهائي (18px bold): 123,375.000 YER
```

### Prompt 5 — `UX-SCR-001` Error & Session Re-Auth States (Overlay & Banner Kit)

```text
Design the global error and session-recovery UI states overlaid on the Arabic RTL App Shell:
1. Centered Modal Dialog (401 Session Expired):
- Backdrop dim, white card (#FFFFFF, 6px radius, subtle shadow, max-width 440px).
- Warning/Lock icon + Title: "انتهت صلاحية الجلسة"
- Body text: "انتهت صلاحية الجلسة. تم حفظ بياناتك مؤقتًا؛ يُرجى إعادة المصادقة للمتابعة."
- Primary CTA (#0969DA): "إعادة المصادقة"
2. Page-Level Alert Banner (403 / 5xx Error, placed below top utility bar):
- Danger surface (#FFEBE9 bg, #A40E26 text, 1px border, alert icon):
- Text: "ليس لديك صلاحية لتنفيذ هذا الإجراء. رمز التتبع: corr-9f8a7b6c-1234" (correlation_id in LTR `<bdi>`).
- Inline action buttons: "نسخ رمز التتبع" (Copy Correlation ID) and Dismiss (X).
```

### Prompt 6 — `UX-SCR-010` Fulfillment Backlog Tab (`REL-001` — `Ready`)

```text
Design the "متأخرات التسليم" (Fulfillment Backlog) tab state of the Reports & Operations screen inside the Arabic RTL App Shell (1440x900):
- Keep the top bar, sidebar ("التقارير والعمليات" active), "تحديث يدوي" button, and NFR-005 info banner.
- Active tab: "متأخرات التسليم".
- No date range filter and no pagination controls (matches backend endpoint contract).
- Compact data table (36px rows, #EEF2F6 header, #D0D7DE gridlines) with columns (RTL order):
  1. رقم أمر البيع (LTR, e.g. SO-2026-00184)
  2. العميل
  3. تاريخ الأمر (YYYY-MM-DD, LTR)
  4. الكمية المطلوبة (tabular-nums LTR)
  5. الكمية المُسلّمة (tabular-nums LTR)
  6. الكمية المتبقية (tabular-nums LTR, bold)
  7. حالة التسليم (Warning/Info pill badge)
```

---

## 2.1 Remaining Screen Prompts (`REL-002` & `REL-003` — `Ready with conditions` after `P1`–`P4`)

> [!NOTE]
> Backend remediation `P1`–`P4` is **verified complete** ([`ARD-P4-01`](../ard/ARD-P4-01.md), [`ARD-P4-02`](../ard/ARD-P4-02.md)): `GAP-001`, `GAP-002`, `GAP-005`, `GAP-008`, `GAP-009`, and `GAP-015` are **Closed**. `REL-002` and `REL-003` are now **`Ready with conditions`** (remaining items outside `P1`–`P4`: `GAP-004` PascalCase DTO adapter, `GAP-007`, `GAP-010`, `GAP-011`..`GAP-014`).

### Prompt 7 — `UX-SCR-002` Customers List, Profile & Onboarding Drawer (`REL-002`)

```text
Design the "العملاء" (Customers) screen in Arabic RTL (1440x900) inside the same App Shell:
- Page header: "إدارة العملاء" + Primary CTA (#0969DA) "إنشاء عميل جديد".
- Filter toolbar: Search input "ابحث برمز العميل أو الاسم..." + Status dropdown ("الكل", "نشط", "موقوف", "محظور").
- Split view or list + drawer:
  - Paginated Customer Table (page_size 20):
    Columns (RTL): رمز العميل (LTR), اسم العميل, العملة الافتراضية (YER/SAR), أيام السداد, الحالة (Success "نشط" / Warning "موقوف" / Danger "محظور"), تاريخ الإنشاء (YYYY-MM-DD), إجراء ("عرض").
  - Selected Customer Profile Card (2-column summary + Addresses list noting IsBillingDefault badge).
  - Danger button in profile header: "تغيير الحالة" (opens confirmation modal warning that Suspended/Blocked stops new sales).
- Slide-over Create Customer Drawer (width 480px):
  Fields: رمز العميل (LTR), الاسم, العملة الافتراضية, أيام السداد, العنوان (مع مربع اختيار "عنوان فوترة افتراضي"), زر "حفظ العميل" (#0969DA).
```

### Prompt 8 — `UX-SCR-003` Create Product Drawer (`GAP-002` Target)

```text
Design the slide-over "إنشاء منتج جديد" (Create Product) drawer (width 480px) overlaid on the Arabic RTL Product Catalog screen:
- Header: "إضافة منتج جديد" + Close (X).
- Form fields (#858E98 borders, 1px, 6px radius):
  - رمز المنتج (SKU, LTR monospace)
  - اسم المنتج
  - نوع الصنف (Dropdown: مخزني / خدمة)
  - وحدة القياس الأساسية (Dropdown populated from GET /api/v1/uoms, e.g. PCS / BOX / KG)
  - مربع اختيار: "قابل للبيع" (IsSellable)
  - رمز الضريبة (TaxCode, required warning helper if IsSellable is checked)
- Footer: Secondary "إلغاء" + Primary CTA "حفظ المنتج" (#0969DA).
```

### Prompt 9 — `UX-SCR-005` Quotation Workspace (`REL-002`)

```text
Design the "عروض الأسعار" (Quotations) screen in Arabic RTL (1440x900) inside the App Shell:
- Page header: "عروض الأسعار" + Primary CTA "عرض سعر جديد".
- Filter bar: Search "رقم عرض السعر" + Customer filter + Status ("الكل", "مسودة", "مؤكد", "منتهي الصلاحية").
- Quotations List Table: رقم العرض (LTR), العميل, تاريخ الإصدار (YYYY-MM-DD), صالح حتى (YYYY-MM-DD), الإجمالي (tabular-nums LTR), الحالة (pill badge).
- Workspace Detail View (2-column form/lines + sticky total):
  - Info notice banner (#DDF4FF): "إجراءات الإرسال والإلغاء والتحويل إلى أمر بيع غير متاحة في هذا الإصدار (GAP-014)."
  - Header fields: رقم العرض, العميل, تاريخ الإصدار, تاريخ الانتهاء (ValidUntil >= IssueDate).
  - Lines table + sticky Total card + Primary CTA "تأكيد عرض السعر" (disabled with Danger/Warning note if Expired 409).
```

### Prompt 10 — `UX-SCR-006` Sales Order & Approval Workspace (`REL-002`)

```text
Design the "أوامر البيع والاعتمادات" (Sales Orders & Approvals) screen in Arabic RTL (1440x900) inside the App Shell:
- Top Orders List View (paginated):
  Columns: رقم الأمر (LTR), العميل, حالة الأمر, حالة التسليم, حالة الفوترة, حالة الدفع, الإجمالي (tabular-nums LTR), تاريخ الإنشاء.
- Order Workspace Detail View:
  - 4-Dimension Status Strip at top (each with icon + text pill):
    1. حالة الأمر: بانتظار الاعتماد (Pending) / مؤكد (Confirmed) / ملغي (Cancelled)
    2. حالة التسليم: لم يبدأ / جزئي / مكتمل
    3. حالة الفوترة: غير مفوتر / جزئي / مفوتر بالكامل
    4. حالة الدفع: غير مدفوع / جزئي / مدفوع
  - Alert Banner placeholder for 409 Credit Blocked: "تعذر المتابعة: العميل محظور ائتمانيًا أو تجاوز الحد الائتماني المسموح."
  - Main 8-col Order Lines Table + Approvals Panel (DISCOUNT / CREDIT approvals list).
  - Sticky Action Bar:
    - "تأكيد الأمر" (Primary #0969DA, locks snapshot)
    - "اعتماد الأمر" (Secondary, shown disabled with lock icon + SoD tooltip: "لا يمكن اعتماد هذا المستند لأنك منشئه/طالبه (قاعدة فصل المهام)")
    - "إلغاء الأمر" (Danger outlined button opening irreversible Cancel confirmation modal).
```

### Prompt 11 — `UX-SCR-007` Delivery Recording (`REL-002`)

```text
Design the "تسجيل التسليمات" (Delivery Recording) screen in Arabic RTL (1440x900) inside the App Shell:
- Top Deliveries List View: رقم التسليم (LTR), رقم أمر البيع (LTR), تاريخ التسليم (YYYY-MM-DD), عدد السطور, الحالة.
- Record Delivery Workspace:
  - Order context header: رقم أمر البيع المؤكد, العميل, تاريخ التسليم.
  - Warning banner (#FFF8C5 bg, #7D4E00 text): "تنبيه: سجل التسليم غير قابل للتعديل أو الحذف بعد الحفظ."
  - Compact Delivery Lines Grid:
    Columns (RTL): الصنف (SKU + Name), الكمية المطلوبة (LTR), المُسلّم سابقًا (LTR), المتبقي (LTR), الكمية المُسلّمة الآن (numeric input LTR, validated <= Remaining).
  - Primary CTA: "تسجيل التسليم" (opens irreversible Confirmation Modal with "تأكيد التسليم النهائي" / "إلغاء").
```

### Prompt 12 — `UX-SCR-008` Invoicing & Credit/Debit Notes (`REL-003`)

```text
Design the "الفواتير وإشعارات التسوية" (Invoicing & Adjustment Notes) screen in Arabic RTL (1440x900) inside the App Shell:
- Top Invoices List View: رقم الفاتورة (LTR), رقم الأمر (LTR), الحالة التجارية (DRAFT / COMMERCIAL_POSTED), الحالة المحاسبية (PENDING / POSTED / RECONCILIATION_REQUIRED), الإجمالي (tabular-nums LTR), تاريخ الإصدار.
- Invoice Detail Workspace:
  - Dual Status Header showing clearly separated badges:
    - الحالة التجارية: "مُرحّل تجاريًا" (Success) or "مسودة" (Warning)
    - الحالة المحاسبية: "قيد الترحيل المحاسبي" (Info) / "يتطلب تسوية" (Danger)
  - 2 Tabs: "تفاصيل الفاتورة" | "الإشعارات الدائنة والمدينة"
  - Actions: "اعتماد وترحيل تجاري" (disabled with SoD explanation if CreatedBy == current user), "إصدار إشعار دائن" (Credit Note), "إصدار إشعار مدين" (Debit Note).
```

### Prompt 13 — `UX-SCR-009` Payments, Allocation Dialog & Refunds (`REL-003`)

```text
Design the "المدفوعات والتخصيص والاسترداد" (Payments, Allocation & Refunds) screen in Arabic RTL (1440x900) inside the App Shell:
- Top Payments List Table: مرجع الدفعة (LTR), العميل, النوع (دفعة / دفعة مقدمة), المبلغ (tabular-nums LTR), الرصيد غير المخصّص (tabular-nums LTR), تاريخ الاستلام.
- 3 Tabs in Workspace: "تسجيل دفعة / مقدمة" | "تخصيص على الفواتير" | "إصدار استرداد"
- Include the "تخصيص على الفواتير" (AllocatePayment) Dialog/View:
  - Payment summary header: المبلغ الكلي، العملة، الرصيد المتاح للتخصيص (tabular-nums LTR).
  - Open Invoices selection table: رقم الفاتورة (LTR), الحالة (مُرحّل تجاريًا), الرصيد المفتوح (LTR), مبلغ التخصيص (editable numeric input LTR, validated <= open balance and sum <= unallocated balance).
  - Footer: Secondary "إلغاء" + Primary CTA "تأكيد التخصيص" (#0969DA).
```

### Prompt 14 — `UX-SCR-011` Sales Returns Lifecycle & Reject Modal (`REL-003`)

```text
Design the "مرتجعات المبيعات" (Sales Returns Lifecycle) screen in Arabic RTL (1440x900) inside the App Shell:
- Top Returns List Table: رقم المرتجع (LTR), رقم الفاتورة (LTR), الحالة, رقم الإشعار الدائن (LTR), تاريخ الإنشاء.
- Return Lifecycle Detail View:
  - Horizontal 4-Step RTL Stepper at top (right-to-left progression):
    1. تم الطلب (Requested) -> 2. معتمد (Approved) -> 3. تم الفحص (Inspected) -> 4. مكتمل (Completed)
  - Info note on Step 4: "إكمال المرتجع يُصدر إشعارًا دائنًا تلقائيًا."
  - Return Lines Table: الصنف، الكمية المرتجعة، سبب الإرجاع، حالة الفحص.
  - Action Bar: Primary CTA for next step ("اعتماد" / "تأكيد الفحص" / "إكمال المرتجع") + Danger outlined button "رفض المرتجع".
- Overlay Confirmation Modal ("رفض المرتجع" — RejectReturn):
  - Danger warning icon + Title: "تأكيد رفض المرتجع"
  - Textarea: "سبب الرفض (حد أقصى 500 حرف)" with live character counter (0/500).
  - Footer: "إلغاء" + Danger CTA (#A40E26) "تأكيد الرفض".
```

---

## 3. Post-Export Checklist: Converting Google Stitch Output to Production Flutter / Dart

After generating the screens in Google Stitch and exporting them to **Flutter / Dart**, apply these mandatory engineering adjustments before connecting to `sales_backend`:

1. **RTL/LTR & Localization (`UX-DEC-007`):**
   - Configure `MaterialApp` with `localizationsDelegates` (`GlobalMaterialLocalizations`, `GlobalWidgetsLocalizations`, `GlobalCupertinoLocalizations`), `supportedLocales: [Locale('ar'), Locale('en')]`, and initial `locale: Locale('ar')`.
   - Wrap all UUIDs, `SKU`, `YYYY-MM-DD` dates, `correlation_id`, and monetary amounts in `Directionality(textDirection: TextDirection.ltr, child: Text(..., style: TextStyle(fontFeatures: [FontFeature.tabularFigures()])))`.
2. **Design Tokens & Contrast (`design.md`):**
   - Map `Light` and `Dark` hex values from `design.md` §2.1 into `ThemeData.light()` and `ThemeData.dark()` (`ColorScheme` + `InputDecorationTheme` using `color.border.control` `#858E98` / `#6E7681` for input borders).
3. **Financial Precision (`NFR-003`):**
   - **Never** parse or serialize prices/totals/quantities using `double` in Dart. Keep monetary fields as `String` (or `Decimal` via `package:decimal`) formatted strictly to `CurrencyPlaces` (`3` for YER/KWD/BHD/OMR, `0` for JPY, `2` default).
4. **API Client & Known Backend Quirks (`REL-001`):**
   - Read `UX-SCR-003` (`GET /api/v1/products`) and `UX-SCR-004` (`POST /api/v1/pricing/quotes`) responses through a typed DTO adapter supporting `PascalCase` field names (`GAP-004`).
   - Use `ListView.builder` / `SliverList` virtualization for `GET /api/v1/products` (`GAP-003`).
   - Implement an HTTP interceptor for `401` (pause queue, open OIDC/IdP modal, keep form controllers in memory only per `UX-DEC-005`) and `403`/`5xx` (surface `correlation_id` banner `UX-CMP-006`).
   - Disable automatic retries on `POST` timeouts (`NFR-004`).
