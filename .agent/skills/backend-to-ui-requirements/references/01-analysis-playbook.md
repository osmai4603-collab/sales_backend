# Analysis Playbook

This playbook expands the required workflow in `SKILL.md`. Adapt inspection depth to project size, but preserve discovery coverage, evidence, validation status, contract readiness, and traceability. The phase references named here are mandatory where applicable.

## A. Establish the system boundary and validation plan

Create a scope note before exploring details.

| Item | Record |
|---|---|
| System / repository | Name, exact workspace/repository, and source revision examined |
| Business purpose | Business outcome the system exists to support |
| Scope | Whole system, bounded context, module, workflow, or specific UI slice |
| Exclusions | Areas intentionally not analyzed and why |
| Target users | Confirmed user groups; mark unknowns explicitly |
| UI context | Existing/new; platform only if known |
| Evidence available | Source, tests, specifications, operational docs, existing UI, user research |
| Evidence missing | What is unavailable and what it prevents proving |
| Validation contacts | Stakeholders/users/decision owners, only when known |
| Delivery context | Release baseline, deadlines, constraints, or explicitly unknown |

Do not let directory names determine the business scope. Verify the actual responsibility of each area. Do not assume a backend operation proves a user task.

## B. Repository reconnaissance and coverage inventory

Inspect in this order, adjusting to the repository:

1. Read project overview, architecture notes, contribution guidance, manifests, and deployment/runtime descriptions.
2. Locate runtime entry points and externally reachable interfaces.
3. Identify business modules, bounded contexts, responsibilities, ownership, and dependency directions.
4. Locate application services/use cases and domain rules.
5. Locate authentication, authorization, tenancy, ownership, and resource-scope enforcement.
6. Locate persistence schemas, constraints, migrations, and source-of-truth ownership.
7. Locate external connectors, events, callbacks, jobs, queues, and scheduled tasks.
8. Locate tests, fixtures, API specifications, contract examples, and test gaps.
9. Inspect configuration/feature flags that enable, disable, or alter behavior.
10. Compare documentation with implementation and record divergence.

Create the mandatory inventory in `07-backend-discovery-coverage.md`. Assign `COV` IDs and record both scope disposition and inspection status for each meaningful item. Maintain an operation inventory: UI-relevant, system-to-system, internal orchestration, not user-facing by policy, or unknown.

### Useful discovery questions

- What operations can enter the system, and through which boundary?
- Which modules own business decisions and data?
- Where is each rule enforced along the actual execution path?
- Which data is authoritative, derived, imported, or snapshotted?
- Which actions trigger effects outside the current module?
- Which work completes later rather than in the request/response cycle?
- Which capabilities are disabled by configuration, policy, or environment?
- Do tests prove the behavior, or only exercise a narrow happy path?
- Which relevant areas remain uninspected or inaccessible?

### Discovery exit check

Do not claim full coverage until all in-scope items have a status and every known UI-relevant operation is inventoried. Report dimension-based coverage; calculate percentages only with a bounded, reconciled denominator. See `07-backend-discovery-coverage.md`.

## B2. Existing frontend and product evidence

When frontend or product evidence is available, inspect it as a separate evidence stream rather than using it to define backend truth.

- Identify actual screens/routes, substantial interactions, user-visible fields/actions, current states, and navigation.
- Identify client-side validation, permission-based hiding, local persistence/cache, optimistic behavior, session handling, subscriptions/polling, and error recovery only where these are visible in source or observed at runtime.
- Map current interactions to backend `OPR`/`CTR`/`FLD` records and domain rules.
- Compare current behavior with validated `NEED`/`VAL` and supported backend capabilities. Classify divergence using `14-existing-ui-and-user-validation.md`.
- Treat routes/components as implemented source, not proof of actual user adoption. Treat analytics as usage evidence, not proof of user motivation or correctness.
- Record what was not examined, including role/tenant feature flags, build-time configuration, and environment differences.

If no frontend or user research is supplied, do not invent a current-state baseline. Mark the assessment Not applicable or Unvalidated with scope and reason.

## C. Capability discovery

Create one capability record per coherent business outcome, not per class or endpoint.

Capability record:
- ID and business name.
- Intended outcome and the evidence that a user/business need exists.
- Actors involved and validation status.
- Triggering task.
- Read capabilities and write/command capabilities.
- Domain objects involved.
- Rules, constraints, and resulting state changes.
- Side effects and dependencies.
- Related `COV`, `OPR`, `ACT`, `DOM`, `WF`, `GAP`, and `EVD` IDs.
- Confidence, limitations, and open questions.

A single user task may require several backend operations. Conversely, one backend operation may support multiple UI tasks. Preserve this many-to-many relationship.

## D. Domain and lifecycle reconstruction

For each major domain object:

1. Identify its business identity and purpose.
2. Find creation paths and required initial conditions.
3. Find all state values and where transitions are enforced.
4. Identify who or what can trigger each transition.
5. Record guards, prerequisites, and forbidden transitions.
6. Identify irreversible actions and compensation/reversal behavior.
7. Find dependent objects, side effects, calculations, and source-of-truth ownership.
8. Compare implementation, tests, migration constraints, and documentation.

Represent lifecycle rules in a transition table:

| Current state | Trigger/action | Preconditions | Resulting state | Actor/permission | Side effects | Evidence |
|---|---|---|---|---|---|---|

Do not infer a valid transition just because a status value exists in an enum or database column.

## E. Actor and permission discovery

Use actual enforcement points: route guards, policy functions, service-level checks, tenant filters, ownership checks, resource-scope checks, and tests. Build an operation-centric matrix.

| Actor/role | Resource scope | View | Create | Update | Submit | Approve/reject | Delete/cancel | Evidence |
|---|---|---:|---:|---:|---:|---:|---:|---|

Use `Allowed`, `Denied`, `Conditional`, or `Unknown`. Explain conditions. Do not treat a missing check in one layer as proof that access is allowed; inspect the full execution path.

Important distinctions:
- Authenticated identity versus business role.
- Permission to see a record versus permission to change it.
- Global versus organization/tenant/owner/record scope.
- Initiator versus reviewer/approver.
- Current permission versus permission at the time of a historical action.
- UI-level affordance versus backend enforcement.

## F. Workflow discovery and stakeholder validation

Describe a workflow from the user's perspective, then map its steps to backend operations.

For each workflow capture:
1. User goal and expected outcome.
2. Actor, audience, and context.
3. Entry point and prerequisites.
4. Main success path.
5. Decision branches and alternative paths.
6. Validation and business-rule checkpoints.
7. State transitions and side effects.
8. External/asynchronous work and handoffs.
9. Success feedback and information the user needs.
10. Failure, retry, cancellation, conflict, and recovery paths.
11. Backend operation/contract references.
12. Evidence and confidence.
13. Validation status: Confirmed, Disputed, Unvalidated, or Not applicable.

Validation status must be supported by actual stakeholder/product/user evidence. Existing backend behavior or an existing screen alone is not confirmation. Where direct validation is absent, write the validation question and affected decision.

### Distinguish interaction timing

- **Immediate:** a result is available before the interaction completes.
- **Asynchronous:** the action is accepted but work completes later.
- **Externally dependent:** completion depends on another system.
- **Partially successful:** some effects succeed while others fail.
- **Unknown:** timing or outcome semantics are not established.

This distinction directly affects progress, retry, duplicate-submission, and status requirements.

## G. Contract analysis

For every discovered operation, create an `OPR` inventory record. For every UI-relevant intended use, create the appropriate `CTR` readiness record(s) using `08-frontend-contract-readiness.md`.

At minimum capture:
- Operation identity, purpose, consumer, and intended boundary.
- Actor, authentication, authorization, tenant/resource scope.
- Input fields, types/semantics, requiredness, optionality, nullability, defaults, formats, ranges, and dependencies.
- Output fields, identity, nullability, result meaning, and partial-result semantics.
- Validation rules, authoritative enforcement point, and error mapping.
- Search, filtering, sorting, pagination, and bulk behavior where supported.
- File behavior, size/type limits, processing/scanning, and access where relevant.
- Date/time, timezone, currency, precision, scale, units, and rounding where relevant.
- Error categories/codes and recoverability.
- Idempotency, concurrency, versioning, duplicate-submission, and retry concerns.
- Timing, async status, external dependencies, and side effects.
- Evidence, limitations, readiness status, and affected gaps.

Do not copy raw API payloads wholesale into a user-facing spec. Translate them into business concepts while retaining the operation and field references for the implementation team. Unknown semantics remain gaps.

## H. Data-to-interface translation

A backend field does not automatically become an editable form field. Classify every UI-relevant value:
- User-entered input.
- User-selected reference to another record.
- System-generated value.
- Derived/calculated value.
- Imported/external value.
- Historical/snapshot value.
- Sensitive/restricted value.
- Internal-only technical value.

For each field, specify business meaning/label, source of truth, display format, editability, visibility, validation, default behavior, null semantics, mutability over the lifecycle, and evidence. Link to its field dictionary record; do not duplicate the complete contract in every screen.

## I. Integration boundary assessment

Assess the intended boundary for each key UI workflow using `10-integration-boundary-assessment.md`.

Check intended consumer/exposure, contract stability, auth/resource scope, data exposure, task fit, composition, partial failure, error semantics, concurrency/idempotency, async status, and operational limits. Record Suitable, Suitable with conditions, Not suitable, or Unknown per intended use.

Do not prescribe an intermediary architecture by habit. A mediation or aggregation layer is an option only when the user-task and contract evidence justify it.

## J. Information architecture and screen decisions

Use these decision questions when grouping tasks into screens:
- Are the tasks performed by the same actor in the same context?
- Do they share a coherent lifecycle and permission model?
- Does the user need the information together to make a decision?
- Would combining them create excessive complexity or expose unrelated sensitive information?
- Is the task frequent and focused enough to justify a dedicated entry point, if frequency is known?
- Does the workflow require a guided sequence or can it be completed in one context?

Document why a screen exists. Link each screen to workflow and requirement IDs. Do not make a one-to-one mapping from module or endpoint to screen.

## K. Cross-cutting and non-functional assessment

Use `11-cross-cutting-requirements-assessment.md` to screen security, privacy, accessibility, localization, date/time and currency semantics, performance, responsive behavior, supported environments, offline/synchronization, files/exports, audit, notifications, operational support, and applicable regulatory/contractual constraints.

For each area record Yes/No/Unknown applicability, scope, evidence/source, requirement or reason for exclusion, acceptance method, owner, and status. Do not invent a regulation, conformance target, jurisdiction, or numeric SLO/SLA.

## L. Requirement priority, release, and acceptance

Use `09-prioritization-validation-and-acceptance.md`.

- Assign MoSCoW priority to atomic requirements with rationale, or leave Unassigned.
- Assign release placement (MVP/Release 1, Next, Later, Out of scope, Unassigned).
- Show dependencies and blockers explicitly.
- Do not confuse requirement priority with risk severity or implementation readiness.
- Write Given/When/Then acceptance criteria, covering negative and boundary paths where material.
- Keep a canonical record per stable ID and reference rather than duplicating full facts across sections.

## M. Change impact and cross-module analysis

When comparing revisions, a requested modification, or a multi-module project, use `12-change-impact-and-large-project-governance.md`.

- Establish a source and requirements-pack baseline before describing impact.
- Follow changes through operations/contracts/fields, domain rules, actors/permissions, workflows, screens, UI requirements, states, acceptance criteria, and releases.
- Mark impacts as Direct, Indirect, Potential, No impact, or Not assessed. Do not equate Not assessed with No impact.
- Keep one global ID registry when requirements are split into multiple project slices.
- Reconcile local slice findings with cross-slice user journeys and contracts before making a system-level readiness claim.
- Preserve stable IDs and record supersession instead of silently renumbering or deleting records.

## N. Identify gaps precisely

Use this structure:

| ID | Type | Affected IDs | Finding | Evidence/conflict | User impact | Severity | Blocks? | Required resolution | Owner/status |
|---|---|---|---|---|---|---|---|---|---|

A gap should describe an observable missing or ambiguous behavior. Avoid vague findings such as "API needs improvement". State what the UI cannot safely or reliably do, what semantic/control is missing, and which workflow/release is affected.

## O. Client session, data lifecycle, and real-time behavior

Where the existing system exposes client-facing session or data behavior, establish:

- Session expiry/renewal/revocation and permission changes during active work.
- Which data is authoritative, how freshness is known, and when cached or displayed values become stale.
- Whether local drafts, cache, offline queues, and optimistic updates are supported and governed.
- Live event/subscription/polling delivery semantics, sequence/version markers, duplicate/late events, reconnect, gap detection, and snapshot resynchronization.
- Safe behavior when the client cannot determine the latest authoritative state.

If evidence does not establish the behavior, record a contract/operational gap; never infer the behavior from frontend framework defaults.

## P. Suggested project inspection and reconciliation records

Keep a concise project inspection record:

| Coverage ID | Area/item | Paths/artifacts inspected | Operations/tests examined | Status | Related IDs | Coverage/limitations |
|---|---|---|---|---|---|---|

Then run bidirectional reconciliation and the validator protocol in `13-requirements-pack-validator.md`:
- Every `UIR` maps to a need/workflow, screen/action or cross-cutting scope, contract/rule or explicit gap, evidence/decision, `AC`, priority, and release.
- Every `SCR` maps to at least one workflow or has a documented rationale.
- Every `AC` maps to at least one `UIR`.
- Every UI-relevant `OPR` maps to a workflow/requirement or an explicit non-use disposition.
- Every `EVD` used in claims has exact location and limitations.
- Every gap/decision links to affected items and a resolution path.
- No dangling, duplicated, silently orphaned, or contradictory references remain.

This is especially important for large repositories. Do not imply exhaustive review if only selected modules were sampled.
