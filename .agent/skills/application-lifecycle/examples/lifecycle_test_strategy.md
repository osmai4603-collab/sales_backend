# Lifecycle Test Strategy

The aim is to prove behavior at lifecycle boundaries, not merely that helper
functions return expected values.

## Test layers

### State-transition tests

Verify every legal transition and reject illegal transitions. Include stop
requests received during preparation and startup, plus repeated transitions.

### Preparation and rollback tests

Inject failure after each resource acquisition point. Verify that every
previously acquired resource is released exactly once, in safe order, and that
all cleanup errors are retained alongside the root failure.

### Readiness and admission tests

Prove that readiness remains false until every mandatory startup gate passes.
Prove that drain closes local admission before waiting for external
propagation. Verify that work arriving concurrently with the transition is
either accepted before the gate closes or rejected after it closes, never left
in an undefined intermediate state.

### Drain and deadline tests

Use controllable synchronization to hold work in-flight. Verify both successful
completion and deadline expiration. Assert the documented disposition of
unfinished work.

### Concurrency tests

Issue concurrent stop requests and verify that only one global shutdown runs.
Exercise races between startup completion, fatal component failure, and stop
requests. Validate that resources are not released while active dependents may
still use them.

### Cleanup tests

Make one cleanup action fail and verify later actions still run. Verify error
aggregation and that the final outcome is not misreported as clean.

### Runtime failure and recovery tests

Exercise transient and permanent failures, retry exhaustion, capability-local
failure, shared-dependency failure, restart with active work, recovery racing
with termination, and failure during recovery. Verify that admission remains
closed for unsafe capabilities and that retry budgets are bounded.

### Work-integrity tests

Inject interruption before and after each meaningful side effect, checkpoint,
commit marker, and acknowledgement. Test duplicate delivery, concurrent
duplicate execution, ambiguous timeouts, compensation failure, and restart
recovery. Assert durable business outcomes, not only process state.

### Distributed ownership tests

When multiple instances can own shared work, test duplicate claims, lease loss,
former-owner resumption, stale-generation rejection/fencing, rolling overlap,
and coordination outage. Verify that ownership transfer cannot produce
conflicting commits or orphaned work.

### Observability tests

Verify that attempted and completed transitions are distinguishable, critical
phase durations and deadlines are emitted, readiness/admission contradictions
are detectable, and cleanup/unfinished-work outcomes remain visible. Ensure
telemetry does not expose secrets or use unbounded metric dimensions.

### Runtime contract tests

Where the hosting environment has a termination deadline, validate the whole
sequence against that deadline, including the safety margin. Verify platform-
specific trigger and escalation behavior in the actual runtime environment.

## Test design principles

- Prefer barriers, completion channels, latches, and explicit state hooks over
  arbitrary sleeps.
- Make clocks and deadline sources controllable where practical.
- Test through the real application coordinator, not only isolated helpers.
- Include realistic dependencies that can fail, delay, or ignore cancellation.
- Verify observable outcomes: accepted work, completed work, state, cleanup
  order, aggregated errors, and final termination result.
- Do not mark an unexecuted test as passed.

## Minimum acceptance suite

A minimally credible lifecycle suite demonstrates preparation rollback,
startup gating, readiness timing, drain admission closure, in-flight work
handling, stop idempotency, cancellation timeout, cleanup continuation after
failure, and total deadline compliance. Where applicable, it also demonstrates
retry exhaustion, recovery safety, duplicate-effect protection, checkpoint
recovery, stale-owner fencing, and telemetry for critical lifecycle outcomes.
