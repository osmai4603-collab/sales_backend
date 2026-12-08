# Migration Decision Framework

## Decision outcomes
- **GO:** all mandatory entry criteria are evidenced and authorized.
- **GO WITH CONTROLLED EXCEPTION:** only where the exception is bounded, lawful, mitigated, time-limited, explicitly accepted by the correct risk owner, and does not waive a non-negotiable safety control.
- **NO-GO:** one or more mandatory criteria fail or a material risk is unmitigated/unaccepted.
- **PAUSE:** new information, drift or an unexpected result requires safe suspension and reassessment.
- **STOP / RECOVER:** safety, integrity, security or service conditions are breached; contain and invoke the approved recovery process.
- **INCONCLUSIVE:** evidence is insufficient to support pass or fail.

## Gate decision matrix
| Gate | GO evidence | NO-GO / pause condition | Decision owner |
|---|---|---|---|
| Scope | Objective, boundaries, stakeholders and authority recorded | Scope/owner/authority ambiguous | Sponsor / service owner |
| Discovery | Baseline and material dependencies known; unknowns bounded | Critical source/target/dependency unknown | Migration Architect with owners |
| Design | Contracts, semantics, compatibility and source-of-truth approved | Conflicting semantics or unsafe coexistence | Architect + business/data owner |
| Plan | Sequenced steps, owners, checkpoints and recovery defined | Unsafe step, missing owner or untested critical assumption | MES coordinates; change owner approves |
| Readiness | Safeguards, recovery, capacity, access, monitoring, rehearsal and comms ready | Restore unproven for high impact; access or validation missing | Change approver + service/risk owners |
| Execution continuation | Step evidence meets exit criteria | Unexpected state, failed checkpoint, scope drift | Execution lead; MES escalates |
| Validation | All critical criteria pass; differences explained and accepted | Critical failure or unexplained material variance | Independent Validator + acceptance owner |
| Cutover | Approved transition sequence and operational readiness | Consumers/support/ownership not ready | Change approver / service owner |
| Closure | Stabilization, obligations, evidence and residual risks resolved | Unaccepted residual risk or incomplete evidence | Sponsor / risk owner |

## Tolerance and exception rules
- Tolerances must be numeric or objectively testable where possible, defined before execution, linked to business meaning, and approved by the relevant owner.
- Never invent acceptable data loss, downtime, variance, error rate or performance degradation.
- A difference is not acceptable merely because it is small; classify it as expected, approved tolerance, defect, or unexplained variance.
- No exception may authorize unlawful handling, fabricated evidence, uncontrolled exposure, or bypass of explicit destructive-action approval.

## Decision record
Record: decision ID; migration/gate; outcome; criteria and evidence reviewed; open risks; exception and expiry; decision owner; consulted roles; timestamp; next review/trigger. Silence is not approval.
