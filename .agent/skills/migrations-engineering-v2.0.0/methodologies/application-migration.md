# Application Migration Methodology

Use when moving, replacing, consolidating, decomposing or materially changing application capabilities or runtime behavior.

## Required sequence
1. Inventory user journeys, capabilities, business rules, interfaces, scheduled jobs, background work, operational procedures and service-level expectations.
2. Establish behavioral baseline using representative scenarios, outputs, error cases, permissions and performance signals.
3. Separate behavior to preserve from behavior intentionally changed; obtain product/business owner decisions for ambiguous semantics.
4. Map data ownership, integration contracts, identity, authorization, state/session handling, jobs, notifications and external side effects.
5. Choose staged replacement, parallel operation, strangler, rehost/replatform/refactor or controlled cutover; explain why and isolate unrelated redesign.
6. Define feature/traffic routing, coexistence, duplicate side-effect prevention, idempotency, user communication and fallback behavior.
7. Test functional equivalence, edge cases, security, accessibility where applicable, load, resilience, observability and operational runbooks.
8. Cut over by capability or cohort when feasible; monitor business outcomes and support signals, not just technical health.
9. Retire old capability only after adoption, dependency and retention evidence.

## Required evidence
Capability inventory; behavior/acceptance matrix; interface and data ownership map; coexistence/fallback design; representative test results; operational readiness; user/business acceptance; and retirement approval.

## Failure traps
Porting implementation without preserving semantics, losing hidden jobs/manual workflows, duplicate external side effects, session/identity discontinuity, and measuring only uptime while business journeys fail.
