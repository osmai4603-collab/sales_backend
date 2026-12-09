# Evidence and Traceability Standard

## 1. Why traceability is mandatory

Traceability prevents an attractive but unsupported interface specification. A reviewer must be able to move from a UI requirement back to the validated user need, workflow, backend behavior, authorization rule, or approved decision that justifies it. A reviewer must also be able to move forward from an in-scope backend operation to its UI disposition and from each acceptance criterion to the requirement it verifies.

Traceability exposes missing backend capabilities, unverified assumptions, unconsumed operations, and unsupported screens before frontend work is committed.

## 2. Evidence record

Create one evidence record for each source finding used by material requirements.

| Field | Meaning |
|---|---|
| Evidence ID | Stable identifier, e.g. `EVD-001` |
| Source type | Implementation, API contract, test, runtime observation, schema, policy, product document, stakeholder confirmation, user observation |
| Exact location | Repository path plus symbol/route/test/section; line range if stable and available |
| Source revision/date | Commit, build, document version, or date where available |
| Observed fact | What the source demonstrates, stated narrowly |
| Scope | Which capability/workflow/operation/field it supports |
| Limitations | What the evidence does not prove |
| Confidence | High/Medium/Low |
| Validation role | Technical behavior, user need, authorization, product decision, operational constraint, etc. |

Evidence statement example:

> `EVD-014` — Authorization policy and associated test show that an operator can read records belonging to their assigned organization but cannot approve them. This confirms organization-scoped read access for the tested route; it does not prove that all record types use the same policy.

## 3. Evidence hierarchy and triangulation

No single source is universally authoritative. Prefer the source closest to the behavior being claimed and triangulate important requirements.

Typical interpretation:
- Executable implementation plus relevant tests: strong evidence of implemented behavior.
- Runtime observation in a controlled environment: strong evidence of observed behavior for that environment and configuration.
- Formal API contract: evidence of intended interface shape; verify implementation where possible.
- Domain rules and application services: evidence of business constraints and outcomes.
- Authorization tests/policies: evidence of access decisions for tested scope.
- Database constraints: evidence of persistence invariants, not necessarily the complete business rule.
- Approved product decisions and stakeholder confirmation: evidence of agreed intent within the named scope.
- User observation/feedback: evidence of observed tasks or needs for the observed users/context, not necessarily all users.
- Product documentation: evidence of intended behavior, not proof that it is implemented or still current.
- Names, comments, TODOs, examples, and inferred conventions: weak evidence; do not use alone to assert capability or user need.

If sources disagree, create a contradiction record. Do not choose the source that best fits a proposed UI. Preserve date/revision and scope when sources may differ over time.

## 4. Confidence labels versus validation status

Confidence and validation are separate dimensions.

| Label | Use when | Reporting rule |
|---|---|---|
| Verified | Directly demonstrated by authoritative implementation/runtime evidence | State exact behavior scope and source |
| Corroborated | Multiple independent sources agree | Name the sources and limits |
| Inferred | A reasoned interpretation, not directly established | Explain reasoning and impact |
| Assumed | Temporary value used to continue analysis | State validation owner/condition |
| Unconfirmed | Evidence is insufficient to determine behavior | Do not specify as supported behavior |
| Contradicted | Sources disagree | Describe conflict and block unsafe conclusions |

Confidence level:
- **High:** direct, current evidence with meaningful corroboration.
- **Medium:** direct evidence exists but coverage/configuration is limited.
- **Low:** indirect or incomplete evidence; use only as a hypothesis.

For user need/workflow validation, separately use `Confirmed`, `Disputed`, `Unvalidated`, or `Not applicable` as defined in `09-prioritization-validation-and-acceptance.md`. Backend confidence cannot upgrade user validation status.

## 5. Stable identifiers

Use stable, unique identifiers and do not renumber existing items after review. Suggested prefixes:

| Prefix | Item |
|---|---|
| `COV` | Backend discovery coverage item |
| `CAP` | Business capability |
| `DOM` | Domain concept |
| `ACT` | Actor or permission rule |
| `NEED` | User/business need |
| `VAL` | User/workflow validation record |
| `WF` | User workflow |
| `OPR` | Backend operation/interface inventory item |
| `CTR` | Contract/readiness assessment for an OPR and intended consumer/use/version |
| `FLD` | Field occurrence/semantics within a CTR request or response |
| `CUI` | Current UI screen/flow inventory item (existing-state record) |
| `SCR` | Target screen or substantial interaction surface |
| `UIR` | UI functional requirement |
| `DAT` | Field/data presentation rule |
| `STA` | State or transition |
| `ERR` | Error or failure condition |
| `BND` | Integration boundary assessment |
| `NFR` | Non-functional/cross-cutting requirement |
| `XCON` | Cross-cutting applicability screening record |
| `GAP` | Backend, contract, authorization, evidence, integration, or decision gap |
| `DEC` | Product, UX, security, or architecture decision |
| `PRI` | Prioritization/release decision where separately recorded |
| `REL` | Release/baseline |
| `EVD` | Evidence item |
| `AC` | Acceptance criterion |
| `CHG` | Change/baseline comparison and impact record |
| `SLI` | Bounded analysis slice in a large project |

A single source may support multiple requirements, and a single requirement may need several sources. Do not force one-to-one mappings.

### Canonical contract identifier model

- `OPR` identifies the discovered operation/interface independently of a particular UI consumer.
- `CTR` identifies the contract semantics and readiness for a specific intended consumer/use/version of that operation. Use separate `CTR` records when contract variants or compatibility expectations differ materially.
- `FLD` identifies a field within a `CTR` and direction (request/response/event). Do not reuse one `FLD` ID for different meanings merely because technical names match. A shared semantic may be cross-linked explicitly.

### Canonical registers

Maintain one canonical definition for every active `UIR`, `EVD`, and `AC`. The requirements pack template supplies dedicated registers. Other sections refer to those IDs and may provide context, but must not redefine the canonical requirement, evidence fact, or acceptance outcome inconsistently.

## 6. Requirement classification

Tag each requirement as one of:
- **Existing-backend supported:** can be implemented against verified existing behavior and a Ready contract/boundary.
- **Backend change required:** an operation, rule, control, or contract must be added or corrected.
- **Product decision required:** business policy must be selected before behavior is final.
- **UX decision required:** interaction design needs a choice but no backend change is implied.
- **Validation required:** user/business need or workflow remains unvalidated.
- **Assumption:** temporary interpretation awaiting confirmation.

This classification is separate from MoSCoW priority, severity, and readiness.

## 7. Forward traceability chain

Use this chain where applicable:

`User need → Validation record → Capability → Workflow → Screen/action → UI requirement → Backend operation/contract/rule → Evidence/decision → Acceptance criterion`

A requirement is weak when one of these links is missing without explanation. A non-user-facing cross-cutting requirement may begin from an approved policy, standard, contract, or security decision rather than a user need.

## 8. Bidirectional reconciliation rules

Run these checks before handoff:

### Requirement-to-source checks

- Every `UIR` links to a `NEED`/`WF` or a justified non-user-facing source.
- Every `UIR` links to a `SCR`/action or cross-cutting scope.
- Every `UIR` links to a `CTR`/`OPR`/domain rule or an explicit `GAP`/`DEC`.
- Every material `UIR` links to one or more `EVD` records or a clearly marked assumption.
- Every material `UIR` has at least one `AC`.
- Every `UIR` has a MoSCoW priority and release target, or an explicit Unassigned status with reason.

### Source-to-requirement checks

- Every in-scope UI-relevant `OPR` maps to one or more workflows/requirements or an explicit reason it is not used.
- Every `SCR` maps to a user workflow or documented navigation/operational rationale.
- Every `AC` maps to at least one `UIR`.
- Every material `UIR`, `EVD`, and `AC` has exactly one canonical active record in its register.
- Every `OPR` referenced for UI use maps to an appropriate `CTR`; every UI-used contract field maps to `FLD` or a justified domain/display rule.
- When a change is assessed, every material impacted artifact links to a `CHG` record or an explicit No impact/Not assessed disposition.
- Every `EVD` cited in a claim has an exact source location and stated limitation.
- Every `GAP`/`DEC` maps to affected requirements/workflows and a resolution action.
- Every relevant `COV` item is reflected in the coverage summary and residual limitations.

### Integrity checks

- No dangling IDs or references to nonexistent records.
- No duplicate active IDs.
- No acceptance criteria or requirements silently orphaned.
- No conflicting copies of the same canonical fact in multiple sections.
- Contradictory evidence remains visible until resolved.
- Superseded records remain identifiable and are not reused.

A traceability percentage may be reported only with an explicit denominator and rule. Report orphan counts and classes; do not hide them behind an aggregate score.

## 9. Example traceability row

| Need/validation | Workflow | Screen/action | Requirement | Operation/contract/rule | Evidence/decision | Acceptance | Priority/release |
|---|---|---|---|---|---|---|---|
| `NEED-002` / `VAL-002` | `WF-003` | `SCR-005` / Review request | `UIR-021` | `OPR-008`, `CTR-008`, `ACT-004`, `STA-006` | `EVD-014`, `EVD-018` | `AC-031` | Must / Release 1 |

## 10. Validator handoff

Use `references/13-requirements-pack-validator.md` to check identifier uniqueness, reference integrity, required links, orphan records, contract/readiness consistency, and pack-level readiness claims. Report automated and manual checks separately. A validator confirms structural consistency only; it does not certify the truth of a user need, the authority of evidence, or the correctness of business interpretation.

## 11. Handling evidence and traceability gaps

When evidence or a link is unavailable:
1. State the exact unknown behavior or missing relationship.
2. Explain which UI decision/requirement depends on it.
3. Identify the minimum evidence or approval needed to resolve it.
4. Classify delivery impact: informational, conditional, or blocking.
5. Name a decision owner only when known.
6. Do not fill the gap with a convention from another project.
7. Keep the affected scope out of Ready status until the blocking link is resolved.
