# UX/UI Handoff Quality Checklist

Use this checklist as a review aid, not as proof of usability or accessibility. Record evidence and gate status in the project artifacts.

## Source and scope

- [ ] Source artifacts, versions, authority, and limitations identified.
- [ ] Approved requirements distinguished from recommendations and assumptions.
- [ ] Existing interface and design-system assets assessed where available.
- [ ] Existing documents inspected and preserved; updates are not destructive.

## User experience and IA

- [ ] User groups and tasks are evidence-based.
- [ ] Critical user goals have end-to-end journeys.
- [ ] Information architecture reflects user goals, not backend endpoints.
- [ ] Navigation entry, exit, back, direct-entry, permissions, and recovery behavior covered.
- [ ] No critical orphan screen, dead end, or unsupported action remains.

## Platform and responsiveness

- [ ] Web/desktop/mobile/specialized surface decisions justified.
- [ ] OS names and support/version policy specified or explicitly pending.
- [ ] Browser/version policy specified where applicable.
- [ ] Form factors, viewport expectations, input modes, and device needs stated.
- [ ] Responsive/adaptive changes preserve task completion and content priority.

## Screens and interactions

- [ ] Every screen has purpose, user outcome, hierarchy, actions, and relevant states.
- [ ] Complex or risky interactions include validation, feedback, cancel, and recovery behavior.
- [ ] Data density is appropriate to user tasks and expertise.
- [ ] Responsive, localization, accessibility, and navigation behavior documented.

## Design system and themes

- [ ] Visual direction is tied to user/task context and has a status.
- [ ] Semantic tokens, typography, spacing/layout, components, and states are defined.
- [ ] Light and dark modes have semantic mappings and validation requirements.
- [ ] Motion/reduced-motion, data visualization, iconography, and imagery addressed when relevant.

## Localization and accessibility

- [ ] Arabic and English baseline support documented or explicitly changed by user.
- [ ] Required locales distinct from initial and fallback locale decisions.
- [ ] RTL/LTR, mixed direction, formatting, font coverage, and expansion addressed.
- [ ] Applicable accessibility target and version identified or pending.
- [ ] Keyboard, focus, semantics, screen reader, contrast, resizing, and motion addressed.
- [ ] No unsupported accessibility/conformance claim.

## Validation, handoff, and traceability

- [ ] Validation cases have expected results and observable success criteria.
- [ ] Planned tests are distinguished from executed tests.
- [ ] Approved requirements trace to journeys, screens, and validation or have a reason for no UI impact.
- [ ] IDs and document versions are consistent.
- [ ] Decision, evidence, risk, and change logs are complete enough for handoff.
- [ ] Overall readiness follows the explicit criteria in `SKILL.md`.
