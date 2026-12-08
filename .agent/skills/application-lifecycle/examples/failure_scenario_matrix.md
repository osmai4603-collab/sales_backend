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

For each scenario, classify whether it is tested, observed in production,
documented only, or unknown.
