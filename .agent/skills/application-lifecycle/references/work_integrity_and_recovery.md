# Work Integrity and Recovery Protocol

Lifecycle transitions must preserve the application's work and data contract.
A graceful process shutdown does not guarantee that accepted work completed or
that external side effects are consistent.

## 1. Define the work unit and its durability boundary

For each work type, document:

- Acceptance point: when the application becomes responsible for the work.
- Completion point: when the work is considered successfully complete.
- Durable progress: what state survives process or machine failure.
- Side effects: local and external changes made during processing.
- Retry boundary: where work may be repeated after interruption.
- Recovery owner: which component or process resumes unfinished work.

Track accepted, in-flight, committed, checkpointed, returned, compensated,
and abandoned work as distinct dispositions where applicable.

## 2. Idempotency and deduplication

For every retryable unit with side effects, define:

- A stable work identity or deduplication key.
- The scope and retention period of deduplication evidence.
- The boundary where duplicate requests are rejected or made harmless.
- Behavior when the same key arrives concurrently.
- Behavior when the caller times out but the side effect may have committed.

Idempotency must cover the meaningful side-effect boundary. A local in-memory
flag is not sufficient when retries can occur after process loss or on another
replica.

## 3. Checkpoint and commit ordering

A checkpoint must never claim progress beyond the side effects that are known
to be durable. Document ordering between:

1. Applying the work or external side effect.
2. Confirming the side effect's durable result.
3. Persisting the checkpoint or completion marker.
4. Acknowledging or releasing the work item.

If these steps cannot be atomic, define reconciliation, idempotency, or
compensation for every crash window. Verify the actual consistency boundary;
do not assume that two separate operations commit together.

## 4. Partial side effects and compensation

For multi-step work, create a step map:

| Step | Side effect | Durable evidence | Retry behavior | Compensation/reconciliation |
|---|---|---|---|---|
| | | | | |

Compensation is not always a true rollback. Record when an operation is
irreversible, when compensation can fail, and who resolves an ambiguous result.
Do not automatically retry an operation whose prior outcome is unknown unless
its idempotency or reconciliation contract makes that safe.

## 5. Shutdown disposition policy

For each work type, choose and verify one or more outcomes at drain deadline:

- Finish the current safe unit.
- Persist a durable checkpoint and resume later.
- Return/release ownership so another worker can retry.
- Compensate already-applied side effects.
- Mark the work for manual reconciliation.
- Abandon only with explicit authorization and recorded impact.

The process must not report clean completion while accepted work is silently
lost, duplicated, or left in an unknown state.

## 6. Recovery guarantees

State the delivery and effect guarantees precisely. Distinguish message/task
delivery from business side effects. For example, at-least-once delivery with
idempotent side effects is not the same as exactly-once execution.

Define recovery behavior for crashes:

- Before any side effect.
- After a side effect but before recording it.
- After checkpoint but before acknowledgement.
- After acknowledgement but before the caller observes success.
- During compensation or reconciliation.

## 7. Required tests

Inject interruption at every meaningful side-effect/checkpoint boundary.
Verify duplicate delivery, concurrent duplicate execution, ambiguous timeout,
partial completion, checkpoint recovery, compensation failure, and shutdown
while work is active. Assert both process lifecycle state and durable business
outcome.
