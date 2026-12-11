# Backend Discovery Coverage Standard

## 1. Purpose

The coverage matrix prevents a polished report from implying that the backend was comprehensively analyzed when only a subset was inspected. It makes the discovery boundary, denominator, omissions, and remaining investigation work reviewable.

This matrix is mandatory for every analysis. A focused analysis may have a small inventory; a large system may split it by bounded context/module. Do not replace the matrix with a claim such as "reviewed the repository".

## 2. Inventory dimensions

Create inventory items for the in-scope portions of these dimensions, as applicable:

| Dimension | Minimum inventory items |
|---|---|
| Runtime and entry points | External interfaces, application entry points, scheduled triggers, event consumers, command interfaces |
| Business modules | Modules/bounded contexts, responsibilities, dependencies, ownership boundaries |
| Operations | UI-relevant queries/commands, public interfaces, internal interfaces, system-to-system operations |
| Domain | Main domain concepts, lifecycle owners, invariants, calculations |
| Authorization | Authentication entry points, policies/guards, tenant/organization/owner/resource scopes, service-level checks |
| Data | Persistence areas, source-of-truth ownership, constraints, sensitive data classifications |
| Integration | External services, connectors, events, queues, callbacks, file/storage services |
| Async and operational | Jobs, retries, schedules, failure handling, status queries, notifications |
| Configuration | Feature flags, environment-dependent behavior, runtime policies affecting capability |
| Verification sources | Tests, fixtures, API specifications, product documents, operational documentation, existing UI |

Inventory at the level that can affect user behavior or delivery. Do not catalogue every file merely to inflate coverage.

## 3. Scope and inspection status model

Every inventory item must have both a **scope disposition** and an **inspection status**.

### Scope disposition

- **In scope:** must be inspected to the depth required by the affected user workflows.
- **Out of scope:** deliberately excluded, with reason and approving/context source when available.
- **Not relevant to UI:** identified and explicitly classified as internal/system-to-system or otherwise not supporting the target UI scope.
- **Unknown scope:** relevance cannot yet be determined; do not silently exclude it.

### Inspection status

- **Complete:** the item was inspected to a depth sufficient for the stated conclusion; evidence and limits are recorded.
- **Partial:** only part of the item or behavior was inspected; remaining portion is identified.
- **Not inspected:** identified but not examined.
- **Blocked:** inspection could not proceed because access, source, environment, or dependency was unavailable.
- **Not found after bounded search:** a documented search was performed within a stated boundary and no item was found. This is not equivalent to not inspecting the area.

Never use `Complete` merely because a file/module was opened. Record what behavior was actually traced.

## 4. Required coverage record

Use one row per meaningful inventory item. Split an item when its inspection status differs across operations or concerns.

| Field | Required content |
|---|---|
| Coverage ID | Stable ID, e.g. `COV-001` |
| Dimension | Runtime, module, operation, domain, authorization, data, integration, async, configuration, verification |
| Item | Name and concise purpose |
| Scope disposition | In scope / Out of scope / Not relevant to UI / Unknown scope |
| Inspection status | Complete / Partial / Not inspected / Blocked / Not found after bounded search |
| Paths/sources | Exact paths, symbols, documents, tests, or environment examined |
| Behavior traced | What was actually followed or verified |
| Related IDs | `CAP`, `OPR`, `ACT`, `DOM`, `CTR`, `GAP`, `EVD`, `WF` IDs |
| Limitation/remaining work | Specific unexamined behavior or reason for block |
| Impact | Which workflow, contract, screen, or readiness decision is affected |
| Reviewer/owner | Name/role only when known |

## 5. Operation inventory and disposition

Every discovered interface/operation must receive one disposition:

- **UI-relevant:** a candidate for a user workflow; must receive an operation contract record.
- **System-to-system:** used by another system/connector, not directly by the UI; record its consumer and why it is excluded.
- **Internal orchestration:** internal behavior with no direct UI contract; link it to a capability or mark its technical role.
- **Not user-facing by policy:** intentionally unavailable to the target user; cite the policy/decision if known.
- **Unknown:** insufficient information to classify; remains an open discovery item.

A route or method is not a capability by itself. The disposition is about the operation's role, not merely its visibility.

## 6. Coverage reporting and denominator rules

Report scope disposition and inspection status as separate dimensions. `Unknown scope` is a scope disposition, not an inspection status. Include `Not found after bounded search` in inspection counts.

**Scope disposition counts:**

| Dimension | In scope | Out of scope | Not relevant to UI | Unknown scope |
|---|---:|---:|---:|---:|
| UI-relevant operations | 18 | 2 | 4 | 1 |
| Authorization paths | 7 | 1 | 0 | 0 |

**Inspection status counts for in-scope items:**

| Dimension | Complete | Partial | Not inspected | Blocked | Not found after bounded search |
|---|---:|---:|---:|---:|---:|
| UI-relevant operations | 14 | 2 | 1 | 1 | 0 |
| Authorization paths | 5 | 1 | 1 | 0 | 0 |

The figures above are illustrative only. Unknown-scope items remain visible in the first table and are not silently counted as excluded. Out-of-scope and Not-relevant-to-UI items are excluded from the in-scope inspection denominator; record whether they were inspected enough to justify their disposition.

A percentage may be reported only when:
1. the inventory denominator is bounded and reconciled;
2. the scope disposition for every item is recorded;
3. the inspection numerator rule is stated (normally Complete in-scope items);
4. Partial, Not inspected, Blocked, and Not found after bounded search counts are shown separately;
5. Unknown-scope, Out-of-scope, and Not-relevant-to-UI counts remain separate; and
6. the percentage is not presented as proof that the repository contains no undiscovered items.

If the inventory denominator is not reliable, report qualitative coverage and explicitly say that no defensible percentage can be calculated. Never infer completeness from the number of files inspected.

This is an inventory summary, not a claim that 100% of all backend behavior is known.

## 7. Discovery exit criteria

The discovery phase may be marked **Complete for the stated scope** only when:
- The scope boundary and exclusions are recorded.
- Each identified in-scope item has an inspection status.
- All known UI-relevant operations have been inventoried and linked to a capability/workflow or a discovery gap.
- Unknown-scope items that could affect a major workflow have been resolved or explicitly block/condition that workflow.
- Authorization, asynchronous, integration, and data ownership areas relevant to the workflows have been examined or disclosed as limitations.
- The coverage summary and residual gaps appear in the requirements pack.

A project-level analysis can still be delivered as **Partial**. Do not force a false all-or-nothing result: uninspected areas must narrow the readiness claim for the affected requirements, not be concealed.

## 8. Large repository strategy

For large systems:
1. Start with entry points, module boundaries, manifests, routes, operation registrations, and dependency maps to establish an inventory.
2. Prioritize by user workflows and business risk, not file count.
3. Inspect high-risk operations and their full execution paths first.
4. Sample only when explicitly labelled as sampling; document selection and limits.
5. Separate module-level coverage from operation-level coverage.
6. Maintain stable IDs across iterations and append newly discovered items rather than silently replacing the inventory.
7. Re-run reconciliation when the repository revision or scope changes.

## 9. Readiness impact

- A blocked or partial discovery item that affects a primary workflow prevents that workflow from being labelled Ready.
- An out-of-scope item does not block the stated scope, but its exclusion must be visible.
- An item classified as Not relevant to UI does not require a UI contract, but its disposition must be defensible.
- An unknown-scope item must not be treated as excluded.
- A small, bounded, fully inspected module can be Ready even when the whole repository was not analyzed, provided the report explicitly limits its claim to that module.
