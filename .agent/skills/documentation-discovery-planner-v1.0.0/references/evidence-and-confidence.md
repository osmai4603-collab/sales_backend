# Evidence, Traceability, and Confidence

The Documentation Blueprint is only useful when findings can be checked. Evidence is mandatory for material claims and recommended document candidates.

## 1. Evidence source types

Use whatever the project actually provides. Possible sources include:

- Implemented behavior and responsibility boundaries.
- Tests and executable examples that demonstrate expected behavior.
- Public or internal contracts and specifications.
- Configuration definitions and representative configuration files.
- Operational procedures and deployment descriptions.
- Existing documentation, decision records, and contribution guidance.
- Change history, issue references, or recorded design discussions when available.
- Explicit clarification from the project owner/user.

Do not assume any one source type is complete or authoritative by default.

## 2. Evidence record

For every important candidate, record:

- **Locator:** repository-relative path, stable section/heading, symbol, test, configuration name, record ID, or another useful locator.
- **What it demonstrates:** the specific behavior, responsibility, relationship, rule, or decision supported.
- **Evidence class:** implementation, test, contract, configuration, operations, decision, existing documentation, history, or user confirmation.
- **Limitations:** what it does not establish.

Use line numbers when available and reliable. Do not invent line numbers or cite broad folders as if they prove a specific behavior.

## 3. Evidence strength

Classify important findings:

- **Strong:** directly demonstrated by current behavior or a clear authoritative contract/decision, preferably corroborated by another source.
- **Moderate:** supported by a credible source but not fully corroborated, or based on a coherent interpretation of several artifacts.
- **Weak:** indirect, ambiguous, incomplete, or based on naming/convention rather than demonstrated behavior.

Weak evidence must be explicitly qualified. Do not write normative documentation from weak evidence.

## 4. Statement categories

Use precise wording:

- **Observed:** “The current implementation does …” followed by evidence.
- **Corroborated:** “The implementation and its tests both show …” followed by evidence.
- **Inferred:** “This appears to represent …; this interpretation is inferred from …”
- **Unconfirmed:** “The available repository does not establish whether …”

Avoid unsupported language such as “always,” “guarantees,” “the intended design,” or “the official rule” unless authoritative evidence supports it.

## 5. Handling conflicting sources

When documentation, implementation, tests, contracts, or decisions disagree:

1. Record the competing claims and their sources.
2. Determine whether the project has an explicit source-of-truth policy for this kind of information.
3. Consider recency and scope, but do not assume the newest artifact is automatically authoritative.
4. Identify whether the discrepancy is a stale document, behavior drift, an undocumented migration, or an unresolved design question.
5. Do not silently rewrite the truth to match one source.
6. Recommend a resolution owner or decision only if the project provides enough evidence to identify one; otherwise mark ownership as unknown.

## 6. Confidence labels

Assign a confidence level to each important candidate or major finding:

- **High:** multiple consistent evidence sources or a clear authoritative source.
- **Medium:** credible evidence exists, but some aspects remain unverified.
- **Low:** important uncertainty, ambiguous interpretation, or incomplete access.

Confidence is about understanding, not importance. Keep risk and confidence separate.

## 7. Traceability rule

Every proposed document must connect to one or more evidenced concepts. Every accepted concept must connect to at least one reader need and one evidence trail. If no evidence can be found, list it as an open discovery question rather than presenting it as a confirmed project concept.
