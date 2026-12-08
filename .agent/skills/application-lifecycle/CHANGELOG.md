# Changelog

## 2.1.0

- Added the explicit **Lifecycle Engineering Specialist** executor role, with
  mission, responsibilities, decision rules, safety boundaries, and required
  posture for Design, Implement, Audit, and Troubleshoot modes.
- Added a canonical state-transition specification covering stop requests
  during preparation/startup, terminal-state semantics, event precedence,
  degraded-state constraints, and transition evidence.
- Added a repeatable lifecycle risk-scoring model separating likelihood,
  impact, severity, remediation priority, confidence, and residual risk.
- Added a structured troubleshooting and incident-analysis workflow with
  timelines, hypotheses, containment, root-cause analysis, and verification.
- Added a lifecycle observability framework for events, metrics, tracing,
  alerts, dashboards, and service-objective alignment without prescribing tools.
- Added runtime failure classification, bounded retry, restart, degradation,
  and recovery-completion policies.
- Added distributed lifecycle coordination guidance for ownership, leases,
  stale-owner protection/fencing, overlapping replacements, and coordination
  failures.
- Added work-integrity and recovery requirements for idempotency, duplicate
  processing, side effects, checkpoints, acknowledgement, compensation, and
  crash-window validation.
- Added repository coverage measures and a mandatory reference-usage protocol.
- Expanded the lifecycle contract, audit report, failure matrix, test strategy,
  and application-archetype examples.
- Added state-transition and incident-analysis templates.
- Kept the skill technology-agnostic and retained the v2.0.0 lifecycle
  invariants and archetype-based approach.
- Corrected the prior release-name mismatch and removed the stray leading
  character from the previous changelog.

## 2.0.0

- Reframed the skill as `application-lifecycle` to make it reusable across
  applications and projects.
- Removed language-, framework-, protocol-, infrastructure-, and vendor-bound
  examples and directives.
- Replaced implementation-specific source files with technology-neutral
  lifecycle patterns and verification templates.
- Added application archetypes for request-serving, background processing,
  scheduled/batch work, finite-duration workloads, and composite applications.
- Added an explicit lifecycle state model, dependency ownership rules,
  partial-failure rollback, single-flight termination, bounded deadlines,
  admission control, and cleanup error aggregation requirements.
- Added mandatory repository inspection, failure analysis, evidence discipline,
  test strategy, acceptance criteria, and audit report structure.
- Removed universal timeout values and platform-specific assumptions.

## 1.x

Previous release was specialized for one server runtime and protocol family.
