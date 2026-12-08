# Distributed Lifecycle Coordination

Use this reference when multiple replicas, workers, schedulers, or independently
managed processes can act on shared work or resources. Local process lifecycle
correctness does not by itself guarantee distributed ownership correctness.

## 1. Separate process state from work ownership

Document two related but distinct lifecycles:

- **Process/component lifecycle:** preparation, startup, readiness, drain, stop,
  and cleanup of one instance.
- **Distributed ownership lifecycle:** claim, renew, relinquish, expire, transfer,
  and recover ownership of work or shared responsibility.

A process can be `STOPPED` while a durable work item remains pending recovery.
A process can be `READY` while it owns no work. Do not conflate these conditions.

## 2. Ownership contract

For every distributed work unit or exclusive resource, define:

- Who may claim it and under what preconditions.
- How ownership is represented and made durable/visible.
- How long ownership remains valid and how it is renewed.
- What proves ownership has been relinquished or expired.
- What happens when renewal or coordination becomes unavailable.
- How a new owner recovers unfinished work.
- How stale owners are prevented from committing after ownership changes.

If ownership is lease-based, specify lease duration, renewal deadline, clock
assumptions, expiry behavior, and the safe response to uncertainty.

## 3. Stale-owner protection

Where a former owner could continue after its lease expires, use a fencing
mechanism or equivalent authoritative generation check. Each new ownership
generation must be distinguishable from older generations, and the commit
boundary must reject stale generations.

A timeout or lease expiry alone does not prove the former owner has stopped.
Do not release shared resources or assign irreversible work to a replacement
owner unless the system can prevent the old owner from committing conflicting
side effects.

## 4. Rolling replacement and overlap

For deployments or replacements where old and new instances overlap, define:

1. When the new instance may prepare and become ready.
2. When the old instance stops receiving new work.
3. How existing work and ownership are transferred or completed.
4. Whether both instances may perform independent work concurrently.
5. How shared-resource schema/protocol compatibility is maintained.
6. When the old instance may release ownership and terminate.
7. How rollback works if the new instance fails after receiving work.

Do not assume a rolling replacement is safe merely because both versions report
healthy. Verify work ownership, side-effect compatibility, and drain behavior.

## 5. Partition and coordination failure

When coordination is unavailable or the network is partitioned, define whether
the instance should:

- Stop claiming new work.
- Continue only already-owned work within a safe lease and fencing contract.
- Pause side effects until ownership can be revalidated.
- Persist progress for later recovery.
- Enter degraded state or terminate.

Choose based on consistency and business guarantees. Do not invent a universal
availability-versus-consistency policy.

## 6. Duplicate execution and delivery guarantees

Explicitly state whether the system offers at-most-once, at-least-once, or a
stronger end-to-end effect guarantee, and identify the exact boundary to which
that statement applies. Do not claim “exactly once” merely because a queue,
lease, transaction, or local deduplication mechanism exists.

For at-least-once delivery, demonstrate idempotent processing or deduplication
at the side-effect boundary. For at-most-once behavior, explain the loss risk
when an owner fails after claiming but before completing work.

## 7. Required tests

- Two instances attempt to claim the same work.
- Owner pauses or loses connectivity beyond a lease boundary.
- Former owner resumes after ownership transfer.
- Fencing rejects stale commits.
- New instance starts while old instance drains.
- Ownership renewal fails during active processing.
- Coordinator is unavailable during shutdown.
- Recovery replays unfinished work without duplicating committed effects.
- Rollback of a replacement does not orphan or double-assign work.

Use deterministic coordination fixtures where possible. Do not run destructive
multi-instance experiments against production data without explicit approval.
