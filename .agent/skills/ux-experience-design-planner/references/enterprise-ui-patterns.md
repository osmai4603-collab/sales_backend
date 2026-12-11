# Enterprise and Data-Dense UI Patterns

## Purpose

Use this reference when users handle many records, dense forms, operational queues, permissions, reports, or repeated high-volume tasks. Density is a task-fit decision, not a universal preference for compact layouts.

## 1. Choose density by user/task context

| Context | Likely approach | Validate |
| --- | --- | --- |
| Occasional or novice use | Comfortable spacing, visible explanations, progressive disclosure | Learnability and task completion |
| Frequent professional workflows | Standard/compact density with stable layouts and shortcuts where justified | Speed, error rate, discoverability |
| High-volume record review | Compact tables, sticky context, saved filters, batch actions where authorized | Scanability, selection safety, responsive behavior |
| Sensitive/high-consequence actions | Clear context, review, explicit confirmation and recovery | Mis-action prevention and audit expectations |

Do not assume all users prefer the same density. Consider role-based or user-selectable density only when the product can support it consistently.

## 2. Data tables and record lists

Specify:

- row identity and primary information;
- column priority and optional/hidden columns;
- sorting semantics and active sort indication;
- filtering, search, clear-filter, and no-results behavior;
- pagination, cursor/load-more, or virtualization as product behavior (do not prescribe implementation technology);
- selection, select-all scope, and bulk-action consequences;
- row actions vs. detail navigation;
- sticky header/columns when justified;
- column resizing/reordering only when user value outweighs complexity;
- export/print behavior only when supported by requirements;
- loading, stale, empty, partial, error, and permission states;
- keyboard navigation, screen-reader semantics, and narrow-screen alternative.

Never make critical actions available only through hover. Do not rely on color alone to indicate status. Clarify whether selection spans the current page or the full result set.

## 3. Forms and complex data entry

Specify:

- grouping and logical sequence;
- required vs. optional fields;
- defaults and source of defaults;
- inline vs. submit-time validation;
- field-level and summary-level error presentation;
- preservation of input after errors;
- conditional fields and dependency explanations;
- save draft/autosave behavior only when approved;
- review/confirmation for high-impact submissions;
- cancellation and unsaved-change behavior;
- keyboard order, labels, help text, and error associations;
- long-form and mobile behavior.

Avoid multi-column forms when they disrupt reading order, narrow viewports, or RTL. Do not use placeholder text as the only field label.

## 4. Filters and search

Specify filter hierarchy, applied-filter visibility, clear-all behavior, filter persistence, empty/no-results states, search scope, query behavior, and whether filters change the current result set immediately or on explicit apply. Keep applied and pending filter states distinguishable.

## 5. Bulk and destructive operations

Specify eligibility, selection scope, preview/count, confirmation wording, partial success/failure, progress, cancellation limits, undo/compensation if available, and audit/permission constraints. Never imply an operation is reversible when it is not.

## 6. Dashboards and reports

Prioritize decisions over decorative metrics. Define metric meaning, units, period, comparison basis, freshness, filters, drill-down, empty/partial data, chart alternatives, accessible text/table equivalents, and light/dark/RTL behavior. Do not invent KPI definitions or calculations.

## 7. Operational states

For long-running or interrupted tasks, specify progress, queued/running/complete/failed states, retry safety, duplicate prevention, timeout, stale data, and recovery. Do not claim background processing or notifications unless product capabilities support them.
