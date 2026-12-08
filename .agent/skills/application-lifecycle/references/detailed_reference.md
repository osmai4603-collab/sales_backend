# Detailed Lifecycle Reference

This reference defines implementation-neutral lifecycle contracts. It should
be applied to the actual application shape, not treated as a fixed recipe.

## 1. Lifecycle states and transitions

A useful default state model is:

| State | Meaning | Accept normal work? |
|---|---|---:|
| NEW | Instance has been constructed but preparation has not begun. | No |
| PREPARING | Configuration and required dependencies are being prepared. | No |
| PREPARED | Required components exist and passed preparation checks. | No |
| STARTING | Components are starting and mandatory startup gates are pending. | No |
| READY | Required capabilities are available and admission is open. | Yes |
| DEGRADED | A documented subset of capabilities remains safe. | Only the explicitly allowed subset |
| DRAINING | New work is blocked; accepted work is being completed or checkpointed. | No new work |
| STOPPING | Components are being stopped and resources released. | No |
| STOPPED | Termination completed, including its recorded outcome. | No |
| FAILED | A fatal failure occurred. Cleanup must still be considered. | No |

A state model must additionally define:

- Whether a failed state is terminal or can recover.
- How stop requests are remembered during preparation and startup.
- What happens when a fatal component fails while others are running.
- How repeated or concurrent stop requests are serialized.
- Whether degraded operation is supported and exactly what it permits.
- Which transitions trigger readiness and admission changes.

Do not use an unstructured set of booleans when the combination of values can
represent impossible states. If booleans are used, define and test their
invariants explicitly.

## 2. Preparation and dependency ownership

### Dependency graph

Represent dependencies as a directed graph. If component B requires resource
A to operate, A must outlive B. Start prerequisite resources before dependent
components; stop dependents before prerequisites.

```text
Configuration
   ├── Resource A ── Component B
   └── Resource C ── Component D

Start: prerequisites before dependents
Stop: dependents before prerequisites
```

The graph may be only partially ordered. Independent components may be
prepared or started concurrently only when concurrency is safe, bounded, and
failure aggregation is defined.

### Acquisition and rollback

For every successfully acquired resource:

1. Record ownership immediately.
2. Register its release action before acquiring the next resource.
3. Define whether release is synchronous, asynchronous, or deadline-bound.
4. Define what happens if release fails.

If preparation fails at step N, release resources acquired in steps N-1 down
to 1, while respecting dependency constraints. Continue cleanup after an
individual failure. Aggregate the original preparation error with rollback
errors; do not replace the root cause with the last cleanup error.

A resource must have one clear owner. Shared resources require explicit
ownership or reference-counting rules; implicit shared ownership is a common
source of double release and leaks.

## 3. Startup gates and readiness

Starting a component and proving that it is ready are separate events.
Examples of startup gates include:

- Required configuration has been validated.
- Critical resources have been acquired and verified.
- Required internal components have reached their ready state.
- Required routing, subscriptions, or scheduling registrations are active.
- The application can accept its defined unit of work without violating
  consistency or safety requirements.

Do not publish readiness merely because a start operation returned or a
background task was launched. The component must report a meaningful ready
condition.

Readiness checks should be bounded and should test only capabilities required
to safely accept work. Optional dependencies should not make the whole
application unready unless the business contract requires them.

Liveness checks should detect inability to make progress, not every transient
external dependency failure. Otherwise a temporary dependency outage can
cause synchronized restarts and amplify the outage.

## 4. Work admission and draining

Draining is the transition from accepting work to completing or safely
abandoning work already accepted.

The sequence is generally:

1. Record the termination reason and begin one shutdown operation.
2. Change readiness to false (or the equivalent external availability state).
3. Close the local admission gate so new work cannot enter, even if an external
   router or scheduler has not yet observed the status change.
4. Stop new assignments, pulls, schedules, or dispatches.
5. Allow in-flight work to complete until the drain deadline.
6. At the deadline, apply the documented policy for remaining work.

The external propagation interval is environment-dependent. Derive it from
actual health evaluation, routing, lease, or scheduling behavior. Avoid a
blind fixed sleep when a reliable acknowledgement or observable condition is
available.

### By application archetype

| Archetype | Stop new work | Handle in-flight work |
|---|---|---|
| Request-serving | Close admission and stop dispatching new requests or commands. | Finish accepted operations within the deadline; preserve response and consistency guarantees where possible. |
| Worker/consumer | Pause fetching or accepting new assignments. | Complete, safely release, or return ownership of current tasks. |
| Scheduled workload | Prevent new schedules or job launches. | Finish or checkpoint current invocations. |
| Batch workload | Stop claiming new partitions or batches. | Complete the current safe unit or persist a restartable checkpoint. |
| Composite application | Close admission for each external work source. | Drain components according to their dependency and ownership graph. |

Never assume “stop accepting new requests” is sufficient for a worker,
scheduler, or batch processor.

## 5. Bounded shutdown

Every potentially blocking operation must have a defined bound or escalation
path. This includes:

- Waiting for in-flight work.
- Waiting for background activities.
- Closing long-lived sessions.
- Flushing buffered output or telemetry.
- Releasing resources.
- Waiting for dependent components to stop.

### Budget allocation

First determine the actual maximum termination window imposed by the runtime
contract. Allocate it explicitly:

| Budget segment | Purpose | Required decision |
|---|---|---|
| Propagation | Allow external routing or assignment systems to observe unavailability. | Required, optional, or acknowledgement-driven? |
| Drain | Complete accepted work or reach a safe checkpoint. | What happens to work still active at the deadline? |
| Component stop | Stop workers and dependent services. | Which components may stop concurrently? |
| Cleanup | Release resources and flush essential state. | What must complete before exit? |
| Safety margin | Preserve time for scheduling and final process termination. | How much margin is required by the environment? |

The segments must fit inside the external deadline. Do not assign every phase
the full deadline independently. A sequence of individually bounded phases
can still exceed the overall termination window.

### Escalation policy

For each deadline, define one or more explicit outcomes:

- Continue waiting only within the remaining global budget.
- Retry a safe, idempotent operation within a bounded retry budget.
- Force-close a resource when continued waiting is more harmful.
- Persist a checkpoint or mark work for recovery.
- Abandon remaining work with an explicit, recorded risk.
- Escalate to the external supervisor when the application cannot complete.

A forced path must be observable and must not be reported as a clean graceful
shutdown.

## 6. Component stop ordering

The stop order is driven by dependency direction and active work ownership.
A typical rule is:

1. Close external admission.
2. Stop components that create or dispatch new work.
3. Drain components processing already accepted work.
4. Stop workers that depend on shared resources.
5. Flush required state and telemetry.
6. Release shared resources after no dependent component can use them.

Some applications require a different order. Document the dependency reason,
not just a numbered list. Independent components may stop concurrently only if
their dependencies and shared resources permit it.

## 7. Idempotency and concurrency

Termination should be single-flight: concurrent callers join or observe the
same shutdown operation rather than launching competing sequences.

Required guarantees:

- A resource is released at most once.
- A component is not started after termination has become authoritative.
- No new work passes admission after draining begins.
- A state transition cannot move backward accidentally.
- A stop request received during startup is not lost.
- Cleanup is still attempted after another cleanup action fails.
- A second stop request follows an explicit policy (join, accelerate, or
  escalate), not an accidental race.

Where the runtime supports escalation on repeated termination requests,
define whether a later request shortens the graceful path or forces exit.
Do not rely on that behavior without confirming the actual environment.

## 8. Failure handling matrix

| Failure point | Required behavior |
|---|---|
| Configuration invalid | Fail before accepting work; identify the invalid setting without exposing secrets. |
| Preparation fails partway | Roll back all acquired resources; preserve root and rollback errors. |
| Component start fails | Keep readiness false; stop already-started components in safe reverse order. |
| Startup gate never passes | Enforce a deadline; report the blocked gate and clean up. |
| Fatal runtime component fails | Close admission, coordinate sibling components, and begin controlled termination or documented recovery. |
| Stop requested during startup | Record the request and avoid entering READY unnecessarily. |
| Stop requested repeatedly | Join the same stop operation or apply the documented escalation rule. |
| Work exceeds drain deadline | Apply a documented completion, checkpoint, release, or abandon policy. |
| Worker ignores cancellation | Bound waiting and escalate without releasing resources it may still be using unless force-release is explicitly safe. |
| Cleanup action fails | Continue remaining cleanup actions; aggregate and report all failures. |
| Process is forcibly terminated | Assume in-memory cleanup may not run; rely on durable recovery and external safeguards. |

## 9. Observability requirements

Record lifecycle events with enough context to diagnose ordering and duration:

- Application/component identity and lifecycle instance identifier.
- Previous state, next state, and transition reason.
- Start and finish time for each lifecycle phase.
- Duration and outcome of startup gates.
- Readiness and admission changes.
- Number or age of in-flight work, where meaningful and privacy-safe.
- Deadline reached, escalation selected, and remaining budget.
- Component stop and resource cleanup results.
- Aggregated final outcome.

Do not log credentials, secret values, private payloads, or sensitive identifiers.
Use structured events when the existing environment supports them, but do not
make a particular logging technology a requirement.

## 10. Verification strategy

A lifecycle test suite should include deterministic tests for:

- Valid and invalid preparation.
- Failure after each resource acquisition point.
- Correct rollback and reverse cleanup order.
- Successful startup and readiness gating.
- Readiness withheld until the final mandatory gate passes.
- Readiness withdrawn before new work is rejected.
- Work admitted before drain and rejected after drain.
- In-flight work completion and deadline expiration.
- Stop request during startup.
- Runtime component failure.
- Concurrent and repeated termination requests.
- Worker cancellation and cancellation-resistant worker behavior.
- Cleanup failures while later cleanup actions still run.
- Overall termination budget and escalation behavior.

Prefer controlled barriers, fake dependencies, explicit completion signals,
and controllable time sources. Avoid arbitrary sleeps as synchronization.
Run concurrency and stress validation using the tools native to the actual
project. A passing build alone does not verify lifecycle correctness.

## 11. Acceptance criteria

A lifecycle implementation is acceptable only when the relevant criteria are
demonstrated, not merely documented:

- The application has an explicit state model and legal transitions.
- The application does not accept work before mandatory startup gates pass.
- A failed preparation or startup rolls back acquired resources.
- Draining reliably prevents new work from entering.
- In-flight work follows an explicit bounded policy.
- Stop operations respect dependency ownership.
- Repeated termination does not duplicate shutdown or cleanup.
- Cleanup continues after individual failures and returns an aggregate outcome.
- The total termination sequence respects the real external deadline.
- Critical lifecycle paths have deterministic tests.
- Operational events make phase ordering, timeouts, and failures diagnosable.
- Platform-specific assumptions are documented and verified against the
  actual platform contract.

## 12. Evidence discipline for audits

Use these evidence labels:

- **Verified:** directly demonstrated by reachable implementation and/or a
  passing targeted test.
- **Partially verified:** some paths are confirmed, but edge cases or callers
  remain unexamined.
- **Documented only:** claimed in comments or documentation without executable
  evidence.
- **Not found:** no implementation or test was located in the inspected scope.
- **Unknown:** evidence is insufficient to make a judgment.

For every finding, distinguish the observed fact from its consequence and
recommendation. Do not infer production behavior from an isolated helper or
a test double when the actual entrypoint and deployment contract differ.

## 13. Related engineering protocols

Use the following companion references when their scope applies:

- `state_transition_specification.md` defines baseline legal transitions,
  event precedence, terminal-state semantics, and degraded-state constraints.
- `lifecycle_risk_scoring.md` provides consistent likelihood, impact, severity,
  remediation priority, confidence, and residual-risk assessment.
- `troubleshooting_and_incident_analysis.md` defines evidence-first incident
  timelines, hypothesis testing, containment, and root-cause analysis.
- `observability_framework.md` defines lifecycle events, metrics, tracing,
  alerts, dashboards, and service-objective alignment.
- `runtime_failure_recovery.md` covers failure classification, bounded retry,
  restart safety, degraded operation, and recovery gates.
- `distributed_lifecycle_coordination.md` covers replicated ownership, leases,
  stale-owner protection, overlapping replacement, and coordination failure.
- `work_integrity_and_recovery.md` covers idempotency, side effects, durable
  checkpoints, duplicate delivery, compensation, and crash-window recovery.
- `repository_coverage_and_reference_usage.md` governs repository inventory,
  evidence status, coverage measures, and mandatory reference selection.

The main skill file defines the executing agent's role, task modes, boundaries,
and required outputs. The companion references expand specific protocols; they
do not override the technology-neutrality rules or project-specific evidence.
