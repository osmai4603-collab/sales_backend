# Platform and Provider Migration Methodology

Use when moving workloads, data or capabilities between platforms, providers, managed services or operating models.

## Required sequence
1. Inventory platform capabilities in use, dependencies, proprietary features, data formats, identity, networking, observability, automation and contractual obligations.
2. Separate workload movement from redesign; record feature parity gaps and deliberate behavior changes.
3. Assess portability, lock-in, licensing, data egress, residency, compliance, support, service limits and exit options.
4. Define target capability mapping, operational responsibility split, security model, resilience and cost assumptions.
5. Plan data/state movement, identity and access transition, integration updates, observability continuity and support handoff.
6. Rehearse representative workloads, failure/recovery, performance, capacity, security and cost under realistic conditions.
7. Validate functional outcomes and operational equivalence; document accepted platform differences.
8. Cut over by workload/wave with explicit ownership and contingency triggers.
9. Preserve export/exit capability and approve source/provider termination separately.

## Required evidence
Capability mapping; portability/lock-in assessment; legal/contract review where relevant; security and residency review; performance/cost comparison; recovery/export test; workload acceptance; and exit/decommission approval.

## Failure traps
Assuming feature names imply equivalent semantics, underestimating egress/contract constraints, losing observability or identity controls, and failing to test practical exit/recovery.
