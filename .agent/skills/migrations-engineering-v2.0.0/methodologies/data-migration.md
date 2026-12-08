# Data Migration Methodology

Use for moving, copying, transforming, consolidating or splitting records, files, events or other persisted state. Apply `references/data-integrity-and-transformation.md` as well.

## Required sequence
1. Inventory entities, authoritative sources, keys, relationships, volumes, partitions, retention and consumers.
2. Profile completeness, validity, uniqueness, distribution, temporal fields, encodings, units and anomalous records.
3. Agree field/entity mapping, identity preservation/remapping, defaults, derivations, normalization, precision, timezone and rejected-record policy with data owners.
4. Define consistency model, snapshot boundary, change capture, ordering, deletion propagation, replay and conflict policy.
5. Select batch, incremental, streaming, snapshot/reload or hybrid approach based on volume, change rate, outage and consistency needs; do not assume one.
6. Rehearse representative samples and full-scale estimates; verify throughput, capacity, restartability and reconciliation.
7. Execute bounded batches with durable checkpoints, lineage, reject handling and lag monitoring.
8. Reconcile identities, relationships, domain invariants, aggregates and semantic samples; explain every material difference.
9. Freeze/synchronize writes or use an approved consistency protocol for cutover; verify target authority and consumer behavior.
10. Retain source and migration artifacts until acceptance, retention and recovery gates permit decommissioning.

## Required decisions
Source-of-truth by entity and phase; treatment of deletes; late-arriving updates; duplicate identity; invalid/orphan records; tolerated differences; privacy controls; lineage retention; replay boundaries; and data-owner acceptance.

## Failure traps
Counts-only validation, lossy defaults, silent truncation, precision/timezone drift, duplicate replay, orphan creation, stale target, untracked rejects, inconsistent snapshots, and premature source deletion.
