# API and Contract Migration Methodology

Use for changes to service interfaces, message/event contracts, file exchange formats, protocols, semantics or versioning.

## Required sequence
1. Inventory producers, consumers, versions, usage patterns, criticality, authentication and error/retry behavior.
2. Capture current contract: fields, types, requiredness, semantics, ordering, idempotency, pagination, errors, rate limits and timing expectations.
3. Define target contract and classify changes for compatibility; distinguish syntactic from behavioral/semantic compatibility.
4. Establish versioning, negotiation, deprecation window, consumer migration sequence and support policy.
5. Define coexistence and routing, including duplicate delivery, replay, schema evolution, unknown fields and consumer lag.
6. Publish examples/contract tests and test all known consumers plus representative unknown/legacy behavior where feasible.
7. Observe usage and failures by consumer/version; do not remove old contracts until usage evidence and owner approval meet the deprecation criteria.
8. Validate end-to-end workflows, security, authorization, performance and error semantics after cutover.

## Required evidence
Consumer inventory; source/target contract diff; compatibility assessment; version/deprecation policy; contract and integration tests; usage telemetry; and removal approval.

## Failure traps
Assuming optionality changes are always compatible, changing error semantics, ignoring undocumented consumers, breaking idempotency/retry expectations, and removing old versions based on calendar date alone.
