# Lifecycle Risk Scoring Model

Use this model to rank lifecycle findings consistently across reviewers and
projects. It is a prioritization aid, not a substitute for engineering
judgment. Record the observed evidence and assumptions behind every score.

## 1. Score likelihood and impact separately

### Likelihood (L)

| Score | Definition | Typical evidence |
|---:|---|---|
| 1 — Rare | Requires an exceptional combination of conditions; no known occurrence. | Defensive path with deterministic controls and no observed incidents. |
| 2 — Unlikely | Plausible but difficult to trigger under normal operation. | Narrow race or unusual dependency failure. |
| 3 — Possible | Can occur during ordinary failure, load, restart, or deployment conditions. | Reproducible test, known operational pattern, or weak guard. |
| 4 — Likely | Expected to occur periodically or under common operating conditions. | Repeated incidents, frequent timeout, or common path lacking control. |
| 5 — Almost certain | Occurs routinely or is deterministically reachable under stated conditions. | Reproduced defect or direct evidence of a normal-path failure. |

### Impact (I)

Choose the highest credible impact supported by the application context.

| Score | Definition | Lifecycle examples |
|---:|---|---|
| 1 — Negligible | Brief, local inconvenience with no material work or data impact. | Non-critical telemetry flush is skipped; no operational consequence. |
| 2 — Minor | Limited degradation; easy recovery; no material integrity impact. | Optional component becomes unavailable while safe core work continues. |
| 3 — Moderate | Significant service degradation or bounded rework; recoverable work may be delayed. | Drain timeout delays jobs or requires controlled retry. |
| 4 — Major | Broad outage, material work loss/duplication, prolonged recovery, or important consistency risk. | A worker loses uncheckpointed work or a shared dependency closes too early. |
| 5 — Critical | Irrecoverable or systemic data-integrity/safety impact, broad uncontrolled processing, or severe availability failure. | Financial side effect can be duplicated or committed work becomes unrecoverable. |

## 2. Calculate the base risk score

`Risk Score = Likelihood (L) × Impact (I)`

| Score | Base level | Default handling |
|---:|---|---|
| 1–4 | Low | Track or accept with rationale and owner. |
| 5–9 | Medium | Schedule a proportionate mitigation. |
| 10–16 | High | Prioritize remediation and define interim controls. |
| 17–25 | Critical | Treat as an urgent blocker; contain before normal release where applicable. |

The score does not reduce the importance of a low-frequency catastrophic
scenario. Apply the override rules below where warranted.

## 3. Mandatory override rules

Escalate to **Critical** regardless of the multiplication result when credible
evidence shows any of the following:

- Irrecoverable corruption, loss, or duplication of high-value business data.
- Unbounded admission or processing after the application has become unsafe.
- A shutdown path that can destroy durable work or violate a safety/legal
  requirement without detection or recovery.
- A systemic ownership/fencing defect that permits concurrent actors to commit
  conflicting side effects.

Escalate at least to **High** when:

- A required termination deadline is routinely exceeded.
- A critical dependency can be released while active dependents may still use it.
- Fatal failure can leave the application accepting work without a safe mode.
- Recovery depends on undocumented manual intervention for a critical path.

Document the override and evidence; do not silently change the numeric score.

## 4. Severity, remediation priority, and confidence are different

Do not conflate these fields:

- **Severity:** potential harm if the finding is realized (Critical/High/Medium/Low).
- **Likelihood:** estimated chance under the stated operating conditions.
- **Priority:** order in which the team should address it (P0/P1/P2/P3), considering
  severity, exposure, mitigation availability, dependencies, and release context.
- **Confidence:** strength of evidence supporting the finding (High/Medium/Low).

Default priority guidance:

| Priority | Use when |
|---|---|
| P0 | Critical risk, a release-blocking lifecycle invariant, or a defect that makes safe operation impossible. |
| P1 | High risk or a significant gap in a critical lifecycle path; address in the next planned remediation cycle. |
| P2 | Medium risk or meaningful control/coverage gap with a viable workaround. |
| P3 | Low risk, documentation clarity, or non-blocking maintainability improvement. |

Priority may differ from severity. Explain the reason whenever it does.

## 5. Residual risk

After proposing or implementing a mitigation, score the residual risk again.
Record:

- Original L, I, score, and any override.
- Mitigation and its verification evidence.
- Residual L, I, and score.
- Remaining assumptions, compensating controls, and risk owner.

Do not lower a score merely because code was changed. Lower it only after the
relevant control is verified and the resulting exposure is understood.

## 6. Required finding format

For each finding, record:

- Finding ID and concise title.
- Evidence and observed behavior.
- Failure scenario and affected work/data/capability.
- Likelihood (1–5) with rationale.
- Impact (1–5) with rationale.
- Base score and severity.
- Any mandatory override and its justification.
- Remediation priority and explanation.
- Confidence and unresolved assumptions.
- Proposed mitigation and acceptance evidence.
- Residual score after verification, when available.

Avoid false precision. If likelihood cannot be estimated from available
information, state the uncertainty and use a conservative range or mark the
score provisional rather than inventing operational statistics.
