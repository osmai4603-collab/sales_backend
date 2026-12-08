# Recovery & Cutover Reference

## Recovery design
For each critical failure mode, document:
- detection signal and trigger threshold;
- containment action;
- decision owner and escalation path;
- recovery choice: retry, resume, restore, reverse, switch back, or roll forward;
- prerequisites and expected impact;
- data consistency implications;
- verification criteria and evidence.

## Rollback versus roll-forward
Rollback reverses the migration or returns operation to a prior state. It may be unsafe after new writes, irreversible transformations, external side effects or contract changes. Roll-forward corrects the target state or advances to a safe compatible state. State explicitly which is viable at each phase.

## Recovery points
Define safe checkpoints, durable progress markers, replay boundaries and treatment of in-flight work. Do not assume that restoring one component restores the whole system consistently.

## Cutover checklist
- Acceptance criteria passed and independently reviewed.
- Source/target ownership and write routing are unambiguous.
- In-flight work is drained, transferred or reconciled.
- Monitoring, alerting and support ownership are active.
- Communication and escalation contacts are ready.
- Cutover decision is authorized and recorded.
- A defined observation window and reversal/forward-recovery trigger exist.

## Decommissioning
Do not remove the source, compatibility layer, backups or migration artifacts until acceptance, stabilization, retention, audit and recovery conditions are met. Decommissioning is a separate gated decision.
