# Lifecycle Observability Framework

Observability must make lifecycle state, ordering, duration, work disposition,
and failure outcome diagnosable. Use the project's existing telemetry
conventions; this framework defines what should be observable, not which tool
or telemetry vendor to adopt.

## 1. Structured lifecycle events

For each meaningful event, record as appropriate:

- Application/component identity and lifecycle-instance identifier.
- Event name and timestamp with a documented time basis.
- Previous state, requested state, resulting state, and transition reason.
- Trigger/correlation identifier where available.
- Phase start/end, duration, and deadline.
- Component/dependency name and dependency relationship.
- Readiness and admission state.
- In-flight work count and oldest age, where meaningful.
- Retry, cancellation, checkpoint, return, compensation, or abandon decision.
- Cleanup outcome and aggregated error category.

Events should distinguish an attempted transition from a completed transition.
Do not log secrets, credentials, raw private payloads, or sensitive identifiers.
Use stable, privacy-safe correlation values and avoid high-cardinality identity
fields as metric dimensions.

## 2. Core metrics

Select metrics that have a clear owner, unit, aggregation, and operational use.
Do not publish every suggested metric if it does not apply to the archetype.

| Metric | Definition | Useful breakdown |
|---|---|---|
| `lifecycle_phase_duration` | Time spent in a lifecycle phase. | Application archetype, phase, outcome. |
| `lifecycle_transition_total` | Count of completed or rejected transitions. | From-state, to-state, reason category. |
| `startup_gate_duration` | Time for each mandatory startup gate. | Gate category, outcome. |
| `readiness_transition_total` | Count of readiness changes. | Ready/unready reason category. |
| `inflight_work` | Current accepted work not yet completed or safely disposed. | Work class; avoid per-item labels. |
| `inflight_work_oldest_age` | Age of the oldest in-flight work item. | Work class. |
| `drain_duration` | Time from admission closure to drain completion/escalation. | Outcome, archetype. |
| `shutdown_duration` | Time from termination initiation to final outcome. | Outcome, component class. |
| `lifecycle_deadline_exceeded_total` | Count of phase/global deadline overruns. | Phase, escalation category. |
| `cleanup_failure_total` | Failed cleanup actions. | Resource class, error category. |
| `unfinished_work_total` | Work not completed and requiring recovery/compensation/abandonment. | Disposition, work class. |
| `recovery_attempt_total` | Recovery attempts and outcomes. | Failure category, outcome. |

Define whether metrics are counters, gauges, or histograms in the project's
telemetry system. Avoid labels containing request IDs, user IDs, arbitrary
error strings, or other unbounded values.

## 3. Tracing and correlation

Where distributed tracing or equivalent correlation exists, preserve causal
links across:

- Lifecycle trigger.
- State coordinator.
- Component start/stop.
- Work admission and processing.
- Dependency calls.
- Checkpoint/commit/compensation.
- Cleanup and final outcome.

Do not require one trace to remain open for the entire lifetime of a long-running
process. Use lifecycle-instance and operation correlation identifiers where
appropriate, and link shorter traces to the lifecycle event.

## 4. Alerts and operational signals

Define alerts from service objectives and actionable failure conditions, not
from every state transition. At minimum evaluate:

- Startup or a mandatory gate exceeds its defined deadline.
- The application remains unready beyond its expected startup window.
- Drain or total shutdown approaches/exceeds its global budget.
- In-flight work age or count exceeds the work-specific threshold.
- Cleanup failures accumulate or a required resource remains unreleased.
- A fatal failure leaves a component or replica accepting work.
- Recovery attempts loop without progress.
- A distributed work lease expires while the former owner can still commit.

Every alert should identify the affected capability, evidence to inspect, and
safe first response. Avoid alerts that automatically trigger destructive
restarts without a verified safety policy.

## 5. SLO and service-objective alignment

Where service-level objectives exist, connect lifecycle behavior to them:

- Startup availability: proportion of starts reaching readiness within the
  declared startup objective.
- Graceful termination: proportion of terminations completing within the
  external budget without unsafe work loss.
- Work recovery: proportion of interrupted work recovered within its objective.
- Lifecycle correctness: rate of rejected illegal transitions or invariant
  violations.

Define the population, time window, exclusions, and source of truth. Do not
invent targets. Targets must come from user/business requirements or the
service's existing reliability contract.

## 6. Dashboard minimum

A useful lifecycle view should show:

- Current state and state age per instance/component.
- Readiness and admission status.
- Startup and shutdown duration distributions.
- In-flight work count and oldest age.
- Recent transition reasons and failures.
- Deadline consumption and escalation outcomes.
- Cleanup failures and unfinished-work disposition.
- Dependency/replica ownership where applicable.

## 7. Verification checklist

- [ ] Attempted and completed transitions can be distinguished.
- [ ] Every critical phase has duration and outcome evidence.
- [ ] Readiness and admission can be compared for contradictions.
- [ ] Drain and shutdown budgets are observable end to end.
- [ ] In-flight work and unfinished-work disposition are visible.
- [ ] Cleanup failures do not disappear behind a successful process exit.
- [ ] Correlation is possible without exposing sensitive data.
- [ ] Metric dimensions have bounded cardinality.
- [ ] Alerts are actionable and do not cause unsafe automatic behavior.
