# Localization and Internationalization Specification

## Document control

- Product/project:
- Artifact ID: `UX-DOC-LOCALIZATION`
- Version / status:
- Sources and versions:

## 1. Locale policy

- Required baseline locales: Arabic and English (unless scope is explicitly changed)
- Locale identifiers:
- Initial application locale:
- Fallback locale:
- User language selection:
- Persistence and synchronization behavior:
- Locale policy status/owner:

Do not infer the initial or legal locale solely from language, location, currency, or user identity.

## 2. Directionality and layout behavior

| Screen/component | Arabic direction | English direction | Mirrored elements | Non-mirrored exceptions | Validation notes |
|---|---|---|---|---|---|

## 3. Text and typography resilience

- Text expansion/wrapping:
- Truncation policy:
- Minimum container behavior:
- Line height and Arabic shaping:
- Mixed-script handling:
- Embedded identifiers/codes/URLs/phone numbers:
- Font fallback and glyph coverage:

## 4. Locale-dependent formats

| Data type | Arabic locale rule | English locale rule | Market/user setting dependency | Source/decision status |
|---|---|---|---|---|

Include dates, times, numbers, currency, units, calendars, week start, pluralization, and names only as relevant. Keep currency, country, and calendar decisions explicit and evidence-based.

## 5. Terminology and translation governance

| Term ID | Arabic term | English term | Definition/context | Avoid/ambiguous alternatives | Owner/status |
|---|---|---|---|---|---|

- Translation owner:
- Review/approval process:
- Untranslated-content policy:
- User-generated content behavior:
- Translation update/version process:

## 6. Locale QA matrix

| Case ID | Screen/component | Arabic/RTL check | English/LTR check | Long/mixed text | Formats | Assistive technology | Theme/platform | Expected result | Status |
|---|---|---|---|---|---|---|---|---|---|

## 7. Risks and pending decisions

| ID | Question/risk | Impact | Required decision/evidence | Owner/status |
|---|---|---|---|---|
