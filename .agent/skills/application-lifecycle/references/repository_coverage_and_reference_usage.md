# Repository Coverage and Reference Usage Protocol

This protocol makes repository inspection repeatable and ensures that
supporting guidance is used when it applies.

## 1. Coverage dimensions

For a repository-based audit or implementation, inventory relevant evidence in
these areas:

| Area | Inspect for | Evidence examples |
|---|---|---|
| Entrypoints and composition | Process/component creation and coordinator ownership. | Entrypoint, composition root, module registration. |
| State and transitions | State representation, transition owner, event precedence. | State machine, coordinator, tests. |
| Preparation | Configuration, dependencies, resource acquisition and rollback. | Constructors, factories, cleanup registration. |
| Startup/readiness | Startup gates, health/readiness and admission opening. | Gate checks, state publication, tests. |
| Runtime/recovery | Health supervision, failure classification, retries and degraded modes. | Supervisors, recovery policy, failure tests. |
| Work integrity | In-flight tracking, checkpoints, idempotency and side effects. | Handlers, persistence, deduplication, recovery tests. |
| Drain/shutdown | Admission closure, ownership release and global deadline. | Stop orchestration, task tracking, runtime contract. |
| Cleanup | Dependency-safe release and aggregated errors. | Disposal paths, resource owners, cleanup tests. |
| Distributed coordination | Replicas, leases, claims, fencing, rolling replacement. | Ownership protocol, durable claims, integration tests. |
| Observability | Events, metrics, traces, alerts and dashboards. | Instrumentation, operational docs, alert definitions. |
| Verification | Test layers and runtime assumptions. | Unit/integration/failure-injection tests, deployment config. |

Mark each area `Inspected`, `Partially inspected`, `Not found`, `Not applicable`,
or `Unknown`. `Not found` means the relevant search was performed and no evidence
was located; `Unknown` means inspection was insufficient.

## 2. Coverage measures

Use percentages only when the denominator is explicit and auditable.

Recommended measures:

- **Component mapping coverage:** lifecycle-relevant components with an
  identified owner and lifecycle path ÷ all lifecycle-relevant components found.
- **Transition verification coverage:** defined legal transitions with direct
  implementation/test evidence ÷ all defined legal transitions.
- **Critical-scenario test coverage:** critical failure scenarios with executed
  targeted tests ÷ all critical scenarios in the agreed scope.
- **Resource ownership coverage:** acquired resources with identified owner and
  release path ÷ all acquired lifecycle resources identified.

Report numerator, denominator, scope, exclusions, and data source. Do not turn
an approximate repository scan into a precise percentage. If the inventory is
incomplete, label the result provisional and state why.

Coverage does not prove correctness. A fully mapped component may still have a
severe defect; pair coverage with evidence quality and risk findings.

## 3. Evidence status

For each requirement, use one status:

- **Verified:** directly demonstrated by reachable implementation and/or an
  executed targeted test appropriate to the claim.
- **Partially verified:** only some paths, callers, states, or conditions checked.
- **Documented only:** stated in docs/comments but not demonstrated by execution.
- **Not found:** a reasonable search of the relevant scope found no evidence.
- **Unknown:** repository/runtime access was insufficient to decide.
- **Not applicable:** explain why the requirement does not apply to this archetype.

A test that exists but was not run is not an executed test. A passing helper test
does not establish end-to-end behavior through the real coordinator.

## 4. Reference usage matrix

Load only the references relevant to the task, but do not skip a mandatory
reference when its condition applies.

| Task or archetype | Required supporting references |
|---|---|
| Any design or audit involving state changes | `state_transition_specification.md` |
| Any risk finding or remediation ranking | `lifecycle_risk_scoring.md` |
| Troubleshooting or incident work | `troubleshooting_and_incident_analysis.md` and `observability_framework.md` |
| Any lifecycle telemetry review | `observability_framework.md` |
| Runtime failure, retry, restart, or degraded operation | `runtime_failure_recovery.md` |
| Multiple replicas, workers, or shared distributed ownership | `distributed_lifecycle_coordination.md` |
| Work can be retried, checkpointed, acknowledged, or cause side effects | `work_integrity_and_recovery.md` |
| Repository-based audit or implementation | This protocol and the applicable archetype example |
| Test planning or test audit | `examples/lifecycle_test_strategy.md` |
| Final audit report | `examples/audit_report_template.md` |

Archetype references:

- Request-serving: `examples/request_serving_application.md`.
- Background worker/consumer: `examples/background_worker.md`.
- Scheduled, batch, or finite-duration: `examples/scheduled_and_batch_workloads.md`.
- Composite application: `examples/composite_application.md`.

## 5. Reusable coverage record

For each inspected component, record:

| Component | Archetype/role | Lifecycle owner | States/paths inspected | Resource ownership | Work integrity | Tests | Evidence status | Open gaps |
|---|---|---|---|---|---|---|---|---|
| | | | | | | | | |

Do not claim repository-wide coverage until entrypoints, dynamically
registered components, generated code where relevant, and externally managed
lifecycle boundaries have been considered.
