# Backend-to-UI Requirements Analyst

**Version:** 1.2.0  
**Type:** Analysis and requirements-definition skill  
**Technology dependency:** None

## Purpose

This skill guides an analyst or AI agent through discovering an existing backend, establishing transparent discovery coverage, validating user workflows, and converting verified capabilities, domain rules, permissions, operation contracts, integration boundaries, and failure behavior into prioritized, testable user-interface requirements.

It remains deliberately independent of programming languages, backend frameworks, frontend frameworks, databases, API styles, hosting models, and design systems. Its role is requirements analysis and handoff; it is not a visual-design or implementation skill.

## What changed in 1.2.0

This release strengthens traceability, lifecycle coverage, change governance, and handoff quality without replacing the original 13-phase workflow or changing the skill's identity:

- Adds canonical `UIR`, `EVD`, and `AC` registers so important records have one authoritative definition.
- Normalizes operation/contract/field identities as `OPR → CTR → FLD`.
- Adds a tool-neutral validation protocol for duplicate IDs, dangling references, orphans, readiness contradictions, and forward/reverse traceability.
- Adds baseline/change-impact analysis across contracts, workflows, screens, requirements, tests, and releases.
- Adds large-project decomposition with global IDs, bounded analysis slices, cross-slice reconciliation, and explicit coverage limits.
- Adds existing UI comparison and a method for distinguishing user research, analytics, current implementation, and approved product intent.
- Expands analysis for session expiry/renewal/revocation, permission changes, data freshness, caching/persistence, offline synchronization, and real-time/event-driven updates.
- Adds read-only-by-default analysis and explicit limits on production access or state-changing inspection.
- Expands quality gates, handoff records, and the fictional end-to-end worked example.

## Package contents

- `SKILL.md` — role, mission, workflow, required deliverables, standards, and completion criteria.
- `references/01-analysis-playbook.md` — repository inspection, capability discovery, frontend comparison, change impact, and contract analysis.
- `references/02-requirements-pack-template.md` — reusable requirements pack with canonical registers and validation/change records.
- `references/03-evidence-and-traceability.md` — evidence model, stable IDs, contract ID model, canonical registers, and bidirectional traceability.
- `references/04-ui-state-and-interaction-catalog.md` — UI states, session/data lifecycle, live updates, and interaction behavior.
- `references/05-quality-gates.md` — quality gates and readiness decision.
- `references/06-worked-example.md` — fictional end-to-end evidence-to-requirements example.
- `references/07-backend-discovery-coverage.md` — discovery inventory, status model, and coverage exit criteria.
- `references/08-frontend-contract-readiness.md` — operation-level and field-level contract specification using OPR/CTR/FLD.
- `references/09-prioritization-validation-and-acceptance.md` — stakeholder validation, MoSCoW, release planning, and Given/When/Then acceptance criteria.
- `references/10-integration-boundary-assessment.md` — suitability assessment for backend/UI integration boundaries.
- `references/11-cross-cutting-requirements-assessment.md` — applicability screening and evidence-backed non-functional requirements.
- `references/12-change-impact-and-large-project-governance.md` — baseline comparison, impact propagation, multi-module analysis, ID governance, and documentation handoff.
- `references/13-requirements-pack-validator.md` — tool-neutral structural, referential, readiness, and traceability validation protocol.
- `references/14-existing-ui-and-user-validation.md` — existing UI comparison, user research evidence, validation records, and divergence classification.

## Installation

Place the `backend-to-ui-requirements` directory in the skills location supported by your agent or development environment. For environments that use an agent skill convention, the entry file is `SKILL.md`.

## Invocation example

> Use the `backend-to-ui-requirements` skill to inspect this backend project and produce a traceable, prioritized UI requirements pack for the customer and operations workflows. Establish discovery coverage, validate user tasks where evidence is available, assess every UI-relevant operation contract and integration boundary, compare the existing frontend if supplied, analyze session/data/live-update behavior where applicable, and run the requirements-pack validator. Do not implement the frontend. Use read-only inspection, cite repository evidence, and separate verified behavior from gaps, assumptions, unvalidated needs, and product decisions.

## Recommended use

1. Make the backend repository and relevant documentation available.
2. Identify the module/system scope and exclusions, if known.
3. Provide the existing frontend, user research, or approved product evidence when available.
4. For a change request, identify the baseline and target revision.
5. Run the skill in analysis mode with read-only inspection by default.
6. Review unvalidated workflows, blocked contracts, impact records, priorities, and open decisions with their owners.
7. Hand the accepted requirements pack to product, UX, frontend, backend, QA, security, and operations reviewers.

The skill defines and validates requirements; it does not generate or implement a visual design or frontend code unless a separate task explicitly requests that work.
