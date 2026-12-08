# Lifecycle Troubleshooting and Incident Analysis

Use this workflow when the application fails to prepare, start, become ready,
remain operational, drain, stop, or release resources. The objective is to
identify the earliest causal failure, contain active risk, and distinguish
verified cause from hypotheses.

## 1. Establish scope and safety

Record:

- Affected application/component and instance or deployment scope.
- User-visible and operational symptoms.
- First known occurrence, latest occurrence, and whether the issue is ongoing.
- Lifecycle phase and last confirmed state.
- Whether work or data integrity may be affected.
- Whether the system is production, staging, test, or local.

Do not restart, terminate, replay, delete, modify durable state, or change
production traffic as a diagnostic experiment unless the user explicitly
authorized that action and its impact is understood. Prefer read-only evidence
collection first.

## 2. Build an incident timeline

Normalize timestamps to a known time basis and collect, where available:

1. Trigger received (startup, dependency failure, termination, or supervisor event).
2. State transition attempts and completed transitions.
3. Startup-gate outcomes and durations.
4. Readiness and admission changes.
5. In-flight work count and oldest work age.
6. Component start/stop events and dependency calls.
7. Deadline start, budget consumption, timeout, and escalation.
8. Cleanup attempts, outcomes, and aggregated errors.
9. External supervisor or dependency events that preceded the symptom.

Call out missing, unsynchronized, sampled, or potentially misleading telemetry.
Do not infer a causal sequence from log display order if clocks are not aligned.

## 3. Trace the lifecycle path

Trace the real entrypoint and call path:

- Which event/request initiated the lifecycle operation?
- Which coordinator owned the state transition?
- What was the last successful transition?
- Which operation was pending, blocked, or failed?
- Which dependencies or resources did it need?
- Was the wait bounded by the correct remaining global deadline?
- Did another actor concurrently request stop, recovery, or new work?
- Did cleanup run, and did it preserve the original failure?

Use code, tests, runtime configuration, and operational evidence. Names and
comments alone do not establish reachability or runtime behavior.

## 4. Form and test hypotheses

For each hypothesis record:

| Field | Required content |
|---|---|
| Hypothesis | Specific causal explanation, not a symptom restatement. |
| Supporting evidence | Direct observations and code/test references. |
| Contradicting evidence | Evidence that weakens or disproves it. |
| Discriminating check | Read-only query or safe test that separates it from alternatives. |
| Result | Confirmed, rejected, or unresolved. |

Test the earliest plausible causal point before changing downstream symptoms.
Avoid speculative fixes that mask state corruption, lost work, or ownership races.

## 5. Contain safely

Choose containment based on the work and data contract. Examples include:

- Close admission or disable only the affected work capability.
- Keep a dependency alive while dependents are still using it.
- Pause assignment/dispatch without discarding active work.
- Preserve checkpoints and ownership metadata before a controlled restart.
- Escalate to an authorized operator when a safe automatic action is unavailable.

Record who approved a state-changing action, what it changes, and the rollback
or recovery path. A containment action is not a root-cause fix.

## 6. Determine root cause and contributing factors

Distinguish:

- **Trigger:** event that exposed the defect.
- **Root cause:** control, state, dependency, or contract failure that made the incident possible.
- **Contributing factors:** timing, load, missing observability, retry behavior, or external conditions.
- **Detection gap:** why the condition was not detected earlier.
- **Recovery gap:** why the system could not return to a safe state quickly.

Do not stop at “timeout”, “race condition”, or “dependency unavailable”; explain
which operation timed out, which state was inconsistent, or why the dependency
failure was not handled within the contract.

## 7. Remediation and verification

Each remediation must specify:

- The violated lifecycle invariant or contract.
- The smallest responsible component or boundary to change.
- Compatibility and data-migration implications, if any.
- Regression test and failure-injection scenario.
- Operational signal proving the fix is effective.
- Rollback or mitigation if the change fails.
- Residual risk after verification.

Run only tests and actions supported by the repository and authorized scope.
Report commands/actions actually executed and their outcomes. Clearly separate
implemented, tested, untested, and recommended changes.

## 8. Incident output

Use `examples/incident_analysis_template.md`. At minimum include an executive
summary, impact, timeline, last confirmed state, evidence, hypotheses, root
cause, containment, remediation, verification, and residual risk.
