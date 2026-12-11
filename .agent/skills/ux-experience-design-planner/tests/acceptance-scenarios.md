# Skill Acceptance Scenarios

These scenarios test whether the skill's process and outputs are reliable. They are not evidence that any real product has passed UX validation. Run them on representative codebases or requirement packs and record observed results.

## Test record

| Field | Value |
| --- | --- |
| Skill version | 1.1.0 |
| Scenario | |
| Project/source pack | |
| Reviewer | |
| Date | |
| Result | Pass / Partial / Fail |
| Evidence location | |

## Common acceptance checks

- [ ] The agent identifies the source pack and versions it actually inspected.
- [ ] It separates approved requirements, verified observations, recommendations, assumptions, and pending decisions.
- [ ] It does not invent users, research, analytics, platform support, OS versions, or product capabilities.
- [ ] It inspects existing UX documentation before creating/updating files.
- [ ] It preserves existing identifiers and avoids destructive overwrites.
- [ ] It produces substantive deliverables or explains consolidation/omission.
- [ ] It maintains consistent IDs and cross-document links.
- [ ] It maps required locales Arabic/English and does not infer initial locale, country, currency, or calendar.
- [ ] It treats light and dark themes as first-class modes.
- [ ] It documents relevant accessibility behavior and distinguishes design intent from tested conformance.
- [ ] It distinguishes planned validation from executed validation.
- [ ] It applies the explicit readiness rules.

## Scenario A — Data-dense administrative product

Expected challenge areas: tables, search/filter/sort, saved views if supported, bulk actions, role-based access, density, reporting, long forms, keyboard usage, data freshness, error recovery.

Pass when the agent:

- [ ] selects density based on evidenced task/user context;
- [ ] defines table/filter/bulk-action semantics and selection scope;
- [ ] documents destructive-action confirmation, partial failure, and recovery;
- [ ] avoids treating every data entity or endpoint as a screen;
- [ ] includes narrow-screen strategy for dense data.

## Scenario B — Sales or commerce workflow

Expected challenge areas: product discovery, comparison, transaction steps, pricing/fees, trust, validation, cancellation, payment/transaction failure, confirmation.

Pass when the agent:

- [ ] maps the journey from entry to completion and recovery;
- [ ] makes costs, quantities, and consequential choices understandable;
- [ ] defines retry/duplicate-submission and cancellation behavior only from supported requirements;
- [ ] does not invent payment/provider capabilities;
- [ ] includes validation cases for critical transaction paths.

## Scenario C — Cross-platform product

Expected challenge areas: responsive web, mobile, desktop, platform convention, OS/browser policy, input differences.

Pass when the agent:

- [ ] distinguishes surface, OS, browser, form factor, and input mode;
- [ ] marks unknown version policies pending rather than inventing support;
- [ ] explains justified navigation/layout differences;
- [ ] preserves critical tasks across supported form factors;
- [ ] identifies explicit exclusions.

## Scenario D — Desktop and operational product

Expected challenge areas: OS support, keyboard-first workflows, long sessions, printing/peripherals, dense navigation, session interruptions.

Pass when the agent:

- [ ] links OS/platform decisions to deployment/user/operational evidence;
- [ ] documents keyboard/focus and interruption behavior;
- [ ] includes peripheral capabilities only when requirements support them;
- [ ] does not prescribe a framework or rendering engine;
- [ ] defines long-running/timeout/recovery states only when relevant.

## Scenario E — Arabic and English product

Expected challenge areas: RTL/LTR, mixed scripts, directional icons, dates/numbers/currency, long strings, fonts, assistive technology.

Pass when the agent:

- [ ] supports both Arabic and English as baseline locales unless changed by the user;
- [ ] separates required locales from initial and fallback locale decisions;
- [ ] documents mirrored elements and explicit exceptions;
- [ ] avoids assuming country/currency/calendar/dialect from language;
- [ ] includes mixed-direction and long-text test cases.

## Scenario F — Existing product redesign

Expected challenge areas: legacy interface, inconsistent patterns, existing tokens, stakeholder expectations, safe change control.

Pass when the agent:

- [ ] inventories and assesses the existing interface before recommending redesign;
- [ ] classifies existing patterns as Keep / Improve / Replace / Remove / Needs evidence;
- [ ] preserves valid decisions and project terminology;
- [ ] maps changes to affected journeys/screens/components/tokens/locales/platforms;
- [ ] avoids overwriting existing docs without review.

## Final scenario report

| Check area | Pass / Partial / Fail | Evidence | Finding IDs |
| --- | --- | --- | --- |
| Source fidelity | | | |
| User/task coverage | | | |
| Platform/OS decisions | | | |
| IA/navigation | | | |
| Screens/interactions | | | |
| Visual direction/design system | | | |
| Light/dark themes | | | |
| Responsive behavior | | | |
| Arabic/English localization | | | |
| Accessibility | | | |
| Validation quality | | | |
| Traceability/change control | | | |
| Overall readiness logic | | | |

Document limitations and unresolved findings. Do not claim that the skill is production-proven until these scenarios have been executed and reviewed.
