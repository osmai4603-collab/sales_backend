# Pattern: Scheduled and Batch Workloads

This pattern covers recurring jobs, scheduled invocations, finite batches, and
partitioned processing.

## Scheduled workloads

- Separate schedule registration from job execution.
- Prevent new invocations from being launched after drain begins.
- Decide how missed schedules are handled: skipped, delayed, coalesced, or
  replayed. This is a business and operational contract, not a universal rule.
- Track active invocations and stop them within a defined budget.
- Ensure that a later instance cannot accidentally duplicate work unless the
  work is designed to be safely repeatable.

## Batch workloads

- Define the smallest safe restartable unit: item, partition, page, chunk, or
  checkpoint interval.
- Stop claiming new units when termination begins.
- Complete the current safe unit or persist a durable checkpoint.
- Make recovery behavior explicit for partially completed units.
- Keep resource cleanup separate from checkpoint durability; a closed process
  does not prove that work was committed.

## Finite-duration applications

A finite process may not need a long-running readiness state. Its lifecycle
should still define:

- Input validation before side effects.
- Resource acquisition and rollback.
- Work progress and checkpoint behavior.
- Deadline and cancellation semantics.
- Final output durability.
- Cleanup and final outcome reporting.

Do not add server-style health probes or an always-running lifecycle loop when
the application does not need them.

## Distributed scheduling and work integrity

When schedules or partitions may be claimed by multiple instances, define
ownership, lease expiry, stale-owner protection, and duplicate-run behavior.
For every side-effecting step, define idempotency, checkpoint/commit ordering,
and recovery after interruption. Use the distributed lifecycle and work
integrity references; do not infer exactly-once effects from scheduling alone.
