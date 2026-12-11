# Requirements Pack Validator — Validation Protocol

## 1. Purpose and limits

This reference defines a tool-neutral validation protocol for the requirements pack. It checks identifier integrity, required relationships, status consistency, and traceability completeness. It supports automation where the pack is stored in structured or parseable form; the same checks may be completed manually when tooling is unavailable.

A validator can detect missing or inconsistent records. It cannot determine by itself whether a user need is true, a business rule was interpreted correctly, a stakeholder actually approved a workflow, or a source is authoritative. Those remain analyst/reviewer judgments supported by evidence.

Never claim that a pack was automatically validated unless a validator actually ran against the stated version. Record tool/method, pack revision, date, checks executed, and known limitations.

## 2. Validation inputs

The validator/reviewer needs access to the canonical records for:

- `COV`, `CAP`, `DOM`, `ACT`, `NEED`, `VAL`, `WF`, `OPR`, `CTR`, `FLD`, `BND`, `CUI`, `SCR`, `UIR`, `DAT`, `STA`, `ERR`, `NFR`, `XCON`, `GAP`, `DEC`, `CHG`, `SLI`, `PRI`, `REL`, `EVD`, and `AC`, as applicable.
- Cross-reference fields in the requirements pack.
- Source revision, pack version, scope, exclusions, and approval state.

A focused pack may omit genuinely out-of-scope record classes, but must state why. Missing an applicable record is not the same as marking it Not applicable.

## 3. Validation classes

Report each check as **Pass**, **Warning**, **Fail**, or **Not applicable**. Include affected IDs and evidence. A warning is not a pass; it means the pack needs review but the condition does not automatically invalidate all affected scope.

### 3.1 Structural checks

- Every record has an ID in the correct namespace/prefix and an identifiable canonical definition.
- IDs are unique across the entire pack and all project slices.
- Required fields for the record type are populated or explicitly marked Unknown/Unassigned with rationale.
- Status values belong to the vocabulary defined by the relevant reference.
- No empty placeholder such as `[TBD]` remains hidden in a record reported as complete.

### 3.2 Referential checks

- Every referenced ID exists in the canonical registry.
- Each reference points to the expected record type (for example, a screen reference cannot resolve to an evidence record).
- No dangling, misspelled, duplicate-active, or circular reference exists unless the relationship is explicitly defined as reciprocal.
- Superseded/retired IDs are not silently reused as active definitions.
- Every cross-slice reference resolves in the shared global registry.

### 3.3 Requirement completeness checks

For each material `UIR`:

- It has a canonical statement, scope/actor/condition where relevant, and classification.
- It links to a `NEED`/`WF` or an approved non-user-facing policy/source.
- It links to a `SCR`/action or an explicit cross-cutting scope.
- It links to a `CTR`/`OPR`/domain rule or a specific `GAP`/`DEC`.
- It links to one or more `EVD` records or a visibly marked assumption awaiting validation.
- It links to at least one `AC`.
- It has MoSCoW priority and release placement, or an explicit Unassigned state with reason.
- It has no unresolved blocker while being classified as fully buildable.

### 3.4 Evidence checks

For every `EVD` used to justify a material claim:

- Source type, exact location, source revision/date, observed fact, scope, limitations, and confidence are recorded as available.
- Sensitive values are redacted.
- The claim does not exceed what the evidence demonstrates.
- Stakeholder validation claims cite an actual confirmation/observation/product decision rather than backend evidence alone.
- Contradictory sources remain linked to a `GAP`/`DEC` or conflict record until resolved.

### 3.5 Acceptance checks

- Every material `AC` maps to at least one `UIR`.
- Every material `UIR` has one or more `AC` records.
- Each criterion contains a Given, When, and Then outcome (or an explicitly justified equivalent for a non-interaction requirement).
- The Then clause is observable and testable, not merely a restatement of the requirement.
- Relevant negative, permission, boundary, validation, conflict, duplicate, asynchronous, and uncertain-outcome cases are covered where applicable.
- Acceptance criteria do not assert unapproved numeric targets or compliance outcomes.

### 3.6 Operation, contract, and boundary checks

Use the canonical model:

- `OPR` identifies the discovered backend operation/interface in the operation inventory.
- `CTR` identifies a specific contract/readiness assessment for an `OPR` and its intended consumer/use. A single `OPR` may have multiple `CTR` records when materially different consumers, versions, or use cases require separate assessment.
- `FLD` identifies a field occurrence/semantics within a `CTR` request or response. Reuse the same `FLD` only when it refers to the same contract field with unchanged meaning; otherwise create a distinct field record and cross-link the semantic relationship.

Validate that:

- Every UI-relevant `OPR` has at least one applicable `CTR` or an explicit blocker explaining why no contract can be assessed.
- Every UI action/query maps to the correct `OPR` and `CTR`.
- Every field displayed, entered, filtered, or acted upon by the UI maps to `FLD` or a domain/display rule.
- `Ready` contracts have evidenced authentication/authorization scope, request/response semantics, validations, errors, and applicable concurrency/idempotency/async behavior.
- `Conditional` contracts name conditions and affected use; `Blocked` contracts identify the missing semantics/control; `Not applicable` has a rationale.
- A contract cannot be `Ready` for a use whose integration boundary is `Not suitable` or whose suitability is Unknown for a material security/correctness issue.

### 3.7 Workflow, screen, and operation reverse checks

- Every primary workflow has actor, prerequisites, main/alternative paths, outcome, state changes, failure/recovery, timing, validation status, and evidence/limitation.
- Every `SCR` has a workflow link or documented navigation/operational rationale.
- Every material action has a permission and record-state condition.
- Every in-scope `OPR` has a UI/system/internal/policy/unknown disposition.
- Every UI-relevant `OPR` maps to a workflow/requirement or a justified non-use disposition.
- Existing frontend behavior, when supplied, has a supported/divergent/unsupported/unknown assessment rather than being accepted by default.

### 3.8 Readiness consistency checks

- `Ready` is allowed only when evidence, permissions, contract semantics, boundary suitability, UI states, acceptance criteria, and relevant cross-cutting obligations are sufficient for the stated bounded use.
- `Ready with conditions` identifies each condition, affected IDs, and the point before which it must be resolved.
- `Not ready` or `Evidence insufficient` is used when a critical unknown/contradiction prevents safe specification.
- A partially inspected scope is not reported as fully Ready.
- Unknown applicability is not treated as Not applicable.
- Requirement priority, risk severity, contract readiness, and release approval are treated as separate dimensions.

## 4. Required validator report

| Field | Required content |
|---|---|
| Pack version/revision | Exact requirements pack version and source baseline |
| Validation date | Date of validation |
| Method | Automated tool/name/version or manual protocol |
| Scope | Whole pack or named slices |
| Checks run | Structural, references, completeness, evidence, acceptance, contract, workflow, readiness |
| Result | Pass / Warning / Fail / Not applicable per check group |
| Counts | Total records, duplicate IDs, dangling references, orphan requirements/ACs/operations, unresolved blockers, warnings |
| Exceptions | Affected IDs, reason, owner/status, impact |
| Limitations | Checks that could not be automated or sources unavailable |
| Overall result | Pass / Conditional / Fail / Not run |

Do not compress the result into a single percentage without showing the denominator and the unresolved exception counts. A high ratio cannot override a critical security, authorization, business-rule, or contract blocker.

## 5. Severity and outcome

- **Fail:** a required record is missing, a reference is invalid, a material requirement is unsupported/untestable, or a readiness claim contradicts recorded evidence.
- **Warning:** the record is structurally valid but needs a human decision, validation, or quality improvement that does not invalidate all associated scope.
- **Not applicable:** the check truly does not apply and a reason is recorded.
- **Pass:** the check was performed and satisfied for the stated scope.
- **Not run:** no check was performed; do not relabel this as Pass or Not applicable.

A pack-level result is **Fail** if any critical referential or readiness inconsistency affects the claimed Ready scope. It is **Conditional** when warnings/conditions remain visible and the unaffected scope is separable. It is **Pass** only when all applicable required checks pass for the stated scope.

## 6. Manual execution procedure

When no automation is available:

1. Read the canonical registry and confirm ID uniqueness by namespace and across project slices.
2. Walk every cross-reference column and resolve each referenced ID against the registry.
3. Review each `UIR` against the requirement completeness rules.
4. Reverse-walk `OPR`, `SCR`, `EVD`, `GAP`/`DEC`, and `AC` records to find orphans.
5. Compare contract statuses with boundary suitability and the readiness summary.
6. Compare coverage counts with individual coverage entries and confirm denominators.
7. Review contradictory evidence, unvalidated workflows, unknown applicability, and superseded records.
8. Record the validator report with `Method = Manual protocol`; list unperformed checks as Not run.

## 7. Exit checklist

- [ ] Validation was run against a named pack revision.
- [ ] Automated versus manual method is accurately identified.
- [ ] IDs are unique and all references resolve.
- [ ] Required UIR/EVD/AC registers are complete.
- [ ] Contract ID relationships follow OPR → CTR → FLD.
- [ ] Forward and reverse traceability checks are complete.
- [ ] Readiness classifications agree with recorded evidence and blockers.
- [ ] Orphans, exceptions, warnings, and unrun checks are disclosed.
- [ ] No aggregate score hides a critical failure.
