# Schema and Structure Migration Methodology

Use for changes to data structures, formats, constraints, object models, file layouts or persisted representation.

## Required sequence
1. Inventory schema versions, constraints, indexes/relationships, producers, consumers and operational tooling.
2. Define semantic changes separately from representation changes; document invariants and compatibility expectations.
3. Classify each change as additive, compatible, conditionally compatible, breaking or destructive.
4. Design staged evolution where feasible: expand compatible structures; deploy compatible readers/writers; backfill/transform; validate; switch consumers; contract/remove obsolete structures only after usage evidence and approval.
5. Specify mixed-version behavior, default/null semantics, ordering, validation constraints and downgrade/forward-recovery limits.
6. Rehearse with representative data and concurrent access patterns; measure locking, latency, capacity and failure behavior.
7. Validate old/new consumers, data invariants, constraints and operational performance throughout coexistence.
8. Remove deprecated structures only through a separate gated change with evidence that no active consumer depends on them.

## Required evidence
Versioned schema/contract diff; compatibility matrix; consumer inventory; migration/backfill results; constraint validation; performance/rehearsal evidence; deprecation usage evidence; and approved removal decision.

## Failure traps
Assuming additive means harmless, deploying incompatible readers before writers, dropping fields before consumer migration, changing semantics without mapping, and assuming downgrade is safe after new-format writes.
