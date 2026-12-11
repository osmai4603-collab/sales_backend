# Quality Gates and Handoff Readiness

A requirements pack must pass the applicable gates below before the affected scope is called implementation-ready. Record `Pass`, `Conditional`, `Fail`, or `Not applicable` for every gate, with evidence and affected IDs. A gate may pass for one bounded module and fail for another; state the scope explicitly.

## Gate 1 — Scope and user clarity

- [ ] Business purpose, target scope, exclusions, and source revision are stated.
- [ ] Target actors are evidenced or explicitly marked unknown.
- [ ] User tasks are described independently of backend module names.
- [ ] User needs/workflows have validation statuses.
- [ ] Backend capability is not used as proof of user demand.

**Fail when:** the proposal is mainly endpoints/tables/technical modules with no coherent user tasks, or inferred tasks are presented as stakeholder-confirmed.

## Gate 2 — Backend discovery coverage

- [ ] A coverage inventory exists for relevant entry points, modules, operations, domain, authorization, data, integrations, async processing, configuration, and verification sources.
- [ ] Every identified item has scope disposition and inspection status.
- [ ] Every discovered operation has a UI/system/internal/policy/unknown disposition.
- [ ] Partial, uninspected, blocked, and excluded scope is visible.
- [ ] Coverage percentages, if any, use a bounded denominator and explicit numerator rule.
- [ ] No claim of exhaustive review exceeds the inspected scope.

**Fail for affected scope when:** a material primary-workflow area is uninspected or unknown and the report nevertheless calls that workflow Ready.

## Gate 3 — Backend capability and domain accuracy

- [ ] Important UI actions map to real operations or explicit backend gaps.
- [ ] Existing, planned, disabled, experimental, deprecated, and inferred behavior are distinguished.
- [ ] Key domain concepts, lifecycle states, transitions, invariants, calculations, and side effects are documented.
- [ ] Async, external, and partial outcomes are not presented as guaranteed immediate success.
- [ ] Relevant operations that are not UI-facing have a recorded disposition.

**Fail when:** a screen/action is justified only by a model, route name, enum, TODO, or unsupported assumption.

## Gate 4 — Authorization and data protection

- [ ] View and mutation permissions are distinguished.
- [ ] Resource, tenant, organization, owner, and record scope are covered where applicable.
- [ ] Sensitive fields, attachments, and exports are addressed.
- [ ] Permission loss, forbidden access, and session expiry/renewal/revocation behavior are described where applicable.
- [ ] Sensitive local data, persisted drafts, cache, and pending work behavior after logout/revocation are addressed where applicable.
- [ ] The specification does not suggest UI hiding as a replacement for backend enforcement.

**Fail when:** a role/access level is invented, or restricted information can be exposed by the proposed behavior.

## Gate 5 — Frontend contract readiness

- [ ] Every discovered operation has an `OPR` disposition; every UI-relevant intended use has a `CTR` ID and readiness status.
- [ ] Every UI-used field has field-level semantics.
- [ ] Requiredness, optionality, nullability, defaults, formats, constraints, and allowed values are explicit or recorded as gaps.
- [ ] Response meaning and result confirmation are clear.
- [ ] Validation rules and authoritative enforcement points are identified.
- [ ] Error categories and recovery semantics are sufficiently precise.
- [ ] Query/list, file, money, date/time, and enum behavior are assessed where relevant.
- [ ] Concurrency, idempotency, retry, and async outcomes are addressed where relevant.
- [ ] Ready/Conditional/Blocked/Not applicable status is justified per intended UI use.

**Fail for affected operation when:** a material semantic is unknown and safe UI behavior would require guessing.

## Gate 6 — Integration boundary suitability

- [ ] Each primary workflow's relevant interface has a suitability assessment.
- [ ] Intended consumer/exposure and contract stability are understood or marked Unknown.
- [ ] Authorization, resource scope, and data exposure are evidenced.
- [ ] Composition, partial failure, errors, retry, concurrency, and async implications are addressed.
- [ ] Any proposed intermediary/contract change is tied to a user need and a specific limitation.

**Fail for affected workflow when:** an internal/unstable/overexposing boundary is proposed for direct UI use without a justified control or condition.

## Gate 7 — Workflow, screen, and interaction completeness

- [ ] Every primary workflow has actor, prerequisites, main path, branches, outcomes, failures, and timing.
- [ ] Workflow validation status and evidence are visible.
- [ ] Every screen has a named user task, actor, workflow link, and reason to exist.
- [ ] Fields include meaning, source, requiredness, editability, visibility, and validation as applicable.
- [ ] Actions include permission/state/prerequisite conditions.
- [ ] Navigation, confirmation, unsaved-change, and destructive-action behavior are clear.

**Fail when:** the spec is only a wireframe-style list of controls with no behavior or validated task context.

## Gate 8 — Error, state, and recovery semantics

- [ ] Loading, empty, populated, partial, stale, unavailable, forbidden, and not-found states are handled where applicable.
- [ ] Form validation and action states are specified.
- [ ] Errors are classified by cause and recoverability.
- [ ] Retry safety and duplicate-submission risk are stated.
- [ ] Timeouts with unknown outcomes are handled safely.
- [ ] External/asynchronous failures have a user-visible resolution path or explicit gap.
- [ ] Data freshness, stale state, cache invalidation, session continuity, and live-update recovery are covered where relevant.
- [ ] Conflicts and permission changes after load are addressed.

**Fail when:** all failures are reduced to a generic message or the UI is instructed to retry an operation whose idempotency is unknown.

## Gate 9 — Bidirectional traceability and testability

- [ ] Every material requirement has stable IDs and maps to a need/workflow or approved policy source.
- [ ] Every requirement maps to a screen/action or cross-cutting scope.
- [ ] Every requirement maps to a contract/rule or explicit gap/decision.
- [ ] Every requirement has evidence/decision and Given/When/Then acceptance criteria.
- [ ] Every relevant operation maps to a workflow/requirement or explicit non-use disposition.
- [ ] Every screen maps to a workflow/rationale and every acceptance criterion maps to a requirement.
- [ ] Dangling, duplicate, orphan, and contradictory references are reported and reconciled.
- [ ] No fabricated paths, symbols, line references, tests, or stakeholder decisions appear.

**Fail when:** a reviewer cannot determine why a requirement exists, what backend behavior supports it, or how it will be verified.

## Gate 10 — Prioritization and release readiness

- [ ] Atomic requirements have MoSCoW priority or an explicit Unassigned state.
- [ ] Requirements have release targets or are Unassigned.
- [ ] Must priorities have clear omission consequences.
- [ ] Dependencies, blockers, and risk if deferred are visible.
- [ ] Release/MVP approval status is explicit.
- [ ] Priority is not confused with severity or buildability.

**Fail when:** release scope is represented as approved without authority, or the implementation team cannot distinguish required work from deferred work.

## Gate 11 — Cross-cutting and non-functional applicability

- [ ] Security, privacy, accessibility, localization, performance, compatibility, operations, and other relevant concerns have applicability statuses.
- [ ] Applicable requirements cite a source/decision and verification method.
- [ ] Numeric targets, standards, jurisdictions, and legal obligations are not invented.
- [ ] Unknown applicability or unapproved targets remain visible with an owner/action where known.
- [ ] Requirements readiness is not confused with proven implementation compliance.

**Fail when:** generic statements such as "secure, fast, accessible" are presented as verified requirements without scope or acceptance evidence.

## Gate 12 — Delivery and decision readiness

- [ ] Buildable, conditional, blocked, and out-of-scope scope is separated.
- [ ] Gaps have impact, severity, affected IDs, and resolution conditions.
- [ ] Decision owners are named only when known; otherwise marked unassigned.
- [ ] The handoff explains what product, UX, frontend, backend, QA, security, and operations reviewers must resolve.
- [ ] Analysis limitations and residual risks are explicit.

**Fail when:** open questions are hidden in prose or the UI team cannot distinguish safe work from blocked work.



## Gate 13 — Existing UI and user-evidence reconciliation

- [ ] User needs are separately recorded from existing screens and backend capabilities.
- [ ] Material workflows have a validation status and source/limitations.
- [ ] Existing frontend behavior, when supplied, is inventoried only within the inspected scope.
- [ ] Current UI behavior is classified as supported, conditional, unsupported, conflicting, unvalidated, redundant/obsolete, or unknown.
- [ ] Existing routes/components are not treated as proof of production use or product approval without evidence.
- [ ] User research sample/context and analytics limitations are visible.

**Fail for affected scope when:** unvalidated existing behavior is carried into the target specification as an approved user requirement, or a current UI action materially conflicts with backend rules and the conflict is hidden.

## Gate 14 — Change impact, scale, and documentation governance

- [ ] Baseline/target revisions and change sources are recorded when change analysis is in scope.
- [ ] Changed source facts are traced through affected contracts, workflows, screens, requirements, states, acceptance criteria, and releases.
- [ ] Potential and Not assessed impacts are not presented as No impact.
- [ ] Superseded records retain IDs and replacement links.
- [ ] Large projects are decomposed into coherent slices with a shared ID registry and cross-slice dependency map.
- [ ] System-level readiness does not exceed the coverage of its slices and end-to-end workflows.
- [ ] Canonical documentation location, pack version, source baseline, reviewers, status, and ownership are recorded.

**Fail for affected scope when:** a requested change is assessed without a baseline/impact path, or local slice readiness is used to claim unverified system-wide readiness.

## Gate 15 — Traceability validator integrity

- [ ] A validator protocol was run automatically or manually against a named pack revision.
- [ ] UIR, EVD, and AC canonical registers exist and are internally consistent.
- [ ] OPR → CTR → FLD identity semantics are followed.
- [ ] Duplicate IDs, dangling references, orphan requirements/acceptance criteria/operations, and readiness contradictions are reported.
- [ ] Automated and manual checks are clearly distinguished; Not run is not Pass.
- [ ] Limitations and unresolved exceptions are disclosed.

**Fail for claimed Ready scope when:** critical references are dangling, required registers are absent, or readiness claims contradict the evidence/contract/boundary records.

## Overall readiness rules

### Ready

All applicable gates pass for the stated scope. No unresolved issue blocks safe implementation of that scope. The claim is bounded to the examined repository/module revision and user workflows.

### Ready with conditions

The core scope is specified, but explicitly listed conditions must be resolved before affected features are implemented or released. Unaffected requirements may proceed. Every condition has an owner/status or is explicitly unassigned.

### Not ready

One or more critical gates fail, or important business, discovery, contract, state, authorization, integration, or traceability behavior is unknown or contradictory for the proposed scope.

### Evidence insufficient

The repository or source material is too incomplete to support reliable conclusions. Provide a bounded partial analysis and list the additional evidence required.

## Priority model for findings

Prioritize findings by impact and likelihood, with explicit judgment rather than false numerical precision.

- **Critical:** may enable unauthorized access, corrupt important business data, create irreversible incorrect outcomes, or make a core workflow impossible.
- **High:** blocks a major workflow, causes materially incorrect decisions, or creates significant operational risk.
- **Medium:** degrades a limited workflow or creates recoverable user confusion/workaround.
- **Low:** minor clarity, consistency, or convenience issue.

Always explain why the assigned severity is appropriate. This finding severity is separate from the MoSCoW priority of a requirement.

## Final reviewer questions

1. Could a frontend team build the specified workflow without inventing business behavior?
2. Is the discovery boundary and coverage limitation clear?
3. Could QA derive tests from the acceptance criteria?
4. Could backend owners identify the exact contracts and gaps they own?
5. Could a security reviewer see who can access what and why?
6. Could a product owner see which user needs are confirmed and every unresolved business decision?
7. Could delivery leads identify what belongs in each release and what dependencies block it?
8. Could a future reviewer trace important requirements to evidence and reconcile them in both directions?
9. If an existing UI exists, is its behavior reconciled against validated user needs and backend truth?
10. If the system changed or is large, can reviewers see the impact chain, cross-slice dependencies, baseline, and canonical documentation owner?
