# Existing UI and User Validation Assessment

## 1. Purpose

Use this reference when an existing frontend, prototype, design, analytics, support history, user research, or stakeholder evidence is available. It extends the skill's evidence-based workflow without making the existing interface authoritative and without turning the analyst into a visual designer or product owner.

The assessment answers two separate questions:

1. What do users need to accomplish, and how well is that need validated?
2. What does the current interface do, and is that behavior supported by backend evidence and approved product intent?

Do not treat an existing screen as proof of a desired feature, and do not treat backend capability as proof of user demand.

## 2. Evidence sources and limitations

| Source | Can support | Must not be assumed |
|---|---|---|
| Stakeholder interview | Goals, policy intent, decisions, terminology | That one stakeholder represents every user group or has approval authority |
| Direct user observation/usability session | Observed task steps, friction, workarounds, comprehension issues | That observed users represent every segment or that observed behavior is optimal |
| Support tickets/operations feedback | Failure patterns, unmet needs, recurring workarounds | Complete frequency or user priority without volume/context analysis |
| Product analytics | Observed usage, drop-off, task frequency, navigation patterns | Motivation, satisfaction, correctness, or desirability on its own |
| Existing frontend source | Current implemented routes, interactions, client validation, data use, states, permissions presentation | Backend support, security correctness, stakeholder approval, actual production usage |
| Existing design/prototype | Intended interaction model and design decisions | Implemented behavior or approved scope unless decision status is explicit |
| Product requirements/roadmap | Intended and approved scope if owner/status/date are established | Current implementation or continued validity without baseline check |

For each source, record owner/collector where known, date, version, cohort/role, sample/context, consent/handling constraints where applicable, scope, and limitations. Use aggregated or redacted findings; do not copy personal or sensitive user data into the requirements pack.

## 3. User need validation record

For each material need create a `NEED` record and a linked `VAL` record.

| Field | Required content |
|---|---|
| Need ID | `NEED-###` |
| User segment/actor | Named user group; do not infer from code role alone |
| Desired outcome | User's task/outcome, not a proposed control or screen |
| Context/frequency | When and how often it occurs, if supported by evidence |
| Evidence sources | Linked `EVD` IDs |
| Validation ID | `VAL-###` |
| Validation method | Interview / observation / analytics / support / approved decision / other |
| Sample and limits | Participant/record count or scope where known; do not imply representativeness |
| Status | Confirmed / Disputed / Unvalidated / Not applicable |
| Validation conclusion | What was established and what remains unknown |
| Follow-up | Question, required evidence, owner/status where known |

### Status rules

- **Confirmed:** the need/workflow is explicitly supported by appropriate user, stakeholder, or approved product evidence for the stated scope. State who/what confirmed it and the limits.
- **Disputed:** credible sources disagree about the need, actor, rule, or expected outcome. Preserve both views and open a decision.
- **Unvalidated:** plausible but not confirmed. Backend implementation, a current screen, or repeated analyst assumptions are insufficient.
- **Not applicable:** validation is not required for the bounded technical requirement; explain why. Do not use to bypass validation of a primary user task.

A single interview or analytics event may corroborate a need but should not be described as representative unless the method and sample support that conclusion.

## 4. Current UI inventory

When frontend evidence exists, inventory only the screens/flows relevant to the requested scope.

| Field | Required content |
|---|---|
| Current UI ID | `CUI-###` stable current-state inventory key |
| Screen/flow | Current route, page, dialog, or task flow |
| Actor/context | User segment and preconditions, if known |
| Current behavior | What the interface actually displays/allows, based on inspected source or observation |
| Client rules | Validation, visibility, state, caching, optimistic behavior, and navigation logic observed |
| Backend mapping | Existing `OPR`/`CTR`/`FLD` and boundary, or Unknown |
| User evidence | `NEED`/`VAL`/`EVD` references |
| Limitations | Uninspected states, runtime flags, role/tenant conditions, environment differences |

Do not describe a source-level route or component as a user-observed production workflow unless runtime/usage evidence confirms it.

## 5. Current UI-to-target divergence classification

For each material current behavior assign one disposition:

- **Supported:** current interaction is justified by a validated/approved user task and supported by an adequate backend contract and permissions.
- **Supported with conditions:** broadly justified, but requires a stated contract, access, state, content, or operational condition.
- **Unsupported by backend:** the UI implies an operation or data capability that the inspected backend does not establish.
- **Conflicts with backend rules:** current behavior appears to bypass or misrepresent a lifecycle, validation, permission, or data rule.
- **Unvalidated user need:** current UI exists, but user/product evidence does not establish that it should be retained.
- **Redundant/obsolete:** no current user task or approved requirement justifies continued presence, or a superseding flow is evidenced.
- **Unknown:** inspection or evidence is insufficient.

For each divergence record impact, affected actor/workflow/screen/contract, required decision or backend gap, evidence, and proposed disposition. Do not recommend removal solely because usage telemetry is absent; mark that as unknown.

## 6. Workflow validation method

For each primary user workflow:

1. State the intended outcome in user language.
2. Identify actor/segment and context.
3. Gather relevant interview, observation, product, support, or usage evidence.
4. Separate observed behavior from reported preference and approved policy.
5. Map the task to backend operations and domain rules independently of current UI labels.
6. Compare current UI steps to the validated task and backend contract.
7. Identify unnecessary steps, unsupported actions, missing recovery paths, and workarounds as findings, not automatic design decisions.
8. Record validation status, evidence scope, disagreements, and unresolved questions.
9. Derive requirements only when the user need and system behavior provide adequate support; otherwise create a validation gap/decision.

When direct user validation is unavailable, create targeted validation questions, for example:

- Which actor performs the task and under what conditions?
- What outcome indicates task completion?
- Which exception cases require user action versus automatic recovery?
- Which information is needed to make the decision, and which is sensitive or unnecessary?
- How are the task and handoff handled today?
- What happens when the user lacks permission, loses connectivity, or receives an uncertain result?

These are questions for the appropriate owner; do not fabricate answers.

## 7. Existing UI, session, and data behavior checks

Where observable in supplied sources, compare current frontend behavior with backend guarantees for:

- Client-side validation versus authoritative server validation.
- Conditional field visibility and editability versus actual permission/resource scope.
- Local caches, persisted drafts, stale data, invalidation, optimistic updates, and refresh behavior.
- Session expiry, renewal, sign-out, revocation, and permission changes during active workflows.
- Live updates, polling, subscriptions, reconnect behavior, and synchronization after missed events.
- Duplicate submission, retries, unknown outcomes, and concurrent updates.

A mismatch is a finding; do not assume the frontend or backend is correct until evidence establishes the authoritative behavior.

## 8. Required outputs

Include in the requirements pack:

- `NEED`/`VAL` validation register for material user tasks.
- `EVD` records describing research/analytics/UI source scope and limitations.
- Relevant current UI inventory and its mapping to target screens.
- Current UI divergence register with disposition and impact.
- User/workflow questions that remain open, with owners only when known.
- Updated requirements and acceptance criteria where an existing behavior changes.

## 9. Exit checklist

- [ ] User needs are separate from screens, controls, and backend capabilities.
- [ ] Each material need/workflow has a validation status and evidence or explicit limitation.
- [ ] Research evidence records context, sample/scope, date, and limitations where available.
- [ ] Existing UI is treated as current-state evidence, not automatic target-state authority.
- [ ] Existing routes/components are not mistaken for production usage without runtime evidence.
- [ ] Current UI divergences are classified and linked to affected requirements/contracts.
- [ ] Unsupported or unvalidated current behavior is not silently carried into the new specification.
- [ ] The absence of research is reported as Unvalidated rather than filled with assumptions.
