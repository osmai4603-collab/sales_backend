# Documentation Blueprint — Output Contract

Use this as the standard output structure. Adjust section depth to the project size, but keep the core traceability and prioritization fields.

## 1. Executive assessment

State:

- Overall documentation condition in plain language.
- Whether the main issue is missing conceptual explanation, stale information, fragmented ownership, duplication, conflicting descriptions, or a mixture.
- The highest-value documentation needs.
- Whether the analysis was broad, focused, or constrained.

Do not invent a percentage-complete score unless a defined denominator and reproducible measurement method exist. Prefer evidence-based qualitative assessment.

## 2. Scope and limitations

Include:

- Repository/project areas inspected.
- Documentation roots and governance sources found.
- Important areas not accessible or not inspected.
- Assumptions used to proceed.
- Confidence in the overall analysis.

## 3. Conceptual map

Summarize purpose, actors, capabilities/domains, critical workflows, key concepts, boundaries, information ownership, external relationships, and significant constraints. Keep it concise and evidence-backed.

## 4. Documentation candidate register

Use one record per cohesive concept. Recommended fields:

| Field | Required content |
|---|---|
| ID | Stable short identifier within the report, e.g. DOC-01 |
| Concept | The knowledge to preserve, named as a concept rather than a file |
| Reader need | Who needs it and what question it answers |
| Why document it | Consequence, complexity, reuse, coordination, or rediscovery rationale |
| Required coverage | Topics and boundaries the document should explain |
| Evidence | Repository-relative locators and what they establish |
| Evidence strength | Strong, Moderate, or Weak |
| Confidence | High, Medium, or Low |
| Existing coverage | Adequate, Partial, Stale, Missing, Duplicated, Conflicting, Unverified, or Not applicable |
| Canonical home | Existing document, proposed path, or section in another document |
| Form | Conceptual explanation, reference, procedure, decision record, or combination |
| Priority | Critical, High, Medium, or Low, with score out of 15 |
| Dependencies | Concepts/documents that should be understood first |
| Decision | Create, update, consolidate, link, investigate, defer, or no action |

When the table becomes too wide, use a compact summary table plus detailed candidate cards/sections. Never omit evidence and rationale merely to keep the report short.

## 5. Proposed documentation structure

Show a small, proposed tree rooted at the discovered docs location. Mark every new or changed path as proposed. For each document, add a one-sentence purpose and the concept IDs it covers.

Do not include empty categories merely because a template contains them. Do not force the project into a predetermined taxonomy.

## 6. Prioritized plan

For each work wave, list:

- Objective.
- Candidate IDs and proposed documents.
- Dependencies.
- Why this order is appropriate.
- Completion evidence/acceptance criteria.

## 7. Existing documentation issues

List stale, duplicated, conflicting, fragmented, orphaned, or poorly indexed documents. Identify a canonical home only when the evidence or governance rules support it.

## 8. Deferred and excluded topics

List meaningful candidates not recommended as standalone documentation and explain why: local detail, already covered, generated authority, low value, unstable, insufficient evidence, or out of scope.

## 9. Open questions and decisions needed

List questions that affect correctness, ownership, language, governance, or document boundaries. Do not ask the user to resolve questions that can be answered from available evidence.

## 10. Validation and status

Report the quality gates checked, what could not be checked, and whether project files were modified. In default mode, explicitly state: **Analysis only — no project files were changed.**

## Compact candidate template

### DOC-XX — [Concept name]

- **Reader need:**
- **Why it deserves documentation:**
- **Required coverage:**
- **Evidence:**
- **Evidence strength / confidence:**
- **Existing coverage:**
- **Canonical home:**
- **Recommended form:**
- **Priority:** [band] — [score]/15
- **Dependencies:**
- **Decision:**
