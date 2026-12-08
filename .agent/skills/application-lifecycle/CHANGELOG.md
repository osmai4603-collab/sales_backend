\
# Changelog

## 2.0.0

- Renamed and reframed the skill as `service-lifecycle` to make it reusable
  across applications and projects.
- Removed language-, framework-, protocol-, infrastructure-, and vendor-bound
  examples and directives.
- Replaced implementation-specific source files with technology-neutral
  lifecycle patterns and verification templates.
- Added application archetypes for request-serving, background processing,
  scheduled/batch work, and composite applications.
- Added an explicit lifecycle state model, dependency ownership rules,
  partial-failure rollback, single-flight termination, bounded deadlines,
  admission control, and cleanup error aggregation requirements.
- Added mandatory repository inspection, failure analysis, evidence discipline,
  test strategy, acceptance criteria, and audit report structure.
- Removed universal timeout values and platform-specific assumptions.

## 1.x

Previous release was specialized for one server runtime and protocol family.
