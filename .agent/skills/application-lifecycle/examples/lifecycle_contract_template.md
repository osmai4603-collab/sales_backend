# Lifecycle Contract Template

Use this document to define the lifecycle for a specific application. Replace
all prompts with repository-specific facts. Do not leave assumptions disguised
as decisions.

## 1. Application profile

- Application/component name:
- Archetype: request-serving / worker / scheduled / batch / composite / other
- Primary unit of work:
- Long-running or finite:
- External supervisor or termination contract:
- Replication or concurrent-instance model:
- Critical capabilities required before accepting work:

## 2. Lifecycle ownership

- Lifecycle coordinator:
- State owner:
- Termination trigger source(s):
- Policy for repeated termination requests:
- Policy for a stop request during startup:

## 3. State model

| State | Entry condition | Exit condition | Work admission | Owner |
|---|---|---|---|---|
| NEW | | | Closed | |
| PREPARING | | | Closed | |
| PREPARED | | | Closed | |
| STARTING | | | Closed | |
| READY | | | Open | |
| DEGRADED (optional) | | | Explicitly defined | |
| DRAINING | | | Closed | |
| STOPPING | | | Closed | |
| STOPPED | | | Closed | |
| FAILED | | | Closed | |

## 4. Dependency and resource ownership

| Resource/component | Depends on | Owner | Acquired/started in | Released/stopped in | Release deadline | Failure behavior |
|---|---|---|---|---|---|---|
| | | | | | | |

## 5. Startup gates

| Gate | Why it is mandatory | How completion is established | Deadline | Failure response |
|---|---|---|---|---|
| | | | | |

Readiness must remain false until all mandatory gates have passed.

## 6. Admission and drain policy

- How new work is admitted:
- How admission is closed:
- How external routing/assignment is informed:
- How propagation completion is established:
- How in-flight work is counted or tracked:
- How work is completed, checkpointed, returned, or abandoned:
- Drain deadline and escalation:

## 7. Termination budget

| Segment | Budget | Basis for the value | Escalation |
|---|---:|---|---|
| Propagation | | | |
| Drain | | | |
| Component stop | | | |
| Resource cleanup | | | |
| Safety margin | | | |
| **Total** | | Must fit the external termination window | |

## 8. Failure and rollback behavior

- Preparation rollback:
- Startup rollback:
- Fatal runtime failure:
- Cancellation-resistant worker:
- Cleanup action failure:
- Forced termination:
- Recovery of unfinished work:

## 9. Observability

List lifecycle states, transition reasons, phase durations, deadline events,
active-work indicators, cleanup outcomes, and information that must never be
logged.

## 10. Verification

| Scenario | Test or evidence | Expected result | Status |
|---|---|---|---|
| Invalid preparation | | | |
| Partial preparation failure | | | |
| Startup gate failure | | | |
| Premature readiness attempt | | | |
| Drain admission closure | | | |
| Work exceeds deadline | | | |
| Stop during startup | | | |
| Concurrent stop requests | | | |
| Cleanup failure | | | |
| Overall termination budget | | | |

## 11. Explicit assumptions and adaptation points

Record every assumption that depends on the runtime, hosting environment,
external routing, persistence guarantees, or deployment contract. Identify how
each assumption was verified.
