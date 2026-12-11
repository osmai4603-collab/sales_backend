# Skill Development Roadmap

## Purpose

This roadmap evolves `ux-experience-design-planner` while preserving its core identity: an independent, technology-agnostic UX/UI planning skill downstream from product/backend requirements and upstream from visual design/implementation.

## Delivered in version 1.1.0

### P0 — Output completeness and consistency

- [x] Added templates for all 12 canonical deliverables.
- [x] Added supporting templates for evidence, existing-interface assessment, and complex interactions.
- [x] Aligned names and responsibilities between the deliverables, templates, README, and references.
- [x] Expanded the platform decision record to separate surface, OS/version policy, browser/version policy, form factor, and input modes.
- [x] Defined stable UX identifiers and traceability minimums.
- [x] Defined document-control and safe-update rules.
- [x] Defined deterministic gate and overall-readiness criteria.

### P1 — Design method depth

- [x] Added a visual-direction decision framework.
- [x] Added existing-interface assessment.
- [x] Added interaction behavior specification.
- [x] Added enterprise/data-dense UI patterns.
- [x] Added responsive/adaptive strategy.
- [x] Expanded light/dark tokens, component states, and design governance.
- [x] Clarified required Arabic/English locales vs. initial/fallback application locale.

### P2 — Evidence and governance foundations

- [x] Added evidence quality/confidence guidance and source-conflict handling.
- [x] Added change-impact mapping requirements.
- [x] Added token/component governance and exception handling.
- [x] Added a reusable Prompt guide.

## Next development cycle

### P3 — Scenario-based skill validation

Run the skill against representative projects rather than treating package inspection as proof of design quality:

1. **Data-dense administrative product** — tables, filters, bulk actions, role permissions, high-volume workflows.
2. **Sales/commerce product** — browse/search, transaction flow, pricing clarity, confirmation, failure recovery.
3. **Cross-platform product** — responsive web plus mobile or desktop, with justified platform differences.
4. **Desktop/operational product** — multiple OS targets, keyboard-first tasks, peripherals, long sessions.
5. **Arabic/English product** — RTL/LTR, mixed-direction identifiers, localized formats, long-text expansion.
6. **Existing product redesign** — preserve good patterns, identify defects, trace changes, and avoid destructive documentation updates.

For each scenario, review:

- source fidelity and evidence labels;
- user/task coverage;
- platform/OS decision quality;
- navigation and screen traceability;
- theme and token completeness;
- responsive/adaptive behavior;
- localization and accessibility coverage;
- validation criteria and honest execution status;
- output consistency and safe file updates.

Use `tests/acceptance-scenarios.md` as the test protocol. Record actual findings and update this roadmap only after scenario execution.

## Future enhancements (only when evidence shows a need)

- Add domain-specific pattern references only for repeated needs across multiple projects; keep the core skill generic.
- Add sample completed artifacts to illustrate quality without presenting them as universal defaults.
- Add a machine-checkable schema for IDs and cross-document references if the skill runtime supports reliable validation.
- Add deeper design handoff formats only when a stable downstream design tool/workflow is identified.

Do not add a technology-specific implementation layer to this skill. Keep design-file generation, frontend coding, and backend requirements as separate responsibilities.
