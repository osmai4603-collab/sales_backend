# Changelog

## 1.2.0 — 2026-12-09

### Added
- Canonical UI Requirements (`UIR`), Evidence (`EVD`), and Acceptance Criteria (`AC`) registers in the requirements pack template.
- Tool-neutral Requirements Pack Validator covering ID integrity, references, required relationships, contract/readiness consistency, orphan detection, and honest automated/manual reporting.
- Change Impact and Large-Project Governance reference for baseline comparison, impact propagation, shared IDs, project slices, record lifecycle, and documentation ownership.
- Existing UI and User Validation Assessment for current-state inventory, user research evidence, divergence classification, and workflow validation.
- Explicit session lifecycle, client data freshness/cache/persistence, synchronization, and real-time/event update analysis.
- Expanded worked example with linked evidence, OPR/CTR/FLD, NEED/VAL/WF/SCR/UIR, AC, and validator records.
- Additional quality gates for existing UI reconciliation, change/scale/documentation governance, and validator integrity.

### Changed
- Preserved the original 13-phase workflow and role boundaries while strengthening phase controls and handoff criteria.
- Normalized contract identifiers: `OPR` = operation inventory, `CTR` = consumer/use-specific contract readiness, `FLD` = contract field occurrence/semantics.
- Separated discovery scope disposition counts from inspection status counts in the coverage template.
- Expanded evidence sources to include frontend repositories, user research, support/analytics, prior requirements, and release/change artifacts.
- Added read-only-by-default analysis and explicit restrictions against unauthorized state-changing inspection or production access.
- Extended state, contract, cross-cutting, quality-gate, and handoff guidance for session, data lifecycle, and live-update behavior.

### Preserved
- Technology-agnostic scope and language/framework neutrality.
- User-task-centered screen derivation.
- Evidence-based analysis and separation of facts, inferences, assumptions, validation, and product decisions.
- Backend-to-UI requirements role; no visual design or frontend/backend implementation responsibility.
- Existing 13-phase workflow and all prior v1.1.0 discovery, contract, integration, prioritization, and traceability controls.

## 1.1.0 — 2026-12-09

### Added
- Mandatory Backend Discovery Coverage Matrix with separate scope and inspection statuses.
- Operation inventory and disposition for UI-relevant, system-to-system, internal, policy-excluded, and unknown operations.
- Field-level Frontend Contract Readiness records and Ready/Conditional/Blocked/Not applicable states.
- Bidirectional traceability and reconciliation checks for requirements, operations, screens, evidence, gaps, and acceptance criteria.
- Stakeholder/workflow validation records, MoSCoW prioritization, release placement, dependencies, and Given/When/Then acceptance criteria.
- Backend/UI integration-boundary suitability assessment.
- Cross-cutting and non-functional applicability screening with evidence and measurable acceptance rules.
- Expanded requirements template and 12 quality gates.

### Changed
- Updated workflow phases and completion criteria to make the new controls mandatory when applicable.
- Normalized requirements pack records to stable IDs and cross-references to reduce duplication.
- Expanded worked example to illustrate discovery, contract, validation, priority, and traceability controls.

### Preserved
- Technology-agnostic scope.
- User-task-centered screen derivation.
- Evidence-based analysis and separation of facts, inferences, assumptions, and product decisions.
- Existing UI-state catalog and original analysis principles.
