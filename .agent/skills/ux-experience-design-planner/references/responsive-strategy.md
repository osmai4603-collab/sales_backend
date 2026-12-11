# Responsive and Adaptive UX Strategy

## Purpose

Define how the experience changes with available space, input mode, orientation, and task context. Responsive design is not simply shrinking a desktop layout or assigning arbitrary device-specific breakpoints.

## 1. Inputs

- Supported surfaces, OS/browser policy, and form factors.
- Known viewport/usable-area constraints.
- Primary and secondary tasks per form factor.
- Keyboard, pointer, touch, stylus, and assistive input needs.
- Content/data density and reading order.
- Navigation complexity and task criticality.
- Accessibility text resizing, zoom, and reflow requirements.

## 2. Content-driven layout ranges

Define ranges based on when the content or task becomes difficult to use. If numeric breakpoints are not supported by a design system or tested viewport, mark proposed values as provisional and explain how they should be validated.

| Range/context | Usable area assumption | Layout strategy | Navigation | Density | Overflow behavior | Validation |
| --- | --- | --- | --- | --- | --- | --- |
| Constrained | | | | | | |
| Intermediate | | | | | | |
| Expanded | | | | | | |

## 3. Pattern-specific behavior

For each relevant pattern, state what changes and why:

- global and contextual navigation;
- sidebars and secondary panels;
- tables and multi-column data;
- forms and validation summaries;
- dialogs, drawers, and confirmation surfaces;
- dashboards, charts, and filters;
- toolbars and action groups;
- long content and reading views.

## 4. Input adaptation

- Keyboard-first behavior and shortcuts:
- Pointer hover/focus behavior:
- Touch target and gesture expectations:
- Avoid gesture-only critical actions:
- Focus order and restoration after adaptive transitions:
- Hardware/peripheral needs:

## 5. Reflow, zoom, and overflow

Specify text resizing, zoom, reflow, orientation, minimum content area, horizontal scrolling exceptions, sticky regions, and how the user returns to hidden content. Do not hide critical task content or actions without an accessible alternative.

## 6. Responsive acceptance checks

- Critical journeys complete at every supported range.
- Content priority and action prominence remain appropriate.
- No unintended clipping, overlap, or inaccessible overflow.
- Tables/complex data have a usable constrained-space strategy.
- Navigation changes preserve findability and orientation.
- RTL/LTR and theme behavior remain valid.
- Keyboard, touch, and assistive input remain usable.
