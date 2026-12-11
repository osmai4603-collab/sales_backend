# Documentation Concept Discovery Catalog

Use this catalog to avoid blind spots. It is not a required folder structure, and not every category belongs in every project. A category becomes a documentation candidate only when the project contains meaningful knowledge in that area and the value test supports preserving it.

| Discovery area | Candidate concepts | Questions a durable document should answer |
|---|---|---|
| Project identity | Purpose, scope, system context, non-goals | What is this project for? What is in and out of scope? |
| Shared vocabulary | Glossary, domain language, overloaded terms | What do important terms mean in this project? Are there distinctions newcomers may miss? |
| Domain model | Core concepts, relationships, ownership, invariants | What are the important concepts and how do they relate? |
| Policies and rules | Business rules, eligibility, calculations, approval rules, constraints | Which rules determine outcomes, and where do exceptions apply? |
| Capabilities | Major user or system capabilities | What can the system do, for whom, and with what boundaries? |
| Workflows | Cross-component processes, critical journeys, approvals | How does an important outcome happen from trigger to completion? |
| Lifecycles | Entity states, process states, transitions, cancellation | What states exist, what changes them, and which transitions are valid? |
| Architecture concepts | Responsibility boundaries, layers, ownership, composition | How is responsibility divided, and why? |
| Collaboration | Interactions, coordination, shared capabilities | How do parts cooperate, and what assumptions hold across boundaries? |
| Information model | Meaning, authority, lineage, transformations, retention | What does the information mean, who owns it, and how does it change? |
| Integration model | External contracts, providers, adapters, extension model | How does the project collaborate with external parties or accept extensions? |
| Identity and access | Roles, permissions, trust boundaries, tenant separation | Who can do what, under which conditions, and how is authority enforced? |
| Safety and control | Sensitive actions, approval, auditability, separation of duties | Which actions need special controls and why? |
| Failure behavior | Error categories, retries, idempotency, compensation, recovery | What happens when the normal path fails or is repeated? |
| Consistency | Ordering, atomicity, reconciliation, eventual completion | Which consistency expectations matter and how are they maintained? |
| Configuration intent | Meaningful options, defaults, consequences, configuration ownership | What can be configured, what does each choice mean, and what are the consequences? |
| Runtime model | Lifecycle, background responsibilities, scheduled work | What runs, why does it run, and what operational responsibilities exist? |
| Operations | Support procedures, incident response, maintenance, restoration | How should a person safely operate, diagnose, and recover the system? |
| Observability | Health meaning, signals, correlation, diagnostic interpretation | What should operators observe and how should they interpret it? |
| Delivery and change | Release, rollout, rollback, compatibility, migration principles | How are changes introduced safely and what compatibility constraints apply? |
| Decisions | Architectural/design decisions, trade-offs, rejected alternatives | Why was an important choice made, and what consequences follow? |
| Constraints and risks | Known limitations, assumptions, dependencies, risk controls | What must contributors know before changing or relying on the system? |
| Contribution model | Ownership, review expectations, change workflow, terminology rules | How can contributors change the project consistently and safely? |
| Adoption and onboarding | Mental models, first tasks, environment-independent workflows | What must a new contributor understand before being productive? |

## Anti-patterns: usually not standalone conceptual documents

Do not automatically propose pages for:

- Every source file, class, function, method, variable, or data field.
- Every endpoint, command, setting, or test when a generated or canonical reference is more suitable.
- A folder-by-folder narration of the repository.
- Generic descriptions of common concepts that do not explain project-specific behavior.
- A proposed architecture that the project does not actually implement or explicitly plan.
- Temporary debugging notes with no durable operational or historical value.
- Repeated copies of material already owned by an authoritative document.

These details may still belong in generated reference material, inline explanations, a source schema, an operations runbook, or a focused section of a broader conceptual document.

## Distinguish concept, reference, procedure, and decision

- **Conceptual explanation:** meaning, purpose, relationships, rules, boundaries, and mental model.
- **Reference:** exact contract, list, schema, option, or exhaustive detail that readers need to look up.
- **Procedure:** ordered steps to perform an action safely and verify the result.
- **Decision record:** context, decision, alternatives, consequences, and status.

A topic may need more than one form, but do not split it unless audiences, update rates, or uses justify the separation.
