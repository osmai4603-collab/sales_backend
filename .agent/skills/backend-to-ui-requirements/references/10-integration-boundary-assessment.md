# Backend/UI Integration Boundary Assessment

## 1. Purpose

A backend may expose operations that are technically callable but unsuitable for direct UI consumption. This assessment checks whether each proposed integration boundary is safe, stable, coherent, and sufficient for the user task. It does not mandate a particular architecture or technology.

## 2. Assess the intended use, not only the interface

For each proposed UI integration, record:
- Boundary ID (`BND-###`), operation/contract IDs, consuming workflow and screen.
- Intended user/actor and resource/tenant scope.
- Whether the interface is public, authenticated external, internal, system-to-system, or unknown.
- Whether the interface is documented and stable/versioned, and what evidence supports that claim.
- Whether the response/request shape supports the user task without exposing internal implementation details.
- Whether the UI must orchestrate multiple operations or combine data from multiple business areas.
- Whether permission checks and resource scoping are enforced at the boundary and again where needed in business logic.
- Whether errors, validation, partial results, async outcomes, and retries are meaningful to the UI.
- Whether the interface has known performance, rate, payload, or availability constraints.
- Whether the integration would couple the UI to private module internals or unstable representations.

## 3. Suitability dimensions

| Dimension | Questions | Failure signal |
|---|---|---|
| Exposure and intended consumer | Is this interface intended for the proposed consumer? Is access controlled? | Internal-only endpoint proposed for direct UI use without approval |
| Authentication and authorization | Are identity, role, tenant, organization, ownership, and record scope enforced? | UI must trust client-supplied scope or hidden controls |
| Contract stability | Is the contract documented, versioned or otherwise governed, and change-managed? | UI depends on undocumented internal structure |
| Task fit | Does the contract support the user's task and return the needed business outcome? | UI must infer state or reconstruct critical rules from fragments |
| Composition | Does the task require multiple calls with ordering/atomicity concerns? | Partial failure leaves the UI unable to determine overall outcome |
| Data exposure | Does the contract return only data appropriate for the actor and task? | Excessive sensitive/internal fields are exposed |
| Error/recovery semantics | Can the UI distinguish validation, permission, conflict, unavailable, and unknown outcomes? | Generic/ambiguous errors prevent safe recovery |
| Concurrency/idempotency | Can the UI detect stale updates and safely recover from duplicate/uncertain commands? | Retry may duplicate consequential effects |
| Async behavior | Can the UI determine accepted/running/completed/failed state? | Long-running work has no observable status or completion path |
| Operational characteristics | Are limits and performance constraints known where relevant? | Normal UI usage may exceed known limits or time out without recovery |
| Session/permission continuity | Does the boundary enforce current identity and access when a session expires, renews, or permissions change? | A previously loaded action or sensitive result may remain usable after access is revoked |
| Data freshness/event consistency | Are versions, freshness markers, event ordering, duplicates, and reconnect/resynchronization semantics established where applicable? | UI may present stale or out-of-order data as authoritative or allow unsafe actions |

## 4. Suitability outcome

Assign one outcome per intended use:

- **Suitable:** the boundary is intended for the consumer, security/access scope is evidenced, contract semantics support the task, and important failure/recovery behavior is understood.
- **Suitable with conditions:** the boundary can support a limited scope once named clarifications, controls, or non-critical changes are resolved. State the exact condition and affected requirement.
- **Not suitable:** using the boundary directly would create material security, correctness, stability, data exposure, or coupling risk for the intended task.
- **Unknown:** evidence is insufficient to judge. Do not assume suitability.

A boundary may be suitable for read-only display but not for mutation; assess per operation/use rather than assigning a blanket rating to an entire service.

## 5. Record and recommendations

| Boundary ID | Intended UI use | Operations/contracts | Suitability | Evidence | Risk/limitation | Required condition or option | Owner/status |
|---|---|---|---|---|---|---|---|

Potential options may include using an already-approved public boundary, adding a task-oriented query/command, introducing a mediation/aggregation layer, defining a stable external contract, or changing authorization/error semantics. These are options, not automatic prescriptions. Explain:
1. the user task that cannot be safely supported today;
2. the specific contract/boundary limitation;
3. the minimum behavior needed;
4. alternatives and trade-offs if known;
5. affected release and requirements.

Do not recommend a backend-for-frontend, gateway, adapter, or new endpoint solely because it is a familiar pattern. Do not recommend direct UI consumption of an internal interface merely because it is reachable in development.

## 6. Boundary exit checklist

- [ ] Every primary UI workflow has a boundary assessment for its relevant operations.
- [ ] Intended consumer/exposure status is known or explicitly Unknown.
- [ ] Authorization and resource scope are evidenced.
- [ ] Contract stability and data exposure are assessed.
- [ ] Composition and partial-failure implications are documented.
- [ ] Error, concurrency, idempotency, retry, and async semantics are covered where relevant.
- [ ] Session/permission continuity and data freshness/live-update consistency are assessed where relevant.
- [ ] Suitability is stated per intended use with rationale.
- [ ] Any needed change is tied to an approved user task and recorded as a gap/decision.
