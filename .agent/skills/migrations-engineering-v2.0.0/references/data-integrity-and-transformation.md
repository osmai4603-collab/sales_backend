# Data Integrity & Transformation Reference

Apply this reference whenever data, records, files, identities or state are moved or transformed.

## Before transformation
- Identify authoritative sources, entities, keys, relationships, constraints and retention rules.
- Profile shape, completeness, invalid values, duplicates, nullability, cardinality and distribution.
- Define mapping rules, defaults, normalization, derivation, precision, timezone, encoding and units.
- Define treatment for unknown, invalid, orphaned, duplicate and conflicting records.
- Establish baseline measures and invariants.

## During transformation
- Preserve stable identity or document identity remapping.
- Make batches/checkpoints bounded and restartable where applicable.
- Define ordering and dependency constraints.
- Make retries safe; prevent duplicate application.
- Capture rejected records and reasons without leaking sensitive values.
- Track progress and lag using meaningful measures.
- Preserve lineage from source record/state to target result when required.

## After transformation
Reconcile using multiple independent methods where appropriate:
- source/target counts by meaningful partition;
- unique identity coverage and duplicate detection;
- relationship/orphan checks;
- aggregates, totals, ranges and domain invariants;
- checksums or content comparisons where meaningful;
- sampled semantic inspection;
- consumer-level behavior and business outcomes.

A matching row count alone does not prove equivalence. Explain exclusions, filters, expected transformations and tolerated differences. All tolerances must be approved and measurable.

## Data protection
Classify data, minimize transfer, protect transit and rest, restrict access, manage secrets separately, control logs and temporary copies, and securely dispose of temporary artifacts according to policy.
