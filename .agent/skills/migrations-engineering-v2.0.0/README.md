# Migrations Engineering v2.0.0

A reusable, technology-agnostic skill for classifying, assessing, designing, planning, executing, validating, recovering and auditing migrations across data, schema, applications, infrastructure, APIs/contracts, platforms, configuration and system boundaries.

## Primary role
The Migration Engineering Specialist (MES) orchestrates the lifecycle, coordinates specialist roles, maintains decision/evidence traceability and escalates unresolved risks. It does not replace the authority of business/data, security, service, change or risk owners.

## Package structure
- `SKILL.md` — entry point, roles, modes, workflow, controls and completion definition.
- `core/` — classification, decision framework, RACI/authority, change control and agent execution boundaries.
- `methodologies/` — type-specific methods for data, schema, application, infrastructure, API/contract and platform migrations.
- `references/` — lifecycle, integrity, risk, recovery, execution, dependencies and observability.
- `templates/` — reusable artifacts for assessment, contracts, dependencies, planning, readiness, execution, evidence, validation, recovery, risks and final outcome.
- `validation/` — original scenarios plus behavioral, role-compliance, neutrality and release acceptance tests.

## Use
Install this directory in the agent's skills directory according to the host agent's skill-loading convention. The entry point is `SKILL.md`. Select only applicable methodologies and deliverables; record not-applicable items with rationale.

## Design principles
- Technology-neutral core; discover context before selecting mechanisms.
- Proportionate assurance based on migration impact.
- Explicit role authority and separation of execution from validation.
- Recovery and change control designed before execution.
- Evidence-led decisions; completion based on verified outcomes.
- Agent capability is not user authorization.

## Version
2.0.0 — Expanded governance, classification, specialized methodologies, templates, observability and validation.
