# Project Understanding Framework

This framework helps the analyst understand a project without assuming a particular technology, architecture style, business sector, or repository layout. It is a set of inquiry lenses, not a mandatory checklist that every project must satisfy.

## 1. Establish the system's identity

Seek answers to these questions:

- What problem does the project exist to solve?
- Who receives value from it, directly or indirectly?
- What is inside the project's responsibility, and what is outside it?
- Is it a product, platform, service, library, internal capability, tool, or a combination?
- What outcomes does it enable?
- What are its explicit constraints, assumptions, and non-goals?

Do not infer product intent solely from a repository name or a short README. Corroborate it with user-facing behavior, domain language, decisions, tests, and project guidance.

## 2. Identify actors and responsibilities

Look for human, organizational, and system actors, such as users, administrators, operators, external systems, scheduled processes, or other project components.

For each meaningful actor, discover:

- Their goals and responsibilities.
- What they may initiate, observe, approve, change, or reverse.
- What information they own or rely on.
- Which boundaries or permissions constrain them.

Do not assume that a role name implies its actual authority. Verify behavior and constraints.

## 3. Discover the domain model

Find the vocabulary the project uses to describe its subject matter. Identify:

- Core concepts and their definitions.
- Relationships between concepts.
- Identity and ownership of important entities or records.
- States and valid transitions.
- Invariants: conditions that must remain true.
- Policies and rules that shape outcomes.
- Terms that are overloaded, inconsistent, or used differently by different parts of the project.

A useful domain document explains meaning and relationships, not merely a list of data fields.

## 4. Discover capabilities and workflows

A capability describes what the system enables. A workflow describes how an outcome is achieved over time.

For each important workflow, look for:

- Trigger and expected outcome.
- Participating actors and responsibilities.
- Preconditions and validation rules.
- Main path and meaningful alternate paths.
- State changes and their causes.
- Side effects and interactions with other capabilities.
- Failure, retry, cancellation, compensation, or recovery behavior.
- Completion conditions and observable results.

Document a workflow when understanding its sequence or rules is important to correctness, support, integration, or future change.

## 5. Discover boundaries and collaboration

Understand how responsibilities are divided. Explore:

- Major conceptual components or areas of responsibility.
- What each area owns and what it deliberately does not own.
- Which concepts are shared and how shared ownership is governed.
- How requests, information, events, decisions, or responsibilities cross boundaries.
- Which dependencies are stable contracts and which are incidental implementation details.
- Where coordination, ordering, consistency, or authority matters.

A boundary document should explain why the boundary exists and what crosses it, not only show a box-and-arrow picture.

## 6. Discover information meaning and lifecycle

Investigate information as a conceptual asset:

- What important information exists and what it means.
- Who or what is authoritative for it.
- How it is created, validated, changed, shared, archived, or removed.
- Which transformations or derivations matter.
- What consistency, ordering, retention, privacy, or audit expectations apply.
- Which records or facts are snapshots, calculated values, copied values, or externally owned values.

Avoid duplicating exhaustive field-level references when an authoritative schema or generated contract already exists. Document meaning, ownership, lifecycle, and important constraints.

## 7. Discover external relationships and extension points

Identify meaningful relationships with external parties, systems, products, teams, or independently maintained parts of the repository.

Explore:

- What is exchanged and why.
- Which side owns each responsibility or decision.
- The contract, assumptions, versioning expectations, and compatibility constraints.
- How identity, errors, timeouts, retries, duplicate delivery, ordering, and partial completion are handled where relevant.
- How a new integration, provider, plugin, or capability is introduced.
- What is configurable versus fixed.

Document the conceptual integration model separately from exhaustive protocol or endpoint references when that improves clarity.

## 8. Discover trust, permissions, and sensitive boundaries

Where relevant, understand:

- Who or what may perform important actions.
- How identity and authority are established.
- How permissions are evaluated and where enforcement occurs.
- What separates tenants, customers, organizations, or trust zones.
- Which actions require approval, traceability, or separation of duties.
- What information or operations require special handling.

Do not infer a security guarantee from the presence of a mechanism name. Document only verified behavior and mark gaps or uncertainty.

## 9. Discover resilience and exceptional behavior

Explore behavior outside the ideal path:

- What can fail, and where failure is detected.
- Which work can be retried safely and under what conditions.
- How duplicate, delayed, missing, or out-of-order work is handled.
- What happens after interruption or partial completion.
- Which operations are reversible, compensatable, or irreversible.
- What consistency guarantees are intended and what is actually evidenced.
- What recovery actions are available and who is authorized to perform them.

This knowledge often has high documentation value because it is hard to reconstruct during incidents.

## 10. Discover operating and stewardship knowledge

Look for knowledge needed to run, support, evolve, or govern the project:

- Startup, shutdown, readiness, and lifecycle responsibilities.
- Routine administration and recovery procedures.
- Backup, restore, retention, and maintenance responsibilities where applicable.
- Monitoring signals, health interpretation, and escalation paths where established.
- Release, rollout, rollback, and compatibility practices.
- Configuration intent, safe defaults, and consequences of important choices.
- Ownership, review cadence, deprecation, and change governance.

Do not invent service levels, alert thresholds, recovery objectives, or ownership assignments. Record them as unknown when not established.

## 11. Discover decisions and constraints

Find durable decisions that explain why the project is shaped as it is:

- Chosen approaches and alternatives considered.
- Constraints that ruled out alternatives.
- Important trade-offs and consequences.
- Compatibility promises and limitations.
- Explicit non-goals.
- Known temporary arrangements or migration states.

A decision is worth preserving when future contributors may otherwise repeat the debate or accidentally undo an intentional constraint.

## 12. Synthesize a conceptual map

Before proposing documentation files, summarize the project in a compact map:

1. Purpose and system context.
2. Main actors and their goals.
3. Main capabilities or domains.
4. Important concepts and relationships.
5. Critical workflows and lifecycles.
6. Responsibility boundaries and interactions.
7. Important information ownership.
8. External relationships and extension points.
9. Major constraints, risks, and unresolved questions.

The map should be understandable without reading the full repository tree. Include only concepts that are supported by evidence.
