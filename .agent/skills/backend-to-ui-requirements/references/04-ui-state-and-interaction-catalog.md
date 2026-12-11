# UI State and Interaction Catalog

Use this as a discovery checklist, not as a requirement to include every state on every screen. Include a state when the underlying workflow or contract makes it possible or consequential.

## 1. Data presentation states

| State | When relevant | Requirement questions |
|---|---|---|
| Initial/loading | Data is being requested | What progress feedback is needed? Can the user navigate away? |
| Populated | Data is available | What is the priority, grouping, and meaning of the information? |
| Empty | No records exist or match filters | Is this truly no data, or no permission/no search match? What next action is valid? |
| Partial | Some sources/sections succeeded | Which portions are reliable? Can the user retry only failed portions? |
| Stale | Data may have changed since it was loaded | Is refresh required before a sensitive action? |
| Unavailable | Service/system cannot provide data | Is cached data shown? How is its age/limitation communicated? |
| Forbidden | User is authenticated but not authorized | Should access be denied, content masked, or an access request path offered? |
| Not found | Record does not exist or is outside visible scope | Avoid leaking whether a restricted record exists |
| Reconnecting | A live channel or polling session is re-establishing | Show connection degradation without implying data is current; define when the snapshot is refreshed |
| Resynchronizing | The client is reconciling after reconnect, missed events, or a stale revision | Distinguish confirmed state from interim state and prevent unsafe actions until required reconciliation completes |
| Sync conflict | Local and authoritative versions cannot be merged automatically | Preserve user work where safe, identify the conflicting facts, and require a defined resolution path |
| Update delayed/out of order | An event or background update is delayed or arrives in a different order | Use authoritative version/sequence semantics where available; do not display an unverified state transition |

## 2. Form and input states

Evaluate:
- Pristine and edited values.
- Required and optional values.
- Conditional fields and dependent selections.
- Invalid format, range, length, or business-rule validation.
- Cross-field validation.
- Server-side validation that cannot be duplicated safely in the UI.
- Read-only, disabled, and hidden values (these are not interchangeable).
- Default values and whether they are suggestions or committed values.
- Save in progress, save success, save failure, and retry.
- Unsaved changes and navigation away.
- Duplicate submission and idempotent retry.
- Concurrent update/version conflict.
- Draft persistence and recovery after navigation, reload, session expiry, or connectivity loss.
- Whether data is cached, how freshness is determined, and when cache invalidation occurs.
- Whether optimistic updates are permitted and how rollback is communicated when the authoritative operation fails.
- Whether local changes can be queued offline or must be discarded/blocked until connectivity returns.

For each field, document meaning, source of truth, editability, requiredness, constraints, default, dependency, visibility, and error mapping.

## 3. Action states

For each action determine:
- Visible and enabled.
- Visible but disabled, with a clear reason where useful.
- Hidden due to permission or workflow policy.
- Unavailable because record state or prerequisites disallow it.
- Confirmation required.
- Destructive or irreversible.
- In progress / duplicate invocation blocked.
- Accepted but still processing asynchronously.
- Completed successfully.
- Failed with a safe recovery path.
- Outcome unknown because a timeout occurred after submission.

Do not assume that a disabled or hidden control enforces security. The backend must reject unauthorized requests.

## 4. Lifecycle-specific states

Where records have lifecycle states, specify:
- Which state label and explanation the user sees.
- Which actions are valid in each state.
- Which actors may trigger transitions.
- Whether a transition needs a reason, comment, attachment, or confirmation.
- Whether the transition is reversible.
- Whether state changes trigger notifications or downstream processes.
- How the UI refreshes after another user changes the record.

## 5. Error categories

Separate errors by user action and recovery behavior.

| Category | Typical meaning | UI behavior to specify |
|---|---|---|
| Field validation | Input does not meet a constraint | Identify affected field and correction needed |
| Business-rule rejection | Action conflicts with current business conditions | Explain allowed next step without exposing internal details |
| Permission denial | Actor lacks access | Stop action; protect restricted information |
| Missing/changed record | Record was deleted, moved, or changed | Explain stale context and safe navigation/refresh |
| Conflict | Concurrent operation or version mismatch | Preserve user input where safe and explain resolution |
| Dependency failure | External service unavailable/rejected request | State whether retry is safe and what remains incomplete |
| Network/timeout | Outcome may be unknown | Avoid blind resubmission when duplicate side effects are possible |
| Rate/limit restriction | Retry or volume constraints | Show when/how to retry only when backend provides reliable guidance |
| Unexpected failure | Unclassified technical issue | Provide safe generic message and support reference if available |

Never display raw stack traces, internal secrets, database errors, or sensitive payloads to end users.

## 6. Search, list, and navigation behavior

Where supported, verify:
- Searchable fields and matching semantics.
- Filters, defaults, and filter persistence.
- Sorting and stable tie-breaking.
- Pagination or incremental loading.
- Total counts and whether they are exact.
- Bulk selection/action constraints.
- Saved views or exports.
- Deep links and record visibility on direct navigation.
- Browser/back navigation or platform navigation expectations.

Do not promise search, sort, filter, or bulk actions just because they are common UI conventions. Confirm that the backend or an explicitly approved client-side dataset supports them safely.

## 7. Asynchronous and external operations

For background or external work, determine:
- How the user knows the request was accepted.
- How progress/status is retrieved.
- Whether completion can be delayed or reordered.
- How failures are surfaced.
- Whether partial success is possible.
- Whether retry is safe and idempotent.
- Whether the user may cancel.
- What happens if the user leaves and returns later.
- Whether notifications or a status history exist.

If no reliable status mechanism exists, record a backend/contract gap rather than inventing a progress indicator that cannot be populated accurately.

## 8. Session and client-data lifecycle

Where applicable, establish from project evidence:

- Session states: active, expiring, expired, renewal in progress, revoked, re-authentication required, and signed out.
- Whether renewal is silent or requires user action; do not infer this from a common identity-provider pattern.
- What happens to unsaved forms, drafts, queued operations, and sensitive cached data after expiry, revocation, logout, or a permission change.
- Whether access is rechecked before consequential actions and how a permission change invalidates previously loaded data.
- Data freshness rules, authoritative version/timestamp semantics, cache invalidation triggers, and user-visible refresh behavior.
- Persistence boundaries: what may remain locally, for how long, and under which security/privacy policy. If unknown, record a decision/gap.
- Offline and synchronization behavior, including conflict handling and whether queued writes are safe.

Do not specify a token storage mechanism, cache technology, polling interval, or persistence duration unless the project provides an approved requirement or implementation constraint.

## 9. Real-time and event-driven interaction

When the system uses subscriptions, server-sent updates, sockets, polling, push notifications, or event-driven background updates, determine:

- Authoritative event source and the data that is safe to expose to each actor.
- Delivery guarantees: at-most-once/at-least-once/unknown, if established by the contract.
- Ordering/sequence/version semantics and how duplicate or late events are recognized.
- Gap detection and resynchronization after disconnect, sleep, navigation, or missed messages.
- Whether the client receives a complete state, a partial event, or only a change notification requiring a fresh read.
- Reconnection/backoff behavior only where specified by an approved contract or operational requirement.
- User-visible state during delayed, stale, disconnected, or resynchronizing periods.
- Whether the interface must block or revalidate sensitive actions while state is stale.

Never invent exactly-once delivery, event ordering, or guaranteed real-time latency. If there is no live-update mechanism in scope, record Not applicable with rationale.

## 10. Security and privacy interaction checks

- Least-privilege access and server-enforced authorization.
- Record-level and tenant-level scoping.
- Sensitive field masking and reveal permissions.
- Safe handling of exports, downloads, attachments, and copied values.
- Session timeout and re-authentication for sensitive actions.
- Confirmation and reason capture for high-impact operations.
- No sensitive details in error messages or URLs unless explicitly designed and secured.
- Audit visibility only for authorized actors.

## 11. Accessibility and localization checks

Where applicable, requirements should cover:
- Keyboard access and logical focus order.
- Programmatic labels and meaningful status announcements.
- Error identification that does not rely on color alone.
- Contrast and readable text sizing without prescribing visual styling unnecessarily.
- Language direction and mixed-direction content.
- Locale-aware dates, numbers, and currency.
- Time zone semantics, including whether a date is local, business-local, or UTC-derived.
- Pluralization and long translated labels.

Do not infer locale, currency, time zone, or right-to-left requirements solely from a user's language; confirm project scope and audience.


## 12. Applying this catalog

This catalog is a discovery checklist, not proof that every state exists in every backend. For each applicable state:
- Link it to a workflow, screen, operation/contract, and evidence or explicit gap.
- Record the trigger, whether the outcome is known, the user-facing meaning, and the safe next action.
- Distinguish a truly empty result from unavailable/failed retrieval.
- Distinguish rejected command from timeout with unknown outcome.
- Distinguish a lost live connection from an authoritative service failure or an empty dataset.
- After reconnect, do not assume missed events were replayed; verify whether a fresh snapshot/reconciliation is required.
- Do not offer offline writes, automatic conflict resolution, or persistent drafts without evidence and an approved policy.
- Do not recommend a retry until contract idempotency/recovery semantics are known.
- Use `Not applicable` only with a reason; use `Unknown` when evidence is insufficient.

Acceptance criteria for material states should follow Given/When/Then and link back to the requirement they verify.
