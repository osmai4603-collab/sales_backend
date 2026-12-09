# Documentation Value and Prioritization Model

Prioritize knowledge by the cost and risk of not understanding it, not by the ease of writing it or the amount of code associated with it.

## 1. Value tests

For each candidate, ask:

1. **Understanding:** Would the absence of this explanation make it materially harder to understand the system or its domain?
2. **Correctness:** Could misunderstanding it cause incorrect behavior, decisions, or outcomes?
3. **Risk:** Could misunderstanding it cause security, privacy, data integrity, availability, compliance, or financial harm?
4. **Coordination:** Does it cross boundaries or require multiple people/components to agree on the same meaning or contract?
5. **Rediscovery cost:** Would a future contributor spend substantial time reconstructing it?
6. **Reuse:** Is the knowledge used by several parts, audiences, or workflows?
7. **Change support:** Does it help people make future changes without violating hidden assumptions?
8. **Operational necessity:** Must someone know it to run, support, recover, or maintain the system?

A candidate should not be included merely because it can be described. There must be a clear reader need.

## 2. Scoring dimensions

Score each dimension from 0 to 3:

| Dimension | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| Consequence of misunderstanding | Negligible | Local inconvenience | Material rework or user impact | Critical integrity, security, availability, or high-impact outcome |
| Centrality and reach | Isolated | One narrow area | Several areas or a key workflow | Cross-cutting or foundational |
| Rediscovery difficulty | Obvious/self-evident | Easy to infer | Requires tracing multiple sources | Tacit, distributed, or difficult to reconstruct |
| Change and coordination pressure | Rarely changes; no coordination | Occasional local change | Recurring changes or cross-boundary coordination | Frequent, multi-party, or contract-sensitive change |
| Audience and operational need | No recurring reader need | Occasional specialist use | Regular contributor/operator use | Essential for onboarding, safe change, or critical operation |

Maximum score: 15.

Suggested priority bands:

- **Critical (13–15):** must be addressed early; omission creates serious risk or blocks safe operation/change.
- **High (10–12):** important shared or complex knowledge; schedule in the first practical waves.
- **Medium (6–9):** useful durable knowledge with moderate consequence or reach.
- **Low (0–5):** optional, local, self-evident, or low-consequence knowledge; often defer or keep in a more lightweight form.

Use judgment. Explain any adjustment to the suggested band. A high-risk concept may be Critical even if evidence coverage is incomplete; clearly state that uncertainty does not reduce the risk of resolving it.

## 3. Confidence is separate from priority

Do not mix evidence confidence with documentation priority.

- Priority answers: **How important is it to preserve this knowledge?**
- Confidence answers: **How strongly do the available sources support our understanding of it?**

A concept can be Critical with low confidence. That should produce a high-priority discovery question, not a confident document containing guesses.

## 4. Implementation sequencing

Prioritize in this order unless dependencies justify otherwise:

1. Establish foundational mental models and vocabulary needed to understand later pages.
2. Capture high-consequence rules, boundaries, state/lifecycle behavior, and operating procedures.
3. Document cross-area interactions, ownership, information lifecycle, and integration contracts.
4. Add specialist reference, supporting mechanisms, and lower-risk contributor guidance.
5. Align indexes, ownership, review triggers, and maintenance governance.

## 5. Dependencies and grouping

Record dependencies when one document requires another concept to be understood first. Keep the plan executable:

- Group related concepts into one document when they share an audience, purpose, owner, and change pattern.
- Separate them when combining them would create an oversized or confusing page.
- Avoid one giant “everything” document.
- Avoid tiny pages that have no independent reader purpose.
- State whether a concept is a standalone document, a section in another document, or a link to an existing authority.

## 6. Reasons to defer or reject

Common defensible reasons include:

- Already adequately covered by a canonical document.
- Exhaustively described by an authoritative generated reference; only its meaning or use needs explanation elsewhere.
- Trivial or obvious from local context.
- No stable project-specific knowledge beyond the implementation itself.
- Low consequence and low rediscovery cost.
- Not confirmed by sufficient evidence.
- Better governed outside this repository, with a local link or explanation only where necessary.

Record why a candidate is deferred, rejected, or left unresolved when the decision is not obvious.
