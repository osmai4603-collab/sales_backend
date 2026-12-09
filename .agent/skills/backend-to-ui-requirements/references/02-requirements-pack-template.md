# UI Requirements Pack — Template

> Replace bracketed guidance. Remove sections that are genuinely out of scope, but never remove discovery coverage, evidence, permission, contract-readiness, state, gap, priority, or acceptance information for an in-scope workflow. Define each record once; use stable IDs elsewhere instead of copying full records.

## 0. Document control

| Field | Value |
|---|---|
| Project | [Name] |
| Scope | [System/module/workflows] |
| Source revision/environment | [Commit/build/docs/runtime scope] |
| Version/date | [Version and date] |
| Baseline pack | [Prior pack version or None] |
| Target source revision | [Commit/build/API contract revision] |
| Canonical location | [Approved system-of-record path/link] |
| Reviewers/approvals | [Names/roles only when known; status/date] |
| Analysis mode | [Read-only default / explicitly authorized exceptions] |
| Prepared by | Backend-to-UI Requirements Analyst |
| Sources examined | [Repositories/docs/tests/environments/user sources] |
| Analysis coverage | [Complete for stated scope / targeted / partial; link coverage summary] |
| Exclusions | [Areas and reasons] |
| Release baseline | [Approved / provisional / unknown] |
| Review status | [Draft/for review/approved] |

### 0.1 Master ID index

| ID | Record type | Canonical name | Lifecycle/status | Canonical section/register | Related IDs |
|---|---|---|---|---|---|

Every active ID must be defined exactly once in the canonical register. Detailed sections may expand the record but must not create conflicting copies. For large projects, this index is global across all bounded slices.

### 0.2 UI Requirements Register — canonical

| UIR ID | Atomic requirement statement | Actor/scope/condition | Classification | NEED/VAL/WF | SCR/action or cross-cutting scope | OPR/CTR/rule/GAP/DEC | EVD/DEC | AC IDs | MoSCoW | Release | Status |
|---|---|---|---|---|---|---|---|---|---|---|---|

Use one row per atomic `UIR`. Detailed screen specifications reference these IDs; do not maintain a second competing requirement statement.

### 0.3 Evidence Register — canonical

| EVD ID | Source type | Exact location/symbol/section | Source revision/date | Observed fact | Scope/related IDs | Limitations | Confidence | Validation role |
|---|---|---|---|---|---|---|---|---|

Record only observed facts. State what a source does not prove. Redact secrets, personal records, and production data.

### 0.4 Acceptance Criteria Register — canonical

| AC ID | Related UIR IDs | Given | When | Then (observable result) | Scenario class | Evidence/test basis | Status |
|---|---|---|---|---|---|---|---|

Each material `UIR` must link to one or more `AC` records, and every `AC` must link back to at least one `UIR`. Screen-level acceptance checklists reference the canonical `AC` rather than redefining it.

### 0.5 Shared record conventions

- `OPR` identifies a discovered backend operation/interface in the operation inventory.
- `CTR` identifies a contract/readiness assessment for an `OPR` and a particular consumer/use/version. One `OPR` may have multiple `CTR` records when their contract semantics or intended use materially differ.
- `FLD` identifies a field occurrence/semantics within a `CTR` request or response. Reuse an ID only for the same field with unchanged meaning; otherwise create a new `FLD` and link the semantic relationship.
- `CHG` identifies a baseline change and its propagated impact. `CHG` is required when comparing revisions or assessing a requested change.
- Use `references/13-requirements-pack-validator.md` to validate IDs and cross-references.

## 1. Executive summary

- **Business purpose:** [What this UI enables]
- **Scope:** [Included and excluded capabilities]
- **Target actors:** [Confirmed users and unknowns]
- **User workflow validation:** [Confirmed/disputed/unvalidated summary]
- **Buildable now:** [Requirements with ready contracts/boundaries]
- **Conditional:** [Requirements awaiting bounded decisions/clarifications]
- **Blocked:** [Requirements waiting on backend/product/security/evidence decisions]
- **Priority/release view:** [Must/Should/Could/Won't this release; release baseline status]
- **Main risks:** [Highest-impact items]
- **Overall readiness:** [Ready / Ready with conditions / Not ready / Evidence insufficient]

## 2. System, backend capability, and discovery coverage

### 2.1 System and capability map

| Capability ID | Business capability | Purpose/outcome | Relevant modules/boundaries | Supported operations | Dependencies | User need/workflow | Evidence | Confidence |
|---|---|---|---|---|---|---|---|---|

Add a short narrative of module responsibilities and important boundaries. Do not paste a raw directory listing.

### 2.2 Backend Discovery Coverage Matrix

| Coverage ID | Dimension/item | Scope disposition | Inspection status | Sources/paths inspected | Behavior traced | Related IDs | Limitations/impact |
|---|---|---|---|---|---|---|---|

Summarize the two independent dimensions separately. Do not mix scope disposition with inspection status.

**Scope disposition counts (by discovery dimension):**

| Dimension | In scope | Out of scope | Not relevant to UI | Unknown scope |
|---|---:|---:|---:|---:|
| [Dimension] | | | | |

**Inspection status counts (by discovery dimension):**

| Dimension | Complete | Partial | Not inspected | Blocked | Not found after bounded search |
|---|---:|---:|---:|---:|---:|
| [Dimension] | | | | | |

Explain the denominator and counting rule for each percentage. `Unknown scope` is not an inspection status. `Not found after bounded search` is not proof that a capability does not exist outside the recorded search boundary. List material exclusions and uninspected areas.

### 2.3 Operation inventory and disposition

| OPR ID | Operation/interface | Consumer/disposition | Capability/workflow | Inspection status | CTR ID(s)/readiness | Evidence | Notes |
|---|---|---|---|---|---|---|---|

Allowed dispositions: UI-relevant, system-to-system, internal orchestration, not user-facing by policy, unknown.

## 3. Domain concepts and lifecycle

| Domain ID | Business concept | Meaning | Key attributes | Relationships | Source of truth | Evidence |
|---|---|---|---|---|---|---|

### Lifecycle transitions

| State ID | Current state | Trigger | Preconditions | Next state | Actor/permission | Side effects | Evidence |
|---|---|---|---|---|---|---|---|

Call out prohibited transitions, irreversible actions, and compensation/reversal behavior.

## 4. Actors and permissions

| Actor ID | Actor/role | Business responsibility | Resource scope | Evidence | Confidence |
|---|---|---|---|---|---|

### Permission matrix

| Actor | Resource/action | View | Create | Edit | Submit | Approve/reject | Cancel/delete | Conditions/evidence |
|---|---|---|---|---|---|---|---|---|

Use `Allowed`, `Denied`, `Conditional`, or `Unknown`; explain every conditional or unknown result.

## 5. User needs and workflows

### User need and validation register

| Need ID | User group | Need/outcome | Validation ID/status | Validation basis | Scope/limitations | Owner |
|---|---|---|---|---|---|---|

### WF-[###] — [Workflow name]

- **User outcome:** [Goal]
- **Primary actor:** [Actor]
- **Validation status:** [Confirmed / Disputed / Unvalidated / Not applicable; source]
- **Preconditions:** [Conditions]
- **Entry point:** [How the user starts]
- **Main path:** [Numbered user actions and system responses]
- **Alternative paths:** [Branches]
- **Business rules:** [Rules and validations]
- **State changes:** [From → trigger → to]
- **Timing:** [Immediate/asynchronous/external/partial/unknown]
- **Failure and recovery:** [What can fail and what the user can do]
- **Backend mapping:** [OPR/CTR references]
- **Evidence:** [EVD references]
- **Acceptance criteria:** [AC references]
- **Priority/release:** [MoSCoW and release target]

## 6. Information architecture

Describe proposed navigation and grouping in terms of user tasks. Explain important grouping decisions and any role-based visibility. If a diagram is unavailable, provide a concise hierarchy. Link each area to workflow IDs.

## 7. Screen catalogue

| Screen ID | Screen name | User task | Primary actor | Entry point | Main data/actions | Key states | Workflow | Priority/release | Evidence |
|---|---|---|---|---|---|---|---|---|---|

## 8. Screen specifications

Repeat for each screen.

### SCR-[###] — [Screen name]

**Purpose:** [Why this screen exists]  
**Primary actor:** [Actor]  
**Entry conditions:** [Context/prerequisites]  
**Related workflows:** [WF IDs]  
**Priority/release:** [MoSCoW / release]

#### Information displayed

| Element/field | Meaning | Source/FLD ID | Display format | Visibility rule | Editable? | Evidence |
|---|---|---|---|---|---|---|

#### Available actions

| Action ID | User action | Actor/permission | Record-state condition | Preconditions | Confirmation | Result/navigation | OPR/CTR | Evidence |
|---|---|---|---|---|---|---|---|---|

#### Input and validation rules

| Field ID | Field/FLD ID | Field meaning | Requiredness/null semantics | Allowed values/constraints | Default | Conditional rules | Error behavior | Evidence |
|---|---|---|---|---|---|---|---|---|

#### Interaction states

| State ID | Trigger/condition | UI response | User recovery/next step | Evidence |
|---|---|---|---|---|

#### Navigation and safety

- Unsaved changes: [Expected behavior]
- Destructive actions: [Confirmation/undo/irreversibility]
- Concurrent changes: [Conflict handling]
- Permission loss/session expiry: [Behavior]
- Session renewal/revocation: [Behavior and re-authentication conditions]
- Data freshness/cache invalidation: [Behavior, source of truth, stale-data handling]
- Live updates/reconnection: [Ordering, duplicate/gap handling, resynchronization where applicable]
- Sensitive data: [Masking/visibility]
- Unknown action outcome: [Safe status verification/retry handling]

#### Screen acceptance criteria

- [ ] [AC ID and Given/When/Then outcome]
- [ ] [Permission/state behavior]
- [ ] [Error/empty/success/conflict behavior]

## 9. Backend/UI contract catalogue

### 9.1 Contract mapping summary

| CTR ID | OPR ID | UI requirement/action | Interface/boundary ID | Contract status | Boundary suitability | Auth scope | Timing/retry/idempotency | Evidence |
|---|---|---|---|---|---|---|---|---|

### 9.2 Operation contract detail

Repeat for every UI-relevant operation, following `08-frontend-contract-readiness.md`.

**OPR-[###] — [Operation inventory item]**

- Operation purpose and actual interface: [Description/source]
- Consumer/disposition: [UI-relevant / system-to-system / internal / policy-excluded / unknown]
- Related contracts: [CTR IDs]

**CTR-[###] — [Contract/readiness assessment for intended use]**

- Purpose and intended consumer: [Description]
- Workflow/screen/action: [IDs]
- Boundary/exposure: [Public/external/internal/system-to-system/unknown]
- Authentication and authorization: [Actor, resource scope, tenant/org/owner rules]
- Request semantics: [Inputs, requiredness, defaults, nullability, formats]
- Response semantics: [Result meaning, identifiers, nullability, partial outcomes]
- Validation: [Rules and authoritative enforcement]
- Errors: [Types/codes and recovery]
- Query behavior: [Search/filter/sort/pagination, if applicable]
- Concurrency/idempotency: [Conflict and duplicate behavior]
- Async/timing/side effects: [Completion and status]
- Operational limits: [Only evidenced limits]
- Evidence and limitations: [EVD IDs]
- Readiness: [Ready / Conditional / Blocked / Not applicable; rationale]

### 9.3 Field dictionary

`FLD` records identify field semantics within a specific contract assessment and direction. They are not automatically shared merely because two APIs use the same technical field name.

| FLD ID | OPR/CTR/direction | Technical name | Business meaning | Type/semantics | Requiredness | Null/default | Format/constraints | Allowed values | Validation/mutability/visibility | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|

## 10. Integration boundary assessment

| Boundary ID | Intended UI use | OPR/CTR IDs | Exposure/stability | Authorization/data scope | Task fit/error/recovery | Suitability | Conditions/risks | Evidence |
|---|---|---|---|---|---|---|---|---|

Allowed suitability: Suitable, Suitable with conditions, Not suitable, Unknown. Explain any proposed integration change as an option tied to a user task; do not prescribe an architecture without evidence.

## 11. UI state and error catalogue

| ID | State/error | Trigger | User-facing meaning | Required UI response | Recovery path | Retry safe? | Related screens/workflows/contracts | Evidence |
|---|---|---|---|---|---|---|---|---|

## 12. Cross-cutting and non-functional requirements

### Applicability screening

| Screening ID | Area | Applies? | Scope | Source/standard/decision | Status | Evidence/owner |
|---|---|---|---|---|---|---|

### Requirements

| Requirement ID | Area | Requirement | Applies to | Source/decision | Measure/acceptance | Priority/release | Status |
|---|---|---|---|---|---|---|---|

Consider security, privacy, accessibility, localization, date/time/currency semantics, performance, responsiveness, supported environments, session lifecycle, client data lifecycle/cache freshness, offline/synchronization, real-time updates, auditability, notifications, files/exports, regulatory/contractual constraints, and operational support. Do not invent numeric targets or compliance obligations.

## 13. Traceability matrix

| Need/validation | Capability | Workflow | Screen/action | UI requirement | OPR/CTR/rule | Evidence/decision | Acceptance | Change impact | Priority/release |
|---|---|---|---|---|---|---|---|---|

### Bidirectional reconciliation summary

- Unmapped UI-relevant operations: [IDs/reasons]
- Requirements without needs/workflows or approved policy sources: [IDs]
- Screens without workflows/rationale: [IDs]
- Acceptance criteria without requirements: [IDs]
- Requirements without evidence/decision: [IDs]
- Dangling/duplicate/contradictory IDs: [IDs]
- Missing or duplicate canonical UIR/EVD/AC records: [IDs]
- Unresolved change-impact links: [CHG IDs]
- Reconciliation result: [Pass/Conditional/Fail]

## 14. Gaps, risks, assumptions, and decisions

| ID | Type | Affected IDs | Description | Evidence/conflict | Impact | Severity | Blocks delivery? | Owner | Needed decision/action | Status |
|---|---|---|---|---|---|---|---|---|---|---|

List assumptions separately and give each an expiry/review condition where possible. Distinguish missing evidence from confirmed defects.

## 15. Prioritized requirements and release plan

| Requirement ID | MoSCoW | Release target | Rationale | Dependencies | Blocks | Risk if deferred | Approval/source |
|---|---|---|---|---|---|---|---|

Release targets: MVP/Release 1, Next release, Later, Out of scope, Unassigned. MoSCoW and release placement must not be inferred from implementation effort. State whether the release baseline is approved or provisional.

## 16. Acceptance and handoff readiness

### Buildable scope

[Requirements with Ready contracts/boundaries, sufficient evidence, permissions, and acceptance criteria.]

### Conditional scope

[Requirements that may proceed only after listed decisions/clarifications.]

### Blocked scope

[Requirements that must not be implemented until blockers are resolved.]

### Handoff checklist

- [ ] Scope, exclusions, source revision, and discovery coverage are explicit.
- [ ] UI-relevant operations have dispositions and contract-readiness statuses.
- [ ] User workflows have validation statuses; unvalidated needs are not presented as confirmed.
- [ ] Screen catalogue is linked to user workflows.
- [ ] Actions map to supported operations/rules or explicit backend gaps.
- [ ] Permissions, resource scope, and record states are specified.
- [ ] Fields include meaning, nullability, requiredness, editability, and validation as applicable.
- [ ] Contract semantics include errors, retries, idempotency, concurrency, and async outcomes where applicable.
- [ ] Integration boundaries have suitability decisions.
- [ ] Success, empty, loading, failure, conflict, and unknown-outcome states are covered where applicable.
- [ ] Security, privacy, accessibility, localization, performance, compatibility, and operational applicability are addressed.
- [ ] Requirements are prioritized and release placement/dependencies are explicit or Unassigned.
- [ ] Acceptance criteria use Given/When/Then and are testable.
- [ ] Bidirectional traceability has no unexplained orphans/dangling IDs.
- [ ] Open decisions have owners or are explicitly unassigned.
- [ ] Buildable, conditional, blocked, and out-of-scope items are separated.

### Quality gate results

| Gate | Status (Pass/Conditional/Fail/N/A) | Evidence | Open items |
|---|---|---|---|

### Final readiness decision

[Ready / Ready with conditions / Not ready / Evidence insufficient] — [Reasoning, scope boundary, and affected features]


## 17. Existing UI and user validation (when applicable)

Use `references/14-existing-ui-and-user-validation.md`.

### User need validation register

| NEED ID | Actor/segment | Desired outcome | VAL ID/status | Evidence | Sample/context/limitations | Owner |
|---|---|---|---|---|---|---|

### Existing UI inventory and divergence

| CUI ID | Current UI item/behavior | Actor/context | Backend OPR/CTR/FLD | NEED/VAL/EVD | Target SCR/UIR | Disposition | Impact/required action |
|---|---|---|---|---|---|---|

Dispositions: Supported, Supported with conditions, Unsupported by backend, Conflicts with backend rules, Unvalidated user need, Redundant/obsolete, Unknown.

## 18. Change impact and project-slice governance (when applicable)

Use `references/12-change-impact-and-large-project-governance.md`.

### Change control baseline

| CHG ID | Baseline revision/pack | Target revision | Change source | Scope | Approval status | Comparison method | Limitations |
|---|---|---|---|---|---|---|---|

### Change impact register

| CHG ID | Changed source/revision | Affected ID | Impact type | Before | After | UI consequence | Required action | Readiness effect | Owner/status |
|---|---|---|---|---|---|---|---|---|---|

### Project slice index

| SLI ID | Bounded context/user outcome | Included scope | Exclusions | Owner | Dependencies on other slices | Coverage status | Pack link |
|---|---|---|---|---|---|---|---|

## 19. Requirements pack validation report

Use `references/13-requirements-pack-validator.md`.

| Field | Result |
|---|---|
| Pack version/source baseline | [Exact version/revision] |
| Validation date | [Date] |
| Method | [Automated tool/version or Manual protocol] |
| Scope | [Whole pack/slices] |
| Structural/reference checks | [Pass/Warning/Fail/Not run + exceptions] |
| Requirement/evidence/acceptance checks | [Pass/Warning/Fail/Not run + exceptions] |
| Contract/workflow/readiness checks | [Pass/Warning/Fail/Not run + exceptions] |
| Counts | [Records, duplicate IDs, dangling references, orphan UIR/AC/OPR, blockers, warnings] |
| Limitations | [Checks not performed or not automatable] |
| Overall result | [Pass/Conditional/Fail/Not run] |

Do not label a manually reviewed pack as automated. Do not report Pass for checks that were Not run.
