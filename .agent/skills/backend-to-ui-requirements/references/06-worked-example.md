# Worked Example — Fictional Service Request System

This example is fictional and demonstrates the reasoning pattern only. It is not a recommendation for a specific product or a claim about any real backend.

## 1. Observed backend evidence

Assume repository inspection finds:

- A `CreateRequest` application operation that accepts a customer reference, request category, description, and optional supporting document reference.
- A domain rule that a request begins in `Draft` and can be submitted only when category and description are valid.
- A `SubmitRequest` operation that transitions `Draft` to `Submitted` and records the submitting actor and time.
- A review policy that permits assigned reviewers to view and decide submitted requests.
- A `DecideRequest` operation that accepts `Approve` or `Reject`; rejection requires a reason.
- A test proving that an unassigned reviewer cannot decide a request.
- No evidence of a customer-facing operation to edit a request after submission.

Assign evidence references such as `EVD-001` through `EVD-006` to the actual inspected sources in a real project.

## 2. What can be concluded

| Finding | Classification | Why |
|---|---|---|
| A request can be drafted | Verified | A create operation and domain behavior exist |
| A draft can be submitted after validation | Corroborated | Operation and state rule/tests agree |
| Only assigned reviewers may decide | Verified for the tested scope | Policy/test establish the assignment condition |
| Rejection requires a reason | Verified | Decision contract/domain rule establishes it |
| Customers can edit after submission | Unconfirmed / not supported by evidence | No such operation or rule was found; absence in inspected scope should be reported carefully |

Do not add an edit action to the submitted request UI based on convention.

## 3. Derived workflows

### WF-001 — Create and submit a request

- Actor: customer or other confirmed request creator.
- Main path: open new request → enter category and description → optionally attach a supported document → save draft → review details → submit.
- Rule: submission is allowed only when required fields pass validation.
- Result: request becomes `Submitted` and records actor/time.
- Failure paths: field validation failure; submission failure; uncertain timeout outcome.
- Backend mapping: `CreateRequest`, `SubmitRequest`.

### WF-002 — Review an assigned request

- Actor: assigned reviewer.
- Main path: open assigned queue → select request → inspect details → approve or reject.
- Rule: only assigned reviewers can decide; rejection requires a reason.
- Result: request transitions to the outcome state supported by the domain contract.
- Failure paths: assignment changed, request state changed, forbidden decision, or dependency failure.
- Backend mapping: reviewer query plus `DecideRequest`.

## 4. Derived screen catalogue

| Screen | User task | Why it exists |
|---|---|---|
| `SCR-001` Request list | Find and track requests | A user needs a collection view if list/query capability is confirmed |
| `SCR-002` Create request | Enter request information | Supports the create-draft task |
| `SCR-003` Request details | Inspect a request and its status | Supports review and tracking |
| `SCR-004` Assigned review queue | Find work assigned to the reviewer | Only include if a query for assigned work is confirmed |
| `SCR-005` Review decision interaction | Approve or reject with the required reason | Enforces assignment and rejection rules |

Note: a list or queue screen is conditional if the required read/query capability has not been confirmed. It must not be invented just because it is a common pattern.

## 5. Example UI requirements

**UIR-001 — Draft creation**  
When an authorized request creator starts a new request, the interface shall provide the fields supported by the create contract and identify which fields are required. The interface shall preserve optionality as defined by the backend contract. [EVD-001]

**UIR-002 — Submission eligibility**  
For a draft request, the interface shall allow submission only when the required values are present and valid according to the confirmed business rules. The backend remains authoritative and any server-side rejection shall be presented as a recoverable validation or business-rule outcome where possible. [EVD-002, EVD-003]

**UIR-003 — Assigned reviewer action**  
The interface shall offer decision actions only to a reviewer who is authorized for the request. It shall handle a permission rejection if assignment changes after the request is displayed. [EVD-004, EVD-005]

**UIR-004 — Rejection reason**  
When a reviewer chooses to reject a request, the interface shall require a reason before submission and present any server-side reason validation clearly. [EVD-006]

**GAP-001 — Post-submission correction**  
The inspected backend evidence does not establish a supported edit, recall, or amendment workflow after submission. The product owner must decide whether submitted information is immutable or whether an amendment capability is required. Do not show post-submission editing until this is resolved.

## 6. Example state and error coverage

| Condition | Required interface behavior |
|---|---|
| Request list still loading | Show a loading state without implying that no requests exist |
| No requests found | Distinguish an empty collection from a failed query |
| Invalid description/category | Explain the field correction needed |
| Reviewer assignment revoked | Stop the decision and refresh or leave the restricted context safely |
| Request already decided elsewhere | Explain that the record changed and reload its current state |
| Submission timeout with unknown outcome | Check current request status before offering a potentially duplicate submission |
| Rejection without reason | Prevent submission and identify the required reason field |

## 7. Why this example matters

The analyst did not map each backend operation to a screen. Instead, the analyst:
1. verified operations and domain rules;
2. reconstructed the tasks and actors;
3. derived only the screens necessary for those tasks;
4. expressed behavior in state- and permission-aware requirements;
5. isolated an unsupported workflow as a decision/gap; and
6. preserved links from requirements to evidence.


## 8. Example coverage, contract, validation, and delivery controls (v1.1.0)

The following records illustrate the new controls. In a real analysis, source paths and outcomes must come from the inspected project; these IDs and values remain fictional.

### Discovery coverage excerpt

| Coverage ID | Item | Scope | Inspection status | Related items | Limitation |
|---|---|---|---|---|---|
| `COV-001` | Request create/submit operations | In scope | Complete | `OPR-001`, `OPR-002`, `WF-001` | Request flow inspected |
| `COV-002` | Assigned-review query | In scope | Partial | `OPR-003`, `WF-002` | Pagination behavior not established |
| `COV-003` | Post-submission amendment | Unknown scope | Not found after bounded search | `GAP-002` | Search boundary and sources must be named in a real report |

The analyst must not infer that no amendment capability exists everywhere merely because it was not found in the inspected sources.

### Contract readiness excerpt

| Operation | Intended use | Readiness | Reason |
|---|---|---|---|
| `OPR-001 CreateRequest` | Create a draft | Conditional | Request fields and validation are evidenced; duplicate behavior after timeout is not established |
| `OPR-002 SubmitRequest` | Submit a draft | Blocked for blind retry | Result transition is evidenced; no safe idempotency/status-reconciliation behavior is established |
| `OPR-003 AssignedReviewQuery` | Populate reviewer queue | Conditional | Assignment filtering is evidenced; pagination and stable ordering need confirmation |

A contract can be suitable for a limited use and blocked for another. Do not turn unknown retry behavior into a frontend retry instruction.

### Stakeholder validation and priority excerpt

| Need/workflow | Validation | Priority | Release | Rationale |
|---|---|---|---|---|
| `NEED-001` / `WF-001` Create and submit request | Unvalidated | Unassigned | Unassigned | Backend behavior is demonstrated, but no stakeholder approval or release baseline was provided |
| `NEED-002` / `WF-002` Review assigned request | Confirmed only if an approved product/stakeholder source exists | Must only if core release outcome depends on it | Unassigned until release approval | Priority requires an authorized scope decision |

### Example Given/When/Then acceptance criterion

**AC-022 — Reject a duplicate/uncertain submission safely**

Given a user submitted a request and the response outcome is unknown, when the user returns to the workflow, then the interface shall use a verified status/reconciliation capability before offering a repeat submission. If that capability is not available, the repeat action remains blocked and the contract gap is escalated.

### Traceability reconciliation excerpt

| Item class | Reconciliation result |
|---|---|
| UI requirements | Each must link to a workflow, contract/gap, evidence/decision, acceptance criterion, priority, and release state |
| UI-relevant operations | Each must map to a workflow/requirement or explicit non-use disposition |
| Screens | Each must map to a workflow or documented rationale |
| Acceptance criteria | Each must map back to at least one requirement |
| Discovery items | Partial/unknown items must remain visible in the coverage summary |

The example demonstrates controls only; it does not imply that its fictional backend satisfies them.

## 9. Complete evidence-to-handoff walkthrough (v1.2.0)

This expanded walkthrough demonstrates the canonical records and their relationships. All records below are fictional. The example source locations are illustrative labels, not claims about a real repository. In an actual analysis, replace them with exact inspected paths, symbols, revisions, and source limitations.

### 9.1 Canonical evidence register excerpt

| EVD ID | Source/location (illustrative) | Observed fact | Scope/limitation |
|---|---|---|---|
| `EVD-001` | Application operation `CreateRequest` | Creates a draft request from customer reference, category, description, and optional document reference | Establishes the create operation and inputs; does not prove a user need or list capability |
| `EVD-002` | Request domain rule and validation test | New requests start in `Draft`; category and description must be valid before submission | Applies to the examined request type and validation path |
| `EVD-003` | Application operation `SubmitRequest` and state test | A valid draft can transition to `Submitted` and record actor/time | Does not establish safe retry after a lost response |
| `EVD-004` | Review authorization policy | Assigned reviewers may view/decide requests in the policy scope | Scope is limited to the inspected policy and request type |
| `EVD-005` | Authorization test for `DecideRequest` | An unassigned reviewer is denied the decision operation | Proves the tested denial case; does not prove every route/query is filtered identically |
| `EVD-006` | Decision operation/domain validation | Decision accepts `Approve` or `Reject`; rejection requires a reason | Does not by itself establish every response or concurrency semantic |

### 9.2 Canonical operation, contract, and field records

| ID | Canonical record | Disposition/readiness | Evidence |
|---|---|---|---|
| `OPR-001` | `CreateRequest` | UI-relevant command | `EVD-001` |
| `CTR-001` | `CreateRequest` contract for the draft-creation use | Conditional: the create input is understood; duplicate/unknown-outcome recovery is not established | `EVD-001` |
| `OPR-002` | `SubmitRequest` | UI-relevant command | `EVD-003` |
| `CTR-002` | `SubmitRequest` contract for first submission and recovery | Blocked for safe retry/recovery after unknown outcome; do not offer blind resubmission | `EVD-002`, `EVD-003` |
| `OPR-003` | `DecideRequest` | UI-relevant command | `EVD-004`, `EVD-005`, `EVD-006` |
| `CTR-003` | `DecideRequest` contract for assigned reviewer decision | Conditional: assignment and rejection reason are established; result confirmation/concurrency details need verification | `EVD-004` through `EVD-006` |
| `OPR-004` | Assigned-review query | Candidate operation, inspection partial | Pagination and stable ordering not established in the fictional evidence |
| `CTR-004` | Assigned-review queue contract for the UI use | Blocked for a complete queue specification until query semantics and scope are confirmed | [Evidence required] |

Example field records (abbreviated):

| FLD ID | CTR | Direction/name | Business meaning | Semantics/status |
|---|---|---|---|---|
| `FLD-001` | `CTR-001` | Request: `category` | Request category | Required before submit; exact allowed values must be recorded from the real contract |
| `FLD-002` | `CTR-001` | Request: `description` | User-provided request description | Required before submit; length/format constraints must be evidenced |
| `FLD-003` | `CTR-001` | Request: `customer_reference` | Customer context | Whether user-selectable or system-provided must be confirmed |
| `FLD-004` | `CTR-001` | Request: `document_reference` | Optional supporting document reference | Upload/scan/access behavior requires separate evidence if exposed |
| `FLD-006` | `CTR-003` | Request: `decision` | Approval or rejection choice | Allowed values: `Approve`, `Reject` |
| `FLD-007` | `CTR-003` | Request: `reason` | Explanation for rejection | Required when decision is `Reject` |

No response identifier is assigned an `FLD` ID in this example because the fictional evidence above does not establish one; confirm the response contract before creating the field record. The use of a separate `FLD` for request and response semantics is intentional. Do not reuse one field ID merely because names match.

### 9.3 Need, workflow, screen, and requirement chain

| Record | Example definition | Validation/readiness |
|---|---|---|
| `NEED-001` | A request creator needs to submit a service request | User need is Unvalidated because no interview, observation, or approved product decision is included in the evidence above |
| `VAL-001` | Validation record for `NEED-001` | Unvalidated; required follow-up is product/stakeholder/user confirmation |
| `CAP-001` | Service request intake and review | Backend capability is evidenced, but user demand is a separate question |
| `WF-001` | Create and submit a request | Main path is technically reconstructable; user validation remains Unvalidated |
| `WF-002` | Review an assigned request | Authorization and decision constraints are evidenced; queue/query path remains incomplete |
| `SCR-001` | Request creation | Proposed only to support `WF-001`; do not call approved until need validation and product scope are confirmed |
| `SCR-002` | Request details/review | Conditional because assigned-review query and result semantics need confirmation |

### 9.4 Canonical UI Requirements Register excerpt

| UIR ID | Requirement | Need/workflow | Screen/action | Backend mapping | Evidence | AC | Priority/release/status |
|---|---|---|---|---|---|---|---|
| `UIR-001` | The request creator shall be able to enter category and description values supported by the create contract, with requiredness and constraints shown accurately | `NEED-001`, `WF-001` | `SCR-001` | `OPR-001`, `CTR-001`, `FLD-001`, `FLD-002` | `EVD-001`, `EVD-002` | `AC-001` | Unassigned / Unassigned / Conditional pending need validation and contract details |
| `UIR-002` | Submission shall be available only when the request satisfies the confirmed submission rules; the server remains authoritative | `WF-001` | `SCR-001` | `OPR-002`, `CTR-002` | `EVD-002`, `EVD-003` | `AC-002`, `AC-003` | Unassigned / Unassigned / Blocked for unknown-outcome retry |
| `UIR-003` | A decision action shall be offered only when the actor is currently authorized for the request; denial after load shall stop the action and protect restricted data | `WF-002` | `SCR-002` | `OPR-003`, `CTR-003`, authorization rule | `EVD-004`, `EVD-005` | `AC-004` | Unassigned / Unassigned / Conditional pending response/concurrency details |
| `UIR-004` | When rejecting a request, the reviewer shall provide a reason before decision submission | `WF-002` | `SCR-002` | `OPR-003`, `CTR-003`, `FLD-007` | `EVD-006` | `AC-005` | Unassigned / Unassigned / Conditional pending response/concurrency details |

### 9.5 Acceptance Criteria Register excerpt

**AC-001 — Required request details**

- **Given** an authorized request creator opens the creation flow,
- **When** the creator enters a category and description,
- **Then** the interface shall validate and present those values according to the evidenced contract rules, and shall not invent additional required fields.

**AC-002 — Submission eligibility**

- **Given** a request is in `Draft`,
- **When** the creator attempts to submit it,
- **Then** the interface shall enable the action only when known submission prerequisites are satisfied and shall still handle authoritative server-side rejection.

**AC-003 — Unknown submission outcome**

- **Given** a submission request was sent but the client did not receive a definitive result,
- **When** the user returns to the workflow,
- **Then** the interface shall not blindly repeat the command; it shall use a verified status/reconciliation operation if one exists, otherwise keep repeat submission blocked and expose the contract gap.

**AC-004 — Assignment revoked after load**

- **Given** an assigned reviewer has loaded a request,
- **When** the assignment is revoked before the reviewer submits a decision,
- **Then** the backend denial shall be handled without presenting the decision as successful or exposing restricted details.

**AC-005 — Rejection reason required**

- **Given** an authorized reviewer selects `Reject`,
- **When** the reviewer attempts to submit without a reason,
- **Then** the interface shall prevent the incomplete submission and identify the reason field; the backend remains authoritative.

### 9.6 Evidence-to-handoff trace row

| Need/validation | Workflow | Screen/action | UI requirement | Operation/contract/rule | Evidence | Acceptance | Priority/release |
|---|---|---|---|---|---|---|---|
| `NEED-001` / `VAL-001` Unvalidated | `WF-001` | `SCR-001` / Submit | `UIR-002` | `OPR-002`, `CTR-002`, submission lifecycle rule | `EVD-002`, `EVD-003` | `AC-002`, `AC-003` | Unassigned / Unassigned |

### 9.7 Example validator report

| Check | Result | Notes |
|---|---|---|
| ID structure and uniqueness | Pass (illustrative) | Example IDs are unique within this excerpt; a full pack-wide check is still required |
| References in excerpt | Warning | `CTR-004` requires evidence and `WF-002` queue mapping remains incomplete |
| UIR-to-AC mapping | Pass (illustrative) | Each shown UIR links to at least one AC |
| User need validation | Warning | `NEED-001` remains Unvalidated |
| Contract/readiness consistency | Conditional | Unknown retry, queue, response, and concurrency semantics remain blockers/conditions |
| Overall pack result | Not ready for full implementation handoff | This excerpt is deliberately incomplete and must not be represented as a passed full pack |

This walkthrough shows a full trace path for selected behaviors while retaining the distinction between backend proof, user validation, contract readiness, and release approval.
