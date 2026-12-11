# Evidence Quality and Confidence Guidance

## Purpose

Keep design decisions grounded and make uncertainty visible. Confidence is an assessment of the evidence, not a statement of certainty by the agent.

## 1. Evidence types

- Approved requirement or policy.
- Authoritative business rule or domain reference.
- Direct user research/interview/usability result.
- Contextual observation or workflow evidence.
- Product analytics or support evidence.
- Existing interface/design artifact.
- Stakeholder statement or decision.
- Secondary source or external guidance.
- Agent inference or design hypothesis.

Record what the source actually supports. Do not convert a stakeholder preference into a user need or an interface observation into a user-research finding.

## 2. Confidence levels

| Confidence | Use when | Limitations to record |
| --- | --- | --- |
| High | Direct, current, authoritative, and specific evidence supports the claim | Scope and exceptions |
| Medium | Credible but indirect, partial, context-limited, or moderately dated evidence | What is not proven |
| Low | Weak inference, ambiguity, assumption, or unverified secondary source | Validation required |

## 3. Conflict handling

1. Identify the exact claims that conflict and their sources.
2. Determine whether the difference is scope, timing, user group, product version, or true contradiction.
3. Preserve the approved current rule as the interim baseline when safe.
4. Record affected journeys/screens/platforms and the risk of each interpretation.
5. Assign a decision owner or state that ownership is unknown.
6. Mark the design decision `Pending` until resolved; do not conceal the conflict.

## 4. Evidence-to-decision chain

For every material decision, link: source/evidence → user need or requirement → design choice → affected artifacts → validation method. If any link is missing, mark the gap and explain the consequence.

## 5. Claims to avoid

Do not say “users want”, “research shows”, “validated”, “compliant”, “supported”, or “approved” unless a source or completed test substantiates the claim. Use “hypothesis”, “recommendation”, “proposed”, or “pending validation” as appropriate.
