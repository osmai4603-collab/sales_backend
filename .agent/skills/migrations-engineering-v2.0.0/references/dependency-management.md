# Dependency Discovery and Management

## Discovery method
1. Enumerate components, datasets, interfaces, teams, external parties, scheduled processes, reports, manual procedures and operational controls in scope.
2. Identify dependency direction and type: runtime, data, contract, identity/security, network, temporal/scheduling, legal/organizational or human.
3. For each edge record provider, consumer, purpose, criticality, version/contract, frequency, owner, failure behavior and evidence source.
4. Use multiple discovery methods where possible: architecture records, configuration and usage inspection, telemetry, interviews, operational logs, contracts and observed workflows.
5. Mark confidence and blind spots. Absence of evidence is not proof that a dependency does not exist.
6. Rank dependencies by criticality, coupling, migration order and blast radius; represent prerequisite relationships and cycles.
7. Define migration wave, compatibility window, owner confirmation and exit criterion for each affected dependency.
8. Reconcile the map during rehearsal and execution; changes trigger change control.

## Dependency record
| Provider | Consumer | Dependency type | Purpose/contract | Criticality | Owner | Evidence/confidence | Migration action/order | Exit criterion |
|---|---|---|---|---|---|---|---|---|

## Completion checks
All critical consumers have an owner and disposition; external/manual/scheduled dependencies are considered; sequencing respects prerequisites; unknowns have owners; and post-cutover evidence confirms dependencies work as expected.
