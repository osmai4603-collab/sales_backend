# Cross-Cutting and Non-Functional Requirements Assessment

## 1. Purpose

This assessment prevents cross-cutting concerns from being reduced to a generic checklist. Each concern must be screened for applicability, grounded in a source or approved decision, translated into a requirement only when justified, and paired with verifiable acceptance evidence.

## 2. Applicability record

Use one record per concern and relevant scope.

| Field | Required content |
|---|---|
| Requirement ID | `NFR-###` if applicable; otherwise screening ID such as `XCON-###` |
| Area | Security, privacy, accessibility, localization, performance, compatibility, operations, etc. |
| Applies? | Yes / No / Unknown |
| Scope | Actors, data, workflows, screens, platforms, regions, integrations |
| Source | Project policy, user decision, approved standard, contract, legislation reviewed by owner, measured baseline, or explicit decision |
| Required behavior | Atomic, observable obligation, or reason for no UI requirement |
| Measure/acceptance | Test or measurable threshold where an authorized source defines one |
| Owner | Product/security/legal/operations owner where known |
| Status | Confirmed / Proposed / Unvalidated / Blocked / Not applicable |
| Evidence | `EVD`/`DEC` references and limitations |

`Unknown` applicability is not equivalent to `No`. Resolve it or retain a visible gap where consequences could be material.

## 3. Screening areas

Screen each area below and include only applicable requirements. Do not claim exhaustive compliance certification through this requirements analysis.

### Security and identity

- Authentication and session expiry/renewal.
- Authorization and resource/tenant isolation.
- Re-authentication for sensitive actions where required by policy.
- Secure handling of secrets, tokens, downloads, exports, and client-visible identifiers.
- Audit evidence and user-visible consequences of permission changes.

### Session and identity lifecycle

- Session active/expiring/expired/renewing/revoked/signed-out states where relevant.
- Approved renewal and re-authentication behavior; do not assume silent renewal.
- Effects of expiry/revocation on unsaved work, drafts, pending commands, and sensitive local data.
- Permission/role changes during an active workflow and the requirement to revalidate before consequential actions.
- Multi-session/device behavior only when specified by policy or implementation evidence.

### Privacy and data governance

- Data minimization and purpose limitation.
- Sensitive-field masking and display/export permissions.
- Consent or notice where required by an approved policy.
- Retention, deletion, correction, and data access workflows where applicable.
- Logging/analytics constraints and exposure through error messages.

### Accessibility and inclusive interaction

- Applicable accessibility standard and target conformance level, if approved.
- Keyboard operation, focus order/visibility, semantic labeling, status announcements, contrast, zoom/reflow, and error identification.
- Assistive technology and input modality expectations where specified.
- Verification method for each applicable obligation: keyboard-only task walkthrough, focus-order and focus-visibility review, semantic/name-role-value inspection, announcement of dynamic status/errors, zoom/reflow checks, and assistive-technology testing where required by the project.
- Automated accessibility checks may identify defects but do not alone prove conformance; pair them with manual and user-context verification appropriate to the approved target.
- Do not claim conformance without a suitable verification activity and evidence. Record the target standard/level only when selected by an authorized project source.

### Localization and regional semantics

- Supported languages and locale-specific terminology.
- Directionality and mixed-direction content where applicable.
- Calendar, date/time, timezone, decimal, grouping, currency, and unit formatting.
- Translation ownership and fallback behavior.
- Do not infer locale or legal jurisdiction solely from a user's location or language.

### Performance and responsiveness

- Approved response-time, rendering, or interaction targets, if available.
- Loading/progress behavior for long-running tasks.
- Data volume, page-size, search, export, and upload constraints.
- Responsive layouts and supported screen/device classes where known.
- Distinguish backend service targets from user-perceived UI targets.
- Do not invent numeric thresholds; record missing target decisions.

### Client data lifecycle and freshness

- Source of truth for displayed and edited data.
- Freshness/version semantics, stale-data detection, refresh behavior, and invalidation triggers.
- Whether local caching or persistence is allowed, for which data classes, and under which security/retention policy.
- Optimistic updates and rollback behavior when an authoritative operation fails.
- Draft persistence and recovery after navigation, reload, crash, session expiry, or connectivity loss.
- Whether a sensitive action requires a fresh server read or version check.
- Avoid prescribing a cache technology or time-to-live unless approved and evidenced.

### Offline behavior and synchronization

- Whether offline use is required or explicitly unsupported.
- Which data may be cached and under what privacy/security constraints.
- Conflict resolution, stale data, retry, queueing, and synchronization status.
- Whether writes can be safely queued or must require connectivity.

### Real-time and event-driven updates

When events, subscriptions, streaming, push, or polling are used, assess:

- Authoritative event source and per-actor/resource authorization.
- Delivery guarantees, ordering, duplicates, delayed events, and sequence/version semantics where documented.
- Gap detection and resynchronization after reconnect or missed updates.
- Whether events carry full state or require a fresh read.
- User-visible degraded/reconnecting/stale state and safe action behavior while out of sync.
- Operational limits and user-facing expectations only when defined by an approved source.

Do not claim real-time guarantees from the mere presence of an event mechanism. Do not mandate a polling interval or transport technology.

### Files, exports, and printing

- File type/size/count limits and scan/processing state.
- Authorization and expiry for file access.
- Export scope, sensitive data, audit, and retention.
- Print or document requirements where supported.

### Audit, notifications, and operational support

- Which user actions need audit display or confirmation.
- Notification channels, timing, delivery status, and preference rules where known.
- Correlation/reference IDs and support diagnostics that may be shown safely.
- Retry, cancellation, service interruption, and maintenance messaging.

### Compatibility and regulatory/contractual obligations

- Supported browsers/devices/platform versions where specified.
- Applicable laws, standards, customer contracts, internal policies, and data residency constraints only when identified by an authorized source.
- The owner responsible for interpreting legal or regulatory applicability.
- Evidence needed to validate compliance; do not substitute the analyst's interpretation for legal/security approval.

## 4. Writing measurable requirements

A cross-cutting requirement should state:
- the actor/scope and condition;
- the required behavior or constraint;
- the authoritative source or approved decision;
- how the requirement will be verified;
- any target that remains unapproved.

Weak: "The UI must be fast and secure."

Stronger: "For users without the `view_sensitive_amount` permission, the interface shall not display or export the sensitive amount in the order detail or list views. The backend authorization rule is authoritative; QA shall verify both the UI behavior and direct operation denial. [ACT-004, EVD-019, AC-042]"

If no approved performance target exists, record `DEC-###` to obtain one rather than inventing a millisecond threshold.

## 5. Cross-cutting readiness

- **Confirmed:** applicability and requirement are supported by an authoritative source/decision.
- **Proposed:** analyst recommendation awaiting approval.
- **Unvalidated:** source/applicability needs confirmation.
- **Blocked:** a missing decision, control, or evidence prevents safe specification or release.
- **Not applicable:** screening is complete and the reason is recorded.

A requirement can be fully specified while implementation conformance remains unverified. Keep requirements readiness distinct from implementation audit results.

## 6. Exit checklist

- [ ] Every screening area is marked Yes, No, or Unknown with rationale.
- [ ] Applicable concerns have source-backed requirements or approved decisions.
- [ ] Numeric targets and compliance standards are not invented.
- [ ] Accessibility and privacy claims are not presented as proven without verification evidence.
- [ ] Security requirements cover both UI behavior and backend enforcement.
- [ ] Session expiry/renewal/revocation and permission changes are addressed where applicable.
- [ ] Data freshness, caching/persistence, invalidation, and recovery are addressed where applicable.
- [ ] Live updates include ordering, duplicate/gap, reconnect, and resynchronization behavior where applicable.
- [ ] Unknown or unvalidated applicability is visible with an owner/action where known.
- [ ] Each material requirement has acceptance evidence and traceability.
