# Design Blueprint — Guidance and Required Structure

Use `templates/design.md` as the canonical output template. This reference explains the decisions that must be made; do not create a second competing structure.

## 1. Design intent

Connect visual decisions to product outcomes, user groups, critical tasks, and experience principles. State non-goals and constraints. Separate supplied brand rules from proposed visual recommendations.

## 2. Visual direction

Use `visual-direction-framework.md` to assess candidate directions. Describe the selected direction with observable design rules, record alternatives and trade-offs, and identify its status/approval. Avoid adjectives without implementation meaning.

## 3. Foundations

### Color tokens

Use semantic roles rather than palette-only labels. Include background, surface/elevated surface, primary/secondary/accent, text hierarchy, border/divider, focus, selected, disabled, success, warning, danger, info, overlay, and visualization roles as applicable. Record light/dark mapping and actual contrast-check status.

### Typography

Specify hierarchy for display, headings, body, labels, helper/error, captions, and numeric/data content as relevant. Address Arabic shaping, Latin coverage, fallback, line-height, weight, and resizing. Verify licensing/availability before claiming a specific font is approved.

### Spacing and layout

Define spacing and sizing scales, content widths, grids, density modes, and responsive ranges with rationale. Avoid arbitrary values detached from product needs or platform requirements.

### Shape, elevation, and iconography

Define border, radius, elevation, overlay, icon style, directional rules, and mirroring exceptions. Maintain sufficient visual differentiation in both themes.

## 4. Components and states

For each reusable component, record purpose, variants, size/density options, states, platforms, responsive behavior, localization constraints, accessibility, and consuming screens. Use enterprise-ui-patterns.md for tables, filters, complex forms, bulk actions, dashboards, and operational states.

## 5. Theme behavior

Specify light and dark as semantic mappings, not inverted palettes. Define initial mode, system preference, user override, persistence, theme switching, imagery/logo/chart behavior, contrast validation, and reduced-motion handling.

## 6. Motion and feedback

Motion must clarify state change, spatial relationships, or task feedback. Define reduced-motion alternatives and ensure essential status is available without animation. Define loading, progress, success, error, and destructive-action feedback patterns.

## 7. Responsive and density rules

Use `responsive-strategy.md`. Adapt navigation, tables, forms, dialogs, charts, side panels, and action groups to available space and input mode. Preserve task completion and information priority.

## 8. Governance

Use `design-governance.md` to define token/component ownership, source of truth, contribution/approval, versioning, deprecation, exceptions, and impact analysis.
