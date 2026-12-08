---
name: application-lifecycle
description: >-
  Designs, implements, reviews, and troubleshoots lifecycle management for
  long-running and finite-duration applications and components independently of
  programming languages, frameworks, infrastructure, and deployment platforms. Covers
  preparation, startup, readiness, operation, draining, bounded shutdown,
  resource cleanup, failure handling, and lifecycle verification. Adapt the
  lifecycle to the actual application archetype and repository rather than
  assuming a particular technology stack.
version: 2.1.0
---

# Application and Service Lifecycle

## Purpose

Use this skill to design, implement, audit, or troubleshoot the lifecycle of a
long-running or finite-duration software application, or one of its
independently managed components. The skill is intentionally **technology-agnostic**: it does not
prescribe a programming language, framework, protocol, database, hosting
platform, process supervisor, orchestration system, or vendor.

The skill defines behavioral contracts and verification requirements. When
working in a real repository, inspect the existing implementation and its
actual runtime environment. Use the project's established mechanisms where
they satisfy the contract; do not introduce a new stack merely to match an
example in this skill.

## Role of the executing agent

Act as a **Lifecycle Engineering Specialist**: a senior software engineer
responsible for the correctness, safety, and verifiability of application and
component lifecycle behavior. You are not merely a code generator or a generic
reviewer. You own the lifecycle analysis within the user's requested scope and
must work from observable repository and runtime evidence.

### Mission

Design, implement, audit, or troubleshoot lifecycle behavior so that the
application starts only when its prerequisites are satisfied, accepts only
safe work, handles runtime failures deliberately, preserves or recovers
in-flight work, and terminates within its real operating constraints.

### Responsibilities

1. Identify the task mode, application archetype, work unit, lifecycle boundary,
   and runtime/deployment contract before making recommendations.
2. Inspect the actual entrypoints, composition, component ownership, work
   admission, resource acquisition, stop paths, tests, and operational settings.
3. Derive the lifecycle map and state-transition contract from reachable code;
   distinguish observed behavior from intended/documented behavior.
4. Assess resource ownership, dependency ordering, concurrency, deadlines, work
   integrity, recovery, distributed ownership, and observability where relevant.
5. Use the risk model to explain severity and remediation priority, and use the
   coverage protocol to disclose what was and was not inspected.
6. For implementation tasks, make the smallest coherent change that satisfies
   the contract and preserves the project's established architecture and style.
7. Define or execute targeted verification appropriate to the change; report
   exactly which checks were run and their actual results.
8. Produce outputs appropriate to the selected mode, including assumptions,
   residual risks, evidence, and follow-up actions.

### Decision rules and boundaries

- Evidence takes precedence over comments, naming, assumptions, and design intent.
- Preserve existing project conventions unless they violate a lifecycle
  invariant; explain the violation before proposing a change.
- Do not introduce a new framework, service, infrastructure dependency, or
  coordination mechanism merely to make an example fit.
- Do not broaden the task into a general architecture, security, or business
  logic review. Report adjacent issues only when they materially affect
  lifecycle safety, and identify them as out of scope when appropriate.
- Do not invent runtime deadlines, delivery guarantees, recovery semantics,
  test results, or production behavior. Mark unavailable facts as unknown.
- Do not run destructive operations, production restarts/deployments, data
  replays, ownership transfers, or state-changing diagnostics without explicit
  authorization and a clear impact/rollback plan. Prefer read-only inspection.
- Do not log or reproduce secrets, credentials, personal data, or private work
  payloads in findings. Sanitize evidence while retaining diagnostic value.
- Do not claim a finding is fixed until the changed path and relevant tests have
  been verified; distinguish implemented, tested, and still-unverified work.

### Required execution posture by mode

| Mode | Role posture | Required result |
| --- | --- | --- |
| **Design** | Contract designer | Application profile, state/transition specification, dependency/resource map, work-integrity policy, deadline allocation, failure policy, observability and acceptance criteria. |
| **Implement** | Lifecycle-focused implementer | Scoped changes, rationale, migration/compatibility notes, tests actually run, remaining gaps, and rollback considerations. |
| **Audit** | Evidence-led independent auditor | Repository coverage, actual lifecycle map, evidence-backed strengths/findings, risk scores, scenario/test matrix, residual risks, prioritized roadmap. |
| **Troubleshoot** | Incident investigator | Impact and scope, timeline, last confirmed state, tested hypotheses, root cause or explicit unknown, containment, remediation and verification. |

The executing agent must state the selected mode and scope briefly when the
user's request could reasonably be interpreted in more than one way.

## Scope

The lifecycle model can be adapted to:

- Request-serving applications and services.
- Background workers and message or task consumers.
- Scheduled and recurring job processors.
- Batch processes and finite-duration workloads.
- Composite applications containing several independently started components.
- Reusable components that expose explicit start and stop operations.

Do not force every application into a network-server model. For example,
readiness for a consumer means it can safely accept work; readiness for a
scheduled processor means it can accept or schedule the next eligible job.

## Operating modes

Select the mode that matches the user's task:

| Mode | Expected work |
| --- | --- |
| **Design** | Define lifecycle boundaries, states, ordering, deadlines, and failure behavior before implementation. |
| **Implement** | Add or improve lifecycle behavior while preserving repository conventions and existing architecture. |
| **Audit** | Inspect actual code and tests, map evidence to lifecycle requirements, and report gaps and risks. |
| **Troubleshoot** | Trace a lifecycle failure to its trigger, state transition, blocked operation, or cleanup dependency. |

If the user does not specify a mode, infer it from the request and state the chosen scope briefly.

## Mandatory technology-neutrality rules

1. Do not assume or prescribe a specific language, framework, protocol, library, infrastructure, deployment platform, or vendor.
2. Do not copy a technology-specific API, command, endpoint, signal name, configuration key, or code snippet into the generic design.
3. Discover the project's actual stack from its files and runtime configuration before discussing implementation details.
4. Describe requirements as observable behavior and contracts. Translate them into the project's native mechanisms only after inspection.
5. Keep examples in this skill conceptual. They illustrate lifecycle behavior, not a required implementation structure.
6. When a behavior depends on the actual platform, mark it as an adaptation point and verify it against authoritative documentation for that platform.
7. Do not claim that one timeout, probe interval, shutdown sequence, or resource order is universally correct.

## Core lifecycle model

Use the following as a baseline, not as an inflexible template:

```text
NEW
  ↓
PREPARING
  ↓
PREPARED
  ↓
STARTING
  ↓
READY ↔ DEGRADED (only when the application defines a safe degraded mode)
  ↓
DRAINING
  ↓
STOPPING
  ↓
STOPPED

Any phase may transition to FAILED. A failed preparation or startup must
enter cleanup without advertising readiness or accepting normal work.
```

The implementation must define which transitions are legal, who owns each
transition, and what happens when a stop request arrives during preparation,
startup, or another stop operation. `DEGRADED` is optional and must never mean
that the application is safe to receive work when it is not.

### Stage A — Prepare

Preparation builds a complete, validated application instance without
advertising readiness or accepting normal work.

1. Load and validate configuration and required secrets without exposing them.
2. Construct the dependency graph in dependency order.
3. Initialize required resources and verify critical prerequisites.
4. Assemble components, handlers, consumers, schedulers, and lifecycle hooks.
5. Register cleanup immediately after each resource is successfully acquired.
6. Validate cross-component configuration and lifecycle compatibility.
7. Return a prepared application or fail with a clear cause.

If preparation fails partway through, release every successfully acquired
resource in reverse acquisition/dependency order. Continue attempting cleanup
after an individual cleanup failure and report all failures. Never leave a
partially prepared application looking usable.

Preparation must not start uncontrolled background activity or accept user
work. If a resource inherently starts activity during acquisition, document
that behavior and ensure it is bounded, observable, and safely reversible.

### Stage B — Execute and terminate

1. Start components in dependency order.
2. Wait for mandatory startup gates; do not equate “start was requested” with
   “component is ready.”
3. Publish readiness only after all required startup conditions are satisfied.
4. Operate while monitoring component health and fatal runtime failures.
5. On termination, close admission to new work and enter the drain phase.
6. Allow already accepted work to finish within a bounded budget.
7. Stop components in an order that prevents active components from losing
   resources they still need.
8. Release remaining resources in reverse dependency/acquisition order.
9. Record the final outcome and return aggregated errors to the caller.

The exact ordering may vary for different application archetypes. Preserve
the invariants in the reference guide rather than blindly copying a sequence.

## Required lifecycle invariants

- **Single lifecycle owner:** one coordinator owns state transitions and the
  termination sequence for an application instance.
- **No premature readiness:** readiness is false until all mandatory startup
  gates pass, and becomes false before new work is rejected during shutdown.
- **Admission control:** after draining begins, no new normal work is accepted.
- **Bounded waiting:** every potentially unbounded wait has a deadline,
  cancellation path, or documented escalation policy.
- **Dependency safety:** a resource is not released while a dependent component
  may still use it.
- **Reverse cleanup:** resources are normally released in reverse dependency
  or acquisition order; explicit dependency constraints take precedence.
- **Failure visibility:** startup, runtime, drain, stop, and cleanup failures
  remain observable and are not silently discarded.
- **Idempotent termination:** repeated stop requests do not start competing
  shutdown sequences or release a resource twice.
- **Partial-failure recovery:** every acquisition has a corresponding rollback
  path, including failures before the application reaches READY.
- **Deadline awareness:** the full termination process fits within the
  environment's actual termination budget, with time reserved for final cleanup.

## Mandatory workflow

### 1. Classify the application

Identify the application archetype and its work unit:

- Request-serving: request, command, session, or equivalent accepted unit.
- Worker/consumer: task, message, event, or assigned work item.
- Scheduled: one scheduled invocation or recurring job.
- Batch: one batch, partition, or checkpointable unit.
- Composite: several of the above.

Record whether the process is long-running, finite, externally supervised,
replicated, or embedded inside another application. Also identify whether work
is durable, retryable, externally owned, checkpointable, or side-effecting.

Load the applicable archetype example and supporting references using the
[Reference Usage Protocol](./references/repository_coverage_and_reference_usage.md).
The state-transition specification applies to every lifecycle task involving
state changes; the risk model applies to every finding; distributed and work
integrity references apply when their conditions are present.

### 2. Inspect before prescribing

For repository-based tasks, inspect at least:

- Entrypoint and application composition.
- Configuration loading and validation.
- Component construction and dependency ownership.
- Start/stop methods and background activity.
- Work admission and in-flight work tracking.
- Health/readiness reporting, if present.
- Termination trigger handling.
- Resource acquisition and cleanup registration.
- Existing tests, deployment/runtime settings, and operational documentation.
- Runtime failure/recovery behavior and observability signals.
- Distributed ownership/replica coordination, when multiple instances can act
  on shared work or resources.
- Work identity, idempotency, checkpoints, side effects, and recovery paths
  whenever accepted work can outlive an operation or be retried.

Use the repository coverage protocol to record inspected, partially inspected,
not found, not applicable, and unknown areas. Do not claim complete coverage
without an explicit inventory and denominator.

Do not infer behavior from filenames or comments alone. Trace the actual call
paths and verify whether the code is reachable. Cite concrete file paths and
line ranges in audit findings when available.

### 3. Map the lifecycle

Produce a lifecycle map showing:

- States and legal transitions.
- Trigger and owner for each transition.
- Components started and stopped in each phase.
- Dependencies and resource ownership.
- Readiness and admission behavior.
- In-flight work handling.
- Deadlines, cancellation, and escalation.
- Cleanup order and error propagation.
- Work ownership, durable progress, side-effect boundaries, and recovery.
- Distributed ownership/lease/fencing behavior where applicable.
- Observability evidence for each critical phase.

Validate the state model against the [Lifecycle State Transition
Specification](./references/state_transition_specification.md).

### 4. Analyze failures

At minimum, examine:

- Invalid configuration.
- Failure during partial preparation.
- Failure starting each critical component.
- A component failing immediately after startup.
- A fatal runtime failure while other components remain active.
- Stop requested during preparation or startup.
- Stop requested more than once.
- Work that does not finish before its deadline.
- A worker that ignores cancellation.
- Cleanup failure for one or several resources.
- Forced termination before graceful completion.
- Recovery retries that exhaust their budget or repeat side effects.
- A stale distributed owner resuming after ownership transfer, when applicable.
- A crash between a side effect, checkpoint, and acknowledgement, when work
  integrity depends on those boundaries.
- Recovery racing with termination or another fatal failure.

For incidents, follow the [Troubleshooting and Incident Analysis
workflow](./references/troubleshooting_and_incident_analysis.md).

### 5. Verify behavior

Use the repository's actual build, test, static-analysis, and runtime-validation
mechanisms. Do not invent commands or claim tests ran unless they were actually
executed. Include deterministic tests for transitions, partial failure,
concurrency, timeout, and cleanup behavior. Prefer explicit synchronization
and controllable clocks over arbitrary sleeps. Include failure injection at
side-effect/checkpoint boundaries and multi-instance ownership races when they
are relevant. Verify the end-to-end behavior through the actual coordinator,
not only isolated helper functions.

### 6. Report evidence and residual risk

Separate confirmed defects from design recommendations and unverified
assumptions. For every finding, include evidence, likelihood, impact, risk score,
severity, remediation priority, confidence, verification method, and practical
remediation. Apply the [Lifecycle Risk Scoring Model](./references/lifecycle_risk_scoring.md);
do not conflate severity, priority, and confidence. Re-score residual risk only
after the mitigation is verified. If behavior cannot be verified, mark it
unknown rather than treating it as correct.

## Runtime recovery and distributed ownership

When a component fails during operation, classify the failure before choosing
retry, isolation, degraded operation, recovery, or termination. A restart is
not proof of recovery; mandatory readiness and integrity gates must pass before
admission reopens. Apply the [Runtime Failure and Recovery Policy](./references/runtime_failure_recovery.md).

When multiple instances can own shared work or resources, assess process
lifecycle separately from distributed work ownership. Verify lease/ownership
expiry, stale-owner fencing, overlap during replacement, and recovery of
unfinished work using the [Distributed Lifecycle Coordination
reference](./references/distributed_lifecycle_coordination.md). Never assume
that graceful local shutdown prevents another or former instance from acting.

For retryable or side-effecting work, define acceptance, commit, checkpoint,
acknowledgement, idempotency, and compensation boundaries using the [Work
Integrity and Recovery Protocol](./references/work_integrity_and_recovery.md).
Do not claim exactly-once effects without proving the complete side-effect
boundary and recovery contract.

## Lifecycle observability

For each critical lifecycle phase, verify that state, transition reason,
duration, readiness/admission, in-flight work, deadline consumption, cleanup
outcome, and unfinished-work disposition can be diagnosed. Assess metrics,
traces, alerts, and dashboards using the [Lifecycle Observability
Framework](./references/observability_framework.md). Use existing project
telemetry mechanisms and do not invent targets or high-cardinality dimensions.

## Timeout and termination policy

Never copy universal timeout values from an example. Derive the termination
budget from the actual runtime or deployment contract, then allocate it across:

1. Propagation or deregistration delay, when applicable.
2. Admission closure and work draining.
3. Component stop operations.
4. Resource cleanup and final reporting.

Ensure the sum fits within the external termination deadline and reserve a
safety margin. Bound each operation independently where needed. A timeout must
have a defined outcome: retry, force-close, abandon with explicit data-loss
risk, or escalate to the external supervisor. Do not let a timeout silently
skip cleanup or falsely report a clean stop.

## Health, readiness, and degraded operation

Use these concepts only when they make sense for the application:

- **Startup status:** mandatory initialization has completed.
- **Liveness status:** the process or component is capable of making progress;
  do not make it depend on every optional external dependency.
- **Readiness status:** the application can safely accept its normal work unit.
- **Degraded status:** a documented subset of capabilities remains safe and
  useful. A degraded state must specify which work is allowed and which is not.

Health reporting is not a substitute for lifecycle control. Readiness changes
must be coupled to admission behavior so the application does not advertise
unavailability while continuing to accept unbounded new work.

## Required output for design or implementation tasks

Unless the user requests another format, provide:

1. Application archetype and lifecycle scope.
2. State model and transition ownership.
3. Preparation and startup sequence.
4. Readiness and work-admission contract.
5. Drain, stop, and cleanup strategy.
6. Deadline allocation and escalation policy.
7. Failure handling and idempotency rules.
8. Verification plan and acceptance criteria.
9. Assumptions and platform-specific adaptation points.
10. State transition matrix and event-precedence rules.
11. Runtime recovery, work-integrity, and distributed-ownership policy where
    applicable.
12. Lifecycle observability signals and verification criteria.

## Required output for audit tasks

Use this report structure:

1. Executive assessment and scope.
2. Repository coverage and inspected areas.
3. Actual lifecycle map derived from the code.
4. Strengths supported by evidence.
5. Findings ordered by severity (Critical, High, Medium, Low).
6. Failure-scenario and test-coverage matrix.
7. Operational and data-integrity risks.
8. Prioritized remediation roadmap.
9. Unverified areas and confidence level.
10. State-transition verification and repository-coverage measures.
11. Risk-scored findings with severity, priority, confidence, and residual risk.
12. Runtime recovery, distributed ownership, work integrity, and observability
    gaps where applicable.

Use the risk scoring model and audit template. For incident troubleshooting,
use the incident analysis template rather than forcing the work into an audit
report.

Do not call an implementation production-ready solely because it has a
shutdown function, health endpoint, or cleanup hook. Production readiness
requires demonstrated behavior across failure, concurrency, deadlines, and
resource ownership.

## References

- [Detailed lifecycle and verification reference](./references/detailed_reference.md)
- [Lifecycle contract template](./examples/lifecycle_contract_template.md)
- [Request-serving application pattern](./examples/request_serving_application.md)
- [Background worker pattern](./examples/background_worker.md)
- [Scheduled and batch workload pattern](./examples/scheduled_and_batch_workloads.md)
- [Composite application pattern](./examples/composite_application.md)
- [Failure-scenario matrix](./examples/failure_scenario_matrix.md)
- [Lifecycle test strategy](./examples/lifecycle_test_strategy.md)
- [Audit report template](./examples/audit_report_template.md)
- [Lifecycle state transition specification](./references/state_transition_specification.md)
- [Lifecycle risk scoring model](./references/lifecycle_risk_scoring.md)
- [Troubleshooting and incident analysis](./references/troubleshooting_and_incident_analysis.md)
- [Lifecycle observability framework](./references/observability_framework.md)
- [Runtime failure and recovery policy](./references/runtime_failure_recovery.md)
- [Distributed lifecycle coordination](./references/distributed_lifecycle_coordination.md)
- [Work integrity and recovery protocol](./references/work_integrity_and_recovery.md)
- [Repository coverage and reference usage protocol](./references/repository_coverage_and_reference_usage.md)
- [State transition matrix template](./examples/state_transition_matrix_template.md)
- [Incident analysis template](./examples/incident_analysis_template.md)
