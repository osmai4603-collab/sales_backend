# Risk & Compatibility Reference

## Risk dimensions
Assess at minimum: data loss/corruption, availability, integrity, security/privacy, compatibility, performance/capacity, operational complexity, external dependencies, cost, compliance, reversibility, vendor/platform dependency and human error.

Score likelihood and impact using a project-defined scale. Do not imply numerical precision unsupported by evidence. Include severity, rationale, exposure window, mitigation, contingency, owner and residual risk.

## Common failure patterns
- Unknown source state or undocumented dependencies.
- Transformation rules inferred rather than agreed.
- Hidden consumers or integrations.
- Incompatible versions during phased migration.
- Dual-write divergence and replay duplicates.
- Insufficient capacity or underestimated duration.
- Backup exists but cannot be restored.
- Validation based only on process exit status or aggregate counts.
- Cutover before consumers are ready.
- Premature source decommissioning.
- Secrets or sensitive data exposed in temporary artifacts/logs.
- No owner for post-migration operation.

## Compatibility contract
For every affected interface or consumer, specify supported source/target versions, behavior, data semantics, error handling, authentication/authorization, performance expectations, deprecation window and removal condition.

## Go/no-go principle
A high-impact unresolved risk without a tested mitigation or explicitly accepted exception is a no-go. Schedule pressure is not a risk treatment.
