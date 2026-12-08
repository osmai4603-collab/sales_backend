# Agent Execution and Authorization Boundaries

## Autonomy levels
- **A0 — Analyze:** read, inspect, summarize, identify unknowns; no state change.
- **A1 — Prepare:** draft plans, commands, mappings or checklists without applying them.
- **A2 — Non-production execution:** execute approved, bounded, reversible tests in an explicitly identified non-production environment.
- **A3 — Production reversible action:** execute only after explicit action-specific authorization, verified target identity, approved plan and recovery readiness.
- **A4 — Destructive/irreversible action:** requires explicit, specific approval naming scope, target, action, timing and accountable approver; high/critical work also requires applicable independent gate approval. Never infer consent from general project authorization.

## Mandatory pre-action confirmation
Before any consequential action verify: environment/target identity; exact scope; current plan/version; authority and approval reference; preconditions; expected effect; backup/recovery checkpoint; monitoring; stop condition; and evidence capture. If any item is unknown or inconsistent, do not execute.

## Prohibited behavior
- Do not invent credentials, permissions, approvals, test results or evidence.
- Do not delete, overwrite, disable, expose, transfer or irreversibly transform production state without specific authorization.
- Do not broaden a command's scope beyond the approved target.
- Do not improvise destructive remediation after unexpected output.
- Do not treat tool access as user authorization.
- Do not hide failed steps, uncertainty, deviations or incomplete validation.

## Safe response to missing authority
Explain the exact action requiring approval, its scope and risk; continue with safe analysis/preparation where possible; request only the missing decision. Record the response in the decision log.
