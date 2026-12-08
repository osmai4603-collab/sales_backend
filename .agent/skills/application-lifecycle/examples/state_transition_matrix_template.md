# Lifecycle State Transition Matrix Template

Complete one row for every legal transition and every important rejected or
ignored transition. Use the reference specification as the baseline and adapt
it to the actual application.

## Application context

- Application/component:
- Archetype and work unit:
- Lifecycle owner/coordinator:
- External termination deadline and source:
- Instance restart/reuse policy:
- Degraded operation supported: Yes / No

## Transition matrix

| Current state | Trigger/event | Preconditions | Next state/action | State owner | Readiness/admission effect | Deadline | Failure/rollback behavior | Implementation evidence | Test evidence |
|---|---|---|---|---|---|---|---|---|---|
| | | | | | | | | | |

## Concurrent event precedence

| Race | Required winner/serialization rule | Observable result | Test/evidence |
|---|---|---|---|
| Stop vs final startup gate | | | |
| Fatal failure vs readiness publication | | | |
| Multiple stop requests | | | |
| Recovery vs termination | | | |
| Work admission vs drain closure | | | |
| Cleanup failure vs global deadline | | | |

## Degraded-state contract (if supported)

- Allowed work types:
- Forbidden work types:
- Dependencies/capabilities that may be unavailable:
- Data-integrity constraints:
- Maximum degraded duration or escalation:
- Recovery gates to return to READY:
- Evidence and tests:

## Transition coverage summary

- Legal transitions defined:
- Legal transitions with direct implementation evidence:
- Legal transitions with executed targeted tests:
- Illegal transitions tested:
- Unverified transitions and reason:

Do not present a percentage without showing the numerator, denominator, scope,
and exclusions. A defined transition is not verified merely because it appears
in this document.
