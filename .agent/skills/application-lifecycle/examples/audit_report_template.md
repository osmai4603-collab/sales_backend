# Lifecycle Audit Report

## 1. Executive assessment

- Application and archetype:
- Lifecycle scope and exclusions:
- Replication/distributed ownership model:
- Overall lifecycle assessment:
- Confidence: High / Medium / Low, with reason:
- Lifecycle Engineering Specialist mode and scope:

## 2. Repository coverage

| Area | Files/components inspected | Status | Numerator/denominator (if measured) | Notes and exclusions |
|---|---|---|---|---|
| Entrypoint and composition | | | | |
| State and transition ownership | | | | |
| Configuration and preparation | | | | |
| Startup and readiness | | | | |
| Runtime failure and recovery | | | | |
| Work admission and tracking | | | | |
| Work integrity/checkpointing | | | | |
| Drain and termination | | | | |
| Resource cleanup | | | | |
| Distributed ownership/replicas | | | | |
| Observability | | | | |
| Tests and operational configuration | | | | |

Use: Inspected / Partially inspected / Not found / Not applicable / Unknown.
Do not treat Not found as Unknown or vice versa. Percentages require an
explicit inventory, denominator, scope, and exclusions.

## 3. Actual lifecycle map

Describe observed states, legal/illegal transitions, triggers, transition
owners, component order, readiness/admission behavior, deadlines, work
ownership, and cleanup order. Distinguish implementation from documented intent.

## 4. State-transition assessment

- Defined legal transitions:
- Transitions directly evidenced:
- Transitions with executed targeted tests:
- Illegal transitions tested:
- Concurrency/event-precedence gaps:
- Terminal-state/restart behavior:

Attach or summarize the completed state transition matrix.

## 5. Strengths

| Strength | Evidence | Why it matters | Evidence status |
|---|---|---|---|
| | | | |

## 6. Risk-scored findings

For each finding:

- ID and title:
- Observed behavior and exact evidence (file/line/test/runtime source):
- Failure scenario and affected capability/work/data:
- Likelihood (1–5) and rationale:
- Impact (1–5) and rationale:
- Base score (L × I):
- Severity: Critical / High / Medium / Low:
- Mandatory override, if any, and rationale:
- Remediation priority: P0 / P1 / P2 / P3, with explanation:
- Confidence: High / Medium / Low:
- Recommended remediation and acceptance evidence:
- Residual risk (after verification only):

Use `references/lifecycle_risk_scoring.md`; do not conflate severity, priority,
and confidence.

## 7. Failure-scenario and test coverage

| Scenario | Implementation evidence | Executed test evidence | Status | Risk/finding |
|---|---|---|---|---|
| | | | | |

## 8. Operational, distributed, and data-integrity risks

Address deadline mismatch, unfinished work, duplicate processing, stale
ownership, missing fencing, resource leaks, unsafe ordering, retry safety,
checkpoint consistency, and ambiguous external side effects where applicable.

## 9. Observability assessment

| Signal | Required? | Present? | Evidence | Gap/action |
|---|---:|---:|---|---|
| State and transition reason | | | | |
| Phase durations and deadlines | | | | |
| Readiness/admission | | | | |
| In-flight work and age | | | | |
| Cleanup and unfinished-work outcomes | | | | |
| Distributed ownership/fencing | | | | |
| Alerts and operational dashboards | | | | |

## 10. Prioritized remediation roadmap

| Priority | Change | Risk reduced | Dependencies | Acceptance evidence | Residual risk |
|---|---|---|---|---|---|
| P0 | | | | | |
| P1 | | | | | |
| P2 | | | | | |
| P3 | | | | | |

## 11. Unknowns and limitations

List areas not inspected, platform behavior not verified, tests not run,
production assumptions not confirmed, and access limitations. Do not convert
unknowns into positive findings.
