---
name: application-lifecycle
description: >-
  Designs, implements, reviews, and troubleshoots lifecycle management for
  long-running software applications and services independently of programming
  languages, frameworks, infrastructure, and deployment platforms. Covers
  preparation, startup, readiness, operation, draining, bounded shutdown,
  resource cleanup, failure handling, and lifecycle verification. Adapt the
  lifecycle to the actual application archetype and repository rather than
  assuming a particular technology stack.
version: 2.0.0
---

# Application and Service Lifecycle

## Purpose

Use this skill to design, implement, audit, or troubleshoot the lifecycle of a
long-running software application or one of its independently managed
components. The skill is intentionally **technology-agnostic**: it does not
prescribe a programming language, framework, protocol, database, hosting
platform, process supervisor, orchestration system, or vendor.

The skill defines behavioral contracts and verification requirements. When
working in a real repository, inspect the existing implementation and its
actual runtime environment. Use the project's established mechanisms where
they satisfy the contract; do not introduce a new stack merely to match an
example in this skill.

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
replicated, or embedded inside another application.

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

### 5. Verify behavior

Use the repository's actual build, test, static-analysis, and runtime-validation
mechanisms. Do not invent commands or claim tests ran unless they were actually
executed. Include deterministic tests for transitions, partial failure,
concurrency, timeout, and cleanup behavior. Prefer explicit synchronization
and controllable clocks over arbitrary sleeps.

### 6. Report evidence and residual risk

Separate confirmed defects from design recommendations and unverified
assumptions. For every finding, include severity, evidence, impact, reproduction
or verification method, and a practical remediation. If the relevant behavior
cannot be verified, mark it unknown rather than treating it as correct.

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
