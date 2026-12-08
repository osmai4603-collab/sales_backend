# Migration Lifecycle Reference

## Lifecycle states
`PROPOSED → DISCOVERED → DESIGNED → PLANNED → READY → EXECUTING → VALIDATING → CUTOVER → STABILIZING → COMPLETED`

Exceptional states: `BLOCKED`, `PAUSED`, `FAILED`, `RECOVERING`, `ROLLED_BACK`, `ROLLED_FORWARD`, `CANCELLED`.

A state transition requires an explicit entry condition, evidence, decision owner and exit condition. Do not skip gates because a schedule is under pressure.

## Stage gates
| Gate | Required evidence | Decision |
|---|---|---|
| Scope | Objective, boundaries, stakeholders, authorization | Accept scope |
| Discovery | Baseline, dependencies, unknowns, source/target | Discovery complete |
| Design | Target contract, transformation rules, coexistence and compatibility | Design approval |
| Plan | Ordered steps, owners, estimates, checkpoints, recovery | Plan approval |
| Readiness | Safeguards, restore evidence, capacity, access, monitoring, communications | Go / no-go |
| Execution | Step records, checkpoints, deviations | Continue / pause / stop |
| Validation | Reconciliation, functional and operational results | Accept / reject |
| Cutover | Ownership and traffic/workflow transition evidence | Switch / defer |
| Closure | Stabilization, retained artifacts, residual-risk acceptance | Close |

## Migration strategies
Choose based on risk and constraints; do not assume one is universally best:
- Big-bang: one controlled transition; simpler coordination but concentrated risk.
- Phased/wave: migrate bounded groups; supports learning and containment.
- Parallel run: old and new paths coexist; requires clear source-of-truth and divergence controls.
- Expand-contract: introduce compatible target structures, migrate consumers/data, then remove obsolete structures.
- Strangler/gradual replacement: route bounded capabilities to the target incrementally.
- Replication/synchronization: maintain target freshness before cutover; requires lag, conflict and consistency controls.
- Rebuild/reload: reconstruct target from authoritative source; requires completeness and repeatability.
- Rehost/replatform/refactor: distinguish movement from redesign; avoid mixing unrelated change unless justified.

## Compatibility dimensions
Evaluate producer/consumer versions, data representation, semantics, identity, ordering, authorization, error behavior, timing, operational ownership and support expectations. Compatibility is behavioral, not merely syntactic.

## Coexistence
Define which system is authoritative for each entity/capability and time period. Specify read routing, write routing, synchronization direction, conflict handling, duplicate prevention, retry/replay, reconciliation cadence and exit criteria. Avoid dual-write unless consistency and failure semantics are explicitly designed.

## Evidence
Evidence may include approved designs, source/target snapshots, checksums, reconciliation reports, test results, operational metrics, access logs, execution records, restore-test results and signed decisions. Record provenance, timestamp, scope and limitations.
