# Migration Observability and Progress Control

Define measures before execution. Select only metrics meaningful to the migration; do not fabricate universal thresholds.

## Metric families
- **Progress:** planned/completed units, batches, waves, capabilities or assets; remaining work and forecast.
- **Freshness/consistency:** replication lag, queue depth, last synchronized position, stale-read window, in-flight work.
- **Integrity:** accepted/rejected records, duplicates, missing identities, orphan relationships, aggregate variance, invariant failures.
- **Execution health:** throughput, retry rate, failure rate, checkpoint age, duration and resource utilization.
- **Service health:** availability, latency, error rate, saturation, user journey success and support incidents.
- **Security/control:** access anomalies, failed authorization, exposure events, secret handling and audit coverage.

## Define each measure
For every metric record: name, purpose, calculation/source, scope, sampling cadence, baseline, expected range/threshold, severity, alert recipient, response action, evidence retention and limitations. Thresholds must be agreed by the relevant owner and tied to impact/tolerance.

## Operational rules
- Establish pre-migration baseline and compare like-for-like windows.
- Separate migration-induced signals from unrelated background variation where possible.
- Monitor both source and target during coexistence and after cutover.
- Define stop/pause triggers and who can act on them before execution.
- Ensure dashboards/alerts do not expose sensitive data.
- Track lag and reconciliation, not merely throughput or percentage complete.
- Close monitoring only after the agreed stabilization window and ownership handoff.
