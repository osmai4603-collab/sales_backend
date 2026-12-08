# Infrastructure and Environment Migration Methodology

Use when moving compute, storage, network, runtime environments, facilities or operational infrastructure.

## Required sequence
1. Inventory assets, topology, dependencies, capacity, network paths, identity/trust boundaries, data locality, resilience and operational ownership.
2. Establish baseline availability, latency, throughput, utilization, failure modes, cost and recovery behavior.
3. Define target environment requirements, security zones, connectivity, naming, certificates, secrets, backup, monitoring, resilience and support model.
4. Map dependencies including DNS/routing, time, identity, licensing, external allowlists, integrations, batch windows and physical/organizational constraints.
5. Choose wave, parallel, replication, rehost/replatform or rebuild strategy; define sequencing and coexistence limits.
6. Rehearse provisioning, data/state movement, failover, rollback/forward recovery, capacity and network behavior.
7. Validate security posture, access paths, segmentation, encryption, performance, resilience, backup/restore, monitoring and operational runbooks.
8. Cut over in controlled waves; observe service-level and capacity signals; maintain a tested contingency path.
9. Decommission source infrastructure only after dependency, retention, security and cost-owner checks.

## Required evidence
Asset/dependency inventory; target architecture; security review; capacity model; connectivity tests; resilience/restore tests; wave plan; service validation; and decommission approval.

## Failure traps
Hidden network dependencies, trust-boundary drift, untested DNS/routing transitions, capacity mismatch, certificate/secret expiry, and deleting source resources before all consumers move.
