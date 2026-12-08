# Runtime Failure and Recovery Policy

This reference defines how to decide whether a component failure can be
contained, recovered, tolerated in a degraded mode, or requires application
termination. It does not prescribe automatic restart as the default response.

## 1. Classify failures

Classify each failure by its effect, not only by its technical origin.

| Class | Meaning | Typical lifecycle response |
|---|---|---|
| Transient and recoverable | Temporary fault with a bounded retry path and no unsafe side effect. | Retry within a budget; keep admission only if safe. |
| Capability-local | One capability fails while independent capabilities remain safe. | Disable/withdraw that capability or enter `DEGRADED`. |
| Dependency-wide | Shared prerequisite is unavailable or inconsistent. | Restrict affected work; assess whether all admission must close. |
| Fatal component | Required component cannot safely continue or recover. | Close affected admission and coordinate controlled termination. |
| Integrity-threatening | Work state or side effects may be inconsistent or duplicated. | Stop affected work, preserve evidence/state, and invoke integrity recovery. |
| Unknown/ambiguous | Impact cannot be established. | Fail closed for affected work; do not assume safe degradation. |

## 2. Recovery decision sequence

For every runtime failure:

1. Identify affected component, capability, and work types.
2. Determine whether the component is required for current admitted work.
3. Determine whether ongoing side effects remain safe and bounded.
4. Check whether an independent safe capability subset exists.
5. Choose one documented response: retry, isolate, degrade, recover, or terminate.
6. Preserve ownership and in-flight work state during the response.
7. Verify recovery gates before reopening admission.

The response must be deterministic for the same failure class and state, unless
explicitly adaptive policy is documented and bounded.

## 3. Retry policy

For retryable operations, define:

- Retryable error classes and non-retryable errors.
- Maximum attempts or total retry time.
- Backoff and jitter policy where appropriate.
- Remaining global deadline and cancellation behavior.
- Idempotency/duplicate-side-effect requirements.
- Circuit-breaker or isolation behavior, if used.
- Terminal outcome when the retry budget is exhausted.

Do not retry indefinitely. Do not retry an operation with non-idempotent side
effects unless the operation has a safe deduplication or reconciliation contract.

## 4. Restart and recovery boundaries

Before restarting a component, determine:

- Whether it owns active work or distributed leases.
- Whether its resources can be safely recreated.
- Whether unfinished work is durable and recoverable.
- Whether restart can overlap with an old still-running instance.
- Whether the restart may repeat external side effects.
- Whether dependents must pause or be stopped first.

A restart is a lifecycle operation, not proof of recovery. Reopen admission only
after the relevant startup and integrity gates pass.

## 5. Degraded operation

A degraded mode must specify an explicit capability allowlist and denylist.
For every allowed work type, demonstrate that required dependencies and data
invariants remain available. If the safe subset is uncertain, close admission
for the affected capability or the whole application.

Define a maximum degraded duration, recovery attempt budget, alert, and exit
policy. Degradation must not become an indefinite hidden failure state.

## 6. Recovery completion criteria

Recovery is complete only when:

- The failed component or capability is healthy by a meaningful criterion.
- Required dependencies and ownership are valid.
- In-flight work has a known disposition.
- No stale owner can continue committing side effects.
- Mandatory readiness gates pass.
- Admission is reopened in a coordinated transition.
- Recovery outcome and residual risk are observable.

## 7. Required tests

Test transient failure, retry exhaustion, capability-local failure,
shared-dependency failure, restart with active work, repeated recovery attempts,
recovery racing with termination, and failure during recovery. Verify that
unsafe work is not admitted and that retries do not duplicate side effects.
