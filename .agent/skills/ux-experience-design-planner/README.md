# UX Experience & Interface Design Planner

**Version:** 1.1.0  
**Purpose:** A technology-independent skill that turns approved product requirements and user context into an actionable UX/UI experience blueprint before design or frontend implementation.

## What this skill does

It plans the user experience and interface behavior: user/task understanding, platform and operating-system scope, information architecture, navigation, journeys, screen specifications, interaction behavior, visual direction, design tokens, light/dark themes, responsive behavior, Arabic/English localization, accessibility, validation, traceability, and handoff.

It does **not** define backend capabilities, change approved business rules, create frontend code, or select an implementation technology stack.

## Relationship to Backend-to-UI Requirements Analyst

The upstream requirements skill identifies what users need to do and what product capabilities are supported. This skill determines how those capabilities are organized, navigated, presented, and experienced. Preserve upstream requirement IDs and report conflicts rather than silently changing them.

## Package structure

- `SKILL.md` — mission, boundaries, workflow, deliverables, quality gates, readiness rules.
- `PROMPT.md` — copy-ready prompt template and guidance for invoking the skill.
- `templates/` — canonical templates for the 12 deliverables and supporting specifications.
- `references/` — decision frameworks for design direction, navigation, platform/OS, responsive behavior, enterprise UI patterns, evidence, governance, and quality.
- `CHANGELOG.md` — version history.
- `ROADMAP.md` — completed development work and next validation cycle.
- `tests/acceptance-scenarios.md` — repeatable scenarios for testing the skill across product types.

## Default use

1. Provide the skill and the approved Requirements Pack, if available.
2. Include existing interface/design assets and known platform, brand, locale, and accessibility constraints.
3. Use the prompt in `PROMPT.md` or a project-specific equivalent.
4. The default output directory is `docs/ux/`, unless the project already has a documented convention.
5. The agent must inspect existing artifacts, preserve valid decisions, and report file creation/update actions.

The baseline locales are Arabic and English. The initial application locale and fallback locale are separate product decisions and must not be inferred from a user's location.

## Readiness

The skill reports `Ready`, `Conditionally ready`, or `Not ready` using the explicit criteria in `SKILL.md`. A created document is not automatically complete, and planned validation is not the same as executed validation.
