# Workflow Validation, Prioritization, Release Planning, and Acceptance

## 1. Purpose

This standard distinguishes four things that are often conflated:
1. what the backend can do;
2. what users/business stakeholders need;
3. what the UI should deliver and when; and
4. how the requirement will be proven complete.

A backend operation is evidence of capability, not proof of user demand or release priority.

## 2. User need and workflow validation

Record a validation entry for each material user need and workflow.

| Field | Meaning |
|---|---|
| Validation ID | Stable ID, e.g. `VAL-001` |
| Need/workflow | `NEED`/`WF` IDs and concise statement |
| Actor/user segment | Confirmed user group or `Unknown` |
| Validation status | Confirmed / Disputed / Unvalidated / Not applicable |
| Basis | Stakeholder confirmation, approved product brief, observed task, support evidence, existing UI/analytics, or other actual source |
| Scope | Organization, user group, workflow variant, and known limits |
| Contradictions | Conflicting user/stakeholder evidence |
| Open question | What still needs confirmation |
| Owner | Decision/validation owner only when known |
| Date/version | Source date or product baseline when available |

### Status definitions

- **Confirmed:** an authorized stakeholder or reliable user/product source explicitly supports the need and its relevant workflow behavior.
- **Disputed:** credible sources disagree or stakeholders have not reached a decision.
- **Unvalidated:** the need/workflow is plausible but lacks adequate confirmation.
- **Not applicable:** user validation is not meaningful for the item (for example, a purely technical requirement), with a reason.

Do not treat a developer's inference, a route name, an existing screen, or a backend operation as stakeholder confirmation.

### Workflow validation questions

For each primary workflow, check:
- Who performs the task, for whom, and under what authority?
- What outcome is the person trying to achieve?
- What triggers the task and how often/under what conditions does it occur, if known?
- What information or decisions are needed before acting?
- What happens before and after the task outside this backend?
- What exceptions, workarounds, handoffs, approvals, or reversals occur in practice?
- Which terminology do users recognize?
- What is explicitly not part of this workflow?

Where direct user research is unavailable, record the limitation and produce a validation question rather than presenting the inferred workflow as confirmed.

## 3. Requirements prioritization

Prioritize each atomic requirement, not just each screen or module. Use MoSCoW:

| Priority | Meaning | Rule |
|---|---|---|
| **Must** | Essential for the agreed release to meet its core outcome, legal/security obligation, or safe operation | Explain the failure/business consequence if omitted; do not label every desirable item Must |
| **Should** | Important and high value, but the release can operate safely without it using an accepted limitation/workaround | Record the workaround or consequence |
| **Could** | Valuable improvement with limited consequence if deferred | Keep separate from core acceptance |
| **Won't this release** | Explicitly excluded from the current release while potentially remaining in product scope | Record who/what authorized the exclusion when known |

Do not assign priority from code complexity, implementation convenience, or endpoint availability alone. Consider user/business value, workflow criticality, safety/security, frequency where evidenced, risk reduction, dependencies, and approved scope.

If evidence or authority is insufficient, use **Unassigned** rather than guessing. Unassigned is a tracking state, not a fifth MoSCoW category.

## 4. Release placement and dependency

Every prioritized requirement receives one release target:
- **MVP / Release 1**
- **Next release**
- **Later**
- **Out of scope**
- **Unassigned**

Record:

| Requirement | MoSCoW | Release target | Rationale | Depends on | Blocks | Risk if deferred | Decision/source |
|---|---|---|---|---|---|---|---|

Rules:
- Do not claim an MVP or release baseline is approved unless the authorized product owner/stakeholder has approved it.
- Show dependencies between requirements, contracts, backend changes, product decisions, and external services.
- Mark circular or unresolved dependencies for decision; do not hide them in prose.
- A Must requirement with a blocked contract is still Must, but its delivery status is Blocked; priority does not make it buildable.
- A low-priority issue can still be a critical security defect; keep requirement priority and finding severity separate.

## 5. Acceptance criteria standard

Every material functional requirement must have one or more observable acceptance criteria. Use Given / When / Then:

```text
AC-001 — [Outcome]
Given [known actor, record state, permissions, and preconditions]
When [user action or system event]
Then [observable UI/system outcome]
And [additional required outcome]
```

Add scenarios where they materially apply:
- permitted success path;
- denied/unauthorized path;
- invalid/missing/conditional field;
- boundary values and unknown enum values;
- stale/concurrent record update;
- duplicate submission and idempotency;
- timeout with unknown outcome;
- asynchronous accepted/running/completed/failed state;
- empty, partial, unavailable, and recovery state;
- tenant/organization/ownership isolation;
- keyboard/accessibility or localization behavior where relevant.

Acceptance criteria must not require behavior that the backend contract does not support unless the requirement is explicitly classified as Backend change required.

### Example

**AC-021 — Prevent duplicate request submission**

Given an authorized user has submitted a request and the response outcome is unknown due to a timeout, when the user returns to the request workflow, then the interface shall check for the existing operation/result using a verified backend capability before offering another submission. If no safe verification/idempotency mechanism exists, the behavior shall remain blocked and be recorded as a contract gap rather than instructing the user to retry blindly.

## 6. Traceability and acceptance linkage

Every `UIR` must link to:
- a validated or explicitly unvalidated user need/workflow, or an approved non-user-facing requirement source;
- a screen/action or cross-cutting scope;
- a backend contract/business rule or explicit `GAP`/`DEC` record;
- one or more `EVD` records or a clearly marked assumption;
- one or more `AC` records;
- MoSCoW priority, release target, and rationale or Unassigned state.

An acceptance criterion must link back to at least one requirement. Orphan acceptance criteria are removed or assigned.

## 7. Requirements pack consistency and anti-duplication

Treat the stable-ID record as the canonical source of truth. Repeated sections are views or summaries, not independently maintained copies.

Rules:
- Define each `UIR`, `CTR`, `OPR`, `WF`, `CUI`, `SCR`, `EVD`, `AC`, `GAP`, and `DEC` once in its canonical section; define `CHG` records whenever change impact is in scope.
- In other sections, reference IDs and summarize only what is needed for context.
- Do not paste a full contract into every screen specification; link to its `CTR`/`OPR` record.
- Do not duplicate acceptance criteria in multiple tables; reference `AC` IDs.
- If a fact changes, update the canonical record and run traceability reconciliation.
- Preserve IDs across revisions; mark obsolete IDs as superseded rather than silently reusing them.
- For large projects, split the pack by bounded context while retaining a shared ID registry and cross-context dependency index.

## 8. Prioritization and validation exit checklist

- [ ] Every primary user workflow has a validation status and evidence basis or an explicit validation gap.
- [ ] No backend capability is presented as proof of user need.
- [ ] Every atomic UI requirement has MoSCoW priority or is Unassigned with reason.
- [ ] Every requirement has a release target or is Unassigned.
- [ ] Dependencies and blockers are linked by IDs.
- [ ] Must requirements have a clear omission consequence.
- [ ] Release boundaries are approved or explicitly provisional.
- [ ] Material requirements have Given/When/Then acceptance criteria.
- [ ] Negative, boundary, permission, retry, concurrency, and asynchronous cases are covered where relevant.
- [ ] Acceptance criteria are traceable and non-duplicated.
