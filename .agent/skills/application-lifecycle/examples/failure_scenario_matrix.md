# Failure Scenario Matrix

Use this matrix during design reviews, implementation, incident analysis, and
test planning. Add project-specific cases rather than assuming this list is
complete.

| Scenario | Detection | Required containment | Recovery or termination | Evidence to collect |
|---|---|---|---|---|
| Invalid configuration | Validation fails | No work admission | Fail preparation | Invalid key name, sanitized cause |
| Partial resource acquisition | Acquisition returns failure | Keep readiness closed | Reverse rollback of acquired resources | Acquisition and rollback sequence |
| Startup component failure | Component reports failure or startup deadline expires | Do not publish readiness | Stop already-started dependents safely | Component, phase, elapsed time |
| Readiness published early | State/admission assertion or test | Close admission | Correct transition ordering | State transition trace |
| Fatal runtime component failure | Runtime supervisor detects fatal exit | Stop new work | Controlled termination or defined recovery | Failure reason and sibling state |
| Stop during startup | Termination trigger arrives before READY | Latch stop request | Avoid unnecessary transition to READY; cleanup | Trigger time and state |
| Duplicate stop request | More than one caller/trigger | Single shutdown coordinator | Join or apply explicit escalation | Caller count and chosen policy |
| Work exceeds drain deadline | In-flight work remains | Keep new work blocked | Complete, checkpoint, return, or abandon by policy | Work age, deadline, disposition |
| Cancellation-resistant worker | Stop deadline expires | Prevent new work | Bounded escalation; protect dependencies | Worker identity and escalation |
| Cleanup failure | Release action returns failure | Continue remaining cleanup | Aggregate errors and report non-clean outcome | Resource, error, remaining actions |
| Forced termination | External deadline or supervisor escalation | Assume in-memory cleanup may not run | Recover from durable state | Last lifecycle state and recoverable work |
| Retry budget exhausted | Repeated transient failure reaches configured bound | Stop unbounded retry and isolate affected capability | Degrade, recover, or terminate by policy | Error class, attempt count, elapsed budget |
| Restart with active work | Component/process restart while work is in flight | Preserve ownership and prevent duplicate side effects | Resume, return, or reconcile work | Work identity, checkpoint, side-effect status |
| Stale distributed owner resumes | Former owner acts after lease/ownership transfer | Reject stale commit using fencing or equivalent | Recover under current owner | Ownership generation and rejected commit |
| Coordination partition | Lease/claim renewal or ownership validation unavailable | Stop new claims and unsafe commits | Pause, degrade, or terminate per consistency policy | Last confirmed ownership and lease state |
| Crash between side effect and checkpoint | Process stops after external effect but before durable progress | Do not blindly replay ambiguous operation | Deduplicate, reconcile, or compensate | Side-effect receipt and checkpoint state |
| Duplicate work delivery | Same work unit is received concurrently or repeatedly | Enforce idempotency/deduplication at effect boundary | Return prior result or safely repeat | Stable work key and commit evidence |
| Recovery races with termination | Recovery completes while stop/fatal event is authoritative | Do not reopen admission | Continue termination or apply serialized precedence | Event order and resulting state |
| Degraded capability is unsafe | Required dependency absent for a work type | Reject that work type | Remain restricted or terminate | Capability allowlist and dependency state |

For each scenario, classify whether it is tested, observed in production,
documented only, or unknown.
