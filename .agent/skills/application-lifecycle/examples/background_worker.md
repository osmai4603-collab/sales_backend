# Pattern: Background Worker or Consumer

This pattern applies when an application receives work from a queue, task
source, event stream, shared scheduler, or another assignment mechanism.

## Preparation and startup

- Validate the work contract, concurrency limits, retry policy, and ownership
  rules for unfinished work.
- Prepare required dependencies before enabling work intake.
- Start internal processing components while intake remains paused.
- Verify that workers can make progress and that required state is available.
- Enable intake only after every mandatory startup gate passes.

## Operation

Track at least:

- Work currently assigned or claimed.
- Work actively processing.
- Work completed successfully.
- Work retried, returned, checkpointed, or moved to recovery.
- Oldest in-flight item or equivalent age indicator, where useful.

Do not treat an empty local queue as proof that there is no in-flight work.

## Drain and stop

1. Pause new work intake or assignment.
2. Confirm the intake gate is closed.
3. Allow current work to complete within the drain budget.
4. For unfinished work, use the system's ownership contract: safely return,
   release, checkpoint, or mark it for recovery.
5. Stop processing workers.
6. Only then close resources the workers may use.

A worker that ignores cancellation must not be allowed to block termination
forever. However, force-releasing a dependency while the worker may still use
it can create corruption or undefined behavior. Define the safe escalation
for the actual worker and resource model.

## Important edge cases

- Work has been claimed but processing has not started.
- Work has side effects but completion acknowledgement has not been recorded.
- The worker loses ownership or its lease while processing.
- A retry is scheduled during drain.
- The worker cannot be interrupted safely.
- Two worker instances believe they own the same work.

The lifecycle contract must preserve the work system's delivery and consistency
guarantees; the application must not assume they are provided automatically.

## Ownership, retries, and recovery

When work may be redelivered or owned by multiple workers, define durable work
identity, idempotency at the side-effect boundary, ownership expiry, and stale
owner protection. Use the work-integrity and distributed-coordination
references; local graceful shutdown alone does not prevent duplicate processing.
