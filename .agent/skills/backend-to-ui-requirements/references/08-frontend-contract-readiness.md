# Frontend Contract Readiness Standard

## 1. Purpose

A frontend team needs more than an operation name or a sample payload. It needs stable semantics for the data it sends, receives, displays, edits, and retries. This standard turns every UI-relevant operation into a reviewable contract record and prevents missing details from being hidden inside implementation assumptions.

## 2. Operation-level contract record

Use three distinct identifiers:

- `OPR-###` — the discovered backend operation/interface inventory item.
- `CTR-###` — a contract/readiness assessment for that operation and a specific consumer, intended use, and version. One `OPR` may have multiple `CTR` records when the contract variant, consumer, or use differs materially.
- `FLD-###` — a field occurrence and its semantics within a particular `CTR` and direction (request, response, query, event).

Create a stable `OPR` record for every discovered operation. Create one or more `CTR` records for UI-relevant uses; do not conflate the operation inventory with a particular contract mapping. Capture only evidenced behavior; use `Unknown` or `Not specified` for gaps.

| Area | Required questions |
|---|---|
| Identity and purpose | Stable operation ID, business purpose, query/command, capability/workflow/screen links |
| Boundary | Interface location, intended consumer, exposure classification, version/stability evidence |
| Access | Authentication requirement, authorization policy, actor, resource scope, tenant/org/owner checks |
| Request | Method/interaction type if applicable, inputs, requiredness, defaults, conditional fields, formats, constraints |
| Response | Result meaning, response shape, returned identifiers, nullability, partial-result semantics |
| Errors | Stable error categories/codes, field errors, business-rule rejection, forbidden/not-found/conflict, retryable failures |
| Validation | Rule, validation location, authoritative source, preconditions, error mapping |
| Query behavior | Search, filters, operators, sorting, pagination, cursors, totals, limits, default ordering |
| Files | Accepted formats, size limits, upload/download behavior, scanning/status, expiry, access rules |
| Time and money | Date/time meaning, timezone, precision, currency, decimal scale, rounding and formatting source |
| Concurrency | Version/ETag/token or other conflict signal, stale-write behavior, refresh/reconciliation behavior |
| Idempotency | Duplicate effects, idempotency support, duplicate detection, retry safety |
| Timing | Immediate, accepted/queued, asynchronous, external dependency, partial, or unknown completion |
| Side effects | Notifications, audit, ledger/business postings, external calls, events, exports, irreversible actions |
| Operational limits | Rate/size/time limits, throttling, timeout, availability assumptions, only when evidenced |
| Evidence | Implementation, contract, tests, runtime observations, config, revision, limitations |
| Session context | Expiry, renewal, revocation, re-authentication, permission refresh, and action behavior during session change where relevant |
| Data lifecycle | Source of truth, freshness/version semantics, cache assumptions, invalidation triggers, stale reads, optimistic updates, and recovery where relevant |
| Live updates | Event/subscription/polling source, ordering, duplication, gap detection, reconnect, snapshot refresh, and authorization where relevant |

## 3. Field-level contract dictionary

For every field that affects a UI requirement, use a field record. A request and response field with the same name may have different semantics; record them separately where necessary.

| Field | What to record |
|---|---|
| Field ID | Stable `FLD` ID, unique to its contract/direction semantics unless explicitly shared |
| Operation and direction | `OPR` and `CTR` IDs; request / response / query / event |
| Technical name | Exact source name without exposing secrets |
| Business meaning | What the value means to the user/business |
| Data semantics | Primitive/domain type, unit, identifier/reference, enum, collection, file, money, date/time, etc. |
| Requiredness | Required / optional / conditional / server-generated / unknown |
| Null semantics | Distinguish explicit `null`, omitted, empty string, empty collection, and zero/false where applicable |
| Default | Exact default and where it is applied, or `None/Unknown` |
| Format and range | Format, precision, length, min/max, pattern, timezone, currency, scale where evidenced |
| Allowed values | Known enumeration values, meaning, deprecation, behavior for unknown future values |
| Validation | Rule, condition, authoritative enforcement point, field/global error mapping |
| Mutability | Editable, read-only, calculated, immutable after state transition, system-generated, unknown |
| Visibility | Actor/scope restrictions and sensitivity classification |
| Source of truth | Owning module/system or derived source |
| Evidence | `EVD` IDs and exact locations |

Do not infer a user-facing label, default, precision, or editability solely from a technical field name.

## 4. High-risk contract details to verify

Evaluate each item for applicability. Mark `Not applicable` only with a reason.

### Nullability and field semantics

- Is an omitted field different from explicit `null`?
- Does empty string mean clear, invalid, or unchanged?
- Are zero, false, and empty collections valid values?
- Are fields patch semantics, replacement semantics, or command inputs?
- Are server defaults documented and stable?

### Enumerations and evolving values

- Is the list of values complete and authoritative?
- Are values user-editable or system-generated states?
- What happens if a value is deprecated or unknown to an older UI?
- Are display labels distinct from stored values?

### Errors and validation

- Are errors distinguishable by stable code/type, not only human-readable text?
- Can the UI identify field-level versus workflow-level errors?
- Which validations are authoritative on the server?
- Are validation order and multiple errors defined where relevant?
- Can permission, conflict, not-found, and business-rule failures be distinguished safely?

### Lists and queries

- Are pagination model, cursor/offset behavior, page size limits, total count semantics, and stable ordering known?
- Which filters/operators and sort fields are supported?
- Are filter combinations, search semantics, and empty-result behavior defined?
- Can records be duplicated or omitted across pages during concurrent updates?

### Money, quantities, date, and time

- What currency/unit applies, and can it vary per record?
- What precision/scale and rounding rule apply?
- Is a value a decimal amount, integer minor unit, or display-only total?
- Does a date represent a calendar date or an instant?
- Which timezone governs timestamps, business cutoffs, and user display?
- How are daylight-saving or calendar rules handled where applicable?

### Files and binary content

- What file types, sizes, counts, and retention constraints are evidenced?
- Is upload synchronous or asynchronous, and how is scan/processing status exposed?
- Are download URLs temporary, protected, or reusable?
- What happens on partial upload, cancellation, or retry?

### Session, data freshness, and event semantics

- Does the result depend on the current authenticated session, claims, roles, or resource scope?
- What happens when a session expires or is revoked while a command is running?
- Can the UI determine that permissions changed after the data was loaded?
- Does the contract expose a version, sequence, timestamp, ETag, or other freshness marker? What does it mean?
- Does the operation return a complete authoritative snapshot or a partial/event delta?
- Are event delivery, ordering, duplicate detection, replay, and gap recovery defined?
- Is a fresh read required after reconnect or after a missed update?
- Does the contract permit optimistic updates or queued offline writes, and under what constraints?

Unknown semantics that affect safe presentation or mutation must remain a gap. Do not invent cache duration, event replay, or session lifetime.

### Concurrency and duplicate requests

- Is there a version/conflict mechanism?
- How does the backend report stale updates?
- Is a command idempotent? Under which key/scope/window?
- What is the safe recovery path after timeout with unknown outcome?
- Does retry risk duplicate financial, inventory, notification, or external effects?

## 5. Contract readiness status

Assign one readiness status to each `CTR` (the contract assessment for a specific use), not one blanket status to an `OPR` that may have several consumers or uses. The `OPR` record retains its discovery disposition. Add a workflow/screen summary only when its underlying contract statuses and unresolved conditions remain visible.

- **Ready:** all contract semantics material to the UI behavior are evidenced, security/access scope is understood, and success/failure/recovery can be specified without guessing.
- **Conditional:** the operation is usable for a limited path, but a non-critical or bounded clarification/decision remains; state the condition and affected feature.
- **Blocked:** a critical request/response, authorization, validation, error, lifecycle, idempotency, concurrency, or outcome semantic is missing/contradictory such that safe UI integration cannot be specified.
- **Not applicable:** the operation is intentionally not consumed by the UI; record its disposition and rationale.

Status applies to the intended use, not to the operation in the abstract. The same operation could be ready for read-only display but blocked for editing if write semantics are unknown.

## 6. Readiness rules

An operation cannot be marked Ready for a workflow when any applicable item below is unknown and materially affects correctness or safety:
- Request requiredness/default/conditional semantics for the fields the UI must send.
- Response meaning or identity needed to confirm the user action.
- Authoritative validation and relevant error outcomes.
- Actor and resource/tenant authorization.
- Lifecycle preconditions and resulting state.
- Retry/idempotency safety for commands that may create duplicate effects.
- Concurrency/conflict behavior for mutable data where concurrent changes are possible.
- Async completion/status semantics when the operation does not finish immediately.
- Session/permission continuity where the operation can outlive the session or access may change.
- Data freshness or live-update semantics when the UI relies on cached, subscribed, or asynchronously updated state.
- Money/time/file semantics where those values affect user decisions or data integrity.

A gap that affects only an optional feature should not automatically block unrelated paths. Scope the status and blocker precisely.

## 7. API-to-UI translation

Do not present raw technical payloads as UI requirements. Maintain two linked views:

1. **Contract view:** exact technical names, types, request/response semantics, constraints, error codes, evidence.
2. **UI view:** business labels, user meaning, display/edit behavior, validation messages/behavior, visibility, and recovery.

Every UI input/output must link to its field record and operation. Every material operation behavior relied on by a UI requirement must link back to the source evidence.

## 8. Contract gap record

| ID | Operation/field | Missing or conflicting semantic | Why UI needs it | Risk | Required evidence/decision | Blocks which scope? | Owner/status |
|---|---|---|---|---|---|---|---|

Describe the needed semantic, not a premature implementation prescription. Example: "The response does not identify whether `null` means no value or not yet calculated; the summary screen cannot safely render the amount" is better than "change response DTO".

## 9. Contract readiness exit checklist

- [ ] Every UI-relevant operation has a stable ID and user-workflow link.
- [ ] Every UI-used field has a field-level record.
- [ ] Requiredness, optionality, defaults, nullability, formats, and constraints are explicit or identified as gaps.
- [ ] Response semantics and state/result confirmation are clear.
- [ ] Authorization and resource scope are evidenced.
- [ ] Errors and recovery behavior are specified.
- [ ] Search/filter/sort/pagination semantics are captured where relevant.
- [ ] Time, money, files, and enumeration edge cases are assessed where relevant.
- [ ] Concurrency, idempotency, retries, and asynchronous outcomes are addressed where relevant.
- [ ] Session/permission continuity, data freshness, cache assumptions, and live-update semantics are addressed where relevant.
- [ ] Operation, contract, and field identifiers follow OPR → CTR → FLD without conflating record types.
- [ ] Every gap has an affected scope and readiness consequence.
- [ ] The operation has a Ready / Conditional / Blocked / Not applicable status with rationale.
