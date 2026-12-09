# Change Impact and Large-Project Governance

## 1. Purpose

Use this reference when the task changes an existing backend/UI contract, updates a prior requirements pack, compares revisions, or spans multiple modules, bounded contexts, or delivery teams. It preserves the skill's original mission: derive evidence-based UI requirements from actual backend capabilities and validated user tasks. It does not turn the analyst into a change implementer or solution architect.

## 2. Establish the baseline

Before analyzing impact, record:

| Field | Required content |
|---|---|
| Change ID | `CHG-###` |
| Baseline | Prior commit/build/API contract/requirements-pack version and date |
| Target | Proposed/current revision being assessed |
| Change source | Approved change request, commit range, release note, stakeholder request, incident, or other source |
| Scope | Affected system, bounded contexts, modules, workflows, interfaces, and user groups |
| Exclusions | Areas not compared and why |
| Comparison method | Source diff, contract diff, document diff, runtime comparison, or bounded manual review |
| Limitations | Missing baseline, incomplete repository, generated code, unavailable environments, or other constraints |
| Approval status | Approved / Proposed / Unconfirmed / Disputed |

A changed file is not automatically a user-visible change. Conversely, an unchanged endpoint may have changed behavior through authorization, configuration, data rules, or dependencies. Compare behavior and semantics, not only filenames.

## 3. Classify the source change

Use one or more classifications:

- Added capability, operation, field, state, permission, event, or workflow.
- Removed, deprecated, disabled, or hidden capability.
- Changed request/response semantics, validation, defaults, nullability, enum values, or error behavior.
- Changed authorization, ownership, tenant/resource scope, or sensitive-data handling.
- Changed state transitions, calculations, invariants, side effects, or timing.
- Changed pagination, sorting, filtering, bulk behavior, file handling, or query consistency.
- Changed concurrency, idempotency, retry, asynchronous status, event ordering, or delivery guarantees.
- Changed session, identity, data freshness, synchronization, or operational behavior.
- Changed user need, workflow, role, screen, requirement, acceptance criteria, or release decision.

Record the observed source fact separately from the inferred impact. A code diff alone does not prove runtime behavior unless its execution path and configuration are understood.

## 4. Impact propagation model

Trace each change through the applicable dependency chain:

`Changed source → COV/CAP/DOM/ACT/OPR/CTR/FLD/STA → NEED/VAL/WF → SCR/action/DAT/UIR → ERR/state/NFR → AC → PRI/REL → handoff documentation`

Not every change traverses every node. Record why a node is not affected rather than forcing a link.

For each affected artifact, classify impact as:

- **Direct:** its own behavior, contract, or meaning changed.
- **Indirect:** it depends on a changed artifact or shared rule.
- **Potential:** impact is plausible but evidence is insufficient.
- **No impact:** reviewed and no meaningful effect identified; include the reason.
- **Not assessed:** comparison not performed; never treat as No impact.

## 5. Change impact register

Create one record per change and affected artifact. Use stable IDs and do not overwrite the prior canonical record.

| Field | Required content |
|---|---|
| Change ID | `CHG-###` |
| Changed source | `EVD` and source location/revision |
| Affected artifact | Existing `OPR`/`CTR`/`FLD`/`WF`/`CUI`/`SCR`/`UIR`/`AC`/`NFR`/`REL` ID |
| Impact type | Direct / Indirect / Potential / No impact / Not assessed |
| Before | Previously evidenced behavior or `Unknown` |
| After | Newly evidenced behavior or `Unknown` |
| UI consequence | What changes for actor, task, screen, field, state, permission, or recovery |
| Required action | Keep / revise / add / retire / revalidate / investigate |
| Readiness effect | Ready / Conditional / Blocked / No change, with rationale |
| Owner/status | Named only when known; otherwise Unassigned |
| Verification | Evidence and acceptance criteria to update or add |

Do not reuse old `UIR` or `AC` IDs for materially different meanings. Retire/supersede them with a link to the replacement so historical decisions remain traceable.

## 6. Impact questions by artifact

### Operation and contract

- Did the consumer, exposure, authentication, authorization, resource scope, version, or compatibility change?
- Did request/response fields, nullability, defaults, precision, enum values, validation, or error semantics change?
- Did retry, idempotency, concurrency, pagination, sorting, timing, or partial-result behavior change?
- Are clients required to migrate, and is that requirement supported by an approved compatibility/versioning policy?

### Workflow and domain

- Did an actor, precondition, state transition, side effect, calculation, approval rule, or external dependency change?
- Can a task still complete end-to-end? Are new branches, compensations, or recovery paths required?
- Did the source of truth or ownership of a data element move?

### Screen and data presentation

- Did field meaning, visibility, editability, formatting, validation, or sensitivity change?
- Are screens/actions now missing, obsolete, duplicated, or unsafe?
- Are empty, stale, conflict, permission, reconnect, or unknown-outcome states affected?

### Cross-cutting and delivery

- Did privacy, accessibility, localization, performance, compatibility, session, data lifecycle, or operational requirements change?
- Which tests and acceptance criteria must be added, changed, or retired?
- Which release and dependencies are affected? Is the release baseline approved?

## 7. Large-project decomposition

For projects too large to analyze reliably as one undifferentiated repository:

1. Create a **system index** describing the whole system, bounded contexts/modules, ownership, dependencies, entry points, and known exclusions.
2. Create one bounded analysis slice (`SLI-###`) per coherent user outcome or bounded context, not automatically one per folder/package.
3. Maintain a shared global ID registry. Prefixes must be unique across all slices; do not create local numbering collisions.
4. Maintain a shared capability/workflow dependency map for cross-context user journeys.
5. Assign explicit ownership for cross-context contracts and business rules where known.
6. Record sampling strategy and coverage denominator per slice. Do not average coverage percentages across unlike scopes.
7. Reconcile cross-slice references at the system level. A slice passing its local gates does not prove the end-to-end workflow passes.
8. State which slices were not assessed and how their absence affects system-level readiness.

Use a coordinated pack layout such as:

- System index and shared register.
- One requirements pack per bounded analysis slice.
- Cross-slice workflow and contract map.
- Global gaps, decisions, risks, and change-impact register.
- Consolidated validation and release view.

This is a documentation organization pattern, not a mandated filesystem or technology choice.

## 8. Versioning and record lifecycle

- Keep stable IDs stable while meaning remains stable.
- Do not renumber records after review or acceptance.
- Mark records as Draft, Active, Superseded, Retired, or Rejected where lifecycle tracking is needed.
- A superseded record must link to its replacement and retain the reason/date/source.
- Do not silently delete requirements or evidence used by an approved release.
- Record the source revision and requirements-pack version for every handoff.
- Distinguish an approved baseline from a proposed or working draft.

## 9. Documentation handoff and ownership

The requirements pack is the canonical record for the analysis unless the project identifies another approved system of record. At handoff:

- Provide a short index that names each document, its scope, owner, status, and canonical location.
- Keep the summary, registers, detailed specifications, evidence, decisions, and change log linked by stable IDs.
- Record source revision, pack version, date, reviewers, approval state, and superseded version.
- Separate analyst findings from stakeholder approvals and implementation decisions.
- Identify the expected owner for keeping each artifact current where known.
- Update downstream documentation only when the task explicitly includes that update; do not modify product code or backend implementation as part of requirements analysis.
- When the pack is stored in a project `docs` directory, link to canonical files rather than copying large duplicated content into several documents.

## 10. Exit checklist

- [ ] Baseline and target revisions are identified or their absence is explicit.
- [ ] Change source and approval status are recorded.
- [ ] Changed source facts are supported by evidence.
- [ ] Impacts are propagated to affected contracts, workflows, screens, requirements, states, acceptance criteria, and releases.
- [ ] Potential and not-assessed impacts are not reported as No impact.
- [ ] Superseded records retain stable history and replacement links.
- [ ] Large-project slices, cross-slice dependencies, owners, and coverage limits are explicit.
- [ ] Documentation handoff has one canonical home and versioned ownership information.
