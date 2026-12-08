# Lifecycle State Transition Specification

This specification is the reference contract for defining and auditing lifecycle
states. Adapt it to the application archetype, but do not omit a transition or
leave its behavior implicit. The table is a baseline; projects may add states
when a distinct operational meaning is necessary.

## 1. State semantics

| State | Operational meaning | Normal work admission | Required invariant |
|---|---|---:|---|
| `NEW` | Instance exists; preparation has not begun. | Closed | No resources are assumed acquired. |
| `PREPARING` | Configuration, dependencies, and resources are being prepared. | Closed | Every acquired resource has an owner and rollback action. |
| `PREPARED` | Preparation succeeded; components are not yet accepting work. | Closed | Required prerequisites are validated. |
| `STARTING` | Components are starting and startup gates are being evaluated. | Closed | Start-request completion is not readiness. |
| `READY` | All mandatory capabilities are available. | Open | Admission is safe for the declared work unit. |
| `DEGRADED` | A documented subset of capabilities remains safe. | Restricted | Each admitted work type is explicitly allowlisted. |
| `DRAINING` | Admission is closed; accepted work is being completed or made recoverable. | Closed | No new normal work can pass the local admission gate. |
| `STOPPING` | Components and resources are being stopped or released. | Closed | Dependencies remain available until dependents no longer need them. |
| `STOPPED` | Normal or escalated termination has completed. | Closed | Final outcome distinguishes clean and forced/incomplete shutdown. |
| `FAILED` | A fatal lifecycle or runtime failure has made normal operation unsafe. | Closed | Failure cause remains recorded while best-effort cleanup proceeds. |

`FAILED` is an operational state, not proof that cleanup has completed. Cleanup
may execute while the visible state remains `FAILED`; record cleanup progress
and its final outcome separately. `STOPPED` and `FAILED` are terminal for an
instance unless the application explicitly defines and tests a reset/recovery
transition. Prefer creating a new instance over silently reusing a terminal one.

## 2. Baseline transition matrix

| Current state | Trigger / condition | Next state or action | Required behavior |
|---|---|---|---|
| `NEW` | Preparation requested | `PREPARING` | Establish the lifecycle owner before acquiring resources. |
| `NEW` | Stop requested before preparation | `STOPPED` | Complete as a no-op termination and record the reason. |
| `PREPARING` | All preparation checks pass | `PREPARED` | Keep admission closed. |
| `PREPARING` | Preparation fails | `FAILED` | Roll back every acquired resource; retain root and cleanup errors. |
| `PREPARING` | Stop requested | Stop-latched action | Record the request, prevent new acquisition where safe, finish/abort the current bounded step, then roll back and finish stopped or failed. Do not continue toward readiness. |
| `PREPARED` | Start requested | `STARTING` | Start prerequisites before dependents. |
| `PREPARED` | Stop requested | `STOPPING` | Skip normal operation and release prepared resources safely. |
| `STARTING` | All mandatory startup gates pass and no stop/fatal event is pending | `READY` | Open admission and publish readiness as one coordinated operation. |
| `STARTING` | A mandatory startup gate fails or expires | `FAILED` | Keep admission closed; stop started components and clean up. |
| `STARTING` | Stop requested | Stop-latched action | Do not publish readiness; cancel/complete bounded startup actions and execute startup rollback. |
| `READY` | Recoverable capability loss with a safe subset | `DEGRADED` | Restrict admission to explicitly safe work; expose the degraded reason. |
| `DEGRADED` | All required recovery gates pass | `READY` | Restore normal admission only after verification. |
| `READY` or `DEGRADED` | Normal termination requested | `DRAINING` | Withdraw readiness and close the local admission gate before waiting for external propagation. |
| `READY` or `DEGRADED` | Fatal failure makes work unsafe | `FAILED` | Close admission immediately; preserve the fatal cause and coordinate cleanup. |
| `DRAINING` | In-flight work completes or reaches safe disposition | `STOPPING` | Stop producers/dispatchers and then dependents according to the dependency graph. |
| `DRAINING` | Drain deadline expires | `STOPPING` | Apply the documented checkpoint/return/compensate/abandon escalation; record unfinished work. |
| `DRAINING` | Fatal failure | `FAILED` | Preserve work state and perform bounded failure cleanup. |
| `STOPPING` | All required stop and cleanup actions finish | `STOPPED` | Record clean, forced, or incomplete outcome separately. |
| `STOPPING` | One or more stop/cleanup actions fail | `STOPPED` with error outcome, or `FAILED` if safety is uncertain | Continue independent cleanup actions; aggregate errors and never report a clean stop. |
| `FAILED` | Best-effort cleanup completes | Remain `FAILED` | Keep failure as the terminal result; attach cleanup outcome. |

A project may choose a different representation for the last two rows, but it
must preserve both facts: the original failure remains visible, and cleanup
completion/failure is independently observable.

## 3. Transition contract

For every transition, document:

- **Trigger:** event, condition, or explicit request that initiates it.
- **Owner:** the single coordinator or explicitly delegated state owner.
- **Preconditions:** checks that must be true before the transition.
- **Atomic effects:** readiness/admission changes and other effects that must
  appear coordinated to callers.
- **Side effects:** component starts/stops, resource acquisition/release, and
  notifications.
- **Deadline:** maximum duration and source of that bound.
- **Failure behavior:** rollback, retry, degraded operation, or termination.
- **Evidence:** implementation path, event/trace, and test that demonstrate it.

State updates and admission decisions must not race into contradictory states.
For example, a work item arriving concurrently with the transition to
`DRAINING` must either be accepted before the admission gate closes and be
tracked as in-flight, or rejected after it closes. It must not be partially
accepted or omitted from drain accounting.

## 4. Concurrency and event precedence

Define deterministic precedence for concurrent events. At minimum address:

1. A stop request racing with the final startup gate.
2. A fatal component failure racing with a readiness transition.
3. Two or more stop requests arriving together.
4. A recovery signal racing with a new fatal failure.
5. A work-admission request racing with drain closure.
6. A cleanup failure racing with the global deadline.

A safe default is that an authoritative termination or fatal event prevents a
transition into `READY`; a recovery event cannot reopen admission after
termination has become authoritative; and a later stop request joins the
existing operation or applies an explicitly documented escalation policy.

Do not rely on event arrival order unless the implementation provides a
serialized coordinator, atomic transition mechanism, or equivalent proof.

## 5. Degraded-state contract

`DEGRADED` is optional. Use it only when all of the following are defined:

- The capability subset that remains available.
- The work types allowed and forbidden in that state.
- The dependency failures that can be tolerated.
- The data-consistency and customer-impact constraints.
- The health/readiness signal for the degraded state.
- The recovery gates required to return to `READY`.
- The maximum duration or escalation rule if degradation persists.

If safe work cannot be precisely identified, do not accept work in `DEGRADED`;
move to a non-ready state and follow the recovery or termination policy.

## 6. Validation checklist

- [ ] Every defined state has one unambiguous operational meaning.
- [ ] Every legal transition has a trigger, owner, preconditions, and effects.
- [ ] Illegal transitions are rejected or safely ignored and tested.
- [ ] Stop requests during preparation and startup are not lost.
- [ ] Readiness and local admission change coherently.
- [ ] Terminal-state reuse or restart behavior is explicit.
- [ ] Failure state remains visible after cleanup.
- [ ] Concurrent event precedence is defined and tested.
- [ ] Degraded operation is either explicitly constrained or not used.
